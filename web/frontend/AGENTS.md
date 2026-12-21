# AGENTS.md — Frontend Rules (`web/frontend`)

These instructions add to the repository root `AGENTS.md` for all work under `web/frontend` and the committed bundle under `web/static/app`.

## English-first UI requirements

- Every visible text, button, aria-label, placeholder, toast, banner, and validation message must use `t('key', params, 'English fallback')` or the module-level `translate(...)` bridge. Never add hardcoded Chinese or raw visible text.
- Add every new key to all four catalogs: `web/static/i18n/en-US.json`, `zh-CN.json`, `ru-RU.json`, and `ar-SA.json`. Keep identical key structure and `{{variable}}` names. Keep `en-US`, `ru-RU`, and `ar-SA` free of Han characters.
- Shared language labels in `src/lib/i18n.jsx` (`LANGUAGES`) and language selectors must use English/localized names: `Chinese (Simplified)`, `English`, `Русский`, `العربية`. Do not use Chinese characters in the bottom sidebar language menu.
- Default locale fallback is English: keep `DEFAULT_LANG = 'en-US'` in `src/lib/i18n.jsx` and the fallback in `web/frontend/index.html` aligned. Explicit browser/stored language selections still override it.
- Locale loading tolerates blocked `localStorage` independently for theme and language. Do not wrap both preferences in one try/catch.
- `src/lib/messages.js` maps stored English/Chinese messages back to current catalog keys. Preserve this bridge when adding module-level strings.

## Build and static bundle

- Never hand-edit files in `web/static/app/assets/`. They are generated hashed bundles.
- After any change under `web/frontend/src`, `web/frontend/index.html`, or locale files used by the build, run from `web/frontend`:
  - `npm run build`
  - commit all regenerated `web/static/app` files (including deletions and new hashed assets).
- Tests and Playwright serve the built bundle, so build before running UI/browser tests.
- Resolve upstream/cherry-pick conflicts in `web/static/app` by restoring the current branch's bundle and rebuilding from translated sources; do not merge upstream prebuilt assets over fork sources.

## Verification

Run the fast checks after frontend changes:

```bash
cd web/frontend
npm run build
node --test tests/*.test.mjs
npm run audit:i18n
npm run lint
```

`npm run audit:i18n` must report zero missing keys, catalog gaps, direct Chinese JSX, Chinese fallbacks, and candidates.

Run focused Playwright specs for touched areas, for example:

```bash
npx playwright test tests/agent-profiles.spec.mjs tests/agents-management.spec.mjs \
  tests/vision-and-knowledge-settings.spec.mjs tests/interface-language.spec.mjs --reporter=line
```

Remember that CI shards the browser suite into 3 workers with `--fully-parallel`; keep tests independent, deterministic, and reasonably scoped.

## Settings/model-channel lessons

- Selecting a channel or provider in Knowledge/Vision settings must clear stale custom endpoint overrides unless the user explicitly re-enters them. Inspect `KnowledgeSection.jsx` / `VisionPanel.jsx` before touching model settings.
- Preserve provider-only OpenCode Go behavior: empty Base URL inherits the provider default endpoint; never hardcode `https://api.openai.com/v1` in frontend model-list payloads for providers with backend defaults.
- Add regression coverage in `tests/vision-and-knowledge-settings.spec.mjs` and `tests/operations.spec.mjs` when changing model-channel or sandbox defaults.

## Style and layout

- Match existing Semi Design components and CSS classes. Keep comments and fallback copy in English.
- Confirm long English labels do not overflow in the sidebar, chat composer, settings grids, and mobile layout.
- Preserve RTL behavior for Arabic and do not assume left-to-right icon/label ordering.
