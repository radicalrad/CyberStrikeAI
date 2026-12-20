package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPurpleTeamConfigDefaultsAndValidation(t *testing.T) {
	if Default().PurpleTeam.Enabled {
		t.Fatal("purple-team telemetry must be disabled by default")
	}
	cfg, err := LoadConfigForTest(t, "purple_team:\n  enabled: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.PurpleTeam.Enabled || cfg.PurpleTeam.RetentionDays != 30 || cfg.PurpleTeam.CorrelationGraceSeconds != 120 ||
		cfg.PurpleTeam.ClockSkewSeconds != 60 || cfg.PurpleTeam.MaxEventsPerAssessment != 5000 ||
		cfg.PurpleTeam.WebhookMaxBodyBytes != 262144 || cfg.PurpleTeam.WebhookRateLimitPerMinute != 120 {
		t.Fatalf("unexpected normalized defaults: %+v", cfg.PurpleTeam)
	}
	if _, err = LoadConfigForTest(t, "purple_team:\n  enabled: true\n  retention_days: 999\n"); err == nil || !strings.Contains(err.Error(), "retention_days") {
		t.Fatalf("expected retention validation error, got %v", err)
	}
	if _, err = LoadConfigForTest(t, "purple_team:\n  enabled: true\n  webhook_max_body_bytes: 10\n"); err == nil {
		t.Fatal("expected webhook body limit validation error")
	}
}

func LoadConfigForTest(t *testing.T, extra string) (*Config, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base := "server:\n  host: 127.0.0.1\n  port: 8080\nauth:\n  session_duration_hours: 12\n"
	if err := os.WriteFile(path, []byte(base+extra), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}
