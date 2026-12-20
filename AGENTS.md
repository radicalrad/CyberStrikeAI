# AGENTS.md — CyberStrikeAI Maintenance Instructions

This file applies to the entire repository. The repository is the `radicalrad/CyberStrikeAI` community fork of `Sycun/CyberStrikeAI`. Future contributors and coding agents must preserve the fork's **English-first** approach while keeping upstream compatibility, localization parity, and security boundaries intact.

## Non-negotiable English-first rules

1. **English is the default language** for source code comments, identifiers where practical, UI copy, explicit `t(...)` fallback strings, API errors, OpenAPI descriptions, logs intended for operators, changelog entries, and new documentation.
2. **Every visible UI string must be localized** through `t(key, params, 'English fallback')` or a module-level translator bridged through `t`. Do not put raw visible text directly in JSX or attributes.
3. **Keep the four catalogs in parity**:
   - `web/static/i18n/en-US.json`
   - `web/static/i18n/zh-CN.json`
   - `web/static/i18n/ru-RU.json`
   - `web/static/i18n/ar-SA.json`
   Add new keys to all four with identical key paths and identical interpolation variable names. `en-US`, `ru-RU`, and `ar-SA` must not contain Chinese characters. Only the `zh-CN` catalog may contain Chinese UI translations.
4. **Language names in menus are English/localized labels**, for example `Chinese (Simplified)`, never native Chinese characters in the shared `LANGUAGES` list. Keep the bottom sidebar language menu free of Chinese characters.
5. **No hardcoded Chinese in frontend source or fallbacks.** Run `npm run audit:i18n` and keep `missingKeys`, `catalogGaps`, `directChineseJSX`, `chineseFallbacks`, and `candidates` at zero.
6. **Default language is English.** Keep the `en-US` bootstrap fallback in `web/frontend/index.html` and `DEFAULT_LANG = 'en-US'` in `web/frontend/src/lib/i18n.jsx` aligned. Browser language detection may still select `zh-CN`, `ru-RU`, or `ar-SA` when explicitly matched or stored in `localStorage`.
7. **English-first documentation:** `README.md` and `docs/en-US/*` are English-first. `docs/zh-CN/*` may remain Chinese for translation parity, but new or changed English docs must not contain Chinese prose (language switcher links to the `zh-CN` docs are the only exception). Keep Chinese docs structurally in sync when practical.

## Lessons learned from recent maintenance

### Upstream synchronization (`origin` = `Sycun/CyberStrikeAI`, `fork` = `radicalrad/CyberStrikeAI`)

- Fetch upstream with `git fetch origin --prune` and port only changes that make sense for this fork. Do not merge or cherry-pick blindly.
- Upstream commits are written in Chinese in many places. When porting them, translate new comments, error messages, UI fallbacks, and docs to English. Do not import Chinese changelog blocks, release notes, or static bundles that revert the fork's English-first UI.
- Cherry-picking upstream frontend changes often conflicts in `web/static/app/**` because this fork has rebuilt bundles. Resolve by restoring `web/static/app` from `HEAD` and then rebuilding from translated sources. Never hand-edit hashed bundle files.
- Our fork already carries newer dependencies and fork-specific features (English translations, OpenCode Go support, knowledge embedding reuse/fixes, Docker Compose source builds, security hardening). Skip upstream dependency downgrades or version bumps unless intentionally requested.
- After resolving conflicts, check that auto-merged files did not reintroduce Chinese comments, error messages, or fallback strings. Search changed files for Han characters and translate them.
- Preserve backwards-compatible config/data migrations. Do not drop unknown config sections or old database fields when syncing.

### Frontend and localization

- The frontend build is committed under `web/static/app`. After any change under `web/frontend/src`, run `npm run build` inside `web/frontend` and commit the regenerated assets. CI verifies the committed bundle matches sources.
- `web/frontend/src/lib/messages.js` bridges module-level labels and legacy messages. Stored messages are indexed by English, Chinese, and current catalogs; keep that behavior when adding module-level strings.
- Locale tests use real dictionaries, not stubs. Test fixtures may contain Chinese sample data to exercise the Chinese locale, but production UI source and non-Chinese catalogs must remain free of Han characters.
- The bottom sidebar language menu is rendered from `LANGUAGES` in `lib/i18n.jsx` and is also reused in settings. Keep its labels English/localized (`English`, `Chinese (Simplified)`, `Русский`, `العربية`).
- Avoid layout regressions with long English labels. Check mobile and desktop views where UI changes touch navigation, settings, or chat controls.

### Model providers and OpenCode Go

- Provider detection supports `opencode`, `opencode-go`, `opencode-*` names and `opencode.ai` hosts. Keep OpenCode normalization centralized in `internal/config/opencode.go` (`OpenAIBaseURL`, `AnthropicBaseURL`, `GoogleBaseURL`, `EffectiveAPIBaseURL`).
- OpenCode requests must carry `x-opencode-session`: use the current conversation ID when available, otherwise a stable fallback; never override an explicitly configured header. OpenCode-only User-Agent/header additions must not leak to other providers.
- Do not regress non-OpenCode providers:
  - Pi-native providers with empty base URLs (Gemini, Vertex, Bedrock, Mistral, OpenRouter, Claude) must keep their protocol defaults; use `probePiBaseURL` for Pi-native paths instead of forcing `https://api.openai.com/v1`.
  - Provider overrides must not inherit an incompatible custom Base URL from another provider (for example Claude or DashScope).
  - Preserve request/header redirect protection (same-origin only) for model and embedding requests.
  - Normalize provider aliases/OpenCode roots consistently in probe-header identity checks.
- Tests to keep green: `internal/config/opencode_test.go`, `internal/openai/opencode_test.go`, `internal/multiagent/opencode_test.go`, `internal/handler/config_testopenai_opencode_test.go`.

### Knowledge-base embeddings

- Empty embedding fields inherit the selected AI channel (or the default AI channel when `channel_id` is empty), including Base URL, API key, provider, and custom headers. Explicit `base_url`/`api_key` define a custom OpenAI-compatible endpoint and must not inherit channel headers.
- Selecting a model channel (or choosing “Reuse selected channel”) in the Knowledge settings UI must clear stale `provider`, `base_url`, and `api_key` overrides so the selected channel's endpoint and key are used. Provider-only OpenCode Go channels must keep the inherited provider even when a separate embedding API key is entered.
- Legacy upstream template placeholders (the old DashScope Compatible-Mode URL plus the placeholder key) are migrated only when they match the exact template placeholder pair. Never clear real custom DashScope keys/endpoints.
- Embedding requests always send credentials and may carry custom headers; therefore same-origin redirect protection must always be enabled, not only when `Headers` is non-empty.
- Keep tests in `internal/config/embedding_test.go`, `internal/knowledge/`, `internal/handler/config_knowledge_embedding_test.go`, and `web/frontend/tests/vision-and-knowledge-settings.spec.mjs` passing.

### Orchestrator profiles and agents

- Markdown main agents are orchestration profiles (`kind: orchestrator`, `mode`, `subagents` allowlist, `default`). Fixed `orchestrator*.md` filenames are per-mode defaults.
- Runtime subagent allowlists are enforced; resolution order is explicit run override > conversation selection > project default > mode default. Unknown profiles fail closed instead of silently widening delegation.
- Keep English error/warning messages when touching `internal/agents/markdown.go`, `internal/handler/markdown_agents.go`, `internal/multiagent/agent_profile.go`, and related UI.

### Docker and container tagging

- `docker-compose.yml` must always build from local source with `target: kali` and `pull_policy: build`. Do not add a remote prebuilt image reference that lets Compose pull the upstream image.
- The local/fork image tag is `ghcr.io/radicalrad/cyberstrikeai:kali`; avoid references to the upstream `ghcr.io/sycun/cyberstrikeai` namespace in fork defaults/docs. The publish workflow derives the image namespace from the current repository owner and publishes `:slim` / `:kali` tags.
- `Dockerfile` and runtime checks require Node.js `>=26.15.1` and Go `1.27.5` at the time of writing. Rebuild the frontend inside Docker only with `BUILD_FRONTEND=true`; otherwise the committed bundle is used.
- Docker multi-arch/Kali builds are slow in CI; avoid unnecessary Compose/Dockerfile churn and validate with `docker compose config -q` where Docker is available.

### Git, identity, and repository hygiene

- Commit as the current configured profile `radvinder <5530397+radicalrad@users.noreply.github.com>`. Never create commits attributed to `Radek Calka` or upstream authors for fork changes.
- Never commit `.env`, `docker-data/`, local configs, secrets, API keys, or logs. Do not delete gitignored `docker-data/` or user data.
- Pushing to the fork may require HTTP/1.1 because HTTP/2 chunked pushes have returned HTTP 400:
  `git -c http.postBuffer=524288000 -c http.version=HTTP/1.1 push --porcelain fork main`
- Preserve intentional offensive-security features (C2, WebShell, reverse-shell MCP, tools, skills) unless concrete malicious/backdoor behavior is found. Do not weaken auth, HITL, target-scope, or evidence controls.

### Testing and toolchains

- Use Node.js `>=26.15.1` and Go `1.27.5` (`GOTOOLCHAIN=local` if using a local toolchain). Keep Node on `PATH` when running full `go test ./...`: Pi worker tests share the Node runtime and fail with `Pi worker closed stdout before handshake` when Node is unavailable.
- Required verification after changes:
  - Go: `go test ./...` (and targeted packages for touched areas); `go vet ./...` when touching backend.
  - Frontend: in `web/frontend`, run `npm run build`, `node --test tests/*.test.mjs`, `npm run audit:i18n`, and relevant Playwright specs such as `tests/vision-and-knowledge-settings.spec.mjs`, `tests/agent-profiles.spec.mjs`, `tests/agents-management.spec.mjs`, and `tests/interface-language.spec.mjs`.
  - Check `git diff --check` and ensure the rebuilt `web/static/app` bundle is included in commits.
- Frontend CI shards Playwright across 3 workers with `--fully-parallel`; keep new UI tests reasonably scoped to avoid timeouts.
- On Windows, POSIX file-mode assertions are not meaningful; tests should check regular/writable files and only assert `0600` on non-Windows platforms.

## Definition of done

Before finishing any change:

1. UI/API/docs/comments remain English-first; non-Chinese locales contain no Han characters.
2. New localization keys exist in all four catalogs with matching variables.
3. `web/static/app` is rebuilt and committed if frontend sources changed.
4. Focused Go/frontend tests, locale audit, and relevant Playwright specs pass.
5. No secrets, local config, or user runtime data are staged.
6. Commit and push use the current fork identity and preserve upstream/fork compatibility.
