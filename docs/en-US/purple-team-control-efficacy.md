# Purple-Team Control Efficacy and ATT&CK Telemetry Correlation

This document specifies the optional Deep Assessment extension that correlates SIEM, EDR, and WAF alert webhooks with exploration-graph edges, MITRE ATT&CK techniques, and dwell-time deltas.

For task-oriented instructions, see the [User Guide](purple-team-control-efficacy-guide.md) and the [hands-on walkthrough](purple-team-control-efficacy-walkthrough.md).

## Goals

- Tag exploration-graph edges with offline-validated MITRE ATT&CK techniques derived from receipt evidence and validated taxonomy IDs.
- Accept optional inbound SIEM/EDR/WAF webhooks scoped to an assessment with authentication, replay protection, rate limits, and bounded payloads.
- Correlate alerts deterministically to execution edges and expose alert firing status, prevention disposition when reported, and dwell-time deltas.
- Show control-efficacy coverage in the workbench, graph overlay, and assessment report.
- Remain disabled by default and preserve the existing graph views, cold archives, evidence integrity, and four-locale English-first localization.

## Non-goals

- No outbound webhooks, SOAR actions, or automatic containment.
- No raw webhook payload retention by default. Store normalized fields, redacted message text, and a SHA-256 digest.
- No model-generated alert truth. The LLM may not mark an alert fired, missed, or suppressed.
- No new external database, queue, or vendor SDK dependency in the first release. The generic normalized webhook envelope and adapter boundary are provided first.

## Configuration

Add an optional top-level `purple_team` configuration section, disabled by default:

```yaml
purple_team:
  enabled: false
  retention_days: 30
  correlation_grace_seconds: 120
  clock_skew_seconds: 60
  max_events_per_assessment: 5000
  webhook_max_body_bytes: 262144
  webhook_rate_limit_per_minute: 120
```

`enabled` is the global kill switch for source management, ingestion, and graph telemetry enrichment. Per-assessment sources are required for any data to be collected.

## Data model

New tables in `internal/database/schemas/application.sql`:

- `deep_assessment_telemetry_sources`: per-assessment source configuration. Stores kind (`siem`, `edr`, `waf`), adapter (`generic`), display name, SHA-256 token hash, encrypted signing secret, explicit coverage declaration, rule/technique field mapping, enabled flag, creator, timestamps, last event time, and last error. Secrets are returned only once at create/rotate time.
- `deep_assessment_telemetry_events`: normalized alert events with source, external ID, dedupe key, status (`fired`, `resolved`, `suppressed`), optional disposition (`blocked`, `detected`, `allowed`, `unknown`), severity, rule ID/name, technique IDs, observable fields, redacted message, fired time, received time, raw SHA-256, and raw byte count. Unique per source and dedupe key; repeat external IDs update the existing event.
- `deep_assessment_technique_observations`: technique observations bound to `task_id`, `step_id`, `call_id`, provenance (`rule`, `agent`, `manual`, `alert`), confidence, start/finish times, evidence JSON, and created time.
- `deep_assessment_alert_links`: links between telemetry events and technique observations with link method (`auto` or `manual`), reason, actor, and created time. Unique per event and observation.

`deep_assessment_calls` gains `started_at` and `finished_at` columns populated by `BeginCall` and `finishCall`; existing rows may remain empty and are handled conservatively.

## ATT&CK technique tagging

- Reuse `internal/knowledge/taxonomy` (`attack.json`). Validate every technique ID against the embedded MITRE ATT&CK Enterprise catalog before storing it.
- Derive deterministic rule observations on successful or failed tool receipts from explicit tool/argument rules. High-confidence examples: port scanners (`nmap`, `masscan`, `rustscan`, `naabu`) → `T1046`; vulnerability scanners (`nuclei`, `nikto`, `wpscan`) → `T1595.002`; brute force tools (`hydra`, `medusa`, `patator`, `kerbrute`) → `T1110`; `sqlmap` → `T1190`; credential dumping tools → `T1003`; common shell discovery commands → `T1033`/`T1082`.
- Manual observations can be added through the API with a validated technique ID.
- Provider alert techniques must be valid catalog IDs. Unknown or malformed IDs are rejected by the webhook. Source-level `mapping` can map rule IDs/names or default rules to technique IDs when a provider does not include ATT&CK metadata.

## Alert status and dwell time

For each technique observation, derive its status from linked events, source coverage, and the configured grace window:

| Status | Meaning |
| --- | --- |
| `not_monitored` | No enabled source with explicit coverage applies to the observation |
| `pending` | The correlation window is still open |
| `fired` | At least one linked fired/resolved alert exists |
| `missed` | The window closed with explicit coverage and no fired alert |
| `suppressed` | Only suppressed alerts are linked |
| `partial` | Aggregate state for mixed technique outcomes on an edge |

Absence of an alert is `missed` only when an enabled source explicitly declares coverage for the observation's scope. Coverage is configured as `{"mode":"all"}` or `{"mode":"assets","asset_ids":[...]}` and matched against the step's anchored assets.

Dwell-time delta is `first linked fired/resolved event.fired_at - observation.started_at` in milliseconds. Events outside the clock-skew window are not auto-linked. A late alert arriving after a `missed` evaluation upgrades the derived status to `fired` automatically because status is computed from stored links and current time.

Execution edges (`step --executes--> receipt`) carry direct telemetry. Evidence edges inherit telemetry from their target/source step; planning and dependency edges receive a deterministic rollup marked `rolled_up: true`. Projected/merged edges in summary, archive, and paged views aggregate techniques, statuses, dwell deltas, sources, and counts deterministically.

## Webhook ingestion and security

Endpoint: `POST /api/webhooks/deep-assessments/:sourceId`

- Mounted on the public API group with a dedicated rate limiter, outside session authentication.
- Requires `Authorization: Bearer <token>` or `X-CSAI-Webhook-Token: <token>`, verified against the stored hash in constant time.
- Optional HMAC-SHA256 signature uses `X-CSAI-Signature: sha256=<hex>` over `<X-CSAI-Timestamp>.<raw body>` with a 300-second replay window when `X-CSAI-Timestamp` is supplied; secrets are stored encrypted using the existing database secret key.
- Body size is capped by `webhook_max_body_bytes`. JSON fields are length-limited and sanitized. Raw payloads are never logged or stored; only a SHA-256 digest and byte count are retained.
- Generic envelope:

```json
{
  "external_id": "alert-42",
  "status": "fired",
  "disposition": "blocked",
  "severity": "high",
  "rule": {"id": "waf-942100", "name": "SQL injection"},
  "techniques": ["T1190"],
  "observables": {"asset_id": "asset-1", "host": "app.example.test", "ip": "10.0.0.5", "url": "https://app.example.test/login", "path": "/login", "user": "alice", "process": "sqlmap"},
  "message": "Request blocked by WAF",
  "fired_at": "2026-12-20T10:00:00Z"
}
```

- Auto-link only when time window, technique mapping, and observable/asset matches resolve to one unique execution edge; ambiguous alerts remain unlinked for manual review. Manual link/unlink is audited.

## APIs

Authenticated management endpoints use existing `assessments:read`/`assessments:write` RBAC and assessment resource scope:

- `GET /api/deep-assessments/:id/telemetry` — feature status, sources, coverage status, counts, observation/event totals.
- `GET/POST /api/deep-assessments/:id/telemetry/sources` — list or create a source (create returns one-time token, signing secret, webhook path).
- `PUT/DELETE /api/deep-assessments/:id/telemetry/sources/:sourceId` — update or delete.
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/rotate` — rotate token and signing secret, returning new credentials once.
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/test` — local sample validation, no outbound network.
- `GET /api/deep-assessments/:id/telemetry/events` — paginated alert list, filters `unmatched`, `status`, `source_id`, `technique`.
- `GET /api/deep-assessments/:id/telemetry/observations` — technique observations for manual linking.
- `POST /api/deep-assessments/:id/telemetry/events/:eventId/link` — link event to an observation or `{step_id, call_id, technique_id}`.
- `DELETE /api/deep-assessments/:id/telemetry/links/:linkId` — remove a link.
- `POST /api/deep-assessments/:id/telemetry/observations` — add a manual technique observation.
- `GET /api/deep-assessments/:id/telemetry/coverage` — ATT&CK coverage matrix, status counts, unmatched events, dwell summary.

Graph and report endpoints add optional telemetry fields without breaking existing clients:

- `GET /api/deep-assessments/:id/graph` edges gain `telemetry`.
- `GET /api/deep-assessments/:id/graph/node` gains telemetry observations and linked alerts where applicable.
- `GET /api/deep-assessments/:id/report` includes a control-efficacy section with coverage caveats.

## UI

- New Control efficacy tab in the Deep Assessment workbench: feature status, source management (create, rotate, disable/delete, copy endpoint and one-time credentials), coverage matrix by tactic/technique, status counts, unmatched alert inbox with manual linking, observation list.
- Exploration Graph: optional Control overlay toggle; edge badges/visual status, technique/dwell display in node detail, legend; export retains overlay markers when enabled.
- All UI strings use `t(key, params, fallback)` and exist with matching variables in `en-US`, `zh-CN`, `ru-RU`, and `ar-SA`. Non-Chinese catalogs contain no Han characters.
- Graph remains unchanged when the feature or sources are disabled.

## Testing requirements

- Go: schema/migration, technique validation/rules, webhook token/HMAC/replay/body limits, idempotent updates, unique-edge auto-link vs ambiguous unlinked, status semantics (`not_monitored`, `pending`, `fired`, `missed`, `suppressed`), dwell delta and skew, manual link/unlink, RBAC/resource access, secret redaction, cascades, graph projection/archive aggregation, disabled feature behavior.
- Frontend: Node locale tests and Playwright specs for source setup, coverage/status display, manual link, graph overlay, export, and permissions.
- Verification: `GOTOOLCHAIN=local go test ./...`, `go vet ./...`, frontend build, Node tests, `npm run audit:i18n`, relevant Playwright specs, `git diff --check`.
