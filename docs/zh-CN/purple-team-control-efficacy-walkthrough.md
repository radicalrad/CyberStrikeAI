# 紫队控制有效性实操演练

[English](../en-US/purple-team-control-efficacy-walkthrough.md) | [用户指南](../en-US/purple-team-control-efficacy-guide.md) | [规范说明](../en-US/purple-team-control-efficacy.md) | [文档首页](../README.md)

本演练将从启用功能开始，逐步完成已触发告警、漏通告警、图覆盖层和报告。演练使用内置的通用 Webhook 适配器和 `curl`，因此无需外部 SIEM、EDR 或 WAF。

示例场景：运行一个执行服务发现的简短深度测评，然后验证 WAF 是否能检测到该活动，检查 `T1046` 覆盖边，最后模拟一次漏报。

> 预计耗时：约 10–15 分钟，具体取决于你的模型渠道和工具。请仅测试你拥有或已获得书面授权的系统。

## 1. 准备实验环境

你需要：

- 一个正在运行的 CyberStrikeAI 服务器（默认在 `https://127.0.0.1:8080` 上提供 HTTPS，或使用 `bash run.sh --http` 启动时提供 HTTP）。
- 一个具备 `assessments:read`、`assessments:write` 和 `agent:execute` 权限的 RBAC 账号（默认的 `admin` 引导账号即可）。
- 已配置的模型渠道，以及能够运行 `nmap`（或技术规则涵盖的其他工具）的深度测评工具配置。
- 用于发送测试 Webhook 的机器上已安装 `curl` 和 `openssl`。

为本演练的后续步骤设置 Shell 变量。如果你的服务器使用不同的主机/端口或纯 HTTP，请替换基础 URL：

```bash
export CSAI_BASE="https://127.0.0.1:8080"
# For a local HTTP server started with `bash run.sh --http`, use:
# export CSAI_BASE="http://127.0.0.1:8080"
```

如果你使用自签名 HTTPS 证书，请在本演练的 `curl` 调用中添加 `-k`，或将 `curl` 指向你信任的 CA 证书包。

## 2. 启用扩展

1. 编辑 `config.yaml` 并设置：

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

2. 重启 CyberStrikeAI（如果部署环境支持配置重载，则应用配置）。
3. 登录 Web 界面并打开**深度测评**。打开任意测评，确认**控制有效性**标签页可用且未显示禁用横幅。

如果你希望后面的漏报检测部分尽快完成，可以为本次实验设置 `correlation_grace_seconds: 1` 并重启。如果不介意等待，默认的 120 秒也可以。

## 3. 创建包含回执的测评

1. 创建或选择一个包含已授权实验目标的项目（例如 `app.example.test` 或你控制的本地实验主机）。
2. 创建一个目标简短的**深度测评**，例如：

   > 使用 nmap 对实验目标执行服务发现，将观测到的服务记录为已观察到的事实，然后停止。

3. 启动测评，等待至少一个探索意图已执行并完成。
4. 打开工作台中的**执行回执**标签页，找到已完成的 `nmap` 回执。记下：
   - **步骤 ID**（意图 ID），例如 `s1`；
   - 回执/调用 ID（显示在回执行或详情中；这是 API 和手动关联使用的 `call_id`）。

`nmap` 的确定性规则会在回执完成时记录一条 `T1046`（网络服务发现）技术观察。如果你的运行时通过无法识别规则的通用 Shell 工具调用 nmap，请使用**控制有效性 → 添加观察记录**为该步骤 ID 和调用 ID 添加 `T1046`。

## 4. 添加 Webhook 来源

1. 在测评工作台中打开**控制有效性**。
2. 在**遥测来源**中点击**添加来源**。
3. 填写：
   - **名称**：`Lab WAF`
   - **来源类型**：`WAF`
   - **覆盖范围**：本次实验选择**全部测评资产**
4. 点击**创建来源**。
5. 出现**一次性 Webhook 凭据**对话框。将三个值全部复制到你的 Shell 中：

```bash
export WEBHOOK_PATH="/api/webhooks/deep-assessments/tsrc:replace-with-your-source-id"
export TOKEN="replace-with-bearer-token"
export SECRET="replace-with-signing-secret"
```

对话框返回的 Webhook 路径是相对于服务器根路径的；调用时请在前面拼接 `CSAI_BASE`。这些凭据仅显示一次。如果遗失，请使用**轮换凭据**并复制新值。

6. 可选：在来源行上点击**本地测试**。**本地校验结果**对话框会显示一个有效的示例信封，不会发出出站请求或存储事件。

## 5. 发送已触发告警

构造 JSON 请求体并对其进行签名。此处省略 `fired_at`，让服务器使用当前接收时间；请在回执完成后尽快发送，使其落在执行宽限窗口内。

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

预期响应格式：

```json
{"accepted":true,"event_id":"tevt:...","status":"fired","linked":1}
```

`linked: 1` 表示事件已匹配到一条执行边，并关联到 `T1046` 观察记录。如果收到 `linked: 0`：

- 告警可能落在调用窗口之外（例如测评调用完成已久）。它仍会存储在**告警事件**的**仅未匹配**列表中。
- 手动关联：在告警行上点击**关联**，选择**已有观察记录**（选择 `T1046` 规则观察记录）或**新建观察记录**（输入步骤 ID、调用 ID 和 `T1046`），然后点击**关联告警**。
- 如需快速手动验证，打开**控制有效性 → 添加观察记录**，为该回执添加 `T1046`，然后使用新的 `external_id` 重试 Webhook。

## 6. 检查控制有效性标签页

刷新**控制有效性**并确认：

1. **遥测摘要**显示已启用来源 `1 / 1`、至少一条告警事件、零条未匹配告警，以及一条观察记录/关联。
2. **ATT&CK 覆盖**包含一行 `T1046 · Network Service Discovery`：
   - 状态 `已触发`，
   - 观察数 `1`，
   - 驻留时间差（例如 `1.2 秒` 或 `30.0 秒`，取决于时序），
   - 处置结果 `已阻断`。
3. 关闭**仅未匹配**后，**告警事件**会显示 `lab-alert-001`，规则为 `Port scan blocked`，技术为 `T1046`，状态为 `已触发`，处置结果为 `已阻断`，并带有 `自动匹配` 关联（如果手动关联则为 `手动关联`）。
4. **技术观察**显示 `T1046` 观察记录，来源依据为 `规则匹配`，状态为 `已触发`，覆盖来源为 `Lab WAF`，并显示驻留时间差。

如果覆盖行显示 `未监控`，请确认来源覆盖范围为**全部测评资产**（或覆盖该步骤的锚定资产 ID），且来源已启用。如果显示 `待定`，则调用仍在运行或关联宽限期尚未结束。如果显示 `漏报`，则窗口关闭前没有关联的已触发告警到达——请手动关联该告警，或使用相同的 `technique` 重新发送。

## 7. 查看图覆盖层与报告

### 图

1. 打开**探索图**。
2. 将**图谱视图**切换为**执行记录**（或**主链路**）。默认的**关系图**视图不会渲染边覆盖层。
3. 确保**控制覆盖层**已开启。图例显示包括**已触发**和**漏报**在内的状态。
4. 找到你的 `nmap` 调用对应的回执节点（必要时可搜索图）并点击它。节点详情面板会显示**控制有效性**、状态标签、`T1046` 技术标签、驻留时间差、观察记录，以及带有**自动匹配**或**手动关联**标签的关联告警。
5. 可选：从图工具栏导出 **PNG** 或 **SVG**。启用覆盖层后，导出图像会包含遥测标签以及非已触发状态的虚线样式。

### 报告

1. 打开**报告**标签页并下载/阅读 Markdown 报告。
2. 在报告末尾附近查找**控制有效性与 ATT&CK 遥测**章节。它包含显式覆盖说明、状态计数、`T1046` 行（含状态/数量/驻留时间差/处置结果）以及未匹配告警数。

## 8. 模拟漏报与迟到告警

为了观察缺口和迟到告警的行为：

1. 确保测评中还有另一条已完成的执行回执（例如一次 `sqlmap` 运行或另一次 `nmap` 调用），且尚无匹配的告警。如有需要，也可以为第二条回执添加手动观察记录。
2. 等待该调用完成后经过 `correlation_grace_seconds` 时长（如果你在第 2 节中配置了 `1` 秒，稍等片刻即可；否则等待约 2 分钟）。
3. 刷新**控制有效性**。此时，已覆盖但没有告警的观察记录会在其行和覆盖矩阵中显示 `漏报`；状态分布计数也会更新。
4. 现在使用相同的 curl 模式，为该技术发送一条迟到告警，使用新的 `external_id` 和匹配的 `techniques` 值（例如对 `sqlmap` 回执使用 `["T1190"]`）。由于状态是根据已存储的关联和时间戳推导的，关联后该观察记录会从 `漏报` 升级为 `已触发`（如果告警在关联窗口之外到达，请手动关联）。

这体现了关键的报告规则：**只有当已启用的来源明确声明覆盖该观察记录时，`漏报` 才有意义**。

## 9. 轮换或清理

- **轮换凭据**：在**遥测来源**中点击**轮换凭据**并复制新的令牌和签名密钥；旧凭据立即失效。
- **禁用来源**：关闭来源开关；其 Webhook 停止接收事件，并且不再计入覆盖/状态评估。
- **删除来源**：点击**删除**。该来源、其存储的事件以及由这些事件创建的关联都会被移除；其凭据立即失效。
- **禁用功能**：在 `config.yaml` 中设置 `purple_team.enabled: false` 并重启；探索图将恢复为未启用遥测时的原始展示。

## 10. 可选的 API 等效操作

如果你更倾向于通过脚本创建来源，请使用管理 API 和已登录的会话令牌（`CSAI_SESSION_TOKEN`）：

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

响应包含与界面对话框相同的一次性 `token`、`signing_secret` 和 `webhook_path`。要为不发送 ATT&CK ID 的提供方添加映射，可包含如下 `mapping` 对象：

```json
"mapping": {
  "rule_techniques": {"lab-waf-1046": ["T1046"]},
  "default_techniques": []
}
```

完整的 API 列表和状态码请参见[用户指南](../en-US/purple-team-control-efficacy-guide.md#8-api-summary)、[API 参考](../en-US/api-reference.md)，以及受保护的 OpenAPI 文档 `GET /api/openapi/spec`。

## 11. 演练故障排除

| 现象 | 检查项 |
| --- | --- |
| Webhook 返回 `401` | 确认 `TOKEN` 是最新的 Bearer 令牌、`SECRET` 与之匹配、时间戳未过期，且签名所用的请求体与通过 `--data-raw` 发送的字节完全一致。 |
| Webhook 返回 `400` | 检查是否存在未知 JSON 字段、`status`/`disposition` 是否有效，以及技术 ID 是否有效（`T1046`、`T1190` 等）。来源的 `last_error` 显示在来源表中。 |
| `linked: 0` 且 `techniques: ["T1046"]` | 确认该回执存在 `T1046` 观察记录，且调用在宽限/偏差窗口内完成。如有需要，使用手动**关联**。 |
| 覆盖行显示 `未监控` | 来源覆盖范围未覆盖该步骤的锚定资产，或来源已禁用。本次实验请使用**全部测评资产**，或编辑覆盖范围。 |
| 图覆盖层缺失 | 从**关系图**切换到**主链路**或**执行记录**，并启用**控制覆盖层**。 |
| 报告章节缺失 | 启用该功能，并确保至少存在一行观察覆盖记录或一条未匹配告警。 |
