package config

import (
	"strings"
	"testing"
)

func TestCVEValidationConfigDefaultsAndValidation(t *testing.T) {
	def := Default().CVEValidation
	if def.Enabled || def.IngestionEnabled || def.AutoQueueEnabled {
		t.Fatal("CVE-driven validation must be disabled by default")
	}
	if def.SyncIntervalMinutes != 60 || def.MaxItemsPerSync != 25 || def.ProcessingDelaySeconds != 300 ||
		def.AttributionHeader != "X-CSAI-Validation" || def.AttributionPrefix != "CyberStrikeAI-Validation" ||
		def.AllowedWindowStartHourUTC != 0 || def.AllowedWindowEndHourUTC != 24 || def.RetentionDays != 180 {
		t.Fatalf("unexpected normalized defaults: %+v", def)
	}
	cfg, err := LoadConfigForTest(t, "cve_validation:\n  enabled: true\n  auto_queue_enabled: true\n  auto_queue_max_tier: 2\n")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CVEValidation.Enabled || !cfg.CVEValidation.AutoQueueEnabled || cfg.CVEValidation.AutoQueueMaxTier != 2 ||
		cfg.CVEValidation.ProcessingDelaySeconds != 300 {
		t.Fatalf("unexpected loaded config: %+v", cfg.CVEValidation)
	}
	zero, err := LoadConfigForTest(t, "cve_validation:\n  enabled: true\n  processing_delay_seconds: 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if zero.CVEValidation.ProcessingDelaySeconds != 0 {
		t.Fatalf("explicit zero delay should be preserved, got %d", zero.CVEValidation.ProcessingDelaySeconds)
	}
	for _, tc := range []struct {
		extra string
		field string
	}{
		{"  sync_interval_minutes: 1\n", "sync_interval_minutes"},
		{"  processing_delay_seconds: -1\n", "processing_delay_seconds"},
		{"  allowed_window_start_hour_utc: 20\n  allowed_window_end_hour_utc: 8\n", "allowed_window_start_hour_utc"},
		{"  attribution_header: bad header\n", "attribution_header"},
		{"  nvd_base_url: file:///etc/passwd\n", "nvd_base_url"},
		{"  max_actions_per_run: 100\n", "max_actions_per_run"},
	} {
		if _, err = LoadConfigForTest(t, "cve_validation:\n  enabled: true\n"+tc.extra); err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Fatalf("expected %s validation error for %q, got %v", tc.field, tc.extra, err)
		}
	}
}
