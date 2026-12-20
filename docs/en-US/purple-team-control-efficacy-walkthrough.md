# Purple-Team Control Efficacy Walkthrough

[Chinese](../zh-CN/purple-team-control-efficacy-walkthrough.md) | [User Guide](purple-team-control-efficacy-guide.md) | [Specification](purple-team-control-efficacy.md) | [Documentation home](../README.md)

This walkthrough takes you from an enabled feature to a fired alert, a missing alert, graph overlay, and report. It uses the built-in generic webhook adapter and `curl`, so no external SIEM, EDR, or WAF is required.

The example scenario: run a short Deep Assessment that performs service discovery, then verify whether a WAF detects the activity, inspect the `T1046` coverage edge, and finally simulate a missed detection.

> Time required: about 10–15 minutes, depending on your model channel and tools. Use only systems you own or have written authorization to test.

## 1. Prepare the Lab

You need:

- A running CyberStrikeAI server (HTTPS on `https://127.0.0.1:8080` by default, or HTTP if started with `bash run.sh --http`).
- An RBAC account with `assessments:read`, `assessments:write`, and `agent:execute` (the default `admin` bootstrap account works).
- A configured model channel and a Deep Assessment tool profile that can run `nmap` (or another tool covered by the technique rules).
- `curl` and `openssl` on the machine where you will send the test webhooks.

Set shell variables for the rest of the walkthrough. Replace the base URL if your server uses a different host/port or plain HTTP:

```bash
export CSAI_BASE="https://127.0.0.1:8080"
# For a local HTTP server started with `bash run.sh --http`, use:
# export CSAI_BASE="http://127.0.0.1:8080"
```

If you use a self-signed HTTPS certificate, add `-k` to `curl` calls in this walkthrough or point `curl` at your trusted CA bundle.

## 2. Enable the Extension

1. Edit `config.yaml` and set:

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

2. Restart CyberStrikeAI (or apply configuration if your deployment reloads it).
3. Sign in to the Web UI and open **Deep assessments**. Open any assessment and verify that the **Control efficacy** tab is available and does not show the disabled banner.

If you want the missed-detection section later to finish quickly, you can set `correlation_grace_seconds: 1` for this lab and restart. The default 120 seconds is fine if you do not mind waiting.

## 3. Create an Assessment with a Receipt

1. Create or choose a project containing your authorized lab target (for example `app.example.test` or a local lab host you control).
2. Create a **Deep assessment** with a short objective, for example:

   > Run service discovery against the lab target with nmap, record the observed services as an observed fact, then stop.

3. Start the assessment and wait until at least one exploration intent has executed and completed.
4. Open the workbench tab **Execution receipts** and find the completed `nmap` receipt. Note:
   - the **Step ID** (intent ID), for example `s1`;
   - the receipt/call ID (shown in the receipt row or detail; this is the `call_id` used by the API and manual linking).

The deterministic rule for `nmap` records a `T1046` (Network Service Discovery) technique observation when the receipt finishes. If your runtime invokes nmap through a generic shell tool without a recognizable rule, use **Control efficacy → Add observation** to add `T1046` for that Step ID and Call ID.

## 4. Add a Webhook Source

1. In the assessment workbench, open **Control efficacy**.
2. In **Telemetry sources**, click **Add source**.
3. Fill in:
   - **Name**: `Lab WAF`
   - **Source kind**: `WAF`
   - **Coverage**: `All assessment assets` for this lab
4. Click **Create source**.
5. The **One-time webhook credentials** dialog appears. Copy all three values into your shell:

```bash
export WEBHOOK_PATH="/api/webhooks/deep-assessments/tsrc:replace-with-your-source-id"
export TOKEN="replace-with-bearer-token"
export SECRET="replace-with-signing-secret"
```

The webhook path returned by the dialog is relative to the server root; prepend `CSAI_BASE` when calling it. These credentials are shown only once. If you lose them, use **Rotate credentials** and copy the new values.

6. Optionally click **Local test** on the source row. The **Local validation result** dialog shows a valid sample envelope without making an outbound request or storing an event.

## 5. Send a Fired Alert

Build the JSON body and sign it. `fired_at` is omitted so the server uses the current receive time; send this promptly after the receipt completes so it falls inside the execution grace window.

```bash
BODY='{
  "external_id": "lab-alert-001",
  "status": "fired",
  "disposition": "blocked",
  "severity": "high",
  "rule": {"id": "lab-waf-1046", "name": "Port scan blocked"},
  "techniques": ["T1046"],
  "message": "Lab WAF blocked the service scan"
}'

TS=$(date +%s)
SIG=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | awk '{print $NF}')

curl -sS -X POST "$CSAI_BASE$WEBHOOK_PATH" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-CSAI-Timestamp: $TS" \
  -H "X-CSAI-Signature: sha256=$SIG" \
  --data-raw "$BODY"
```

Expected response shape:

```json
{"accepted":true,"event_id":"tevt:...","status":"fired","linked":1}
```

`linked: 1` means the event was matched to one execution edge and linked to the `T1046` observation. If you receive `linked: 0`:

- The alert may be outside the call window (for example the assessment call finished too long ago). It is still stored in **Alert events** under **Unmatched only**.
- Link it manually: click **Link** on the alert row, choose **Existing observation** (select the `T1046` rule observation) or **New observation** (enter the Step ID, call ID, and `T1046`), and click **Link alert**.
- For a quick manual check, open **Control efficacy → Add observation** and add `T1046` for the receipt before retrying the webhook with a new `external_id`.

## 6. Inspect the Control Efficacy Tab

Refresh **Control efficacy** and verify:

1. **Telemetry summary** shows `1 / 1` enabled sources, at least one alert event, zero unmatched alerts, and one observation/link.
2. **ATT&CK coverage** contains a `T1046 · Network Service Discovery` row:
   - status `Fired`,
   - observation count `1`,
   - a dwell delta (for example `1.2 s` or `30.0 s` depending on timing),
   - disposition `Blocked`.
3. **Alert events** with **Unmatched only** turned off shows `lab-alert-001` with rule `Port scan blocked`, `T1046`, status `Fired`, disposition `Blocked`, and an `Auto-matched` link (or `Manual link` if you linked it manually).
4. **Technique observations** shows the `T1046` observation with provenance `Rule match`, status `Fired`, covered by `Lab WAF`, and the dwell delta.

If the coverage row shows `Not monitored`, confirm the source coverage is `All assessment assets` (or covers the step's anchored asset IDs) and that the source is enabled. If it shows `Pending`, the call is still running or the correlation grace period has not elapsed. If it shows `Missed`, no linked fired alert arrived before the window closed — link the alert manually or resend with the same `technique`.

## 7. View the Graph Overlay and Report

### Graph

1. Open **Exploration graph**.
2. Switch **Graph view** to **Execution records** (or **Main path**). The default **Relationship diagram** view does not render the edge overlay.
3. Make sure **Control overlay** is switched on. The legend shows statuses including **Fired** and **Missed**.
4. Locate the receipt node for your `nmap` call (search the graph if needed) and click it. The node detail panel shows **Control efficacy**, status tags, the `T1046` technique chip, dwell delta, observations, and the linked alert with **Auto-matched** or **Manual link**.
5. Optional: export **PNG** or **SVG** from the graph toolbar. With the overlay enabled, the export includes the telemetry label and dashed styling for non-fired statuses.

### Report

1. Open the **Report** tab and download/read the Markdown report.
2. Near the end of the report, look for **Control efficacy and ATT&CK telemetry**. It includes the explicit-coverage caveat, status counts, the `T1046` row with status/count/dwell delta/disposition, and the unmatched alert count.

## 8. Simulate a Missed Detection and a Late Alert

To see how gaps and late alerts behave:

1. Ensure the assessment has another completed execution receipt (for example a `sqlmap` run or another `nmap` call) with no matching alert yet. You can also add a manual observation for a second receipt if needed.
2. Wait for `correlation_grace_seconds` to pass after that call finished (if you configured `1` second in Section 2, wait a moment; otherwise wait about 2 minutes).
3. Refresh **Control efficacy**. A covered observation with no alert now shows `Missed` in its row and in the coverage matrix; the status distribution count updates.
4. Now send a late alert for that technique using the same curl pattern with a new `external_id` and the matching `techniques` value (for example `["T1190"]` for a `sqlmap` receipt). Because status is derived from stored links and timestamps, the observation upgrades from `Missed` to `Fired` after correlation (manually link it if it arrives outside the correlation window).

This demonstrates the key reporting rule: **`Missed` is only meaningful when an enabled source explicitly declared coverage for the observation**.

## 9. Rotate or Clean Up

- **Rotate credentials**: In **Telemetry sources**, click **Rotate credentials** and copy the new token and signing secret; the old credentials stop working immediately.
- **Disable a source**: Toggle the source off; its webhook stops accepting events and it no longer contributes coverage/status.
- **Delete a source**: Click **Delete**. The source, its stored events, and links from those events are removed; its credentials stop working immediately.
- **Disable the feature**: Set `purple_team.enabled: false` in `config.yaml` and restart; the graph returns to its unchanged non-telemetry presentation.

## 10. Optional API Equivalent

If you prefer scripting source creation, use the management API with a logged-in session token (`CSAI_SESSION_TOKEN`):

```bash
curl -sS -X POST "$CSAI_BASE/api/deep-assessments/$ASSESSMENT_ID/telemetry/sources" \
  -H "Authorization: Bearer $CSAI_SESSION_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Lab WAF",
    "kind": "waf",
    "adapter": "generic",
    "enabled": true,
    "coverage": {"mode": "all"}
  }'
```

The response contains the same one-time `token`, `signing_secret`, and `webhook_path` shown in the UI dialog. To add a mapping for providers that do not send ATT&CK IDs, include a `mapping` object such as:

```json
"mapping": {
  "rule_techniques": {"lab-waf-1046": ["T1046"]},
  "default_techniques": []
}
```

For the full API list and status codes, see the [User Guide](purple-team-control-efficacy-guide.md#8-api-summary), [API Reference](api-reference.md), and the protected OpenAPI document at `GET /api/openapi/spec`.

## 11. Troubleshooting the Walkthrough

| Observation | Check |
| --- | --- |
| `401` from webhook | Confirm `TOKEN` is the latest bearer token, `SECRET` matches it, timestamp is fresh, and the signed body is the exact same bytes sent with `--data-raw`. |
| `400` from webhook | Check for unknown JSON fields, valid `status`/`disposition`, and a valid technique ID (`T1046`, `T1190`, etc.). The source's `last_error` is shown in the sources table. |
| `linked: 0` with `techniques: ["T1046"]` | Verify a `T1046` observation exists for the receipt, and that the call finished within the grace/skew window. Use manual **Link** if needed. |
| Coverage row is `Not monitored` | Source coverage does not cover the step's anchored assets or the source is disabled. Use **All assessment assets** for the lab or edit coverage. |
| Graph overlay missing | Switch from **Relationship diagram** to **Main path** or **Execution records** and enable **Control overlay**. |
| Report section missing | Enable the feature and ensure there is at least one observation coverage row or unmatched alert. |
