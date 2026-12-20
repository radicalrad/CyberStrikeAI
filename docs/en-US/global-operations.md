# Global Research, Evidence Diagnostics, Backup & Migration, and Task Containers

[Chinese](../zh-CN/global-operations.md)

This document describes CyberStrikeAI's capabilities for global research, raw HTTP evidence and the repeater, model diagnostics, HITL script snapshots, instance backup and restore, and optional task containers. All capabilities build on Go + Pi 1.10.0, Semi Design, project RBAC, HITL, execution receipts, and deep assessment acceptance mechanisms.

## Features and Entry Points

| Feature | User entry point | Global integration |
| --- | --- | --- |
| Web page body reading | System Settings → Global Capabilities → Web page reading | `web_fetch`, shared by normal conversations, role Agents, Pi multi-agent, batch tasks, and deep assessments |
| HTTP evidence and request replay | Conversation header "Evidence"; Deep assessments → Evidence → "Raw HTTP Evidence"; Vulnerability details → Raw HTTP Evidence; MCP → Evidence & Diagnostics | `http_request`, `http-framework-test`, `read_http_evidence`, and `bind_http_evidence` write to unified storage and connect vulnerability retesting and report export |
| Model diagnostics | Enabled under Global Capabilities; select Model Diagnostics in Evidence & Diagnostics | Pi native provider callbacks (retaining `*_tokens` metric fields); Go OpenAI/Claude and TypeSafe HTTP transport |
| Backup & Migration | System Settings → Backup & Migration | Same-disk `.backups` export and automatic cleanup, upload validation; run `-restore-backup` after stopping the service to restore |
| Approval script snapshots | Global Capabilities → Review script snapshots during HITL approval | Normal conversations and all Pi modes share HITL snapshots and execution-copy binding; expired temporary scripts are cleaned up automatically |
| Task containers | Global Capabilities → Task container | Shared ShellSession, Pi native tool operations (including read-only `skills/` access), restricted host `native-grep`, and command-level cancellation without destroying the container |

The new switches are disabled by default, avoiding automatic recording of sensitive body content or changes to the existing task execution environment during upgrades. See the `operations` section of `config.example.yaml` for sample configuration. Saving immediately updates tool registration and service configuration; HTTP requests already in progress may still complete.

## Pi Native First

This documentation is verified against the exported APIs of the project-pinned and installed `@earendil-works/pi-coding-agent` / `pi-ai` **1.10.0**; behavior from other versions is not assumed.

- File reading, writing, editing, directory listing, file search, and Shell use `createReadTool`, `createWriteTool`, `createEditTool`, `createLsTool`, `createFindTool`, `createGrepTool`, and `createBashTool`. CSAI tool names are retained, reusing Pi's schema, edit logic, image handling, truncation, and result format.
- operations are delegated to the host; the host continues to enforce permissions, scope, cancellation, container, and IO checks. SDK default tools are prevented from bypassing host boundaries.
- The `native_grant → native_operation → native_result` bridge wraps multiple low-level IO operations in **one approval and a single final receipt**, preventing deep assessment resume from receiving intermediate stat/read results. Repeating an operation ID does not repeat side effects, and reusing an ID with different arguments is rejected.
- Pi native grep always calls local ripgrep as its search backend; no remote-process operations interface is provided. Native `createGrepTool` runs in a managed Node process through `native-grep.ts`, integrated into ShellSession / containers; the Docker image includes ripgrep. The old Go branch exists only for compatibility with old workers and is not the default implementation for new Pi sessions.
- Model diagnostics use `onPayload`, `onResponse`, `provider_stream_event`, and session-end events. Existing caller callbacks are preserved, without rewriting Pi's retry, model-switching, session, compaction, or scheduling loops.
- Pi records the actual provider payload, response status, **parsed but pre-normalization provider events**, and a clearly marked final session result (including failure reasons). It is not byte-for-byte SSE; both the page and the data source clearly distinguish this. The Go model HTTP transport retains a bounded raw response.
- Pi currently has no built-in WebFetch, HTTP evidence database, or backup and restore for the entire CSAI instance; these are registered as host services and enter Pi's tool pipeline.

Key files:

- `runtime/pi/src/native-tools.ts`, `runtime/pi/src/native-grep.ts`, `runtime/pi/src/diagnostics.ts`, `runtime/pi/src/worker.ts`
- `internal/agentruntime/native.go`, `pool.go`, `types.go`
- `internal/multiagent/pi_native_io.go`, `pi_local_tools.go`

## Research, HTTP Evidence, and Permissions

`internal/webresearch` accepts only HTTP(S), and web page reading blocks loopback, link-local, and private-network targets. The HTTP request tool can be explicitly allowed by a global administrator to access RFC1918/ULA private networks, but loopback and link-local remain blocked. DNS is revalidated on every redirect; connections are pinned to the validated IP, and HTTP/HTTPS proxies connect to the pinned address through CONNECT while preserving the target Host / TLS SNI. There is no direct-connection fallback after a proxy failure. Web page reading reuses the dedicated search egress; target HTTP tools reuse the global test proxy settings and honor the deep assessment's dynamic egress override. The proxy pool selects only one node per request; a connection failure enters cooldown, and the request is not resent within the same invocation. Manual replay uses the current global test proxy settings.

Web page reading allows up to five redirects, extracts the body, and strips scripts, styles, and similar content. The HTTP request tool sends once, without automatic retry or automatic redirect following; the repeater sends only after the user clicks "Send Once".

`internal/evidence` uses the deployment environment's existing credential-encryption key to store bounded body content with AES-GCM and also stores SHA-256 hashes. Common authentication headers (Authorization/Cookie/Token, etc.) are not written to disk; model-configuration keys and custom authentication header values are redacted at capture. Business-specific custom fields cannot be reliably identified by name alone, so body content is still encrypted and access-controlled as sensitive data. Redaction and retention for the new tables do not replace existing log governance for conversations and tool receipts; those records remain governed by the original project permissions and retention policies. Diagnostic bodies can still contain business context, so enabling this is an explicit action, and model records are readable only by users who have both global `config:read` and global `monitor:read`. HTTP record queries check `monitor:read` and conversation/project ownership; permission filtering is performed before pagination. Tool reads also check Agent and conversation permissions. Export is a redacted view and does not restore removed authentication information.

Evidence binding accepts only non-archived vulnerabilities in the same project or conversation, labeled respectively as baseline / proof / verification / supporting. Bound evidence is not automatically purged; deleting a conversation or project cleans up its records, and deleting a vulnerability removes the foreign-key binding. Retention defaults to seven days, and cleanup runs at startup and during active record writes.

**Recording coverage boundaries and source metadata**: This iteration uniformly covers the built-in `http_request` (direct capture `direct_http`), the existing primary tool `http-framework-test` (parsed output bridge `tool_stdout_bridge`), and `web_fetch` (public web content fetch `web_fetch`), and exposes the RBAC-checked `POST /api/evidence/import` (external import `external_import`), allowing browser extensions and Burp Suite plugins to write manually selected requests/responses directly into the same `operation_evidence` evidence store. Every record retains `provenance` (capture method, import source, client/server truncation markers, redaction transformation markers, and notes), making it easy to distinguish direct packets from parsed/imported evidence. NIC-level automatic capture using a MITM CA or arbitrary external binary scanners is still not implemented.

## Unified Target Scope Guard Across All Entry Points

Project `scope_json` target boundaries are uniformly enforced by `internal/project.TargetScopeGuard` across all major execution entry points, covering normal conversations, Pi multi-agent, workflows, batch tasks, robots, deep assessments, direct MCP, external MCP, Pi local `execute` Shell, and the manual HTTP repeater (`POST /api/evidence/request`):

- **Default enforced blacklist (`exclude` / `deny`)**: Once a project configures excluded domains, wildcards, IPs, CIDRs, or `deny` constraints, any call matching an excluded target is blocked before execution.
- **Optional strict allowlist mode (`strict_targets: true`)**: Can be enabled on the project settings page; once enabled with `targets` configured, tool calls targeting hosts or IPs outside `targets` are blocked by the program, except for internal read-only record tools and public lookups (`web_search` / `web_fetch` still honor `exclude`).
- Deep assessment task-level exclusions (`Objective` / `Scope` / task `deny` constraints) share the same matching engine as the project-level scope guard.
- Boundary note: an argument-layer scope guard cannot replace network-layer isolation; it cannot intercept hardcoded addresses inside scripts, the real IP after DNS resolution, or server-side 302 redirects.

## Runtime Rate Governance, Capability Health Checks, and Unified Review

- **Go host runtime pacing limiter (`NoiseGovernor`)**: `internal/project/noise_governor.go` shares per-target-host token-bucket RPS and in-flight concurrency caps across all `http_request` calls and manual replay requests bound to a project or deep assessment (`quiet` 2 RPS/1 concurrent, `balanced` 5 RPS/2 concurrent, `aggressive` 20 RPS/5 concurrent), and on `429`/`503` responses automatically parses `Retry-After` (or falls back to exponential backoff) to set a cross-session shared cooldown window.
- **Cross-entry capability and boundary health check (`GET /api/config/operations/health`)**: In System Settings → Global Capabilities, one click checks the current global switches, backup encryption and `secret.key` posture, Docker sandbox availability, live limiter status, and the actual control coverage matrix for every execution entry point on the platform (chat, multi-agent, deep assessment, workflow, batch, robots, built-in/external MCP, repeater, and plugin import).
- **Unified conversation review timeline (`GET /api/evidence/review`)**: In the conversation "Evidence" view, switch to "Conversation timeline" to aggregate and display, according to RBAC permissions, a single conversation's tool executions, HITL approvals, raw HTTP evidence, and vulnerability findings, and to summarize whether any running tasks or pending approvals remain.
- **Global project encrypted credential store (`/api/projects/:id/credentials` + the `project_credentials` tool)**: Extends encrypted credentials from deep assessments to all project entry points, with AES-256-GCM encryption at rest, a purpose allowlist (`allowed_purposes`), expiration (`expires_at`), target-scope validation (`target_scope`), and one-click revocation (`revoke`); lists and audit records never echo plaintext.
- **External MCP tool-change trust management (`/api/external-mcp/:name/trust` and `approve`)**: Generates a canonical SHA-256 baseline for external MCP tool descriptions and schemas, detects added, removed, or description/schema-tampering drift, and raises alerts in the global health check; the baseline is updated only after an operator explicitly reviews and approves it.

## Deep Assessment Adaptation

New tools enter normal conversations, roles, primary/sub-agents, batch tasks, and deep assessments through the same MCP catalog; no second Agent engine is created.

- `web_search` and `web_fetch` do not automatically add public reference material to the target asset graph.
- Receipts for search, public web page reading, and reading/binding existing evidence cannot serve as real target testing evidence for a new vulnerability.
- Public web page snapshots can only be linked to vulnerabilities in the supporting role.
- Final results from Pi native tools still go through the existing BeforeTool / AfterTool and conversation receipt mechanisms.
- The deep assessment evidence page, vulnerability retesting, and report export all display redacted raw HTTP evidence subject to `monitor:read` and project/conversation ownership.

## Approval Snapshots

Script review is added only when HITL approval is already required, and does not override existing allowlists or user approval policies.

For statically identifiable entry scripts, the path, content, size, and SHA-256 are displayed. Dynamic expansion, compound commands, inline interpreter/module execution, unreadable files, or oversized content fall back to human review; content exceeding the automated reviewer's full-input range also falls back to human review. After approval, it checks whether the original script changed, then executes the reviewed copy in the same directory as the original file, preserving basic same-directory import behavior. Changing arguments requires re-approval.

Snapshots cover the **entry script**, not recursive dependency analysis. The script's `__file__` points to the copy. The reviewed copy is saved in the working directory and is managed with workspace archiving/cleanup.

## Task Containers

Containers are aligned with the conversation workspace; commands enter Docker through the existing ShellSession, and native file tools access the same mounted directory through restricted host operations. They use a non-root user, a read-only root filesystem, a dedicated tmpfs, drop ALL capabilities, no-new-privileges, and memory/CPU/PID limits. File operations use `os.Root` to block out-of-bounds symbolic links.

The default network, `none`, disables networking; `bridge` gives the container direct network access, and custom networks must be preconfigured by an administrator. The ARTEX TUN/gVisor full-protocol transparent gateway is not currently implemented, so it must not be claimed that an enforced proxy egress exists after configuring bridge. Existing dedicated proxy configuration for `http-framework-test` is explicitly passed to container tools. **Network isolation boundary**: Even with task containers enabled and `network: none`, the Go host's built-in network tools (`http_request`, `web_fetch`, `web_search`), standalone external MCP services, and the restricted host `pi_native_grep` still run as host processes and are not isolated by the container network namespace.

A single command timeout or cancellation terminates only the corresponding execution process inside the container (retaining the current conversation container and `/tmp`); when the task ends or is cancelled as a whole, the managed container is deleted. At startup, within the database instance lock, the server reconciles and cleans up containers left over from this installation (when Docker is offline, it only logs a warning and does not block main service startup), using installation labels to isolate different instances. When Docker or the image is unavailable, the task fails explicitly and does not silently fall back to host execution. Container coverage includes the Agent's local files (`skills/` read-only), Shell, and YAML commands; standalone external MCP services and the administrator maintenance terminal are not automatically moved into the container.

## Backup and Restore

The backup includes the currently configured data, standalone knowledge base database, Pi sessions, workspaces, knowledge bases, skills, roles, Agent definitions, uploads, C2 artifacts, compatible checkpoints, and the reduction directory. SQLite uses `VACUUM INTO` snapshots, skipping WAL/SHM, the instance lock, symbolic links, special files, and the local plaintext `data/secret.key`. Every regular file has an entry in the size and SHA-256 manifest. **Backup archives are always encrypted with an independent passphrase** (Argon2id-derived key + streaming chunked AES-256-GCM, output as `.csai-backup`, preventing `config.yaml` and business data from leaking in plaintext once the backup file is written to disk). Whether an external `CSAI_SECRET_KEY` or a local `data/secret.key` is used, the master key is **never packaged into the backup**; only its SHA-256 fingerprint is recorded and verified during offline restore.

Export requires the instance to be idle and scheduled tasks to be stopped. The maintenance gate blocks new Agent, MCP tool, and HTTP write operations, and background storage cleanup also obeys the gate. Upload validation requires the backup passphrase and only validates and stages the archive; **it does not replace the database online**.

After stopping the service, run the `-restore-backup` command shown on the page (an interactive terminal prompts for the backup passphrase without echo; in non-interactive environments it can be supplied through the `CSAI_BACKUP_PASSPHRASE` environment variable). Restore acquires the same database instance lock, decrypts the archive, and verifies archive paths, types, duplicate entries, total size, hashes, master-key fingerprint, and SQLite integrity, and **does not delete an existing `data/secret.key` in the target directory**; tasks remain paused, scheduled tasks are disabled, and C2 remains disabled to avoid automatically starting listeners after restore. Restore uses the target instance's storage paths, preserving the target's listener binding, database path, Pi Node/worker paths, and tool directory, and relocates the Pi runtime root, known-file indexes, and session headers; historical messages/receipts retain their original text.

Restore uses `os.Root` to restrict write locations; original files remain in each storage area under `.restore-previous-*`, and new files are atomically replaced after syncing. A persistent journal supports rolling back an interrupted restore before startup. data / sessions / workspace / knowledge / uploads / reduction / C2 / compatible checkpoints are restored from the snapshot, while skills / roles / agents are merged to retain new built-in resources in the target version.

Scope limits: external ASM services, remote MCP, and third-party plugins' independent databases/container volumes are not included; historical custom directories outside the configured scope are not automatically guessed and included. After restore, still verify the external tools and network connections required by the target environment.
