package handler

// Shared OpenAPI fragments referenced by multiple path and schema groups.
// They are initialized once and treated as read-only.
var (
	finalizationRequestSchema = map[string]interface{}{
		"type":        "object",
		"description": "Final response delivery policy. The backend does not infer execution intent from natural-language content; execution entry points must explicitly declare whether completed tool evidence is required.",
		"properties": map[string]interface{}{
			"requireExecutionEvidence": map[string]interface{}{
				"type":        "boolean",
				"description": "When true, missing completed tool execution records trigger a no-injection continuation or a final block; normal chat may omit this or set it to false.",
			},
		},
	}
	vulnerabilityArchiveParameter = map[string]interface{}{
		"name":        "archived",
		"in":          "query",
		"description": "false shows only unarchived vulnerabilities, true shows only archived vulnerabilities, and all shows all.",
		"schema":      map[string]interface{}{"type": "string", "enum": []string{"false", "true", "all"}, "default": "false"},
	}
	deepAssessmentIDParameter = map[string]interface{}{
		"name": "id", "in": "path", "required": true, "description": "Deep assessment ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	telemetrySourceIDParameter = map[string]interface{}{
		"name": "sourceId", "in": "path", "required": true, "description": "Telemetry webhook source ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	telemetryEventIDParameter = map[string]interface{}{
		"name": "eventId", "in": "path", "required": true, "description": "Telemetry alert event ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	telemetryLinkIDParameter = map[string]interface{}{
		"name": "linkId", "in": "path", "required": true, "description": "Telemetry alert link ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	cveIntelIDParameter = map[string]interface{}{
		"name": "cveId", "in": "path", "required": true, "description": "CVE identifier, for example CVE-2024-1234",
		"schema": map[string]interface{}{"type": "string"},
	}
	cveValidationIDParameter = map[string]interface{}{
		"name": "id", "in": "path", "required": true, "description": "CVE validation request ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	cveSourceIDParameter = map[string]interface{}{
		"name": "id", "in": "path", "required": true, "description": "Defensive detection source ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	cveGapIDParameter = map[string]interface{}{
		"name": "id", "in": "path", "required": true, "description": "Control gap ID",
		"schema": map[string]interface{}{"type": "string"},
	}
	cveWebhookSourceIDParameter = map[string]interface{}{
		"name": "sourceId", "in": "path", "required": true, "description": "Detection source ID bound to the webhook token",
		"schema": map[string]interface{}{"type": "string"},
	}
)

// mergeOpenAPIFragments combines independent map fragments into one section.
func mergeOpenAPIFragments(fragments ...map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	for _, fragment := range fragments {
		for key, value := range fragment {
			merged[key] = value
		}
	}
	return merged
}
