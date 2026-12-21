package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"cyberstrike-ai/internal/audit"
	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/cvevalidation"
	"cyberstrike-ai/internal/database"
	"cyberstrike-ai/internal/openai"
	"cyberstrike-ai/internal/security"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CVEValidationHandler struct {
	db       *database.DB
	logger   *zap.Logger
	audit    *audit.Service
	service  *cvevalidation.Service
	snapshot func() (*config.Config, error)
	syncMu   sync.Mutex
	syncing  bool
}

func NewCVEValidationHandler(db *database.DB, logger *zap.Logger) *CVEValidationHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &CVEValidationHandler{db: db, logger: logger}
}

func (h *CVEValidationHandler) SetAudit(service *audit.Service) {
	h.audit = service
}

// InitCVEValidation wires the service to the live configuration snapshot and
// installs immutable-action triggers. No outbound request occurs at startup.
func (h *CVEValidationHandler) InitCVEValidation(snapshot func() (*config.Config, error)) error {
	if h == nil || h.db == nil {
		return errors.New("CVE validation requires a database")
	}
	h.snapshot = snapshot
	service := cvevalidation.NewService(h.db, h.logger)
	if snapshot != nil {
		if cfg, err := snapshot(); err == nil && cfg != nil {
			h.applyCVEConfig(service, cfg)
		}
	}
	if err := service.EnsureSchema(); err != nil {
		return err
	}
	_, _ = service.PurgeExpired()
	h.service = service
	return nil
}

// applyCVEConfig pushes the live CVE validation section and the optional LLM
// matching advisor into the service. The advisor uses the default AI channel;
// when no usable channel exists, matching stays deterministic.
func (h *CVEValidationHandler) applyCVEConfig(service *cvevalidation.Service, cfg *config.Config) {
	if service == nil || cfg == nil {
		return
	}
	cveCfg := cfg.CVEValidation.Normalize()
	service.SetConfig(cveCfg)
	var advisor cvevalidation.MatchAdvisor
	if cveCfg.LLMMatchingEnabled {
		if oa, _, ok := cfg.ResolveAIChannel(""); ok &&
			strings.TrimSpace(oa.APIKey) != "" && strings.TrimSpace(oa.Model) != "" {
			advisor = cvevalidation.NewLLMMatchAdvisor(openai.NewClient(&oa, nil, h.logger), oa.Model, cveCfg.LLMMatchingMaxCandidates)
		}
	}
	service.SetMatchAdvisor(advisor)
}

func (h *CVEValidationHandler) Service() *cvevalidation.Service {
	if h == nil {
		return nil
	}
	return h.service
}

func (h *CVEValidationHandler) syncConfig() config.CVEValidationConfig {
	if h == nil || h.service == nil {
		return config.CVEValidationConfig{ProcessingDelaySeconds: 300}.Normalize()
	}
	if h.snapshot != nil {
		if cfg, err := h.snapshot(); err == nil && cfg != nil {
			h.applyCVEConfig(h.service, cfg)
		}
	}
	return h.service.Config()
}

func cveSessionUser(c *gin.Context) string {
	if session, ok := security.CurrentSession(c); ok {
		return session.UserID
	}
	return ""
}

func cveError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, cvevalidation.ErrDisabled):
		c.JSON(http.StatusForbidden, gin.H{"error": "CVE-driven validation is disabled"})
	case errors.Is(err, cvevalidation.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	case errors.Is(err, cvevalidation.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, cvevalidation.ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, cvevalidation.ErrSourceAuth):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid detection source credentials"})
	case errors.Is(err, cvevalidation.ErrLimit):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "CVE validation operation failed"})
	}
}

func (h *CVEValidationHandler) requireService(c *gin.Context) bool {
	if h == nil || h.service == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "CVE validation is unavailable"})
		return false
	}
	return true
}

func cveJSONBody(c *gin.Context, out any) bool {
	if c.Request.ContentLength == 0 {
		return true
	}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 512<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON body"})
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON body"})
		return false
	}
	return true
}

func (h *CVEValidationHandler) Overview(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	overview, err := h.service.Overview()
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, overview)
}

func (h *CVEValidationHandler) ListIntel(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	offset, _ := strconv.Atoi(c.Query("offset"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.service.ListIntel(cvevalidation.IntelFilter{
		Query: c.Query("q"), PriorityTier: c.Query("priority_tier"), Severity: c.Query("severity"),
		Exploitation: c.Query("exploitation_status"), MatchStatus: c.Query("match_status"), Offset: offset, Limit: limit,
	})
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *CVEValidationHandler) GetIntel(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	detail, err := h.service.GetIntelDetail(c.Param("cveId"))
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *CVEValidationHandler) RematchIntel(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	cveID := c.Param("cveId")
	outcome, err := h.service.MatchIntel(c.Request.Context(), cveID)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "rematch_intel", "Rematch CVE against authorized asset inventory", "cve_intel", cveID, gin.H{
			"matched_count": outcome.MatchedCount, "queued": outcome.CreatedQueued, "awaiting_approval": outcome.CreatedAwaiting,
			"llm_used": outcome.LLMUsed, "llm_added": outcome.LLMAdded, "llm_confirmed": outcome.LLMConfirmed, "llm_rejected": outcome.LLMRejected,
		})
	}
	c.JSON(http.StatusOK, outcome)
}

func (h *CVEValidationHandler) Sync(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var request cvevalidation.SyncRequest
	if !cveJSONBody(c, &request) {
		return
	}
	// One sync at a time: the scheduled worker and manual runs share this guard
	// so concurrent ingestion cannot interleave source state or run records.
	h.syncMu.Lock()
	if h.syncing {
		h.syncMu.Unlock()
		c.JSON(http.StatusConflict, gin.H{"error": "A CVE intelligence sync is already running"})
		return
	}
	h.syncing = true
	h.syncMu.Unlock()
	defer func() {
		h.syncMu.Lock()
		h.syncing = false
		h.syncMu.Unlock()
	}()
	request.TriggeredBy = cveSessionUser(c)
	if request.TriggeredBy == "" {
		request.TriggeredBy = "operator"
	}
	result, err := h.service.Sync(c.Request.Context(), request)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "sync_intel", "Ingest CVE intelligence and match authorized assets", "cve_intel", "", gin.H{
			"run_id": result.RunID, "status": result.Status, "fetched": result.Fetched, "upserted": result.Upserted,
			"matched": result.Matched, "queued": result.Queued, "awaiting_approval": result.AwaitingApproval,
		})
	}
	c.JSON(http.StatusOK, result)
}

func parseLimitOffset(c *gin.Context) (int, int) {
	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 {
		offset = 0
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	return offset, limit
}

func (h *CVEValidationHandler) ListValidations(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	offset, limit := parseLimitOffset(c)
	page, err := h.service.ListValidations(cvevalidation.ValidationFilter{
		Status: c.Query("status"), CVEID: c.Query("cve_id"), AssetID: c.Query("asset_id"), Mode: c.Query("mode"),
		Verdict: c.Query("verdict"), RequestSource: c.Query("request_source"), Offset: offset, Limit: limit,
	})
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *CVEValidationHandler) CreateValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var input cvevalidation.CreateValidationInput
	if !cveJSONBody(c, &input) {
		return
	}
	input.OwnerUserID = cveSessionUser(c)
	created, err := h.service.CreateManualValidation(input)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "create_validation", "Create manual CVE validation request", "cve_validation", created.ID, gin.H{
			"cve_id": created.CVEID, "asset_id": created.AssetID, "mode": created.Mode, "status": created.Status,
		})
	}
	c.JSON(http.StatusCreated, gin.H{"request": created})
}

func (h *CVEValidationHandler) GetValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	detail, err := h.service.GetValidationDetail(c.Param("id"))
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *CVEValidationHandler) ApproveValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	updated, err := h.service.ApproveValidation(c.Param("id"), cveSessionUser(c))
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "approve_validation", "Approve queued CVE validation request", "cve_validation", updated.ID, gin.H{
			"cve_id": updated.CVEID, "asset_id": updated.AssetID, "windows_start_hour_utc": updated.WindowStartHourUTC, "window_end_hour_utc": updated.WindowEndHourUTC,
		})
	}
	c.JSON(http.StatusOK, gin.H{"request": updated})
}

func (h *CVEValidationHandler) RejectValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if !cveJSONBody(c, &body) {
		return
	}
	updated, err := h.service.RejectValidation(c.Param("id"), cveSessionUser(c), body.Reason)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "reject_validation", "Reject CVE validation request", "cve_validation", updated.ID, gin.H{
			"cve_id": updated.CVEID, "reason": updated.RejectionReason,
		})
	}
	c.JSON(http.StatusOK, gin.H{"request": updated})
}

func (h *CVEValidationHandler) CancelValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	updated, err := h.service.CancelValidation(c.Param("id"), cveSessionUser(c))
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "cancel_validation", "Cancel CVE validation request", "cve_validation", updated.ID, gin.H{"cve_id": updated.CVEID})
	}
	c.JSON(http.StatusOK, gin.H{"request": updated})
}

func (h *CVEValidationHandler) RetestValidation(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var body struct {
		GapID string `json:"gap_id"`
	}
	if !cveJSONBody(c, &body) {
		return
	}
	created, err := h.service.CreateRetestValidation(c.Param("id"), body.GapID, cveSessionUser(c))
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "retest_validation", "Queue one-click validation retest", "cve_validation", created.ID, gin.H{
			"retest_of": created.RetestOf, "cve_id": created.CVEID, "gap_id": body.GapID,
		})
	}
	c.JSON(http.StatusCreated, gin.H{"request": created})
}

func (h *CVEValidationHandler) ListSources(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	cfg := h.syncConfig()
	if c.Request.Method == http.MethodGet {
		if !cfg.Enabled {
			c.JSON(http.StatusOK, gin.H{"enabled": false, "sources": []cvevalidation.DetectionSource{}})
			return
		}
		sources, err := h.service.ListDetectionSources()
		if err != nil {
			cveError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"enabled": true, "sources": sources})
		return
	}
	if !cfg.Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var input cvevalidation.DetectionSourceInput
	if !cveJSONBody(c, &input) {
		return
	}
	created, err := h.service.CreateDetectionSource(cveSessionUser(c), input)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "create_detection_source", "Create defensive detection webhook source", "cve_detection_source", created.ID, gin.H{
			"kind": created.Kind, "name": created.Name, "coverage": created.Coverage,
		})
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusCreated, gin.H{
		"source": created.DetectionSource, "token": created.Token,
		"signing_secret": created.SigningSecret, "webhook_path": created.WebhookPath,
	})
}

func (h *CVEValidationHandler) DetectionSource(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	sourceID := c.Param("id")
	switch c.Request.Method {
	case http.MethodPut:
		var input cvevalidation.DetectionSourceInput
		if !cveJSONBody(c, &input) {
			return
		}
		updated, err := h.service.UpdateDetectionSource(sourceID, input)
		if err != nil {
			cveError(c, err)
			return
		}
		if h.audit != nil {
			h.audit.RecordOK(c, "cve_validation", "update_detection_source", "Update defensive detection webhook source", "cve_detection_source", sourceID, gin.H{"enabled": updated.Enabled})
		}
		c.JSON(http.StatusOK, gin.H{"source": updated})
	case http.MethodDelete:
		if !cveJSONBody(c, nil) {
			return
		}
		if err := h.service.DeleteDetectionSource(sourceID); err != nil {
			cveError(c, err)
			return
		}
		if h.audit != nil {
			h.audit.RecordOK(c, "cve_validation", "delete_detection_source", "Delete defensive detection webhook source", "cve_detection_source", sourceID, nil)
		}
		c.JSON(http.StatusOK, gin.H{"deleted": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Method not allowed"})
	}
}

func (h *CVEValidationHandler) RotateDetectionSource(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	if !cveJSONBody(c, nil) {
		return
	}
	sourceID := c.Param("id")
	created, err := h.service.RotateDetectionSource(sourceID)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "rotate_detection_source", "Rotate defensive detection webhook credentials", "cve_detection_source", sourceID, nil)
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{
		"source": created.DetectionSource, "token": created.Token,
		"signing_secret": created.SigningSecret, "webhook_path": created.WebhookPath,
	})
}

func (h *CVEValidationHandler) TestDetectionSource(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	sourceID := c.Param("id")
	var body struct {
		Sample *cvevalidation.DetectionEventInput `json:"sample"`
	}
	if !cveJSONBody(c, &body) {
		return
	}
	sample := cvevalidation.DetectionEventInput{
		ExternalID: "local-test", Status: "fired", Disposition: "detected", Severity: "medium",
		Rule:        cvevalidation.DetectionRule{ID: "local-test-rule", Name: "Local validation test"},
		Observables: cvevalidation.DetectionObservables{Marker: "local-test-marker"},
		Message:     "Local sample validation only", FiredAt: time.Now().UTC(),
	}
	if body.Sample != nil {
		sample = *body.Sample
		if sample.FiredAt.IsZero() {
			sample.FiredAt = time.Now().UTC()
		}
	}
	// Reuse ingestion normalization without touching the database or making an
	// outbound request by validating through a temporary dry-run copy.
	if err := cvevalidation.ValidateDetectionEventSample(sample); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid": true, "ingested": false, "source_id": sourceID, "sample": sample,
		"headers": []string{"Authorization: Bearer <token>", "X-CSAI-Timestamp: <unix-seconds>", "X-CSAI-Signature: sha256=<hmac>"},
		"note":    "Validated locally. No outbound request was made and no event was stored.",
	})
}

func (h *CVEValidationHandler) Events(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	cfg := h.syncConfig()
	if !cfg.Enabled {
		c.JSON(http.StatusOK, cvevalidation.DetectionEventPage{Events: []cvevalidation.DetectionEvent{}})
		return
	}
	offset, limit := parseLimitOffset(c)
	page, err := h.service.ListDetectionEvents(cvevalidation.DetectionEventFilter{
		SourceID: c.Query("source_id"), Status: c.Query("status"), Offset: offset, Limit: limit,
	})
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *CVEValidationHandler) Gaps(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	offset, limit := parseLimitOffset(c)
	page, err := h.service.ListGaps(cvevalidation.GapFilter{
		Status: c.Query("status"), CVEID: c.Query("cve_id"), ProjectID: c.Query("project_id"), Offset: offset, Limit: limit,
	})
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *CVEValidationHandler) Gap(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	var input cvevalidation.GapUpdateInput
	if !cveJSONBody(c, &input) {
		return
	}
	updated, err := h.service.UpdateGap(c.Param("id"), input)
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "update_gap", "Update control gap follow-up status", "cve_validation_gap", updated.ID, gin.H{
			"status": updated.Status, "retest_validation_id": updated.RetestValidationID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"gap": updated})
}

func (h *CVEValidationHandler) RetestGap(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	if !h.syncConfig().Enabled {
		cveError(c, cvevalidation.ErrDisabled)
		return
	}
	if !cveJSONBody(c, nil) {
		return
	}
	gapID := c.Param("id")
	created, err := h.service.CreateRetestValidation("", gapID, cveSessionUser(c))
	if err != nil {
		cveError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "cve_validation", "retest_gap", "Queue one-click gap retest", "cve_validation", created.ID, gin.H{
			"gap_id": gapID, "retest_of": created.RetestOf, "cve_id": created.CVEID,
		})
	}
	c.JSON(http.StatusCreated, gin.H{"request": created})
}

func (h *CVEValidationHandler) Report(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	report, err := h.service.BuildReport()
	if err != nil {
		cveError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

func (h *CVEValidationHandler) ReportMarkdown(c *gin.Context) {
	if !h.requireService(c) {
		return
	}
	h.syncConfig()
	report, err := h.service.BuildReport()
	if err != nil {
		cveError(c, err)
		return
	}
	c.Header("Content-Type", "text/markdown; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="cve-validation-report.md"`)
	c.String(http.StatusOK, cvevalidation.BuildMarkdownReport(report))
}

func (h *CVEValidationHandler) Webhook(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h == nil || h.service == nil || h.db == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	cfg := h.syncConfig()
	if !cfg.Enabled {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	sourceID := c.Param("sourceId")
	token := ""
	if auth := strings.TrimSpace(c.GetHeader("Authorization")); strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		token = strings.TrimSpace(auth[7:])
	}
	if token == "" {
		token = strings.TrimSpace(c.GetHeader("X-CSAI-Webhook-Token"))
	}
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing webhook credentials"})
		return
	}
	source, err := h.service.AuthenticateDetectionSourceToken(sourceID, token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook credentials"})
		return
	}
	if !h.service.AllowWebhook(source.ID, cfg.WebhookRateLimitPerMinute) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Webhook rate limit exceeded"})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, cfg.WebhookMaxBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Webhook payload is too large"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not read webhook payload"})
		return
	}
	if err = h.service.VerifyDetectionSignature(source, c.GetHeader("X-CSAI-Signature"), c.GetHeader("X-CSAI-Timestamp"), body); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook credentials"})
		return
	}
	var input cvevalidation.DetectionEventInput
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		h.service.RecordDetectionSourceError(sourceID, "invalid JSON webhook envelope")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook JSON envelope"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook JSON envelope"})
		return
	}
	event, err := h.service.IngestDetectionEvent(source, input, body)
	if err != nil {
		if errors.Is(err, cvevalidation.ErrInvalid) {
			h.service.RecordDetectionSourceError(sourceID, err.Error())
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not store detection event"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": true, "event_id": event.ID, "status": event.Status})
}

// StartWorker processes approved validation runs and due correlations every
// five seconds. Scheduled intelligence ingestion runs at the configured
// interval when enabled; failures stay non-fatal and are recorded in sync runs.
func (h *CVEValidationHandler) StartWorker(ctx context.Context) {
	if h == nil || h.service == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		var lastAutoSync time.Time
		var lastPurge time.Time
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cfg := h.syncConfig()
				if !cfg.Enabled {
					continue
				}
				_, _ = h.service.ProcessDue(ctx)
				// Retention is enforced hourly while the worker runs; startup also purges once.
				if lastPurge.IsZero() || time.Since(lastPurge) >= time.Hour {
					lastPurge = time.Now()
					_, _ = h.service.PurgeExpired()
				}
				if !cfg.IngestionEnabled {
					continue
				}
				interval := time.Duration(cfg.SyncIntervalMinutes) * time.Minute
				if !lastAutoSync.IsZero() && time.Since(lastAutoSync) < interval {
					continue
				}
				h.syncMu.Lock()
				if h.syncing {
					h.syncMu.Unlock()
					continue
				}
				h.syncing = true
				lastAutoSync = time.Now()
				h.syncMu.Unlock()
				go func() {
					defer func() {
						h.syncMu.Lock()
						h.syncing = false
						h.syncMu.Unlock()
					}()
					if _, err := h.service.Sync(ctx, cvevalidation.SyncRequest{TriggeredBy: "scheduler"}); err != nil && h.logger != nil {
						h.logger.Warn("Scheduled CVE intelligence sync failed", zap.Error(err))
					}
				}()
			}
		}
	}()
}

// RegisterRoutes mounts webhook and authenticated operator routes.
func (h *CVEValidationHandler) RegisterRoutes(protected *gin.RouterGroup, api *gin.RouterGroup, initialConfig config.CVEValidationConfig) {
	if h == nil || h.service == nil {
		return
	}
	limit := initialConfig.Normalize().WebhookRateLimitPerMinute * 4
	if limit < 120 {
		limit = 120
	}
	webhookRL := security.NewRateLimiter(limit, time.Minute)
	api.POST("/webhooks/cve-validation/:sourceId", MaintenanceGate(), security.RateLimitMiddleware(webhookRL), h.Webhook)

	protected.GET("/cve-validation/overview", h.Overview)
	protected.GET("/cve-validation/intel", h.ListIntel)
	protected.GET("/cve-validation/intel/:cveId", h.GetIntel)
	protected.POST("/cve-validation/intel/:cveId/rematch", h.RematchIntel)
	protected.POST("/cve-validation/sync", h.Sync)
	protected.GET("/cve-validation/validations", h.ListValidations)
	protected.POST("/cve-validation/validations", h.CreateValidation)
	protected.GET("/cve-validation/validations/:id", h.GetValidation)
	protected.POST("/cve-validation/validations/:id/approve", h.ApproveValidation)
	protected.POST("/cve-validation/validations/:id/reject", h.RejectValidation)
	protected.POST("/cve-validation/validations/:id/cancel", h.CancelValidation)
	protected.POST("/cve-validation/validations/:id/retest", h.RetestValidation)
	protected.GET("/cve-validation/sources", h.ListSources)
	protected.POST("/cve-validation/sources", h.ListSources)
	protected.PUT("/cve-validation/sources/:id", h.DetectionSource)
	protected.DELETE("/cve-validation/sources/:id", h.DetectionSource)
	protected.POST("/cve-validation/sources/:id/rotate", h.RotateDetectionSource)
	protected.POST("/cve-validation/sources/:id/test", h.TestDetectionSource)
	protected.GET("/cve-validation/events", h.Events)
	protected.GET("/cve-validation/gaps", h.Gaps)
	protected.PUT("/cve-validation/gaps/:id", h.Gap)
	protected.POST("/cve-validation/gaps/:id/retest", h.RetestGap)
	protected.GET("/cve-validation/report", h.Report)
	protected.GET("/cve-validation/report.md", h.ReportMarkdown)
}
