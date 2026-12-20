# Purple-Team Control Efficacy — Implementation Progress

Branch: `feat/purple-team-control-efficacy`
Spec: [`purple-team-control-efficacy.md`](./purple-team-control-efficacy.md)

## Status

- [x] Phase 1 — Config, schema, call timestamps, ATT&CK taxonomy helpers and deterministic technique rules
- [x] Phase 2 — Telemetry store, source management, webhook ingestion, correlation, manual links, audit
- [x] Phase 3 — Graph enrichment, node telemetry, report section, OpenAPI/API docs
- [x] Phase 4 — Frontend Control efficacy tab, graph overlay, localization catalogs, static bundle
- [x] Phase 5 — Go/Node/Playwright tests, locale audit, full verification

## Work log

- Created feature branch and wrote specification.
- Added optional `purple_team` configuration with validation and defaults (`internal/config/purple_team.go`, `config.example.yaml`, `docs/en-US/configuration.md`, `docs/zh-CN/configuration.md`).
- Added schema for call timestamps, telemetry sources, normalized alert events, technique observations, and alert links; populated call start/finish timestamps in `BeginCall`/`finishCall`.
- Added offline ATT&CK lookup and deterministic tool/command rules (`telemetry_attck.go`), telemetry source/event storage, constant-time token/HMAC verification, idempotent ingestion, unique-edge auto-linking, manual observation/link/unlink, and cascade behavior.
- Added derived alert status (`not_monitored`, `pending`, `fired`, `missed`, `suppressed`, `partial`), dwell-time deltas, coverage-aware evaluation, graph direct/rolled-up telemetry enrichment, projection aggregation, node detail telemetry, and kill-switch behavior.
- Added authenticated telemetry management endpoints and public webhook route, audit records, RBAC route mapping for telemetry deletes (requires `assessments:write`), and OpenAPI/API reference docs.
- Added report control-efficacy section with localized labels for all four report locales.
- Core Go tests added for config defaults/validation, technique rules, source credentials/HMAC/replay, correlation statuses, dwell/skew, dedupe, mapping, suppressed alerts, limits, ambiguous alerts, manual linking, late alerts, graph overlay, disabled kill switch, cascades, and handler/API/RBAC/report/webhook paths.
- Frontend Control efficacy tab, one-time credential modal, ATT&CK coverage table, unmatched/linked alert inbox with manual link/unlink, observation table, graph control overlay/legend/node telemetry detail, export labels, four-locale catalogs, Playwright and Node regression tests.
- Independent backend review findings fixed: webhook validation errors now map to 400 and per-source rate limiting/authentication happens before body allocation; test endpoint is assessment-scoped; partial resolution updates preserve metadata; running-call manual observations do not freeze their window; execution edges never borrow sibling-call telemetry; clock-skew upper bound is symmetric; free-text observables/rule fields are secret-redacted; retention cleanup runs on startup/ingestion; edge source/count aggregation is corrected; reconciled calls are indexed; auto-link loading is batched; archived assessments reject source/link mutations; credential responses set `Cache-Control: no-store`; schema requires explicit coverage; rotate/unlink/test mutations enforce origin checks.
- Verification passed: full `go test ./...`, `go vet ./...`, frontend build (`web/static/app`), Node tests (32/32), `npm run audit:i18n` (all zeros), Playwright focused regression suites (316 + 15 tests, including the new purple-team telemetry spec), and `git diff --check`.
- Added task-oriented documentation: [User Guide](./purple-team-control-efficacy-guide.md), [Walkthrough](./purple-team-control-efficacy-walkthrough.md), Chinese translations, and links from the root README and documentation indexes.
