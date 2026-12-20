package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"cyberstrike-ai/internal/config"
)

func TestTestOpenAIForwardsOpenCodeSessionHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var mu sync.Mutex
	sessions := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sessions = append(sessions, r.Header.Get("X-Opencode-Session"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/chat/completions") {
			_, _ = w.Write([]byte(`{"id":"chatcmpl-test","model":"fixture-model","choices":[{"message":{"role":"assistant","content":"pong"}}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	h := &ConfigHandler{config: &config.Config{}, logger: zap.NewNop()}
	body, _ := json.Marshal(map[string]any{
		"provider": "opencode-go",
		"base_url": srv.URL + "/v1",
		"api_key":  "fixture-key",
		"model":    "fixture-model",
	})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/config/test-openai", strings.NewReader(string(body)))
	c.Request.Header.Set("Content-Type", "application/json")
	h.TestOpenAI(c)

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["success"] != true {
		t.Fatalf("probe failed: %s", w.Body.String())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(sessions) == 0 {
		t.Fatal("no outbound requests captured")
	}
	for _, got := range sessions {
		if got != "connect-test" {
			t.Fatalf("X-Opencode-Session = %q, want connect-test (all=%v)", got, sessions)
		}
	}
}

func TestProbeBaseURLPreservesPiNativeProviderDefaults(t *testing.T) {
	for _, provider := range []string{"gemini", "google", "vertex", "bedrock", "mistral", "openrouter", "azure-responses", "claude", "anthropic"} {
		if got := probePiBaseURL(provider, ""); got != "" {
			t.Fatalf("probePiBaseURL(%q, empty) = %q, want empty for Pi default resolution", provider, got)
		}
	}
	if got := probePiBaseURL("opencode-go", ""); got != "https://opencode.ai/inference/go/openai/v1" {
		t.Fatalf("probePiBaseURL(opencode-go, empty) = %q", got)
	}
	if got := probePiBaseURL("openai_compatible", "https://opencode.ai/inference/go"); got != "https://opencode.ai/inference/go/openai/v1" {
		t.Fatalf("probePiBaseURL(OpenCode root) = %q", got)
	}
	if got := probePiBaseURL("gemini", "https://generativelanguage.googleapis.com/v1beta/"); got != "https://generativelanguage.googleapis.com/v1beta" {
		t.Fatalf("probePiBaseURL(gemini explicit) = %q", got)
	}
}

func TestProbeHeaderIdentityNormalizesAliasesAndOpenCodeRoots(t *testing.T) {
	if probeHeaderProvider("openai_compatible") != probeHeaderProvider("openai") {
		t.Fatal("openai_compatible alias mismatch")
	}
	if probeHeaderProvider("anthropic") != probeHeaderProvider("claude") {
		t.Fatal("anthropic alias mismatch")
	}
	if probeHeaderURL("anthropic", "") != "https://api.anthropic.com" {
		t.Fatalf("anthropic default URL = %q", probeHeaderURL("anthropic", ""))
	}
	if probeHeaderURL("opencode-go", "") != probeHeaderURL("opencode-go", "https://opencode.ai/inference/go/openai/v1") {
		t.Fatalf("OpenCode Go default/canonical URL mismatch: %q vs %q",
			probeHeaderURL("opencode-go", ""), probeHeaderURL("opencode-go", "https://opencode.ai/inference/go/openai/v1"))
	}
	if probeHeaderURL("openai_compatible", "") != "https://api.openai.com/v1" {
		t.Fatalf("default OpenAI URL = %q", probeHeaderURL("openai_compatible", ""))
	}
}

func TestListModelsForwardsOpenCodeSessionHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var gotSession string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSession = r.Header.Get("X-Opencode-Session")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"fixture-model","object":"model"}]}`))
	}))
	defer srv.Close()

	h := &ConfigHandler{config: &config.Config{}, logger: zap.NewNop()}
	body, _ := json.Marshal(map[string]any{
		"provider": "opencode-go",
		"base_url": srv.URL + "/v1",
		"api_key":  "fixture-key",
	})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/config/list-models", strings.NewReader(string(body)))
	c.Request.Header.Set("Content-Type", "application/json")
	h.ListModels(c)

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["success"] != true {
		t.Fatalf("list failed: %s", w.Body.String())
	}
	if gotSession != "connect-test" {
		t.Fatalf("X-Opencode-Session = %q, want connect-test", gotSession)
	}
}
