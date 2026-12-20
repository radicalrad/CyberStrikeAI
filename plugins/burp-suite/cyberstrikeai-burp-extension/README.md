## CyberStrikeAI Burp Suite Extension

English | [Chinese](README.zh-CN.md)

### Feature overview

- Configure **Host, Port, Username, Password** in Burp's `CyberStrikeAI` tab
- Click **Validate**:
  - Calls `POST /api/auth/login` to exchange username and password for a Token
  - Calls `GET /api/auth/validate` to verify the Token
  - After successful verification, the Token is stored in plugin memory (valid for this Burp session)
- Right-click any HTTP request → **Send to CyberStrikeAI (stream test)**:
  - Opens a send dialog where you can choose for the **current traffic**:
    - **Project** (`GET /api/projects`, binds `projectId` when creating a new conversation)
    - **Role** (`GET /api/roles`)
    - **Agent mode** (Pi Single / Deep / Plan-Execute / Supervisor, selected per run and remembers the last value)
    - **Test instruction** (editable prompt prefix)
  - Selections remember the last values, making it easy to test similar traffic consecutively
- **Test history sidebar (searchable)**: every send adds a record for easy review and comparison
- **Output pane**: `Progress` (collapsible) + `Final Response` (main area)
- **Markdown rendering**: final output can be rendered as rich text in the Output main area (toggleable)
- **Request / Response review**: right-side tabs let you view the captured raw request/response for that run
- **Stop cancel**: once a task creates a conversation, it can call `/api/agent-loop/cancel` to stop the current conversation task

### Build (no Gradle/Maven dependency, recommended)

> For regular users: you should distribute the **prebuilt jar** directly; users load it in Burp and **do not need to compile**.

#### Option A (recommended, universal): Build with Maven (no need to know where Burp is located)

Suitable for: developers/CI packaging once and distributing to all users.

Requirements:

- JDK 11+
- Maven (downloads the `burp-extender-api` dependency from Maven Central)

Build and package:

```bash
cd plugins/burp-suite/cyberstrikeai-burp-extension
./build-mvn.sh
```

Artifact:

- `dist/cyberstrikeai-burp-extension.jar`

#### Option B (offline): Pure JDK build (requires Burp's API jar)

- JDK 11+
- Burp Extender API jar (from your Burp installation directory)

#### Steps

1) Create `lib/` in the plugin directory and copy `burp-extender-api.jar` into it:

```bash
cd plugins/burp-suite/cyberstrikeai-burp-extension
mkdir -p lib
# Copy the API jar bundled with Burp here, for example:
# cp "/path/to/burp-extender-api.jar" lib/
```

2) Build and package in one step:

```bash
cd plugins/burp-suite/cyberstrikeai-burp-extension
./build.sh
```

Artifact:

- `dist/cyberstrikeai-burp-extension.jar`

#### Option C: Gradle (optional)

If you already have Gradle available, you can still use `build.gradle` to build.

### Load in Burp Suite

- Burp Suite → **Extensions** → **Installed** → **Add**
- Extension type: **Java**
- Select `dist/cyberstrikeai-burp-extension.jar`

### Usage

1) Open the Burp top tab `CyberStrikeAI`
2) Fill in:
   - **Host**: e.g. `127.0.0.1`
   - **Port**: e.g. `8080`
   - **HTTPS**: checked by default (matches `tls_enabled` / self-signed certificates in `config.yaml`); the plugin automatically trusts local self-signed certificates, no import required
   - **Username**: web login username, default `admin`; custom accounts enter their own username
   - **Password**: web login password for that account; do not concatenate the username
3) Click **Validate**
   - Success: status shows `OK (token saved)`
   - Failure: status shows the error reason (e.g. wrong password, service unreachable, 401/403, etc.)
4) Select an HTTP message in Burp's Proxy/HTTP history/Repeater or other lists
5) Right-click → **Send to CyberStrikeAI (stream test)**
6) In the dialog, select **Project, Role, Agent mode** as needed, edit the test instruction, and click OK
7) After each send, a "test record" (request title + mode/role + status) appears on the left side of the `CyberStrikeAI` tab; click the record to view that run's streaming output on the right

After changing connection settings or credentials, click **Validate** again. The password is kept only in the current UI and is not persisted.

### FAQ (troubleshooting)

- **Prompt says "username cannot be empty", but the UI only has Password**
  - The old plugin does not support RBAC login. Rebuild and load a JAR containing the Username field; editing the source code does not update the already-loaded old JAR.

- **Validate fails / 401**
  - Confirm the username and password match web login
  - Confirm the IP/port is reachable (e.g. the browser can open `https://IP:PORT/`)
  - Check **HTTPS** when TLS is enabled on the server (checked by default); self-signed certificates do not need manual import
  - If still deployed over plain HTTP, uncheck **HTTPS**

- **Selecting Multi Agent reports "multi-agent not enabled"**
  - The server must enable `multi_agent.enabled: true` in `config.yaml`
  - And restart the service (or enable it through your project's dynamic config apply flow)

- **No streaming output after right-click send**
  - First confirm Validate succeeded (Token obtained)
  - Confirm Burp can reach CyberStrikeAI (network/proxy/firewall)
  - The server streaming endpoint is SSE; the plugin parses `data: {json}` lines; middleware buffering may affect real-time delivery

### RBAC login

Use the same username and password as the web UI. Username defaults to `admin`; enter your own username for a custom account. Changing connection settings or credentials clears the cached token and requires Validate again. Passwords are not persisted.

If the server reports a missing username and the plugin only has Password, rebuild and reload the JAR with the Username field. Entering `username:password` in Password does not work.

### Authentication regression tests

From the repository root, run `bash scripts/test-plugin-auth.sh` (Node.js and JDK 11+). This tests both clients against local HTTP fixtures, username validation, credential escaping, settings migration, and Burp account-switch invalidation. The script downloads the compile-only Burp API; set `BURP_API_JAR` to an existing JAR for offline use.
