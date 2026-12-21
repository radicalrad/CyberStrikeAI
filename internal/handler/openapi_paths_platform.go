package handler

// Path fragments for the platform API surface. Generated from the original spec literal.

func openAPIPathsSystem() map[string]interface{} {
	return map[string]interface{}{
		"/api/system/update/source": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "Configuration update source (which repository this installation updates from)",
				"description": "Store the update source in the update section of config.yaml: a single repo field (repository address); updates follow the default branch of that repository. Leave empty (or an empty string) to revert to the official repository https://github.com/AIPentest/CyberStrikeAI.git. The address allowlist is https/http/ssh/git/file:// and local absolute paths (git's ext:: transport executes commands and is always rejected).",
				"operationId": "saveUpdateSource",
				"requestBody": map[string]interface{}{
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"repo": map[string]interface{}{"type": "string", "description": "Update source repository address; empty = official repository"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Saved (returns configuration value and official default address)"},
					"400": map[string]interface{}{"description": "Invalid repository address"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/system/update/adopt": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "Connect a non-git directory to the update source",
				"description": "Connect the directory of an extracted/package installation to the configured update source (unconfigured = official repository): without confirm, performs a side-effect-free preview (fetches in a temporary repository and lists files that would be replaced by the target version and operator content that would be preserved); with confirm=true, executes asynchronously (202 + job_id, poll with /api/system/update/job): git init, add origin, apply content from the update source's default branch, stash operator content and restore it afterward, and back up all replaced files to .update-backup/<timestamp>/overwritten/. Returns 409 if already a git worktree (use one-click update instead of connecting).",
				"operationId": "adoptUpdateSource",
				"requestBody": map[string]interface{}{
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"confirm": map[string]interface{}{"type": "boolean", "description": "false/default = preview only; true = confirm and execute"},
									"restart": map[string]interface{}{"type": "boolean", "description": "Automatically switch to the new binary after successful connection and build; requires canRestart; default false"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Preview result (plan: list and counts of files to be replaced/kept)"},
					"202": map[string]interface{}{"description": "Connection job accepted; returns job_id"},
					"400": map[string]interface{}{"description": "Invalid update source address, or restart requested without a restart hook"},
					"409": map[string]interface{}{"description": "Directory is already a git worktree, or a job is in progress"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/system/update": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "View this installation's source version",
				"description": "Read the installation directory's own git worktree (branch, remote, current commit, local changes, whether a Go toolchain is available, whether there is a rollback point); makes no network requests",
				"operationId": "getUpdateStatus",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Installation status and the most recent update job",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/system/update/check": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "Check whether the configured update source has new commits",
				"description": "Fetch the default branch of the configured update source repository (unconfigured = official repository https://github.com/AIPentest/CyberStrikeAI.git), reporting commits behind/ahead and the new commit list. On check failure returns 200 with checkError, rather than reporting \"cannot check\" as \"up to date\"",
				"operationId": "checkUpdate",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Check result (checkError present means the check did not succeed)",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/system/update/apply": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "One-click update source and rebuild",
				"description": "Fast-forward to the latest commit on the update source repository's default branch, rebuild the binary, and atomically replace it (the old binary is kept as .prev for rollback). Refuses and names the files if local source files have been modified or the branch has diverged; operator content such as roles/skills/tools/agents/bundles/knowledge_base/data/config.yaml is stashed before merge and restored afterward, with preserved files listed in keptContent. The request immediately returns job_id; poll progress with GET /api/system/update/job; returns 409 if a job is already running",
				"operationId": "applyUpdate",
				"requestBody": map[string]interface{}{
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"restart": map[string]interface{}{
										"type":        "boolean",
										"description": "Automatically switch to the new binary after updating and building successfully; requires canRestart; default false",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"202": map[string]interface{}{
						"description": "Job accepted; returns job_id",
					},
					"400": map[string]interface{}{
						"description": "Invalid request body, or restart requested but no restart hook was wired for this startup",
					},
					"409": map[string]interface{}{
						"description": "An update is already in progress",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/system/update/job": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "View update job progress",
				"description": "Return the status, line-by-line progress steps, result, and failure of the running or most recent update job; job is null if never updated",
				"operationId": "getUpdateJob",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Task status",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/system/update/rollback": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "Roll back to before this update",
				"description": "Revert to the old commit from the last update record and restore the old binary preserved before replacement. Returns 409 if HEAD has changed since that update or local source files were modified, rather than discarding work done after the update",
				"operationId": "rollbackUpdate",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Rolled back",
					},
					"409": map[string]interface{}{
						"description": "No rollback record available, an update is in progress, or HEAD has moved since the update",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/system/update/rollback/job": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"System update"},
				"summary":     "Roll back to the user-confirmed previous version",
				"operationId": "startRollbackJob",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"targetCommit"},
								"properties": map[string]interface{}{
									"targetCommit": map[string]interface{}{"type": "string", "description": "Full rollbackTo commit confirmed on the settings page; re-verified when the job executes."},
									"restart":      map[string]interface{}{"type": "boolean", "description": "Automatically restart after rollback if needed; requires targetCommit and canRestart."},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"202": map[string]interface{}{"description": "Job accepted; returns job_id; poll progress and results via GET /api/system/update/job"},
					"400": map[string]interface{}{"description": "Invalid rollback target or startup mode does not support automatic restart"},
					"409": map[string]interface{}{"description": "A job is already running or the deployment is currently containerized"},
				},
			},
		},
	}
}

func openAPIPathsConfig() map[string]interface{} {
	return map[string]interface{}{
		"/api/config": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Get configuration",
				"description": "Get system configuration information",
				"operationId": "getConfig",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ConfigResponse",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Update configuration",
				"description": "Update system configuration",
				"operationId": "updateConfig",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/UpdateConfigRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Updated successfully",
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/config/tools": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Get tool configuration",
				"description": "Get configuration information for all tools",
				"operationId": "getTools",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":        "array",
									"description": "Tool configuration list",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/config/apply": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Apply configuration",
				"description": "Apply configuration changes",
				"operationId": "applyConfig",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Applied successfully",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/config/test-vision": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Test vision model connection and image recognition capability",
				"description": "Send a synthetic captcha test image to verify that the Vision model is available and capable of image recognition. Supports reusing any configured AI channel via vision.channel_id.",
				"operationId": "testVision",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"vision"},
								"properties": map[string]interface{}{
									"channel_id": map[string]interface{}{"type": "string", "description": "Fallback AI channel ID (optional)"},
									"vision":     map[string]interface{}{"$ref": "#/components/schemas/VisionConfig"},
									"openai": map[string]interface{}{
										"type":        "object",
										"description": "Optional fallback LLM configuration (used when vision does not explicitly override)",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Test result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"success":    map[string]interface{}{"type": "boolean"},
										"error":      map[string]interface{}{"type": "string"},
										"model":      map[string]interface{}{"type": "string"},
										"latency_ms": map[string]interface{}{"type": "number"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/config/test-embedding": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Test knowledge base embedding model connection",
				"description": "Test whether the knowledge base Embedding model API is available and return the vector dimension and latency. Supports reusing any configured AI channel via embedding.channel_id (or legacy channel_id), or a custom OpenAI-compatible endpoint via embedding.base_url/api_key.",
				"operationId": "testEmbedding",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"embedding"},
								"properties": map[string]interface{}{
									"channel_id": map[string]interface{}{"type": "string"},
									"embedding":  map[string]interface{}{"type": "object"},
									"openai":     map[string]interface{}{"type": "object"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Test result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"success":    map[string]interface{}{"type": "boolean"},
										"error":      map[string]interface{}{"type": "string"},
										"model":      map[string]interface{}{"type": "string"},
										"dimensions": map[string]interface{}{"type": "integer"},
										"latency_ms": map[string]interface{}{"type": "number"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/config/test-openai": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Test OpenAI API connection",
				"description": "Test the specified OpenAI/Claude API configuration. When test_image is enabled, sends a synthetic image via Pi and verifies the recognition result.",
				"operationId": "testOpenAI",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"api_key", "model"},
								"properties": map[string]interface{}{
									"provider":   map[string]interface{}{"type": "string", "description": "LLM provider (openai/claude)", "example": "openai"},
									"base_url":   map[string]interface{}{"type": "string", "description": "API base URL (optional; automatically selected by provider if omitted)"},
									"api_key":    map[string]interface{}{"type": "string", "description": "API key"},
									"model":      map[string]interface{}{"type": "string", "description": "Model name", "example": "gpt-4"},
									"test_image": map[string]interface{}{"type": "boolean", "description": "Verify whether the model can read the synthetic image"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Test result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"success":    map[string]interface{}{"type": "boolean", "description": "Whether the connection succeeded"},
										"error":      map[string]interface{}{"type": "string", "description": "Failure reason (when success=false)"},
										"model":      map[string]interface{}{"type": "string", "description": "Actual model used (when success=true)"},
										"latency_ms": map[string]interface{}{"type": "number", "description": "Latency in milliseconds (when success=true)"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/config/test-audit-model": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Test configured audit model",
				"description": "Choose the chat model or TypeSafe Jev protocol according to hitl.audit_backend. Omitted fields use the saved audit configuration; empty address and model inherit the main model or use Jev defaults according to the actual audit rules. Empty or masked keys reuse the saved audit key; only the chat backend can inherit the main model key. Testing does not save configuration.",
				"operationId": "testAuditModel",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"audit_backend": map[string]interface{}{"type": "string", "description": "Audit backend to test this time (openai or typesafe); omitted uses the saved value"},
									"provider":      map[string]interface{}{"type": "string", "description": "Chat protocol provider to test this time (empty string inherits the main model, or openai_compatible / claude)"},
									"base_url":      map[string]interface{}{"type": "string", "description": "API base URL to test this time; must include http:// or https://"},
									"api_key":       map[string]interface{}{"type": "string", "description": "API key to test this time; empty or ******** reuses the saved key"},
									"model":         map[string]interface{}{"type": "string", "description": "Model to test this time"},
									"clear_api_key": map[string]interface{}{"type": "boolean", "description": "When true, tests after clearing the dedicated audit key (inherits the main model key)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Test result: success, model, latency_ms; on failure returns error and optional status_code"},
					"400": map[string]interface{}{"description": "Invalid parameters or model is not configured"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Requires config:write permission"},
				},
			},
		},
		"/api/config/test-typesafe": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Test TypeSafe Jev connection",
				"description": "Send a minimal Noul request to verify that the TypeSafe System One API Key is usable.",
				"operationId": "testTypeSafe",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"api_key"},
								"properties": map[string]interface{}{
									"base_url": map[string]interface{}{"type": "string", "description": "Optional, default https://api.typesafe.ai"},
									"api_key":  map[string]interface{}{"type": "string", "description": "TypeSafe API Key"},
									"model":    map[string]interface{}{"type": "string", "description": "Optional, default jev-latest", "example": "jev-latest"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Test result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"success":    map[string]interface{}{"type": "boolean"},
										"error":      map[string]interface{}{"type": "string"},
										"model":      map[string]interface{}{"type": "string"},
										"latency_ms": map[string]interface{}{"type": "number"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/config/list-models": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Get model list",
				"description": "Proxy-call OpenAI-compatible GET /models and return the list of available model IDs. Not supported by Claude.",
				"operationId": "listModels",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"api_key"},
								"properties": map[string]interface{}{
									"provider":        map[string]interface{}{"type": "string", "description": "LLM provider (openai/claude)", "example": "openai"},
									"context_profile": map[string]interface{}{"type": "string", "description": "Context configuration for previewing the default model window"},
									"base_url":        map[string]interface{}{"type": "string", "description": "API base URL (optional)"},
									"api_key":         map[string]interface{}{"type": "string", "description": "API key"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Get result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"success":   map[string]interface{}{"type": "boolean"},
										"supported": map[string]interface{}{"type": "boolean"},
										"error":     map[string]interface{}{"type": "string"},
										"models":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
										"model_defaults": map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{
											"type": "object", "properties": map[string]interface{}{
												"context_window": map[string]interface{}{"type": "integer"},
												"image_input":    map[string]interface{}{"type": "boolean"},
											},
										}},
										"count": map[string]interface{}{"type": "integer"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/config/cve-validation": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Get CVE-driven validation configuration",
				"description": "Returns the effective cve_validation configuration. The NVD API key is never returned; nvd_api_key_set indicates whether one is stored. Requires config:read.",
				"operationId": "getCVEValidationConfig",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "CVE validation configuration",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationConfig"}},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing config:read permission"},
					"500": map[string]interface{}{"description": "Configuration could not be read"},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Configuration management"},
				"summary":     "Update CVE-driven validation configuration",
				"description": "Overlays provided fields onto the current cve_validation section, validates bounds, persists the section, and updates the live configuration used by the background worker. Omitted fields keep their current values. Set clear_nvd_api_key to true to remove the stored NVD API key. Requires config:write.",
				"operationId": "updateCVEValidationConfig",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationConfigUpdate"}},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Saved CVE validation configuration",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{"schema": map[string]interface{}{"$ref": "#/components/schemas/CVEValidationConfig"}},
						},
					},
					"400": map[string]interface{}{"description": "Invalid configuration payload or out-of-bounds values"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing config:write permission"},
					"500": map[string]interface{}{"description": "Configuration could not be saved"},
				},
			},
		},
	}
}

func openAPIPathsStorage() map[string]interface{} {
	return map[string]interface{}{
		"/api/storage/meta": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Storage cleanup"},
				"summary":     "Get storage cleanup policy",
				"description": "Returns the automatic cleanup switch, interval, grace window, and the enabled status and retention days for all cleanup categories",
				"operationId": "getStorageMeta",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
					"403": map[string]interface{}{
						"description": "Missing storage:read permission",
					},
				},
			},
		},
		"/api/storage/status": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Storage cleanup"},
				"summary":     "Get runtime storage usage",
				"description": "Returns filesystem capacity (including inodes), usage and reclaimable space per category; results are cached with a short TTL",
				"operationId": "getStorageStatus",
				"parameters": []interface{}{
					map[string]interface{}{
						"name":        "refresh",
						"in":          "query",
						"description": "When true, forces a fresh directory walk, bypassing the cache",
						"required":    false,
						"schema":      map[string]interface{}{"type": "boolean"},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
					"403": map[string]interface{}{
						"description": "Missing storage:read permission",
					},
				},
			},
		},
		"/api/storage/cleanup": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Storage cleanup"},
				"summary":     "Preview or execute runtime storage cleanup",
				"description": "Defaults to dry_run=true (count only, no deletion); actual deletion requires both dry_run=false and confirm=true. Only enabled categories are processed, and only one cleanup can run at a time",
				"operationId": "runStorageCleanup",
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"dry_run": map[string]interface{}{
										"type":        "boolean",
										"description": "Treated as true when omitted",
									},
									"confirm": map[string]interface{}{
										"type":        "boolean",
										"description": "Must be true when dry_run=false",
									},
									"categories": map[string]interface{}{
										"type":        "array",
										"description": "Limit categories; omitted means all enabled categories",
										"items":       map[string]interface{}{"type": "string"},
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Execution completed (or preview completed)",
					},
					"400": map[string]interface{}{
						"description": "Missing confirm, or an unregistered category key",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
					"403": map[string]interface{}{
						"description": "Missing storage:write permission",
					},
					"409": map[string]interface{}{
						"description": "A cleanup is already running",
					},
				},
			},
		},
	}
}

func openAPIPathsExternalMcp() map[string]interface{} {
	return map[string]interface{}{
		"/api/external-mcp": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "List external MCPs",
				"description": "Get all external MCP configurations and statuses",
				"operationId": "getExternalMCPs",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"servers": map[string]interface{}{
											"type":        "object",
											"description": "MCP server configuration",
											"additionalProperties": map[string]interface{}{
												"$ref": "#/components/schemas/ExternalMCPResponse",
											},
										},
										"stats": map[string]interface{}{
											"type":        "object",
											"description": "Statistics",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/external-mcp/stats": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Get external MCP statistics",
				"description": "Get external MCP statistics",
				"operationId": "getExternalMCPStats",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":        "object",
									"description": "Statistics",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/external-mcp/{name}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Get external MCP",
				"description": "Get configuration and status for the specified external MCP",
				"operationId": "getExternalMCP",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "MCP name",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ExternalMCPResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "MCP not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Add or update external MCP",
				"description": "Add a new external MCP configuration or update an existing one.\n**Transport modes**:\nTwo transport modes are supported:\n**1. stdio (standard input/output)**:\n```json\n{\n  \"config\": {\n    \"enabled\": true,\n    \"command\": \"node\",\n    \"args\": [\"/path/to/mcp-server.js\"],\n    \"env\": {}\n  }\n}\n```\n**2. sse (Server-Sent Events)**:\n```json\n{\n  \"config\": {\n    \"enabled\": true,\n    \"transport\": \"sse\",\n    \"url\": \"http://127.0.0.1:8082/sse\",\n    \"timeout\": 30\n  }\n}\n```\n**Configuration parameters**:\n- `enabled`: whether enabled (boolean, required)\n- `command`: command (required in stdio mode, e.g. \"node\", \"python\")\n- `args`: command argument array (required in stdio mode)\n- `env`: environment variables (object, optional)\n- `transport`: transport mode (\"stdio\" or \"sse\", required in sse mode)\n- `url`: SSE endpoint URL (required in sse mode)\n- `timeout`: timeout (seconds, optional, default 30)\n- `description`: description (optional)",
				"operationId": "addOrUpdateExternalMCP",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "MCP name (unique identifier)",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/AddOrUpdateExternalMCPRequest",
							},
							"examples": map[string]interface{}{
								"stdio": map[string]interface{}{
									"summary":     "stdio mode configuration",
									"description": "Connect to an external MCP server via standard input/output",
									"value": map[string]interface{}{
										"config": map[string]interface{}{
											"enabled":     true,
											"command":     "node",
											"args":        []string{"/path/to/mcp-server.js"},
											"env":         map[string]interface{}{},
											"timeout":     30,
											"description": "Node.js MCP server",
										},
									},
								},
								"sse": map[string]interface{}{
									"summary":     "SSE mode configuration",
									"description": "Connect to an external MCP server via Server-Sent Events",
									"value": map[string]interface{}{
										"config": map[string]interface{}{
											"enabled":     true,
											"transport":   "sse",
											"url":         "http://127.0.0.1:8082/sse",
											"timeout":     30,
											"description": "SSE MCP server",
										},
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Operation successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{
											"type":    "string",
											"example": "External MCP configuration saved",
										},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters (e.g. invalid configuration format, missing required fields, etc.)",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/Error",
								},
								"example": map[string]interface{}{
									"error": "stdio mode requires command and args parameters",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Delete external MCP",
				"description": "Delete the specified external MCP configuration",
				"operationId": "deleteExternalMCP",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "MCP name",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
					},
					"404": map[string]interface{}{
						"description": "MCP not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/external-mcp/{name}/start": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Start external MCP",
				"description": "Start the specified external MCP server",
				"operationId": "startExternalMCP",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "MCP name",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Started successfully",
					},
					"404": map[string]interface{}{
						"description": "MCP not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/external-mcp/{name}/stop": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"External MCP management"},
				"summary":     "Stop external MCP",
				"description": "Stop the specified external MCP server",
				"operationId": "stopExternalMCP",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "MCP name",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Stopped successfully",
					},
					"404": map[string]interface{}{
						"description": "MCP not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
	}
}

func openAPIPathsKnowledge1() map[string]interface{} {
	return map[string]interface{}{
		"/api/knowledge/categories": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Get categories",
				"description": "Get all categories in the knowledge base",
				"operationId": "getKnowledgeCategories",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"categories": map[string]interface{}{
											"type":        "array",
											"description": "Category list",
											"items": map[string]interface{}{
												"type": "string",
											},
										},
										"enabled": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether the knowledge base is enabled",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/items": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "List knowledge items",
				"description": "Get all knowledge items in the knowledge base",
				"operationId": "getKnowledgeItems",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"items": map[string]interface{}{
											"type":        "array",
											"description": "Knowledge item list",
										},
										"enabled": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether the knowledge base is enabled",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Create knowledge item",
				"description": "Create a new knowledge item",
				"operationId": "createKnowledgeItem",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":        "object",
								"description": "Knowledge item data",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Created successfully",
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/items/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Get knowledge item",
				"description": "Get detailed information for the specified knowledge item",
				"operationId": "getKnowledgeItem",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Knowledge item ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
					},
					"404": map[string]interface{}{
						"description": "Knowledge item not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Update knowledge item",
				"description": "Update the specified knowledge item",
				"operationId": "updateKnowledgeItem",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Knowledge item ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":        "object",
								"description": "Knowledge item data",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Updated successfully",
					},
					"404": map[string]interface{}{
						"description": "Knowledge item not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Delete knowledge item",
				"description": "Delete the specified knowledge item",
				"operationId": "deleteKnowledgeItem",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Knowledge item ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
					},
					"404": map[string]interface{}{
						"description": "Knowledge item not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/index-status": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Get index status",
				"description": "Get the build status of the knowledge base index",
				"operationId": "getIndexStatus",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"enabled": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether the knowledge base is enabled",
										},
										"total_items": map[string]interface{}{
											"type":        "integer",
											"description": "Total knowledge items",
										},
										"indexed_items": map[string]interface{}{
											"type":        "integer",
											"description": "Indexed knowledge items",
										},
										"progress_percent": map[string]interface{}{
											"type":        "number",
											"description": "Indexing progress percentage",
										},
										"is_complete": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether indexing is complete",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/index": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Build index",
				"description": "Build the knowledge base vector index. By default, only items without vectors are processed; mode=full rebuilds everything.",
				"operationId": "startKnowledgeIndex",
				"parameters": []map[string]interface{}{
					{
						"name":        "mode",
						"in":          "query",
						"required":    false,
						"description": "Index mode: missing (default, fill missing vectors) or full (full rebuild)",
						"schema": map[string]interface{}{
							"type":    "string",
							"enum":    []string{"missing", "full"},
							"default": "missing",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Index task started",
					},
					"400": map[string]interface{}{
						"description": "Invalid mode parameter",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
					"409": map[string]interface{}{
						"description": "An index task is already in progress",
					},
				},
			},
		},
		"/api/knowledge/scan": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Scan knowledge base",
				"description": "Scan the knowledge base directory and import new knowledge files",
				"operationId": "scanKnowledgeBase",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Scan task started",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/search": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Search knowledge base",
				"description": "Search the knowledge base for relevant content. Uses vector retrieval to return the most relevant results by semantic similarity (cosine) between the query and knowledge fragments.\n**Search notes**:\n- Semantic similarity search: embeddings + cosine similarity, with configurable similarity threshold and TopK\n- Filter by metadata such as risk type (e.g. SQL injection, XSS, file upload, etc.)\n- It is recommended to call `/api/knowledge/categories` first to get the available risk type list\n**Usage example**:\n```json\n{\n  \"query\": \"Methods for detecting SQL injection vulnerabilities\",\n  \"riskType\": \"SQL injection\",\n  \"topK\": 5,\n  \"threshold\": 0.7\n}\n```",
				"operationId": "searchKnowledge",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"query"},
								"properties": map[string]interface{}{
									"query": map[string]interface{}{
										"type":        "string",
										"description": "Search query content describing the security knowledge topic you want to learn about (required)",
										"example":     "Methods for detecting SQL injection vulnerabilities",
									},
									"riskType": map[string]interface{}{
										"type":        "string",
										"description": "Optional: specify a risk type (e.g. SQL injection, XSS, file upload, etc.). It is recommended to call `/api/knowledge/categories` first to get the available risk type list, then use the correct risk type for precise search, which greatly reduces retrieval time. If omitted, all types are searched.",
										"example":     "SQL injection",
									},
									"topK": map[string]interface{}{
										"type":        "integer",
										"description": "Optional: number of Top-K results to return, default 5",
										"default":     5,
										"minimum":     1,
										"maximum":     50,
										"example":     5,
									},
									"threshold": map[string]interface{}{
										"type":        "number",
										"format":      "float",
										"description": "Optional: similarity threshold (between 0 and 1), default 0.7. Only results with similarity greater than or equal to this value are returned",
										"default":     0.7,
										"minimum":     0,
										"maximum":     1,
										"example":     0.7,
									},
								},
							},
							"examples": map[string]interface{}{
								"basic": map[string]interface{}{
									"summary":     "Basic search",
									"description": "Simplest search using only the query content",
									"value": map[string]interface{}{
										"query": "Methods for detecting SQL injection vulnerabilities",
									},
								},
								"withRiskType": map[string]interface{}{
									"summary":     "Search by risk type",
									"description": "Precise search with a specified risk type",
									"value": map[string]interface{}{
										"query":     "Methods for detecting SQL injection vulnerabilities",
										"riskType":  "SQL injection",
										"topK":      5,
										"threshold": 0.7,
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Search successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"results": map[string]interface{}{
											"type":        "array",
											"description": "Search result list; each result contains item (knowledge item info), chunks (matched knowledge fragments), and score (similarity score)",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"item": map[string]interface{}{
														"type":        "object",
														"description": "Knowledge item information",
													},
													"chunks": map[string]interface{}{
														"type":        "array",
														"description": "List of matched knowledge fragments",
													},
													"score": map[string]interface{}{
														"type":        "number",
														"description": "Similarity score (between 0 and 1)",
													},
												},
											},
										},
										"enabled": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether the knowledge base is enabled",
										},
									},
								},
								"example": map[string]interface{}{
									"results": []map[string]interface{}{
										{
											"item": map[string]interface{}{
												"id":       "item-1",
												"title":    "SQL injection vulnerability detection",
												"category": "SQL injection",
											},
											"chunks": []map[string]interface{}{
												{
													"text": "Methods for detecting SQL injection vulnerabilities include...",
												},
											},
											"score": 0.85,
										},
									},
									"enabled": true,
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters (e.g. query is empty)",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/Error",
								},
								"example": map[string]interface{}{
									"error": "Query cannot be empty",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
					"500": map[string]interface{}{
						"description": "Internal server error (e.g. knowledge base not enabled or retrieval failed)",
					},
				},
			},
		},
		"/api/knowledge/retrieval-logs": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Get retrieval logs",
				"description": "Get knowledge base retrieval logs",
				"operationId": "getRetrievalLogs",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"logs": map[string]interface{}{
											"type":        "array",
											"description": "Retrieval log list",
										},
										"enabled": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether the knowledge base is enabled",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
	}
}

func openAPIPathsKnowledge2() map[string]interface{} {
	return map[string]interface{}{
		"/api/knowledge/retrieval-logs/{id}": map[string]interface{}{
			"delete": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Delete retrieval log",
				"description": "Delete the specified retrieval log",
				"operationId": "deleteRetrievalLog",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Log ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
					},
					"404": map[string]interface{}{
						"description": "Log not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/knowledge/stats": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Knowledge base"},
				"summary":     "Get knowledge base statistics",
				"description": "Get overall knowledge base statistics, including category count and item count.",
				"operationId": "getKnowledgeStats",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"enabled":          map[string]interface{}{"type": "boolean", "description": "Whether the knowledge base is enabled"},
										"total_categories": map[string]interface{}{"type": "integer", "description": "Total categories"},
										"total_items":      map[string]interface{}{"type": "integer", "description": "Total items"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
	}
}

func openAPIPathsTerminal() map[string]interface{} {
	return map[string]interface{}{
		"/api/terminal/run": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Terminal"},
				"summary":     "Execute terminal command",
				"description": "Execute a Shell command on the server and return the result.",
				"operationId": "terminalRun",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"command"},
								"properties": map[string]interface{}{
									"command": map[string]interface{}{"type": "string", "description": "Command to execute"},
									"shell":   map[string]interface{}{"type": "string", "description": "Shell type (default sh/cmd)"},
									"cwd":     map[string]interface{}{"type": "string", "description": "Working directory (optional)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Execution completed",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"stdout":    map[string]interface{}{"type": "string", "description": "Standard output"},
										"stderr":    map[string]interface{}{"type": "string", "description": "Standard error"},
										"exit_code": map[string]interface{}{"type": "integer", "description": "Exit code"},
										"error":     map[string]interface{}{"type": "string", "description": "Execution error (optional)"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/terminal/run/stream": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Terminal"},
				"summary":     "Stream terminal command",
				"description": "Execute a Shell command with SSE streaming and return output in real time. Each event contains JSON: {\"t\": \"out\"|\"err\"|\"exit\", \"d\": \"data\", \"c\": exitCode}",
				"operationId": "terminalRunStream",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"command"},
								"properties": map[string]interface{}{
									"command": map[string]interface{}{"type": "string", "description": "Command to execute"},
									"shell":   map[string]interface{}{"type": "string", "description": "Shell type (default sh/cmd)"},
									"cwd":     map[string]interface{}{"type": "string", "description": "Working directory (optional)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "SSE event stream",
						"content": map[string]interface{}{
							"text/event-stream": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":        "string",
									"description": "Server-Sent Events stream; each event is JSON: {\"t\":\"out|err|exit\",\"d\":\"data\",\"c\":exitCode}",
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/terminal/ws": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Terminal"},
				"summary":     "WebSocket terminal",
				"description": "Establish an interactive terminal connection via WebSocket, with PTY support. The client sends text/binary data as command input, or sends JSON: {\"type\":\"resize\",\"cols\":80,\"rows\":24} to resize the terminal. The server returns binary PTY output.",
				"operationId": "terminalWS",
				"responses": map[string]interface{}{
					"101": map[string]interface{}{"description": "WebSocket connection established"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
	}
}

func openAPIPathsWebshell() map[string]interface{} {
	return map[string]interface{}{
		"/api/webshell/connections": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "List WebShell connections",
				"description": "Get the list of all saved WebShell connection configurations.",
				"operationId": "listWebshellConnections",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "array",
									"items": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"id":         map[string]interface{}{"type": "string", "description": "Connection ID"},
											"url":        map[string]interface{}{"type": "string", "description": "WebShell URL"},
											"password":   map[string]interface{}{"type": "string", "description": "Connection password"},
											"type":       map[string]interface{}{"type": "string", "description": "Shell type", "enum": []string{"php", "asp", "aspx", "jsp", "custom"}},
											"method":     map[string]interface{}{"type": "string", "description": "Request method", "enum": []string{"get", "post"}},
											"cmd_param":  map[string]interface{}{"type": "string", "description": "Command parameter name"},
											"remark":     map[string]interface{}{"type": "string", "description": "Notes"},
											"created_at": map[string]interface{}{"type": "string", "format": "date-time"},
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Create WebShell connection",
				"description": "Save a new WebShell connection configuration.",
				"operationId": "createWebshellConnection",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"url"},
								"properties": map[string]interface{}{
									"url":       map[string]interface{}{"type": "string", "description": "WebShell URL"},
									"password":  map[string]interface{}{"type": "string", "description": "Connection password"},
									"type":      map[string]interface{}{"type": "string", "description": "Shell type", "enum": []string{"php", "asp", "aspx", "jsp", "custom"}},
									"method":    map[string]interface{}{"type": "string", "description": "Request method", "enum": []string{"get", "post"}},
									"cmd_param": map[string]interface{}{"type": "string", "description": "Command parameter name"},
									"remark":    map[string]interface{}{"type": "string", "description": "Notes"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Created successfully"},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/webshell/connections/{id}": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Update WebShell connection",
				"description": "Update an existing WebShell connection configuration.",
				"operationId": "updateWebshellConnection",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"url":       map[string]interface{}{"type": "string"},
									"password":  map[string]interface{}{"type": "string"},
									"type":      map[string]interface{}{"type": "string", "enum": []string{"php", "asp", "aspx", "jsp", "custom"}},
									"method":    map[string]interface{}{"type": "string", "enum": []string{"get", "post"}},
									"cmd_param": map[string]interface{}{"type": "string"},
									"remark":    map[string]interface{}{"type": "string"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Updated successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Connection not found"},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Delete WebShell connection",
				"description": "Delete the specified WebShell connection configuration.",
				"operationId": "deleteWebshellConnection",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Deleted successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Connection not found"},
				},
			},
		},
		"/api/webshell/connections/{id}/state": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Get connection state",
				"description": "Get saved state data for a WebShell connection.",
				"operationId": "getWebshellConnectionState",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"state": map[string]interface{}{"type": "object", "description": "State data (arbitrary JSON)"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Save connection state",
				"description": "Save state data for a WebShell connection.",
				"operationId": "saveWebshellConnectionState",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"state": map[string]interface{}{"type": "object", "description": "State data (arbitrary JSON)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Saved successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/webshell/connections/{id}/ai-history": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Get AI conversation history",
				"description": "Get AI-assisted conversation history messages for the specified WebShell connection.",
				"operationId": "getWebshellAIHistory",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"conversationId": map[string]interface{}{"type": "string"},
										"messages": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"id":        map[string]interface{}{"type": "string"},
													"role":      map[string]interface{}{"type": "string"},
													"content":   map[string]interface{}{"type": "string"},
													"createdAt": map[string]interface{}{"type": "string", "format": "date-time"},
												},
											},
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/webshell/connections/{id}/ai-conversations": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "List AI conversations",
				"description": "Get the list of all AI-assisted conversations for the specified WebShell connection.",
				"operationId": "listWebshellAIConversations",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "description": "Connection ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "array",
									"items": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"id":        map[string]interface{}{"type": "string"},
											"title":     map[string]interface{}{"type": "string"},
											"createdAt": map[string]interface{}{"type": "string", "format": "date-time"},
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/webshell/exec": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "Execute WebShell command",
				"description": "Execute a remote command through the specified WebShell connection.",
				"operationId": "webshellExec",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"url", "command"},
								"properties": map[string]interface{}{
									"url":       map[string]interface{}{"type": "string", "description": "WebShell URL"},
									"password":  map[string]interface{}{"type": "string"},
									"type":      map[string]interface{}{"type": "string", "enum": []string{"php", "asp", "aspx", "jsp", "custom"}},
									"method":    map[string]interface{}{"type": "string", "enum": []string{"get", "post"}},
									"cmd_param": map[string]interface{}{"type": "string"},
									"command":   map[string]interface{}{"type": "string", "description": "Command to execute"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Execution result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"ok":        map[string]interface{}{"type": "boolean"},
										"output":    map[string]interface{}{"type": "string", "description": "Command output"},
										"error":     map[string]interface{}{"type": "string", "description": "Error message"},
										"http_code": map[string]interface{}{"type": "integer", "description": "HTTP response code"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/webshell/file": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"WebShell management"},
				"summary":     "WebShell file operation",
				"description": "Perform remote file operations through WebShell (list directory, read/write files, create directory, rename, delete, upload, etc.).",
				"operationId": "webshellFileOp",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"url", "action", "path"},
								"properties": map[string]interface{}{
									"url":         map[string]interface{}{"type": "string", "description": "WebShell URL"},
									"password":    map[string]interface{}{"type": "string"},
									"type":        map[string]interface{}{"type": "string", "enum": []string{"php", "asp", "aspx", "jsp", "custom"}},
									"method":      map[string]interface{}{"type": "string", "enum": []string{"get", "post"}},
									"cmd_param":   map[string]interface{}{"type": "string"},
									"action":      map[string]interface{}{"type": "string", "description": "Operation type", "enum": []string{"list", "read", "delete", "write", "mkdir", "rename", "upload", "upload_chunk"}},
									"path":        map[string]interface{}{"type": "string", "description": "Target file/directory path"},
									"target_path": map[string]interface{}{"type": "string", "description": "Target path (used for rename)"},
									"content":     map[string]interface{}{"type": "string", "description": "File content (used for write/upload)"},
									"chunk_index": map[string]interface{}{"type": "integer", "description": "Chunk index (used for upload_chunk)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Operation result",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"ok":     map[string]interface{}{"type": "boolean"},
										"output": map[string]interface{}{"type": "string"},
										"error":  map[string]interface{}{"type": "string"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
	}
}

func openAPIPathsMcp() map[string]interface{} {
	return map[string]interface{}{
		"/api/mcp": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"MCP"},
				"summary":     "MCP endpoint",
				"description": "MCP (Model Context Protocol) endpoint for handling MCP protocol requests.\n**Protocol notes**:\nThis endpoint follows the JSON-RPC 2.0 specification and supports the following methods:\n**1. initialize** - Initialize an MCP connection\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"init-1\",\n  \"method\": \"initialize\",\n  \"params\": {\n    \"protocolVersion\": \"2024-11-05\",\n    \"capabilities\": {},\n    \"clientInfo\": {\n      \"name\": \"MyClient\",\n      \"version\": \"1.0.0\"\n    }\n  }\n}\n```\n**2. tools/list** - List all available tools\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"list-1\",\n  \"method\": \"tools/list\",\n  \"params\": {}\n}\n```\n**3. tools/call** - Call a tool\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"call-1\",\n  \"method\": \"tools/call\",\n  \"params\": {\n    \"name\": \"nmap\",\n    \"arguments\": {\n      \"target\": \"192.168.1.1\",\n      \"ports\": \"80,443\"\n    }\n  }\n}\n```\n**4. prompts/list** - List all prompt templates\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"prompts-list-1\",\n  \"method\": \"prompts/list\",\n  \"params\": {}\n}\n```\n**5. prompts/get** - Get a prompt template\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"prompt-get-1\",\n  \"method\": \"prompts/get\",\n  \"params\": {\n    \"name\": \"prompt-name\",\n    \"arguments\": {}\n  }\n}\n```\n**6. resources/list** - List all resources\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"resources-list-1\",\n  \"method\": \"resources/list\",\n  \"params\": {}\n}\n```\n**7. resources/read** - Read resource content\n```json\n{\n  \"jsonrpc\": \"2.0\",\n  \"id\": \"resource-read-1\",\n  \"method\": \"resources/read\",\n  \"params\": {\n    \"uri\": \"resource://example\"\n  }\n}\n```\n**Error codes**:\n- `-32700`: Parse error - JSON parse error\n- `-32600`: Invalid Request - Invalid request\n- `-32601`: Method not found - Method does not exist\n- `-32602`: Invalid params - Invalid params\n- `-32603`: Internal error - Internal error",
				"operationId": "mcpEndpoint",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/MCPMessage",
							},
							"examples": map[string]interface{}{
								"listTools": map[string]interface{}{
									"summary":     "List all tools",
									"description": "Get the list of all available MCP tools in the system",
									"value": map[string]interface{}{
										"jsonrpc": "2.0",
										"id":      "list-tools-1",
										"method":  "tools/list",
										"params":  map[string]interface{}{},
									},
								},
								"callTool": map[string]interface{}{
									"summary":     "Invoke tool",
									"description": "Invoke the specified MCP tool",
									"value": map[string]interface{}{
										"jsonrpc": "2.0",
										"id":      "call-tool-1",
										"method":  "tools/call",
										"params": map[string]interface{}{
											"name": "nmap",
											"arguments": map[string]interface{}{
												"target": "192.168.1.1",
												"ports":  "80,443",
											},
										},
									},
								},
								"initialize": map[string]interface{}{
									"summary":     "Initialize connection",
									"description": "Initialize an MCP connection and retrieve server capabilities",
									"value": map[string]interface{}{
										"jsonrpc": "2.0",
										"id":      "init-1",
										"method":  "initialize",
										"params": map[string]interface{}{
											"protocolVersion": "2024-11-05",
											"capabilities":    map[string]interface{}{},
											"clientInfo": map[string]interface{}{
												"name":    "MyClient",
												"version": "1.0.0",
											},
										},
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "MCP response (JSON-RPC 2.0 format)",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MCPResponse",
								},
								"examples": map[string]interface{}{
									"success": map[string]interface{}{
										"summary":     "Success response",
										"description": "Example response for a successful tool invocation",
										"value": map[string]interface{}{
											"jsonrpc": "2.0",
											"id":      "call-tool-1",
											"result": map[string]interface{}{
												"content": []map[string]interface{}{
													{
														"type": "text",
														"text": "Tool execution result...",
													},
												},
												"isError": false,
											},
										},
									},
									"error": map[string]interface{}{
										"summary":     "Error response",
										"description": "Example response for a failed tool invocation",
										"value": map[string]interface{}{
											"jsonrpc": "2.0",
											"id":      "call-tool-1",
											"error": map[string]interface{}{
												"code":    -32601,
												"message": "Tool not found",
												"data":    "Tool 'unknown-tool' does not exist",
											},
										},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request format (JSON parse failure)",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MCPResponse",
								},
								"example": map[string]interface{}{
									"id": nil,
									"error": map[string]interface{}{
										"code":    -32700,
										"message": "Parse error",
										"data":    "unexpected end of JSON input",
									},
									"jsonrpc": "2.0",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
					"405": map[string]interface{}{
						"description": "Method not allowed (POST only)",
					},
				},
			},
		},
	}
}
