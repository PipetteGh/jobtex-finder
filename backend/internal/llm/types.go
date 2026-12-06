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
	UserID            string         `json:"user_id,omitempty"`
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
	Content          string  `json:"content"`
	ProviderID       string  `json:"provider_id"`
	ProviderName     string  `json:"provider_name"`
	ProviderType     string  `json:"provider_type"`
	Model            string  `json:"model"`
	TokensIn         int64   `json:"tokens_in"`
	TokensOut        int64   `json:"tokens_out"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CostUSD          float64 `json:"cost_usd"`
	LatencyMS        int     `json:"latency_ms"`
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
	TotalRequests   int64              `json:"total_requests"`
	TotalTokensIn   int64              `json:"total_tokens_in"`
	TotalTokensOut  int64              `json:"total_tokens_out"`
	TotalCacheRead  int64              `json:"total_cache_read"`
	TotalCacheWrite int64              `json:"total_cache_write"`
	TotalCostUSD    float64            `json:"total_cost_usd"`
	ByProvider      map[string]int64   `json:"by_provider"`
	CostByRole      map[string]float64 `json:"cost_by_role"`
}

// TokenUsageTotals holds rollup token & cost totals over a query window.
type TokenUsageTotals struct {
	Calls            int64   `json:"calls"`
	Tasks            int64   `json:"tasks"`
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CostUSD          float64 `json:"cost_usd"`
}

// ProviderTokenUsage breaks down token usage by configured LLM provider profile.
type ProviderTokenUsage struct {
	ProviderName     string  `json:"provider_name"`
	Calls            int64   `json:"calls"`
	Tasks            int64   `json:"tasks"`
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CostUSD          float64 `json:"cost_usd"`
}

// ModelTokenUsage breaks down token usage by provider & model ID.
type ModelTokenUsage struct {
	ProviderName     string  `json:"provider_name"`
	ModelID          string  `json:"model_id"`
	Calls            int64   `json:"calls"`
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CostUSD          float64 `json:"cost_usd"`
}

// RoleTokenUsage breaks down token usage by autonomous agent role.
type RoleTokenUsage struct {
	AgentRole       string  `json:"agent_role"`
	Calls           int64   `json:"calls"`
	InputTokens     int64   `json:"input_tokens"`
	OutputTokens    int64   `json:"output_tokens"`
	CacheReadTokens int64   `json:"cache_read_tokens"`
	CostUSD         float64 `json:"cost_usd"`
}

// TaskTokenUsage breaks down token usage by autonomous job-search task.
type TaskTokenUsage struct {
	TaskID          string  `json:"task_id"`
	TaskName        string  `json:"task_name"`
	Calls           int64   `json:"calls"`
	InputTokens     int64   `json:"input_tokens"`
	OutputTokens    int64   `json:"output_tokens"`
	CacheReadTokens int64   `json:"cache_read_tokens"`
	CostUSD         float64 `json:"cost_usd"`
}

// DailyTokenBucket stores daily per-provider token totals for interactive time-series charts.
type DailyTokenBucket struct {
	Date             string  `json:"date"`
	ProviderName     string  `json:"provider_name"`
	Calls            int64   `json:"calls"`
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CostUSD          float64 `json:"cost_usd"`
}

// TokenUsageAnalytics is the full ARTEX-parity analytics payload served at GET /api/llm/usage/analytics.
type TokenUsageAnalytics struct {
	Days       int                  `json:"days"`
	Totals     TokenUsageTotals     `json:"totals"`
	ByProvider []ProviderTokenUsage `json:"by_provider"`
	ByModel    []ModelTokenUsage    `json:"by_model"`
	ByRole     []RoleTokenUsage     `json:"by_role"`
	ByTask     []TaskTokenUsage     `json:"by_task"`
	Daily      []DailyTokenBucket   `json:"daily"`
}

// PlatformTokenQuotaStatus reports a user's default-LLM token usage, free starter allowance, and unlimited plan flag.
type PlatformTokenQuotaStatus struct {
	HasOwnLLM               bool   `json:"has_own_llm"`
	UsingPlatformDefault    bool   `json:"using_platform_default"`
	DefaultProviderName     string `json:"default_provider_name"`
	TokensUsed              int64  `json:"tokens_used"`
	TokenQuota              int64  `json:"token_quota"`
	UnlimitedPlatformTokens bool   `json:"unlimited_platform_tokens"`
	QuotaExceeded           bool   `json:"quota_exceeded"`
	ContactEmail            string `json:"contact_email"`
}
