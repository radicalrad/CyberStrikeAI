package handler

// Path fragments for the chat API surface. Generated from the original spec literal.

func openAPIPathsAuth() map[string]interface{} {
	return map[string]interface{}{
		"/api/auth/login": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Authentication"},
				"summary":     "User login",
				"description": "Log in with a password to obtain an authentication token",
				"operationId": "login",
				"security":    []map[string]interface{}{},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/LoginRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Login successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/LoginResponse",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Invalid password",
					},
				},
			},
		},
		"/api/auth/logout": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Authentication"},
				"summary":     "User logout",
				"description": "Log out the current session and invalidate the token",
				"operationId": "logout",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Logout successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{
											"type":    "string",
											"example": "Logged out",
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
		"/api/auth/change-password": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Authentication"},
				"summary":     "Change password",
				"description": "Change the login password; all sessions become invalid after the change",
				"operationId": "changePassword",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/ChangePasswordRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Password changed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{
											"type":    "string",
											"example": "Password updated; please log in again with the new password",
										},
									},
								},
							},
						},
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
		"/api/auth/validate": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Authentication"},
				"summary":     "Validate token",
				"description": "Validate whether the current token is valid",
				"operationId": "validateToken",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Token valid",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"token": map[string]interface{}{
											"type":        "string",
											"description": "Token",
										},
										"expires_at": map[string]interface{}{
											"type":        "string",
											"format":      "date-time",
											"description": "Expiration time",
										},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Token invalid or expired",
					},
				},
			},
		},
	}
}

func openAPIPathsConversations() map[string]interface{} {
	return map[string]interface{}{
		"/api/conversations": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Create conversation",
				"description": "Create a new security testing conversation.\n**Important notes**:\n- ✅ Created conversations are **immediately saved to the database**\n- ✅ The frontend page **automatically refreshes** to show the new conversation\n- ✅ **Fully consistent** with conversations created from the frontend\n**Two ways to create a conversation**:\n**Option 1 (recommended):** Send a message directly to `/api/agent` **without** the `conversationId` parameter; the system automatically creates a new conversation and sends the message. This is the simplest way to create and send in one step.\n**Option 2:** First call this endpoint to create an empty conversation, then use the returned `conversationId` to send a message via `/api/agent`. Useful when you need to create a conversation first and send messages later.\n**Example**:\n```json\n{\n  \"title\": \"Web application security testing\"\n}\n```",
				"operationId": "createConversation",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/CreateConversationRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Conversation created successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/Conversation",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
					},
				},
			},
			"get": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "List conversations",
				"description": "Get the conversation list with pagination and search support",
				"operationId": "listConversations",
				"parameters": []map[string]interface{}{
					{
						"name":        "limit",
						"in":          "query",
						"required":    false,
						"description": "Maximum number of results to return",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 50,
							"minimum": 1,
							"maximum": 100,
						},
					},
					{
						"name":        "offset",
						"in":          "query",
						"required":    false,
						"description": "Offset",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 0,
							"minimum": 0,
						},
					},
					{
						"name":        "search",
						"in":          "query",
						"required":    false,
						"description": "Search keyword",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "project_id",
						"in":          "query",
						"required":    false,
						"description": "Filter by project; pass __none__ to show only conversations not bound to a project",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "sort_by",
						"in":          "query",
						"required":    false,
						"description": "Sort field: updated_at (default) or created_at",
						"schema": map[string]interface{}{
							"type": "string",
							"enum": []string{"updated_at", "created_at"},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "array",
									"items": map[string]interface{}{
										"$ref": "#/components/schemas/Conversation",
									},
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
				},
			},
		},
		"/api/conversations/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Get conversation details",
				"description": "Get detailed information for the specified conversation, including conversation info and message list",
				"operationId": "getConversation",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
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
									"$ref": "#/components/schemas/ConversationDetail",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Update conversation",
				"description": "Update conversation title",
				"operationId": "updateConversation",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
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
								"$ref": "#/components/schemas/UpdateConversationRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Updated successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/Conversation",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters",
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Delete conversation",
				"description": "Delete the specified conversation and its session data (messages, attack chain, etc.). **Vulnerability records are retained**; only their association with the conversation is removed. **This operation cannot be undone**.",
				"operationId": "deleteConversation",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{
											"type":        "string",
											"description": "Success message",
											"example":     "Deleted successfully",
										},
									},
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
					},
				},
			},
		},
		"/api/conversations/{id}/project": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Set conversation project",
				"description": "Bind or unbind a conversation to/from a project for the shared fact blackboard",
				"operationId": "setConversationProject",
				"parameters": []map[string]interface{}{
					{
						"name": "id", "in": "path", "required": true,
						"description": "Conversation ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/SetConversationProjectRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Set successfully"},
					"400": map[string]interface{}{"description": "Project not found or invalid parameters"},
					"404": map[string]interface{}{"description": "Conversation not found"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/conversations/{id}/results": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Get conversation results",
				"description": "Get execution results for the specified conversation, including messages, vulnerability information, and execution results",
				"operationId": "getConversationResults",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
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
									"$ref": "#/components/schemas/ConversationResults",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Conversation not found or results not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized; a valid token is required",
					},
				},
			},
		},
		"/api/conversations/{id}/pinned": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Conversation management"},
				"summary":     "Pin conversation",
				"description": "Set or unset the pinned state of a conversation",
				"operationId": "updateConversationPinned",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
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
								"type":     "object",
								"required": []string{"pinned"},
								"properties": map[string]interface{}{
									"pinned": map[string]interface{}{
										"type":        "boolean",
										"description": "Pinned",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Updated successfully",
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/conversations/{id}/delete-turn": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Delete conversation turn",
				"description": "Delete the conversation turn containing the specified message (all messages from that turn's user message up to, but not including, the next turn's user message), and clear the last_react state.",
				"operationId": "deleteConversationTurn",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"messageId"},
								"properties": map[string]interface{}{
									"messageId": map[string]interface{}{
										"type":        "string",
										"description": "Anchor message ID identifying the turn to delete",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"deletedMessageIds": map[string]interface{}{
											"type":        "array",
											"items":       map[string]interface{}{"type": "string"},
											"description": "List of deleted message IDs",
										},
										"message": map[string]interface{}{
											"type":    "string",
											"example": "ok",
										},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters or deletion failed"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Conversation not found"},
				},
			},
		},
	}
}

func openAPIPathsAgent() map[string]interface{} {
	return map[string]interface{}{
		"/api/agent": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Send a message and get an AI reply (Pi single agent, non-streaming)",
				"description": "Send a message to the AI and get a reply (non-streaming). The **Pi** native runtime executes the single-agent MCP tool chain, with tool calls handed back to the Go gateway. **Does not depend on** `multi_agent.enabled`; `multi_agent.skills` / `multi_agent.runtime` etc. can take effect when consistent with the multi-agent main agent. Supports `webshellConnectionId`, roles, and attachments.",
				"operationId": "sendMessageAgentSingleAgent",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"message":              map[string]interface{}{"type": "string"},
									"conversationId":       map[string]interface{}{"type": "string"},
									"role":                 map[string]interface{}{"type": "string"},
									"webshellConnectionId": map[string]interface{}{"type": "string"},
									"finalization":         finalizationRequestSchema,
								},
								"required": []string{"message"},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Success. Only finalized=true indicates a successful final reply; when finalized=false, response is an incomplete/blocked explanation.",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{"$ref": "#/components/schemas/AgentChatResponse"},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"500": map[string]interface{}{"description": "Execution failed"},
				},
			},
		},
		"/api/agent/stream": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Send a message and get an AI reply (Pi single agent, SSE)",
				"description": "Send a message to the AI and get a streaming reply (SSE). Executed by the Agent **single-agent** ADK; event types are consistent with multi-agent streaming (including `tool_call` / `response_delta` / `thinking`, etc.). `response_start` / `response_delta` are only candidate/process output; only `type: response` with `data.finalized=true` indicates a successful final reply. When completed execution evidence is missing, a `finalization_auto_continue` event may be sent first, indicating that the server continues without injection based on the existing trace. When `data.finalized=false`, the message is an incomplete/blocked explanation. **Does not depend on** `multi_agent.enabled`.",
				"operationId": "sendMessageAgentSingleAgentStream",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"message":              map[string]interface{}{"type": "string"},
									"conversationId":       map[string]interface{}{"type": "string"},
									"role":                 map[string]interface{}{"type": "string"},
									"webshellConnectionId": map[string]interface{}{"type": "string"},
									"finalization":         finalizationRequestSchema,
								},
								"required": []string{"message"},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "text/event-stream (SSE)",
						"content": map[string]interface{}{
							"text/event-stream": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":        "string",
									"description": "SSE stream. The terminal response event data includes finalized, finalizable, status, completionReason, evidenceVerified, evidenceRefs, pendingExecutionIds, missingChecks; process events may include finalization_auto_continue.",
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

func openAPIPathsMultiAgent() map[string]interface{} {
	return map[string]interface{}{
		"/api/multi-agent": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Send a message and get an AI reply (Agent multi-agent, non-streaming)",
				"description": "Same request body as `POST /api/agent`, but executed by the **Pi** multi-agent runtime. Orchestration is specified by the request body's `orchestration` (`deep` | `plan_execute` | `supervisor`), defaulting to `deep`. **Prerequisite**: `multi_agent.enabled: true`; returns 404 JSON when not enabled. Supports `webshellConnectionId`.",
				"operationId": "sendMessageMultiAgent",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"message": map[string]interface{}{
										"type":        "string",
										"description": "Message to send (required)",
									},
									"conversationId": map[string]interface{}{
										"type":        "string",
										"description": "Conversation ID (optional; creates a new conversation if omitted)",
									},
									"role": map[string]interface{}{
										"type":        "string",
										"description": "Role name (optional)",
									},
									"webshellConnectionId": map[string]interface{}{
										"type":        "string",
										"description": "WebShell connection ID (optional; behaves consistently with Agent single/multi-agent streaming)",
									},
									"finalization": finalizationRequestSchema,
									"orchestration": map[string]interface{}{
										"type":        "string",
										"description": "Preset Agent orchestration: deep | plan_execute | supervisor; defaults to deep",
										"enum":        []string{"deep", "plan_execute", "supervisor"},
									},
									"agentProfile": map[string]interface{}{
										"type":        "string",
										"description": "Orchestration profile (main agent ID; see GET /api/multi-agent/profiles). Omitted follows the saved conversation selection; an empty string uses the project or mode default main agent. When specified, its orchestration mode overrides orchestration and it may only delegate to sub-agents in its allowlist.",
									},
								},
								"required": []string{"message"},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Success. Only finalized=true indicates a successful final reply; when finalized=false, response is an incomplete/blocked explanation.",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{"$ref": "#/components/schemas/AgentChatResponse"},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Multi-agent is not enabled or conversation not found"},
					"500": map[string]interface{}{"description": "Execution failed"},
				},
			},
		},
		"/api/multi-agent/stream": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Send a message and get an AI reply (Agent multi-agent, SSE)",
				"description": "Similar to `POST /api/agent/stream`; executed by the Agent multi-agent runtime. `orchestration` specifies deep / plan_execute / supervisor, defaulting to deep. `response_start` / `response_delta` are only candidate/process output; only `type: response` with `data.finalized=true` indicates a successful final reply. When completed execution evidence is missing, a `finalization_auto_continue` event may be sent first, indicating that the server continues without injection based on the existing trace. **Prerequisite**: `multi_agent.enabled: true`; when not enabled, the first SSE event is `type: error` followed by `done`. Supports `webshellConnectionId`.",
				"operationId": "sendMessageMultiAgentStream",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"message":              map[string]interface{}{"type": "string"},
									"conversationId":       map[string]interface{}{"type": "string"},
									"role":                 map[string]interface{}{"type": "string"},
									"webshellConnectionId": map[string]interface{}{"type": "string"},
									"finalization":         finalizationRequestSchema,
									"orchestration": map[string]interface{}{
										"type":        "string",
										"description": "deep | plan_execute | supervisor; defaults to deep",
										"enum":        []string{"deep", "plan_execute", "supervisor"},
									},
								},
								"required": []string{"message"},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "text/event-stream (SSE)",
						"content": map[string]interface{}{
							"text/event-stream": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":        "string",
									"description": "SSE stream. The terminal response event data includes finalized, finalizable, status, completionReason, evidenceVerified, evidenceRefs, pendingExecutionIds, missingChecks; process events may include finalization_auto_continue.",
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/multi-agent/profiles": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "List orchestration profiles",
				"description": "List all main agents (orchestration profiles) in the agents directory for selection by conversations, project defaults, batch queues, and workflow agent nodes (agent_profile).",
				"operationId": "listAgentProfiles",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"profiles": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"id":          map[string]interface{}{"type": "string", "description": "Orchestration profile ID"},
													"name":        map[string]interface{}{"type": "string"},
													"description": map[string]interface{}{"type": "string"},
													"mode":        map[string]interface{}{"type": "string", "enum": []string{"deep", "plan_execute", "supervisor"}},
													"subagents":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Subagent allowlist; empty means all"},
													"is_default":  map[string]interface{}{"type": "boolean", "description": "Whether this is the mode's default orchestrator"},
													"filename":    map[string]interface{}{"type": "string"},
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
		"/api/multi-agent/markdown-agents": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "List Markdown agents",
				"description": "Get the list of all multi-agent Markdown definition files.",
				"operationId": "listMarkdownAgents",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"agents": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"filename":        map[string]interface{}{"type": "string", "description": "Filename"},
													"id":              map[string]interface{}{"type": "string", "description": "Agent ID"},
													"name":            map[string]interface{}{"type": "string", "description": "Agent name"},
													"description":     map[string]interface{}{"type": "string", "description": "Agent description"},
													"is_orchestrator": map[string]interface{}{"type": "boolean", "description": "Whether orchestrator"},
													"kind":            map[string]interface{}{"type": "string", "description": "Orchestration type"},
													"mode":            map[string]interface{}{"type": "string", "description": "Main agent orchestration mode: deep | plan_execute | supervisor"},
													"subagents":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Subagent IDs this main agent may delegate to; empty means all"},
													"default":         map[string]interface{}{"type": "boolean", "description": "Whether the file declares itself as the mode's default main agent"},
													"is_default":      map[string]interface{}{"type": "boolean", "description": "Whether this is the effective default main agent for its mode"},
													"error":           map[string]interface{}{"type": "string", "description": "Non-empty when this file was not loaded"},
												},
											},
										},
										"dir": map[string]interface{}{"type": "string", "description": "Agent definition directory path"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "Create Markdown agent",
				"description": "Create a new multi-agent Markdown definition file.",
				"operationId": "createMarkdownAgent",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"name"},
								"properties": map[string]interface{}{
									"filename":       map[string]interface{}{"type": "string", "description": "Filename (optional, auto-generated)"},
									"id":             map[string]interface{}{"type": "string", "description": "Agent ID"},
									"name":           map[string]interface{}{"type": "string", "description": "Agent name"},
									"description":    map[string]interface{}{"type": "string", "description": "Agent description"},
									"tools":          map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Available tool list"},
									"instruction":    map[string]interface{}{"type": "string", "description": "Agent instructions"},
									"bind_role":      map[string]interface{}{"type": "string", "description": "Bound roles"},
									"max_iterations": map[string]interface{}{"type": "integer", "description": "Maximum iterations"},
									"kind":           map[string]interface{}{"type": "string", "description": "Orchestration type"},
									"raw":            map[string]interface{}{"type": "string", "description": "Raw Markdown content"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Created successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"filename": map[string]interface{}{"type": "string"},
										"message":  map[string]interface{}{"type": "string", "example": "Created"},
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
		"/api/multi-agent/markdown-agents/{filename}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "Get Markdown agent details",
				"description": "Get the detailed content of the specified Markdown agent definition file.",
				"operationId": "getMarkdownAgent",
				"parameters": []map[string]interface{}{
					{"name": "filename", "in": "path", "required": true, "description": "Filename", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"filename":        map[string]interface{}{"type": "string"},
										"raw":             map[string]interface{}{"type": "string", "description": "Raw Markdown content"},
										"id":              map[string]interface{}{"type": "string"},
										"name":            map[string]interface{}{"type": "string"},
										"description":     map[string]interface{}{"type": "string"},
										"tools":           map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
										"instruction":     map[string]interface{}{"type": "string"},
										"bind_role":       map[string]interface{}{"type": "string"},
										"max_iterations":  map[string]interface{}{"type": "integer"},
										"kind":            map[string]interface{}{"type": "string"},
										"is_orchestrator": map[string]interface{}{"type": "boolean"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Agent not found"},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "Update Markdown agent",
				"description": "Update the specified Markdown agent definition.",
				"operationId": "updateMarkdownAgent",
				"parameters": []map[string]interface{}{
					{"name": "filename", "in": "path", "required": true, "description": "Filename", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"name":           map[string]interface{}{"type": "string"},
									"description":    map[string]interface{}{"type": "string"},
									"tools":          map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
									"instruction":    map[string]interface{}{"type": "string"},
									"bind_role":      map[string]interface{}{"type": "string"},
									"max_iterations": map[string]interface{}{"type": "integer"},
									"kind":           map[string]interface{}{"type": "string"},
									"raw":            map[string]interface{}{"type": "string"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Updated successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{"type": "string", "example": "Saved"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Agent not found"},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Multi-agent Markdown"},
				"summary":     "Delete Markdown agent",
				"description": "Delete the specified Markdown agent definition file.",
				"operationId": "deleteMarkdownAgent",
				"parameters": []map[string]interface{}{
					{"name": "filename", "in": "path", "required": true, "description": "Filename", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{"type": "string", "example": "Deleted"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Agent not found"},
				},
			},
		},
	}
}

func openAPIPathsAgentLoop() map[string]interface{} {
	return map[string]interface{}{
		"/api/agent-loop/cancel": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Cancel task",
				"description": "Cancel the currently executing Agent Loop task",
				"operationId": "cancelAgentLoop",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/CancelAgentLoopRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Cancellation request submitted",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"status": map[string]interface{}{
											"type":    "string",
											"example": "cancelling",
										},
										"conversationId": map[string]interface{}{
											"type":        "string",
											"description": "Conversation ID",
										},
										"message": map[string]interface{}{
											"type":    "string",
											"example": "Cancellation request submitted; the task will stop after the current step completes.",
										},
									},
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "No running task found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/agent-loop/tasks": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "List running tasks",
				"description": "Get all running Agent Loop tasks",
				"operationId": "listAgentTasks",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"tasks": map[string]interface{}{
											"type":        "array",
											"description": "Task list",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/AgentTask",
											},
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
		"/api/agent-loop/tasks/completed": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "List completed tasks",
				"description": "Get recently completed Agent Loop task history",
				"operationId": "listCompletedTasks",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"tasks": map[string]interface{}{
											"type":        "array",
											"description": "Completed task list",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/AgentTask",
											},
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

func openAPIPathsAttackChain() map[string]interface{} {
	return map[string]interface{}{
		"/api/attack-chain/{conversationId}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Attack chain"},
				"summary":     "Get attack chain",
				"description": "Get attack chain visualization data for the specified conversation",
				"operationId": "getAttackChain",
				"parameters": []map[string]interface{}{
					{
						"name":        "conversationId",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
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
									"$ref": "#/components/schemas/AttackChain",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/attack-chain/{conversationId}/regenerate": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Attack chain"},
				"summary":     "Regenerate attack chain",
				"description": "Regenerate attack chain visualization data for the specified conversation",
				"operationId": "regenerateAttackChain",
				"parameters": []map[string]interface{}{
					{
						"name":        "conversationId",
						"in":          "path",
						"required":    true,
						"description": "Conversation ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Regenerated successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/AttackChain",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Conversation not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
	}
}

func openAPIPathsMessages() map[string]interface{} {
	return map[string]interface{}{
		"/api/messages/{id}/process-details": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation interaction"},
				"summary":     "Get message process details",
				"description": "Load execution process details for the specified message on demand with pagination, including tool calls, thinking process, and other events. Defaults to 50 items; pass full=1 explicitly to get all items for export or legacy integrations.",
				"operationId": "getMessageProcessDetails",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Message ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
					{
						"name":        "summary",
						"in":          "query",
						"required":    false,
						"description": "Return only a summary of process details (total / iterationCount / maxIteration)",
						"schema":      map[string]interface{}{"type": "boolean"},
					},
					{
						"name":        "limit",
						"in":          "query",
						"required":    false,
						"description": "Page size, default 50, max 500",
						"schema":      map[string]interface{}{"type": "integer", "default": 50, "maximum": 500},
					},
					{
						"name":        "offset",
						"in":          "query",
						"required":    false,
						"description": "Pagination offset, default 0",
						"schema":      map[string]interface{}{"type": "integer", "default": 0},
					},
					{
						"name":        "full",
						"in":          "query",
						"required":    false,
						"description": "Explicitly return full process details; recommended only for exports/legacy integration compatibility",
						"schema":      map[string]interface{}{"type": "boolean"},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"processDetails": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"id":             map[string]interface{}{"type": "string", "description": "Detail record ID"},
													"messageId":      map[string]interface{}{"type": "string", "description": "Owning message ID"},
													"conversationId": map[string]interface{}{"type": "string", "description": "Owning conversation ID"},
													"eventType":      map[string]interface{}{"type": "string", "description": "Event type (e.g. tool_call, thinking, etc.)"},
													"message":        map[string]interface{}{"type": "string", "description": "Event message"},
													"data":           map[string]interface{}{"description": "Additional event data (JSON object)"},
													"createdAt":      map[string]interface{}{"type": "string", "format": "date-time", "description": "Created at"},
												},
											},
										},
										"total":   map[string]interface{}{"type": "integer", "description": "Total process detail count"},
										"offset":  map[string]interface{}{"type": "integer", "description": "Current pagination offset"},
										"limit":   map[string]interface{}{"type": "integer", "description": "Current page size"},
										"hasMore": map[string]interface{}{"type": "boolean", "description": "Whether there are more process details"},
										"summary": map[string]interface{}{
											"type":        "object",
											"description": "Summary returned when summary=1",
										},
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
	}
}

func openAPIPathsChatUploads() map[string]interface{} {
	return map[string]interface{}{
		"/api/chat-uploads": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "List attachments",
				"description": "Get the list of conversation files, including manually uploaded attachments, tool outputs, and session artifacts, filtered by conversation, project, source, and filename with pagination.",
				"operationId": "listChatUploads",
				"parameters": []map[string]interface{}{
					{"name": "conversation", "in": "query", "required": false, "description": "Filter by conversation ID", "schema": map[string]interface{}{"type": "string"}},
					{"name": "project", "in": "query", "required": false, "description": "Filter by project ID", "schema": map[string]interface{}{"type": "string"}},
					{"name": "source", "in": "query", "required": false, "description": "Filter by source: upload/reduction/workspace/conversation_artifact/all", "schema": map[string]interface{}{"type": "string", "enum": []string{"all", "upload", "reduction", "workspace", "conversation_artifact"}}},
					{"name": "search", "in": "query", "required": false, "description": "Search by filename or subpath", "schema": map[string]interface{}{"type": "string"}},
					{"name": "page", "in": "query", "required": false, "description": "Page number, starting from 1", "schema": map[string]interface{}{"type": "integer", "default": 1}},
					{"name": "pageSize", "in": "query", "required": false, "description": "Page size; pass all to return all", "schema": map[string]interface{}{"oneOf": []map[string]interface{}{{"type": "integer"}, {"type": "string", "enum": []string{"all"}}}}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"files": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"relativePath":      map[string]interface{}{"type": "string"},
													"absolutePath":      map[string]interface{}{"type": "string"},
													"name":              map[string]interface{}{"type": "string"},
													"size":              map[string]interface{}{"type": "integer"},
													"modifiedUnix":      map[string]interface{}{"type": "integer"},
													"date":              map[string]interface{}{"type": "string"},
													"conversationId":    map[string]interface{}{"type": "string"},
													"conversationTitle": map[string]interface{}{"type": "string"},
													"projectId":         map[string]interface{}{"type": "string"},
													"projectName":       map[string]interface{}{"type": "string"},
													"subPath":           map[string]interface{}{"type": "string"},
													"source":            map[string]interface{}{"type": "string", "description": "upload/reduction/workspace/conversation_artifact"},
												},
											},
										},
										"folders": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
										"total":   map[string]interface{}{"type": "integer"},
										"page":    map[string]interface{}{"type": "integer"},
										"pageSize": map[string]interface{}{
											"type": "integer",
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
				"tags":        []string{"Conversation attachments"},
				"summary":     "Upload attachment",
				"description": "Upload a file to the conversation attachment directory (multipart/form-data).",
				"operationId": "uploadChatFile",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"multipart/form-data": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"file"},
								"properties": map[string]interface{}{
									"file":           map[string]interface{}{"type": "string", "format": "binary", "description": "File to upload"},
									"conversationId": map[string]interface{}{"type": "string", "description": "Associated conversation ID (optional)"},
									"relativeDir":    map[string]interface{}{"type": "string", "description": "Target directory relative path (optional)"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Uploaded successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"ok":           map[string]interface{}{"type": "boolean"},
										"relativePath": map[string]interface{}{"type": "string"},
										"absolutePath": map[string]interface{}{"type": "string"},
										"name":         map[string]interface{}{"type": "string"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Delete attachment",
				"description": "Delete the specified conversation attachment file.",
				"operationId": "deleteChatUpload",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"path"},
								"properties": map[string]interface{}{
									"path": map[string]interface{}{"type": "string", "description": "File relative path"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Deleted successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/chat-uploads/export": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Export attachments",
				"description": "Export conversation files as a ZIP matching the current filters, including manifest.json.",
				"operationId": "exportChatUploads",
				"parameters": []map[string]interface{}{
					{"name": "conversation", "in": "query", "required": false, "description": "Filter by conversation ID", "schema": map[string]interface{}{"type": "string"}},
					{"name": "project", "in": "query", "required": false, "description": "Filter by project ID", "schema": map[string]interface{}{"type": "string"}},
					{"name": "source", "in": "query", "required": false, "description": "Filter by source: upload/reduction/workspace/conversation_artifact/all", "schema": map[string]interface{}{"type": "string", "enum": []string{"all", "upload", "reduction", "workspace", "conversation_artifact"}}},
					{"name": "search", "in": "query", "required": false, "description": "Search by filename or subpath", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "ZIP file download",
						"content": map[string]interface{}{
							"application/zip": map[string]interface{}{
								"schema": map[string]interface{}{"type": "string", "format": "binary"},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/chat-uploads/download": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Download attachment",
				"description": "Download the specified conversation attachment file.",
				"operationId": "downloadChatUpload",
				"parameters": []map[string]interface{}{
					{"name": "path", "in": "query", "required": true, "description": "File relative path", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "File download",
						"content": map[string]interface{}{
							"application/octet-stream": map[string]interface{}{
								"schema": map[string]interface{}{"type": "string", "format": "binary"},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "File not found"},
				},
			},
		},
		"/api/chat-uploads/path": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Resolve attachment path",
				"description": "Resolve a relative path or internal virtual path in file management to a server absolute path, used for copying file/directory paths.",
				"operationId": "resolveChatUploadPath",
				"parameters": []map[string]interface{}{
					{"name": "path", "in": "query", "required": true, "description": "Relative path or virtual path (e.g. __workspace__/projects/<id>/csv)", "schema": map[string]interface{}{"type": "string"}},
					{"name": "kind", "in": "query", "required": false, "description": "Path type: file/directory, default file", "schema": map[string]interface{}{"type": "string", "enum": []string{"file", "directory"}}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Parsed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"absolutePath": map[string]interface{}{"type": "string"},
										"isDir":        map[string]interface{}{"type": "boolean"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Access denied"},
					"404": map[string]interface{}{"description": "Path not found"},
				},
			},
		},
		"/api/chat-uploads/content": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Get attachment text content",
				"description": "Read and return the content of a text file.",
				"operationId": "getChatUploadContent",
				"parameters": []map[string]interface{}{
					{"name": "path", "in": "query", "required": true, "description": "File relative path", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"content": map[string]interface{}{"type": "string", "description": "File text content"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "File not found"},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Write attachment text content",
				"description": "Write or overwrite the content of a text file.",
				"operationId": "putChatUploadContent",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"path", "content"},
								"properties": map[string]interface{}{
									"path":    map[string]interface{}{"type": "string", "description": "File relative path"},
									"content": map[string]interface{}{"type": "string", "description": "File text content"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Written successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/chat-uploads/mkdir": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Create attachment directory",
				"description": "Create a subdirectory under the conversation attachment directory.",
				"operationId": "mkdirChatUpload",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"name"},
								"properties": map[string]interface{}{
									"parent": map[string]interface{}{"type": "string", "description": "Parent directory relative path"},
									"name":   map[string]interface{}{"type": "string", "description": "Directory name"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Created successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"ok":           map[string]interface{}{"type": "boolean"},
										"relativePath": map[string]interface{}{"type": "string"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/chat-uploads/rename": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Conversation attachments"},
				"summary":     "Rename attachment",
				"description": "Rename a conversation attachment file or directory.",
				"operationId": "renameChatUpload",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"path", "newName"},
								"properties": map[string]interface{}{
									"path":    map[string]interface{}{"type": "string", "description": "Current file relative path"},
									"newName": map[string]interface{}{"type": "string", "description": "New name"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Renamed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"ok":           map[string]interface{}{"type": "boolean"},
										"relativePath": map[string]interface{}{"type": "string"},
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

func openAPIPathsRobot() map[string]interface{} {
	return map[string]interface{}{
		"/api/robot/wecom": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Bot integrations"},
				"summary":     "WeCom callback verification",
				"description": "WeCom server URL verification callback (used when configuring the message receiving URL). No authentication required.",
				"operationId": "wecomCallbackVerify",
				"security":    []map[string]interface{}{},
				"parameters": []map[string]interface{}{
					{"name": "msg_signature", "in": "query", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "timestamp", "in": "query", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "nonce", "in": "query", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "echostr", "in": "query", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Verification successful; returns the decrypted echostr"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Bot integrations"},
				"summary":     "WeCom message callback",
				"description": "Receive message events pushed by WeCom. No authentication required; called by the WeCom server.",
				"operationId": "wecomCallbackMessage",
				"security":    []map[string]interface{}{},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Processed successfully"},
				},
			},
		},
		"/api/robot/dingtalk": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Bot integrations"},
				"summary":     "DingTalk message callback",
				"description": "Receive message events pushed by DingTalk. No authentication required; called by the DingTalk server.",
				"operationId": "dingtalkCallback",
				"security":    []map[string]interface{}{},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Processed successfully"},
				},
			},
		},
		"/api/robot/lark": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Bot integrations"},
				"summary":     "Feishu/Lark message callback",
				"description": "Receive message events pushed by Feishu/Lark. No authentication required; called by the Feishu/Lark server.",
				"operationId": "larkCallback",
				"security":    []map[string]interface{}{},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Processed successfully"},
				},
			},
		},
		"/api/robot/test": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Bot integrations"},
				"summary":     "Test bot message handling",
				"description": "Simulate the bot message handling flow for debugging and verification. Requires login authentication.",
				"operationId": "testRobot",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"platform", "text"},
								"properties": map[string]interface{}{
									"platform": map[string]interface{}{"type": "string", "description": "Platform type", "enum": []string{"dingtalk", "lark", "wecom"}},
									"user_id":  map[string]interface{}{"type": "string", "description": "Simulated user ID", "example": "test"},
									"text":     map[string]interface{}{"type": "string", "description": "Message text", "example": "Help"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Processed successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
	}
}
