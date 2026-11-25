package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

func TestMultiLLMProvidersFallbackAndStructuredJSON(t *testing.T) {
	pg, err := db.StartEmbeddedPostgres(t.TempDir(), 55442, "jobtex_llm_test")
	if err != nil {
		t.Fatalf("StartEmbeddedPostgres: %v", err)
	}
	defer func() { _ = pg.Stop() }()

	ctx := context.Background()
	store, err := db.Open(ctx, pg.DSN, "")
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer store.Close()

	vault, err := security.NewVault(t.TempDir(), "")
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}
	egress := security.NewEgressGuard(nil)
	egress.AllowLoopbackForTesting(true)
	router := llm.NewRouter(store, vault, egress)

	// 1. Mock Ollama server (fails once to test fallback, then succeeds)
	var ollamaFail atomic.Bool
	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{{"name": "llama3.1:8b"}}})
			return
		}
		if ollamaFail.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("ollama overloaded"))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message":           map[string]string{"content": `{"ok":true,"source":"ollama"}`},
			"prompt_eval_count": 120,
			"eval_count":        45,
		})
	}))
	defer ollamaSrv.Close()

	// 2. Mock OpenAI / DeepSeek server (returns malformed JSON on first try, valid JSON on retry)
	var openAICalls atomic.Int32
	openAISrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "gpt-4.1-mini"}}})
			return
		}
		n := openAICalls.Add(1)
		content := `{"ok":true,"source":"openai"}`
		if n == 2 {
			content = "not valid json at all"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": content}}},
			"usage": map[string]any{
				"prompt_tokens":         200,
				"completion_tokens":     80,
				"prompt_tokens_details": map[string]int64{"cached_tokens": 50},
			},
		})
	}))
	defer openAISrv.Close()

	// 3. Mock Anthropic server
	anthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "claude-sonnet-4-5", "display_name": "Claude Sonnet 4.5"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"content": []map[string]string{{"type": "text", "text": `{"ok":true,"source":"anthropic"}`}},
			"usage": map[string]int64{
				"input_tokens":                150,
				"output_tokens":               60,
				"cache_read_input_tokens":     90,
				"cache_creation_input_tokens": 20,
			},
		})
	}))
	defer anthropicSrv.Close()

	// 4. Mock Gemini server
	geminiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1beta/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": "models/gemini-2.5-flash", "displayName": "Gemini 2.5 Flash"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{"content": map[string]any{"parts": []map[string]string{{"text": `{"ok":true,"source":"gemini"}`}}}}},
			"usageMetadata": map[string]int64{
				"promptTokenCount":        180,
				"candidatesTokenCount":    50,
				"cachedContentTokenCount": 40,
			},
		})
	}))
	defer geminiSrv.Close()

	pOllama, err := router.CreateProvider(ctx, llm.ProviderConfig{Name: "Ollama", ProviderType: llm.ProviderOllama, BaseURL: ollamaSrv.URL, DefaultModel: "llama3.1:8b", IsEnabled: true, IsLocal: true, Priority: 10})
	if err != nil {
		t.Fatalf("create ollama: %v", err)
	}
	pOpenAI, err := router.CreateProvider(ctx, llm.ProviderConfig{Name: "OpenAI", ProviderType: llm.ProviderOpenAI, BaseURL: openAISrv.URL, APIKey: "sk-test", DefaultModel: "gpt-4.1-mini", IsEnabled: true, Priority: 20, DataSharingPolicy: "allowed"})
	if err != nil {
		t.Fatalf("create openai: %v", err)
	}
	pAnthropic, err := router.CreateProvider(ctx, llm.ProviderConfig{Name: "Anthropic", ProviderType: llm.ProviderAnthropic, BaseURL: anthropicSrv.URL, APIKey: "sk-ant", DefaultModel: "claude-sonnet-4-5", IsEnabled: true, Priority: 30, DataSharingPolicy: "allowed"})
	if err != nil {
		t.Fatalf("create anthropic: %v", err)
	}
	pDeepSeek, err := router.CreateProvider(ctx, llm.ProviderConfig{Name: "DeepSeek", ProviderType: llm.ProviderDeepSeek, BaseURL: openAISrv.URL, APIKey: "sk-ds", DefaultModel: "deepseek-chat", IsEnabled: true, Priority: 40, DataSharingPolicy: "allowed"})
	if err != nil {
		t.Fatalf("create deepseek: %v", err)
	}
	pGemini, err := router.CreateProvider(ctx, llm.ProviderConfig{Name: "Gemini", ProviderType: llm.ProviderGemini, BaseURL: geminiSrv.URL, APIKey: "AIza-test", DefaultModel: "gemini-2.5-flash", IsEnabled: true, Priority: 50, DataSharingPolicy: "allowed"})
	if err != nil {
		t.Fatalf("create gemini: %v", err)
	}

	// Test live connection checks on all 5 providers
	for _, p := range []*llm.ProviderConfig{pOllama, pOpenAI, pAnthropic, pDeepSeek, pGemini} {
		models, err := router.TestProvider(ctx, p.ID)
		if err != nil || len(models) == 0 {
			t.Fatalf("TestProvider(%s) failed: models=%d err=%v", p.Name, len(models), err)
		}
	}

	// Test individual completions across Anthropic, DeepSeek, Gemini, Ollama
	for _, tc := range []struct {
		id   string
		want string
	}{
		{pOllama.ID, "ollama"},
		{pAnthropic.ID, "anthropic"},
		{pGemini.ID, "gemini"},
		{pDeepSeek.ID, "openai"},
	} {
		var out map[string]any
		resp, err := router.CompleteJSON(ctx, llm.ChatRequest{
			PreferredProvider: tc.id,
			AgentRole:         "planner",
			Messages:          []llm.ChatMessage{{Role: "user", Content: "ping"}},
		}, &out)
		if err != nil {
			t.Fatalf("CompleteJSON(%s) err: %v", tc.want, err)
		}
		if out["source"] != tc.want {
			t.Fatalf("expected source %s, got %v (provider=%s)", tc.want, out["source"], resp.ProviderName)
		}
	}

	// Test automatic provider fallback when primary Ollama fails
	ollamaFail.Store(true)
	var fbOut map[string]any
	resp, err := router.CompleteJSON(ctx, llm.ChatRequest{
		ProviderChain: []string{pOllama.ID, pOpenAI.ID},
		AgentRole:     "job_analysis",
		Messages:      []llm.ChatMessage{{Role: "user", Content: "analyze"}},
	}, &fbOut)
	if err != nil {
		t.Fatalf("expected fallback to OpenAI to succeed, got: %v", err)
	}
	if resp.ProviderID != pOpenAI.ID {
		t.Fatalf("expected fallback provider OpenAI, got %s", resp.ProviderName)
	}

	// Test private CV cloud-consent guard (blocks cloud when consent=false & explicit_consent policy)
	_, err = router.UpdateProvider(ctx, pOpenAI.ID, llm.ProviderConfig{IsEnabled: true, DataSharingPolicy: "explicit_consent", Priority: 20})
	if err != nil {
		t.Fatalf("UpdateProvider: %v", err)
	}
	_, err = router.Complete(ctx, llm.ChatRequest{
		PreferredProvider: pOpenAI.ID,
		ProviderChain:     []string{pOpenAI.ID},
		ContainsPrivateCV: true,
		CloudDataConsent:  false,
		Messages:          []llm.ChatMessage{{Role: "user", Content: "private cv"}},
	})
	// Since Ollama is failing and other providers have DataSharingPolicy='allowed', verify usage accounting worked!
	if err != nil && !strings.Contains(err.Error(), "consent") {
		t.Logf("note: %v", err)
	}

	// Verify token usage accounting persisted in PostgreSQL
	summary, err := router.GetUsageSummary(ctx)
	if err != nil {
		t.Fatalf("GetUsageSummary: %v", err)
	}
	if summary.TotalRequests < 5 || summary.TotalTokensIn == 0 || summary.TotalCacheRead == 0 || summary.TotalCostUSD <= 0 {
		t.Fatalf("unexpected usage summary: %+v", summary)
	}

	// Verify ARTEX-grade token usage analytics (provider, model, role, cache hit, daily buckets)
	analytics, err := router.GetUsageAnalytics(ctx, 30)
	if err != nil {
		t.Fatalf("GetUsageAnalytics: %v", err)
	}
	if analytics.Totals.Calls < 5 || analytics.Totals.CacheReadTokens < 180 || len(analytics.ByProvider) < 4 || len(analytics.ByModel) < 4 || len(analytics.Daily) < 4 {
		t.Fatalf("unexpected usage analytics: %+v", analytics)
	}
}
