package knowledge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"cyberstrike-ai/internal/config"
)

func TestEmbedderBlocksCrossOriginRedirectsWithAPIKey(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"index":0,"embedding":[0.1]}]}`))
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer source.Close()

	cfg := &config.KnowledgeConfig{
		Embedding: config.EmbeddingConfig{
			Model:    "embed-test",
			BaseURL:  source.URL + "/v1",
			APIKey:   "sk-test",
			Provider: "openai",
		},
	}
	embedder, err := NewEmbedder(context.Background(), cfg, nil, nil)
	if err != nil {
		t.Fatalf("NewEmbedder: %v", err)
	}
	_, err = embedder.EmbedStrings(context.Background(), []string{"hello"})
	if err == nil || !strings.Contains(err.Error(), "cross-origin redirect blocked") {
		t.Fatalf("expected cross-origin redirect error, got %v", err)
	}
	if hits := targetHits.Load(); hits != 0 {
		t.Fatalf("redirect target received %d requests", hits)
	}
}
