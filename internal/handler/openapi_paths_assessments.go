package handler

// Path fragments for the assessments API surface. Generated from the original spec literal.

func openAPIPathsDeepAssessments() map[string]interface{} {
	return map[string]interface{}{
		"/api/deep-assessments/{id}/telemetry": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Get Deep Assessment telemetry summary",
				"description": "Feature status, configured telemetry sources, coverage status, counts, and observation/event totals. Purple-team correlation is disabled by default.",
				"operationId": "getDeepAssessmentTelemetry",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Telemetry summary",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySummary"}},
						},
					},
					"403": map[string]interface{}{"description": "Forbidden"},
					"404": map[string]interface{}{"description": "Not found"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/sources": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "List Deep Assessment telemetry sources",
				"operationId": "listDeepAssessmentTelemetrySources",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Feature status and telemetry sources",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"enabled": map[string]interface{}{"type": "boolean"},
										"sources": map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySource"}},
									},
								},
							},
						},
					},
					"403": map[string]interface{}{"description": "Forbidden"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Create Deep Assessment telemetry source",
				"description": "Creates a per-assessment webhook source. The bearer token and signing secret are returned only once. Requires purple_team.enabled and assessments:write.",
				"operationId": "createDeepAssessmentTelemetrySource",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySourceInput"}},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Source created with one-time credentials",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySourceCredentials"}},
						},
					},
					"400": map[string]interface{}{"description": "Bad request parameters"},
					"403": map[string]interface{}{"description": "Forbidden or feature disabled"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/sources/{sourceId}": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Update Deep Assessment telemetry source",
				"operationId": "updateDeepAssessmentTelemetrySource",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetrySourceIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySourceInput"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Source updated",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"source": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySource"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Bad request parameters"},
					"404": map[string]interface{}{"description": "Not found"},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Delete Deep Assessment telemetry source",
				"operationId": "deleteDeepAssessmentTelemetrySource",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetrySourceIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Deleted successfully"},
					"404": map[string]interface{}{"description": "Not found"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/sources/{sourceId}/rotate": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Rotate Deep Assessment telemetry source credentials",
				"operationId": "rotateDeepAssessmentTelemetrySource",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetrySourceIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Rotated credentials returned once",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySourceCredentials"}},
						},
					},
					"404": map[string]interface{}{"description": "Not found"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/sources/{sourceId}/test": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Validate a local telemetry sample",
				"description": "Validates a sample envelope against the source configuration locally; no outbound request is made and no event is stored.",
				"operationId": "testDeepAssessmentTelemetrySource",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetrySourceIDParameter},
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"sample": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryWebhookEnvelope"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Sample validated locally; response includes accepted headers and note"},
					"400": map[string]interface{}{"description": "Invalid sample"},
					"404": map[string]interface{}{"description": "Source not found"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/events": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "List Deep Assessment telemetry events",
				"operationId": "listDeepAssessmentTelemetryEvents",
				"parameters": []map[string]interface{}{
					deepAssessmentIDParameter,
					map[string]interface{}{"name": "unmatched", "in": "query", "required": false, "description": "true returns only alerts not linked to a technique observation", "schema": map[string]interface{}{"type": "string", "enum": []string{"true", "false", "1", "0"}}},
					map[string]interface{}{"name": "status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"fired", "resolved", "suppressed"}}},
					map[string]interface{}{"name": "source_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "technique", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer"}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "maximum": 100}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated telemetry alerts",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryEventPage"}},
						},
					},
					"403": map[string]interface{}{"description": "Forbidden"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/observations": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "List Deep Assessment technique observations",
				"operationId": "listDeepAssessmentTelemetryObservations",
				"parameters": []map[string]interface{}{
					deepAssessmentIDParameter,
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer"}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "maximum": 100}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated validated technique observations",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryObservationPage"}},
						},
					},
					"403": map[string]interface{}{"description": "Forbidden"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Add manual technique observation",
				"description": "Adds a manual MITRE ATT&CK technique observation bound to an assessment intent and tool receipt. The technique ID must exist in the embedded ATT&CK Enterprise catalog.",
				"operationId": "createDeepAssessmentTelemetryObservation",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"step_id", "call_id", "technique_id"},
								"properties": map[string]interface{}{
									"step_id":      map[string]interface{}{"type": "string"},
									"call_id":      map[string]interface{}{"type": "string"},
									"technique_id": map[string]interface{}{"type": "string", "example": "T1046"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Observation created",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"observation": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryObservation"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid technique or receipt scope"},
					"403": map[string]interface{}{"description": "Forbidden or feature disabled"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/coverage": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Get Deep Assessment ATT&CK coverage report",
				"operationId": "getDeepAssessmentTelemetryCoverage",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Coverage matrix, status counts, unmatched alert count, and dwell summary",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryCoverageReport"}},
						},
					},
					"403": map[string]interface{}{"description": "Forbidden"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/events/{eventId}/link": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Manually correlate a telemetry alert with an observation",
				"description": "Links an alert to an existing observation_id or to a newly created manual observation specified by step_id, call_id, and technique_id. The manual link is audited.",
				"operationId": "linkDeepAssessmentTelemetryEvent",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetryEventIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"observation_id": map[string]interface{}{"type": "string"},
									"step_id":        map[string]interface{}{"type": "string"},
									"call_id":        map[string]interface{}{"type": "string"},
									"technique_id":   map[string]interface{}{"type": "string"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Alert linked; response includes link and any newly created observation"},
					"400": map[string]interface{}{"description": "Bad request parameters"},
					"404": map[string]interface{}{"description": "Alert or observation not found"},
				},
			},
		},
		"/api/deep-assessments/{id}/telemetry/links/{linkId}": map[string]interface{}{
			"delete": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Remove a manual telemetry alert link",
				"operationId": "unlinkDeepAssessmentTelemetryEvent",
				"parameters":  []map[string]interface{}{deepAssessmentIDParameter, telemetryLinkIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Link removed"},
					"404": map[string]interface{}{"description": "Not found"},
				},
			},
		},
	}
}

func openAPIPathsWebhooks() map[string]interface{} {
	return map[string]interface{}{
		"/api/webhooks/deep-assessments/{sourceId}": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Ingest Deep Assessment telemetry webhook alert",
				"description": "Public per-source webhook mounted outside user-session authentication. Requires Authorization: Bearer <token> or X-CSAI-Webhook-Token: <token>. Optional HMAC-SHA256 signature uses X-CSAI-Signature: sha256=<hex> over <X-CSAI-Timestamp>.<raw body> with a 300-second replay window. Requests are rate-limited and bodies are bounded by purple_team.webhook_max_body_bytes. Raw payloads are not retained; only normalized fields, redacted message text, a SHA-256 digest, and byte count are stored.",
				"operationId": "ingestDeepAssessmentTelemetryWebhook",
				"security":    []map[string]interface{}{},
				"parameters": []map[string]interface{}{
					telemetrySourceIDParameter,
					map[string]interface{}{"name": "Authorization", "in": "header", "required": false, "description": "Bearer <token> (alternative to X-CSAI-Webhook-Token)", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Webhook-Token", "in": "header", "required": false, "description": "Per-source webhook token", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Timestamp", "in": "header", "required": false, "description": "Unix timestamp used with HMAC signing and replay protection", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Signature", "in": "header", "required": false, "description": "sha256=<hex> HMAC-SHA256 over <timestamp>.<raw body>", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryWebhookEnvelope"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Alert accepted; returns event_id, status, and link count"},
					"400": map[string]interface{}{"description": "Invalid webhook JSON envelope"},
					"401": map[string]interface{}{"description": "Invalid webhook credentials"},
					"404": map[string]interface{}{"description": "Feature disabled or source unavailable"},
					"409": map[string]interface{}{"description": "Assessment is archived"},
					"413": map[string]interface{}{"description": "Webhook payload is too large"},
					"429": map[string]interface{}{"description": "Rate limit or assessment telemetry event limit reached"},
				},
			},
		},
		"/api/webhooks/cve-validation/{sourceId}": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Ingest CVE validation detection webhook event",
				"description": "Public per-source webhook mounted outside user-session authentication. Requires Authorization: Bearer <token> or X-CSAI-Webhook-Token: <token>. Optional HMAC-SHA256 signature uses X-CSAI-Signature: sha256=<hex> over <X-CSAI-Timestamp>.<raw body> with a 300-second replay window; when either signature header is present both are required. Requests are rate-limited and bodies are bounded by cve_validation.webhook_max_body_bytes. Only normalized fields, a SHA-256 digest, and the byte count are stored; raw payloads are not retained.",
				"operationId": "ingestCVEValidationWebhook",
				"security":    []map[string]interface{}{},
				"parameters": []map[string]interface{}{
					cveWebhookSourceIDParameter,
					map[string]interface{}{"name": "Authorization", "in": "header", "required": false, "description": "Bearer <token> (alternative to X-CSAI-Webhook-Token)", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Webhook-Token", "in": "header", "required": false, "description": "Per-source webhook token", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Timestamp", "in": "header", "required": false, "description": "Unix timestamp in seconds used with HMAC signing and replay protection", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "X-CSAI-Signature", "in": "header", "required": false, "description": "sha256=<hex> HMAC-SHA256 over <timestamp>.<raw body>", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionEventInput"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Event accepted",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationWebhookAccepted"}},
						},
					},
					"400": map[string]interface{}{"description": "Invalid webhook JSON envelope or event fields"},
					"401": map[string]interface{}{"description": "Missing or invalid webhook credentials or signature"},
					"404": map[string]interface{}{"description": "Feature disabled or source unavailable"},
					"413": map[string]interface{}{"description": "Webhook payload is too large"},
					"429": map[string]interface{}{"description": "Webhook rate limit exceeded"},
					"500": map[string]interface{}{"description": "Could not store detection event"},
					"503": map[string]interface{}{"description": "Server is in maintenance mode"},
				},
			},
		},
	}
}
