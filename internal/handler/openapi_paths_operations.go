package handler

// Path fragments for the operations API surface. Generated from the original spec literal.

func openAPIPathsBatchTasks1() map[string]interface{} {
	return map[string]interface{}{
		"/api/batch-tasks": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Create batch task queue",
				"description": "Create a batch task queue containing multiple tasks",
				"operationId": "createBatchQueue",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/BatchTaskRequest",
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
										"queueId": map[string]interface{}{
											"type":        "string",
											"description": "Queue ID",
										},
										"queue": map[string]interface{}{
											"$ref": "#/components/schemas/BatchQueue",
										},
										"started": map[string]interface{}{
											"type":        "boolean",
											"description": "Whether execution started immediately",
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
			"get": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "List batch task queues",
				"description": "Get all batch task queues",
				"operationId": "listBatchQueues",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"queues": map[string]interface{}{
											"type":        "array",
											"description": "Queue list",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/BatchQueue",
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
		"/api/batch-tasks/{queueId}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Get batch task queue",
				"description": "Get detailed information for the specified batch task queue",
				"operationId": "getBatchQueue",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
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
									"$ref": "#/components/schemas/BatchQueue",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Queue not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Delete batch task queue",
				"description": "Delete the specified batch task queue",
				"operationId": "deleteBatchQueue",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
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
						"description": "Queue not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/batch-tasks/{queueId}/start": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Start batch task queue",
				"description": "Start executing tasks in the batch task queue",
				"operationId": "startBatchQueue",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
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
						"description": "Queue not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/batch-tasks/{queueId}/pause": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Pause batch task queue",
				"description": "Pause the currently executing batch task queue",
				"operationId": "pauseBatchQueue",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Paused successfully",
					},
					"404": map[string]interface{}{
						"description": "Queue not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/batch-tasks/{queueId}/tasks": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Add task to queue",
				"description": "Add a new task to the batch task queue. Tasks are appended to the end of the queue and executed sequentially in queue order. Each task creates an independent conversation with full state tracking.\n**Task format**:\nTask content is a string describing the security testing task to execute. For example:\n- \"Scan http://example.com for SQL injection vulnerabilities\"\n- \"Perform a port scan on 192.168.1.1\"\n- \"Detect XSS vulnerabilities on https://target.com\"\n**Usage example**:\n```json\n{\n  \"task\": \"Scan http://example.com for SQL injection vulnerabilities\"\n}\n```",
				"operationId": "addBatchTask",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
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
								"required": []string{"task"},
								"properties": map[string]interface{}{
									"task": map[string]interface{}{
										"type":        "string",
										"description": "Task content describing the security testing task to execute (required)",
										"example":     "Scan http://example.com for SQL injection vulnerabilities",
									},
								},
							},
							"examples": map[string]interface{}{
								"sqlInjection": map[string]interface{}{
									"summary":     "SQL injection scan",
									"description": "Scan the target website for SQL injection vulnerabilities",
									"value": map[string]interface{}{
										"task": "Scan http://example.com for SQL injection vulnerabilities",
									},
								},
								"portScan": map[string]interface{}{
									"summary":     "Port scan",
									"description": "Perform a port scan on the target IP",
									"value": map[string]interface{}{
										"task": "Perform a port scan on 192.168.1.1",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Added successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"taskId": map[string]interface{}{
											"type":        "string",
											"description": "Newly added task ID",
										},
										"message": map[string]interface{}{
											"type":        "string",
											"description": "Success message",
											"example":     "Task added to queue",
										},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters (e.g. task is empty)",
					},
					"404": map[string]interface{}{
						"description": "Queue not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/batch-tasks/{queueId}/tasks/{taskId}": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Update batch task",
				"description": "Update the specified task in the batch task queue",
				"operationId": "updateBatchTask",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "taskId",
						"in":          "path",
						"required":    true,
						"description": "Task ID",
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
								"type": "object",
								"properties": map[string]interface{}{
									"task": map[string]interface{}{
										"type":        "string",
										"description": "Task content",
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
						"description": "Task not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Delete batch task",
				"description": "Delete the specified task from the batch task queue",
				"operationId": "deleteBatchTask",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "taskId",
						"in":          "path",
						"required":    true,
						"description": "Task ID",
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
						"description": "Task not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/batch-tasks/{queueId}/rerun": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Rerun batch task queue",
				"description": "Reset a completed or cancelled batch task queue and restart execution of all tasks.",
				"operationId": "rerunBatchQueue",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Rerun successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{"type": "string", "example": "Batch task has restarted"},
										"queueId": map[string]interface{}{"type": "string", "description": "Queue ID"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Only completed or cancelled queues can be rerun"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Queue not found"},
				},
			},
		},
		"/api/batch-tasks/{queueId}/metadata": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Update queue metadata",
				"description": "Update the title, role, and agent mode of a batch task queue.",
				"operationId": "updateBatchQueueMetadata",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"title":     map[string]interface{}{"type": "string", "description": "Queue title"},
									"role":      map[string]interface{}{"type": "string", "description": "Role name to use"},
									"agentMode": map[string]interface{}{"type": "string", "description": "Agent mode", "enum": []string{"single", "deep", "plan_execute", "supervisor"}},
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
										"queue": map[string]interface{}{"$ref": "#/components/schemas/BatchQueue"},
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

func openAPIPathsBatchTasks2() map[string]interface{} {
	return map[string]interface{}{
		"/api/batch-tasks/{queueId}/schedule": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Update queue schedule configuration",
				"description": "Update the schedule mode and Cron expression of a batch task queue. Cannot be modified while the queue is running.",
				"operationId": "updateBatchQueueSchedule",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"scheduleMode": map[string]interface{}{"type": "string", "description": "Schedule mode", "enum": []string{"manual", "cron"}},
									"cronExpr":     map[string]interface{}{"type": "string", "description": "Cron expression (required when scheduleMode is cron)", "example": "0 2 * * *"},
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
										"queue": map[string]interface{}{"$ref": "#/components/schemas/BatchQueue"},
									},
								},
							},
						},
					},
					"400": map[string]interface{}{"description": "Invalid parameters or queue is running"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Queue not found"},
				},
			},
		},
		"/api/batch-tasks/{queueId}/schedule-enabled": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Batch tasks"},
				"summary":     "Toggle Cron auto-scheduling",
				"description": "Enable or disable Cron auto-scheduling for a batch task queue; manual execution is unaffected.",
				"operationId": "setBatchQueueScheduleEnabled",
				"parameters": []map[string]interface{}{
					{
						"name":        "queueId",
						"in":          "path",
						"required":    true,
						"description": "Queue ID",
						"schema":      map[string]interface{}{"type": "string"},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"scheduleEnabled"},
								"properties": map[string]interface{}{
									"scheduleEnabled": map[string]interface{}{"type": "boolean", "description": "Whether auto-scheduling is enabled"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Set successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"queue": map[string]interface{}{"$ref": "#/components/schemas/BatchQueue"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Queue not found"},
				},
			},
		},
	}
}

func openAPIPathsAssets() map[string]interface{} {
	return map[string]interface{}{
		"/api/assets/import": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Asset management"},
				"summary":     "Batch import assets",
				"description": "Create new assets or deduplicate/update existing ones by \"target + port + protocol\". Accepts JSON, not XLSX/CSV files directly; up to 100000 entries per request; requires the asset:write permission.",
				"operationId": "importAssets",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{"$ref": "#/components/schemas/AssetImportRequest"},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Import completed",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{"$ref": "#/components/schemas/AssetImportResult"},
							},
						},
					},
					"400": map[string]interface{}{"description": "Count or asset field validation failed"},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"403": map[string]interface{}{"description": "Missing asset:write permission or no access to the specified project"},
					"500": map[string]interface{}{"description": "Import transaction failed"},
				},
			},
		},
	}
}

func openAPIPathsProjects() map[string]interface{} {
	return map[string]interface{}{
		"/api/projects": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Project management"},
				"summary":     "List projects",
				"operationId": "listProjects",
				"parameters": []map[string]interface{}{
					{"name": "status", "in": "query", "schema": map[string]interface{}{"type": "string", "enum": []string{"active", "archived"}}},
					{"name": "limit", "in": "query", "schema": map[string]interface{}{"type": "integer", "default": 200}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Project list"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
			"post": map[string]interface{}{
				"tags":        []string{"Project management"},
				"summary":     "Create project",
				"operationId": "createProject",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"name":         map[string]interface{}{"type": "string"},
									"description":  map[string]interface{}{"type": "string"},
									"scope_json":   map[string]interface{}{"type": "string"},
									"lessons_mode": map[string]interface{}{"type": "string", "enum": []string{"off", "shadow", "inject"}, "default": "off"},
								},
								"required": []string{"name"},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Created successfully"},
					"401": map[string]interface{}{"description": "Unauthorized"},
				},
			},
		},
		"/api/projects/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Get project", "operationId": "getProject",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Project details"}},
			},
			"put": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Update project", "operationId": "updateProject",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Updated successfully"}},
			},
			"delete": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Delete project", "operationId": "deleteProject",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"description": "Permanently delete the project along with its conversations, vulnerabilities, deep assessments, project data, and server working directory.",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Project and files deleted"},
					"202": map[string]interface{}{"description": "Project deleted; the server will retry file cleanup"},
					"403": map[string]interface{}{"description": "Not authorized to delete this project or other users' resources associated with it"},
					"404": map[string]interface{}{"description": "Project not found"},
					"409": map[string]interface{}{"description": "Project still has running tasks"},
				},
			},
		},
		"/api/projects/{id}/lessons": map[string]interface{}{
			"get": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "List project handling experience", "operationId": "listProjectLessons",
				"description": "When the caller has relevant vulnerability read permission, the response includes vulnerability_type and summary fields backed by readable evidence.",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Project experience and current recording mode"},
					"403": map[string]interface{}{"description": "Missing project read permission"},
					"404": map[string]interface{}{"description": "Project not found"},
				},
			},
		},
		"/api/projects/{id}/lessons/extract": map[string]interface{}{
			"post": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Extract or update project handling experience", "operationId": "extractProjectLessons",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"204": map[string]interface{}{"description": "Extraction completed"},
					"403": map[string]interface{}{"description": "Missing project edit permission"},
					"404": map[string]interface{}{"description": "Project not found"},
					"409": map[string]interface{}{"description": "Project experience recording is disabled"},
				},
			},
		},
		"/api/projects/{id}/facts": map[string]interface{}{
			"get": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "List or get facts by key", "operationId": "listProjectFacts",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "fact_key", "in": "query", "schema": map[string]interface{}{"type": "string"}},
					{"name": "include_links", "in": "query", "schema": map[string]interface{}{"type": "boolean"}},
					{"name": "include_link_counts", "in": "query", "schema": map[string]interface{}{"type": "boolean"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Fact list or single fact (may include link_counts / outgoing_links)"}},
			},
			"post": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Create/update fact", "operationId": "upsertProjectFactREST",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"fact_key": map[string]interface{}{"type": "string"},
									"summary":  map[string]interface{}{"type": "string"},
									"links": map[string]interface{}{
										"type": "array",
										"items": map[string]interface{}{
											"type": "object",
											"properties": map[string]interface{}{
												"to":   map[string]interface{}{"type": "string"},
												"type": map[string]interface{}{"type": "string"},
											},
										},
									},
									"links_text": map[string]interface{}{"type": "string", "description": "type: fact_key, one per line"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Success"}},
			},
		},
		"/api/projects/{id}/fact-graph": map[string]interface{}{
			"get": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Get project fact attack path graph", "operationId": "getProjectFactGraph",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "view", "in": "query", "schema": map[string]interface{}{"type": "string", "enum": []string{"path", "full"}, "default": "path"}},
					{"name": "exclude_deprecated", "in": "query", "schema": map[string]interface{}{"type": "boolean", "default": true}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "nodes + edges"}},
			},
		},
		"/api/projects/{id}/fact-edges": map[string]interface{}{
			"get": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "List all project fact edges", "operationId": "listProjectFactEdges",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Edge list"}},
			},
			"post": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Add fact edge", "operationId": "createProjectFactEdge",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"source_fact_key", "target_fact_key", "edge_type"},
								"properties": map[string]interface{}{
									"source_fact_key": map[string]interface{}{"type": "string"},
									"target_fact_key": map[string]interface{}{"type": "string"},
									"edge_type":       map[string]interface{}{"type": "string"},
									"confidence":      map[string]interface{}{"type": "string"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Edge created"}},
			},
		},
		"/api/projects/{id}/fact-edges/{edgeId}": map[string]interface{}{
			"delete": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Delete fact edge", "operationId": "deleteProjectFactEdge",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "edgeId", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Deleted successfully"}},
			},
		},
		"/api/projects/{id}/promote-attack-chain/{conversationId}": map[string]interface{}{
			"post": map[string]interface{}{
				"tags": []string{"Project management"}, "summary": "Promote conversation attack chain to project fact graph", "operationId": "promoteAttackChainToProject",
				"parameters": []map[string]interface{}{
					{"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
					{"name": "conversationId", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{"200": map[string]interface{}{"description": "Promotion result (facts/edges/graph)"}},
			},
		},
	}
}

func openAPIPathsVulnerabilities() map[string]interface{} {
	return map[string]interface{}{
		"/api/vulnerabilities": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "List vulnerabilities",
				"description": "Get the vulnerability list with pagination and filtering support",
				"operationId": "listVulnerabilities",
				"parameters": []map[string]interface{}{
					vulnerabilityArchiveParameter,
					{
						"name":        "limit",
						"in":          "query",
						"required":    false,
						"description": "Page size",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 20,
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
						"name":        "page",
						"in":          "query",
						"required":    false,
						"description": "Page number (mutually exclusive with offset)",
						"schema": map[string]interface{}{
							"type":    "integer",
							"minimum": 1,
						},
					},
					{
						"name":        "id",
						"in":          "query",
						"required":    false,
						"description": "Vulnerability ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "conversation_id",
						"in":          "query",
						"required":    false,
						"description": "Conversation ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "project_id",
						"in":          "query",
						"required":    false,
						"description": "Project ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
					{
						"name":        "severity",
						"in":          "query",
						"required":    false,
						"description": "Severity",
						"schema": map[string]interface{}{
							"type": "string",
							"enum": []string{"critical", "high", "medium", "low", "info"},
						},
					},
					{
						"name":        "status",
						"in":          "query",
						"required":    false,
						"description": "Status",
						"schema": map[string]interface{}{
							"type": "string",
							"enum": []string{"open", "closed", "fixed"},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ListVulnerabilitiesResponse",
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
				"tags":        []string{"Vulnerability management"},
				"summary":     "Create vulnerability",
				"description": "Create a new vulnerability record",
				"operationId": "createVulnerability",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/CreateVulnerabilityRequest",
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
									"$ref": "#/components/schemas/Vulnerability",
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
		"/api/vulnerabilities/stats": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "Get vulnerability statistics",
				"description": "Get vulnerability statistics",
				"operationId": "getVulnerabilityStats",
				"parameters":  []map[string]interface{}{vulnerabilityArchiveParameter},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/VulnerabilityStats",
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
		"/api/vulnerabilities/{id}/archive": map[string]interface{}{
			"put": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "Archive or restore a single vulnerability",
				"description": "Update the individual archive status of a vulnerability. When the owning project is archived, the vulnerability remains archived with the project.",
				"operationId": "setVulnerabilityArchived",
				"parameters": []map[string]interface{}{{
					"name": "id", "in": "path", "required": true,
					"schema": map[string]interface{}{"type": "string"},
				}},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{"application/json": map[string]interface{}{
						"schema": map[string]interface{}{
							"type": "object", "required": []string{"archived"},
							"properties": map[string]interface{}{"archived": map[string]interface{}{"type": "boolean"}},
						},
					}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Archive status saved"},
					"400": map[string]interface{}{"description": "Missing valid archived field"},
					"404": map[string]interface{}{"description": "Vulnerability not found"},
				},
			},
		},
		"/api/vulnerabilities/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "Get vulnerability",
				"description": "Get detailed information for the specified vulnerability",
				"operationId": "getVulnerability",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Vulnerability ID",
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
									"$ref": "#/components/schemas/Vulnerability",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Vulnerability not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "Update vulnerability",
				"description": "Update vulnerability information",
				"operationId": "updateVulnerability",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Vulnerability ID",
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
								"$ref": "#/components/schemas/UpdateVulnerabilityRequest",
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
									"$ref": "#/components/schemas/Vulnerability",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Bad request parameters",
					},
					"404": map[string]interface{}{
						"description": "Vulnerability not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Vulnerability management"},
				"summary":     "Delete vulnerability",
				"description": "Delete the specified vulnerability",
				"operationId": "deleteVulnerability",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Vulnerability ID",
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
						"description": "Vulnerability not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
	}
}

func openAPIPathsRoles() map[string]interface{} {
	return map[string]interface{}{
		"/api/roles": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Role management"},
				"summary":     "List roles",
				"description": "Get all security testing roles",
				"operationId": "getRoles",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"roles": map[string]interface{}{
											"type":        "array",
											"description": "Role list",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/RoleConfig",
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
			"post": map[string]interface{}{
				"tags":        []string{"Role management"},
				"summary":     "Create role",
				"description": "Create a new security testing role",
				"operationId": "createRole",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/RoleConfig",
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
		"/api/roles/{name}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Role management"},
				"summary":     "Get role",
				"description": "Get detailed information for the specified role",
				"operationId": "getRole",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Role name",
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
									"type": "object",
									"properties": map[string]interface{}{
										"role": map[string]interface{}{
											"$ref": "#/components/schemas/RoleConfig",
										},
									},
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Role not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Role management"},
				"summary":     "Update role",
				"description": "Update the configuration of the specified role",
				"operationId": "updateRole",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Role name",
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
								"$ref": "#/components/schemas/RoleConfig",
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
					"404": map[string]interface{}{
						"description": "Role not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Role management"},
				"summary":     "Delete role",
				"description": "Delete the specified role",
				"operationId": "deleteRole",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Role name",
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
						"description": "Role not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
	}
}

func openAPIPathsSkills() map[string]interface{} {
	return map[string]interface{}{
		"/api/skills": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "List Skills",
				"description": "Get all Skills with pagination and search support",
				"operationId": "getSkills",
				"parameters": []map[string]interface{}{
					{
						"name":        "limit",
						"in":          "query",
						"required":    false,
						"description": "Page size",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 20,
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
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"skills": map[string]interface{}{
											"type":        "array",
											"description": "Skills list",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/Skill",
											},
										},
										"total": map[string]interface{}{
											"type":        "integer",
											"description": "Total",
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
				"tags":        []string{"Skills management"},
				"summary":     "Create Skill",
				"description": "Create a new Skill",
				"operationId": "createSkill",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/CreateSkillRequest",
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
		"/api/skills/stats": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Get Skill statistics",
				"description": "Get Skill invocation statistics",
				"operationId": "getSkillStats",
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
			"delete": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Clear Skill statistics",
				"description": "Clear invocation statistics for all Skills",
				"operationId": "clearSkillStats",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Cleared successfully",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/skills/{name}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Get Skill",
				"description": "Get detailed information for the specified Skill",
				"operationId": "getSkill",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Skill name",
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
									"$ref": "#/components/schemas/Skill",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Skill not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"put": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Update Skill",
				"description": "Update information for the specified Skill",
				"operationId": "updateSkill",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Skill name",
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
								"$ref": "#/components/schemas/UpdateSkillRequest",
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
					"404": map[string]interface{}{
						"description": "Skill not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Delete Skill",
				"description": "Delete the specified Skill",
				"operationId": "deleteSkill",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Skill name",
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
						"description": "Skill not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/skills/{name}/bound-roles": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Get bound roles",
				"description": "Get all roles using the specified Skill",
				"operationId": "getSkillBoundRoles",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Skill name",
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
									"type": "object",
									"properties": map[string]interface{}{
										"roles": map[string]interface{}{
											"type":        "array",
											"description": "Role list",
											"items": map[string]interface{}{
												"type": "string",
											},
										},
									},
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Skill not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/skills/{name}/stats": map[string]interface{}{
			"delete": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Clear Skill statistics",
				"description": "Clear invocation statistics for the specified Skill",
				"operationId": "clearSkillStatsByName",
				"parameters": []map[string]interface{}{
					{
						"name":        "name",
						"in":          "path",
						"required":    true,
						"description": "Skill name",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Cleared successfully",
					},
					"404": map[string]interface{}{
						"description": "Skill not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/skills/{name}/files": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "List skill package files",
				"description": "Get the list of all files under the specified skill package directory.",
				"operationId": "listSkillPackageFiles",
				"parameters": []map[string]interface{}{
					{"name": "name", "in": "path", "required": true, "description": "Skill name/ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"files": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "File path list"},
									},
								},
							},
						},
					},
					"401": map[string]interface{}{"description": "Unauthorized"},
					"404": map[string]interface{}{"description": "Skill not found"},
				},
			},
		},
		"/api/skills/{name}/file": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Skills management"},
				"summary":     "Get skill package file content",
				"description": "Read the content of the specified file in the skill package.",
				"operationId": "getSkillPackageFile",
				"parameters": []map[string]interface{}{
					{"name": "name", "in": "path", "required": true, "description": "Skill name/ID", "schema": map[string]interface{}{"type": "string"}},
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
										"path":    map[string]interface{}{"type": "string", "description": "File path"},
										"content": map[string]interface{}{"type": "string", "description": "File content"},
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
				"tags":        []string{"Skills management"},
				"summary":     "Write skill package file",
				"description": "Write or update the content of a file in the skill package.",
				"operationId": "putSkillPackageFile",
				"parameters": []map[string]interface{}{
					{"name": "name", "in": "path", "required": true, "description": "Skill name/ID", "schema": map[string]interface{}{"type": "string"}},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"path"},
								"properties": map[string]interface{}{
									"path":    map[string]interface{}{"type": "string", "description": "File relative path"},
									"content": map[string]interface{}{"type": "string", "description": "File content"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Saved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"message": map[string]interface{}{"type": "string", "example": "saved"},
										"path":    map[string]interface{}{"type": "string"},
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

func openAPIPathsMonitor() map[string]interface{} {
	return map[string]interface{}{
		"/api/monitor": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Get monitoring information",
				"description": "Get tool execution monitoring information with pagination and filtering support",
				"operationId": "monitor",
				"parameters": []map[string]interface{}{
					{
						"name":        "page",
						"in":          "query",
						"required":    false,
						"description": "Page number",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 1,
							"minimum": 1,
						},
					},
					{
						"name":        "page_size",
						"in":          "query",
						"required":    false,
						"description": "Page size",
						"schema": map[string]interface{}{
							"type":    "integer",
							"default": 20,
							"minimum": 1,
							"maximum": 100,
						},
					},
					{
						"name":        "status",
						"in":          "query",
						"required":    false,
						"description": "Status filter",
						"schema": map[string]interface{}{
							"type": "string",
							"enum": []string{"queued", "running", "completed", "failed", "cancelled", "hard_timeout", "orphaned"},
						},
					},
					{
						"name":        "tool",
						"in":          "query",
						"required":    false,
						"description": "Tool name filter (partial match supported)",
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
									"$ref": "#/components/schemas/MonitorResponse",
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
		"/api/monitor/execution/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Get execution record",
				"description": "Get detailed information for the specified execution record",
				"operationId": "getExecution",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Execution ID",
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
									"$ref": "#/components/schemas/ToolExecution",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Execution record not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
			"delete": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Delete execution record",
				"description": "Delete the specified execution record",
				"operationId": "deleteExecution",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Execution ID",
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
						"description": "Execution record not found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/monitor/execution/{id}/cancel": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Cancel in-progress tool execution",
				"description": "Send a context cancellation signal to an MCP tool call currently executing in this process; the parent conversation/multi-step task may continue. Returns 404 if the execution has ended or is not running in this process.",
				"operationId": "cancelExecution",
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "Execution ID",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": false,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"note": map[string]interface{}{
										"type":        "string",
										"description": "Optional. When non-empty, merged with the tool's returned output before being handed to the LLM, with a \"User Termination Note\" heading block to distinguish it from the original command-line text",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Termination signal sent",
					},
					"400": map[string]interface{}{
						"description": "Request body is not valid JSON",
					},
					"404": map[string]interface{}{
						"description": "No in-progress tool execution found",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/monitor/executions": map[string]interface{}{
			"delete": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Batch delete execution records",
				"description": "Batch delete execution records",
				"operationId": "deleteExecutions",
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Deleted successfully",
					},
					"401": map[string]interface{}{
						"description": "Unauthorized",
					},
				},
			},
		},
		"/api/monitor/stats": map[string]interface{}{
			"get": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Get statistics",
				"description": "Get tool execution statistics",
				"operationId": "getStats",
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
		"/api/monitor/executions/names": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"Monitoring"},
				"summary":     "Batch get tool names",
				"description": "Batch get tool names for a list of execution IDs, eliminating frontend N+1 request issues.",
				"operationId": "batchGetToolNames",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"ids"},
								"properties": map[string]interface{}{
									"ids": map[string]interface{}{
										"type":        "array",
										"items":       map[string]interface{}{"type": "string"},
										"description": "Execution record ID list",
									},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Success; returns a map of ID to tool name",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":                 "object",
									"additionalProperties": map[string]interface{}{"type": "string"},
									"description":          "Key is execution ID, value is tool name",
									"example":              map[string]interface{}{"exec-001": "nmap", "exec-002": "sqlmap"},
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

func openAPIPathsFofa() map[string]interface{} {
	return map[string]interface{}{
		"/api/fofa/search": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"FOFA reconnaissance"},
				"summary":     "FOFA search",
				"description": "Execute a FOFA search query through the backend proxy and return asset information.",
				"operationId": "fofaSearch",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"query"},
								"properties": map[string]interface{}{
									"query":  map[string]interface{}{"type": "string", "description": "FOFA query syntax", "example": "domain=\"example.com\""},
									"size":   map[string]interface{}{"type": "integer", "description": "Number of results to return (default 100, max 10000)", "default": 100},
									"page":   map[string]interface{}{"type": "integer", "description": "Page number (default 1)", "default": 1},
									"fields": map[string]interface{}{"type": "string", "description": "Fields to return, comma-separated", "example": "host,ip,port,title"},
									"full":   map[string]interface{}{"type": "boolean", "description": "Whether to query all data", "default": false},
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
										"query":         map[string]interface{}{"type": "string", "description": "Actual query executed"},
										"size":          map[string]interface{}{"type": "integer"},
										"page":          map[string]interface{}{"type": "integer"},
										"total":         map[string]interface{}{"type": "integer", "description": "Total matches"},
										"fields":        map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
										"results_count": map[string]interface{}{"type": "integer"},
										"results":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}, "description": "Search result list"},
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
		"/api/fofa/parse": map[string]interface{}{
			"post": map[string]interface{}{
				"tags":        []string{"FOFA reconnaissance"},
				"summary":     "Parse natural language into FOFA syntax",
				"description": "Use AI to parse a natural-language description into FOFA query syntax; requires manual confirmation before executing the query.",
				"operationId": "fofaParse",
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"type":     "object",
								"required": []string{"text"},
								"properties": map[string]interface{}{
									"text": map[string]interface{}{"type": "string", "description": "Natural-language description", "example": "Find websites using WordPress"},
								},
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Parsed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"query":       map[string]interface{}{"type": "string", "description": "Generated FOFA query syntax"},
										"explanation": map[string]interface{}{"type": "string", "description": "Syntax explanation"},
										"warnings":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Potential risks or ambiguities"},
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
