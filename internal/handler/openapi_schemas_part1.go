package handler

// Component schema fragments, split from the original spec literal.

func openAPISchemasPart1() map[string]interface{} {
	return map[string]interface{}{
		"CreateConversationRequest": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Conversation title",
					"example":     "Web application security testing",
				},
				"projectId": map[string]interface{}{
					"type":        "string",
					"description": "Bound project ID (optional, shared fact blackboard)",
				},
			},
		},
		"SetConversationProjectRequest": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"projectId": map[string]interface{}{
					"type":        "string",
					"description": "Project ID; an empty string unbinds the conversation",
				},
			},
			"required": []string{"projectId"},
		},
		"AgentChatResponse": map[string]interface{}{
			"type":        "object",
			"description": "Agent non-streaming response. response is only the delivered text; whether it is a successful final reply must be determined by finalized/finalizable/status.",
			"properties": map[string]interface{}{
				"response": map[string]interface{}{
					"type":        "string",
					"description": "Text delivered to the user. When finalized=false, this is a blocked/incomplete explanation, not a success conclusion.",
				},
				"conversationId": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"assistantMessageId": map[string]interface{}{
					"type":        "string",
					"description": "Assistant message ID (returned by some endpoints)",
				},
				"mcpExecutionIds": map[string]interface{}{
					"type":        "array",
					"description": "MCP tool execution IDs associated with this turn",
					"items":       map[string]interface{}{"type": "string"},
				},
				"agentMode": map[string]interface{}{
					"type":        "string",
					"description": "Agent mode, e.g. single, deep, workflow",
				},
				"finalized": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether the final reply check has passed. Only true counts as a successful final reply.",
				},
				"finalizable": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether the candidate output can be promoted to a final reply.",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Finalization status",
					"enum":        []string{"completed", "in_progress", "blocked", "failed", "cancelled", "awaiting_hitl"},
				},
				"completionReason": map[string]interface{}{
					"type":        "string",
					"description": "Finalization or blocking reason, e.g. verified, pending_tool_executions, missing_execution_evidence",
				},
				"evidenceVerified": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether the evidence meets finalization requirements",
				},
				"evidenceRefs": map[string]interface{}{
					"type":        "array",
					"description": "Evidence references, e.g. mcp_execution:<id>",
					"items":       map[string]interface{}{"type": "string"},
				},
				"pendingExecutionIds": map[string]interface{}{
					"type":        "array",
					"description": "Tool execution IDs still in queued/running state",
					"items":       map[string]interface{}{"type": "string"},
				},
				"missingChecks": map[string]interface{}{
					"type":        "array",
					"description": "List of reasons that failed the finalization check",
					"items":       map[string]interface{}{"type": "string"},
				},
			},
			"required": []string{"response", "conversationId", "finalized", "finalizable", "status", "evidenceVerified"},
		},
		"Conversation": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
					"example":     "550e8400-e29b-41d4-a716-446655440000",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Conversation title",
					"example":     "Web application security testing",
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
				"updatedAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Updated at",
				},
				"projectId": map[string]interface{}{
					"type":        "string",
					"description": "Bound project ID (optional)",
				},
			},
		},
		"ConversationDetail": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Conversation title",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Conversation status: active, completed, failed",
					"enum":        []string{"active", "completed", "failed"},
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
				"updatedAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Updated at",
				},
				"messages": map[string]interface{}{
					"type":        "array",
					"description": "Message list",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/Message",
					},
				},
				"messageCount": map[string]interface{}{
					"type":        "integer",
					"description": "Message count",
				},
			},
		},
		"Message": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Message ID",
				},
				"conversationId": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"role": map[string]interface{}{
					"type":        "string",
					"description": "Message role: user, assistant",
					"enum":        []string{"user", "assistant"},
				},
				"content": map[string]interface{}{
					"type":        "string",
					"description": "Message content",
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
			},
		},
		"ConversationResults": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"conversationId": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"messages": map[string]interface{}{
					"type":        "array",
					"description": "Message list",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/Message",
					},
				},
				"vulnerabilities": map[string]interface{}{
					"type":        "array",
					"description": "List of discovered vulnerabilities",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/Vulnerability",
					},
				},
				"executionResults": map[string]interface{}{
					"type":        "array",
					"description": "Execution result list",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/ExecutionResult",
					},
				},
			},
		},
		"Vulnerability": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability ID",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability title",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability description",
				},
				"severity": map[string]interface{}{
					"type":        "string",
					"description": "Severity",
					"enum":        []string{"critical", "high", "medium", "low", "info"},
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Status",
					"enum":        []string{"open", "confirmed", "fixed", "false_positive", "ignored"},
				},
				"archived":         map[string]interface{}{"type": "boolean", "description": "The vulnerability is archived individually or with its project"},
				"project_archived": map[string]interface{}{"type": "boolean", "description": "The owning project is archived"},
				"target": map[string]interface{}{
					"type":        "string",
					"description": "Affected target",
				},
			},
		},
		"AssetImportItem": map[string]interface{}{
			"type":        "object",
			"description": "Assets to import; at least one of host, ip, or domain must be non-empty",
			"properties": map[string]interface{}{
				"project_id":         map[string]interface{}{"type": "string", "description": "Owning project ID; caller must have access"},
				"host":               map[string]interface{}{"type": "string", "maxLength": 500, "example": "https://app.example.com:443"},
				"ip":                 map[string]interface{}{"type": "string", "example": "192.0.2.10"},
				"port":               map[string]interface{}{"type": "integer", "minimum": 0, "maximum": 65535, "example": 443},
				"domain":             map[string]interface{}{"type": "string", "example": "app.example.com"},
				"protocol":           map[string]interface{}{"type": "string", "example": "https"},
				"title":              map[string]interface{}{"type": "string", "maxLength": 500},
				"server":             map[string]interface{}{"type": "string", "maxLength": 255, "example": "nginx"},
				"country":            map[string]interface{}{"type": "string"},
				"province":           map[string]interface{}{"type": "string"},
				"city":               map[string]interface{}{"type": "string"},
				"responsible_person": map[string]interface{}{"type": "string", "maxLength": 255, "description": "Asset owner"},
				"department":         map[string]interface{}{"type": "string", "maxLength": 255, "description": "Department"},
				"business_system":    map[string]interface{}{"type": "string", "maxLength": 255, "description": "Business system"},
				"environment":        map[string]interface{}{"type": "string", "enum": []string{"production", "staging", "testing", "development", "other"}},
				"criticality":        map[string]interface{}{"type": "string", "enum": []string{"critical", "high", "medium", "low"}},
				"source":             map[string]interface{}{"type": "string"},
				"source_query":       map[string]interface{}{"type": "string"},
				"status":             map[string]interface{}{"type": "string", "enum": []string{"active", "inactive"}, "default": "active"},
				"tags": map[string]interface{}{
					"type":     "array",
					"maxItems": 30,
					"items":    map[string]interface{}{"type": "string", "maxLength": 64},
				},
			},
		},
		"AssetImportRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"assets"},
			"properties": map[string]interface{}{
				"assets": map[string]interface{}{
					"type":     "array",
					"minItems": 1,
					"maxItems": 100000,
					"items":    map[string]interface{}{"$ref": "#/components/schemas/AssetImportItem"},
				},
				"source":       map[string]interface{}{"type": "string", "description": "Default source used when no source is provided on the asset"},
				"source_query": map[string]interface{}{"type": "string", "description": "Default source query or import file name"},
			},
		},
		"AssetImportResult": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"created": map[string]interface{}{"type": "integer", "description": "Created count", "example": 120},
				"updated": map[string]interface{}{"type": "integer", "description": "Deduplicated/merged count", "example": 8},
				"skipped": map[string]interface{}{"type": "integer", "description": "Skipped count", "example": 2},
			},
		},
		"ExecutionResult": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Execution ID",
				},
				"toolName": map[string]interface{}{
					"type":        "string",
					"description": "Tool name",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Execution status",
					"enum":        []string{"queued", "running", "completed", "failed", "cancelled", "hard_timeout", "orphaned"},
				},
				"result": map[string]interface{}{
					"type":        "string",
					"description": "Execution result",
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
			},
		},
		"Error": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"error": map[string]interface{}{
					"type":        "string",
					"description": "Error message",
				},
			},
		},
		"LoginRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"password"},
			"properties": map[string]interface{}{
				"password": map[string]interface{}{
					"type":        "string",
					"description": "Login password",
				},
			},
		},
		"LoginResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"token": map[string]interface{}{
					"type":        "string",
					"description": "Authentication Token",
				},
				"expires_at": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Token expiration time",
				},
				"session_duration_hr": map[string]interface{}{
					"type":        "integer",
					"description": "Session duration (hours)",
				},
			},
		},
		"ChangePasswordRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"oldPassword", "newPassword"},
			"properties": map[string]interface{}{
				"oldPassword": map[string]interface{}{
					"type":        "string",
					"description": "Current password",
				},
				"newPassword": map[string]interface{}{
					"type":        "string",
					"description": "New password (at least 8 characters)",
				},
			},
		},
		"UpdateConversationRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"title"},
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Conversation title",
				},
			},
		},
		"BatchTaskRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"tasks"},
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Task title (optional)",
				},
				"tasks": map[string]interface{}{
					"type":        "array",
					"description": "Task list, one task per line",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				"role": map[string]interface{}{
					"type":        "string",
					"description": "Role name (optional)",
				},
				"agentMode": map[string]interface{}{
					"type":        "string",
					"description": "Agent mode: single (Pi single agent, default) | deep | plan_execute | supervisor",
					"enum":        []string{"single", "deep", "plan_execute", "supervisor"},
				},
				"scheduleMode": map[string]interface{}{
					"type":        "string",
					"description": "Schedule mode (manual | cron)",
					"enum":        []string{"manual", "cron"},
				},
				"cronExpr": map[string]interface{}{
					"type":        "string",
					"description": "Cron expression (required when scheduleMode=cron)",
				},
				"executeNow": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether to start executing immediately after creation (default false)",
				},
			},
		},
		"BatchQueue": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Queue ID",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Queue title",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Queue status",
					"enum":        []string{"pending", "running", "paused", "completed", "failed"},
				},
				"tasks": map[string]interface{}{
					"type":        "array",
					"description": "Task list",
					"items": map[string]interface{}{
						"type": "object",
					},
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
			},
		},
	}
}

func openAPISchemasPart2() map[string]interface{} {
	return map[string]interface{}{
		"CancelAgentLoopRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"conversationId"},
			"properties": map[string]interface{}{
				"conversationId": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"reason": map[string]interface{}{
					"type":        "string",
					"description": "Optional. Matches the MCP monitoring page's \"Terminate and explain\": when non-empty, merged into the text returned by the current tool to the model (including a USER INTERRUPT NOTE block)",
				},
				"continueAfter": map[string]interface{}{
					"type":        "boolean",
					"description": "When true, terminates only the currently running MCP tool call (does not cancel the whole turn); a tool must already be executing, otherwise 400",
				},
			},
		},
		"AgentTask": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"conversationId": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Task status",
					"enum":        []string{"running", "completed", "failed", "cancelled", "timeout"},
				},
				"startedAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Start time",
				},
			},
		},
		"CreateVulnerabilityRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"conversation_id", "title", "description", "severity", "type", "target", "reproduction_steps", "evidence", "impact", "recommendation"},
			"properties": map[string]interface{}{
				"conversation_id": map[string]interface{}{
					"type":        "string",
					"description": "Conversation ID",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability title",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability description",
				},
				"severity": map[string]interface{}{
					"type":        "string",
					"description": "Severity",
					"enum":        []string{"critical", "high", "medium", "low", "info"},
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Status",
					"enum":        []string{"open", "closed", "fixed"},
				},
				"type": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability type",
				},
				"target": map[string]interface{}{
					"type":        "string",
					"description": "Affected target",
				},
				"preconditions":      map[string]interface{}{"type": "string", "description": "Preconditions"},
				"reproduction_steps": map[string]interface{}{"type": "string", "description": "Reproduction steps"},
				"evidence":           map[string]interface{}{"type": "string", "description": "Evidence/POC, including request/response, command output, screenshot descriptions, logs, etc."},
				"impact": map[string]interface{}{
					"type":        "string",
					"description": "Impact",
				},
				"recommendation": map[string]interface{}{
					"type":        "string",
					"description": "Remediation recommendations",
				},
				"retest_notes": map[string]interface{}{"type": "string", "description": "Retest method"},
				"retest_log":   map[string]interface{}{"type": "string", "description": "Retest notes (read-only, appended by the retest workflow)"},
			},
		},
		"UpdateVulnerabilityRequest": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability title",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability description",
				},
				"severity": map[string]interface{}{
					"type":        "string",
					"description": "Severity",
					"enum":        []string{"critical", "high", "medium", "low", "info"},
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Status",
					"enum":        []string{"open", "confirmed", "fixed", "false_positive", "ignored"},
				},
				"type": map[string]interface{}{
					"type":        "string",
					"description": "Vulnerability type",
				},
				"target": map[string]interface{}{
					"type":        "string",
					"description": "Affected target",
				},
				"preconditions":      map[string]interface{}{"type": "string", "description": "Preconditions"},
				"reproduction_steps": map[string]interface{}{"type": "string", "description": "Reproduction steps"},
				"evidence":           map[string]interface{}{"type": "string", "description": "Evidence/POC, including request/response, command output, screenshot descriptions, logs, etc."},
				"impact": map[string]interface{}{
					"type":        "string",
					"description": "Impact",
				},
				"recommendation": map[string]interface{}{
					"type":        "string",
					"description": "Remediation recommendations",
				},
				"retest_notes": map[string]interface{}{"type": "string", "description": "Retest method"},
			},
		},
		"ListVulnerabilitiesResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"vulnerabilities": map[string]interface{}{
					"type":        "array",
					"description": "Vulnerability list",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/Vulnerability",
					},
				},
				"total": map[string]interface{}{
					"type":        "integer",
					"description": "Total",
				},
				"page": map[string]interface{}{
					"type":        "integer",
					"description": "Current page",
				},
				"page_size": map[string]interface{}{
					"type":        "integer",
					"description": "Page size",
				},
				"total_pages": map[string]interface{}{
					"type":        "integer",
					"description": "Total pages",
				},
			},
		},
		"VulnerabilityStats": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"total": map[string]interface{}{
					"type":        "integer",
					"description": "Total vulnerabilities",
				},
				"by_severity": map[string]interface{}{
					"type":        "object",
					"description": "Counts by severity",
				},
				"by_status": map[string]interface{}{
					"type":        "object",
					"description": "Counts by status",
				},
			},
		},
		"RoleConfig": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Role name",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Role description",
				},
				"enabled": map[string]interface{}{
					"type":        "boolean",
					"description": "Enabled",
				},
				"systemPrompt": map[string]interface{}{
					"type":        "string",
					"description": "System prompt",
				},
				"userPrompt": map[string]interface{}{
					"type":        "string",
					"description": "User prompt",
				},
				"tools": map[string]interface{}{
					"type":        "array",
					"description": "Tool list",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
		"Skill": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Skill name",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Skill description",
				},
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Skill path",
				},
			},
		},
		"CreateSkillRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"name", "description"},
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Skill name",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Skill description",
				},
			},
		},
		"UpdateSkillRequest": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Skill description",
				},
			},
		},
		"ToolExecution": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "Execution ID",
				},
				"toolName": map[string]interface{}{
					"type":        "string",
					"description": "Tool name",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Execution status",
					"enum":        []string{"queued", "running", "completed", "failed", "cancelled", "hard_timeout", "orphaned"},
				},
				"createdAt": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Created at",
				},
			},
		},
		"MonitorResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"executions": map[string]interface{}{
					"type":        "array",
					"description": "Execution record list (lightweight fields, excluding arguments/result)",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/ToolExecution",
					},
				},
				"summary": map[string]interface{}{
					"type":        "object",
					"description": "Tool call summary",
				},
				"topTools": map[string]interface{}{
					"type":        "array",
					"description": "Top N tools by call count",
					"items": map[string]interface{}{
						"type": "object",
					},
				},
				"timestamp": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Timestamp",
				},
				"total": map[string]interface{}{
					"type":        "integer",
					"description": "Total execution records",
				},
				"page": map[string]interface{}{
					"type":        "integer",
					"description": "Current page",
				},
				"pageSize": map[string]interface{}{
					"type":        "integer",
					"description": "Page size",
				},
				"totalPages": map[string]interface{}{
					"type":        "integer",
					"description": "Total pages",
				},
				"retentionDays": map[string]interface{}{
					"type":        "integer",
					"description": "Execution record retention days",
				},
			},
		},
		"ConfigResponse": map[string]interface{}{
			"type":        "object",
			"description": "Configuration data (including openai, vision, multi_agent, etc.)",
			"properties": map[string]interface{}{
				"proxy": map[string]interface{}{"type": "object", "description": "HTTP-tool-only egress policy: mode manual/fixed/pool, masked proxy_url/proxy_pool/proxy_source, strategy sticky/round_robin, max_attempts 1-10 (0=3), cooldown and min_switch_interval 0-86400 seconds. PUT persists and applies to subsequent HTTP invocations; model/other tool egress is unchanged."},
				"agent": map[string]interface{}{
					"$ref": "#/components/schemas/AgentConfig",
				},
				"vision": map[string]interface{}{
					"$ref": "#/components/schemas/VisionConfig",
				},
			},
		},
		"UpdateConfigRequest": map[string]interface{}{
			"type":        "object",
			"description": "Update configuration request",
			"properties": map[string]interface{}{
				"proxy": map[string]interface{}{"type": "object", "description": "HTTP-tool-only egress policy: mode manual/fixed/pool, masked proxy_url/proxy_pool/proxy_source, strategy sticky/round_robin, max_attempts 1-10 (0=3), cooldown and min_switch_interval 0-86400 seconds. PUT persists and applies to subsequent HTTP invocations; model/other tool egress is unchanged."},
				"agent": map[string]interface{}{
					"$ref": "#/components/schemas/AgentConfig",
				},
				"vision": map[string]interface{}{
					"$ref": "#/components/schemas/VisionConfig",
				},
			},
		},
		"AgentConfig": map[string]interface{}{
			"type":        "object",
			"description": "Agent runtime and external MCP anti-hang protection configuration",
			"properties": map[string]interface{}{
				"max_iterations":                         map[string]interface{}{"type": "integer", "description": "Maximum iterations"},
				"tool_timeout_minutes":                   map[string]interface{}{"type": "integer", "description": "Hard timeout for a single tool execution (minutes)"},
				"tool_wait_timeout_seconds":              map[string]interface{}{"type": "integer", "description": "Seconds to wait for a tool in a single turn; on timeout returns execution_id and the worker continues in the background"},
				"external_mcp_max_concurrent_per_server": map[string]interface{}{"type": "integer", "description": "Per external MCP server concurrency limit; 0=default 2; negative=unlimited"},
				"external_mcp_max_concurrent_total":      map[string]interface{}{"type": "integer", "description": "Global external MCP concurrency limit; 0=default 16; negative=unlimited"},
				"external_mcp_circuit_failure_threshold": map[string]interface{}{"type": "integer", "description": "Consecutive failure circuit-breaker threshold; 0=default 3; negative=disabled"},
				"external_mcp_circuit_cooldown_seconds":  map[string]interface{}{"type": "integer", "description": "Circuit-breaker cooldown in seconds; 0=default 60"},
				"shell_no_output_timeout_seconds":        map[string]interface{}{"type": "integer", "description": "Seconds of no output after which execute/exec is terminated"},
				"workspace_root_dir":                     map[string]interface{}{"type": "string", "description": "Root path of the session working directory"},
				"system_prompt_path":                     map[string]interface{}{"type": "string", "description": "Path to the single-agent system prompt file"},
			},
		},
		"VisionConfig": map[string]interface{}{
			"type":        "object",
			"description": "Vision analysis (analyze_image MCP tool); the tool is registered when enabled and a valid model name is non-empty (may be inherited from the selected channel)",
			"properties": map[string]interface{}{
				"enabled":                     map[string]interface{}{"type": "boolean", "description": "Enable analyze_image"},
				"channel_id":                  map[string]interface{}{"type": "string", "description": "Reused AI channel ID (ai.channels); leave empty to follow the default channel"},
				"model":                       map[string]interface{}{"type": "string", "description": "Vision model name; leave empty to reuse the selected channel's model", "example": "qwen-vl-max"},
				"api_key":                     map[string]interface{}{"type": "string", "description": "API key; leave empty to reuse the selected channel's api_key"},
				"base_url":                    map[string]interface{}{"type": "string", "description": "Base URL; leave empty to reuse the selected channel's base_url"},
				"provider":                    map[string]interface{}{"type": "string", "description": "Provider; leave empty to reuse the selected channel's provider"},
				"timeout_seconds":             map[string]interface{}{"type": "integer", "description": "VL call timeout (seconds)"},
				"max_image_bytes":             map[string]interface{}{"type": "integer", "description": "Original file size limit (bytes)"},
				"max_dimension":               map[string]interface{}{"type": "integer", "description": "Long-edge resize pixels"},
				"jpeg_quality":                map[string]interface{}{"type": "integer", "description": "JPEG quality 60-100"},
				"max_payload_bytes":           map[string]interface{}{"type": "integer", "description": "Payload size limit sent to API (bytes)"},
				"skip_preprocess_below_bytes": map[string]interface{}{"type": "integer", "description": "Files below this size with compliant dimensions may be sent without recompression; 0=always compress"},
				"detail":                      map[string]interface{}{"type": "string", "enum": []string{"low", "high", "auto"}, "description": "OpenAI-compatible image detail"},
			},
		},
		"AnalyzeImageToolCall": map[string]interface{}{
			"type":        "object",
			"description": "Built-in MCP tool analyze_image: analyzes server-local images and returns plain text (captcha/UI/error messages, etc.)",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{
					"type":        "string",
					"description": "Absolute image path or path relative to the process working directory",
				},
				"question": map[string]interface{}{
					"type":        "string",
					"description": "Optional: focus question; for captchas, consider \"output only the captcha characters\"",
				},
			},
			"required": []string{"path"},
		},
		"ExternalMCPConfig": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"enabled": map[string]interface{}{
					"type":        "boolean",
					"description": "Enabled",
				},
				"command": map[string]interface{}{
					"type":        "string",
					"description": "Command",
				},
				"args": map[string]interface{}{
					"type":        "array",
					"description": "Argument list",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
		"ExternalMCPResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"config": map[string]interface{}{
					"$ref": "#/components/schemas/ExternalMCPConfig",
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": "Status",
					"enum":        []string{"connected", "disconnected", "error", "disabled"},
				},
				"toolCount": map[string]interface{}{
					"type":        "integer",
					"description": "Tool count",
				},
				"error": map[string]interface{}{
					"type":        "string",
					"description": "Error message",
				},
			},
		},
		"AddOrUpdateExternalMCPRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"config"},
			"properties": map[string]interface{}{
				"config": map[string]interface{}{
					"$ref": "#/components/schemas/ExternalMCPConfig",
				},
			},
		},
		"AttackChain": map[string]interface{}{
			"type":        "object",
			"description": "Attack chain data",
		},
	}
}

func openAPISchemasPart3() map[string]interface{} {
	return map[string]interface{}{
		"MCPMessage": map[string]interface{}{
			"type":        "object",
			"description": "MCP message (conforms to JSON-RPC 2.0 specification)",
			"required":    []string{"jsonrpc"},
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"description": "Message ID, which may be a string, number, or null. Required for requests; may be omitted for notifications",
					"oneOf": []map[string]interface{}{
						{"type": "string"},
						{"type": "number"},
						{"type": "null"},
					},
					"example": "550e8400-e29b-41d4-a716-446655440000",
				},
				"method": map[string]interface{}{
					"type":        "string",
					"description": "Method name. Supported methods:\n- `initialize`: initialize the MCP connection\n- `tools/list`: list all available tools\n- `tools/call`: call a tool\n- `prompts/list`: list all prompt templates\n- `prompts/get`: get a prompt template\n- `resources/list`: list all resources\n- `resources/read`: read resource content\n- `sampling/request`: sampling request",
					"enum": []string{
						"initialize",
						"tools/list",
						"tools/call",
						"prompts/list",
						"prompts/get",
						"resources/list",
						"resources/read",
						"sampling/request",
					},
					"example": "tools/list",
				},
				"params": map[string]interface{}{
					"description": "Method parameters (JSON object); the structure varies by method",
					"type":        "object",
				},
				"jsonrpc": map[string]interface{}{
					"type":        "string",
					"description": "JSON-RPC version, fixed to \"2.0\"",
					"enum":        []string{"2.0"},
					"example":     "2.0",
				},
			},
		},
		"MCPInitializeParams": map[string]interface{}{
			"type":     "object",
			"required": []string{"protocolVersion", "capabilities", "clientInfo"},
			"properties": map[string]interface{}{
				"protocolVersion": map[string]interface{}{
					"type":        "string",
					"description": "Protocol version",
					"example":     "2024-11-05",
				},
				"capabilities": map[string]interface{}{
					"type":        "object",
					"description": "Client capabilities",
				},
				"clientInfo": map[string]interface{}{
					"type":     "object",
					"required": []string{"name", "version"},
					"properties": map[string]interface{}{
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Client name",
							"example":     "MyClient",
						},
						"version": map[string]interface{}{
							"type":        "string",
							"description": "Client version",
							"example":     "1.0.0",
						},
					},
				},
			},
		},
		"MCPCallToolParams": map[string]interface{}{
			"type":     "object",
			"required": []string{"name", "arguments"},
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Tool name",
					"example":     "nmap",
				},
				"arguments": map[string]interface{}{
					"type":        "object",
					"description": "Tool arguments (key-value pairs); specific parameters depend on the tool definition",
					"example": map[string]interface{}{
						"target": "192.168.1.1",
						"ports":  "80,443",
					},
				},
			},
		},
		"MCPResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"description": "Message ID (same as the id in the request)",
					"oneOf": []map[string]interface{}{
						{"type": "string"},
						{"type": "number"},
						{"type": "null"},
					},
				},
				"result": map[string]interface{}{
					"description": "Method execution result (JSON object); structure depends on the method called",
					"type":        "object",
				},
				"error": map[string]interface{}{
					"type":        "object",
					"description": "Error information (if execution failed)",
					"properties": map[string]interface{}{
						"code": map[string]interface{}{
							"type":        "integer",
							"description": "Error code",
							"example":     -32600,
						},
						"message": map[string]interface{}{
							"type":        "string",
							"description": "Error message",
							"example":     "Invalid Request",
						},
						"data": map[string]interface{}{
							"description": "Error details (optional)",
						},
					},
				},
				"jsonrpc": map[string]interface{}{
					"type":        "string",
					"description": "JSON-RPC version",
					"example":     "2.0",
				},
			},
		},
		"DeepAssessmentTelemetryTechnique": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":      map[string]interface{}{"type": "string", "description": "Validated MITRE ATT&CK Enterprise technique ID", "example": "T1046"},
				"title":   map[string]interface{}{"type": "string", "description": "Technique title from the embedded ATT&CK catalog"},
				"tactics": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
			},
		},
		"DeepAssessmentTelemetryCoverage": map[string]interface{}{
			"type":        "object",
			"description": "Explicit source coverage declaration. Absence of coverage never implies a missed alert.",
			"properties": map[string]interface{}{
				"mode":      map[string]interface{}{"type": "string", "enum": []string{"all", "assets"}, "default": "assets"},
				"asset_ids": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
			},
		},
		"DeepAssessmentTelemetrySourceInput": map[string]interface{}{
			"type":     "object",
			"required": []string{"name", "kind"},
			"properties": map[string]interface{}{
				"name":     map[string]interface{}{"type": "string"},
				"kind":     map[string]interface{}{"type": "string", "enum": []string{"siem", "edr", "waf"}},
				"adapter":  map[string]interface{}{"type": "string", "default": "generic"},
				"enabled":  map[string]interface{}{"type": "boolean", "default": true},
				"coverage": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryCoverage"},
				"mapping": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"rule_techniques":    map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}},
						"default_techniques": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
					},
				},
			},
		},
		"DeepAssessmentTelemetrySource": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":            map[string]interface{}{"type": "string"},
				"task_id":       map[string]interface{}{"type": "string"},
				"kind":          map[string]interface{}{"type": "string", "enum": []string{"siem", "edr", "waf"}},
				"adapter":       map[string]interface{}{"type": "string"},
				"name":          map[string]interface{}{"type": "string"},
				"enabled":       map[string]interface{}{"type": "boolean"},
				"coverage":      map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryCoverage"},
				"mapping":       map[string]interface{}{"type": "object"},
				"created_by":    map[string]interface{}{"type": "string"},
				"created_at":    map[string]interface{}{"type": "string", "format": "date-time"},
				"updated_at":    map[string]interface{}{"type": "string", "format": "date-time"},
				"last_event_at": map[string]interface{}{"type": "string", "format": "date-time"},
				"last_error":    map[string]interface{}{"type": "string"},
			},
		},
		"DeepAssessmentTelemetrySourceCredentials": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"source":         map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySource"},
				"token":          map[string]interface{}{"type": "string", "description": "One-time bearer token; not returned again"},
				"signing_secret": map[string]interface{}{"type": "string", "description": "One-time HMAC signing secret; not returned again"},
				"webhook_path":   map[string]interface{}{"type": "string"},
			},
		},
		"DeepAssessmentTelemetrySummary": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"enabled":               map[string]interface{}{"type": "boolean"},
				"sources":               map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetrySource"}},
				"source_count":          map[string]interface{}{"type": "integer"},
				"enabled_source_count":  map[string]interface{}{"type": "integer"},
				"event_count":           map[string]interface{}{"type": "integer"},
				"unmatched_event_count": map[string]interface{}{"type": "integer"},
				"observation_count":     map[string]interface{}{"type": "integer"},
				"link_count":            map[string]interface{}{"type": "integer"},
				"status_counts":         map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "integer"}},
				"coverage":              map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryCoverageRow"}},
			},
		},
		"DeepAssessmentTelemetryEvent": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":          map[string]interface{}{"type": "string"},
				"task_id":     map[string]interface{}{"type": "string"},
				"source_id":   map[string]interface{}{"type": "string"},
				"source_name": map[string]interface{}{"type": "string"},
				"source_kind": map[string]interface{}{"type": "string"},
				"external_id": map[string]interface{}{"type": "string"},
				"status":      map[string]interface{}{"type": "string", "enum": []string{"fired", "resolved", "suppressed"}},
				"disposition": map[string]interface{}{"type": "string", "enum": []string{"blocked", "detected", "allowed", "unknown"}},
				"severity":    map[string]interface{}{"type": "string"},
				"rule_id":     map[string]interface{}{"type": "string"},
				"rule_name":   map[string]interface{}{"type": "string"},
				"techniques":  map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
				"observables": map[string]interface{}{"type": "object"},
				"message":     map[string]interface{}{"type": "string", "description": "Redacted alert message"},
				"fired_at":    map[string]interface{}{"type": "string", "format": "date-time"},
				"received_at": map[string]interface{}{"type": "string", "format": "date-time"},
				"raw_sha256":  map[string]interface{}{"type": "string"},
				"raw_bytes":   map[string]interface{}{"type": "integer"},
				"link_count":  map[string]interface{}{"type": "integer"},
			},
		},
		"DeepAssessmentTelemetryEventPage": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"events":      map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryEvent"}},
				"next_offset": map[string]interface{}{"type": "integer"},
				"has_more":    map[string]interface{}{"type": "boolean"},
			},
		},
		"DeepAssessmentTelemetryObservation": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":             map[string]interface{}{"type": "string"},
				"step_id":        map[string]interface{}{"type": "string"},
				"call_id":        map[string]interface{}{"type": "string"},
				"technique_id":   map[string]interface{}{"type": "string"},
				"provenance":     map[string]interface{}{"type": "string", "enum": []string{"rule", "agent", "manual", "alert"}},
				"confidence":     map[string]interface{}{"type": "number"},
				"started_at":     map[string]interface{}{"type": "string", "format": "date-time"},
				"finished_at":    map[string]interface{}{"type": "string", "format": "date-time"},
				"technique":      map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryTechnique"},
				"alert_status":   map[string]interface{}{"type": "string", "enum": []string{"not_monitored", "pending", "fired", "missed", "suppressed", "partial"}},
				"dwell_delta_ms": map[string]interface{}{"type": "integer", "description": "First linked fired/resolved alert time minus observation start time in milliseconds"},
				"disposition":    map[string]interface{}{"type": "string", "enum": []string{"blocked", "detected", "allowed", "unknown"}},
			},
		},
		"DeepAssessmentTelemetryObservationPage": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"observations": map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryObservation"}},
				"next_offset":  map[string]interface{}{"type": "integer"},
				"has_more":     map[string]interface{}{"type": "boolean"},
			},
		},
		"DeepAssessmentTelemetryCoverageRow": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"technique":      map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryTechnique"},
				"alert_status":   map[string]interface{}{"type": "string", "enum": []string{"not_monitored", "pending", "fired", "missed", "suppressed", "partial"}},
				"count":          map[string]interface{}{"type": "integer"},
				"dwell_delta_ms": map[string]interface{}{"type": "integer"},
				"disposition":    map[string]interface{}{"type": "string", "enum": []string{"blocked", "detected", "allowed", "unknown"}},
				"status_counts":  map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "integer"}},
			},
		},
		"DeepAssessmentTelemetryCoverageReport": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"enabled":          map[string]interface{}{"type": "boolean"},
				"generated_at":     map[string]interface{}{"type": "string", "format": "date-time"},
				"status_counts":    map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "integer"}},
				"coverage":         map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/DeepAssessmentTelemetryCoverageRow"}},
				"statuses":         map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "integer"}},
				"unmatched_count":  map[string]interface{}{"type": "integer"},
				"source_count":     map[string]interface{}{"type": "integer"},
				"dwell_average_ms": map[string]interface{}{"type": "integer"},
				"dwell_samples":    map[string]interface{}{"type": "integer"},
			},
		},
		"DeepAssessmentTelemetryWebhookEnvelope": map[string]interface{}{
			"type":        "object",
			"description": "Generic normalized SIEM/EDR/WAF alert envelope. Unknown fields are rejected and raw payloads are not stored.",
			"required":    []string{"status", "fired_at"},
			"properties": map[string]interface{}{
				"external_id": map[string]interface{}{"type": "string", "description": "Provider alert ID; idempotent updates within a source"},
				"status":      map[string]interface{}{"type": "string", "enum": []string{"fired", "resolved", "suppressed"}},
				"disposition": map[string]interface{}{"type": "string", "enum": []string{"blocked", "detected", "allowed", "unknown"}, "default": "unknown"},
				"severity":    map[string]interface{}{"type": "string"},
				"rule": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":   map[string]interface{}{"type": "string"},
						"name": map[string]interface{}{"type": "string"},
					},
				},
				"techniques": map[string]interface{}{"type": "array", "maxItems": 32, "items": map[string]interface{}{"type": "string"}, "description": "Validated MITRE ATT&CK Enterprise technique IDs"},
				"observables": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"asset_id": map[string]interface{}{"type": "string"},
						"host":     map[string]interface{}{"type": "string"},
						"ip":       map[string]interface{}{"type": "string"},
						"url":      map[string]interface{}{"type": "string"},
						"path":     map[string]interface{}{"type": "string"},
						"user":     map[string]interface{}{"type": "string"},
						"process":  map[string]interface{}{"type": "string"},
					},
				},
				"message":  map[string]interface{}{"type": "string", "maxLength": 4000},
				"fired_at": map[string]interface{}{"type": "string", "format": "date-time"},
			},
		},
		"CVEIntelAffectedProduct": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"vendor":   map[string]interface{}{"type": "string"},
				"product":  map[string]interface{}{"type": "string"},
				"versions": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
				"cpe":      map[string]interface{}{"type": "string"},
			},
		},
		"CVEIntelReference": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"url":    map[string]interface{}{"type": "string"},
				"source": map[string]interface{}{"type": "string"},
				"tags":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
			},
		},
		"CVEIntelRecord": map[string]interface{}{
			"type":        "object",
			"description": "Normalized CVE intelligence from CVE.org, NVD, CIRCL, the CISA KEV catalog, and EPSS.",
			"properties": map[string]interface{}{
				"cve_id":              map[string]interface{}{"type": "string", "example": "CVE-2024-1234"},
				"title":               map[string]interface{}{"type": "string"},
				"description":         map[string]interface{}{"type": "string"},
				"severity":            map[string]interface{}{"type": "string", "enum": []string{"critical", "high", "medium", "low", "info", "unknown"}},
				"cvss_score":          map[string]interface{}{"type": "number"},
				"cvss_vector":         map[string]interface{}{"type": "string"},
				"cvss_version":        map[string]interface{}{"type": "string"},
				"exploitation_status": map[string]interface{}{"type": "string", "enum": []string{"active", "likely", "unproven"}},
				"kev":                 map[string]interface{}{"type": "boolean", "description": "Listed in the CISA Known Exploited Vulnerabilities catalog"},
				"kev_due_date":        map[string]interface{}{"type": "string"},
				"epss_score":          map[string]interface{}{"type": "number"},
				"epss_percentile":     map[string]interface{}{"type": "number"},
				"cwe_ids":             map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
				"affected_products":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/CVEIntelAffectedProduct"}},
				"references":          map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/CVEIntelReference"}},
				"sources":             map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
				"published_at":        map[string]interface{}{"type": "string", "format": "date-time"},
				"modified_at":         map[string]interface{}{"type": "string", "format": "date-time"},
				"last_synced_at":      map[string]interface{}{"type": "string", "format": "date-time"},
				"match_status":        map[string]interface{}{"type": "string", "enum": []string{"unmatched", "matched"}, "description": "Unmatched intelligence stays an awareness record and is never queued for validation"},
				"match_count":         map[string]interface{}{"type": "integer"},
				"priority_score":      map[string]interface{}{"type": "integer"},
				"priority_tier":       map[string]interface{}{"type": "string", "enum": []string{"critical", "high", "medium", "low"}},
				"created_at":          map[string]interface{}{"type": "string", "format": "date-time"},
				"updated_at":          map[string]interface{}{"type": "string", "format": "date-time"},
			},
		},
		"CVEIntelPage": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"items":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/CVEIntelRecord"}},
				"total":    map[string]interface{}{"type": "integer"},
				"offset":   map[string]interface{}{"type": "integer"},
				"limit":    map[string]interface{}{"type": "integer"},
				"has_more": map[string]interface{}{"type": "boolean"},
			},
		},
		"CVEAssetMatch": map[string]interface{}{
			"type":        "object",
			"description": "Authorized asset inventory record matched to a CVE.",
			"properties": map[string]interface{}{
				"cve_id":         map[string]interface{}{"type": "string"},
				"asset_id":       map[string]interface{}{"type": "string"},
				"project_id":     map[string]interface{}{"type": "string"},
				"project_name":   map[string]interface{}{"type": "string"},
				"asset_host":     map[string]interface{}{"type": "string"},
				"asset_ip":       map[string]interface{}{"type": "string"},
				"asset_port":     map[string]interface{}{"type": "integer"},
				"asset_protocol": map[string]interface{}{"type": "string"},
				"asset_title":    map[string]interface{}{"type": "string"},
				"asset_server":   map[string]interface{}{"type": "string"},
				"criticality":    map[string]interface{}{"type": "string"},
				"environment":    map[string]interface{}{"type": "string"},
				"confidence":     map[string]interface{}{"type": "number"},
				"evidence":       map[string]interface{}{"type": "object"},
				"created_at":     map[string]interface{}{"type": "string", "format": "date-time"},
				"updated_at":     map[string]interface{}{"type": "string", "format": "date-time"},
			},
		},
		"CVEIntelDetail": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"intel":  map[string]interface{}{"$ref": "#/components/schemas/CVEIntelRecord"},
				"assets": map[string]interface{}{"type": "array", "items": map[string]interface{}{"$ref": "#/components/schemas/CVEAssetMatch"}},
			},
		},
		"CVEValidationPlanAction": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":            map[string]interface{}{"type": "string"},
				"method":          map[string]interface{}{"type": "string"},
				"path":            map[string]interface{}{"type": "string"},
				"headers":         map[string]interface{}{"type": "object", "additionalProperties": map[string]interface{}{"type": "string"}},
				"timeout_seconds": map[string]interface{}{"type": "integer"},
				"technique_ids":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
			},
		},
	}
}
