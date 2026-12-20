# 紫队控制效能与 ATT&CK 遥测关联

本文档说明可选的深度测评扩展，用于将 SIEM、EDR 和 WAF 告警 Webhook 与探索图边、MITRE ATT&CK 技术以及停留时间差进行关联。

面向使用者的操作说明见[用户指南](../en-US/purple-team-control-efficacy-guide.md)与[实操演练](../en-US/purple-team-control-efficacy-walkthrough.md)。

## 目标

- 使用由回执证据和已校验分类 ID 推导出的离线校验 MITRE ATT&CK 技术，为探索图边添加标签。
- 接受按测评限定的可选入站 SIEM/EDR/WAF Webhook，并具备身份验证、重放防护、速率限制和有界负载。
- 确定性地将告警关联到执行边，并展示告警触发状态、上报时的防护处置以及停留时间差。
- 在工作台、图叠加层和测评报告中展示控制效能覆盖情况。
- 默认保持禁用，并保留现有的图视图、冷归档、证据完整性和四语言英语优先本地化。

## 非目标

- 不提供出站 Webhook、SOAR 动作或自动遏制。
- 默认不保留原始 Webhook 负载。仅存储规范化字段、脱敏消息文本和 SHA-256 摘要。
- 不由模型生成告警真相。LLM 不得将告警标记为已触发、漏报或已抑制。
- 首个版本不引入新的外部数据库、队列或厂商 SDK 依赖。优先提供通用规范化 Webhook 信封和适配器边界。

## 配置

新增可选顶层 `purple_team` 配置段，默认禁用：

```yaml
purple_team:
  enabled: false
  retention_days: 30
  correlation_grace_seconds: 120
  clock_skew_seconds: 60
  max_events_per_assessment: 5000
  webhook_max_body_bytes: 262144
  webhook_rate_limit_per_minute: 120
```

`enabled` 是来源管理、数据接入和图遥测增强的全局总开关。必须配置按测评限定的来源才能采集任何数据。

## 数据模型

`internal/database/schemas/application.sql` 中的新表：

- `deep_assessment_telemetry_sources`：按测评的来源配置。存储类型（`siem`、`edr`、`waf`）、适配器（`generic`）、显示名称、SHA-256 令牌哈希、加密签名密钥、显式覆盖声明、规则/技术字段映射、启用标志、创建者、时间戳、最后事件时间和最后错误。密钥仅在创建/轮换时返回一次。
- `deep_assessment_telemetry_events`：规范化告警事件，包含来源、外部 ID、去重键、状态（`fired`、`resolved`、`suppressed`）、可选处置（`blocked`、`detected`、`allowed`、`unknown`）、严重程度、规则 ID/名称、技术 ID、可观测字段、脱敏消息、触发时间、接收时间、原始 SHA-256 和原始字节数。按来源和去重键唯一；重复的外部 ID 会更新现有事件。
- `deep_assessment_technique_observations`：绑定到 `task_id`、`step_id`、`call_id` 的技术观察，包含来源（`rule`、`agent`、`manual`、`alert`）、置信度、开始/结束时间、证据 JSON 和创建时间。
- `deep_assessment_alert_links`：遥测事件与技术观察之间的关联，包含关联方式（`auto` 或 `manual`）、原因、操作者和创建时间。按事件和观察唯一。

`deep_assessment_calls` 新增 `started_at` 和 `finished_at` 列，由 `BeginCall` 和 `finishCall` 填充；现有行可能为空，并按保守方式处理。

## ATT&CK 技术标记

- 复用 `internal/knowledge/taxonomy`（`attack.json`）。在存储前针对内嵌的 MITRE ATT&CK Enterprise 目录校验每个技术 ID。
- 根据显式工具/参数规则，从成功或失败的工具回执中推导确定性的规则观察。高置信度示例：端口扫描器（`nmap`、`masscan`、`rustscan`、`naabu`）→ `T1046`；漏洞扫描器（`nuclei`、`nikto`、`wpscan`）→ `T1595.002`；暴力破解工具（`hydra`、`medusa`、`patator`、`kerbrute`）→ `T1110`；`sqlmap` → `T1190`；凭据转储工具 → `T1003`；常见 Shell 发现命令 → `T1033`/`T1082`。
- 可通过 API 添加带校验技术 ID 的手动观察。
- 提供方告警技术必须是有效的目录 ID。Webhook 会拒绝未知或格式错误的 ID。当提供方不包含 ATT&CK 元数据时，来源级 `mapping` 可将规则 ID/名称或默认规则映射到技术 ID。

## 告警状态与停留时间

对于每个技术观察，基于其关联事件、来源覆盖情况和配置的宽限窗口推导状态：

| 状态 | 含义 |
| --- | --- |
| `not_monitored` | 没有启用的且具有显式覆盖的来源适用于该观察 |
| `pending` | 关联窗口仍处于开放状态 |
| `fired` | 至少存在一条已关联的 fired/resolved 告警 |
| `missed` | 窗口在显式覆盖下关闭且没有 fired 告警 |
| `suppressed` | 仅关联了 suppressed 告警 |
| `partial` | 边上混合技术结果的聚合状态 |

仅当启用的来源明确声明覆盖该观察范围时，缺少告警才计为 `missed`。覆盖配置为 `{"mode":"all"}` 或 `{"mode":"assets","asset_ids":[...]}`，并与步骤的锚定资产匹配。

停留时间差为 `first linked fired/resolved event.fired_at - observation.started_at`，单位为毫秒。超出时钟偏差窗口的事件不会自动关联。在 `missed` 评估之后到达的迟到告警会自动将推导状态升级为 `fired`，因为状态始终根据已存储的关联和当前时间计算。

执行边（`step --executes--> receipt`）携带直接遥测。证据边从其目标/来源步骤继承遥测；规划与依赖边接收标记为 `rolled_up: true` 的确定性汇总。摘要、归档和分页视图中的投影/合并边会以确定性方式聚合技术、状态、停留时间差、来源和计数。

## Webhook 接入与安全

端点：`POST /api/webhooks/deep-assessments/:sourceId`

- 挂载在公共 API 组上，使用专用速率限制器，位于会话认证之外。
- 需要 `Authorization: Bearer <token>` 或 `X-CSAI-Webhook-Token: <token>`，并以常量时间与存储的哈希进行校验。
- 可选 HMAC-SHA256 签名使用 `X-CSAI-Signature: sha256=<hex>`，覆盖 `<X-CSAI-Timestamp>.<raw body>`；提供 `X-CSAI-Timestamp` 时具有 300 秒重放窗口；密钥使用现有数据库密钥加密存储。
- 请求体大小受 `webhook_max_body_bytes` 限制。JSON 字段有长度限制并经过清理。原始负载绝不记录或存储；仅保留 SHA-256 摘要和字节数。
- 通用信封：

```json
{
  "external_id": "alert-42",
  "status": "fired",
  "disposition": "blocked",
  "severity": "high",
  "rule": {"id": "waf-942100", "name": "SQL injection"},
  "techniques": ["T1190"],
  "observables": {"asset_id": "asset-1", "host": "app.example.test", "ip": "10.0.0.5", "url": "https://app.example.test/login", "path": "/login", "user": "alice", "process": "sqlmap"},
  "message": "Request blocked by WAF",
  "fired_at": "2026-12-20T10:00:00Z"
}
```

- 仅当时间窗口、技术映射以及可观测对象/资产匹配解析到唯一执行边时才自动关联；存在歧义的告警保持未关联，供人工复核。手动关联/取消关联会记录审计。

## API

已认证的管理端点沿用现有的 `assessments:read`/`assessments:write` RBAC 和测评资源范围：

- `GET /api/deep-assessments/:id/telemetry`：功能状态、来源、覆盖状态、计数、观察/事件总数。
- `GET/POST /api/deep-assessments/:id/telemetry/sources`：列出或创建来源（创建时返回一次性令牌、签名密钥和 Webhook 路径）。
- `PUT/DELETE /api/deep-assessments/:id/telemetry/sources/:sourceId`：更新或删除。
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/rotate`：轮换令牌和签名密钥，并一次性返回新凭据。
- `POST /api/deep-assessments/:id/telemetry/sources/:sourceId/test`：本地样例校验，不发起出站网络请求。
- `GET /api/deep-assessments/:id/telemetry/events`：分页告警列表，支持 `unmatched`、`status`、`source_id`、`technique` 过滤。
- `GET /api/deep-assessments/:id/telemetry/observations`：用于手动关联的技术观察。
- `POST /api/deep-assessments/:id/telemetry/events/:eventId/link`：将事件关联到一条观察或 `{step_id, call_id, technique_id}`。
- `DELETE /api/deep-assessments/:id/telemetry/links/:linkId`：移除关联。
- `POST /api/deep-assessments/:id/telemetry/observations`：添加手动技术观察。
- `GET /api/deep-assessments/:id/telemetry/coverage`：ATT&CK 覆盖矩阵、状态计数、未匹配事件和停留时间摘要。

图与报告端点在补不破坏现有客户端的前提下添加可选遥测字段：

- `GET /api/deep-assessments/:id/graph` 的边新增 `telemetry`。
- `GET /api/deep-assessments/:id/graph/node` 在适用时新增遥测观察和关联告警。
- `GET /api/deep-assessments/:id/report` 包含带覆盖说明的控制效能章节。

## 界面

- 深度测评工作台新增“控制效能”标签页：功能状态、来源管理（创建、轮换、禁用/删除、复制端点和一次性凭据）、按战术/技术的覆盖矩阵、状态计数、未匹配告警收件箱及手动关联、观察列表。
- 探索图：可选“控制”叠加层开关；边徽标/视觉状态，节点详情中的技术/停留时间展示，以及图例；启用时导出保留叠加层标记。
- 所有界面字符串均使用 `t(key, params, fallback)`，并在 `en-US`、`zh-CN`、`ru-RU` 和 `ar-SA` 中存在匹配变量的键。非中文目录不包含汉字。
- 当功能或来源禁用时，图保持不变。

## 测试要求

- Go：模式/迁移、技术校验/规则、Webhook 令牌/HMAC/重放/请求体限制、幂等更新、唯一执行边自动关联与歧义未关联、状态语义（`not_monitored`、`pending`、`fired`、`missed`、`suppressed`）、停留时间差与时钟偏差、手动关联/取消关联、RBAC/资源访问、密钥脱敏、级联、图投影/归档聚合、禁用功能行为。
- 前端：针对来源设置、覆盖/状态展示、手动关联、图叠加层、导出和权限的 Node 语言环境测试与 Playwright 规格。
- 验证：`GOTOOLCHAIN=local go test ./...`、`go vet ./...`、前端构建、Node 测试、`npm run audit:i18n`、相关 Playwright 规格、`git diff --check`。
