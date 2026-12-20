package config

import "fmt"

// PurpleTeamConfig controls the optional SIEM/EDR/WAF control-efficacy
// correlation extension for deep assessments. It is disabled by default.
type PurpleTeamConfig struct {
	Enabled                   bool  `yaml:"enabled,omitempty" json:"enabled"`
	RetentionDays             int   `yaml:"retention_days,omitempty" json:"retention_days"`
	CorrelationGraceSeconds   int   `yaml:"correlation_grace_seconds,omitempty" json:"correlation_grace_seconds"`
	ClockSkewSeconds          int   `yaml:"clock_skew_seconds,omitempty" json:"clock_skew_seconds"`
	MaxEventsPerAssessment    int   `yaml:"max_events_per_assessment,omitempty" json:"max_events_per_assessment"`
	WebhookMaxBodyBytes       int64 `yaml:"webhook_max_body_bytes,omitempty" json:"webhook_max_body_bytes"`
	WebhookRateLimitPerMinute int   `yaml:"webhook_rate_limit_per_minute,omitempty" json:"webhook_rate_limit_per_minute"`
}

// Normalize fills bounded defaults for unset fields.
func (c PurpleTeamConfig) Normalize() PurpleTeamConfig {
	if c.RetentionDays == 0 {
		c.RetentionDays = 30
	}
	if c.CorrelationGraceSeconds == 0 {
		c.CorrelationGraceSeconds = 120
	}
	if c.ClockSkewSeconds == 0 {
		c.ClockSkewSeconds = 60
	}
	if c.MaxEventsPerAssessment == 0 {
		c.MaxEventsPerAssessment = 5000
	}
	if c.WebhookMaxBodyBytes == 0 {
		c.WebhookMaxBodyBytes = 262144
	}
	if c.WebhookRateLimitPerMinute == 0 {
		c.WebhookRateLimitPerMinute = 120
	}
	return c
}

// Validate checks bounds after defaults are applied.
func (c PurpleTeamConfig) Validate() error {
	c = c.Normalize()
	if c.RetentionDays < 1 || c.RetentionDays > 365 {
		return fmt.Errorf("purple_team.retention_days must be between 1 and 365")
	}
	if c.CorrelationGraceSeconds < 1 || c.CorrelationGraceSeconds > 3600 {
		return fmt.Errorf("purple_team.correlation_grace_seconds must be between 1 and 3600")
	}
	if c.ClockSkewSeconds < 1 || c.ClockSkewSeconds > 3600 {
		return fmt.Errorf("purple_team.clock_skew_seconds must be between 1 and 3600")
	}
	if c.MaxEventsPerAssessment < 1 || c.MaxEventsPerAssessment > 100000 {
		return fmt.Errorf("purple_team.max_events_per_assessment must be between 1 and 100000")
	}
	if c.WebhookMaxBodyBytes < 1024 || c.WebhookMaxBodyBytes > 2<<20 {
		return fmt.Errorf("purple_team.webhook_max_body_bytes must be between 1024 and 2097152")
	}
	if c.WebhookRateLimitPerMinute < 1 || c.WebhookRateLimitPerMinute > 10000 {
		return fmt.Errorf("purple_team.webhook_rate_limit_per_minute must be between 1 and 10000")
	}
	return nil
}
