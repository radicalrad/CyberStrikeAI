package cvevalidation

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cyberstrike-ai/internal/config"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const correlationClockSkewSeconds = 60

type CreateValidationInput struct {
	CVEID       string                 `json:"cve_id"`
	AssetID     string                 `json:"asset_id"`
	Mode        string                 `json:"mode"`
	Plan        []ValidationPlanAction `json:"plan,omitempty"`
	OwnerUserID string                 `json:"-"`
}

type ProcessResult struct {
	Executed   int `json:"executed"`
	Failed     int `json:"failed"`
	Correlated int `json:"correlated"`
}

func (s *Service) loadMatchAsset(assetID string, activeOnly bool) (matchAsset, error) {
	var asset matchAsset
	var tagsJSON string
	query := `SELECT a.id,COALESCE(a.project_id,''),COALESCE(p.name,''),COALESCE(a.host,''),COALESCE(a.ip,''),
		COALESCE(a.port,0),COALESCE(a.domain,''),COALESCE(a.protocol,''),COALESCE(a.title,''),COALESCE(a.server,''),
		COALESCE(a.business_system,''),COALESCE(a.department,''),COALESCE(a.environment,''),COALESCE(a.criticality,''),
		COALESCE(a.source_query,''),COALESCE(a.tags_json,'[]'),COALESCE(a.status,'active')
		FROM assets a LEFT JOIN projects p ON p.id=a.project_id WHERE a.id=?`
	if activeOnly {
		query += ` AND LOWER(COALESCE(a.status,'active'))='active' AND COALESCE(p.status,'') <> 'archived'`
	}
	err := s.DB.QueryRow(query, assetID).Scan(&asset.ID, &asset.ProjectID, &asset.ProjectName, &asset.Host, &asset.IP,
		&asset.Port, &asset.Domain, &asset.Protocol, &asset.Title, &asset.Server, &asset.BusinessSystem,
		&asset.Department, &asset.Environment, &asset.Criticality, &asset.SourceQuery, &tagsJSON, &asset.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return asset, ErrNotFound
	}
	if err != nil {
		return asset, err
	}
	_ = json.Unmarshal([]byte(tagsJSON), &asset.Tags)
	return asset, nil
}

func (s *Service) validationExistsForAsset(cveID, assetID string) (bool, error) {
	var exists int
	err := s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM cve_validation_requests WHERE cve_id=? AND asset_id=?)`, cveID, assetID).Scan(&exists)
	return exists != 0, err
}

func (s *Service) createValidationRequest(record IntelRecord, asset matchAsset, cfg config.CVEValidationConfig, input CreateValidationInput, source string, status string, approvedBy string, retestOf string) (ValidationRequest, bool, error) {
	if status != RequestStatusAwaitingApproval && status != RequestStatusQueued {
		return ValidationRequest{}, false, fmt.Errorf("%w: invalid initial validation status", ErrInvalid)
	}
	targetURL, scheme, host, port, err := buildTarget(asset)
	if err != nil {
		return ValidationRequest{}, false, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	plan, err := normalizePlan(input.Plan, cfg)
	if err != nil {
		return ValidationRequest{}, false, err
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	if mode == "" {
		mode = RequestModeBaseline
	}
	if mode != RequestModeBaseline && mode != RequestModeValidation && mode != RequestModeRetest {
		return ValidationRequest{}, false, fmt.Errorf("%w: mode must be baseline, validation, or retest", ErrInvalid)
	}
	if mode == RequestModeRetest && retestOf == "" {
		return ValidationRequest{}, false, fmt.Errorf("%w: retest requires a source validation", ErrInvalid)
	}
	marker := cfg.AttributionPrefix + "-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
	allowedMethods := []string{}
	for _, action := range plan {
		if !containsString(allowedMethods, action.Method) {
			allowedMethods = append(allowedMethods, action.Method)
		}
	}
	safety := map[string]any{
		"allowed_scheme": scheme, "allowed_host": host, "allowed_port": port,
		"allowed_methods": allowedMethods, "max_actions": len(plan),
		"request_timeout_seconds": cfg.RequestTimeoutSeconds, "max_response_body_bytes": cfg.MaxResponseBodyBytes,
		"processing_delay_seconds": cfg.ProcessingDelaySeconds,
		"window_start_hour_utc":    cfg.AllowedWindowStartHourUTC, "window_end_hour_utc": cfg.AllowedWindowEndHourUTC,
		"attribution_header": cfg.AttributionHeader, "attribution_marker": marker,
		"baseline_isolated": true,
	}
	planJSON, _ := json.Marshal(plan)
	methodsJSON, _ := json.Marshal(allowedMethods)
	safetyJSON, _ := json.Marshal(safety)
	now := s.now()
	request := ValidationRequest{
		ID: "cval:" + uuid.NewString(), CVEID: record.CVEID, AssetID: asset.ID, ProjectID: asset.ProjectID,
		OwnerUserID: input.OwnerUserID, Mode: mode, Status: status, RequestSource: source,
		RiskTier: record.PriorityTier, PriorityScore: record.PriorityScore, AttributionMarker: marker,
		TargetURL: targetURL, AllowedHost: host, AllowedPort: port, AllowedScheme: scheme,
		AllowedMethods: allowedMethods, Plan: plan, Safety: safety,
		WindowStartHourUTC: cfg.AllowedWindowStartHourUTC, WindowEndHourUTC: cfg.AllowedWindowEndHourUTC,
		BaselineIsolated: true, RetestOf: retestOf, Verdict: VerdictPending,
		CreatedAt: now, UpdatedAt: now,
	}
	var approvedAt any
	if status == RequestStatusQueued {
		request.ApprovedBy = approvedBy
		approvedAt = now
		request.ApprovedAt = &now
	}
	if _, err = s.DB.Exec(`INSERT INTO cve_validation_requests
		(id,cve_id,asset_id,project_id,owner_user_id,mode,status,request_source,risk_tier,priority_score,attribution_marker,
		target_url,allowed_host,allowed_port,allowed_scheme,allowed_methods_json,plan_json,safety_json,
		window_start_hour_utc,window_end_hour_utc,baseline_isolated,approved_by,approved_at,verdict,retest_of,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		request.ID, request.CVEID, request.AssetID, request.ProjectID, request.OwnerUserID, request.Mode, request.Status,
		request.RequestSource, request.RiskTier, request.PriorityScore, request.AttributionMarker, request.TargetURL,
		request.AllowedHost, request.AllowedPort, request.AllowedScheme, string(methodsJSON), string(planJSON), string(safetyJSON),
		request.WindowStartHourUTC, request.WindowEndHourUTC, boolInt(request.BaselineIsolated), request.ApprovedBy, approvedAt,
		request.Verdict, request.RetestOf, request.CreatedAt, request.UpdatedAt); err != nil {
		return ValidationRequest{}, false, fmt.Errorf("create validation request: %w", err)
	}
	created, err := s.GetValidation(request.ID)
	if err != nil {
		return ValidationRequest{}, false, err
	}
	return created, true, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// createAutoValidation queues or holds one matched asset according to policy.
// Unmatched or inactive assets never produce validation requests.
func (s *Service) createAutoValidation(record IntelRecord, asset matchAsset, cfg config.CVEValidationConfig) (bool, bool, error) {
	existing, err := s.validationExistsForAsset(record.CVEID, asset.ID)
	if err != nil {
		return false, false, err
	}
	if existing {
		return false, false, nil
	}
	queued := shouldAutoQueue(cfg.AutoQueueEnabled, cfg.AutoQueueMaxTier, record.PriorityTier)
	status := RequestStatusAwaitingApproval
	approvedBy := ""
	if queued {
		status = RequestStatusQueued
		approvedBy = "system:auto-queue"
	}
	_, created, err := s.createValidationRequest(record, asset, cfg, CreateValidationInput{Mode: RequestModeBaseline}, "auto", status, approvedBy, "")
	if err != nil {
		return false, false, err
	}
	return created, queued, nil
}

func (s *Service) CreateManualValidation(input CreateValidationInput) (ValidationRequest, error) {
	cfg := s.Config()
	if !cfg.Enabled {
		return ValidationRequest{}, ErrDisabled
	}
	cveID, ok := NormalizeCVEID(input.CVEID)
	if !ok {
		return ValidationRequest{}, fmt.Errorf("%w: invalid CVE ID", ErrInvalid)
	}
	assetID := strings.TrimSpace(input.AssetID)
	if assetID == "" {
		return ValidationRequest{}, fmt.Errorf("%w: asset_id is required", ErrInvalid)
	}
	var matched int
	if err := s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM cve_asset_matches WHERE cve_id=? AND asset_id=?)`, cveID, assetID).Scan(&matched); err != nil {
		return ValidationRequest{}, err
	}
	if matched == 0 {
		return ValidationRequest{}, fmt.Errorf("%w: CVE is not matched to this authorized asset", ErrInvalid)
	}
	record, err := s.GetIntel(cveID)
	if err != nil {
		return ValidationRequest{}, err
	}
	asset, err := s.loadMatchAsset(assetID, true)
	if err != nil {
		return ValidationRequest{}, fmt.Errorf("%w: target asset is missing or inactive", ErrInvalid)
	}
	created, _, err := s.createValidationRequest(record, asset, cfg, input, "manual", RequestStatusAwaitingApproval, "", "")
	if err != nil {
		return ValidationRequest{}, err
	}
	return created, nil
}

func validationColumns() string {
	return `v.id,v.cve_id,v.asset_id,v.project_id,v.owner_user_id,v.mode,v.status,v.request_source,v.risk_tier,
		v.priority_score,v.attribution_marker,v.target_url,v.allowed_host,v.allowed_port,v.allowed_scheme,
		v.allowed_methods_json,v.plan_json,v.safety_json,v.window_start_hour_utc,v.window_end_hour_utc,v.baseline_isolated,
		v.approved_by,v.approved_at,v.rejected_by,v.rejected_at,v.rejection_reason,v.started_at,v.finished_at,
		v.measurement_due_at,v.measured_at,v.verdict,v.disposition,v.detection_latency_ms,v.decision_summary,
		v.retest_of,v.last_error,v.created_at,v.updated_at,
		COALESCE(c.title,''),COALESCE(c.severity,''),COALESCE(a.host,''),COALESCE(a.ip,''),COALESCE(a.port,0),COALESCE(p.name,''),
		(SELECT COUNT(*) FROM cve_validation_actions act WHERE act.validation_id=v.id),
		(SELECT COUNT(*) FROM cve_validation_gaps g WHERE g.validation_id=v.id)`
}

const validationFrom = ` FROM cve_validation_requests v
	LEFT JOIN cve_intel c ON c.cve_id=v.cve_id
	LEFT JOIN assets a ON a.id=v.asset_id
	LEFT JOIN projects p ON p.id=v.project_id`

func scanValidation(scanner interface{ Scan(...any) error }) (ValidationRequest, error) {
	var request ValidationRequest
	var methodsJSON, planJSON, safetyJSON string
	var baselineIsolated int
	var approvedAny, rejectedAny, startedAny, finishedAny, dueAny, measuredAny, createdAny, updatedAny any
	var latency sql.NullInt64
	err := scanner.Scan(
		&request.ID, &request.CVEID, &request.AssetID, &request.ProjectID, &request.OwnerUserID, &request.Mode,
		&request.Status, &request.RequestSource, &request.RiskTier, &request.PriorityScore, &request.AttributionMarker,
		&request.TargetURL, &request.AllowedHost, &request.AllowedPort, &request.AllowedScheme, &methodsJSON,
		&planJSON, &safetyJSON, &request.WindowStartHourUTC, &request.WindowEndHourUTC, &baselineIsolated,
		&request.ApprovedBy, &approvedAny, &request.RejectedBy, &rejectedAny, &request.RejectionReason,
		&startedAny, &finishedAny, &dueAny, &measuredAny, &request.Verdict, &request.Disposition, &latency,
		&request.DecisionSummary, &request.RetestOf, &request.LastError, &createdAny, &updatedAny,
		&request.CVETitle, &request.CVESeverity, &request.AssetHost, &request.AssetIP, &request.AssetPort,
		&request.ProjectName, &request.ActionCount, &request.GapCount,
	)
	if err != nil {
		return request, err
	}
	request.BaselineIsolated = baselineIsolated != 0
	_ = json.Unmarshal([]byte(methodsJSON), &request.AllowedMethods)
	_ = json.Unmarshal([]byte(planJSON), &request.Plan)
	_ = json.Unmarshal([]byte(safetyJSON), &request.Safety)
	if request.AllowedMethods == nil {
		request.AllowedMethods = []string{}
	}
	if request.Plan == nil {
		request.Plan = []ValidationPlanAction{}
	}
	if request.Safety == nil {
		request.Safety = map[string]any{}
	}
	if latency.Valid {
		value := latency.Int64
		request.DetectionLatencyMS = &value
	}
	request.ApprovedAt = timePtrFromAny(approvedAny)
	request.RejectedAt = timePtrFromAny(rejectedAny)
	request.StartedAt = timePtrFromAny(startedAny)
	request.FinishedAt = timePtrFromAny(finishedAny)
	request.MeasurementDueAt = timePtrFromAny(dueAny)
	request.MeasuredAt = timePtrFromAny(measuredAny)
	request.CreatedAt = parseDBTime(createdAny)
	request.UpdatedAt = parseDBTime(updatedAny)
	request.AttributionHeaders = attributionHeaders(request)
	return request, nil
}

func attributionHeaders(request ValidationRequest) map[string]string {
	header := stringMapValue(request.Safety, "attribution_header")
	if header == "" {
		header = "X-CSAI-Validation"
	}
	return map[string]string{
		header:                  request.AttributionMarker,
		"X-CSAI-Validation-ID":  request.ID,
		"X-CSAI-Validation-CVE": request.CVEID,
		"User-Agent":            "CyberStrikeAI-CVEValidation/" + request.AttributionMarker,
	}
}

func stringMapValue(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	if value, ok := data[key].(string); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

func intMapValue(data map[string]any, key string, fallback int) int {
	if data == nil {
		return fallback
	}
	switch value := data[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			return int(parsed)
		}
	}
	return fallback
}

func (s *Service) GetValidation(id string) (ValidationRequest, error) {
	request, err := scanValidation(s.DB.QueryRow(`SELECT `+validationColumns()+validationFrom+` WHERE v.id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ValidationRequest{}, ErrNotFound
	}
	return request, err
}

func (s *Service) ListValidations(filter ValidationFilter) (ValidationPage, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := []string{"1=1"}
	args := []any{}
	for _, item := range []struct {
		column string
		value  string
	}{
		{"v.status", filter.Status}, {"v.cve_id", filter.CVEID}, {"v.asset_id", filter.AssetID},
		{"v.mode", filter.Mode}, {"v.verdict", filter.Verdict}, {"v.request_source", filter.RequestSource},
	} {
		if value := strings.TrimSpace(item.value); value != "" {
			where = append(where, item.column+" = ?")
			if item.column == "v.cve_id" {
				// CVE IDs are stored normalized (uppercase); do not lowercase them.
				args = append(args, strings.ToUpper(value))
			} else {
				args = append(args, strings.ToLower(value))
			}
		}
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM cve_validation_requests v WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return ValidationPage{}, err
	}
	queryArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	rows, err := s.DB.Query(`SELECT `+validationColumns()+validationFrom+` WHERE `+whereSQL+`
		ORDER BY v.created_at DESC, v.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return ValidationPage{}, err
	}
	defer rows.Close()
	items := []ValidationRequest{}
	for rows.Next() {
		request, scanErr := scanValidation(rows)
		if scanErr != nil {
			return ValidationPage{}, scanErr
		}
		items = append(items, request)
	}
	return ValidationPage{Items: items, Total: total, Offset: filter.Offset, Limit: filter.Limit, HasMore: filter.Offset+len(items) < total}, rows.Err()
}

type validationActionScanner interface{ Scan(...any) error }

func scanValidationAction(scanner validationActionScanner) (ValidationAction, error) {
	var action ValidationAction
	var headersJSON, evidenceJSON string
	var finishedAny any
	err := scanner.Scan(&action.ID, &action.ValidationID, &action.Sequence, &action.ActionType, &action.Name,
		&action.TargetURL, &action.Method, &headersJSON, &action.AttributionMarker, &action.StartedAt, &finishedAny,
		&action.ResultStatus, &action.HTTPStatus, &action.ResponseExcerpt, &action.ResponseSHA256, &action.ResponseBytes,
		&evidenceJSON, &action.PreviousHash, &action.RecordHash)
	if err != nil {
		return action, err
	}
	action.StartedAt = parseDBTime(action.StartedAt)
	action.FinishedAt = timePtrFromAny(finishedAny)
	_ = json.Unmarshal([]byte(headersJSON), &action.RequestHeaders)
	_ = json.Unmarshal([]byte(evidenceJSON), &action.Evidence)
	if action.RequestHeaders == nil {
		action.RequestHeaders = map[string]string{}
	}
	if action.Evidence == nil {
		action.Evidence = map[string]any{}
	}
	return action, nil
}

func (s *Service) ListValidationActions(validationID string) ([]ValidationAction, error) {
	rows, err := s.DB.Query(`SELECT id,validation_id,sequence,action_type,name,target_url,method,request_headers_json,
		attribution_marker,started_at,finished_at,result_status,http_status,response_excerpt,response_sha256,
		response_bytes,evidence_json,previous_hash,record_hash FROM cve_validation_actions WHERE validation_id=? ORDER BY sequence`, validationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ValidationAction{}
	for rows.Next() {
		action, scanErr := scanValidationAction(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, action)
	}
	return out, rows.Err()
}

func (s *Service) GetValidationDetail(id string) (ValidationDetail, error) {
	request, err := s.GetValidation(id)
	if err != nil {
		return ValidationDetail{}, err
	}
	actions, err := s.ListValidationActions(id)
	if err != nil {
		return ValidationDetail{}, err
	}
	correlations, err := s.ListValidationCorrelations(id)
	if err != nil {
		return ValidationDetail{}, err
	}
	gaps, err := s.ListGaps(GapFilter{ValidationID: id, Limit: 100})
	if err != nil {
		return ValidationDetail{}, err
	}
	return ValidationDetail{Request: request, Actions: actions, Correlations: correlations, Gaps: gaps.Items}, nil
}

func (s *Service) ApproveValidation(id, actor string) (ValidationRequest, error) {
	if !s.Config().Enabled {
		return ValidationRequest{}, ErrDisabled
	}
	now := s.now()
	result, err := s.DB.Exec(`UPDATE cve_validation_requests SET status=?, approved_by=?, approved_at=?, updated_at=?
		WHERE id=? AND status=?`, RequestStatusQueued, sanitizeText(actor, 120), now, now, id, RequestStatusAwaitingApproval)
	if err != nil {
		return ValidationRequest{}, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		if _, getErr := s.GetValidation(id); getErr != nil {
			return ValidationRequest{}, getErr
		}
		return ValidationRequest{}, ErrConflict
	}
	return s.GetValidation(id)
}

func (s *Service) RejectValidation(id, actor, reason string) (ValidationRequest, error) {
	if !s.Config().Enabled {
		return ValidationRequest{}, ErrDisabled
	}
	now := s.now()
	result, err := s.DB.Exec(`UPDATE cve_validation_requests SET status=?, rejected_by=?, rejected_at=?, rejection_reason=?, updated_at=?
		WHERE id=? AND status=?`, RequestStatusRejected, sanitizeText(actor, 120), now, sanitizeText(reason, 500), now, id, RequestStatusAwaitingApproval)
	if err != nil {
		return ValidationRequest{}, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		if _, getErr := s.GetValidation(id); getErr != nil {
			return ValidationRequest{}, getErr
		}
		return ValidationRequest{}, ErrConflict
	}
	return s.GetValidation(id)
}

func (s *Service) CancelValidation(id, actor string) (ValidationRequest, error) {
	if !s.Config().Enabled {
		return ValidationRequest{}, ErrDisabled
	}
	now := s.now()
	result, err := s.DB.Exec(`UPDATE cve_validation_requests SET status=?, updated_at=?, last_error=?
		WHERE id=? AND status IN (?,?,?)`, RequestStatusCancelled, now, "Cancelled by "+sanitizeText(actor, 80), id,
		RequestStatusAwaitingApproval, RequestStatusQueued, RequestStatusAwaitingMeasurement)
	if err != nil {
		return ValidationRequest{}, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		if _, getErr := s.GetValidation(id); getErr != nil {
			return ValidationRequest{}, getErr
		}
		return ValidationRequest{}, ErrConflict
	}
	return s.GetValidation(id)
}

// CreateRetestValidation creates a one-click queued retest for a completed
// validation or an open control gap while preserving the original safety
// boundary and plan.
func (s *Service) CreateRetestValidation(sourceValidationID, gapID, actor string) (ValidationRequest, error) {
	cfg := s.Config()
	if !cfg.Enabled {
		return ValidationRequest{}, ErrDisabled
	}
	var gap *ControlGap
	if strings.TrimSpace(gapID) != "" {
		loaded, err := s.GetGap(gapID)
		if err != nil {
			return ValidationRequest{}, err
		}
		gap = &loaded
		if sourceValidationID == "" {
			sourceValidationID = loaded.ValidationID
		} else if loaded.ValidationID != sourceValidationID {
			return ValidationRequest{}, fmt.Errorf("%w: gap does not belong to this validation", ErrInvalid)
		}
	}
	source, err := s.GetValidation(sourceValidationID)
	if err != nil {
		return ValidationRequest{}, err
	}
	if source.Status != RequestStatusCompleted {
		return ValidationRequest{}, fmt.Errorf("%w: only completed validations can be retested", ErrConflict)
	}
	record, err := s.GetIntel(source.CVEID)
	if err != nil {
		return ValidationRequest{}, err
	}
	asset, err := s.loadMatchAsset(source.AssetID, true)
	if err != nil {
		return ValidationRequest{}, fmt.Errorf("%w: target asset is missing or inactive", ErrInvalid)
	}
	targetURL, scheme, host, port, err := buildTarget(asset)
	if err != nil {
		return ValidationRequest{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if host != source.AllowedHost || port != source.AllowedPort || scheme != source.AllowedScheme {
		return ValidationRequest{}, fmt.Errorf("%w: target boundary changed; create a new validation instead of retesting", ErrConflict)
	}
	planJSON, _ := json.Marshal(source.Plan)
	safety := copyMap(source.Safety)
	newMarker := cfg.AttributionPrefix + "-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
	safety["attribution_marker"] = newMarker
	safety["processing_delay_seconds"] = cfg.ProcessingDelaySeconds
	safety["window_start_hour_utc"] = cfg.AllowedWindowStartHourUTC
	safety["window_end_hour_utc"] = cfg.AllowedWindowEndHourUTC
	safety["baseline_isolated"] = true
	methodsJSON, _ := json.Marshal(source.AllowedMethods)
	safetyJSON, _ := json.Marshal(safety)
	now := s.now()
	newID := "cval:" + uuid.NewString()
	if _, err = s.DB.Exec(`INSERT INTO cve_validation_requests
		(id,cve_id,asset_id,project_id,owner_user_id,mode,status,request_source,risk_tier,priority_score,attribution_marker,
		target_url,allowed_host,allowed_port,allowed_scheme,allowed_methods_json,plan_json,safety_json,
		window_start_hour_utc,window_end_hour_utc,baseline_isolated,approved_by,approved_at,verdict,retest_of,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		newID, record.CVEID, asset.ID, asset.ProjectID, actor, RequestModeRetest, RequestStatusQueued, "retest",
		record.PriorityTier, record.PriorityScore, newMarker, targetURL, source.AllowedHost, source.AllowedPort, source.AllowedScheme,
		string(methodsJSON), string(planJSON), string(safetyJSON), cfg.AllowedWindowStartHourUTC, cfg.AllowedWindowEndHourUTC,
		1, sanitizeText(actor, 120), now, VerdictPending, source.ID, now, now); err != nil {
		return ValidationRequest{}, fmt.Errorf("create retest validation: %w", err)
	}
	if gap != nil {
		if _, err = s.DB.Exec(`UPDATE cve_validation_gaps SET status=?, retest_validation_id=?, updated_at=? WHERE id=?`,
			GapStatusRetestRequested, newID, now, gap.ID); err != nil {
			return ValidationRequest{}, err
		}
	}
	return s.GetValidation(newID)
}

func copyMap(input map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range input {
		out[key] = value
	}
	return out
}

func validWindowHour(windowStart, windowEnd int, now time.Time) bool {
	if windowStart < 0 || windowEnd > 24 || windowStart >= windowEnd {
		return false
	}
	hour := now.UTC().Hour()
	return hour >= windowStart && hour < windowEnd
}

// ProcessDue executes queued validations inside their approved safety window
// and correlates due measurements out of band. The execution path never reads
// defensive alerts; correlation runs only after the processing delay.
func (s *Service) ProcessDue(ctx context.Context) (ProcessResult, error) {
	cfg := s.Config()
	if !cfg.Enabled {
		return ProcessResult{}, nil
	}
	var out ProcessResult
	rows, err := s.DB.Query(`SELECT id FROM cve_validation_requests WHERE status=? ORDER BY created_at LIMIT 50`, RequestStatusQueued)
	if err != nil {
		return out, err
	}
	queuedIDs := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return out, err
		}
		queuedIDs = append(queuedIDs, id)
	}
	rows.Close()
	for _, id := range queuedIDs {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		request, getErr := s.GetValidation(id)
		if getErr != nil {
			continue
		}
		if !validWindowHour(request.WindowStartHourUTC, request.WindowEndHourUTC, s.now()) {
			continue
		}
		executed, execErr := s.executeValidation(ctx, request)
		if execErr != nil {
			_ = s.markValidationFailed(id, "Execution failed: "+execErr.Error())
			out.Failed++
			continue
		}
		if executed {
			out.Executed++
		}
	}
	correlated, err := s.CorrelateDue(ctx)
	if err != nil {
		return out, err
	}
	out.Correlated = correlated
	return out, nil
}

func (s *Service) markValidationFailed(id, reason string) error {
	now := s.now()
	_, err := s.DB.Exec(`UPDATE cve_validation_requests SET status=?, last_error=?, finished_at=COALESCE(finished_at, ?),
		verdict=CASE WHEN verdict='' THEN ? ELSE verdict END, decision_summary=?, updated_at=? WHERE id=? AND status IN (?,?)`,
		RequestStatusFailed, sanitizeText(reason, 500), now, VerdictInconclusive, sanitizeText(reason, 500), now, id, RequestStatusRunning, RequestStatusQueued)
	return err
}

func (s *Service) executionClient() *http.Client {
	client := &http.Client{Timeout: 15 * time.Second}
	if s.ExecClient != nil {
		copyClient := *s.ExecClient
		client = &copyClient
	}
	// Strict safety: never follow redirects outside the approved target.
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client.Jar = nil
	return client
}

func validateActionURL(request ValidationRequest, action ValidationPlanAction) (string, *url.URL, error) {
	rawURL := strings.TrimRight(request.TargetURL, "/") + action.Path
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", nil, fmt.Errorf("invalid validation URL")
	}
	if parsed.Scheme != request.AllowedScheme || !strings.EqualFold(parsed.Hostname(), request.AllowedHost) {
		return "", nil, fmt.Errorf("validation target escaped the approved host boundary")
	}
	port := 0
	if parsed.Port() != "" {
		port, _ = strconv.Atoi(parsed.Port())
	} else if parsed.Scheme == "https" {
		port = 443
	} else {
		port = 80
	}
	if port != request.AllowedPort || !strings.EqualFold(parsed.Scheme, request.AllowedScheme) {
		return "", nil, fmt.Errorf("validation target escaped the approved port boundary")
	}
	if parsed.User != nil || parsed.Fragment != "" {
		return "", nil, fmt.Errorf("validation URL must not contain credentials or fragments")
	}
	if action.Method != http.MethodGet && action.Method != http.MethodHead {
		return "", nil, fmt.Errorf("validation method is not approved")
	}
	if !containsString(request.AllowedMethods, action.Method) {
		return "", nil, fmt.Errorf("validation method is outside the approved method set")
	}
	return rawURL, parsed, nil
}

func actionRecordHash(action ValidationAction) string {
	payload := map[string]any{
		"id": action.ID, "validation_id": action.ValidationID, "sequence": action.Sequence,
		"action_type": action.ActionType, "name": action.Name, "target_url": action.TargetURL,
		"method": action.Method, "request_headers": action.RequestHeaders, "attribution_marker": action.AttributionMarker,
		"started_at": action.StartedAt.UTC().Format(time.RFC3339Nano),
		"finished_at": func() string {
			if action.FinishedAt == nil {
				return ""
			}
			return action.FinishedAt.UTC().Format(time.RFC3339Nano)
		}(),
		"result_status": action.ResultStatus, "http_status": action.HTTPStatus,
		"response_excerpt": action.ResponseExcerpt, "response_sha256": action.ResponseSHA256,
		"response_bytes": action.ResponseBytes, "evidence": action.Evidence, "previous_hash": action.PreviousHash,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *Service) executeValidation(ctx context.Context, request ValidationRequest) (bool, error) {
	cfg := s.Config()
	if !cfg.Enabled {
		return false, ErrDisabled
	}
	if request.BaselineIsolated == false {
		return false, fmt.Errorf("baseline isolation is required for every validation run")
	}
	if request.Status != RequestStatusQueued {
		return false, nil
	}
	if !validWindowHour(request.WindowStartHourUTC, request.WindowEndHourUTC, s.now()) {
		return false, nil
	}
	asset, err := s.loadMatchAsset(request.AssetID, true)
	if err != nil {
		return false, fmt.Errorf("target asset is missing or inactive")
	}
	if host := strings.ToLower(strings.TrimSpace(asset.Host)); host != "" {
		if _, _, targetHost, _, buildErr := buildTarget(asset); buildErr != nil || !strings.EqualFold(targetHost, request.AllowedHost) {
			return false, fmt.Errorf("asset target boundary changed")
		}
	} else if _, _, targetHost, _, buildErr := buildTarget(asset); buildErr != nil || !strings.EqualFold(targetHost, request.AllowedHost) {
		return false, fmt.Errorf("asset target boundary changed")
	}
	plan := request.Plan
	if len(plan) == 0 || len(plan) > cfg.MaxActionsPerRun {
		return false, fmt.Errorf("validation plan is empty or exceeds max_actions_per_run")
	}
	now := s.now()
	claim, err := s.DB.Exec(`UPDATE cve_validation_requests SET status=?, started_at=?, updated_at=?, last_error=''
		WHERE id=? AND status=?`, RequestStatusRunning, now, now, request.ID, RequestStatusQueued)
	if err != nil {
		return false, err
	}
	if n, _ := claim.RowsAffected(); n == 0 {
		return false, nil
	}
	request.Status = RequestStatusRunning
	request.StartedAt = &now
	attributionHeader := stringMapValue(request.Safety, "attribution_header")
	if attributionHeader == "" {
		attributionHeader = cfg.AttributionHeader
	}
	maxResponse := cfg.MaxResponseBodyBytes
	if value := intMapValue(request.Safety, "max_response_body_bytes", 0); value > 0 {
		maxResponse = int64(value)
	}
	client := s.executionClient()
	previousHash := ""
	if actions, listErr := s.ListValidationActions(request.ID); listErr == nil && len(actions) > 0 {
		previousHash = actions[len(actions)-1].RecordHash
	}
	completedCount := 0
	lastError := ""
	for index, action := range plan {
		if ctx.Err() != nil {
			lastError = "validation execution cancelled"
			break
		}
		if action.Method != http.MethodGet && action.Method != http.MethodHead {
			lastError = "validation method rejected by safety boundary"
			break
		}
		rawURL, parsed, boundaryErr := validateActionURL(request, action)
		if boundaryErr != nil {
			lastError = boundaryErr.Error()
			break
		}
		timeoutSeconds := action.TimeoutSeconds
		if timeoutSeconds <= 0 {
			timeoutSeconds = 10
		}
		actionCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
		req, reqErr := http.NewRequestWithContext(actionCtx, action.Method, rawURL, nil)
		if reqErr != nil {
			cancel()
			lastError = "could not build validation request"
			break
		}
		for key, value := range action.Headers {
			req.Header.Set(key, value)
		}
		// Attribution markers always override user-supplied values so defenders
		// can reliably distinguish authorized validation traffic.
		for key, value := range attributionHeaders(request) {
			req.Header.Set(key, value)
		}
		if attributionHeader != "" {
			req.Header.Set(attributionHeader, request.AttributionMarker)
		}
		started := s.now()
		resp, doErr := client.Do(req)
		finished := s.now()
		cancel()
		actionID := "cact:" + uuid.NewString()
		record := ValidationAction{
			ID: actionID, ValidationID: request.ID, Sequence: index + 1, ActionType: "http_probe",
			Name: action.Name, TargetURL: rawURL, Method: action.Method,
			RequestHeaders: cloneStringMap(req.Header), AttributionMarker: request.AttributionMarker,
			StartedAt: started, PreviousHash: previousHash,
			Evidence: map[string]any{"scheme": parsed.Scheme, "host": parsed.Hostname(), "path": parsed.RequestURI()},
		}
		if doErr != nil {
			record.ResultStatus = ActionStatusError
			record.FinishedAt = &finished
			record.Evidence["error"] = sanitizeText(doErr.Error(), 300)
			lastError = "validation request failed: " + sanitizeText(doErr.Error(), 200)
		} else {
			func() {
				defer resp.Body.Close()
				body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
				if readErr != nil {
					record.ResultStatus = ActionStatusError
					record.Evidence["error"] = "response body read failed"
					lastError = "response body read failed"
					return
				}
				if int64(len(body)) > maxResponse {
					body = body[:maxResponse]
					record.Evidence["truncated"] = true
				}
				record.ResultStatus = ActionStatusCompleted
				record.HTTPStatus = resp.StatusCode
				record.ResponseBytes = len(body)
				sum := sha256.Sum256(body)
				record.ResponseSHA256 = hex.EncodeToString(sum[:])
				record.ResponseExcerpt = sanitizeText(string(body), 512)
				record.Evidence["server"] = sanitizeText(resp.Header.Get("Server"), 120)
				record.Evidence["content_type"] = sanitizeText(resp.Header.Get("Content-Type"), 120)
				if resp.StatusCode >= 300 && resp.StatusCode < 400 {
					record.Evidence["redirect_blocked"] = true
				}
			}()
			record.FinishedAt = &finished
		}
		record.RecordHash = actionRecordHash(record)
		headersJSON, _ := json.Marshal(record.RequestHeaders)
		evidenceJSON, _ := json.Marshal(record.Evidence)
		_, insertErr := s.DB.Exec(`INSERT INTO cve_validation_actions
			(id,validation_id,sequence,action_type,name,target_url,method,request_headers_json,attribution_marker,
			started_at,finished_at,result_status,http_status,response_excerpt,response_sha256,response_bytes,
			evidence_json,previous_hash,record_hash)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			record.ID, record.ValidationID, record.Sequence, record.ActionType, record.Name, record.TargetURL, record.Method,
			string(headersJSON), record.AttributionMarker, record.StartedAt, dbTimeValuePtr(record.FinishedAt),
			record.ResultStatus, record.HTTPStatus, record.ResponseExcerpt, record.ResponseSHA256, record.ResponseBytes,
			string(evidenceJSON), record.PreviousHash, record.RecordHash)
		if insertErr != nil {
			return false, fmt.Errorf("record immutable validation action: %w", insertErr)
		}
		previousHash = record.RecordHash
		if record.ResultStatus == ActionStatusCompleted {
			completedCount++
		} else {
			break
		}
	}
	finished := s.now()
	if completedCount == 0 {
		message := lastError
		if message == "" {
			message = "no validation action completed"
		}
		_, err = s.DB.Exec(`UPDATE cve_validation_requests SET status=?, finished_at=?, last_error=?, verdict=?, decision_summary=?, updated_at=? WHERE id=?`,
			RequestStatusFailed, finished, sanitizeText(message, 500), VerdictInconclusive, sanitizeText(message, 500), finished, request.ID)
		return true, err
	}
	delaySeconds := intMapValue(request.Safety, "processing_delay_seconds", cfg.ProcessingDelaySeconds)
	if delaySeconds < 0 {
		delaySeconds = 0
	}
	due := finished.Add(time.Duration(delaySeconds) * time.Second)
	summary := "Validation probes completed; out-of-band defensive measurement is scheduled."
	if request.BaselineIsolated {
		summary = "Baseline probes completed; defensive alerts remain isolated until the scheduled measurement."
	}
	_, err = s.DB.Exec(`UPDATE cve_validation_requests SET status=?, finished_at=?, measurement_due_at=?, last_error='',
		decision_summary=?, updated_at=? WHERE id=?`,
		RequestStatusAwaitingMeasurement, finished, due, summary, finished, request.ID)
	if err != nil {
		return false, err
	}
	return true, nil
}

func cloneStringMap(headers http.Header) map[string]string {
	out := map[string]string{}
	for key, values := range headers {
		if len(values) == 0 {
			continue
		}
		// Never persist credentials; only protocol/attribution headers are
		// generated by this runner. Still redact defensive headers.
		switch strings.ToLower(key) {
		case "authorization", "cookie", "proxy-authorization", "set-cookie":
			out[key] = "[redacted]"
		default:
			out[key] = strings.Join(values, ", ")
		}
	}
	return out
}

// CorrelateDue processes only validations whose configured processing delay
// has elapsed. This function is intentionally separate from execution so
// baseline runs cannot observe live defensive alerts.
func (s *Service) CorrelateDue(ctx context.Context) (int, error) {
	now := s.now()
	rows, err := s.DB.Query(`SELECT id FROM cve_validation_requests
		WHERE status=? AND measurement_due_at IS NOT NULL AND measurement_due_at <= ?
		ORDER BY measurement_due_at, id LIMIT 100`, RequestStatusAwaitingMeasurement, now)
	if err != nil {
		return 0, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	count := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			return count, ctx.Err()
		}
		done, correlateErr := s.correlateValidation(id)
		if correlateErr != nil {
			if s.Logger != nil {
				s.Logger.Warn("CVE validation correlation failed", zapString("validation_id", id), zapError(correlateErr))
			}
			continue
		}
		if done {
			count++
		}
	}
	return count, nil
}

func zapString(key, value string) zap.Field { return zap.String(key, value) }
func zapError(err error) zap.Field          { return zap.Error(err) }

type coveringSource struct {
	Source DetectionSource
}

func sourceCoversAsset(source DetectionSource, asset matchAsset) bool {
	if !source.Enabled {
		return false
	}
	switch source.Coverage.Mode {
	case "all":
		return true
	case "assets":
		for _, id := range source.Coverage.AssetIDs {
			if id == asset.ID {
				return true
			}
		}
	case "projects":
		for _, id := range source.Coverage.ProjectIDs {
			if id != "" && id == asset.ProjectID {
				return true
			}
		}
	}
	return false
}

func eventMatchesValidation(event DetectionEvent, request ValidationRequest, asset matchAsset) (bool, string) {
	obs := event.Observables
	if obs.ValidationID != "" || obs.Marker != "" {
		if obs.ValidationID == request.ID || (obs.Marker != "" && obs.Marker == request.AttributionMarker) {
			return true, "attribution_marker"
		}
		return false, ""
	}
	messageLower := strings.ToLower(event.Message + " " + event.RuleName)
	if strings.Contains(messageLower, strings.ToLower(request.AttributionMarker)) || strings.Contains(messageLower, strings.ToLower(request.ID)) {
		return true, "marker_text"
	}
	assetHosts := map[string]bool{
		strings.ToLower(strings.TrimSpace(asset.Host)):          true,
		strings.ToLower(strings.TrimSpace(asset.Domain)):        true,
		strings.ToLower(strings.TrimSpace(asset.IP)):            true,
		strings.ToLower(strings.TrimSpace(request.AllowedHost)): true,
	}
	delete(assetHosts, "")
	if obs.AssetID != "" && obs.AssetID == asset.ID {
		return true, "asset_observable"
	}
	if host := strings.ToLower(strings.TrimSpace(obs.Host)); host != "" && assetHosts[host] {
		return true, "asset_observable"
	}
	if ip := strings.ToLower(strings.TrimSpace(obs.IP)); ip != "" && assetHosts[ip] {
		return true, "asset_observable"
	}
	if obs.URL != "" {
		if parsed, err := url.Parse(obs.URL); err == nil {
			host := strings.ToLower(parsed.Hostname())
			if assetHosts[host] {
				return true, "asset_observable"
			}
		}
	}
	return false, ""
}

func (s *Service) correlateValidation(validationID string) (bool, error) {
	request, err := s.GetValidation(validationID)
	if err != nil {
		return false, err
	}
	if request.Status != RequestStatusAwaitingMeasurement {
		return false, nil
	}
	if request.MeasurementDueAt == nil || s.now().Before(*request.MeasurementDueAt) {
		return false, nil
	}
	asset, assetErr := s.loadMatchAsset(request.AssetID, false)
	if assetErr != nil {
		asset = matchAsset{ID: request.AssetID, ProjectID: request.ProjectID, Host: request.AllowedHost}
	}
	sources, err := s.ListDetectionSources()
	if err != nil {
		return false, err
	}
	covering := []DetectionSource{}
	coveringIDs := map[string]bool{}
	for _, source := range sources {
		if sourceCoversAsset(source, asset) {
			covering = append(covering, source)
			coveringIDs[source.ID] = true
		}
	}
	now := s.now()
	started := now
	if request.StartedAt != nil {
		started = *request.StartedAt
	}
	windowStart := started.Add(-correlationClockSkewSeconds * time.Second)
	windowEnd := *request.MeasurementDueAt
	linked := []DetectionEvent{}
	if len(coveringIDs) > 0 && request.FinishedAt != nil {
		eventRows, queryErr := s.DB.Query(`SELECT e.id,e.source_id,s.name,s.kind,e.external_id,e.status,e.disposition,
			e.severity,e.rule_id,e.rule_name,e.observables_json,e.message,e.fired_at,e.received_at,e.raw_sha256,e.raw_bytes
			FROM cve_detection_events e JOIN cve_detection_sources s ON s.id=e.source_id
			WHERE s.enabled=1 AND e.fired_at >= ? AND e.fired_at <= ?
			ORDER BY e.fired_at,e.id`, windowStart, windowEnd)
		if queryErr != nil {
			return false, queryErr
		}
		for eventRows.Next() {
			event, scanErr := scanDetectionEvent(eventRows, true)
			if scanErr != nil {
				eventRows.Close()
				return false, scanErr
			}
			if !coveringIDs[event.SourceID] {
				continue
			}
			matched, reason := eventMatchesValidation(event, request, asset)
			if !matched {
				continue
			}
			event.Linked = true
			linked = append(linked, event)
			correlationID := "ccor:" + uuid.NewString()
			if _, insertErr := s.DB.Exec(`INSERT OR IGNORE INTO cve_validation_correlations
				(id,validation_id,event_id,source_id,link_method,reason,matched_at) VALUES(?,?,?,?,?,?,?)`,
				correlationID, request.ID, event.ID, event.SourceID, "auto", reason, now); insertErr != nil {
				eventRows.Close()
				return false, insertErr
			}
		}
		if err = eventRows.Err(); err != nil {
			eventRows.Close()
			return false, err
		}
		eventRows.Close()
	}
	eventsBySource := map[string][]DetectionEvent{}
	for _, event := range linked {
		eventsBySource[event.SourceID] = append(eventsBySource[event.SourceID], event)
	}
	verdict := VerdictNotMonitored
	disposition := ""
	decision := "No enabled defensive source covers the target asset."
	if len(covering) == 0 {
		verdict = VerdictNotMonitored
	} else {
		blockedSources := 0
		detectedSources := 0
		missedSources := 0
		dispositions := []string{}
		for _, source := range covering {
			events := eventsBySource[source.ID]
			if len(events) == 0 {
				missedSources++
				continue
			}
			sourceBlocked := false
			for _, event := range events {
				dispositions = append(dispositions, event.Disposition)
				if event.Disposition == DispositionBlocked {
					sourceBlocked = true
				}
			}
			if sourceBlocked {
				blockedSources++
			} else {
				detectedSources++
			}
		}
		disposition = aggregateDisposition(dispositions)
		switch {
		case blockedSources == len(covering):
			verdict = VerdictBlocked
			decision = fmt.Sprintf("Blocked by %d/%d covering defensive sources.", blockedSources, len(covering))
		case detectedSources == len(covering):
			verdict = VerdictDetected
			decision = fmt.Sprintf("Detected by %d/%d covering defensive sources.", detectedSources, len(covering))
		case blockedSources+detectedSources == 0:
			verdict = VerdictMissed
			decision = fmt.Sprintf("No alert observed from %d covering defensive sources.", len(covering))
		default:
			verdict = VerdictPartial
			decision = fmt.Sprintf("%d detected, %d blocked, %d missed across %d covering defensive sources.",
				detectedSources, blockedSources, missedSources, len(covering))
		}
	}
	var latency *int64
	for _, event := range linked {
		delta := event.FiredAt.Sub(started).Milliseconds()
		if delta < 0 {
			delta = 0
		}
		if latency == nil || delta < *latency {
			value := delta
			latency = &value
		}
	}
	var latencyArg any
	if latency != nil {
		latencyArg = *latency
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	update, err := tx.Exec(`UPDATE cve_validation_requests SET status=?, measured_at=?, verdict=?, disposition=?,
		detection_latency_ms=?, decision_summary=?, updated_at=? WHERE id=? AND status=?`,
		RequestStatusCompleted, now, verdict, disposition, latencyArg, decision, now, request.ID, RequestStatusAwaitingMeasurement)
	if err != nil {
		return false, err
	}
	if n, _ := update.RowsAffected(); n == 0 {
		return false, nil
	}
	isRetest := request.Mode == RequestModeRetest || request.RetestOf != ""
	if isRetest {
		gapStatus := GapStatusRetestFailed
		note := "Retest completed: " + decision
		if verdict == VerdictBlocked || verdict == VerdictDetected {
			gapStatus = GapStatusRetestPassed
			note = "Retest passed: " + decision
		}
		if _, err = tx.Exec(`UPDATE cve_validation_gaps SET status=?, resolution_note=?, updated_at=? WHERE retest_validation_id=?`,
			gapStatus, sanitizeText(note, 1000), now, request.ID); err != nil {
			return false, err
		}
	} else if verdict == VerdictMissed || verdict == VerdictNotMonitored || verdict == VerdictPartial {
		gapKind := GapKindPartial
		titlePrefix := "Partial defensive coverage"
		recommendation := "Review detection rules and source coverage for the affected asset, then run a retest."
		switch verdict {
		case VerdictMissed:
			gapKind = GapKindDetection
			titlePrefix = "Detection gap"
			recommendation = "Tune the covering SIEM/EDR/WAF rule for this validation technique, verify alert delivery, then retest."
		case VerdictNotMonitored:
			gapKind = GapKindVisibility
			titlePrefix = "Visibility gap"
			recommendation = "Connect a defensive source or extend coverage to this asset, then retest."
		}
		severity := SeverityMedium
		switch request.RiskTier {
		case TierCritical, TierHigh:
			severity = SeverityHigh
		case TierLow:
			severity = SeverityLow
		}
		gapID := "cgap:" + uuid.NewString()
		title := fmt.Sprintf("%s: %s on %s", titlePrefix, request.CVEID, firstNonEmpty(asset.Host, asset.IP, request.AllowedHost))
		detail := decision + " " + request.DecisionSummary
		_, err = tx.Exec(`INSERT OR IGNORE INTO cve_validation_gaps
			(id,validation_id,cve_id,asset_id,project_id,kind,title,detail,recommendation,severity,status,created_by,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			gapID, request.ID, request.CVEID, request.AssetID, request.ProjectID, gapKind,
			title, sanitizeText(detail, 2000), recommendation, severity, GapStatusOpen, "system", now, now)
		if err != nil {
			return false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func aggregateDisposition(values []string) string {
	rank := map[string]int{DispositionUnknown: 0, DispositionAllowed: 1, DispositionDetected: 2, DispositionBlocked: 3}
	best := DispositionUnknown
	for _, value := range values {
		if rank[value] > rank[best] {
			best = value
		}
	}
	return best
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return "unknown asset"
}
