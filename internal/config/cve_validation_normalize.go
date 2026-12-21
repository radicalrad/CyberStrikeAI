package config

import "gopkg.in/yaml.v3"

// normalizeCVEValidationFromYAML preserves an explicit processing_delay_seconds: 0
// while applying the 300-second default when the field is omitted.
func normalizeCVEValidationFromYAML(data []byte, cfg CVEValidationConfig) CVEValidationConfig {
	var probe struct {
		CVEValidation struct {
			ProcessingDelaySeconds *int `yaml:"processing_delay_seconds"`
		} `yaml:"cve_validation"`
	}
	_ = yaml.Unmarshal(data, &probe)
	normalized := cfg.Normalize()
	if probe.CVEValidation.ProcessingDelaySeconds == nil {
		normalized.ProcessingDelaySeconds = 300
	} else {
		normalized.ProcessingDelaySeconds = *probe.CVEValidation.ProcessingDelaySeconds
	}
	return normalized
}
