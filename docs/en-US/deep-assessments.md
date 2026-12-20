# Deep Assessment: Continuous Exploration and Graph Memory

[Chinese](../zh-CN/deep-assessments.md)

An objective workbench independent of **Task Management** that uses Pi to plan, execute steps, and perform acceptance. The sidebar entry sits directly below **Chat**; the main page shows only the assessment list and end-of-row actions; clicking the assessment name or **Details** opens a task workbench occupying the full main content area. The new-assessment form uses a right-side drawer. Returning to the list or switching pages does not stop background tasks.

## List Actions and Archiving

At the end of each assessment row are **Start / Resume**, **Pause**, **Details**, and **Archive**; whether an action is available depends on the assessment state and account permissions. Start and Pause update the status within the list without automatically opening details; only clicking Details enters the task workbench. Control requests use the server's current version, so repeated clicks do not concurrently submit operations for the same assessment.

The workbench provides a Back to list entry that preserves list filters, pagination, and existing deep links. The attack surface graph and exploration graph use a larger canvas, and node details can be collapsed; auto refresh, view switching, and canvas size changes preserve zoom and position. **Fit graph** shows the entire graph, and **Rearrange** rearranges the nodes. Long Chinese labels wrap automatically, and full content can be viewed in node details.

Clicking Details opens the run overview by default. The overview shows the planning/independent acceptance stages, the current intent, tool runs and existing output, Pi-native model/tool/compaction state, queue counts, recent progress, and the next wake-up. Data comes from existing execution receipts, Pi events, and the assessment ledger; refreshing does not make extra model calls or start tasks. When nothing has changed, the body is not rebuilt, and drafts, focus, and reading position added by targeted updates are preserved.

Overview statistics link directly to details: cumulative Tokens open context and usage, status and planning rounds open the run log, and total intents and status counts open the corresponding queue. **Needs review** includes both intents with unknown outcomes and intents whose execution resources have stopped but await confirmation. Facts and linked vulnerability statistics open the first page of all records, clearing previous filters and source positioning; the current intent provides entries to its source receipt, execution session, and accessible assets. These jumps only read records and do not trigger assessment execution.

An assessment-level blockage and a single-intent blockage are displayed separately. When the planner, independent acceptance, or the runtime environment fails, the assessment may be blocked while the blocked-intent count is 0; the page directly shows the latest assessment-level blockage event and time, and provides an entry to the run log. That reason is not displaced by subsequent execution-closing records, and old data without a blockage event falls back to the saved summary.

Node details use a wider reading column by default, and the divider between the graph and details can be dragged to adjust the width; after focusing the divider with the keyboard, the left and right arrow keys adjust it, and Home or double-click restores the default width. **Expand reader** fills the workbench with the current node, and clicking **Back to graph** restores the split view. Summary, execution instructions, raw receipts, and provenance are shown separately; the body scrolls independently, auto refresh preserves the reading position and expanded provenance, and switching nodes starts from the top. Narrow screens switch to a vertical layout, and reading can still be expanded.

Larger graphs show a minimap navigator that can be clicked to locate a node or, after focusing, panned with the arrow keys. Node type and status, as well as relationship colors, help distinguish paths; selecting a node shows the text of its connected relations, and the view automatically moves to a readable scale when the selection lies outside the canvas or is scaled too small. Back edges caused by circular references are retained and skipped only when computing hierarchy, avoiding collapsing the whole group into a single column. Multiple target asset links are collapsed in the body instead of occupying a fixed bottom action area. The full graph is still paginated by node, and a large-graph overview cannot guarantee that every node's text is legible at once; select a node or expand a related branch to read it.

Asset scope switching, search, and graph actions are grouped in the toolbar, and the guide and legend can be expanded as needed. Clear hints are shown when no assets are linked or a search has no results; shared asset records can be expanded for viewing. Node details show asset information by field while retaining raw records and provenance jumps.

**Archive** retains the objective, intents, graph, receipts, facts, and vulnerability links, hides the assessment from the default list, and allows switching to **Archived** to view and restore it. Assessments that are running, cleaning up, or have unknown outcomes must be paused and reconciled before they can be archived directly. Restoring an archived assessment only returns it to the list; pending tasks require a manual start. Archived records are not resumed by restart recovery or awakened by new facts.

## Continuous Execution

To create an assessment, just fill in a name and objective. **Additional restrictions and exclusions** and **Acceptance criteria** are both optional; when left blank or containing only whitespace, the objective is used instead; entered supplementary content is preserved separately. The form provides short help text and examples. Model, role, project, parallel steps, and resume after restart can also be configured optionally. Save as a draft; execution starts only after clicking **Start / Resume**.

When creating an assessment, **Output language** defaults to the current UI language and can be set to Chinese (Simplified), English, Русский, or العربية. Use **Runtime configuration** to change the assessment's output language. Auto refresh preserves unsaved selections. If another person modifies the runtime configuration concurrently, reopen the panel to check the latest settings.

The exploration graph's buttons, node categories, and statuses follow the UI language. The task language is used for language requirements on subsequent model calls and for system-generated progress, review, and acceptance prompts. After switching the task language, collapsed branches, expanded views, node details, and related lists display archived titles in the current task language. Saved historical body text, user input, and raw evidence remain in their original language. Old assessments without a specified output language retain the previous behavior.

When linked to a project, the asset scope is the readable assets of that project in the asset library. Chat, batch tasks, and deep assessments use the same records, and creating an assessment no longer requires selecting an asset collection. Addresses written in the objective or project authorization scope are also written to the asset library. Addresses in additional restrictions and the project exclusion list are not added automatically. Services and endpoints in scope discovered during the task are written back to the asset library and appear in the attack surface graph, project blackboard, and subsequent planning. Information gathering can save a separate named search result for use only when narrowing the scope is needed.

**Assessments have no upper limits on time window, cumulative Tokens, planning rounds, total steps, or cumulative execution segments.** Tokens and rounds are retained as observational statistics and do not trigger assessment termination. An assessment advances toward its acceptance criteria until it is completed, paused/stopped by the user, or requires the user to supply information or reconcile an operation with an unknown outcome.

When one direction stalls, it is returned to the planner to change course; when a prerequisite step becomes blocked/failed but the required facts have already been persisted, the planner can rebind (`rebind`) the pending step's `depends_on` in place and retire (`retire`) the blocked branch to prevent a serial-dependency deadlock. When there is temporarily no new direction or acceptance gaps remain, the status is kept as **Waiting for progress**; the top of the workbench directly shows the prerequisite blocking chain and unresolved blocked-intent diagnostics, with support for **Clear blocks and continue** in one click or clearing blocked prerequisites, retrying, and retiring items individually in the intent queue. Temporary model failures back off and continue, with no cumulative retry-count termination condition; issues requiring fixes such as authentication and permissions are clearly displayed. An idle model request is not kept during waits.

Single tool timeouts, model context capacity, each planning increment, and parallel work count are still handled by the execution environment. Pi saves an execution segment at a round boundary and then resumes the same session; these boundaries do not constitute a cumulative limit for the entire objective task.

Legacy budget fields are removed on upgrade, and records of the former **budget exhausted** state are converted to paused, waiting for the user to continue; upgrading does not start old drafts, paused assessments, or stopped assessments on its own. Budget parameters in create requests from old clients no longer take effect, and `control/budget` returns 410; refresh the page.

## Exploration Graph and Memory

**Exploration graph** records the following nodes and their relationships:

| Node | Source and purpose |
| --- | --- |
| Objective | User-provided objective, scope, and acceptance criteria |
| Exploration step | Specific direction and dependencies of the planner |
| Observation | Stage checkpoints, step results, and acceptance gaps, retaining the original text |
| Execution receipt | Actual tool-call results; failed and unknown-outcome states are kept separately |
| Pi summary | Session summary produced by native `compaction_end`, linked to native session entries |
| Historical archive | Reference index of cold history, allowing original steps and related evidence to be expanded |
| Human clue | Saved user supplement, identified separately as user input |
| Planning hypothesis | Planner `open/closed` hypothesis ledger; closing requires a reason, and dispatching variants in the same direction without new evidence is forbidden |
| Exploitation capability | Triples of capabilities on the target that have been obtained (`held`), are still required (`required`), or are unreachable (`closed`) |

Steps establish execution dependencies through `depends_on` and reference observations, receipts, or summaries that inspired the exploration through `source_ids`. Source nodes must belong to the same assessment. State changes and observation nodes are committed in the same SQLite transaction; the original tool-call receipt and its corresponding node are also committed in the same transaction.

Following the hot/cold tiering modeled on ARTEX: active directions and their dependencies as well as evidence ancestors remain visible. Historical steps that have completed or been retired and have not participated in the active chain for several consecutive rounds are folded into archive nodes by reference. When a new direction depends again on old steps or old evidence, the relevant chains are shown again. Folding does not delete original steps, raw observations, or tool results, and does not change completion conditions.

Archives are grouped by actual dependency/evidence branches, and the starting round of consecutive cooling is persisted; when referenced again, timing restarts. Registered vulnerabilities, objectives, and human clues are not hidden because their source step is archived; outward relations of archives are labeled **via archive**. Archives created in batches by ID in older versions are relabeled **Superseded archive**; original IDs and members can still be expanded, and historical records are not deleted.

By default, **Main lineage** collapses observations and tool receipts, labeling relations **via execution records**; switching to **Execution records** or expanding a branch shows the original text. Pagination keeps cross-page reference nodes, and the current page shows at most 80 referenced nodes; larger links are explicitly counted, and node details provide complete upstream/downstream lists with independent pagination. Cross-page references and archive projections are both views; original nodes and edges remain unchanged, and both display and navigation respect vulnerability read permissions.

Session summaries are generated by **Pi native compaction** and persisted as memory nodes in the graph. Cold-branch archiving of the business graph stores member indexes and excerpts of existing results, without starting a separate model-compaction loop. Summaries are model-derived continuation material, and evidence should still be traced back to execution receipts.

The UI supports panning, zooming, fitting the graph, node selection, original-text pagination, and archive expansion. Large graphs are displayed page by page; page size affects only this display and does not limit the total number of nodes. Step lists can also be viewed by page.

The Agent can call:

- `assessment_graph`: view the current graph; passing an archive or step node ID as `scope` expands the related content.
- `assessment_node`: read a node's complete original text and provenance by ID and character offset.
- `assessment_memory`: search steps, graph memory, and raw execution process, including folded history.
- `assessment_trace`: read the complete execution process page by page.
- `assessment_checkpoint`: save the current observation while retaining Pi-native custom entries.
- `assessment_result`: submit completed, blocked, or continue; completion must cite receipts of real successful calls in this task.

## Acceptance Evidence Matrix

When creating an assessment, it is recommended to enter one acceptance criterion per line. Existing acceptance criteria are displayed as non-empty lines; when left blank and using the task objective, the entire objective becomes a single acceptance item.

The execution and acceptance stages support **Agent automatic linking + human review override**: Workers can link acceptance-item evidence in real time when writing facts (the `criteria` parameter of `assessment_fact`) or through the `assessment_acceptance` tool, and the independent reviewer (Reviewer) also automatically fills in evidence bindings for verified acceptance items when submitting conclusions. For tasks using the objective as a single acceptance item (not item-by-item acceptance), confirmed observed facts and successful raw receipts are also synchronized automatically when a step completes; individual criteria in item-by-item acceptance do not use this whole-item synchronization and must be matched by real evidence per criterion. Under **Acceptance evidence** in the workbench, reviewers can also click **Auto-link evidence** to trigger matching on existing records, or search manually and adjust links; when no available model is configured, it falls back to keyword matching, and match results are only **Pending human review** suggestions that do not clear the completion gate. Acceptance list and report endpoints are read-only and do not write to the database as a side effect. The frontend waits at most 180 seconds for an auto-link request; repeated triggers for the same task within 30 seconds are rejected, and links that could not be established are reported with a failure count rather than silently dropped. Once an acceptance item is manually saved (marked **Manual**), the Agent will no longer automatically overwrite it. When collaborators edit the same item concurrently, an older version cannot overwrite an already-saved link.

- **Has evidence** means the currently selected evidence includes successful raw receipts and no links awaiting reconciliation.
- **Missing evidence** means no fact or receipt has been linked yet, nor has it been marked for review.
- **Pending human review** covers manual flags, inferred facts, unsuccessful receipts, and unavailable sources.

The stage report lists each acceptance item, its facts, and their supporting receipts under the same rules, and can jump back to the corresponding node. Evidence status is for human review; saving the matrix does not trigger tool calls or task scheduling, nor does it change the system's task completion determination.

### Dual-Graph Linking, Endpoint Evidence, and Historical Comparison

- Selecting a service from the attack surface graph and opening **View evidence path** shows the intents, facts, raw receipts, and acceptance items linked to this asset. Fact nodes in the exploration graph can also open the same view to trace back assets and acceptance items. Browser Back restores the selection, filters, and canvas position in the attack surface graph.
- In **Acceptance evidence**, opening **View local evidence graph** shows linked facts, readable assets, and receipts by criterion. The graph is paginated by fact, and related archived evidence can be located directly. Manual acceptance links, inferences, and raw receipts use different lines. A separate hint is shown when a direct receipt lacks a visible asset anchor.
- **Endpoint evidence** under a service can filter existing observed evidence, pending human review, or missing evidence. Reviewers can link or unlink facts from the same assessment and the same service for a specified endpoint. An endpoint is counted as having observed evidence only for observation facts that are explicitly linked and still have successful raw receipts.
- **Earlier assessments** shows readable earlier assessments, observation times, evidence, and acceptance items pending review for the same shared asset ID. When the project and saved scope text match, the page compares new observation text, new evidence endpoints, and old endpoints with no current records. Text changes may count as new observations. Records with different scope or project are retained for manual comparison. The stage report compares against the most recent readable earlier assessment and provides endpoint gaps and historical entries.

## Vulnerability Management Linking

Vulnerabilities successfully registered through `record_vulnerability` during execution are automatically associated by actual execution session with the assessment ID, assessment name, step ID, and step title. Observations written only in checkpoints or summaries do not automatically create vulnerabilities. Tools and permissions continue to follow the current role configuration.

- **Assessment → Vulnerability**: In **Linked vulnerabilities** in the task workbench, view vulnerabilities registered by this assessment, open the vulnerability management details, or view their reproduction steps, evidence, and source-step receipts within the assessment.
- **Vulnerability → Assessment**: Vulnerability details show the source assessment and step, and provide **Return to assessment step** and **View step and reproduction evidence** entries. Links locate the specific step regardless of the current pagination of the step list.
- **Group by task**: The task view in vulnerability management displays assessment names and groups internally by assessment ID; assessments with the same name and batch tasks with the same ID are not mixed into the same group. Task name search also supports assessment names, while the original `task_id` parameter retains batch-task semantics; assessments can be filtered with `assessment_id`.

Upgrade backfills historical links based on existing trusted execution sessions, without guessing by title or tag. Link snapshots are saved with the vulnerability; after deleting an assessment or execution session, the vulnerability and its reproduction content are retained, and deleted assessments provide no return entry.

Reading an assessment and reading a vulnerability check permissions separately. Sharing only an assessment does not automatically share all vulnerabilities; sharing only a vulnerability does not grant access to or execution permission on the source assessment.

## Shared Attack Surface Graph, Intent Queue, and Facts

The task workbench includes views such as **Attack surface graph**, **Exploration graph**, **Intent queue**, **Facts**, **Linked vulnerabilities**, and **Evidence receipts**. Original step IDs and vulnerability return links remain compatible.

Under **Attack surface clues** in **Attack surface graph**, you can manually register and edit AK/SK, account credentials, API Keys / Tokens, or other findings. Enter a redacted summary and discovery location, and optionally the fact ID from this assessment to open the evidence path. Plaintext keys, passwords, and tokens remain at the original evidence location.

- **Attack surface graph** projects domains, subdomains, IPs, services, business applications, and endpoints from the existing asset library. Multiple assessments referencing the same asset ID do not duplicate a copy of the asset library. Sharing still respects asset permissions and the assessment's linked project; IP edges indicate recorded associations and do not replace DNS verification. Application nodes come from the asset's business system field. When a project is linked and no collection is specified, readable assets in the project automatically enter this graph.
- The asset library, information gathering, batch tasks, and deep assessments use the same asset records. New services and endpoints that fall within the current scope during a task are written back to the asset library and automatically become targets that subsequent intents can reference. They can still be added manually from the asset library. Endpoints are stored under service assets and deduplicated by asset, HTTP method, and path; query values and Tokens are not written into endpoint identity. The graph is paginated by asset, and after selecting a service all endpoints can be read page by page; intents can jump to target assets, and asset nodes can trace back intents targeting that asset.
- **Intents** reuse step records and add `asset_ids` and `priority` (1 for priority, default 100). `source_ids` retains derivation basis, and `depends_on` controls execution prerequisites. The queue is persistent and scheduled by priority and original order; pending items are not dropped because concurrency is full, and running intents are not preempted.
- When a worker executes for the first time, it saves a raw snapshot of the anchored assets; resumed runs continue to use that snapshot while rechecking current asset access permissions. After an asset is deleted, the task and evidence history are retained, and the assessment cannot silently switch to a different target.
- **Facts** cannot be rewritten in place. `observed` indicates an observation backed by this intent's raw execution receipt; `inferred` indicates an inference made from phenomena or existing nodes. Receipts must genuinely exist, have completed successfully, and belong to the corresponding assessment and intent; Pi summaries or vulnerability-registration receipts cannot be substituted. Facts enter the exploration graph through **produces / supports / derives** edges.
- In the attack surface graph, filter by **All linked assets**, **With observed evidence**, or **Without observed evidence**; search and pagination operate on the current filter. Counts are based on readable linked assets referenced by observed facts in the same assessment, with each asset counted once. Selecting a service node allows viewing facts for that asset and locating the specific receipt from a fact. The stage report includes statistics under the same definition and an entry to the missing-evidence list. Manual acceptance still depends on concrete evidence and task acceptance criteria.

Each planning and independent acceptance round creates a new **Pi native session**. Prefetched content includes the objective, queue counts, priority pending items, running intents, recent facts, asset observation counts, and a bounded graph view. The full queue, original text, and cold history are read page by page through tools; all history is not reassembled into the prompt.

Updates to facts, vulnerabilities, and linked assets increment a persistent version within a transaction. The scheduler coalesces changes within the polling interval and allows replanning before the worker finishes; if new changes occur during a model call, stale planning/completion conclusions cannot be committed. Assessments waiting for progress can be woken early after receiving a change; manually paused or cancelled assessments are not started automatically by this. New tools:

| Tool | Purpose |
| --- | --- |
| `assessment_intents` | Read the persistent queue and priorities by status, paginated |
| `assessment_assets` | Query the shared attack surface graph, raw assets, and paginated endpoints within the project/permission scope |
| `assessment_anchor_assets` | Supplement existing assets in the linked asset library. Project assets and records newly written to the asset library during the task are linked automatically, so manual calls are usually unnecessary |
| `assessment_fact` / `assessment_facts` | Write immutable facts (optionally pass `criteria` to sync linked acceptance items) / read facts page by page |
| `assessment_acceptance` | Read acceptance matrix state, or in the Worker / Reviewer stage automatically link `observed` facts and successful raw receipts to specified acceptance items (manually locked items are not overwritten) |
| `assessment_endpoint` | Register a service endpoint with this intent's raw receipt; requires asset write permission |
| `assessment_findings` | Read vulnerabilities and reproduction/review records accessible to this assessment |
| `assessment_review_finding` | Record a confirmed/refuted/inconclusive conclusion after another intent actually reproduces a finding (marking refuted requires all five-dimensional counter-evidence plus normal control-group verification) |
| `record_coverage` / `assessment_coverage_ledger` | Worker records coverage results for test surfaces and risk categories (including negative evidence and exclusion reasons) / read the structured coverage ledger and open gaps |
| `assessment_plan_notes` | Planner reads and writes drafts of multi-step serial verification routes across rounds (with revision optimistic locking; Worker is read-only) |
| `assessment_upsert_hypothesis` / `assessment_hypotheses` | Planner maintains the `open/closed` hypothesis ledger (closing a route after exhausting it requires passing the five-dimensional Discovery Gate; closed hypotheses prevent variant recurrence) / read the hypothesis ledger page by page |
| `assessment_record_capability` / `assessment_capabilities` | Register target exploitation capability triples (`holder + verb + object`, supporting Shadow guidance and Strict gating) / read the capability ledger page by page |
| `assessment_record_discovery` | Worker records five-dimensional route discovery artifacts for the target surface (real dictionary ≥50 entries + raw receipts, nested paths, parameter probing, method matrix ≥2 kinds, static JS/documentation review) |
| `assessment_credentials` | Worker reads multi-role test credentials stored encrypted at rest for this assessment on demand (Planner/Reviewer see only redacted role metadata; receipts are automatically redacted) |
| `set_goals` / `set_constraints` | Before the first start, decompose independently verifiable deliverable subgoals and decontextualized task operating boundaries (falls back automatically to the original objective on failure) |

New asset registration continues to reuse `create_asset`; it writes project assets into the asset library and associates them automatically with this assessment. Vulnerability registration continues to reuse `record_vulnerability`. Registering vulnerabilities in deep assessments requires passing `evidence_receipt_ids`; ordinary chat and batch tasks keep their original field requirements. New assessment vulnerabilities initially show as registered and awaiting independent review; independent review cannot be self-certified by the original reporting intent, nor can the original intent's receipts be cited as its own reproduction. Confirmed or refuted results synchronize with existing vulnerability states and retain appended review history. If there are new vulnerabilities pending review or with undecided review, the assessment cannot be automatically accepted as complete.

These checks ensure that provenance and execution records are traceable; they cannot automatically determine that every echo segment necessarily supports a model conclusion, and they do not promise zero false positives. Reviewers must still inspect the complete original text, control experiments, and reproduction conditions. Historical vulnerabilities have **Needs review** graph nodes backfilled, without fabricating receipts, and are not automatically upgraded to verified.

## Split of Responsibilities Between Pi and the Host

Pi's `SessionManager` manages session context, native compaction, tool search, Skills, retries, and lifecycle. Fixed objective and step responsibilities are retained for each execution segment; the latest graph state is provided as a bounded custom message, and more history is read on demand through graph tools. The structured tool bridge preserves parameter/output schemas, structured results, annotations, namespaces, and exposure policies, while permissions and actual execution are still handled by the Go host.

Planning, execution, and independent acceptance use Pi sessions. The planner rebuilds its input from persistent state each round, and uncommitted decisions are not executed as a new plan; the worker's execution segments still resume the same Pi session. Independent acceptance judges whether the objective is complete using actual receipts; model acceptance cannot replace manual retesting.

Additional direction supplied during a run is first persisted, then delivered to the active execution step through Pi-native `steer()`, and can be looked up again after recovery. Collaborators must continue the task under their own execution identity.

The intent queue supports pausing/resuming individual items, priority adjustment, and targeted supplements. Pausing one intent cancels only its execution context while other intents and the planner continue working; the user-paused flag is persisted, and resuming the whole task or restarting does not automatically clear it, nor can the planner retire that intent to bypass the pause. Resume only restores that item's queued state; if the whole task is paused, the whole task still needs a manual start. Priority adjustment does not preempt a running step.

**Add direction to this intent** first saves to that intent and the exploration graph, then delivers through the corresponding Pi session's native `steer()`; when paused, queued, or not yet bound to a session, it is saved for use on continuation. Targeted supplements are not broadcast to other workers. For assessments that are active or being automatically recovered, only the current executing account may continue them in a targeted way or send execution instructions; collaborators can pause first and continue under their own account.

Downloaded Markdown reports include the objective, steps, facts, human supplements, and linked vulnerabilities, reproduction content, and complete review history that the current account is authorized to read. Each review binds its original receipt excerpt and a link back to the assessment; excerpts do not replace the complete execution session. Exporting while running produces a stage report, distinguishing registered findings from independently confirmed ones.

## Resume Semantics

After clicking **Start / Resume**, the assessment's pending steps are planned and executed automatically; after clicking **Pause**, new dispatch stops, the planner and all running steps are cancelled, and **Paused** is shown once the managed execution resources finish winding down. Automatic retries, waiting for progress, and pending recovery states can also be paused; after a manual pause, background recovery queues or service restarts will not start the assessment again. Opening the page, viewing details, and refreshing never start a task.

Stopped assessments provide a separate **Continue assessment** entry that preserves completed steps, the original Pi session, and evidence; resumption occurs only when the user explicitly clicks it. If any step still has an unknown outcome or execution resources whose stop is not yet confirmed, handle the pending review items first; if questions still await answers, enter **Awaiting answer** and dispatch no work. Completed assessments cannot be executed again.

**Confirm reviewed** is an independent reconciliation action and can also be saved for stopped or completed assessments. After reconciliation, that step is removed from the **Needs review** filter, historical records and raw receipts are retained, and the task remains stopped or completed. If the task receives other updates while the confirmation dialog is open, the page re-reads the version; if the step has entered another execution round, it asks you to review the receipt again to avoid confirming a new execution.

If an update or process exit interrupts stop cleanup, restart cleans up leftover running intents: trusted terminal receipts are retained, unknown outcomes enter pending review, and the entire assessment remains stopped. Assessments whose resource stop is not yet confirmed or that have questions awaiting answers are not added to the automatic execution queue. During stop cleanup, pause requests from old pages cannot override the stop decision, and intents still winding down cannot be archived directly.

When the review list shrinks because records are processed, pagination automatically returns to a page that still has records. Control requests are pinned to the assessment at the time of click; if the browser switches assessments, unsubmitted requests are cancelled, and results of already submitted requests do not overwrite the new page.

1. Before dispatching a tool, the call intent is committed; the result is returned to Pi only after being persisted.
2. Confirmed receipts are associated with the native assistant entry and tool-call ID. If the receipt was committed but the Pi record was not written before exit, the confirmed result is restored on recovery.
3. Pause and stop wait for local execution resources to finish winding down, then reconcile receipts from terminal execution records of the same task, step, session, and tool. A cancellation signal itself does not mean an unknown outcome; calls confirmed cancelled are saved as cancelled and error receipts and returned to the original Pi session on continuation rather than disguised as successful. Records mislabeled by older versions are also reconciled automatically when Start is clicked.
4. Cases such as remote cancellation not confirmed or a missing raw execution receipt still enter pending review and are not replayed automatically. Clicking the pending-review status or **Handle pending review** in details lets you view related steps, receipts, and execution sessions across pages; manual confirmation only clears the review state of that step, and a manual start is still required once everything is handled.
5. Completed steps are retained, and interrupted steps with clear outcomes resume the original Pi session. If the original session file is missing, the assessment is explicitly blocked to avoid silently redoing the work from an empty session.
6. When automatic recovery is enabled, a service restart can recover tasks that were previously making progress with clear outcomes; drafts, manually paused assessments, and assessments pending review do not start because of it. Graph nodes, native summaries, and archive members are all persisted.

The current scheduler targets a single service process. Scope text is passed to planning and execution, while actual tool permissions inherit role, platform permissions, HITL, and call interception; scope text itself is not a network isolation sandbox.

New data includes `deep_assessments`, `deep_assessment_events`, `deep_assessment_calls`, `deep_assessment_nodes`, `deep_assessment_edges`, `deep_assessment_sessions`, and `vulnerability_assessment_sources`. Existing deep assessment records have graphs and session indexes backfilled; historical tasks in `assessments`/`long_tasks` from the retired old modules are not restored. Deleting an assessment cleans up its tasks, graph, and scheduling records; vulnerability source snapshots are retained with the vulnerability, and execution sessions are still handled under the original session retention policy.

## API and Permissions

All endpoints require login and use the `assessments:read/write/delete` and `deep_assessment` resource scopes; execution additionally checks `agent:execute` and session permissions.

| Endpoint | Purpose |
| --- | --- |
| `GET /api/deep-assessments/options` | Available projects, roles, and model channels |
| `GET / POST /api/deep-assessments` | Query the list (`archived=true` for archived) / create a draft |
| `GET / DELETE /api/deep-assessments/:id` | Details / delete a non-active assessment |
| `GET /api/deep-assessments/:id?step_limit=50&step_offset=0&runtime=true` | Paginated details and run overview; `step_order=queue&step_status=needs_review` locates steps pending review |
| `POST /api/deep-assessments/:id/control/:action` | start, continue-stopped, reopen (reopen a terminal assessment in place and append objective/acceptance/intents), runtime-config (hot-tune concurrency 1–16, fallback model chain, output language, capability gate, no-result stop-loss, and egress proxy), pause, cancel, guidance, answer, retry, reconcile, archive, restore, as well as intent-pause, intent-resume, intent-priority, intent-guidance |
| `GET / POST /api/deep-assessments/:id/assets` | View the shared/linked attack surface graph, or link assets; query service endpoints with `asset_id`; the linked view supports `observation=observed` or `observation=missing` |
| `GET /api/deep-assessments/:id/intents?status=&offset=0` | Priority queue and status counts |
| `GET /api/deep-assessments/:id/facts?confidence=&offset=0` | Read observed/inferred facts page by page; filter by readable linked asset with `asset_id` |
| `GET /api/deep-assessments/:id/acceptance` | View acceptance items, evidence links, and current review status |
| `GET /api/deep-assessments/:id/acceptance/sources?kind=fact&q=&offset=0` | Search linkable facts or receipts (`kind=receipt`) for the current assessment page by page |
| `PUT /api/deep-assessments/:id/acceptance/:criterion` | Save the specified acceptance item's `fact_ids`, `receipt_ids`, `needs_review`, `review_note`, and current `revision` |
| `GET /api/deep-assessments/:id/evidence-path` | View the paginated evidence graph by `asset_id`, `fact_id`, or `criterion`; combine `asset_id` and `endpoint_id` to view an endpoint |
| `GET /api/deep-assessments/:id/evidence-history?asset_id=…` | Read the asset's history across readable assessments and comparable changes, paginated |
| `GET /api/deep-assessments/:id/endpoint-evidence?asset_id=…` | Endpoint evidence status and filtering; add `endpoint_id` to browse linkable facts |
| `PUT /api/deep-assessments/:id/endpoint-evidence` | Save `asset_id`, `endpoint_id`, `fact_id`, and boolean `linked` |
| `GET /api/deep-assessments/:id/graph?scope=&view=summary&limit=80&offset=0` | Main lineage or `view=full` execution records; includes pagination boundary counts and references |
| `GET /api/deep-assessments/:id/graph/node?node_id=…&offset=0&links_offset=0` | Original text and independently paginated upstream/downstream relations |
| `GET /api/deep-assessments/:id/vulnerabilities?limit=20&offset=0` | Linked vulnerabilities readable by the current account, independent root-cause/raw-report dual statistics, and merged cases |
| `POST /api/deep-assessments/:id/vulnerabilities/consolidate` | AI automatically merges vulnerabilities by shared backend handler/parameter root cause (respects manual split blocks `vulnerability_case_blocks`) |
| `GET /api/deep-assessments/:id/vulnerabilities/:vulnerabilityId` | Vulnerability details and source step belonging to this assessment |
| `GET /api/deep-assessments/:id/vulnerabilities/:vulnerabilityId/export` | Export single-vulnerability Markdown containing a Mermaid attack traceability graph and complete evidence chain |
| `GET /api/deep-assessments/:id/ledger` | Read hypothesis ledger, exploitation capability ledger, and five-dimensional route discovery artifacts |
| `GET / POST / PUT / DELETE /api/deep-assessments/:id/credentials` | Manage the task-specific AES-256-GCM encrypted-at-rest test credential vault (list returns masks only) |
| `GET /api/deep-assessments/:id/steps/:stepId` | A single step, used to locate across pages |
| `GET /api/deep-assessments/:id/events?after=0` | Incremental events |
| `GET /api/deep-assessments/:id/receipts?offset=0` | Tool receipts, or view a single receipt with `receipt_id` |
| `GET /api/deep-assessments/:id/report` | Stage report containing current status and gaps |

Control requests carry `revision`. Reconciliation uses `reconcile`, passing `step_id` and `reconciled:true`; resource cleanup that is not yet confirmed additionally requires `cleanup_confirmed:true`. For compatibility, old clients can submit reconciliation through `retry`, but execution does not start automatically. `continue-stopped` is only for explicitly continuing a stopped assessment by the user and also checks execution permission.

Individual intent operations pass `step_id` separately; priority adjustment passes `priority` (1–1000), and targeted supplements pass `message`. The response field `guidance_delivered` indicates whether the guidance has been delivered to the current Pi session; if not delivered, it is saved and takes effect on later continuation.

## Verification Boundary

Isolation regression verification covers legacy budgets not taking effect, continuing beyond former step/segment limits, cold branch folding and active chain restoration, raw Pi summary traceback, graph provenance isolation, restart recovery, and a real Pi SDK simulated-model closed loop. Browser regression checks include the absence of budget forms, graph rendering, node reading, drawer interaction, desktop and mobile layouts, and the original batch-task regression is still retained.

These tests verify execution mechanisms and are not equivalent to a multi-day real-target outcome, discovery quality, or cost comparison trial.
