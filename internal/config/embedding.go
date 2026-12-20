package config

import "strings"

const (
	legacyEmbeddingExampleBaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	legacyEmbeddingExampleAPIKey  = "sk-xxxxxxx"
)

// normalizeLegacyEmbeddingTemplate clears the old upstream template's DashScope
// embedding placeholders when a user never replaced them. This lets upgraded
// installations inherit the selected/default AI channel instead of calling
// dashscope.aliyuncs.com with the fake sk-xxxxxxx key. Real DashScope keys and
// deliberate custom endpoints are left untouched.
func (e *EmbeddingConfig) normalizeLegacyEmbeddingTemplate() {
	if e == nil {
		return
	}
	if strings.TrimSpace(e.APIKey) != legacyEmbeddingExampleAPIKey {
		return
	}
	if strings.TrimRight(strings.TrimSpace(e.BaseURL), "/") != legacyEmbeddingExampleBaseURL {
		return
	}
	if provider := strings.ToLower(strings.TrimSpace(e.Provider)); provider != "" && provider != "openai" && provider != "openai_compatible" {
		return
	}
	e.Provider = ""
	e.BaseURL = ""
	e.APIKey = ""
}

func isOpenAICompatibleEmbeddingProvider(raw string) bool {
	p := strings.ToLower(strings.TrimSpace(raw))
	return p == "" || p == "openai" || p == "openai_compatible"
}

func normalizedEmbeddingProviderName(raw string) string {
	p := normalizedOpenCodeProviderName(raw)
	switch p {
	case "", "openai", "openai-compatible":
		return "openai"
	case "anthropic":
		return "claude"
	default:
		return p
	}
}

// normalizeEmbeddingProviderForSelectedChannel drops the legacy "openai"
// embedding provider override when reusing an OpenCode channel without an
// explicit Base URL. Otherwise the provider override would hide the OpenCode
// default endpoint/headers and fall back to api.openai.com.
func (c *Config) normalizeEmbeddingForSelectedChannel() {
	if c == nil {
		return
	}
	emb := &c.Knowledge.Embedding
	if strings.TrimSpace(emb.BaseURL) != "" || !isOpenAICompatibleEmbeddingProvider(emb.Provider) {
		return
	}
	base, _, ok := c.EmbeddingBaseOpenAI()
	if !ok || !IsOpenCodeProviderName(base.Provider) {
		return
	}
	emb.Provider = ""
}

// OpenAICfgEffective merges explicit embedding overrides with the connection
// settings of the selected AI channel (or the legacy openai config when no
// channels are configured). Empty provider/base_url/api_key values inherit from
// the base channel. An explicit base_url or api_key defines a custom endpoint
// boundary and does not inherit the base channel's custom request headers.
func (e EmbeddingConfig) OpenAICfgEffective(base OpenAIConfig) OpenAIConfig {
	baseProvider := strings.ToLower(strings.TrimSpace(base.Provider))
	baseIsClaude := baseProvider == "claude" || baseProvider == "anthropic"
	overrideProvider := strings.TrimSpace(e.Provider)
	explicitBaseURL := strings.TrimSpace(e.BaseURL)
	customEndpoint := explicitBaseURL != "" || strings.TrimSpace(e.APIKey) != ""
	out := base
	if customEndpoint {
		out.Headers = nil
		out.ContextWindow = 0
		out.MaxTotalTokens = 0
		out.MaxCompletionTokens = 0
		out.ContextProfile = ""
	} else {
		out.Headers = ExpandHeaderMap(base.Headers)
	}
	if p := overrideProvider; p != "" {
		// When reusing a provider-only OpenCode channel, an OpenAI-compatible
		// alias without an explicit Base URL must keep the OpenCode provider so
		// its default endpoint and headers are applied.
		if explicitBaseURL == "" && IsOpenCodeProviderName(base.Provider) && isOpenAICompatibleEmbeddingProvider(p) {
			out.Provider = base.Provider
		} else {
			out.Provider = p
		}
	} else if customEndpoint {
		if baseIsClaude {
			out.Provider = "openai_compatible"
		}
	}
	// Anthropic endpoints cannot serve OpenAI-compatible embeddings. Also, when
	// an embedding provider override differs from the inherited channel, do not
	// keep the old channel's custom Base URL unless the caller supplied one.
	if explicitBaseURL == "" && (baseIsClaude ||
		(overrideProvider != "" && normalizedEmbeddingProviderName(overrideProvider) != normalizedEmbeddingProviderName(base.Provider))) {
		out.BaseURL = ""
	}
	if explicitBaseURL != "" {
		out.BaseURL = explicitBaseURL
	}
	if k := strings.TrimSpace(e.APIKey); k != "" {
		out.APIKey = k
	}
	// Embedding model names are independent from the chat model used by the channel.
	out.Model = strings.TrimSpace(e.Model)
	out.ImageInput = ""
	out.Reasoning = OpenAIReasoningConfig{}
	return out
}

// EmbeddingBaseOpenAI resolves the base model channel config reused for
// knowledge embeddings. When knowledge.embedding.channel_id is explicitly set
// it must match a channel in ai.channels and never silently falls back to
// another channel; when empty it follows the default AI channel (or legacy
// main openai config).
func (c *Config) EmbeddingBaseOpenAI() (OpenAIConfig, string, bool) {
	if c == nil {
		return OpenAIConfig{}, "", false
	}
	if raw := strings.TrimSpace(c.Knowledge.Embedding.ChannelID); raw != "" {
		oa, id, ok := c.AI.ResolveChannel(raw)
		return oa, id, ok
	}
	oa, id, _ := c.ResolveAIChannel("")
	return oa, id, true
}

// EmbeddingOpenAIConfig returns the effective embedding endpoint config after
// merging the selected channel with explicit embedding overrides.
func (c *Config) EmbeddingOpenAIConfig() (OpenAIConfig, bool) {
	base, _, ok := c.EmbeddingBaseOpenAI()
	if !ok {
		return OpenAIConfig{}, false
	}
	return c.Knowledge.Embedding.OpenAICfgEffective(base), true
}
