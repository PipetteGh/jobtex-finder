package llm

import (
	"context"
	"time"
)

// ProviderType enumerates supported LLM backends.
const (
	ProviderOllama           = "ollama"
	ProviderAnthropic        = "anthropic"
	ProviderOpenAI           = "openai"
	ProviderDeepSeek         = "deepseek"
	ProviderGemini           = "gemini"
	ProviderOpenAICompatible = "openai_compatible"
)

// ProviderConfig is a persisted provider configuration (APIKey is decrypted in memory only).
type ProviderConfig struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	ProviderType      string         `json:"provider_type"`
	BaseURL           string         `json:"base_url"`
	APIKey            string         `json:"api_key,omitempty"`
	HasAPIKey         bool           `json:"has_api_key"`
	DefaultModel      string         `json:"default_model"`
	IsEnabled         bool           `json:"is_enabled"`
	IsLocal           bool           `json:"is_local"`
	Priority          int            `json:"priority"`
	ContextWindow     int            `json:"context_window"`
	Temperature       float64        `json:"temperature"`
	TimeoutSeconds    int            `json:"timeout_seconds"`
	MonthlyBudgetUSD  float64        `json:"monthly_budget_usd"`
	RateLimitRPM      int            `json:"rate_limit_rpm"`
	DataSharingPolicy string         `json:"data_sharing_policy"`
	HealthStatus      string         `json:"health_status"`
	LastCheckedAt     *time.Time     `json:"last_checked_at,omitempty"`
	LastError         string         `json:"last_error,omitempty"`
	ExtraConfig       map[string]any `json:"extra_config,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

// ModelInfo describes a model offered by a provider.
type ModelInfo struct {
	ID                string  `json:"id,omitempty"`
	ProviderID        string  `json:"provider_id,omitempty"`
	ModelID           string  `json:"model_id"`
	DisplayName       string  `json:"display_name"`
	ContextWindow     int     `json:"context_window"`
	CostInPer1M       float64 `json:"cost_in_per_1m"`
	CostOutPer1M      float64 `json:"cost_out_per_1m"`
	SupportsJSON      bool    `json:"supports_json"`
	SupportsStreaming bool    `json:"supports_streaming"`
}

// RoleAssignment maps an autonomous agent role to a preferred provider/model and fallbacks.
type RoleAssignment struct {
	AgentRole   string   `json:"agent_role"`
	ProviderID  string   `json:"provider_id"`
	ModelID     string   `json:"model_id"`
	FallbackIDs []string `json:"fallback_ids"`
}

// ChatMessage represents a single conversation message.
type ChatMessage struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

// ChatRequest configures a provider-independent LLM completion call.
type ChatRequest struct {
	AgentRole         string        `json:"agent_role"`
	TaskID            string        `json:"task_id,omitempty"`
	WorkerID          string        `json:"worker_id,omitempty"`
	PreferredProvider string        `json:"preferred_provider,omitempty"`
	ProviderChain     []string      `json:"provider_chain,omitempty"`
	RotateProviders   bool          `json:"rotate_providers,omitempty"`
	Model             string        `json:"model,omitempty"`
	SystemPrompt      string        `json:"system_prompt,omitempty"`
	Messages          []ChatMessage `json:"messages"`
	Temperature       *float64      `json:"temperature,omitempty"`
	MaxTokens         int           `json:"max_tokens,omitempty"`
	ExpectJSON        bool          `json:"expect_json,omitempty"`
	ContainsPrivateCV bool          `json:"contains_private_cv,omitempty"`
	CloudDataConsent  bool          `json:"cloud_data_consent,omitempty"`
	OnStreamChunk     func(string)  `json:"-"`
}

// ChatResponse returns completion output plus exact token/cost metadata.
type ChatResponse struct {
	Content      string  `json:"content"`
	ProviderID   string  `json:"provider_id"`
	ProviderName string  `json:"provider_name"`
	ProviderType string  `json:"provider_type"`
	Model        string  `json:"model"`
	TokensIn     int64   `json:"tokens_in"`
	TokensOut    int64   `json:"tokens_out"`
	CostUSD      float64 `json:"cost_usd"`
	LatencyMS    int     `json:"latency_ms"`
}

// Client is implemented by every LLM provider adapter (including custom plugins).
type Client interface {
	Complete(ctx context.Context, cfg ProviderConfig, req ChatRequest) (*ChatResponse, error)
	ListModels(ctx context.Context, cfg ProviderConfig) ([]ModelInfo, error)
	TestConnection(ctx context.Context, cfg ProviderConfig) error
}

// PluginFactory creates a Client for custom registered providers.
type PluginFactory func() Client

// UsageSummary aggregates token consumption and estimated API spend.
type UsageSummary struct {
	TotalRequests int64            `json:"total_requests"`
	TotalTokensIn int64            `json:"total_tokens_in"`
	TotalTokensOut int64           `json:"total_tokens_out"`
	TotalCostUSD  float64          `json:"total_cost_usd"`
	ByProvider    map[string]int64 `json:"by_provider"`
	CostByRole    map[string]float64 `json:"cost_by_role"`
}
