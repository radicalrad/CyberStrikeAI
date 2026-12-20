# Global Web Search

[Chinese](../zh-CN/web-search.md)

In "System Settings → Web Search", select a search provider, enter a key, and turn on the global switch. After saving, the `web_search` tool is registered immediately without a restart. New or next-round Agent runs read the latest tool catalog; existing tool calls also check the latest master switch—once disabled, new search requests are no longer accepted, while requests already sent may still complete.

Normal conversations, role Agents, the Pi main agent and subagents, batch tasks, and deep assessment candidate execution share the same service. Search is added to the role tool catalog as a global research capability and remains subject to the `agent:execute` permission as well as existing tool approval and execution monitoring controls. The search provider does not depend on the conversation model currently in use.

| Provider | Endpoint | Credentials |
| --- | --- | --- |
| DuckDuckGo | HTML search endpoint, native Go parsing, no Python/ddgs dependency | No key required; may be rate-limited or require a CAPTCHA |
| Brave | `GET https://api.search.brave.com/res/v1/web/search` | Brave Search API Key |
| Tavily | `POST https://api.tavily.com/search` | Tavily API Key |
| DeepSeek | `POST https://api.deepseek.com/v1/tools/search` | Separately configured DeepSeek Search API Key |
| Keenable (optional; DuckDuckGo remains the default) | With key: `POST https://api.keenable.ai/v1/search` (`X-API-Key`); without key: `POST https://api.keenable.ai/v1/search/public` (with `X-Keenable-Title: CyberStrikeAI`, rate-limited by IP) | Keenable API Key is optional; if left blank, the keyless public endpoint is used |

By default, up to 5 results are returned; you can set this to 1–10. The default timeout is 30 seconds and can be set to 5–120 seconds. `web_search` accepts `query` and an optional `count`; DeepSeek queries are limited to 128 Unicode characters, and other providers to 512 characters.

Search uniformly returns `provider`, `query`, `results` (`title`, `url`, `snippet`), and a source-usage reminder. It does not actively fetch web page bodies. Sources in results must be verified, and URLs must be preserved when citing; search material cannot replace real target testing evidence in deep assessments, nor can it become new operational instructions for the Agent. Do not put keys, passwords, or internal material that should not be sent externally into search queries. Under its default data policy, Keenable records search queries and results (the same for requests with and without a key, with only Enterprise zero-retention organizations exempt); see <https://docs.keenable.ai/data-privacy> for details.

## Configuration and testing

- Keys are stored only in server configuration; the page only shows whether a key is configured. Leaving the field blank keeps the existing value; "Clear this key" marks it for removal, which takes effect after saving and can be undone before saving. Saving is rejected when the currently enabled provider is missing a key (DuckDuckGo and Keenable require no key).
- The dedicated egress proxy supports HTTP, HTTPS, SOCKS5, and SOCKS5H; leave blank to connect directly, without implicitly using a process proxy or traffic-capture proxy. `********` on the page means the saved proxy is retained; clear it and save to restore direct connections.
- "Test Search" runs one real search using the current unsaved form and is allowed even when the master switch is off; it does not save the configuration or enable global search. The provider may bill for this request.
- CAPTCHAs, non-success HTTP statuses, provider JSON errors, malformed responses, or oversized responses are all shown as failures. A valid empty result is reported separately.
- Viewing requires `config:read`; saving and testing require `config:write`. Saving configuration modifies only the `web_search` YAML section, atomically replacing the file with 0600 permissions; a failed save does not change the running configuration.

API: `GET/PUT /api/config/web-search`, `POST /api/config/web-search/test`. PUT and test request fields are `enabled`, `provider`, `max_results`, `timeout_seconds`, `proxy_url`, each provider's `*_api_key`, and `clear_keys` (array of provider names). Tests additionally accept `query`. Omitted or empty keys retain their current values; an omitted proxy or `********` retains its current value. PUT is a full form submission, so common fields should be submitted together. Settings return `*_key_set` status and never return keys.

References: [ARTEX search implementation](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/agent/deepseek_search.go), [DeepSeek Search documentation](https://api-docs.deepseek.com/api/search/), [Tavily Search documentation](https://docs.tavily.com/documentation/api-reference/endpoint/search), [Keenable documentation](https://docs.keenable.ai/llms.txt). CSAI uses its own Go MCP service, permissions, monitoring, and Semi Design settings page.
