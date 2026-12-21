package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"cyberstrike-ai/internal/audit"
	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/cvevalidation"
	"github.com/gin-gonic/gin"
)

type cveValidationSecretUpdate struct {
	ClearNVDAPIKey bool `json:"clear_nvd_api_key"`
}

func cveValidationView(cfg config.CVEValidationConfig) gin.H {
	cfg = cfg.Normalize()
	return gin.H{
		"enabled":                       cfg.Enabled,
		"ingestion_enabled":             cfg.IngestionEnabled,
		"sync_interval_minutes":         cfg.SyncIntervalMinutes,
		"initial_lookback_hours":        cfg.InitialLookbackHours,
		"max_items_per_sync":            cfg.MaxItemsPerSync,
		"request_timeout_seconds":       cfg.RequestTimeoutSeconds,
		"llm_matching_enabled":          cfg.LLMMatchingEnabled,
		"llm_matching_max_candidates":   cfg.LLMMatchingMaxCandidates,
		"nvd_base_url":                  cfg.NVDBaseURL,
		"cveorg_base_url":               cfg.CVEOrgBaseURL,
		"circl_base_url":                cfg.CIRCLBaseURL,
		"kev_feed_url":                  cfg.KEVFeedURL,
		"epss_base_url":                 cfg.EPSSBaseURL,
		"nvd_api_key_set":               cfg.NVDAPIKey != "",
		"auto_queue_enabled":            cfg.AutoQueueEnabled,
		"auto_queue_max_tier":           cfg.AutoQueueMaxTier,
		"processing_delay_seconds":      cfg.ProcessingDelaySeconds,
		"allowed_window_start_hour_utc": cfg.AllowedWindowStartHourUTC,
		"allowed_window_end_hour_utc":   cfg.AllowedWindowEndHourUTC,
		"attribution_header":            cfg.AttributionHeader,
		"attribution_prefix":            cfg.AttributionPrefix,
		"max_actions_per_run":           cfg.MaxActionsPerRun,
		"max_targets_per_cve":           cfg.MaxTargetsPerCVE,
		"max_response_body_bytes":       cfg.MaxResponseBodyBytes,
		"webhook_max_body_bytes":        cfg.WebhookMaxBodyBytes,
		"webhook_rate_limit_per_minute": cfg.WebhookRateLimitPerMinute,
		"retention_days":                cfg.RetentionDays,
		"baseline_isolation":            true,
	}
}

func (h *ConfigHandler) GetCVEValidationConfig(c *gin.Context) {
	h.mu.RLock()
	cfg := h.config.CVEValidation
	h.mu.RUnlock()
	c.JSON(http.StatusOK, cveValidationView(cfg))
}

// UpdateCVEValidationConfig overlays provided fields onto the current section,
// validates bounds, persists only cve_validation, and updates the live config
// snapshot used by the background validation worker.
func (h *ConfigHandler) UpdateCVEValidationConfig(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 256<<10))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid configuration payload"})
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	current := h.config.CVEValidation
	next := current
	if len(strings.TrimSpace(string(body))) > 0 {
		if err = json.Unmarshal(body, &next); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid configuration payload: " + err.Error()})
			return
		}
	}
	var secretUpdate cveValidationSecretUpdate
	if len(strings.TrimSpace(string(body))) > 0 {
		_ = json.Unmarshal(body, &secretUpdate)
	}
	if secretUpdate.ClearNVDAPIKey {
		next.NVDAPIKey = ""
	}
	next = next.Normalize()
	if err = next.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err = saveConfigSection(h.configPath, "cve_validation", next); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save CVE validation configuration"})
		return
	}
	h.config.CVEValidation = next
	if h.audit != nil {
		h.audit.Record(c, audit.Entry{
			Category: "config", Action: "update_cve_validation", Result: "success",
			Message: "CVE-driven validation configuration saved",
			Detail: map[string]interface{}{
				"enabled": next.Enabled, "ingestion_enabled": next.IngestionEnabled,
				"auto_queue_enabled": next.AutoQueueEnabled, "auto_queue_max_tier": next.AutoQueueMaxTier,
				"llm_matching_enabled": next.LLMMatchingEnabled, "llm_matching_max_candidates": next.LLMMatchingMaxCandidates,
				"processing_delay_seconds":      next.ProcessingDelaySeconds,
				"allowed_window_start_hour_utc": next.AllowedWindowStartHourUTC,
				"allowed_window_end_hour_utc":   next.AllowedWindowEndHourUTC,
			},
		})
	}
	c.JSON(http.StatusOK, cveValidationView(next))
}

// Keep the package dependency explicit for future policy helpers.
var _ = cvevalidation.PolicyView{}
