# Purple-Team Control Efficacy and ATT&CK Telemetry — User Guide

[Chinese](../zh-CN/purple-team-control-efficacy-guide.md) | [Specification](purple-team-control-efficacy.md) | [Walkthrough](purple-team-control-efficacy-walkthrough.md) | [Documentation home](../README.md)

This guide explains how to use the optional purple-team control-efficacy plugin/extension in CyberStrikeAI Deep Assessments. The plugin is built into CyberStrikeAI as an optional core extension — there is no separate Plugin Hub container or additional service to install. It correlates inbound SIEM, EDR, and WAF webhook alerts with exploration-graph edges, MITRE ATT&CK techniques, alert firing status, and dwell-time deltas.

> The feature is disabled by default. When disabled, assessment behavior and the exploration graph are unchanged.

## 1. What It Does

The extension answers a purple-team question that offensive evidence alone cannot answer:

- **What did the assessment do?** Deterministic rules and manual observations tag execution receipts with validated MITRE ATT&CK Enterprise techniques.
- **Did a control fire?** Authenticated inbound webhooks normalize alert events from SIEM, EDR, or WAF tools and correlate them to one unique execution edge.
- **How fast did it fire?** The first linked `fired`/`resolved` alert produces a dwell-time delta relative to the technique action start.
- **Where are the gaps?** Edges, the Control efficacy tab, and the report show `fired`, `missed`, `pending`, `suppressed`, `not_monitored`, and rolled-up `partial` statuses, with explicit coverage caveats.

The feature does **not** send outbound webhooks, run SOAR actions, or claim that a control blocked something unless the provider reports a `disposition`. The model never decides whether an alert fired or was missed.

## 2. Enable the Extension

Add or update the top-level `purple_team` section in `config.yaml` (see [config.example.yaml](../../config.example.yaml) and [Configuration Reference](configuration.md)):

```yaml
purple_team:
  enabled: true
  retention_days: 30
  correlation_grace_seconds: 120
  clock_skew_seconds: 60
  max_events_per_assessment: 5000
  webhook_max_body_bytes: 262144
  webhook_rate_limit_per_minute: 120
```

| Setting | Default | Meaning |
| --- | --- | --- |
| `enabled` | `false` | Global kill switch for source management, webhook ingestion, and graph/report telemetry enrichment. |
| `retention_days` | `30` | Normalized alert event retention, 1–365 days. Cleanup runs at startup and during ingestion. |
| `correlation_grace_seconds` | `120` | Wait after an execution finishes before a covered observation can become `missed`, 1–3600. |
| `clock_skew_seconds` | `60` | Allowed clock skew between action timestamps and alert `fired_at` during correlation, 1–3600. |
| `max_events_per_assessment` | `5000` | Stored alert event cap per assessment; excess new events return HTTP 429. |
| `webhook_max_body_bytes` | `262144` | Maximum inbound webhook body size, 1 KiB–2 MiB. |
| `webhook_rate_limit_per_minute` | `120` | Webhook rate limit per source (and IP-based request limiting), 1–10000. |

Restart CyberStrikeAI after changing `config.yaml` if your deployment does not hot-apply configuration. When disabled, `GET /api/deep-assessments/:id/telemetry` returns `"enabled": false`, the webhook route returns 404, and source mutations return 403.

Prerequisites for using the feature:

- A Deep Assessment with at least one executed intent/receipt that you want to evaluate.
- An existing CyberStrikeAI RBAC account with `assessments:read` to view telemetry and `assessments:write` to manage sources, add observations, or link alerts.
- Network reachability from the SIEM/EDR/WAF (or a test client) to the CyberStrikeAI server for the inbound webhook endpoint.
- Explicit decisions about what each source claims to cover. This is required for meaningful `missed` results.

## 3. Quick Start in the Workbench

1. Open the target Deep Assessment in **Deep assessments**.
2. Open the **Control efficacy** tab. If the kill switch is off, the tab shows a disabled explanation and no source-management actions.
3. Click **Add source**:
   - **Name**: a recognizable label, for example `Production WAF`.
   - **Source kind**: `SIEM`, `EDR`, or `WAF`.
   - **Coverage**: choose **All assessment assets** or **Specific assets** and enter asset IDs (comma- or newline-separated).
4. Click **Create source**. Copy the credentials from the **One-time webhook credentials** dialog:
   - **Bearer token**
   - **Signing secret**
   - **Webhook path**, for example `/api/webhooks/deep-assessments/tsrc:...`
5. Configure your security tool or forwarding rule to `POST` JSON alerts to `https://<your-csai-host><webhook-path>` using the headers in [Section 5](#5-send-alerts-to-the-webhook).
6. Run or continue the assessment. Check the **Control efficacy** tab for:
   - **Telemetry summary** counts and status distribution.
   - **ATT&CK coverage** rows with technique, tactics, status, observation count, dwell delta, disposition, and breakdown.
   - **Alert events** and the unmatched inbox.
   - **Technique observations** for the receipts in the assessment.
7. Review the **Exploration graph** with the **Control overlay** enabled and open the assessment report for the generated control-efficacy section.

Source management controls require `assessments:write`; archived assessments are read-only for telemetry changes.

## 4. Sources, Credentials, and Coverage

### Source kinds and adapters

The first release provides the **Generic webhook** adapter (`adapter: "generic"`). Source kind is one of:

- `siem` — alert or correlation platform events.
- `edr` — endpoint detection/response events.
- `waf` — web application firewall events.

The source kind is classification shown in the UI and available in event summaries; it does not automatically limit which observations are considered covered. Coverage is controlled by the source's explicit coverage declaration.

### One-time credentials and rotation

Creating or rotating a source returns the token and signing secret **once** with `Cache-Control: no-store`. The server stores only a SHA-256 token hash and an encrypted signing secret. Listing sources and reading the summary never return either credential.

- **Rotate credentials**: generates a new token and signing secret; old credentials stop working immediately.
- **Disable**: stops webhook authentication and excludes the source from coverage/status evaluation; stored events remain.
- **Delete**: removes the source, its stored events, and links created from those events; its webhook credentials stop working immediately.
- **Local test**: validates a sample alert envelope against the source without making an outbound request or storing an event.

If a token may have leaked, rotate the source immediately and update the SIEM/EDR/WAF configuration.

### Explicit coverage is mandatory for `missed`

No enabled source with explicit coverage means `not_monitored`, not `missed`. Coverage is configured when creating or updating a source:

```json
{"mode": "all"}
```

or:

```json
{"mode": "assets", "asset_ids": ["asset-uuid-1", "asset-uuid-2"]}
```

For `assets` mode, coverage matches the **intent step's anchored `asset_ids`**. If a step has no anchored assets or none intersect the source coverage list, observations on that step are not covered by that source. `all` covers every step in the assessment.

> Only declare coverage for actions the control is actually expected to observe. For example, declaring `mode: "all"` for a WAF means the WAF is considered an expected source for every technique action in that assessment, including host or network actions it may not see. Use specific asset coverage or separate sources when that is not true.

If you omit `coverage` through the API, it defaults to an empty `{"mode":"assets","asset_ids":[]}` declaration — intentionally not `all`.

### Optional rule-to-technique mapping

Providers often do not include MITRE ATT&CK IDs. Add an optional `mapping` to a source on create or update:

```json
{
  "rule_techniques": {
    "waf-942100": ["T1190"],
    "Port scan detected": ["T1046"]
  },
  "default_techniques": ["T1046"]
}
```

The mapping applies only when the incoming event has no `techniques` list. The resolver checks the rule ID, then the rule name, then `default_techniques`. All referenced technique IDs must exist in the embedded MITRE ATT&CK Enterprise catalog (706 techniques at the time of writing).

## 5. Send Alerts to the Webhook

### Endpoint and authentication

```text
POST https://<your-csai-host>/api/webhooks/deep-assessments/:sourceId
```

Required authentication header (one of):

```http
Authorization: Bearer <token>
```

or:

```http
X-CSAI-Webhook-Token: <token>
```

Recommended optional HMAC signature headers:

```http
X-CSAI-Timestamp: <unix-seconds>
X-CSAI-Signature: sha256=<hmac-sha256-hex>
```

When either signature header is present, both are required. The signature is:

```text
HMAC-SHA256(key = signing_secret, message = "<timestamp>.<exact raw request body>")
```

The timestamp must be within 5 minutes of server time to prevent replay. A bearer token is always required; token-only requests are accepted, but HMAC signing is strongly recommended for production integrations. Requests must be `POST`; bodies are capped by `webhook_max_body_bytes`; unknown JSON fields are rejected.

### Normalized alert envelope

```json
{
  "external_id": "alert-42",
  "status": "fired",
  "disposition": "blocked",
  "severity": "high",
  "rule": {"id": "waf-942100", "name": "SQL injection"},
  "techniques": ["T1190"],
  "observables": {
    "asset_id": "asset-uuid-1",
    "host": "app.example.test",
    "ip": "10.0.0.5",
    "url": "https://app.example.test/login",
    "path": "/login",
    "user": "alice",
    "process": "sqlmap"
  },
  "message": "Request blocked by WAF",
  "fired_at": "2026-12-20T10:00:00Z"
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `status` | Yes | `fired`, `resolved`, or `suppressed`. `fired` and `resolved` both count as a fired alert for status; `suppressed` marks a suppressed-only observation. |
| `external_id` | Recommended | Provider alert ID. Repeat updates deduplicate on `(source, external_id)`; updates preserve previously stored fields that are omitted. Without `external_id`, the raw body SHA-256 is the dedupe key. |
| `disposition` | No | `blocked`, `detected`, `allowed`, or `unknown` (default). Reported by the provider; CyberStrikeAI does not infer it. |
| `severity` | No | Short label such as `high` (maximum 32 characters). |
| `rule` | No | `{ "id", "name" }`, both up to 240 characters. Used for display and source mapping. |
| `techniques` | No | Validated MITRE ATT&CK Enterprise IDs (up to 32). Unknown or malformed IDs are rejected with HTTP 400. |
| `observables` | No | `asset_id`, `host`, `ip`, `url`, `path`, `user`, `process`. Asset/host/IP/URL values are used for target matching when present. |
| `message` | No | Human-readable detail, maximum 4000 characters after control-character sanitization. Known assessment credentials are redacted before storage. |
| `fired_at` | No | RFC 3339 timestamp. If omitted, server receive time is used. Must not be before 2000-01-01 or more than 24 hours in the future. |

Repeat `resolved` or `suppressed` events should use the same `external_id` with the new `status`; omitted metadata and the original `fired_at` are retained.

### HMAC example (curl)

```bash
BASE="https://127.0.0.1:8080"
PATH="/api/webhooks/deep-assessments/tsrc:your-source-id"
TOKEN="your-bearer-token"
SECRET="your-signing-secret"
BODY='{"external_id":"alert-101","status":"fired","disposition":"blocked","rule":{"id":"waf-942100","name":"SQL injection"},"techniques":["T1190"],"message":"Blocked by lab WAF"}'
TS=$(date +%s)
SIG=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | awk '{print $NF}')
curl -sS -X POST "$BASE$PATH" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-CSAI-Timestamp: $TS" \
  -H "X-CSAI-Signature: sha256=$SIG" \
  --data-raw "$BODY"
```

Successful ingestion returns HTTP 200 with the event ID, status, and number of matched observation links:

```json
{"accepted":true,"event_id":"tevt:...","status":"fired","linked":1}
```

If `linked` is `0`, the event is stored in the unmatched inbox; see [Section 7](#7-review-results-and-manage-links).

## 6. How Techniques, Status, and Dwell Time Are Derived

### Deterministic technique observations

When an assessment call completes (or is reconciled), the server records validated technique observations from explicit high-confidence rules:

| Rule | Techniques |
| --- | --- |
| `nmap`, `masscan`, `rustscan`, `naabu`, `zmap`, `unicornscan` | `T1046` Network Service Discovery |
| `nuclei`, `nikto`, `wpscan`, `openvas`, `nessus`, `acunetix` | `T1595.002` Vulnerability Scanning |
| `ffuf`, `gobuster`, `feroxbuster`, `dirsearch`, `dirb`, `wfuzz` | `T1595.003` Wordlist Scanning |
| `sqlmap` | `T1190` Exploit Public-Facing Application |
| `hydra`, `medusa`, `patator`, `kerbrute` | `T1110` Brute Force |
| `mimikatz`, `secretsdump`, `lsassy`, `pypykatz`, `procdump` | `T1003` OS Credential Dumping |
| `evil-winrm`, `psexec`, `smbexec`, `wmiexec`, `xfreerdp`, `sshpass` | `T1021` Remote Services |
| Shell tools running `whoami` / `id` | `T1033` System Owner/User Discovery |
| Shell tools running `uname`, `systeminfo`, `hostname`, `lsb_release` | `T1082` System Information Discovery |
| Shell tools reading `/etc/passwd` or `/etc/shadow` | `T1003.008` `/etc/passwd` and `/etc/shadow` |
| Shell tools running `net user` / `net localgroup` / `net group` / `whoami /groups` | `T1069` Permission Groups Discovery |

Generic HTTP requests are not guessed as ATT&CK techniques. You can add a manual observation with **Add observation** (requires `assessments:write`) using a valid technique ID and an existing Step ID and call/receipt ID. Manual observations are stored with provenance `manual`.

### Alert status values

| Status | Meaning |
| --- | --- |
| `fired` | At least one linked `fired`/`resolved` alert exists from an enabled source. |
| `suppressed` | Only linked `suppressed` alerts exist and no `fired`/`resolved` alert is linked. |
| `not_monitored` | No enabled source explicitly covers the observation's step assets. |
| `pending` | A covering enabled source exists, no alert is linked yet, and the execution window is still open or the grace period has not elapsed. |
| `missed` | A covering enabled source exists and the execution finished beyond the grace period with no linked fired alert. |
| `partial` | Aggregate edge/coverage state when techniques have mixed statuses. |

An edge/coverage row can be `partial` when it contains both fired and missed techniques. A late alert linked after a `missed` evaluation upgrades the derived status to `fired` automatically because status is derived from stored links and timestamps. Status is never stored as a permanent model verdict.

`disposition` is aggregated across linked firing alerts with `blocked` over `detected` over `allowed` over `unknown`.

### Dwell-time delta

For the earliest linked `fired`/`resolved` alert:

```text
dwell_delta_ms = first_correlated_alert.fired_at - technique_observation.started_at
```

The result is shown in milliseconds, seconds, or minutes/seconds. Negative values are possible when a provider clock reports a time slightly before the action start within the configured skew tolerance; treat them as early alerts rather than proof of prevention. The execution timestamp comes from the assessment call start time (or the receipt/manual observation start).

### Correlation rules and ambiguity

For an incoming alert, auto-correlation considers observations that:

1. Belong to the assessment and match the event's `techniques` list, if provided.
2. Fall inside the execution window: action start minus `clock_skew_seconds` through action finish plus `correlation_grace_seconds` plus `clock_skew_seconds`. Still-running/uncertain calls use server time for the open upper bound.
3. Match the event's target observables when `asset_id`, `host`, `ip`, or `url` is provided. Matching checks the step's anchored assets (asset ID, host/domain, IP; URL host is parsed). If none of those target fields is provided, time and technique matching still apply.
4. Resolve to exactly **one** execution edge (`step_id` + `call_id`). If candidates span multiple calls/edges, the event stays unmatched for manual review.

Auto-linking never guesses a single edge across ambiguous candidates. Alerts in a different time window or with non-matching target observables also remain unmatched.

## 7. Review Results and Manage Links

### Control efficacy tab

- **Telemetry summary**: configured sources, enabled count, events, unmatched alerts, observations, links, average dwell delta, and status distribution.
- **Telemetry sources**: add, enable/disable, rotate credentials, delete, or run a local validation test.
- **ATT&CK coverage**: per-technique rows with tactics, aggregate status, observation count, minimum dwell delta, disposition, and status breakdown.
- **Alert events**: defaults to **Unmatched only**; switch it off to view all stored events, and filter by event status or source. Each event shows source/kind, external ID, rule ID/name, techniques, status, disposition, fired time, redacted message, and links.
- **Technique observations**: rule/manual observations with step, call/receipt ID, provenance, status, dwell delta, covering sources, and linked alerts. Use **Add observation** to manually tag a receipt.

### Manual link and unlink

1. Find the alert in **Alert events** (with **Unmatched only** enabled by default).
2. Click **Link**.
3. Choose:
   - **Existing observation** and select an observation, or
   - **New observation** and enter the **Step ID**, **Call ID** (receipt ID), and valid **Technique ID** (for example `T1046`). This creates a manual observation and links the event to it in one step.
4. Click **Link alert**. The event leaves the unmatched inbox and is available in the observations list.
5. To correct a link, click **Unlink** on the alert or observation row.

Step IDs are shown in the **Intents** tab and in receipt rows; call/receipt IDs are shown in the **Execution receipts** tab. All manual links and unlinks are audited with the acting user.

### Exploration graph overlay

1. Open **Exploration graph**.
2. Select **Main path** or **Execution records** in **Graph view**. The default **Relationship diagram** view renders the DAG reader without edge overlay styling; node details still show telemetry where applicable.
3. Ensure **Control overlay** is on. The legend shows edge colors and line styles for `Fired`, `Missed`, `Pending`, `Suppressed`, `Partial`, and `Not monitored`.
4. Select a receipt or step node. The node detail panel includes a **Control efficacy** section with aggregate status, dwell delta, technique chips, observations, and linked alerts with `Auto-matched` or `Manual link` labels.
5. Direct execution edges (`step --executes--> receipt`) carry the actual technique observations. Evidence and planning edges show rolled-up telemetry marked as rolled up; archive/paged projections merge techniques, statuses, dwell deltas, sources, and alert counts deterministically.
6. Export PNG or SVG with the overlay enabled to include telemetry labels and dashed styling in the image.

### Assessment report

Download the Markdown report from the **Report** tab. When the feature is enabled and data exists, the report includes a **Control efficacy and ATT&CK telemetry** section with:

- the explicit-coverage caveat,
- status counts (`not_monitored`, `pending`, `fired`, `missed`, `suppressed`, `partial`),
- per-technique rows with ID, title, tactics, status, observation count, dwell delta, and disposition,
- unmatched alert count.

The report is generated in the task output language (or the requested `lang` parameter) and is omitted when the feature is disabled or there is nothing to report.

## 8. API Summary

All management endpoints require an authenticated session with `assessments:read` (GET) or `assessments:write` (mutations) and access to the assessment resource. See [API Reference](api-reference.md) and the in-app OpenAPI spec (`GET /api/openapi/spec`) for schemas.

| Endpoint | Purpose |
| --- | --- |
| `GET /api/deep-assessments/:id/telemetry` | Feature status, sources, counts, status distribution, coverage rows. |
| `GET /api/deep-assessments/:id/telemetry/sources` | List sources without secrets. |
| `POST /api/deep-assessments/:id/telemetry/sources` | Create a source; returns one-time `token`, `signing_secret`, `webhook_path`. |
| `PUT /api/deep-assessments/:id/telemetry/sources/:sourceId` | Update name/kind/adapter/enabled/coverage/mapping. |
| `DELETE /api/deep-assessments/:id/telemetry/sources/:sourceId` | Delete source, its events, and its links. |
| `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/rotate` | Rotate credentials; returns new secrets once. |
| `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/test` | Validate a local sample without ingesting or outbound calls. |
| `GET /api/deep-assessments/:id/telemetry/events` | Alert list; filters `unmatched`, `status`, `source_id`, `technique`, `offset`, `limit`. |
| `GET /api/deep-assessments/:id/telemetry/observations` | Observation list; `POST` adds a manual observation with `step_id`, `call_id`, `technique_id`. |
| `POST /api/deep-assessments/:id/telemetry/events/:eventId/link` | Link event to `observation_id` or `{step_id, call_id, technique_id}`. |
| `DELETE /api/deep-assessments/:id/telemetry/links/:linkId` | Remove a correlation link. |
| `GET /api/deep-assessments/:id/telemetry/coverage` | Coverage matrix, status counts, dwell average, unmatched count. |
| `POST /api/webhooks/deep-assessments/:sourceId` | Public inbound webhook; bearer token plus optional HMAC headers. |

Create-source example (management API):

```bash
curl -sS -X POST "$BASE/api/deep-assessments/$ASSESSMENT_ID/telemetry/sources" \
  -H "Authorization: Bearer $CSAI_SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production WAF",
    "kind": "waf",
    "adapter": "generic",
    "enabled": true,
    "coverage": {"mode": "all"}
  }'
```

The response includes the source object and the one-time `token`, `signing_secret`, and `webhook_path`.

## 9. Security, Privacy, and Data Handling

- **No raw alert payloads are stored.** Only normalized fields (rule, techniques, observables, redacted message, status, disposition, times) plus a SHA-256 digest and byte count are retained. Raw bodies are not written to ordinary logs.
- **Secrets**: bearer tokens are stored as SHA-256 hashes; signing secrets are encrypted with the deployment's credential-encryption key. Credential responses set `Cache-Control: no-store`. Listing sources never returns secrets.
- **Secret redaction**: known assessment credentials are scrubbed from stored message, rule, external ID, and observable text fields before persistence.
- **Inbound endpoint**: token verification and per-source rate limiting happen before body allocation. Body size is capped. HMAC timestamps have a 5-minute replay window. The endpoint participates in maintenance gating and validates strict JSON.
- **RBAC and CSRF**: management endpoints use existing assessment permissions and resource scope. Cookie-authenticated mutations enforce same-origin checks. Archived assessments cannot mutate telemetry sources, observations, or links.
- **Prompt-injection boundary**: alert fields are untrusted data and are not fed to the planning loop. The model cannot assert alert status or alter correlations. Telemetry is derived from stored evidence and timestamps.
- **Retention**: normalized events expire by `retention_days`; cleanup runs on startup and during event ingestion. Deleting an assessment cascades sources, events, observations, links, and cold state. Deleting a source cascades its events and links.
- **No external calls**: local source test validation makes no outbound request. The extension does not send alerts to external systems or perform containment.

## 10. Troubleshooting

| Symptom | Likely Cause and Fix |
| --- | --- |
| Tab shows “Telemetry correlation is disabled” | `purple_team.enabled` is false. Enable it in `config.yaml` and restart/apply. |
| Webhook returns 404 | Feature is disabled (endpoint intentionally hidden). Enable `purple_team.enabled`. |
| Webhook returns 401 | Missing/wrong bearer token; source disabled or deleted; wrong HMAC signature; missing timestamp when using signature; timestamp older/newer than 5 minutes. |
| Webhook returns 400 | Invalid JSON, unknown JSON field, invalid `status`/`disposition`/`fired_at`, or an unknown ATT&CK technique ID. Check the error body and the source's `last_error` in the sources table. |
| Webhook returns 403 | Management call with missing `assessments:write` (or feature disabled for management endpoints). |
| Webhook returns 409 | Assessment is archived. Restore it before ingesting/managing telemetry. |
| Webhook returns 413 | Body exceeds `webhook_max_body_bytes` (raise within 1 KiB–2 MiB or reduce payload). |
| Webhook returns 429 | Per-source/per-IP rate limit or `max_events_per_assessment` reached. Reduce event volume or raise the configured limit. |
| Event accepted with `linked: 0` | Name ambiguity, timing outside window/grace/skew, target observables not matching anchored step assets, or technique mismatch. Use **Link** manually or adjust timing/observables/coverage. |
| Technique observations list is empty | The assessment has no completed/reconciled receipts matching a built-in rule. Add a manual observation to the receipt. |
| Coverage row shows `not_monitored` | No enabled source has explicit coverage matching the step's anchored assets. Edit coverage or create a source. |
| Coverage row shows `pending` | The call is still running/uncertain, or `correlation_grace_seconds` has not elapsed. Wait or lower the grace setting for a lab. |
| Coverage row shows `missed` | Explicit coverage was declared and the window closed with no linked fired alert. Confirm coverage is actually expected for this control/action, or link a late alert. |
| Graph has no overlay or legend | Feature disabled, no edge telemetry exists, or you are in the **Relationship diagram** view. Switch to **Main path** or **Execution records** and enable **Control overlay**. |
| Report has no telemetry section | Feature disabled, or there are no coverage rows and no unmatched alerts. |

## 11. Related Documentation

- [Specification and design](purple-team-control-efficacy.md)
- [Hands-on walkthrough](purple-team-control-efficacy-walkthrough.md)
- [Configuration reference](configuration.md)
- [API reference](api-reference.md)
- [Deep Assessments user guide](deep-assessments.md)
