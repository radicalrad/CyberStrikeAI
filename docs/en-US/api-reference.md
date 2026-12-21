# API Reference

CyberStrikeAI exposes built-in OpenAPI docs:

```text
/api-docs
GET /api/openapi/spec
```

The OpenAPI spec is protected to avoid exposing the API surface to unauthenticated users.

## Authentication

Login:

```http
POST /api/auth/login
Content-Type: application/json

{"password":"your-password"}
```

The auth middleware accepts token from:

1. `Authorization: Bearer <token>`
2. `Authorization: <token>`
3. `?token=<token>`
4. `auth_token` cookie

Prefer `Authorization: Bearer` for scripts. Query tokens can leak through logs.

## Agent APIs

Single-agent:

- `POST /api/agent`
- `POST /api/agent/stream`

Multi-agent:

- `POST /api/multi-agent`
- `POST /api/multi-agent/stream`

`orchestration` may be `deep`, `plan_execute`, or `supervisor`.

Common request body fields:

| Field | Meaning |
| --- | --- |
| `message` | User message, required. |
| `conversationId` | Continue an existing conversation; empty creates a new one. |
| `projectId` | Project for a new conversation; empty may follow `config.project.default_project_id`. |
| `role` | Use a named role. |
| `aiChannelId` | Select a channel from `ai.channels`; empty follows `ai.default_channel`. |
| `reasoning` | Per-session reasoning override, controlled by the channel's `reasoning.allow_client_reasoning`. |
| `hitl` | Per-session human-in-the-loop settings. |

## SSE Notes

Streaming endpoints are long-lived. Clients should:

- handle `error` events;
- wait for `done`;
- avoid blindly replaying destructive requests;
- disable proxy buffering;
- pass `conversationId` when continuing a conversation.

## File Management Sources

The file management page and `GET /api/chat-uploads` group conversation-related files by source. Directory names still use project IDs or conversation IDs for stability, while the UI prefers project names or conversation titles and keeps the full ID available in tooltips or copied paths.

| Source | `source` | Typical directory | Meaning | Mutability |
| --- | --- | --- | --- | --- |
| Workspace files | `workspace` | `tmp/workspace/projects/<projectId>/...`, `tmp/workspace/conversations/<conversationId>/...` | The Agent workspace for downloaded files, analysis scripts, intermediate results, and generated CSV/XLSX/Markdown files. If an AI-generated file is missing from the UI, check this source first. | Read-only listing; supports copy path, download, and export. |
| Conversation artifacts | `conversation_artifact` | `data/conversation_artifacts/<conversationId>/...` | Conversation-scoped deliverables or archived artifacts such as summaries, reports, or middleware-generated artifacts. | Read-only listing; supports copy path, download, and export. |
| Tool outputs | `reduction` | `tmp/reduction/projects/<projectId>/...`, `tmp/reduction/conversations/<conversationId>/...` | Persisted full tool outputs, scan raw data, or outputs saved before truncation. Useful for reviewing long command or scan results. | Read-only listing; supports copy path, download, and export. |
| Chat uploads | `upload` | `chat_uploads/<date>/<conversationId>/...` | Files manually uploaded in chat or from the file management page. Copy the server absolute path into chat when the AI should reference a file. | Supports upload, mkdir, text edit, rename, delete, copy path, download, and export. |

Related endpoints:

- `GET /api/chat-uploads`: list files filtered by source, project, conversation, or filename.
- `GET /api/chat-uploads/path`: resolve a file-management relative path or internal virtual path to a server absolute path for copy actions.
- `GET /api/chat-uploads/download`: download a file.
- `GET /api/chat-uploads/export`: export the current filtered result as a ZIP.
- `POST /api/chat-uploads`: upload into the chat uploads directory.

## Asset Management and Bulk Import

Asset endpoints:

- `GET /api/assets`: list and filter assets;
- `GET /api/assets/selection`: resolve cross-page selection from the current filters, up to 10,000 rows;
- `GET /api/assets/stats`: retrieve statistics; `days` accepts only `7`, `30`, or `90`;
- `POST /api/assets/import`: create or deduplicate and update up to 100,000 assets;
- `POST /api/assets/scan-links`: record up to 10,000 scan links;
- `PUT /api/assets/bulk`: atomically update up to 10,000 assets;
- `PUT /api/assets/project-binding`: bind up to 10,000 asset IDs to a project;
- `POST /api/assets/batch-delete`: atomically delete up to 10,000 assets;
- `POST /api/assets/merge`: merge 2-100 duplicate assets with a shared identity;
- `PUT /api/assets/:id`: update an asset;
- `DELETE /api/assets/:id`: delete an asset.

`GET /api/assets` and `GET /api/assets/selection` share filters and sorting. `selection` ignores pagination and returns all matching rows, up to 10,000:

| Category | Parameters |
| --- | --- |
| Pagination (list only) | `page`, `page_size` (maximum: 100) |
| Common | `q`, `status`, `project_id`, `risk_level`, `min_vulnerabilities`, `max_vulnerabilities` |
| Target and source | `host`, `ip`, `domain`, `port`, `protocol`, `source`, `tag` |
| Responsibility and business | `responsible_person`, `department`, `business_system`, `environment`, `criticality` |
| Location | `country`, `province`, `city` |
| Scan | `scan_state=never|scanned`, `scan_overdue_days`, `last_scan_before`, `last_scan_after` |
| Discovery time | `first_seen_before`, `first_seen_after`, `last_seen_before`, `last_seen_after` |
| Sort | `sort_by`, `sort_order=asc|desc` |

Time parameters accept RFC3339 or `YYYY-MM-DD`. Supported `sort_by` values are `last_seen_at`, `last_scan_at`, `first_seen_at`, `created_at`, `updated_at`, `host`, `port`, `risk_level`, and `vulnerability_count`.

`POST /api/assets/import` accepts JSON, not an XLSX/CSV upload. The Web UI parses the template in the browser, previews it, and converts valid rows to this request:

```http
POST /api/assets/import
Authorization: Bearer <token>
Content-Type: application/json

{
  "source": "manual-import",
  "source_query": "asset-import-2026-07.xlsx",
  "assets": [
    {
      "host": "https://app.example.com:443",
      "domain": "app.example.com",
      "port": 443,
      "protocol": "https",
      "title": "Example App",
      "server": "nginx",
      "project_id": "<project-id>",
      "responsible_person": "Alice",
      "department": "Security",
      "business_system": "Customer Portal",
      "environment": "production",
      "criticality": "critical",
      "tags": ["production", "internet"],
      "status": "active"
    },
    {
      "ip": "192.0.2.10",
      "port": 22,
      "protocol": "ssh",
      "status": "active"
    }
  ]
}
```

Request rules:

- `assets` must contain between 1 and 100,000 entries;
- at least one of `host`, `ip`, or `domain` must be non-empty for each asset;
- `port` must be between `0` and `65535`;
- `status` must be `active` or `inactive`;
- `environment` may be empty or `production`, `staging`, `testing`, `development`, or `other`;
- `criticality` may be empty or `critical`, `high`, `medium`, or `low`;
- an asset may have up to 30 tags, each no longer than 64 characters;
- a non-empty `project_id` must reference a project accessible to the caller;
- the caller needs `asset:write`;
- the server deduplicates by “target + port + protocol” and processes the request in one transaction.

Successful response:

```json
{
  "created": 120,
  "updated": 8,
  "skipped": 2
}
```

`created` counts new records, `updated` counts deduplicated merges, and `skipped` counts empty or inaccessible existing records. Validation errors return `400` with the failing asset position in `error`; inaccessible projects return `403`. See [Asset Management](asset-management.md#import-from-a-spreadsheet) for the template and UI workflow.

Bulk edit example:

```http
PUT /api/assets/bulk
Content-Type: application/json

{
  "asset_ids": ["<asset-id-1>", "<asset-id-2>"],
  "responsible_person": "Alice",
  "department": "Security",
  "environment": "production",
  "criticality": "high",
  "add_tags": ["internet-facing"],
  "remove_tags": ["untriaged"]
}
```

All patch fields are optional; omitted fields retain their current values. `add_tags` and `remove_tags` are deduplicated inside the transaction. Bulk edit, project binding, and batch deletion validate access to every requested asset first, so a missing or inaccessible ID fails the entire operation.

Duplicate merge example:

```http
POST /api/assets/merge
Content-Type: application/json

{
  "asset_ids": ["<primary-id>", "<duplicate-id>"],
  "primary_id": "<primary-id>"
}
```

Every record being removed must share a domain, IP address, or Host with the primary asset. Existing primary values win, empty fields are filled from the other records, and tags are unioned. The caller needs permission to update the primary and delete the other assets.

## Deep Assessment Control Efficacy and ATT&CK Telemetry

Optional purple-team telemetry correlation is disabled by default and configured in the top-level `purple_team` section. See [Purple-Team Control Efficacy and ATT&CK Telemetry Correlation](purple-team-control-efficacy.md) for the full specification, the [User Guide](purple-team-control-efficacy-guide.md) for setup and operation, and the [Walkthrough](purple-team-control-efficacy-walkthrough.md) for a hands-on example.

Authenticated management endpoints use existing `assessments:read` / `assessments:write` RBAC and assessment resource scope:

- `GET /api/deep-assessments/:id/telemetry`: feature status, sources, coverage status, counts, and observation/event totals.
- `GET /api/deep-assessments/:id/telemetry/sources`: list sources; `POST` creates a source and returns its one-time token, signing secret, and webhook path.
- `PUT /api/deep-assessments/:id/telemetry/sources/:sourceId`: update a source; `DELETE` removes it.
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/rotate`: rotate the token and signing secret, returning the new credentials once.
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/test`: validate a local sample payload without outbound network calls.
- `GET /api/deep-assessments/:id/telemetry/events`: paginated alerts with optional `unmatched`, `status`, `source_id`, and `technique` filters.
- `GET /api/deep-assessments/:id/telemetry/observations`: technique observations for manual correlation; `POST` adds a manual observation.
- `POST /api/deep-assessments/:id/telemetry/events/:eventId/link`: link an alert to an observation or to `{step_id, call_id, technique_id}`.
- `DELETE /api/deep-assessments/:id/telemetry/links/:linkId`: remove a correlation link.
- `GET /api/deep-assessments/:id/telemetry/coverage`: ATT&CK coverage matrix, status counts, unmatched alert count, and dwell summary.

Graph and report endpoints add optional telemetry data without breaking existing clients: `GET /api/deep-assessments/:id/graph` edges gain `telemetry`, `GET /api/deep-assessments/:id/graph/node` adds observations and linked alerts where applicable, and `GET /api/deep-assessments/:id/report` includes a control-efficacy section when the feature is enabled and data exists.

Inbound webhook summary:

- `POST /api/webhooks/deep-assessments/:sourceId` is mounted on the public API group with a dedicated rate limiter and does not use user-session authentication.
- Authenticate with `Authorization: Bearer <token>` or `X-CSAI-Webhook-Token: <token>`.
- Optional HMAC-SHA256 signing: `X-CSAI-Signature: sha256=<hex>` over `<X-CSAI-Timestamp>.<raw body>` using `X-CSAI-Timestamp` (300-second replay window).
- Request bodies are bounded by `purple_team.webhook_max_body_bytes`; raw payloads are not retained, only normalized fields, redacted messages, a SHA-256 digest, and byte count.
- The normalized envelope accepts `external_id`, `status`, `disposition`, `severity`, `rule`, `techniques`, `observables`, `message`, and `fired_at`. See the linked specification for the full envelope example and auto-linking rules.

## CVE-Driven Validation

Optional CVE intelligence ingestion, authorized asset matching, bounded validation probes, and SIEM/EDR/WAF correlation are disabled by default and configured in the top-level `cve_validation` section. See [CVE-Driven Validation](cve-validation.md) for the specification and the [User Guide](cve-validation-guide.md) for setup and operation.

- `GET /api/cve-validation/overview`: policy, counts, priority tiers, validation statuses, verdicts, average latency, control gaps, detection sources, coverage rate, and last sync.
- `POST /api/cve-validation/sync`: ingest intelligence and match assets; optional `cve_ids` and `limit`.
- `GET /api/cve-validation/intel` and `GET /api/cve-validation/intel/:cveId`: list intelligence or fetch one record with its asset matches; `POST /api/cve-validation/intel/:cveId/rematch` re-runs matching.
- `GET/POST /api/cve-validation/validations`: list or create manual validation requests; `GET /api/cve-validation/validations/:id` returns the request with probe actions, correlations, and gaps.
- `POST /api/cve-validation/validations/:id/approve`, `/reject`, `/cancel`, `/retest`: operator decisions and retest queueing.
- `GET/POST /api/cve-validation/sources`, `PUT/DELETE /api/cve-validation/sources/:id`, `POST /api/cve-validation/sources/:id/rotate`, and `POST /api/cve-validation/sources/:id/test`: detection source lifecycle. Create and rotate return one-time credentials; test validates a sample locally.
- `GET /api/cve-validation/events`: ingested detection events, filtered by `source_id` and `status`.
- `GET /api/cve-validation/gaps`, `PUT /api/cve-validation/gaps/:id`, and `POST /api/cve-validation/gaps/:id/retest`: control gaps and retests.
- `GET /api/cve-validation/report` and `GET /api/cve-validation/report.md`: structured JSON and Markdown reports.
- `GET/PUT /api/config/cve-validation`: read or update the `cve_validation` configuration section.
- `POST /api/webhooks/cve-validation/:sourceId`: detection webhook that uses a source bearer token and optional HMAC-SHA256 signature instead of a user session.

Operator routes require `cve:read` for GET/HEAD requests and `cve:write` for other methods; settings require `config:read` / `config:write`.

## Stability Tiers

| API type | Stability | Recommendation |
| --- | --- | --- |
| `/api/auth/*` | high | safe to integrate |
| `/api/agent*` | high | preferred chat entry |
| `/api/openapi/spec` | high | client generation |
| `/api/assets/*` | high | asset management and bulk import |
| `/api/config*` | medium | admin automation only |
| `/api/c2/*`, `/api/webshell/*` | medium | high-risk, restrict access |
| frontend private calls | low | avoid plugin dependency |

## Common Areas

- Conversations: `/api/conversations`
- Projects/facts: `/api/projects`
- Assets and bulk import: `/api/assets`
- Vulnerabilities: `/api/vulnerabilities`
- Knowledge: `/api/knowledge/*`
- Roles: `/api/roles`
- Skills: `/api/skills`
- External MCP: `/api/external-mcp`
- Monitoring: `/api/monitor`
- Audit: `/api/audit`
- C2: `/api/c2`
- WebShell: `/api/webshell`
- Deep Assessment telemetry: `/api/deep-assessments/:id/telemetry/*` and `/api/webhooks/deep-assessments/:sourceId`
- CVE-driven validation: `/api/cve-validation/*` and `/api/webhooks/cve-validation/:sourceId`

## Curl Example

```bash
curl -k https://127.0.0.1:8080/api/conversations \
  -H "Authorization: Bearer <token>"
```

```bash
curl -k https://127.0.0.1:8080/api/agent \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"message":"Run authorized basic recon against 127.0.0.1; avoid high-risk actions."}'
```

## Source Anchors

- Routes: `internal/app/app.go`
- Auth middleware: `internal/security/auth_middleware.go`
- OpenAPI: `internal/handler/openapi.go`
- Single-agent: `internal/handler/single_agent.go`
- Multi-agent: `internal/handler/multi_agent.go`
- Asset endpoints: `internal/handler/asset.go`
- Asset storage and deduplication: `internal/database/asset.go`

## Missing deletes and empty lists

After authentication and permission checks, with the requested module available:

- `DELETE /api/c2/profiles/:id` and `DELETE /api/webshell/connections/:id` return `404` for missing or already deleted objects, with `profile not found` and `connection not found` respectively. Genuine database failures return `500` with a generic message; SQL details stay in server logs.
- Successful `GET /api/vulnerabilities` and `GET /api/batch-tasks` queries with no matching records return `200`, with `"vulnerabilities": []` or `"queues": []` and a normal count of `"total": 0`.

Clients can distinguish failed calls from successful empty results using the HTTP status. Empty collections for these two list endpoints now use `[]` instead of `null`.
