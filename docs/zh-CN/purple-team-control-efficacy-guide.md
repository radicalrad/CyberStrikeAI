# 紫队控制有效性与 ATT&CK 遥测 — 用户指南

[English](../en-US/purple-team-control-efficacy-guide.md) | [规范说明](../en-US/purple-team-control-efficacy.md) | [实操演练](../en-US/purple-team-control-efficacy-walkthrough.md) | [文档首页](../README.md)

本指南说明如何在 CyberStrikeAI 深度测评中使用可选的紫队控制有效性插件/扩展。该插件作为可选核心扩展内置于 CyberStrikeAI——无需安装单独的 Plugin Hub 容器或额外服务。它可将入站 SIEM、EDR 和 WAF Webhook 告警与探索图边、MITRE ATT&CK 技术、告警触发状态以及驻留时间差进行关联。

> 该功能默认禁用。禁用时，测评行为和探索图保持不变。

## 1. 功能概述

该扩展回答了仅凭攻击证据无法回答的紫队问题：

- **测评做了什么？** 确定性规则和手动观察记录会为执行回执标记经过校验的 MITRE ATT&CK Enterprise 技术。
- **控制是否触发？** 经过身份验证的入站 Webhook 会规范化来自 SIEM、EDR 或 WAF 工具的告警事件，并将其关联到唯一一条执行边。
- **触发速度有多快？** 第一条关联的 `fired`/`resolved` 告警会生成相对于技术动作开始时间的驻留时间差。
- **缺口在哪里？** 边、**控制有效性**标签页和报告会显示 `fired`、`missed`、`pending`、`suppressed`、`not_monitored` 以及汇总后的 `partial` 状态，并明确说明覆盖范围限制。

该功能**不会**发送出站 Webhook、执行 SOAR 动作，也不会在提供方未报告 `disposition` 时宣称某项控制已阻断操作。模型绝不会判定告警是否触发或漏报。

## 2. 启用扩展

在 `config.yaml` 中添加或更新顶层 `purple_team` 配置段（参见 [config.example.yaml](../../config.example.yaml) 和[配置参考](../en-US/configuration.md)）：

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

| 设置 | 默认值 | 含义 |
| --- | --- | --- |
| `enabled` | `false` | 来源管理、Webhook 接入以及图/报告遥测增强的全局总开关。 |
| `retention_days` | `30` | 规范化告警事件保留天数，1–365 天。清理在启动时和事件接入期间运行。 |
| `correlation_grace_seconds` | `120` | 执行结束后的等待时间，超过后已覆盖的观察记录才可变为 `missed`，1–3600。 |
| `clock_skew_seconds` | `60` | 关联时允许的动作时间戳与告警 `fired_at` 之间的时钟偏差，1–3600。 |
| `max_events_per_assessment` | `5000` | 每次测评存储的告警事件上限；超出的新事件返回 HTTP 429。 |
| `webhook_max_body_bytes` | `262144` | 入站 Webhook 请求体最大大小，1 KiB–2 MiB。 |
| `webhook_rate_limit_per_minute` | `120` | 每个来源的 Webhook 速率限制（以及基于 IP 的请求限制），1–10000。 |

如果部署环境不支持热应用配置，请在修改 `config.yaml` 后重启 CyberStrikeAI。禁用时，`GET /api/deep-assessments/:id/telemetry` 返回 `"enabled": false`，Webhook 路由返回 404，来源变更操作返回 403。

使用该功能的前提条件：

- 一个深度测评，其中至少包含一个已执行且需要评估的意图/回执。
- 一个现有的 CyberStrikeAI RBAC 账号，具备 `assessments:read` 权限以查看遥测，具备 `assessments:write` 权限以管理来源、添加观察记录或关联告警。
- SIEM/EDR/WAF（或测试客户端）能够通过网络访问 CyberStrikeAI 服务器的入站 Webhook 端点。
- 明确决定每个来源声明覆盖的范围。这对于得出有意义的 `missed` 结果至关重要。

## 3. 工作台快速开始

1. 在**深度测评**中打开目标深度测评。
2. 打开**控制有效性**标签页。如果总开关已关闭，该标签页会显示禁用说明，且不提供来源管理操作。
3. 点击**添加来源**：
   - **名称**：便于识别的标签，例如 `Production WAF`。
   - **来源类型**：`SIEM`、`EDR` 或 `WAF`。
   - **覆盖范围**：选择**全部测评资产**或**指定资产**，并输入资产 ID（以逗号或换行分隔）。
4. 点击**创建来源**。从**一次性 Webhook 凭据**对话框中复制凭据：
   - **Bearer 令牌**
   - **签名密钥**
   - **Webhook 路径**，例如 `/api/webhooks/deep-assessments/tsrc:...`
5. 配置你的安全工具或转发规则，使用[第 5 节](#5-向-webhook-发送告警)中的请求头，将 JSON 告警 `POST` 到 `https://<your-csai-host><webhook-path>`。
6. 运行或继续测评。在**控制有效性**标签页中检查：
   - **遥测摘要**中的计数和状态分布。
   - **ATT&CK 覆盖**行，包含技术、战术、状态、观察数、驻留时间差、处置结果和状态分布。
   - **告警事件**和未匹配收件箱。
   - 测评中回执对应的**技术观察**。
7. 启用**控制覆盖层**后查看**探索图**，并打开测评报告查看生成的控制有效性章节。

来源管理操作需要 `assessments:write` 权限；已归档的测评的遥测变更操作为只读。

## 4. 来源、凭据与覆盖范围

### 来源类型与适配器

首个版本提供**通用 Webhook**适配器（`adapter: "generic"`）。来源类型为以下之一：

- `siem` — 告警或关联平台事件。
- `edr` — 端点检测/响应事件。
- `waf` — Web 应用防火墙事件。

来源类型是显示在界面中并可用于事件摘要的分类；它不会自动限制哪些观察记录被视为已覆盖。覆盖范围由来源的显式覆盖声明控制。

### 一次性凭据与轮换

创建或轮换来源时，令牌和签名密钥只会返回**一次**，并带有 `Cache-Control: no-store`。服务器仅存储 SHA-256 令牌哈希和加密后的签名密钥。列出来源和读取摘要时绝不会返回任一凭据。

- **轮换凭据**：生成新的令牌和签名密钥；旧凭据立即失效。
- **禁用**：停止 Webhook 身份验证，并将该来源排除在覆盖/状态评估之外；已存储的事件保留。
- **删除**：移除该来源、其存储的事件以及由这些事件创建的关联；其 Webhook 凭据立即失效。
- **本地测试**：针对该来源校验示例告警信封，不会发出出站请求或存储事件。

如果令牌可能已泄露，请立即轮换该来源并更新 SIEM/EDR/WAF 配置。

### 显式覆盖是判定 `missed` 的必要条件

没有具备显式覆盖的已启用来源时，状态为 `not_monitored`，而非 `missed`。覆盖范围在创建或更新来源时配置：

```json
{"mode": "all"}
```

或：

```json
{"mode": "assets", "asset_ids": ["asset-uuid-1", "asset-uuid-2"]}
```

对于 `assets` 模式，覆盖范围会匹配**意图步骤锚定的 `asset_ids`**。如果某个步骤没有锚定资产，或其锚定资产与来源覆盖列表无交集，则该步骤上的观察记录不被该来源覆盖。`all` 覆盖测评中的每一个步骤。

> 仅针对该控制实际预期能够观测到的动作声明覆盖范围。例如，为 WAF 声明 `mode: "all"` 意味着该 WAF 被视为该测评中每个技术动作的预期来源，包括它可能无法看到的主机或网络动作。如果情况并非如此，请使用特定资产覆盖或拆分来源。

如果通过 API 省略 `coverage`，其默认为空的 `{"mode":"assets","asset_ids":[]}` 声明——有意不设为 `all`。

### 可选的规则到技术映射

提供方通常不包含 MITRE ATT&CK ID。在创建或更新来源时添加可选的 `mapping`：

```json
{
  "rule_techniques": {
    "waf-942100": ["T1190"],
    "Port scan detected": ["T1046"]
  },
  "default_techniques": ["T1046"]
}
```

该映射仅在传入事件没有 `techniques` 列表时生效。解析器依次检查规则 ID、规则名称，然后检查 `default_techniques`。所有引用的技术 ID 都必须存在于内嵌的 MITRE ATT&CK Enterprise 目录中（撰写本文时为 706 项技术）。

## 5. 向 Webhook 发送告警

### 端点与身份验证

```text
POST https://<your-csai-host>/api/webhooks/deep-assessments/:sourceId
```

必需的身份验证请求头（以下之一）：

```http
Authorization: Bearer <token>
```

或：

```http
X-CSAI-Webhook-Token: <token>
```

推荐的可选 HMAC 签名请求头：

```http
X-CSAI-Timestamp: <unix-seconds>
X-CSAI-Signature: sha256=<hmac-sha256-hex>
```

当任一签名请求头存在时，两者均为必需。签名为：

```text
HMAC-SHA256(key = signing_secret, message = "<timestamp>.<exact raw request body>")
```

时间戳必须与服务器时间相差不超过 5 分钟，以防止重放。Bearer 令牌始终必需；接受仅携带令牌的请求，但生产环境集成强烈建议使用 HMAC 签名。请求必须为 `POST`；请求体受 `webhook_max_body_bytes` 限制；未知 JSON 字段会被拒绝。

### 规范化告警信封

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

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `status` | 是 | `fired`、`resolved` 或 `suppressed`。在状态判定上，`fired` 和 `resolved` 均计为已触发告警；`suppressed` 表示仅存在已抑制告警的观察记录。 |
| `external_id` | 建议 | 提供方告警 ID。重复更新会按 `(source, external_id)` 去重；更新时会保留先前已存储但本次省略的字段。没有 `external_id` 时，原始请求体的 SHA-256 作为去重键。 |
| `disposition` | 否 | `blocked`、`detected`、`allowed` 或 `unknown`（默认）。由提供方报告；CyberStrikeAI 不会自行推断。 |
| `severity` | 否 | 简短标签，例如 `high`（最多 32 个字符）。 |
| `rule` | 否 | `{ "id", "name" }`，两者均最多 240 个字符。用于显示和来源映射。 |
| `techniques` | 否 | 经过校验的 MITRE ATT&CK Enterprise ID（最多 32 个）。未知或格式错误的 ID 会被拒绝并返回 HTTP 400。 |
| `observables` | 否 | `asset_id`、`host`、`ip`、`url`、`path`、`user`、`process`。存在时，资产/主机/IP/URL 值用于目标匹配。 |
| `message` | 否 | 人类可读的详细信息，经控制字符清理后最多 4000 个字符。已知测评凭据在存储前会被脱敏。 |
| `fired_at` | 否 | RFC 3339 时间戳。省略时使用服务器接收时间。不得早于 2000-01-01，也不得超过未来 24 小时。 |

重复的 `resolved` 或 `suppressed` 事件应使用相同的 `external_id` 并携带新的 `status`；省略的元数据和原始 `fired_at` 会保留。

### HMAC 示例（curl）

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

成功接入会返回 HTTP 200，并包含事件 ID、状态和匹配到的观察关联数量：

```json
{"accepted":true,"event_id":"tevt:...","status":"fired","linked":1}
```

如果 `linked` 为 `0`，该事件会存储在未匹配收件箱中；参见[第 7 节](#7-审查结果与管理关联)。

## 6. 技术、状态与驻留时间的推导方式

### 确定性的技术观察

当测评调用完成（或核对）时，服务器会根据显式的高置信度规则记录经过校验的技术观察：

| 规则 | 技术 |
| --- | --- |
| `nmap`, `masscan`, `rustscan`, `naabu`, `zmap`, `unicornscan` | `T1046` 网络服务发现 |
| `nuclei`, `nikto`, `wpscan`, `openvas`, `nessus`, `acunetix` | `T1595.002` 漏洞扫描 |
| `ffuf`, `gobuster`, `feroxbuster`, `dirsearch`, `dirb`, `wfuzz` | `T1595.003` 字典扫描 |
| `sqlmap` | `T1190` 利用面向公众的应用 |
| `hydra`, `medusa`, `patator`, `kerbrute` | `T1110` 暴力破解 |
| `mimikatz`, `secretsdump`, `lsassy`, `pypykatz`, `procdump` | `T1003` 操作系统凭据转储 |
| `evil-winrm`, `psexec`, `smbexec`, `wmiexec`, `xfreerdp`, `sshpass` | `T1021` 远程服务 |
| 运行 `whoami` / `id` 的 Shell 工具 | `T1033` 系统所有者/用户发现 |
| 运行 `uname`, `systeminfo`, `hostname`, `lsb_release` 的 Shell 工具 | `T1082` 系统信息发现 |
| 读取 `/etc/passwd` 或 `/etc/shadow` 的 Shell 工具 | `T1003.008` `/etc/passwd` 和 `/etc/shadow` |
| 运行 `net user` / `net localgroup` / `net group` / `whoami /groups` 的 Shell 工具 | `T1069` 权限组发现 |

通用 HTTP 请求不会被猜测为 ATT&CK 技术。你可以使用有效的技术 ID 以及现有的步骤 ID 和调用/回执 ID，通过**添加观察记录**（需要 `assessments:write`）添加手动观察。手动观察以来源依据 `manual` 存储。

### 告警状态值

| 状态 | 含义 |
| --- | --- |
| `fired` | 存在至少一条来自已启用来源的已关联 `fired`/`resolved` 告警。 |
| `suppressed` | 仅存在已关联的 `suppressed` 告警，且未关联任何 `fired`/`resolved` 告警。 |
| `not_monitored` | 没有任何已启用来源显式覆盖该观察记录所属步骤的资产。 |
| `pending` | 存在覆盖该观察的已启用来源，尚未关联告警，且执行窗口仍开放或宽限期尚未结束。 |
| `missed` | 存在覆盖该观察的已启用来源，且执行已在宽限期之后结束，但没有关联的已触发告警。 |
| `partial` | 当同一技术存在混合状态时，边/覆盖的聚合状态。 |

当边/覆盖行同时包含已触发和漏报的技术时，其状态可以为 `partial`。在 `missed` 评估之后关联的迟到告警会自动将推导状态升级为 `fired`，因为状态是根据已存储的关联和时间戳推导的。状态绝不会被存储为永久性的模型结论。

`disposition` 会在已关联的触发告警之间聚合，优先级为 `blocked` 高于 `detected`，高于 `allowed`，高于 `unknown`。

### 驻留时间差

对于最早关联的 `fired`/`resolved` 告警：

```text
dwell_delta_ms = first_correlated_alert.fired_at - technique_observation.started_at
```

结果以毫秒、秒或分/秒显示。当提供方时钟在配置的偏差容差内报告的时间略早于动作开始时间时，可能出现负值；应将其视为提前告警，而非防护生效的证明。执行时间戳取自测评调用开始时间（或回执/手动观察的开始时间）。

### 关联规则与歧义处理

对于传入告警，自动关联会考虑满足以下条件的观察记录：

1. 属于该测评；如果事件提供了 `techniques` 列表，则需与之匹配。
2. 落在执行窗口内：动作开始时间减去 `clock_skew_seconds`，至动作结束时间加上 `correlation_grace_seconds` 再加上 `clock_skew_seconds`。仍在运行/结果不确定的调用使用服务器时间作为开放的上界。
3. 当提供 `asset_id`、`host`、`ip` 或 `url` 时，与事件的目标可观测对象匹配。匹配会检查步骤锚定的资产（资产 ID、主机/域名、IP；URL 会解析其主机）。如果这些目标字段均未提供，则仍应用时间与技术匹配。
4. 解析到恰好**一条**执行边（`step_id` + `call_id`）。如果候选跨越多个调用/边，该事件保持未匹配以供人工复核。

自动关联绝不会在存在歧义的候选之间猜测单一边。处于不同时间窗口或目标可观测对象不匹配的告警同样保持未匹配。

## 7. 审查结果与管理关联

### 控制有效性标签页

- **遥测摘要**：已配置来源、已启用数量、事件、未匹配告警、观察记录、关联、平均驻留时间差以及状态分布。
- **遥测来源**：添加、启用/禁用、轮换凭据、删除或运行本地校验测试。
- **ATT&CK 覆盖**：按技术列出的行，包含战术、聚合状态、观察数、最小驻留时间差、处置结果和状态分布。
- **告警事件**：默认选中**仅未匹配**；关闭后可查看所有已存储事件，并可按事件状态或来源筛选。每条事件显示来源/类型、外部 ID、规则 ID/名称、技术、状态、处置结果、触发时间、脱敏消息和关联。
- **技术观察**：规则/手动观察记录，包含步骤、调用/回执 ID、来源依据、状态、驻留时间差、覆盖来源和关联告警。使用**添加观察记录**可手动标记回执。

### 手动关联与解除关联

1. 在**告警事件**中找到该告警（默认启用**仅未匹配**）。
2. 点击**关联**。
3. 选择：
   - **已有观察记录**并选择一条观察记录，或
   - **新建观察记录**，并输入**步骤 ID**（意图 ID）、**调用 ID**（回执 ID）和有效的**技术 ID**（例如 `T1046`）。这会创建一条手动观察记录，并在一步中将事件关联到该记录。
4. 点击**关联告警**。该事件会从未匹配收件箱中移除，并可在观察记录列表中查看。
5. 如需更正关联，请在告警行或观察记录行上点击**解除关联**。

步骤 ID 显示在**意图**标签页和回执行中；调用/回执 ID 显示在**执行回执**标签页中。所有手动关联和解除关联操作都会记录操作用户的审计日志。

### 探索图覆盖层

1. 打开**探索图**。
2. 在**图谱视图**中选择**主链路**或**执行记录**。默认的**关系图**视图以 DAG 阅读器形式渲染，不显示边覆盖层样式；适用时节点详情仍会显示遥测信息。
3. 确保**控制覆盖层**已开启。图例显示**已触发**、**漏报**、**待定**、**已抑制**、**部分**和**未监控**对应的边颜色与线型。
4. 选择一个回执或步骤节点。节点详情面板包含**控制有效性**区域，展示聚合状态、驻留时间差、技术标签、观察记录，以及带有**自动匹配**或**手动关联**标签的关联告警。
5. 直接执行边（`step --executes--> receipt`）携带实际的技术观察。证据边和规划边显示标记为汇总（rolled up）的汇总遥测；归档/分页投影会以确定性方式合并技术、状态、驻留时间差、来源和告警计数。
6. 在启用覆盖层的情况下导出 PNG 或 SVG，即可在图像中包含遥测标签和虚线样式。

### 测评报告

从**报告**标签页下载 Markdown 报告。当功能已启用且存在数据时，报告包含**控制有效性与 ATT&CK 遥测**章节，其中包括：

- 显式覆盖说明，
- 状态计数（`not_monitored`、`pending`、`fired`、`missed`、`suppressed`、`partial`），
- 按技术列出的行，包含 ID、标题、战术、状态、观察数、驻留时间差和处置结果，
- 未匹配告警数。

报告以任务输出语言（或请求的 `lang` 参数）生成；当功能已禁用或没有可报告内容时，将省略该章节。

## 8. API 摘要

所有管理端点都需要已认证会话，具备 `assessments:read`（GET）或 `assessments:write`（变更操作）权限，并拥有对该测评资源的访问权限。模式定义参见 [API 参考](../en-US/api-reference.md) 以及应用内 OpenAPI 规范（`GET /api/openapi/spec`）。

| 端点 | 用途 |
| --- | --- |
| `GET /api/deep-assessments/:id/telemetry` | 功能状态、来源、计数、状态分布、覆盖行。 |
| `GET /api/deep-assessments/:id/telemetry/sources` | 列出来源（不含密钥）。 |
| `POST /api/deep-assessments/:id/telemetry/sources` | 创建来源；一次性返回 `token`、`signing_secret`、`webhook_path`。 |
| `PUT /api/deep-assessments/:id/telemetry/sources/:sourceId` | 更新 name/kind/adapter/enabled/coverage/mapping。 |
| `DELETE /api/deep-assessments/:id/telemetry/sources/:sourceId` | 删除来源、其事件及其关联。 |
| `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/rotate` | 轮换凭据；一次性返回新密钥。 |
| `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/test` | 校验本地示例，不接入数据也不发出出站调用。 |
| `GET /api/deep-assessments/:id/telemetry/events` | 告警列表；筛选参数 `unmatched`、`status`、`source_id`、`technique`、`offset`、`limit`。 |
| `GET /api/deep-assessments/:id/telemetry/observations` | 观察记录列表；`POST` 添加手动观察记录，参数为 `step_id`、`call_id`、`technique_id`。 |
| `POST /api/deep-assessments/:id/telemetry/events/:eventId/link` | 将事件关联到 `observation_id` 或 `{step_id, call_id, technique_id}`。 |
| `DELETE /api/deep-assessments/:id/telemetry/links/:linkId` | 移除一条关联链接。 |
| `GET /api/deep-assessments/:id/telemetry/coverage` | 覆盖矩阵、状态计数、平均驻留时间、未匹配计数。 |
| `POST /api/webhooks/deep-assessments/:sourceId` | 公共入站 Webhook；Bearer 令牌加可选 HMAC 请求头。 |

创建来源示例（管理 API）：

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

响应包含来源对象以及一次性的 `token`、`signing_secret` 和 `webhook_path`。

## 9. 安全、隐私与数据处理

- **不存储原始告警负载。** 仅保留规范化字段（规则、技术、可观测对象、脱敏消息、状态、处置结果、时间）以及 SHA-256 摘要和字节数。原始请求体不会写入常规日志。
- **密钥**：Bearer 令牌以 SHA-256 哈希存储；签名密钥使用部署环境的凭据加密密钥加密。凭据响应会设置 `Cache-Control: no-store`。列出来源绝不会返回密钥。
- **密钥脱敏**：已知的测评凭据在持久化之前会从存储的消息、规则、外部 ID 和可观测对象文本字段中清除。
- **入站端点**：令牌验证和按来源限流在分配请求体之前进行。请求体大小有上限。HMAC 时间戳具有 5 分钟重放窗口。该端点参与维护门控并校验严格的 JSON。
- **RBAC 与 CSRF**：管理端点沿用现有的测评权限和资源范围。基于 Cookie 认证的变更操作会强制进行同源检查。已归档的测评无法变更遥测来源、观察记录或关联。
- **提示词注入边界**：告警字段属于不可信数据，不会输入规划循环。模型无法断言告警状态或更改关联。遥测由已存储的证据和时间戳推导得出。
- **保留期限**：规范化事件按 `retention_days` 过期；清理会在启动时和事件接入期间运行。删除测评会级联删除来源、事件、观察记录、关联和冷状态。删除来源会级联删除其事件和关联。
- **无外部调用**：本地来源测试校验不发出出站请求。该扩展不会向外部系统发送告警或执行遏制操作。

## 10. 故障排除

| 症状 | 可能原因与解决方法 |
| --- | --- |
| 标签页显示「遥测关联已禁用」 | `purple_team.enabled` 为 false。在 `config.yaml` 中启用并重启/应用配置。 |
| Webhook 返回 404 | 功能已禁用（端点有意隐藏）。启用 `purple_team.enabled`。 |
| Webhook 返回 401 | 缺少或错误的 Bearer 令牌；来源已禁用或删除；HMAC 签名错误；使用签名时缺少时间戳；时间戳早于或晚于 5 分钟窗口。 |
| Webhook 返回 400 | JSON 无效、存在未知 JSON 字段、`status`/`disposition`/`fired_at` 无效，或 ATT&CK 技术 ID 未知。检查错误响应体和来源表中的 `last_error`。 |
| Webhook 返回 403 | 缺少 `assessments:write` 的管理调用（或功能已禁用时的管理端点）。 |
| Webhook 返回 409 | 测评已归档。请先恢复测评，再进行遥测接入/管理。 |
| Webhook 返回 413 | 请求体超过 `webhook_max_body_bytes`（在 1 KiB–2 MiB 范围内调高限制或减小负载）。 |
| Webhook 返回 429 | 达到按来源/按 IP 的速率限制或 `max_events_per_assessment` 上限。降低事件量或调高配置的限制。 |
| 事件已接受但 `linked: 0` | 名称存在歧义、时间超出窗口/宽限期/偏差范围、目标可观测对象与锚定步骤资产不匹配，或技术不匹配。可手动使用**关联**，或调整时间/可观测对象/覆盖范围。 |
| 技术观察列表为空 | 测评中没有与内置规则匹配的已完成/已核对回执。请为该回执添加手动观察记录。 |
| 覆盖行显示 `not_monitored` | 没有已启用来源显式覆盖该步骤的锚定资产。编辑覆盖范围或创建来源。 |
| 覆盖行显示 `pending` | 调用仍在运行/结果不确定，或 `correlation_grace_seconds` 尚未结束。请等待，或为实验环境调低宽限设置。 |
| 覆盖行显示 `missed` | 已声明显式覆盖，且窗口已关闭但没有关联的已触发告警。确认该控制/动作确实应当被覆盖，或关联一条迟到告警。 |
| 图没有覆盖层或图例 | 功能已禁用、没有任何边的遥测，或当前处于**关系图**视图。切换到**主链路**或**执行记录**并启用**控制覆盖层**。 |
| 报告没有遥测章节 | 功能已禁用，或没有覆盖行且没有未匹配告警。 |

## 11. 相关文档

- [规范与设计](../en-US/purple-team-control-efficacy.md)
- [实操演练](../en-US/purple-team-control-efficacy-walkthrough.md)
- [配置参考](../en-US/configuration.md)
- [API 参考](../en-US/api-reference.md)
- [深度测评用户指南](../en-US/deep-assessments.md)
