package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddingConfig_OpenAICfgEffective_CustomEndpointClearsHeaders(t *testing.T) {
	base := OpenAIConfig{
		Provider: "openai_compatible",
		BaseURL:  "https://gateway.example/v1",
		APIKey:   "channel-key",
		Model:    "chat-model",
		Headers:  map[string]string{"X-Gateway-Token": "gateway-secret"},
	}

	inherited := EmbeddingConfig{Model: "text-embedding-test"}.OpenAICfgEffective(base)
	if inherited.APIKey != "channel-key" || inherited.BaseURL != "https://gateway.example/v1" || inherited.Provider != "openai_compatible" {
		t.Fatalf("expected channel connection inheritance, got %+v", inherited)
	}
	if inherited.Headers["X-Gateway-Token"] != "gateway-secret" {
		t.Fatalf("expected channel headers inherited, got %v", inherited.Headers)
	}
	if inherited.Model != "text-embedding-test" {
		t.Fatalf("embedding model must not inherit chat model, got %q", inherited.Model)
	}

	custom := EmbeddingConfig{
		Provider: "openai",
		Model:    "custom-embedding",
		BaseURL:  "https://custom.example/v1",
		APIKey:   "custom-key",
	}.OpenAICfgEffective(base)
	if custom.BaseURL != "https://custom.example/v1" || custom.APIKey != "custom-key" || custom.Provider != "openai" {
		t.Fatalf("unexpected custom endpoint config: %+v", custom)
	}
	if len(custom.Headers) != 0 {
		t.Fatalf("custom endpoint must not inherit channel headers, got %v", custom.Headers)
	}
}

func TestConfig_EmbeddingOpenCodeGoInheritsChannelEndpointAndKey(t *testing.T) {
	cfg := &Config{
		AI: AIConfig{
			DefaultChannel: "opencode-go",
			Channels: map[string]AIChannelConfig{
				"opencode-go": {
					Name:     "opencode go",
					Provider: "opencode-go",
					BaseURL:  "https://opencode.ai/inference/go",
					APIKey:   "sk-opencode",
					Model:    "deepseek-v4.1-flash",
				},
			},
		},
		Knowledge: KnowledgeConfig{
			Embedding: EmbeddingConfig{Model: "text-embedding-test"},
		},
	}

	eff, ok := cfg.EmbeddingOpenAIConfig()
	if !ok {
		t.Fatal("expected default OpenCode Go embedding channel resolution")
	}
	if eff.Provider != "opencode-go" || eff.APIKey != "sk-opencode" {
		t.Fatalf("unexpected inherited OpenCode Go config: %+v", eff)
	}
	if got := eff.OpenAIBaseURL(); got != OpenCodeGoOpenAIBaseURL {
		t.Fatalf("OpenAIBaseURL = %q, want %q", got, OpenCodeGoOpenAIBaseURL)
	}
}

func TestConfig_EmbeddingChannelReuseAndDefault(t *testing.T) {
	cfg := &Config{
		AI: AIConfig{
			DefaultChannel: "deepseek",
			Channels: map[string]AIChannelConfig{
				"deepseek": {
					Name:     "DeepSeek",
					Provider: "openai_compatible",
					BaseURL:  "https://api.deepseek.com/v1",
					APIKey:   "sk-ds",
					Model:    "deepseek-chat",
					Headers:  map[string]string{"X-DS": "ds-secret"},
				},
				"embedder": {
					Name:     "Embedder",
					Provider: "openai_compatible",
					BaseURL:  "https://embed.example/v1",
					APIKey:   "sk-embed",
					Model:    "embed-model",
					Headers:  map[string]string{"X-Embed": "embed-secret"},
				},
			},
		},
		Knowledge: KnowledgeConfig{
			Embedding: EmbeddingConfig{Model: "text-embedding-test"},
		},
	}

	def, ok := cfg.EmbeddingOpenAIConfig()
	if !ok {
		t.Fatal("expected default embedding channel resolution")
	}
	if def.BaseURL != "https://api.deepseek.com/v1" || def.APIKey != "sk-ds" || def.Headers["X-DS"] != "ds-secret" {
		t.Fatalf("expected default AI channel reuse, got %+v", def)
	}

	cfg.Knowledge.Embedding.ChannelID = "embedder"
	selected, ok := cfg.EmbeddingOpenAIConfig()
	if !ok {
		t.Fatal("expected explicit embedding channel resolution")
	}
	if selected.BaseURL != "https://embed.example/v1" || selected.APIKey != "sk-embed" || selected.Headers["X-Embed"] != "embed-secret" {
		t.Fatalf("unexpected selected channel config: %+v", selected)
	}
	if selected.Model != "text-embedding-test" {
		t.Fatalf("unexpected embedding model: %q", selected.Model)
	}

	cfg.Knowledge.Embedding.ChannelID = "missing-channel"
	if _, ok := cfg.EmbeddingOpenAIConfig(); ok {
		t.Fatal("expected missing explicit channel to fail closed")
	}
}

func TestConfig_EmbeddingLegacyTemplatePlaceholdersAreCleared(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := strings.Join([]string{
		"ai:",
		"  default_channel: opencode-go",
		"  channels:",
		"    opencode-go:",
		"      name: opencode go",
		"      provider: openai_compatible",
		"      base_url: https://opencode.ai/inference/go",
		"      api_key: oc_sk_real",
		"      model: deepseek-v4.1-flash",
		"knowledge:",
		"  enabled: false",
		"  embedding:",
		"    provider: openai",
		"    model: text-embedding-v4",
		"    base_url: https://dashscope.aliyuncs.com/compatible-mode/v1",
		"    api_key: sk-xxxxxxx",
		"",
	}, "\n")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	emb := cfg.Knowledge.Embedding
	if emb.Provider != "" || emb.BaseURL != "" || emb.APIKey != "" || emb.Model != "text-embedding-v4" {
		t.Fatalf("legacy embedding placeholders not cleared: %+v", emb)
	}
	eff, ok := cfg.EmbeddingOpenAIConfig()
	if !ok {
		t.Fatal("expected embedding endpoint resolution")
	}
	if eff.APIKey != "oc_sk_real" || eff.OpenAIBaseURL() != "https://opencode.ai/inference/go/openai/v1" {
		t.Fatalf("expected OpenCode Go channel inheritance, got %+v base=%q", eff, eff.OpenAIBaseURL())
	}

	// A real DashScope key must not be discarded.
	emb.Provider = "openai"
	emb.BaseURL = legacyEmbeddingExampleBaseURL
	emb.APIKey = "sk-real-dashscope-key"
	emb.normalizeLegacyEmbeddingTemplate()
	if emb.APIKey != "sk-real-dashscope-key" || emb.BaseURL != legacyEmbeddingExampleBaseURL {
		t.Fatalf("real custom endpoint was unexpectedly cleared: %+v", emb)
	}
}

func TestConfig_EmbeddingLegacyOpenAIFallback(t *testing.T) {
	cfg := &Config{
		OpenAI: OpenAIConfig{
			Provider: "openai_compatible",
			BaseURL:  "https://legacy.example/v1",
			APIKey:   "legacy-key",
		},
		Knowledge: KnowledgeConfig{
			Embedding: EmbeddingConfig{Model: "text-embedding-test"},
		},
	}
	eff, ok := cfg.EmbeddingOpenAIConfig()
	if !ok || eff.BaseURL != "https://legacy.example/v1" || eff.APIKey != "legacy-key" {
		t.Fatalf("expected legacy openai fallback, got %+v ok=%v", eff, ok)
	}
}
