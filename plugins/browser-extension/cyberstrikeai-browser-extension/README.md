## CyberStrikeAI Browser Extension

**Current version: 0.3.11** (UI in English)

English | [Chinese](README.zh-CN.md)

Chrome / Edge (Chromium) DevTools extension: capture **Network** traffic in DevTools and send it to CyberStrikeAI for AI-assisted security testing. Capabilities are aligned with the Burp Suite plugin, with performance and UX optimized for production scenarios.

---

### Quick start

1. `chrome://extensions/` → Developer mode → **Load unpacked**
2. Select directory: `plugins/browser-extension/cyberstrikeai-browser-extension/`
3. Open the target page → **F12** → top tab **CyberStrikeAI**
4. Fill in Host / Port / Username / Password → **Validate** (first time requests permission to access the server address)
5. Select a captured request on the left → **Send** → view the AI result in **Output**

Click the browser toolbar icon to view **read-only connection status**; all configuration and operations are completed inside the DevTools panel.

---

### Interface overview

```
┌─ Connection bar (collapsible after successful Validate)──────┐
│ Logo │ https://host:port │ Connection settings │ ● OK        │
├─ Action bar ──────────────────────────────────────────────────┤
│ Send │ Latest XHR │ Stop │ Copy │ Clear │ ● Capturing/○ Paused │
│                    XHR/Fetch only │ Debug │ Markdown          │
├──────────────┬───────────────────────────────────────────────┤
│ Test History │ Output │ Request │ Response                    │
│ Captured Req │ Progress + Final Response                     │
└──────────────┴───────────────────────────────────────────────┘
```

| Area | Description |
|------|-------------|
| **Connection bar** | Host, Port, HTTPS, Username, Password, Validate; collapses after success into an `https://host:port` summary |
| **Test History** | Up to 50 Send records; revisit Progress / Final |
| **Captured Requests** | Capture list for the current tab, up to 200 entries, searchable |
| **Output** | Default tab: streaming Progress + Final Response |
| **Request / Response** | View the selected traffic as raw HTTP/1.1-format text |

---

### Feature overview

#### Capture

- **Background hub**: `devtools.js` listens to Network → `service-worker` queue → Panel subscribes
- Default **XHR/Fetch only** (can be disabled to capture more types)
- Static resource URL / MIME **pre-filtering**: response body is not read until it passes the filter
- **● Capturing / ○ Paused**: zero overhead when paused; existing list entries can still be sent
- Per-entry truncation: request body **64KB**, response **4KB**

#### HTTP display and AI Prompt

- **Storage**: raw HAR retained in memory (including HTTP/2 pseudo-headers such as `:method`)
- **Display / Prompt**: normalized to **HTTP/1.1** (consistent with the Burp plugin)

```http
GET /api/foo HTTP/1.1
Host: example.com
Cookie: ...
```

#### Send to CyberStrikeAI

- Dialog selection: **Project / Role / Agent mode** (dynamic API) + test instruction
- Supports **Pi Single**, **Deep**, **Plan-Execute**, **Supervisor**
- **Latest XHR**: one-click select the most recent API request and open the send dialog
- **Stop**: abort local SSE + call server `/api/agent-loop/cancel`

#### Streaming output

- Progress log limit **512KB** (truncated when exceeded)
- **Final Response is not truncated** (for the test currently in progress)
- After switching to a historical run, Final is soft-truncated to **100KB**
- **Markdown**: plain text during streaming; rendered via `requestIdleCallback` after completion; falls back to plain text above **100KB**
- **Copy**: copy the current Request / Response / Final

#### Security and permissions

- Token stored in **chrome.storage.session** (invalidated when the browser closes)
- Saves **`expires_at`** after login; status bar shows **remaining time** (e.g. `OK · 11h 30m left`)
- **No automatic renewal**: after expiry, Validate again (requires Password)
- Local expiry check (30s) + server `/api/auth/validate` probe (same interval; probes immediately when switching back to the panel)
- Shows **cannot reach service** when the service is unreachable; shows **service restarted or token invalid** when the token is invalid after restart
- On **401/403**, automatically clears the token and expands the connection bar
- Proactively validates token validity before Send
- **optional_host_permissions**: granted on demand during Validate
- Permission request is bound directly to the Validate click event and requests only the current CyberStrikeAI service origin; already-authorized addresses do not prompt again

---

### Buttons and options

| Control | Purpose |
|---------|---------|
| **Validate** | Log in and validate Token; click again while in progress to Cancel |
| **Connection settings / Collapse** | Expand or collapse the Host/Port/Username/Password form |
| **Send** | Send the selected capture to CyberStrikeAI |
| **Latest XHR** | Select the most recent XHR/Fetch and Send |
| **Stop** | Stop the current AI stream (local + server) |
| **Clear Output** | Clear Progress / Final for the current run |
| **● Capturing / ○ Paused** | Enable or pause Network capture |
| **XHR/Fetch only** | Capture API-type requests only |
| **Debug events** | Show more SSE events in Progress |
| **Markdown** | Render rich text after Final completes |
| **Clear All** | Clear Test History |
| **Clear** | Clear the current tab capture list |

---

### Data and memory (does not grow unbounded)

| Data | Limit | Location | Cleanup |
|------|-------|----------|---------|
| Captured requests | 200 / tab | Background + Panel memory | Drop oldest when exceeded; manual Clear |
| Tab capture slots | 20 tabs | Background memory | Drop non-current tabs when exceeded |
| Test History | 50 entries | Panel memory | Drop oldest when exceeded; Clear All |
| Progress | 512KB / run | Panel memory | Truncate when exceeded |
| Final (in progress) | No hard limit | Panel memory | — |
| Final (history) | 100KB soft truncation | Panel memory | When switching to another run |
| Config + Token | Tiny | chrome.storage | Manual config change |

- Closing **DevTools** → Panel memory cleared
- Closing the **browser** → Session Token invalidated
- Service Worker reclaimed → Background capture queue cleared

---

### Performance notes

| Scenario | Impact |
|----------|--------|
| DevTools not open | **No impact** (does not listen to Network) |
| DevTools open + capture paused | **Almost no impact** |
| DevTools open + capturing + XHR only | Slight overhead on matching requests only |
| High-traffic SPA | Keep **XHR/Fetch only** enabled; click **Paused** when not needed |

Optimizations implemented: in-memory filter cache, no body reads for static resources, incremental list insertion, search debounce, rAF-throttled streaming UI.

---

### FAQ

**Extension throws `chrome.runtime.connect` undefined after update?**

The old DevTools panel context becomes invalid after the extension reloads. Do this: **close DevTools → reload the extension → open F12 again**.

**Will an expired Token refresh automatically?**

**No automatic renewal** (no refresh token). The extension saves `expires_at` and shows remaining time; it validates with the server every 30s and immediately when switching back to DevTools. The session is cleared after the service restarts, which prompts you to Validate again.

**Status still shows OK after restarting the service?**

Since v0.3.7 it probes `/api/auth/validate` every 30s; unreachable shows a yellow warning, and an invalid token is cleared while the connection bar expands. After reloading the extension, close DevTools and reopen F12.

**Why did Request previously contain `:authority`, `:method`?**

HTTP/2 pseudo-headers. Display and AI Prompt are normalized to HTTP/1.1; the raw HAR is still stored in the in-memory entry.

**Is the localhost CORS error in Console caused by the extension?**

No. That is the page's own request to the local service being blocked by the browser, unrelated to the extension.

**Validate shows `cross-origin request denied`?**

Upgrade and restart the CyberStrikeAI service. Current server versions automatically recognize valid Chrome/Edge extension Origins; you do not need to copy the extension ID or configure a CORS allowlist. The extension still requests browser permission to access the target service address on the first Validate.

**Validate asks for permission to access the CyberStrikeAI service?**

Allow access to the current service address in the browser permission prompt. The extension requests only the configured service origin on demand and does not need all-site access. If no permission prompt appears, reload the extension at `chrome://extensions/`, fully close DevTools, reopen it, and click Validate.

**HTTPS shows cannot connect, but Burp works?**

The Burp plugin trusts self-signed certificates, but a browser extension cannot bypass Chromium's TLS validation. First open the service address in the browser and trust the certificate; for production, use a trusted certificate with SANs covering the service IP/domain.

**Will a large Test History block Captured Requests?**

No. The history area occupies at most **42%** of the sidebar and scrolls internally beyond that; the capture area takes the remaining space.

**Will it slow down web pages?**

No impact during normal browsing (DevTools not open). While debugging, use **Paused** to stop capture completely.

---

### Popup vs DevTools panel

| Location | Purpose |
|----------|---------|
| **DevTools panel** | Connection, Validate, capture, Send, Output (main workspace) |
| **Extension Popup** | Read-only connection status + version number + guidance to open DevTools |

The full configuration form is not duplicated in the Popup, avoiding divergence from the main flow.

---

### Packaging and release

```bash
bash plugins/browser-extension/cyberstrikeai-browser-extension/package.sh
# → dist/cyberstrikeai-browser-extension.zip
```

Icons are generated from the project root `images/logo.png`:

```bash
LOGO="images/logo.png"
ICONS="plugins/browser-extension/cyberstrikeai-browser-extension/icons"
for size in 16 48 128; do
  sips -z $size $size "$LOGO" --out "$ICONS/icon${size}.png"
done
```

---

### Limitations

- Chrome **does not provide** a Network panel context-menu API → use **Latest XHR** + custom list
- Firefox requires temporary loading via `about:debugging`; if `storage.session` is unavailable, Token falls back to `local`
- Cannot one-click jump from the Popup to the specified DevTools panel (Chrome API limitation)

---

### Directory layout

```text
manifest.json                 # MV3 manifest
background/service-worker.js  # capture queue, Panel Port, global toggle
devtools.js                   # Network listener (earliest filtering)
devtools.html
panel/
  panel.html / panel.js / panel.css   # main UI
popup/
  popup.html / popup.js / popup.css   # read-only status
lib/
  auth-session.js     # Token expiry detection and remaining-time display
  api.js              # login, SSE, project/role API
  storage.js          # config + session token + expires_at
  capture.js          # HAR summary, static filtering
  http-normalize.js   # HTTP/2 → HTTP/1.1 display/prompt
  formatter.js        # toPrompt assembly
  markdown.js         # Final Markdown rendering
  catalog-cache.js    # 5-minute project/role cache
  constants.js        # limit constants
icons/                # 16 / 48 / 128
package.sh
```

---

### Comparison with the Burp plugin

| Capability | Burp plugin | Browser extension |
|------------|-------------|-------------------|
| Traffic source | Proxy history | DevTools Network |
| Connection config | In tab | In tab (collapsible) |
| HTTP format | HTTP/1.1 | Display/Prompt normalized to HTTP/1.1 |
| Project/Role/Mode | Send dialog | Send dialog |
| SSE output | Progress + Final | Progress + Final |
| Capture toggle | — | ● Capturing / ○ Paused |

### RBAC username and password

Username is the web login username (default `admin`; custom accounts enter their own username), and Password is that account's password; do not concatenate them as `username:password`. The username is saved locally; the password is not persisted. After changing connection settings or credentials, the old Token is cleared and you must Validate again.

If the UI reports "username cannot be empty" and only has Password, reload the updated extension at `chrome://extensions/`, then fully close and reopen DevTools.

### Authentication regression tests

From the repository root, run `bash scripts/test-plugin-auth.sh` (Node.js and JDK 11+). This tests both clients against local HTTP fixtures, username validation, credential escaping, settings migration, and Burp account-switch invalidation. The script downloads the compile-only Burp API; set `BURP_API_JAR` to an existing JAR for offline use.
