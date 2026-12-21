package config

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	DefaultCVEValidationNVDBaseURL    = "https://services.nvd.nist.gov/rest/json/cves/2.0"
	DefaultCVEValidationCVEOrgBaseURL = "https://cveawg.mitre.org/api/cve"
	DefaultCVEValidationCIRCLBaseURL  = "https://cve.circl.lu"
	DefaultCVEValidationKEVFeedURL    = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"
	DefaultCVEValidationEPSSBaseURL   = "https://api.first.org/data/v1/epss"
)

// CVEValidationConfig controls automated CVE-driven validation. The feature is
// disabled by default so no intelligence ingest, asset matching, queueing, or
// validation traffic occurs until explicitly enabled by an operator.
type CVEValidationConfig struct {
	Enabled                   bool   `yaml:"enabled,omitempty" json:"enabled"`
	IngestionEnabled          bool   `yaml:"ingestion_enabled,omitempty" json:"ingestion_enabled"`
	SyncIntervalMinutes       int    `yaml:"sync_interval_minutes,omitempty" json:"sync_interval_minutes"`
	InitialLookbackHours      int    `yaml:"initial_lookback_hours,omitempty" json:"initial_lookback_hours"`
	MaxItemsPerSync           int    `yaml:"max_items_per_sync,omitempty" json:"max_items_per_sync"`
	RequestTimeoutSeconds     int    `yaml:"request_timeout_seconds,omitempty" json:"request_timeout_seconds"`
	LLMMatchingEnabled        bool   `yaml:"llm_matching_enabled,omitempty" json:"llm_matching_enabled"`
	LLMMatchingMaxCandidates  int    `yaml:"llm_matching_max_candidates,omitempty" json:"llm_matching_max_candidates"`
	NVDBaseURL                string `yaml:"nvd_base_url,omitempty" json:"nvd_base_url"`
	CVEOrgBaseURL             string `yaml:"cveorg_base_url,omitempty" json:"cveorg_base_url"`
	CIRCLBaseURL              string `yaml:"circl_base_url,omitempty" json:"circl_base_url"`
	KEVFeedURL                string `yaml:"kev_feed_url,omitempty" json:"kev_feed_url"`
	EPSSBaseURL               string `yaml:"epss_base_url,omitempty" json:"epss_base_url"`
	NVDAPIKey                 string `yaml:"nvd_api_key,omitempty" json:"nvd_api_key,omitempty"`
	AutoQueueEnabled          bool   `yaml:"auto_queue_enabled,omitempty" json:"auto_queue_enabled"`
	AutoQueueMaxTier          int    `yaml:"auto_queue_max_tier,omitempty" json:"auto_queue_max_tier"`
	ProcessingDelaySeconds    int    `yaml:"processing_delay_seconds,omitempty" json:"processing_delay_seconds"`
	AllowedWindowStartHourUTC int    `yaml:"allowed_window_start_hour_utc,omitempty" json:"allowed_window_start_hour_utc"`
	AllowedWindowEndHourUTC   int    `yaml:"allowed_window_end_hour_utc,omitempty" json:"allowed_window_end_hour_utc"`
	AttributionHeader         string `yaml:"attribution_header,omitempty" json:"attribution_header"`
	AttributionPrefix         string `yaml:"attribution_prefix,omitempty" json:"attribution_prefix"`
	MaxActionsPerRun          int    `yaml:"max_actions_per_run,omitempty" json:"max_actions_per_run"`
	MaxTargetsPerCVE          int    `yaml:"max_targets_per_cve,omitempty" json:"max_targets_per_cve"`
	MaxResponseBodyBytes      int64  `yaml:"max_response_body_bytes,omitempty" json:"max_response_body_bytes"`
	WebhookMaxBodyBytes       int64  `yaml:"webhook_max_body_bytes,omitempty" json:"webhook_max_body_bytes"`
	WebhookRateLimitPerMinute int    `yaml:"webhook_rate_limit_per_minute,omitempty" json:"webhook_rate_limit_per_minute"`
	RetentionDays             int    `yaml:"retention_days,omitempty" json:"retention_days"`
}

// Normalize fills bounded defaults. Baseline isolation is enforced in code for
// every baseline run and is intentionally not configurable.
func (c CVEValidationConfig) Normalize() CVEValidationConfig {
	if c.SyncIntervalMinutes == 0 {
		c.SyncIntervalMinutes = 60
	}
	if c.InitialLookbackHours == 0 {
		c.InitialLookbackHours = 72
	}
	if c.MaxItemsPerSync == 0 {
		c.MaxItemsPerSync = 25
	}
	if c.RequestTimeoutSeconds == 0 {
		c.RequestTimeoutSeconds = 15
	}
	if c.LLMMatchingMaxCandidates == 0 {
		c.LLMMatchingMaxCandidates = 12
	}
	c.NVDBaseURL = strings.TrimSpace(c.NVDBaseURL)
	if c.NVDBaseURL == "" {
		c.NVDBaseURL = DefaultCVEValidationNVDBaseURL
	}
	c.CVEOrgBaseURL = strings.TrimSpace(c.CVEOrgBaseURL)
	if c.CVEOrgBaseURL == "" {
		c.CVEOrgBaseURL = DefaultCVEValidationCVEOrgBaseURL
	}
	c.CIRCLBaseURL = strings.TrimSpace(c.CIRCLBaseURL)
	if c.CIRCLBaseURL == "" {
		c.CIRCLBaseURL = DefaultCVEValidationCIRCLBaseURL
	}
	c.KEVFeedURL = strings.TrimSpace(c.KEVFeedURL)
	if c.KEVFeedURL == "" {
		c.KEVFeedURL = DefaultCVEValidationKEVFeedURL
	}
	c.EPSSBaseURL = strings.TrimSpace(c.EPSSBaseURL)
	if c.EPSSBaseURL == "" {
		c.EPSSBaseURL = DefaultCVEValidationEPSSBaseURL
	}
	if c.AutoQueueMaxTier == 0 {
		c.AutoQueueMaxTier = 1
	}
	if c.AllowedWindowStartHourUTC < 0 {
		c.AllowedWindowStartHourUTC = 0
	}
	if c.AllowedWindowEndHourUTC == 0 {
		c.AllowedWindowEndHourUTC = 24
	}
	c.AttributionHeader = strings.TrimSpace(c.AttributionHeader)
	if c.AttributionHeader == "" {
		c.AttributionHeader = "X-CSAI-Validation"
	}
	c.AttributionPrefix = strings.TrimSpace(c.AttributionPrefix)
	if c.AttributionPrefix == "" {
		c.AttributionPrefix = "CyberStrikeAI-Validation"
	}
	if c.MaxActionsPerRun == 0 {
		c.MaxActionsPerRun = 4
	}
	if c.MaxTargetsPerCVE == 0 {
		c.MaxTargetsPerCVE = 10
	}
	if c.MaxResponseBodyBytes == 0 {
		c.MaxResponseBodyBytes = 65536
	}
	if c.WebhookMaxBodyBytes == 0 {
		c.WebhookMaxBodyBytes = 262144
	}
	if c.WebhookRateLimitPerMinute == 0 {
		c.WebhookRateLimitPerMinute = 120
	}
	if c.RetentionDays == 0 {
		c.RetentionDays = 180
	}
	return c
}

func validHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// Validate checks bounds after defaults are applied.
func (c CVEValidationConfig) Validate() error {
	if c.SyncIntervalMinutes < 5 || c.SyncIntervalMinutes > 1440 {
		return fmt.Errorf("cve_validation.sync_interval_minutes must be between 5 and 1440")
	}
	if c.InitialLookbackHours < 1 || c.InitialLookbackHours > 24*30 {
		return fmt.Errorf("cve_validation.initial_lookback_hours must be between 1 and 720")
	}
	if c.MaxItemsPerSync < 1 || c.MaxItemsPerSync > 500 {
		return fmt.Errorf("cve_validation.max_items_per_sync must be between 1 and 500")
	}
	if c.RequestTimeoutSeconds < 5 || c.RequestTimeoutSeconds > 120 {
		return fmt.Errorf("cve_validation.request_timeout_seconds must be between 5 and 120")
	}
	if c.LLMMatchingMaxCandidates < 1 || c.LLMMatchingMaxCandidates > 50 {
		return fmt.Errorf("cve_validation.llm_matching_max_candidates must be between 1 and 50")
	}
	for name, raw := range map[string]string{
		"nvd_base_url": c.NVDBaseURL, "cveorg_base_url": c.CVEOrgBaseURL, "circl_base_url": c.CIRCLBaseURL,
		"kev_feed_url": c.KEVFeedURL, "epss_base_url": c.EPSSBaseURL,
	} {
		if !validHTTPURL(raw) {
			return fmt.Errorf("cve_validation.%s must be an http(s) URL", name)
		}
	}
	if c.AutoQueueMaxTier < 1 || c.AutoQueueMaxTier > 4 {
		return fmt.Errorf("cve_validation.auto_queue_max_tier must be between 1 and 4")
	}
	if c.ProcessingDelaySeconds < 0 || c.ProcessingDelaySeconds > 86400 {
		return fmt.Errorf("cve_validation.processing_delay_seconds must be between 0 and 86400")
	}
	if c.AllowedWindowStartHourUTC < 0 || c.AllowedWindowStartHourUTC > 23 {
		return fmt.Errorf("cve_validation.allowed_window_start_hour_utc must be between 0 and 23")
	}
	if c.AllowedWindowEndHourUTC < 1 || c.AllowedWindowEndHourUTC > 24 || c.AllowedWindowStartHourUTC >= c.AllowedWindowEndHourUTC {
		return fmt.Errorf("cve_validation.allowed_window_start_hour_utc must be lower than allowed_window_end_hour_utc within 0-24")
	}
	header := c.AttributionHeader
	if len(header) < 3 || len(header) > 64 {
		return fmt.Errorf("cve_validation.attribution_header must be between 3 and 64 characters")
	}
	for _, r := range header {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return fmt.Errorf("cve_validation.attribution_header must contain only letters, digits, and hyphens")
		}
	}
	if len(c.AttributionPrefix) < 1 || len([]rune(c.AttributionPrefix)) > 64 {
		return fmt.Errorf("cve_validation.attribution_prefix must be between 1 and 64 characters")
	}
	if c.MaxActionsPerRun < 1 || c.MaxActionsPerRun > 20 {
		return fmt.Errorf("cve_validation.max_actions_per_run must be between 1 and 20")
	}
	if c.MaxTargetsPerCVE < 1 || c.MaxTargetsPerCVE > 100 {
		return fmt.Errorf("cve_validation.max_targets_per_cve must be between 1 and 100")
	}
	if c.MaxResponseBodyBytes < 1024 || c.MaxResponseBodyBytes > 2<<20 {
		return fmt.Errorf("cve_validation.max_response_body_bytes must be between 1024 and 2097152")
	}
	if c.WebhookMaxBodyBytes < 1024 || c.WebhookMaxBodyBytes > 2<<20 {
		return fmt.Errorf("cve_validation.webhook_max_body_bytes must be between 1024 and 2097152")
	}
	if c.WebhookRateLimitPerMinute < 1 || c.WebhookRateLimitPerMinute > 10000 {
		return fmt.Errorf("cve_validation.webhook_rate_limit_per_minute must be between 1 and 10000")
	}
	if c.RetentionDays < 1 || c.RetentionDays > 3650 {
		return fmt.Errorf("cve_validation.retention_days must be between 1 and 3650")
	}
	return nil
}

// EffectiveProcessingDelay returns the configured telemetry correlation delay.
func (c CVEValidationConfig) EffectiveProcessingDelay() int {
	return c.ProcessingDelaySeconds
}
