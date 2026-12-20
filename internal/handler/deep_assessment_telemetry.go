package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/deepassessment"
	"cyberstrike-ai/internal/security"
	"github.com/gin-gonic/gin"
)

// syncPurpleTeamConfig keeps the store's in-memory correlation settings in
// sync with the live configuration snapshot when available.
func (h *AgentHandler) syncPurpleTeamConfig() config.PurpleTeamConfig {
	if h != nil && h.deepAssessments != nil && h.deepAssessments.Store != nil && h.deepAssessmentRuntime != nil && h.deepAssessmentRuntime.snapshot != nil {
		if cfg, err := h.deepAssessmentRuntime.snapshot(); err == nil && cfg != nil {
			h.deepAssessments.Store.SetPurpleTeamConfig(cfg.PurpleTeam)
		}
	}
	if h == nil || h.deepAssessments == nil || h.deepAssessments.Store == nil {
		return config.PurpleTeamConfig{}.Normalize()
	}
	return h.deepAssessments.Store.PurpleTeamConfig()
}

func deepTelemetryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	case errors.Is(err, deepassessment.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "Assessment state changed. Refresh and try again."})
	case errors.Is(err, deepassessment.ErrTelemetryDisabled):
		c.JSON(http.StatusForbidden, gin.H{"error": "Purple-team telemetry correlation is disabled"})
	case errors.Is(err, deepassessment.ErrTelemetryLimit):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Assessment telemetry event limit reached"})
	case errors.Is(err, deepassessment.ErrTelemetryInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, deepassessment.ErrTelemetryEvent):
		c.JSON(http.StatusNotFound, gin.H{"error": "Telemetry event not found"})
	case errors.Is(err, deepassessment.ErrTelemetrySource):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid telemetry source credentials"})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

func telemetrySessionUserID(c *gin.Context) string {
	if session, ok := security.CurrentSession(c); ok {
		return session.UserID
	}
	return ""
}

func (h *AgentHandler) DeepAssessmentTelemetry(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	cfg := h.syncPurpleTeamConfig()
	_ = cfg
	summary, err := h.deepAssessments.Store.TelemetrySummary(c.Param("id"))
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *AgentHandler) DeepAssessmentTelemetrySources(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	cfg := h.syncPurpleTeamConfig()
	taskID := c.Param("id")
	if c.Request.Method == http.MethodGet {
		if !cfg.Enabled {
			c.JSON(http.StatusOK, gin.H{"enabled": false, "sources": []deepassessment.TelemetrySource{}})
			return
		}
		sources, err := h.deepAssessments.Store.ListTelemetrySources(taskID)
		if err != nil {
			deepTelemetryError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"enabled": true, "sources": sources})
		return
	}
	if !cfg.Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	var input deepassessment.TelemetrySourceInput
	if !deepAssessmentBody(c, &input) {
		return
	}
	actor := telemetrySessionUserID(c)
	created, err := h.deepAssessments.Store.CreateTelemetrySource(taskID, actor, input)
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "task", "create_telemetry_source", "Create assessment telemetry webhook source", "deep_assessment", taskID,
			gin.H{"source_id": created.ID, "kind": created.Kind, "name": created.Name})
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusCreated, gin.H{
		"source": created.TelemetrySource, "token": created.Token,
		"signing_secret": created.SigningSecret, "webhook_path": created.WebhookPath,
	})
}

func (h *AgentHandler) DeepAssessmentTelemetrySource(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	cfg := h.syncPurpleTeamConfig()
	if !cfg.Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	taskID, sourceID := c.Param("id"), c.Param("sourceId")
	actor := telemetrySessionUserID(c)
	switch c.Request.Method {
	case http.MethodPut:
		var input deepassessment.TelemetrySourceInput
		if !deepAssessmentBody(c, &input) {
			return
		}
		updated, err := h.deepAssessments.Store.UpdateTelemetrySource(taskID, sourceID, input)
		if err != nil {
			deepTelemetryError(c, err)
			return
		}
		if h.audit != nil {
			h.audit.RecordOK(c, "task", "update_telemetry_source", "Update assessment telemetry webhook source", "deep_assessment", taskID,
				gin.H{"source_id": updated.ID, "enabled": updated.Enabled})
		}
		c.JSON(http.StatusOK, gin.H{"source": updated})
	case http.MethodDelete:
		if !deepAssessmentBody(c, nil) {
			return
		}
		if err := h.deepAssessments.Store.DeleteTelemetrySource(taskID, sourceID); err != nil {
			deepTelemetryError(c, err)
			return
		}
		if h.audit != nil {
			h.audit.RecordOK(c, "task", "delete_telemetry_source", "Delete assessment telemetry webhook source", "deep_assessment", taskID,
				gin.H{"source_id": sourceID})
		}
		c.JSON(http.StatusOK, gin.H{"deleted": true})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Method not allowed"})
	}
	_ = actor
}

func (h *AgentHandler) RotateDeepAssessmentTelemetrySource(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	if !h.syncPurpleTeamConfig().Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	if !deepAssessmentBody(c, nil) {
		return
	}
	taskID, sourceID := c.Param("id"), c.Param("sourceId")
	created, err := h.deepAssessments.Store.RotateTelemetrySource(taskID, sourceID, telemetrySessionUserID(c))
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "task", "rotate_telemetry_source", "Rotate assessment telemetry webhook credentials", "deep_assessment", taskID,
			gin.H{"source_id": sourceID})
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{
		"source": created.TelemetrySource, "token": created.Token,
		"signing_secret": created.SigningSecret, "webhook_path": created.WebhookPath,
	})
}

func (h *AgentHandler) TestDeepAssessmentTelemetrySource(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	if !deepAssessmentOriginValid(c) {
		return
	}
	if !h.syncPurpleTeamConfig().Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	taskID, sourceID := c.Param("id"), c.Param("sourceId")
	var body struct {
		Sample *deepassessment.TelemetryEventInput `json:"sample"`
	}
	if c.Request.ContentLength != 0 {
		if !deepAssessmentBody(c, &body) {
			return
		}
	}
	sample := deepassessment.TelemetryEventInput{
		ExternalID:  "sample-" + strconv.FormatInt(time.Now().Unix(), 10),
		Status:      deepassessment.TelemetryEventFired,
		Disposition: deepassessment.TelemetryDispositionDetected,
		Severity:    "medium",
		Rule:        deepassessment.TelemetryRule{ID: "sample-rule", Name: "Sample correlation alert"},
		Techniques:  []string{"T1046"},
		Message:     "Sample local validation payload; not ingested.",
		FiredAt:     time.Now().UTC(),
	}
	if body.Sample != nil {
		sample = *body.Sample
	}
	raw, _ := json.Marshal(sample)
	if err := h.deepAssessments.Store.ValidateTelemetryEventForSource(taskID, sourceID, sample, raw); err != nil {
		if errors.Is(err, deepassessment.ErrTelemetrySource) {
			deepTelemetryError(c, sql.ErrNoRows)
			return
		}
		deepTelemetryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid": true, "ingested": false, "sample": sample,
		"headers": []string{"Authorization: Bearer <token>", "X-CSAI-Timestamp: <unix-seconds>", "X-CSAI-Signature: sha256=<hmac>"},
		"note":    "Validated locally. No outbound request was made and no event was stored.",
	})
}

func (h *AgentHandler) DeepAssessmentTelemetryEvents(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	if !h.syncPurpleTeamConfig().Enabled {
		c.JSON(http.StatusOK, deepassessment.TelemetryEventPage{Events: []deepassessment.TelemetryEvent{}})
		return
	}
	offset, _ := strconv.Atoi(c.Query("offset"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.deepAssessments.Store.ListTelemetryEvents(c.Param("id"), deepassessment.TelemetryEventFilter{
		Unmatched: c.Query("unmatched") == "true" || c.Query("unmatched") == "1",
		Status:    strings.TrimSpace(c.Query("status")),
		SourceID:  strings.TrimSpace(c.Query("source_id")),
		Technique: strings.TrimSpace(c.Query("technique")),
		Offset:    offset, Limit: limit,
	})
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *AgentHandler) DeepAssessmentTelemetryObservations(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	cfg := h.syncPurpleTeamConfig()
	taskID := c.Param("id")
	switch c.Request.Method {
	case http.MethodGet:
		if !cfg.Enabled {
			c.JSON(http.StatusOK, deepassessment.TelemetryObservationPage{Observations: []deepassessment.TelemetryObservation{}})
			return
		}
		offset, _ := strconv.Atoi(c.Query("offset"))
		limit, _ := strconv.Atoi(c.Query("limit"))
		page, err := h.deepAssessments.Store.TelemetryObservations(taskID, offset, limit)
		if err != nil {
			deepTelemetryError(c, err)
			return
		}
		c.JSON(http.StatusOK, page)
	case http.MethodPost:
		if !cfg.Enabled {
			deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
			return
		}
		var req struct {
			StepID      string `json:"step_id"`
			CallID      string `json:"call_id"`
			TechniqueID string `json:"technique_id"`
		}
		if !deepAssessmentBody(c, &req) {
			return
		}
		obs, err := h.deepAssessments.Store.AddManualObservation(taskID, req.StepID, req.CallID, req.TechniqueID, telemetrySessionUserID(c))
		if err != nil {
			if strings.Contains(err.Error(), "unknown MITRE") || strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "belongs") || strings.Contains(err.Error(), "unknown intent") {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			deepTelemetryError(c, err)
			return
		}
		if h.audit != nil {
			h.audit.RecordOK(c, "task", "add_telemetry_observation", "Add manual ATT&CK technique observation", "deep_assessment", taskID,
				gin.H{"observation_id": obs.ID, "technique_id": obs.TechniqueID, "step_id": obs.StepID, "call_id": obs.CallID})
		}
		c.JSON(http.StatusCreated, gin.H{"observation": obs})
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Method not allowed"})
	}
}

func (h *AgentHandler) DeepAssessmentTelemetryCoverage(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	h.syncPurpleTeamConfig()
	report, err := h.deepAssessments.Store.TelemetryCoverage(c.Param("id"))
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

func (h *AgentHandler) LinkDeepAssessmentTelemetryEvent(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	if !h.syncPurpleTeamConfig().Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	taskID, eventID := c.Param("id"), c.Param("eventId")
	var req struct {
		ObservationID string `json:"observation_id"`
		StepID        string `json:"step_id"`
		CallID        string `json:"call_id"`
		TechniqueID   string `json:"technique_id"`
	}
	if !deepAssessmentBody(c, &req) {
		return
	}
	actor := telemetrySessionUserID(c)
	var obs *deepassessment.TelemetryObservation
	if strings.TrimSpace(req.ObservationID) == "" {
		if strings.TrimSpace(req.StepID) == "" || strings.TrimSpace(req.CallID) == "" || strings.TrimSpace(req.TechniqueID) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "observation_id or step_id, call_id, and technique_id are required"})
			return
		}
		created, err := h.deepAssessments.Store.AddManualObservation(taskID, req.StepID, req.CallID, req.TechniqueID, actor)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req.ObservationID = created.ID
		obs = &created
	}
	link, err := h.deepAssessments.Store.LinkTelemetryEvent(taskID, eventID, req.ObservationID, actor)
	if err != nil {
		deepTelemetryError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "task", "link_telemetry_event", "Manually correlate telemetry alert with an execution edge", "deep_assessment", taskID,
			gin.H{"event_id": eventID, "observation_id": req.ObservationID, "link_id": link.ID})
	}
	response := gin.H{"link": link}
	if obs != nil {
		response["observation"] = *obs
	}
	c.JSON(http.StatusOK, response)
}

func (h *AgentHandler) UnlinkDeepAssessmentTelemetryEvent(c *gin.Context) {
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Deep assessments are unavailable"})
		return
	}
	if !h.syncPurpleTeamConfig().Enabled {
		deepTelemetryError(c, deepassessment.ErrTelemetryDisabled)
		return
	}
	if !deepAssessmentBody(c, nil) {
		return
	}
	taskID, linkID := c.Param("id"), c.Param("linkId")
	if err := h.deepAssessments.Store.UnlinkTelemetryEvent(taskID, linkID); err != nil {
		deepTelemetryError(c, err)
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "task", "unlink_telemetry_event", "Remove telemetry alert correlation", "deep_assessment", taskID,
			gin.H{"link_id": linkID})
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

// DeepAssessmentTelemetryWebhook is mounted on the public API group and uses
// per-source bearer token authentication instead of a user session.
func (h *AgentHandler) DeepAssessmentTelemetryWebhook(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h == nil || h.deepAssessments == nil || h.db == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	cfg := h.deepAssessments.Store.PurpleTeamConfig()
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
	// Authenticate and rate-limit before reading or allocating the body.
	source, err := h.deepAssessments.Store.AuthenticateTelemetrySourceToken(sourceID, token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook credentials"})
		return
	}
	if !h.deepAssessments.Store.AllowTelemetryWebhook(source.ID, cfg.WebhookRateLimitPerMinute) {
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
	if err = h.deepAssessments.Store.VerifyTelemetrySignature(source, c.GetHeader("X-CSAI-Signature"), c.GetHeader("X-CSAI-Timestamp"), body); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook credentials"})
		return
	}
	var input deepassessment.TelemetryEventInput
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		h.deepAssessments.Store.RecordTelemetrySourceError(sourceID, "invalid JSON webhook envelope")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook JSON envelope"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook JSON envelope"})
		return
	}
	event, err := h.deepAssessments.Store.IngestTelemetryEvent(source, input, body)
	if err != nil {
		switch {
		case errors.Is(err, deepassessment.ErrTelemetryInvalid):
			h.deepAssessments.Store.RecordTelemetrySourceError(sourceID, err.Error())
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, deepassessment.ErrTelemetryLimit):
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Assessment telemetry event limit reached"})
		case errors.Is(err, deepassessment.ErrConflict):
			c.JSON(http.StatusConflict, gin.H{"error": "Assessment is archived"})
		case errors.Is(err, deepassessment.ErrTelemetrySource):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid webhook credentials"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not store telemetry event"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": true, "event_id": event.ID, "status": event.Status, "linked": event.LinkCount})
}
