package cvevalidation

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/database"
	"cyberstrike-ai/internal/webhookauth"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Service struct {
	DB     *database.DB
	Logger *zap.Logger

	mu           sync.RWMutex
	cfg          config.CVEValidationConfig
	advisor      MatchAdvisor
	Now          func() time.Time
	FetchClient  *http.Client
	ExecClient   *http.Client
	webhookLimit webhookauth.RateLimiter
	lastAutoSync time.Time
}

func NewService(db *database.DB, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	service := &Service{
		DB: db, Logger: logger,
		cfg:         config.CVEValidationConfig{ProcessingDelaySeconds: 300}.Normalize(),
		Now:         time.Now,
		FetchClient: &http.Client{Timeout: 20 * time.Second},
		ExecClient:  &http.Client{Timeout: 15 * time.Second},
	}
	return service
}

func (s *Service) SetConfig(cfg config.CVEValidationConfig) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.cfg = cfg.Normalize()
	s.mu.Unlock()
}

func (s *Service) Config() config.CVEValidationConfig {
	if s == nil {
		return config.CVEValidationConfig{ProcessingDelaySeconds: 300}.Normalize()
	}
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	return cfg.Normalize()
}

// SetMatchAdvisor installs the optional LLM matching pass. A nil advisor
// disables it without changing deterministic matching.
func (s *Service) SetMatchAdvisor(advisor MatchAdvisor) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.advisor = advisor
	s.mu.Unlock()
}

func (s *Service) matchAdvisor() MatchAdvisor {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	advisor := s.advisor
	s.mu.RUnlock()
	return advisor
}

func (s *Service) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) EnsureSchema() error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("database unavailable")
	}
	statements := []string{
		`CREATE TRIGGER IF NOT EXISTS cve_validation_actions_immutable_update
		 BEFORE UPDATE ON cve_validation_actions
		 BEGIN SELECT RAISE(ABORT, 'cve validation actions are immutable'); END`,
		`CREATE TRIGGER IF NOT EXISTS cve_validation_actions_immutable_delete
		 BEFORE DELETE ON cve_validation_actions
		 BEGIN SELECT RAISE(ABORT, 'cve validation actions are immutable'); END`,
	}
	for _, statement := range statements {
		if _, err := s.DB.Exec(statement); err != nil {
			return fmt.Errorf("ensure CVE validation immutable action triggers: %w", err)
		}
	}
	return nil
}

func (s *Service) PurgeExpired() (int64, error) {
	cfg := s.Config()
	cutoff := s.now().Add(-time.Duration(cfg.RetentionDays) * 24 * time.Hour)
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var total int64
	for _, query := range []string{
		`DELETE FROM cve_validation_sync_runs WHERE started_at < ?`,
		`DELETE FROM cve_detection_events WHERE fired_at < ? AND id NOT IN (SELECT event_id FROM cve_validation_correlations)`,
	} {
		result, execErr := tx.Exec(query, cutoff)
		if execErr != nil {
			return total, execErr
		}
		if n, _ := result.RowsAffected(); n > 0 {
			total += n
		}
	}
	if err := tx.Commit(); err != nil {
		return total, err
	}
	return total, nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func parseDBTime(raw any) time.Time {
	switch value := raw.(type) {
	case time.Time:
		return value.UTC()
	case *time.Time:
		if value != nil {
			return value.UTC()
		}
	case string:
		return parseDBTimeString(value)
	case []byte:
		return parseDBTimeString(string(value))
	case int64:
		if value > 0 {
			return time.Unix(value, 0).UTC()
		}
	}
	return time.Time{}
}

func parseDBTimeString(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05", "2006-01-02",
	} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}

func timePtrFromAny(raw any) *time.Time {
	t := parseDBTime(raw)
	if t.IsZero() {
		return nil
	}
	return &t
}

func dbTimeValue(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC()
}

func sanitizeText(value string, maxRunes int) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, strings.TrimSpace(value))
	runes := []rune(value)
	if len(runes) > maxRunes {
		value = string(runes[:maxRunes])
	}
	return value
}

func randomSecret() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func (s *Service) getState(key string) (string, error) {
	var value string
	err := s.DB.QueryRow(`SELECT value FROM cve_validation_state WHERE key=?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

func (s *Service) setState(key, value string) error {
	now := s.now()
	_, err := s.DB.Exec(`INSERT INTO cve_validation_state(key,value,updated_at) VALUES(?,?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, key, value, now)
	return err
}

func intelColumns() string {
	return `cve_id,title,description,severity,cvss_score,cvss_vector,cvss_version,exploitation_status,
		kev,kev_due_date,epss_score,epss_percentile,cwe_ids_json,affected_products_json,references_json,sources_json,
		published_at,modified_at,last_synced_at,match_status,match_count,priority_score,priority_tier,created_at,updated_at`
}

func scanIntel(scanner interface{ Scan(...any) error }) (IntelRecord, error) {
	var record IntelRecord
	var kev int
	var cweJSON, productsJSON, refsJSON, sourcesJSON string
	var publishedAny, modifiedAny, syncedAny, createdAny, updatedAny any
	err := scanner.Scan(
		&record.CVEID, &record.Title, &record.Description, &record.Severity, &record.CVSSScore, &record.CVSSVector,
		&record.CVSSVersion, &record.ExploitationStatus, &kev, &record.KEVDueDate, &record.EPSSScore, &record.EPSSPercentile,
		&cweJSON, &productsJSON, &refsJSON, &sourcesJSON, &publishedAny, &modifiedAny, &syncedAny,
		&record.MatchStatus, &record.MatchCount, &record.PriorityScore, &record.PriorityTier, &createdAny, &updatedAny,
	)
	if err != nil {
		return record, err
	}
	record.KEV = kev != 0
	_ = json.Unmarshal([]byte(cweJSON), &record.CWEIDs)
	_ = json.Unmarshal([]byte(productsJSON), &record.AffectedProducts)
	_ = json.Unmarshal([]byte(refsJSON), &record.References)
	_ = json.Unmarshal([]byte(sourcesJSON), &record.Sources)
	record.PublishedAt = timePtrFromAny(publishedAny)
	record.ModifiedAt = timePtrFromAny(modifiedAny)
	record.LastSyncedAt = parseDBTime(syncedAny)
	record.CreatedAt = parseDBTime(createdAny)
	record.UpdatedAt = parseDBTime(updatedAny)
	if record.CWEIDs == nil {
		record.CWEIDs = []string{}
	}
	if record.AffectedProducts == nil {
		record.AffectedProducts = []AffectedProduct{}
	}
	if record.References == nil {
		record.References = []IntelReference{}
	}
	if record.Sources == nil {
		record.Sources = []string{}
	}
	return record, nil
}

func (s *Service) GetIntel(cveID string) (IntelRecord, error) {
	normalized, ok := NormalizeCVEID(cveID)
	if !ok {
		return IntelRecord{}, fmt.Errorf("%w: invalid CVE ID", ErrInvalid)
	}
	record, err := scanIntel(s.DB.QueryRow(`SELECT `+intelColumns()+` FROM cve_intel WHERE cve_id=?`, normalized))
	if errors.Is(err, sql.ErrNoRows) {
		return IntelRecord{}, ErrNotFound
	}
	return record, err
}

// upsertIntel merges incoming canonical records into the stored record,
// recomputes exploitation evidence and priority, and never downgrades newer
// enrichment data with empty values.
func (s *Service) upsertIntel(record IntelRecord) (IntelRecord, error) {
	normalizedID, ok := NormalizeCVEID(record.CVEID)
	if !ok {
		return IntelRecord{}, fmt.Errorf("%w: invalid CVE ID %q", ErrInvalid, record.CVEID)
	}
	record.CVEID = normalizedID
	now := s.now()
	existing, err := s.GetIntel(record.CVEID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return IntelRecord{}, err
	}
	if err == nil {
		record = mergeIntelRecords([]IntelRecord{existing, record})
	} else {
		record = mergeIntelRecords([]IntelRecord{record})
	}
	if record.Description == "" && record.Title != "" {
		record.Description = record.Title
	}
	record.ExploitationStatus = ComputeExploitationStatus(record)
	record.PriorityScore, record.PriorityTier = ComputePriorityScore(record)
	record.LastSyncedAt = now
	record.UpdatedAt = now
	if record.CreatedAt.IsZero() {
		record.CreatedAt = now
	}
	if record.MatchStatus == "" {
		record.MatchStatus = MatchStatusUnmatched
	}
	cweJSON, _ := json.Marshal(record.CWEIDs)
	productsJSON, _ := json.Marshal(record.AffectedProducts)
	refsJSON, _ := json.Marshal(record.References)
	sourcesJSON, _ := json.Marshal(record.Sources)
	_, err = s.DB.Exec(`INSERT INTO cve_intel (`+intelColumns()+`)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(cve_id) DO UPDATE SET
			title=excluded.title, description=excluded.description, severity=excluded.severity,
			cvss_score=excluded.cvss_score, cvss_vector=excluded.cvss_vector, cvss_version=excluded.cvss_version,
			exploitation_status=excluded.exploitation_status, kev=excluded.kev, kev_due_date=excluded.kev_due_date,
			epss_score=excluded.epss_score, epss_percentile=excluded.epss_percentile,
			cwe_ids_json=excluded.cwe_ids_json, affected_products_json=excluded.affected_products_json,
			references_json=excluded.references_json, sources_json=excluded.sources_json,
			published_at=excluded.published_at, modified_at=excluded.modified_at, last_synced_at=excluded.last_synced_at,
			priority_score=excluded.priority_score, priority_tier=excluded.priority_tier,
			updated_at=excluded.updated_at`,
		record.CVEID, record.Title, record.Description, record.Severity, record.CVSSScore, record.CVSSVector,
		record.CVSSVersion, record.ExploitationStatus, boolInt(record.KEV), record.KEVDueDate, record.EPSSScore,
		record.EPSSPercentile, string(cweJSON), string(productsJSON), string(refsJSON), string(sourcesJSON),
		dbTimeValuePtr(record.PublishedAt), dbTimeValuePtr(record.ModifiedAt), record.LastSyncedAt,
		record.MatchStatus, record.MatchCount, record.PriorityScore, record.PriorityTier, record.CreatedAt, record.UpdatedAt,
	)
	if err != nil {
		return IntelRecord{}, fmt.Errorf("upsert CVE intel: %w", err)
	}
	return s.GetIntel(record.CVEID)
}

func dbTimeValuePtr(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t.UTC()
}

func (s *Service) ListIntel(filter IntelFilter) (IntelPage, error) {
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
	if query := strings.TrimSpace(filter.Query); query != "" {
		pattern := "%" + strings.ToLower(query) + "%"
		where = append(where, `(LOWER(cve_id) LIKE ? OR LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(affected_products_json) LIKE ?)`)
		args = append(args, pattern, pattern, pattern, pattern)
	}
	if value := strings.TrimSpace(filter.PriorityTier); value != "" {
		where = append(where, "priority_tier = ?")
		args = append(args, strings.ToLower(value))
	}
	if value := strings.TrimSpace(filter.Severity); value != "" {
		where = append(where, "severity = ?")
		args = append(args, strings.ToLower(value))
	}
	if value := strings.TrimSpace(filter.Exploitation); value != "" {
		where = append(where, "exploitation_status = ?")
		args = append(args, strings.ToLower(value))
	}
	if value := strings.TrimSpace(filter.MatchStatus); value != "" {
		where = append(where, "match_status = ?")
		args = append(args, strings.ToLower(value))
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM cve_intel WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return IntelPage{}, err
	}
	queryArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	rows, err := s.DB.Query(`SELECT `+intelColumns()+` FROM cve_intel WHERE `+whereSQL+`
		ORDER BY CASE priority_tier WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
		priority_score DESC, COALESCE(modified_at, updated_at) DESC, cve_id ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return IntelPage{}, err
	}
	defer rows.Close()
	items := []IntelRecord{}
	for rows.Next() {
		record, scanErr := scanIntel(rows)
		if scanErr != nil {
			return IntelPage{}, scanErr
		}
		items = append(items, record)
	}
	if err = rows.Err(); err != nil {
		return IntelPage{}, err
	}
	return IntelPage{Items: items, Total: total, Offset: filter.Offset, Limit: filter.Limit, HasMore: filter.Offset+len(items) < total}, nil
}

func scanAssetMatch(scanner interface{ Scan(...any) error }) (AssetMatch, error) {
	var match AssetMatch
	var evidenceJSON string
	var createdAny, updatedAny any
	err := scanner.Scan(
		&match.CVEID, &match.AssetID, &match.ProjectID, &match.ProjectName, &match.AssetHost, &match.AssetIP,
		&match.AssetPort, &match.AssetProtocol, &match.AssetTitle, &match.AssetServer, &match.Criticality,
		&match.Environment, &match.Confidence, &evidenceJSON, &createdAny, &updatedAny,
	)
	if err != nil {
		return match, err
	}
	_ = json.Unmarshal([]byte(evidenceJSON), &match.Evidence)
	if match.Evidence == nil {
		match.Evidence = map[string]any{}
	}
	match.CreatedAt = parseDBTime(createdAny)
	match.UpdatedAt = parseDBTime(updatedAny)
	return match, nil
}

const assetMatchSelect = `SELECT m.cve_id,m.asset_id,m.project_id,COALESCE(p.name,''),COALESCE(a.host,''),COALESCE(a.ip,''),
	COALESCE(a.port,0),COALESCE(a.protocol,''),COALESCE(a.title,''),COALESCE(a.server,''),COALESCE(a.criticality,''),
	COALESCE(a.environment,''),m.confidence,m.match_evidence_json,m.created_at,m.updated_at
	FROM cve_asset_matches m LEFT JOIN assets a ON a.id=m.asset_id LEFT JOIN projects p ON p.id=m.project_id`

func (s *Service) ListAssetMatches(cveID string) ([]AssetMatch, error) {
	rows, err := s.DB.Query(assetMatchSelect+` WHERE m.cve_id=? ORDER BY m.confidence DESC, m.asset_id`, cveID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AssetMatch{}
	for rows.Next() {
		match, scanErr := scanAssetMatch(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, match)
	}
	return out, rows.Err()
}

func (s *Service) GetIntelDetail(cveID string) (IntelDetail, error) {
	record, err := s.GetIntel(cveID)
	if err != nil {
		return IntelDetail{}, err
	}
	matches, err := s.ListAssetMatches(record.CVEID)
	if err != nil {
		return IntelDetail{}, err
	}
	return IntelDetail{Intel: record, Assets: matches}, nil
}

func (s *Service) loadMatchAssets() ([]matchAsset, error) {
	rows, err := s.DB.Query(`SELECT a.id,COALESCE(a.project_id,''),COALESCE(p.name,''),COALESCE(a.host,''),
		COALESCE(a.ip,''),COALESCE(a.port,0),COALESCE(a.domain,''),COALESCE(a.protocol,''),COALESCE(a.title,''),
		COALESCE(a.server,''),COALESCE(a.business_system,''),COALESCE(a.department,''),COALESCE(a.environment,''),
		COALESCE(a.criticality,''),COALESCE(a.source_query,''),COALESCE(a.tags_json,'[]'),COALESCE(a.status,'active')
		FROM assets a LEFT JOIN projects p ON p.id=a.project_id
		WHERE LOWER(COALESCE(a.status,'active'))='active' AND COALESCE(p.status,'') <> 'archived'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []matchAsset{}
	for rows.Next() {
		var asset matchAsset
		var tagsJSON string
		if err := rows.Scan(&asset.ID, &asset.ProjectID, &asset.ProjectName, &asset.Host, &asset.IP, &asset.Port,
			&asset.Domain, &asset.Protocol, &asset.Title, &asset.Server, &asset.BusinessSystem, &asset.Department,
			&asset.Environment, &asset.Criticality, &asset.SourceQuery, &tagsJSON, &asset.Status); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tagsJSON), &asset.Tags)
		out = append(out, asset)
	}
	return out, rows.Err()
}

type MatchOutcome struct {
	MatchedCount    int    `json:"matched_count"`
	CreatedQueued   int    `json:"created_queued"`
	CreatedAwaiting int    `json:"created_awaiting"`
	LLMUsed         bool   `json:"llm_used"`
	LLMAdded        int    `json:"llm_added"`
	LLMConfirmed    int    `json:"llm_confirmed"`
	LLMRejected     int    `json:"llm_rejected"`
	LLMError        string `json:"llm_error,omitempty"`
}

// MatchIntel rematches one CVE against the active authorized asset inventory.
// Unmatched CVEs remain awareness records and are never queued.
func (s *Service) MatchIntel(ctx context.Context, cveID string) (MatchOutcome, error) {
	record, err := s.GetIntel(cveID)
	if err != nil {
		return MatchOutcome{}, err
	}
	assets, err := s.loadMatchAssets()
	if err != nil {
		return MatchOutcome{}, err
	}
	matches := matchAssetsForRecord(record, assets)
	outcome := MatchOutcome{}
	cfg := s.Config()
	if cfg.LLMMatchingEnabled {
		if advisor := s.matchAdvisor(); advisor != nil {
			assetsByID := make(map[string]matchAsset, len(assets))
			for _, asset := range assets {
				assetsByID[asset.ID] = asset
			}
			candidates := selectLLMCandidates(record, assets, matches, cfg.LLMMatchingMaxCandidates)
			modelCandidates := make([]MatchCandidate, 0, len(candidates))
			for _, asset := range candidates {
				modelCandidates = append(modelCandidates, matchCandidate(asset))
			}
			assessments, llmErr := advisor.AssessMatches(ctx, record, modelCandidates)
			if llmErr != nil {
				outcome.LLMError = llmErr.Error()
				s.Logger.Warn("LLM-assisted CVE matching failed; keeping deterministic matches",
					zap.String("cve_id", record.CVEID), zap.Error(llmErr))
			} else {
				matches, outcome.LLMConfirmed, outcome.LLMRejected, outcome.LLMAdded =
					mergeLLMAssessments(matches, assessments, assetsByID)
				outcome.LLMUsed = true
			}
		} else {
			outcome.LLMError = "LLM matching is enabled but no AI model channel is configured"
		}
	}
	now := s.now()
	tx, err := s.DB.Begin()
	if err != nil {
		return MatchOutcome{}, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM cve_asset_matches WHERE cve_id=?`, record.CVEID); err != nil {
		return MatchOutcome{}, err
	}
	assetByID := map[string]matchAsset{}
	for _, asset := range assets {
		assetByID[asset.ID] = asset
	}
	for _, match := range matches {
		asset := assetByID[match.AssetID]
		evidenceJSON, _ := json.Marshal(match.Evidence)
		if _, err = tx.Exec(`INSERT INTO cve_asset_matches(cve_id,asset_id,project_id,confidence,match_evidence_json,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?)`, record.CVEID, match.AssetID, asset.ProjectID, match.Confidence, string(evidenceJSON), now, now); err != nil {
			return MatchOutcome{}, err
		}
	}
	status := MatchStatusUnmatched
	if len(matches) > 0 {
		status = MatchStatusMatched
	}
	if _, err = tx.Exec(`UPDATE cve_intel SET match_status=?, match_count=?, updated_at=? WHERE cve_id=?`,
		status, len(matches), now, record.CVEID); err != nil {
		return MatchOutcome{}, err
	}
	if err = tx.Commit(); err != nil {
		return MatchOutcome{}, err
	}
	outcome.MatchedCount = len(matches)
	record.MatchStatus = status
	record.MatchCount = len(matches)
	for index, match := range matches {
		if index >= cfg.MaxTargetsPerCVE {
			break
		}
		asset := assetByID[match.AssetID]
		created, queued, createErr := s.createAutoValidation(record, asset, cfg)
		if createErr != nil {
			return outcome, createErr
		}
		if created {
			if queued {
				outcome.CreatedQueued++
			} else {
				outcome.CreatedAwaiting++
			}
		}
	}
	return outcome, nil
}

type SyncProgress struct {
	SourceCounts map[string]int
	Errors       []string
}

func (s *Service) recordSyncRun(run SyncRun) error {
	sourceJSON, _ := json.Marshal(run.SourceCounts)
	errorsJSON, _ := json.Marshal(run.Errors)
	// The run row is written once at start (status running) and again at finish
	// with the same ID, so the final write must upsert rather than insert.
	_, err := s.DB.Exec(`INSERT INTO cve_validation_sync_runs
		(id,started_at,finished_at,status,triggered_by,fetched,upserted,matched,queued,awaiting_approval,source_counts_json,errors_json)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			finished_at=excluded.finished_at, status=excluded.status, fetched=excluded.fetched,
			upserted=excluded.upserted, matched=excluded.matched, queued=excluded.queued,
			awaiting_approval=excluded.awaiting_approval, source_counts_json=excluded.source_counts_json,
			errors_json=excluded.errors_json`,
		run.ID, run.StartedAt, dbTimeValuePtr(run.FinishedAt), run.Status, run.TriggeredBy, run.Fetched, run.Upserted,
		run.Matched, run.Queued, run.AwaitingApproval, string(sourceJSON), string(errorsJSON))
	return err
}

func scanSyncRun(scanner interface{ Scan(...any) error }) (SyncRun, error) {
	var run SyncRun
	var finishedAny any
	var sourceJSON, errorsJSON string
	err := scanner.Scan(&run.ID, &run.StartedAt, &finishedAny, &run.Status, &run.TriggeredBy, &run.Fetched,
		&run.Upserted, &run.Matched, &run.Queued, &run.AwaitingApproval, &sourceJSON, &errorsJSON)
	if err != nil {
		return run, err
	}
	run.StartedAt = parseDBTime(run.StartedAt)
	run.FinishedAt = timePtrFromAny(finishedAny)
	_ = json.Unmarshal([]byte(sourceJSON), &run.SourceCounts)
	_ = json.Unmarshal([]byte(errorsJSON), &run.Errors)
	if run.SourceCounts == nil {
		run.SourceCounts = map[string]int{}
	}
	if run.Errors == nil {
		run.Errors = []string{}
	}
	return run, nil
}

func (s *Service) listSyncRuns(limit int) ([]SyncRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.Query(`SELECT id,started_at,finished_at,status,triggered_by,fetched,upserted,matched,queued,awaiting_approval,source_counts_json,errors_json
		FROM cve_validation_sync_runs ORDER BY started_at DESC, id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SyncRun{}
	for rows.Next() {
		run, scanErr := scanSyncRun(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

// Sync fetches vulnerability intelligence from canonical sources, enriches it,
// matches active assets, and queues validation requests according to policy.
func (s *Service) Sync(ctx context.Context, req SyncRequest) (SyncResult, error) {
	cfg := s.Config()
	if !cfg.Enabled {
		return SyncResult{}, ErrDisabled
	}
	limit := req.Limit
	if limit <= 0 || limit > cfg.MaxItemsPerSync {
		limit = cfg.MaxItemsPerSync
	}
	if limit > 100 {
		limit = 100
	}
	startedAt := s.now()
	run := SyncRun{
		ID: "csync:" + uuid.NewString(), StartedAt: startedAt, Status: "running",
		TriggeredBy: sanitizeText(req.TriggeredBy, 80), SourceCounts: map[string]int{}, Errors: []string{},
	}
	if run.TriggeredBy == "" {
		run.TriggeredBy = "manual"
	}
	if err := s.recordSyncRun(run); err != nil {
		return SyncResult{}, err
	}
	finish := func(status string) (SyncResult, error) {
		run.Status = status
		finished := s.now()
		run.FinishedAt = &finished
		if err := s.recordSyncRun(run); err != nil {
			return SyncResult{}, err
		}
		if status == "completed" || run.Upserted > 0 {
			_ = s.setState("last_successful_sync_at", finished.Format(time.RFC3339Nano))
		}
		return SyncResult{
			RunID: run.ID, Status: run.Status, StartedAt: run.StartedAt, FinishedAt: finished,
			Fetched: run.Fetched, Upserted: run.Upserted, Matched: run.Matched, Queued: run.Queued,
			AwaitingApproval: run.AwaitingApproval, SourceCounts: run.SourceCounts, Errors: run.Errors,
		}, nil
	}
	fetcher := NewFetcher(cfg, s.FetchClient)
	recordsByID := map[string]IntelRecord{}
	addRecords := func(records []IntelRecord, source string, count int) {
		if count > 0 || len(records) > 0 {
			run.SourceCounts[source] += count
		}
		for _, record := range records {
			if record.CVEID == "" {
				continue
			}
			if existing, ok := recordsByID[record.CVEID]; ok {
				recordsByID[record.CVEID] = mergeIntelRecords([]IntelRecord{existing, record})
			} else {
				recordsByID[record.CVEID] = record
			}
		}
	}
	if len(req.CVEIDs) > 0 {
		seen := map[string]bool{}
		for _, rawID := range req.CVEIDs {
			id, ok := NormalizeCVEID(rawID)
			if !ok {
				run.Errors = append(run.Errors, fmt.Sprintf("invalid CVE ID: %s", sanitizeText(rawID, 40)))
				continue
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			if len(seen) > limit {
				break
			}
			found := false
			if record, err := fetcher.FetchCVEOrg(ctx, id); err == nil {
				addRecords([]IntelRecord{record}, "cve_org", 1)
				found = true
			} else {
				run.Errors = append(run.Errors, fmt.Sprintf("CVE.org %s: %v", id, err))
			}
			if record, err := fetcher.FetchNVDByID(ctx, id); err == nil {
				addRecords([]IntelRecord{record}, "nvd", 1)
				found = true
			} else {
				run.Errors = append(run.Errors, fmt.Sprintf("NVD %s: %v", id, err))
			}
			if record, err := fetcher.FetchCIRCLByID(ctx, id); err == nil {
				addRecords([]IntelRecord{record}, "cve_circl", 1)
				found = true
			} else {
				run.Errors = append(run.Errors, fmt.Sprintf("cve.circl.lu %s: %v", id, err))
			}
			if !found {
				run.Errors = append(run.Errors, fmt.Sprintf("no source returned data for %s", id))
			}
		}
	} else {
		until := s.now()
		since := until.Add(-time.Duration(cfg.InitialLookbackHours) * time.Hour)
		if raw, _ := s.getState("last_successful_sync_at"); raw != "" {
			if parsed := parseDBTimeString(raw); !parsed.IsZero() {
				since = parsed.Add(-time.Hour)
				if since.After(until) {
					since = until.Add(-time.Hour)
				}
			}
		}
		if records, err := fetcher.FetchCIRCLLatest(ctx, limit); err == nil {
			addRecords(records, "cve_circl", len(records))
		} else {
			run.Errors = append(run.Errors, fmt.Sprintf("cve.circl.lu latest: %v", err))
		}
		if records, err := fetcher.FetchNVDRecent(ctx, since, until, limit); err == nil {
			addRecords(records, "nvd", len(records))
		} else {
			run.Errors = append(run.Errors, fmt.Sprintf("NVD recent: %v", err))
		}
		discovered := make([]string, 0, len(recordsByID))
		for id := range recordsByID {
			discovered = append(discovered, id)
		}
		if len(discovered) > limit {
			// Prefer the most recently modified records when discovery returns
			// more CVEs than the per-sync budget.
			sortIntIDsByRecency(discovered, recordsByID)
			discovered = discovered[:limit]
		}
		for _, id := range discovered {
			record, err := fetcher.FetchCVEOrg(ctx, id)
			if err != nil {
				run.Errors = append(run.Errors, fmt.Sprintf("CVE.org %s: %v", id, err))
				continue
			}
			addRecords([]IntelRecord{record}, "cve_org", 1)
		}
	}

	// Optional enrichment feeds are authoritative for exploitation evidence.
	if len(recordsByID) > 0 {
		if kevMap, err := fetcher.FetchKEV(ctx); err != nil {
			run.Errors = append(run.Errors, fmt.Sprintf("KEV feed: %v", err))
		} else {
			run.SourceCounts["kev"] = len(kevMap)
			for id, kev := range kevMap {
				record, found := recordsByID[id]
				if !found {
					if existing, getErr := s.GetIntel(id); getErr == nil {
						record = existing
						found = true
					}
				}
				if !found {
					continue
				}
				record.KEV = true
				record.KEVDueDate = strings.TrimSpace(kev.DueDate)
				if len(record.AffectedProducts) == 0 && (kev.Vendor != "" || kev.Product != "") {
					record.AffectedProducts = append(record.AffectedProducts, AffectedProduct{Vendor: kev.Vendor, Product: kev.Product})
				}
				if record.Title == "" {
					record.Title = summarizeTitle(kev.Description)
				}
				recordsByID[id] = record
			}
		}
		ids := make([]string, 0, len(recordsByID))
		for id := range recordsByID {
			ids = append(ids, id)
		}
		if epssMap, err := fetcher.FetchEPSS(ctx, ids); err != nil {
			run.Errors = append(run.Errors, fmt.Sprintf("EPSS: %v", err))
		} else {
			run.SourceCounts["epss"] = len(epssMap)
			for id, score := range epssMap {
				if record, ok := recordsByID[id]; ok {
					record.EPSSScore = score.Score
					record.EPSSPercentile = score.Percentile
					recordsByID[id] = record
				}
			}
		}
	}
	if len(recordsByID) == 0 {
		status := "completed"
		if len(run.Errors) > 0 {
			status = "failed"
		}
		return finish(status)
	}
	// Process a deterministic order so queue creation is reproducible.
	ids := make([]string, 0, len(recordsByID))
	for id := range recordsByID {
		ids = append(ids, id)
	}
	sortIntIDsByRecency(ids, recordsByID)
	if len(ids) > limit {
		ids = ids[:limit]
	}
	run.Fetched = len(ids)
	for _, id := range ids {
		record, err := s.upsertIntel(recordsByID[id])
		if err != nil {
			run.Errors = append(run.Errors, fmt.Sprintf("upsert %s: %v", id, err))
			continue
		}
		run.Upserted++
		// KEV updates may target existing intel records outside this sync's ID set.
		if record.KEV && record.ExploitationStatus != ExploitationActive {
			record.ExploitationStatus = ComputeExploitationStatus(record)
			record.PriorityScore, record.PriorityTier = ComputePriorityScore(record)
		}
		outcome, matchErr := s.MatchIntel(ctx, record.CVEID)
		if matchErr != nil {
			run.Errors = append(run.Errors, fmt.Sprintf("match %s: %v", id, matchErr))
			continue
		}
		if outcome.MatchedCount > 0 {
			run.Matched++
		}
		run.Queued += outcome.CreatedQueued
		run.AwaitingApproval += outcome.CreatedAwaiting
	}
	status := "completed"
	if run.Upserted == 0 && len(run.Errors) > 0 {
		status = "failed"
	}
	return finish(status)
}

func sortIntIDsByRecency(ids []string, records map[string]IntelRecord) {
	// Small slice, deterministic insertion sort avoids extra imports and
	// keeps ordering stable for equal timestamps.
	for i := 1; i < len(ids); i++ {
		for j := i; j > 0; j-- {
			left, right := records[ids[j-1]], records[ids[j]]
			leftTime := left.ModifiedAt
			if leftTime == nil {
				leftTime = left.PublishedAt
			}
			rightTime := right.ModifiedAt
			if rightTime == nil {
				rightTime = right.PublishedAt
			}
			swap := false
			if leftTime == nil && rightTime != nil {
				swap = true
			} else if leftTime != nil && rightTime != nil && rightTime.After(*leftTime) {
				swap = true
			} else if (leftTime == nil) == (rightTime == nil) && ids[j] < ids[j-1] {
				swap = true
			}
			if !swap {
				break
			}
			ids[j-1], ids[j] = ids[j], ids[j-1]
		}
	}
}

func parseInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}
