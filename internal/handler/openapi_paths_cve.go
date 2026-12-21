package handler

// Path fragments for the cve API surface. Generated from the original spec literal.

func openAPIPathsCveValidation1() map[string]interface{} {
	return map[string]interface{}{
		"/api/cve-validation/overview": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Get CVE-driven validation overview",
				"description": "Feature status, active policy, last synchronization run, intelligence and validation counts, verdict distribution, detection latency, control gap counts, and detection source totals. Requires cve:read.",
				"operationId": "getCVEValidationOverview",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "CVE validation overview",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationOverview"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Overview could not be built"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/intel": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "List CVE intelligence",
				"description": "Paginated CVE intelligence with optional search and filters. Unmatched intelligence remains an awareness record and is never queued for validation. Requires cve:read.",
				"operationId": "listCVEIntel",
				"parameters": []map[string]interface{}{
					map[string]interface{}{"name": "q", "in": "query", "required": false, "description": "Free-text search across CVE ID, title, and description", "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "priority_tier", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"critical", "high", "medium", "low"}}},
					map[string]interface{}{"name": "severity", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"critical", "high", "medium", "low", "info", "unknown"}}},
					map[string]interface{}{"name": "exploitation_status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"active", "likely", "unproven"}}},
					map[string]interface{}{"name": "match_status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"unmatched", "matched"}}},
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "minimum": 0}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "description": "Page size; the service applies its own default and maximum", "schema": map[string]interface{}{"type": "integer"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated CVE intelligence",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEIntelPage"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Intelligence could not be listed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/intel/{cveId}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Get CVE intelligence detail",
				"description": "Returns one intelligence record and the authorized assets it is matched to. Requires cve:read.",
				"operationId": "getCVEIntel",
				"parameters":  []map[string]interface{}{cveIntelIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "CVE intelligence with matched assets",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEIntelDetail"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"404": map[string]interface{}{"description": "CVE intelligence not found"},
					"500": map[string]interface{}{"description": "Detail could not be loaded"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/intel/{cveId}/rematch": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Rematch CVE against authorized assets",
				"description": "Re-evaluates one CVE against the active authorized asset inventory and stages or queues validation requests according to policy. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "rematchCVEIntel",
				"parameters":  []map[string]interface{}{cveIntelIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Rematch outcome",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationMatchOutcome"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "CVE intelligence not found"},
					"500": map[string]interface{}{"description": "Rematch failed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/sync": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Synchronize CVE intelligence",
				"description": "Fetches intelligence from the configured CVE sources, upserts records, matches authorized assets, and queues validations within policy limits. The triggering user is taken from the session. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "syncCVEIntel",
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVESyncRequest"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Synchronization result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVESyncResult"}},
						},
					},
					"400": map[string]interface{}{"description": "Invalid JSON body"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"429": map[string]interface{}{"description": "Synchronization limit reached"},
					"500": map[string]interface{}{"description": "Synchronization failed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "List CVE validations",
				"description": "Paginated validation requests with optional status, CVE, asset, mode, verdict, and request source filters. Requires cve:read.",
				"operationId": "listCVEValidations",
				"parameters": []map[string]interface{}{
					map[string]interface{}{"name": "status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"awaiting_approval", "queued", "running", "awaiting_measurement", "completed", "rejected", "cancelled", "failed"}}},
					map[string]interface{}{"name": "cve_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "asset_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "mode", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"baseline", "validation", "retest"}}},
					map[string]interface{}{"name": "verdict", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"pending", "blocked", "detected", "missed", "partial", "not_monitored", "inconclusive"}}},
					map[string]interface{}{"name": "request_source", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "minimum": 0}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated validation requests",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationPage"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Validations could not be listed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Create manual CVE validation",
				"description": "Creates an awaiting-approval validation for a CVE already matched to an active authorized asset. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "createCVEValidation",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationCreateInput"}},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Validation request created",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid input, CVE not matched to the asset, or asset missing or inactive"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "CVE intelligence not found"},
					"429": map[string]interface{}{"description": "Validation limit reached"},
					"500": map[string]interface{}{"description": "Validation could not be created"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Get CVE validation detail",
				"description": "Returns the validation request with executed actions, detection correlations, and control gaps. Requires cve:read.",
				"operationId": "getCVEValidation",
				"parameters":  []map[string]interface{}{cveValidationIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Validation request detail",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationDetail"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"404": map[string]interface{}{"description": "Validation not found"},
					"500": map[string]interface{}{"description": "Detail could not be loaded"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations/{id}/approve": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Approve CVE validation",
				"description": "Approves an awaiting-approval request, fixes the execution window, and moves it to the queue. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "approveCVEValidation",
				"parameters":  []map[string]interface{}{cveValidationIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Validation approved",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Validation not found"},
					"409": map[string]interface{}{"description": "Validation state changed or is not awaiting approval"},
					"500": map[string]interface{}{"description": "Approval failed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations/{id}/reject": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Reject CVE validation",
				"description": "Rejects a validation request with an optional reason. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "rejectCVEValidation",
				"parameters":  []map[string]interface{}{cveValidationIDParameter},
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":       "object",
								"properties": map[string]interface{}{"reason": map[string]interface{}{"type": "string"}},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Validation rejected",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid JSON body"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Validation not found"},
					"409": map[string]interface{}{"description": "Validation state changed"},
					"500": map[string]interface{}{"description": "Rejection failed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations/{id}/cancel": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Cancel CVE validation",
				"description": "Cancels a queued, running, or measurement-pending validation. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "cancelCVEValidation",
				"parameters":  []map[string]interface{}{cveValidationIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Validation cancelled",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Validation not found"},
					"409": map[string]interface{}{"description": "Validation state changed"},
					"500": map[string]interface{}{"description": "Cancellation failed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/validations/{id}/retest": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Queue a validation retest",
				"description": "Creates a retest validation linked to the original run, optionally for a specific control gap. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "retestCVEValidation",
				"parameters":  []map[string]interface{}{cveValidationIDParameter},
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":       "object",
								"properties": map[string]interface{}{"gap_id": map[string]interface{}{"type": "string", "description": "Optional control gap to retest"}},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Retest validation created",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid JSON body or gap does not belong to the validation"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Validation or gap not found"},
					"409": map[string]interface{}{"description": "Validation state changed"},
					"429": map[string]interface{}{"description": "Validation limit reached"},
					"500": map[string]interface{}{"description": "Retest could not be created"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/sources": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "List detection sources",
				"description": "Returns feature status and defensive detection sources. When the feature is disabled the response is enabled=false with an empty list. Requires cve:read.",
				"operationId": "listCVEDetectionSources",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Feature status and detection sources",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"enabled": map[string]interface{}{"type": "boolean"},
										"sources": map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSource"}},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Sources could not be listed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Create detection source",
				"description": "Creates a defensive SIEM/EDR/WAF webhook source. The bearer token and signing secret are returned only once and the response is marked no-store; store them securely. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "createCVEDetectionSource",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSourceInput"}},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Detection source created with one-time credentials",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSourceCredentials"}},
						},
					},
					"400": map[string]interface{}{"description": "Invalid source input"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"429": map[string]interface{}{"description": "Detection source limit reached"},
					"500": map[string]interface{}{"description": "Source could not be created"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/sources/{id}": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Update detection source",
				"description": "Updates a defensive detection source. Omitted fields keep their current values. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "updateCVEDetectionSource",
				"parameters":  []map[string]interface{}{cveSourceIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSourceInput"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Detection source updated",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"source": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSource"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid source input"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Detection source not found"},
					"500": map[string]interface{}{"description": "Source could not be updated"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Delete detection source",
				"description": "Deletes a defensive detection source. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "deleteCVEDetectionSource",
				"parameters":  []map[string]interface{}{cveSourceIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Detection source deleted",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"deleted": map[string]interface{}{"type": "boolean"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid JSON body; only an empty body is accepted"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Detection source not found"},
					"500": map[string]interface{}{"description": "Source could not be deleted"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
	}
}

func openAPIPathsCveValidation2() map[string]interface{} {
	return map[string]interface{}{
		"/api/cve-validation/sources/{id}/rotate": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Rotate detection source credentials",
				"description": "Generates a new bearer token and signing secret for a source. The previous credentials stop working and the new ones are returned only once with no-store caching. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "rotateCVEDetectionSource",
				"parameters":  []map[string]interface{}{cveSourceIDParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Rotated credentials returned once",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionSourceCredentials"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Detection source not found"},
					"500": map[string]interface{}{"description": "Credentials could not be rotated"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/sources/{id}/test": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Validate a local detection sample",
				"description": "Validates a sample detection envelope against the source configuration locally; no outbound request is made and no event is stored. A default sample is used when none is supplied. Requires cve:write and an enabled feature.",
				"operationId": "testCVEDetectionSource",
				"parameters":  []map[string]interface{}{cveSourceIDParameter},
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"sample": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionEventInput"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Sample validated locally",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationSourceTestResult"}},
						},
					},
					"400": map[string]interface{}{"description": "Invalid sample or JSON body"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Detection source not found"},
					"500": map[string]interface{}{"description": "Sample could not be validated"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/events": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "List detection events",
				"description": "Paginated normalized detection events from defensive sources. When the feature is disabled an empty page is returned. Requires cve:read.",
				"operationId": "listCVEDetectionEvents",
				"parameters": []map[string]interface{}{
					map[string]interface{}{"name": "source_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"fired", "resolved", "suppressed"}}},
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "minimum": 0}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated detection events",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEDetectionEventPage"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Events could not be listed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/gaps": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "List control gaps",
				"description": "Paginated defensive control gaps with optional status, CVE, and project filters. Requires cve:read.",
				"operationId": "listCVEControlGaps",
				"parameters": []map[string]interface{}{
					map[string]interface{}{"name": "status", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string", "enum": []string{"open", "in_progress", "tuned", "retest_requested", "retest_passed", "retest_failed", "accepted_risk"}}},
					map[string]interface{}{"name": "cve_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "project_id", "in": "query", "required": false, "schema": map[string]interface{}{"type": "string"}},
					map[string]interface{}{"name": "offset", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer", "minimum": 0}},
					map[string]interface{}{"name": "limit", "in": "query", "required": false, "schema": map[string]interface{}{"type": "integer"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paginated control gaps",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEGapPage"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Gaps could not be listed"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/gaps/{id}": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Update control gap",
				"description": "Updates follow-up status and resolution note for a control gap. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "updateCVEControlGap",
				"parameters":  []map[string]interface{}{cveGapIDParameter},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEGapUpdateInput"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Control gap updated",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"gap": map[string]interface{}{"$ref": "#/components/schemas/CVEControlGap"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid gap update input"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Control gap not found"},
					"409": map[string]interface{}{"description": "Control gap state changed"},
					"500": map[string]interface{}{"description": "Gap could not be updated"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/gaps/{id}/retest": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Queue a gap retest",
				"description": "Creates a retest validation for a control gap. Requires cve:write and an enabled feature; the operation is audited.",
				"operationId": "retestCVEControlGap",
				"parameters":  []map[string]interface{}{cveGapIDParameter},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Retest validation created",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":       "object",
									"properties": map[string]interface{}{"request": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationRequest"}},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid JSON body"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:write permission or feature disabled"},
					"404": map[string]interface{}{"description": "Control gap not found"},
					"409": map[string]interface{}{"description": "Control gap state changed"},
					"429": map[string]interface{}{"description": "Validation limit reached"},
					"500": map[string]interface{}{"description": "Retest could not be created"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/report": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Get CVE validation report",
				"description": "Structured exposure, validation, control gap, and detection source report with summary metrics. Requires cve:read.",
				"operationId": "getCVEValidationReport",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "CVE validation report",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationReport"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Report could not be built"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
		"/api/cve-validation/report.md": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"CVE validation"},
				"summary":     "Download CVE validation report as Markdown",
				"description": "Renders the same report as a downloadable Markdown attachment. Requires cve:read.",
				"operationId": "getCVEValidationReportMarkdown",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Markdown report attachment",
						"content": map[string]interface{}{
							"text/markdown": map[string]interface{}{"schema": map[string]interface{}{"type": "string"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing cve:read permission"},
					"500": map[string]interface{}{"description": "Report could not be built"},
					"503": map[string]interface{}{"description": "CVE validation is unavailable"},
				},
			},
		},
	}
}
