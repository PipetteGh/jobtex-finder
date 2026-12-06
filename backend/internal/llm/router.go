package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

const apiKeyAAD = "llm_providers.api_key_enc"

// Router manages multi-provider LLM configs, failover, round-robin rotation, role routing, and usage accounting.
type Router struct {
	store      *db.Store
	vault      *security.Vault
	egress     *security.EgressGuard
	httpClient *http.Client
	localSem   chan struct{}
	rotCounter atomic.Uint64
}

// NewRouter creates a database-backed multi-provider LLM router.
func NewRouter(store *db.Store, vault *security.Vault, egress *security.EgressGuard) *Router {
	// Clone egress guard so user-configured LAN LLM servers (e.g. http://192.168.x.x:11434)
	// can be explicitly allowlisted for LLM calls without relaxing SSRF for web scraping.
	llmEgress := egress.Clone()
	hc := llmEgress.NewHTTPClient(90 * time.Second)
	if tr, ok := hc.Transport.(*http.Transport); ok && tr != nil {
		tr.MaxIdleConns = 16
		tr.MaxIdleConnsPerHost = 4
		tr.MaxConnsPerHost = 4
		tr.IdleConnTimeout = 90 * time.Second
	}
	return &Router{
		store:      store,
		vault:      vault,
		egress:     llmEgress,
		httpClient: hc,
		localSem:   make(chan struct{}, 1),
	}
}

func (r *Router) allowProviderEndpoint(p ProviderConfig) {
	if r.egress == nil || strings.TrimSpace(p.BaseURL) == "" {
		return
	}
	if p.IsLocal || p.ProviderType == ProviderOllama || p.ProviderType == ProviderOpenAICompatible {
		r.egress.AllowPrivateURL(p.BaseURL)
	}
}

// SeedDefaultOllama ensures a local Ollama provider exists on first boot (disabled/ready for local use).
func (r *Router) SeedDefaultOllama(ctx context.Context, ollamaURL string) {
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	_, _ = r.store.Pool.Exec(ctx, `
		INSERT INTO llm_providers (name, provider_type, base_url, default_model, is_enabled, is_local, priority, context_window, temperature, timeout_seconds, data_sharing_policy, health_status)
		VALUES ('Local Ollama', 'ollama', $1, 'llama3.1:8b', FALSE, TRUE, 50, 32768, 0.2, 120, 'local_only', 'unknown')
		ON CONFLICT DO NOTHING
	`, ollamaURL)
}

// ListProviders returns all configured providers without leaking raw API keys.
func (r *Router) ListProviders(ctx context.Context) ([]ProviderConfig, error) {
	rows, err := r.store.Pool.Query(ctx, `
		SELECT id, COALESCE(user_id::text,''), name, provider_type, base_url, api_key_enc, default_model, is_enabled, is_local,
		       priority, context_window, temperature, timeout_seconds, monthly_budget_usd,
		       rate_limit_rpm, data_sharing_policy, health_status, last_checked_at, last_error,
		       extra_config, created_at, updated_at
		FROM llm_providers
		ORDER BY priority ASC, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProviderConfig
	for rows.Next() {
		var p ProviderConfig
		var encKey string
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.ProviderType, &p.BaseURL, &encKey, &p.DefaultModel,
			&p.IsEnabled, &p.IsLocal, &p.Priority, &p.ContextWindow, &p.Temperature,
			&p.TimeoutSeconds, &p.MonthlyBudgetUSD, &p.RateLimitRPM, &p.DataSharingPolicy,
			&p.HealthStatus, &p.LastCheckedAt, &p.LastError, &p.ExtraConfig, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.HasAPIKey = encKey != ""
		out = append(out, p)
	}
	return out, rows.Err()
}

// ListProvidersForUser returns only the providers belonging to the user (or global/default providers for superadmin).
func (r *Router) ListProvidersForUser(ctx context.Context, userID string, isSuperAdmin bool) ([]ProviderConfig, error) {
	all, err := r.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	out := []ProviderConfig{}
	for _, p := range all {
		if isSuperAdmin {
			if p.UserID == "" || p.UserID == userID {
				out = append(out, p)
			}
		} else if p.UserID == userID {
			out = append(out, p)
		}
	}
	return out, nil
}

// AssertProviderOwner verifies that the user owns the provider (or is superadmin managing a global/default provider).
func (r *Router) AssertProviderOwner(ctx context.Context, providerID, userID string, isSuperAdmin bool) bool {
	var ownerID string
	err := r.store.Pool.QueryRow(ctx, `SELECT COALESCE(user_id::text,'') FROM llm_providers WHERE id=$1`, providerID).Scan(&ownerID)
	if err != nil {
		return false
	}
	if isSuperAdmin {
		return true
	}
	return ownerID != "" && ownerID == userID
}

// ActiveDefaultProviderName returns the highest-priority enabled Super Admin / global default provider name (if any).
func (r *Router) ActiveDefaultProviderName(ctx context.Context) string {
	var name string
	_ = r.store.Pool.QueryRow(ctx, `
		SELECT lp.name
		FROM llm_providers lp
		LEFT JOIN users u ON u.id = lp.user_id
		WHERE lp.is_enabled = TRUE AND (lp.user_id IS NULL OR u.role = 'superadmin')
		ORDER BY lp.priority ASC, lp.created_at ASC
		LIMIT 1
	`).Scan(&name)
	return name
}

func (r *Router) getProviderWithSecret(ctx context.Context, id string) (*ProviderConfig, error) {
	var p ProviderConfig
	var encKey string
	err := r.store.Pool.QueryRow(ctx, `
		SELECT id, COALESCE(user_id::text,''), name, provider_type, base_url, api_key_enc, default_model, is_enabled, is_local,
		       priority, context_window, temperature, timeout_seconds, monthly_budget_usd,
		       rate_limit_rpm, data_sharing_policy, health_status, last_checked_at, last_error,
		       extra_config, created_at, updated_at
		FROM llm_providers WHERE id=$1
	`, id).Scan(
		&p.ID, &p.UserID, &p.Name, &p.ProviderType, &p.BaseURL, &encKey, &p.DefaultModel,
		&p.IsEnabled, &p.IsLocal, &p.Priority, &p.ContextWindow, &p.Temperature,
		&p.TimeoutSeconds, &p.MonthlyBudgetUSD, &p.RateLimitRPM, &p.DataSharingPolicy,
		&p.HealthStatus, &p.LastCheckedAt, &p.LastError, &p.ExtraConfig, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.HasAPIKey = encKey != ""
	if encKey != "" {
		plain, err := r.vault.Open(encKey, apiKeyAAD)
		if err != nil {
			return nil, fmt.Errorf("decrypt provider key: %w", err)
		}
		p.APIKey = plain
	}
	return &p, nil
}

// CreateProvider validates SSRF/config, encrypts the API key at rest, and saves a provider.
func (r *Router) CreateProvider(ctx context.Context, cfg ProviderConfig) (*ProviderConfig, error) {
	if strings.TrimSpace(cfg.Name) == "" {
		return nil, errors.New("provider name is required")
	}
	if cfg.ContextWindow <= 0 {
		cfg.ContextWindow = 128000
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 90
	}
	if cfg.Priority <= 0 {
		cfg.Priority = 100
	}
	if cfg.MonthlyBudgetUSD <= 0 {
		cfg.MonthlyBudgetUSD = 50.0
	}
	if cfg.RateLimitRPM <= 0 {
		cfg.RateLimitRPM = 60
	}
	if cfg.ProviderType == ProviderOllama {
		cfg.IsLocal = true
		if cfg.DataSharingPolicy == "" {
			cfg.DataSharingPolicy = "local_only"
		}
	} else if cfg.DataSharingPolicy == "" {
		cfg.DataSharingPolicy = "explicit_consent"
	}
	if cfg.ExtraConfig == nil {
		cfg.ExtraConfig = map[string]any{}
	}
	encKey, err := r.vault.Seal(cfg.APIKey, apiKeyAAD)
	if err != nil {
		return nil, err
	}
	var uidPtr *string
	if strings.TrimSpace(cfg.UserID) != "" {
		u := strings.TrimSpace(cfg.UserID)
		uidPtr = &u
	}
	var out ProviderConfig
	err = r.store.Pool.QueryRow(ctx, `
		INSERT INTO llm_providers (
			user_id, name, provider_type, base_url, api_key_enc, default_model, is_enabled, is_local,
			priority, context_window, temperature, timeout_seconds, monthly_budget_usd,
			rate_limit_rpm, data_sharing_policy, extra_config
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		RETURNING id, COALESCE(user_id::text,''), name, provider_type, base_url, default_model, is_enabled, is_local,
		          priority, context_window, temperature, timeout_seconds, monthly_budget_usd,
		          rate_limit_rpm, data_sharing_policy, health_status, last_checked_at, last_error,
		          extra_config, created_at, updated_at
	`, uidPtr, cfg.Name, cfg.ProviderType, cfg.BaseURL, encKey, cfg.DefaultModel, cfg.IsEnabled, cfg.IsLocal,
		cfg.Priority, cfg.ContextWindow, cfg.Temperature, cfg.TimeoutSeconds, cfg.MonthlyBudgetUSD,
		cfg.RateLimitRPM, cfg.DataSharingPolicy, cfg.ExtraConfig,
	).Scan(
		&out.ID, &out.UserID, &out.Name, &out.ProviderType, &out.BaseURL, &out.DefaultModel, &out.IsEnabled, &out.IsLocal,
		&out.Priority, &out.ContextWindow, &out.Temperature, &out.TimeoutSeconds, &out.MonthlyBudgetUSD,
		&out.RateLimitRPM, &out.DataSharingPolicy, &out.HealthStatus, &out.LastCheckedAt, &out.LastError,
		&out.ExtraConfig, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.HasAPIKey = encKey != ""
	r.allowProviderEndpoint(out)
	return &out, nil
}

// UpdateProvider modifies provider configuration (preserving existing encrypted key if APIKey is empty).
func (r *Router) UpdateProvider(ctx context.Context, id string, cfg ProviderConfig) (*ProviderConfig, error) {
	existing, err := r.getProviderWithSecret(ctx, id)
	if err != nil {
		return nil, err
	}
	keyToStore := existing.APIKey
	if cfg.APIKey != "" {
		keyToStore = cfg.APIKey
	}
	encKey, err := r.vault.Seal(keyToStore, apiKeyAAD)
	if err != nil {
		return nil, err
	}
	if cfg.Name == "" {
		cfg.Name = existing.Name
	}
	if cfg.ProviderType == "" {
		cfg.ProviderType = existing.ProviderType
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = existing.BaseURL
	}
	if cfg.DefaultModel == "" {
		cfg.DefaultModel = existing.DefaultModel
	}
	if cfg.ContextWindow <= 0 {
		cfg.ContextWindow = existing.ContextWindow
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = existing.TimeoutSeconds
	}
	if cfg.MonthlyBudgetUSD <= 0 {
		cfg.MonthlyBudgetUSD = existing.MonthlyBudgetUSD
	}
	if cfg.DataSharingPolicy == "" {
		cfg.DataSharingPolicy = existing.DataSharingPolicy
	}
	if cfg.ExtraConfig == nil {
		cfg.ExtraConfig = existing.ExtraConfig
	}

	var out ProviderConfig
	err = r.store.Pool.QueryRow(ctx, `
		UPDATE llm_providers SET
			name=$2, provider_type=$3, base_url=$4, api_key_enc=$5, default_model=$6,
			is_enabled=$7, is_local=$8, priority=$9, context_window=$10, temperature=$11,
			timeout_seconds=$12, monthly_budget_usd=$13, rate_limit_rpm=$14,
			data_sharing_policy=$15, extra_config=$16, updated_at=NOW()
		WHERE id=$1
		RETURNING id, name, provider_type, base_url, default_model, is_enabled, is_local,
		          priority, context_window, temperature, timeout_seconds, monthly_budget_usd,
		          rate_limit_rpm, data_sharing_policy, health_status, last_checked_at, last_error,
		          extra_config, created_at, updated_at
	`, id, cfg.Name, cfg.ProviderType, cfg.BaseURL, encKey, cfg.DefaultModel,
		cfg.IsEnabled, cfg.IsLocal, cfg.Priority, cfg.ContextWindow, cfg.Temperature,
		cfg.TimeoutSeconds, cfg.MonthlyBudgetUSD, cfg.RateLimitRPM, cfg.DataSharingPolicy, cfg.ExtraConfig,
	).Scan(
		&out.ID, &out.Name, &out.ProviderType, &out.BaseURL, &out.DefaultModel, &out.IsEnabled, &out.IsLocal,
		&out.Priority, &out.ContextWindow, &out.Temperature, &out.TimeoutSeconds, &out.MonthlyBudgetUSD,
		&out.RateLimitRPM, &out.DataSharingPolicy, &out.HealthStatus, &out.LastCheckedAt, &out.LastError,
		&out.ExtraConfig, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.HasAPIKey = encKey != ""
	r.allowProviderEndpoint(out)
	return &out, nil
}

// DeleteProvider removes a provider by ID.
func (r *Router) DeleteProvider(ctx context.Context, id string) error {
	_, err := r.store.Pool.Exec(ctx, `DELETE FROM llm_providers WHERE id=$1`, id)
	return err
}

// TestProvider verifies live connectivity and updates health status & discovered models.
func (r *Router) TestProvider(ctx context.Context, id string) ([]ModelInfo, error) {
	p, err := r.getProviderWithSecret(ctx, id)
	if err != nil {
		return nil, err
	}
	r.allowProviderEndpoint(*p)
	cl, err := clientForProvider(p.ProviderType, r.httpClient)
	if err != nil {
		return nil, err
	}
	tctx, cancel := context.WithTimeout(ctx, time.Duration(maxInt(p.TimeoutSeconds, 15))*time.Second)
	defer cancel()

	if err := cl.TestConnection(tctx, *p); err != nil {
		_, _ = r.store.Pool.Exec(ctx, `
			UPDATE llm_providers SET health_status='unavailable', last_error=$2, last_checked_at=NOW(), updated_at=NOW() WHERE id=$1
		`, id, err.Error())
		return nil, err
	}
	models, _ := cl.ListModels(tctx, *p)
	for _, m := range models {
		_, _ = r.store.Pool.Exec(ctx, `
			INSERT INTO llm_models (provider_id, model_id, display_name, context_window, cost_in_per_1m, cost_out_per_1m, supports_json, supports_streaming)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			ON CONFLICT (provider_id, model_id) DO UPDATE SET display_name=EXCLUDED.display_name, context_window=EXCLUDED.context_window
		`, id, m.ModelID, m.DisplayName, m.ContextWindow, m.CostInPer1M, m.CostOutPer1M, m.SupportsJSON, m.SupportsStreaming)
	}
	_, _ = r.store.Pool.Exec(ctx, `
		UPDATE llm_providers SET health_status='healthy', last_error='', last_checked_at=NOW(), updated_at=NOW() WHERE id=$1
	`, id)
	return models, nil
}

// SetRoleAssignment assigns a preferred provider/model and fallbacks to an agent role.
func (r *Router) SetRoleAssignment(ctx context.Context, a RoleAssignment) error {
	if a.FallbackIDs == nil {
		a.FallbackIDs = []string{}
	}
	var pid *string
	if strings.TrimSpace(a.ProviderID) != "" {
		pid = &a.ProviderID
	}
	_, err := r.store.Pool.Exec(ctx, `
		INSERT INTO llm_role_assignments (agent_role, provider_id, model_id, fallback_ids, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (agent_role) DO UPDATE SET provider_id=EXCLUDED.provider_id, model_id=EXCLUDED.model_id, fallback_ids=EXCLUDED.fallback_ids, updated_at=NOW()
	`, a.AgentRole, pid, a.ModelID, a.FallbackIDs)
	return err
}

// ListRoleAssignments returns all agent-to-model routing rules.
func (r *Router) ListRoleAssignments(ctx context.Context) ([]RoleAssignment, error) {
	rows, err := r.store.Pool.Query(ctx, `
		SELECT agent_role, COALESCE(provider_id::text, ''), model_id, fallback_ids
		FROM llm_role_assignments ORDER BY agent_role ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RoleAssignment
	for rows.Next() {
		var a RoleAssignment
		if err := rows.Scan(&a.AgentRole, &a.ProviderID, &a.ModelID, &a.FallbackIDs); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type userIDCtxKey struct{}

// WithUserID attaches the active user_id to ctx so LLM calls prefer that user's own LLM providers
// and fall back to the Super Admin's active default LLM only when the user has not configured one.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDCtxKey{}, strings.TrimSpace(userID))
}

func userIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(userIDCtxKey{}).(string); ok {
		return v
	}
	return ""
}

type taskMetaCtxKey struct{}

type taskMeta struct {
	TaskID   string
	WorkerID string
}

// WithTaskMeta attaches task_id and worker_id to ctx so nested LLM calls (CV, Cover Letter, Goal, etc.)
// automatically attribute token usage and spend to the originating task and worker.
func WithTaskMeta(ctx context.Context, taskID, workerID string) context.Context {
	return context.WithValue(ctx, taskMetaCtxKey{}, taskMeta{TaskID: taskID, WorkerID: workerID})
}

func taskMetaFromContext(ctx context.Context) taskMeta {
	if v, ok := ctx.Value(taskMetaCtxKey{}).(taskMeta); ok {
		return v
	}
	return taskMeta{}
}

// Complete routes an LLM request across role preferences, provider chains, rotation, and automatic failover.
func (r *Router) Complete(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if meta := taskMetaFromContext(ctx); meta.TaskID != "" || meta.WorkerID != "" {
		if req.TaskID == "" {
			req.TaskID = meta.TaskID
		}
		if req.WorkerID == "" {
			req.WorkerID = meta.WorkerID
		}
	}
	candidates, modelOverride, err := r.resolveCandidateProviders(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, errors.New("no enabled LLM providers are available")
	}

	var errs []string
	for _, p := range candidates {
		// Enforce candidate CV cloud data-sharing policy
		if req.ContainsPrivateCV && !p.IsLocal && p.DataSharingPolicy != "allowed" && !req.CloudDataConsent {
			errs = append(errs, fmt.Sprintf("%s skipped: cloud CV data-sharing consent not enabled", p.Name))
			continue
		}
		// Enforce monthly provider budget
		if p.MonthlyBudgetUSD > 0 {
			spent := r.providerMonthlySpend(ctx, p.ID)
			if spent >= p.MonthlyBudgetUSD {
				errs = append(errs, fmt.Sprintf("%s skipped: monthly budget ($%.2f) reached", p.Name, p.MonthlyBudgetUSD))
				continue
			}
		}

		r.allowProviderEndpoint(p)
		cl, err := clientForProvider(p.ProviderType, r.httpClient)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", p.Name, err))
			continue
		}
		callReq := req
		if callReq.Model == "" && modelOverride != "" {
			callReq.Model = modelOverride
		}
		// Serialize concurrent calls to local/LAN Ollama GPU (1 in-flight over Keep-Alive) to prevent Windows/WARP WSAEACCES socket bursts & i/o timeouts!
		var releaseLocal func()
		isPrivateHost := p.IsLocal || strings.Contains(p.BaseURL, "192.168.") || strings.Contains(p.BaseURL, "127.0.0.1") || strings.Contains(p.BaseURL, "localhost") || strings.Contains(p.BaseURL, ":11434")
		if isPrivateHost && r.localSem != nil {
			select {
			case r.localSem <- struct{}{}:
				releaseLocal = func() { <-r.localSem }
			case <-ctx.Done():
				errs = append(errs, fmt.Sprintf("%s skipped: %v", p.Name, ctx.Err()))
				continue
			}
		}

		var resp *ChatResponse
		for attempt := 0; attempt < 3; attempt++ {
			tctx, cancel := context.WithTimeout(ctx, time.Duration(maxInt(p.TimeoutSeconds, 45))*time.Second)
			resp, err = cl.Complete(tctx, p, callReq)
			cancel()
			if err == nil {
				break
			}
			lowErr := strings.ToLower(err.Error())
			if attempt < 2 && (strings.Contains(lowErr, "connectex") || strings.Contains(lowErr, "i/o timeout") || strings.Contains(lowErr, "deadline exceeded") || strings.Contains(lowErr, "access a socket") || strings.Contains(lowErr, "aborted") || strings.Contains(lowErr, "connection reset") || strings.Contains(lowErr, "eof")) {
				time.Sleep(time.Duration(600*(attempt+1)) * time.Millisecond)
				continue
			}
			break
		}
		if releaseLocal != nil {
			releaseLocal()
		}
		if err != nil {
			r.recordUsage(ctx, p, pickModel(callReq.Model, p.DefaultModel, ""), req, "", 0, 0, 0, 0, 0, 0, false, err.Error())
			_, _ = r.store.Pool.Exec(ctx, `UPDATE llm_providers SET health_status='degraded', last_error=$2, last_checked_at=NOW() WHERE id=$1`, p.ID, err.Error())
			errs = append(errs, fmt.Sprintf("%s failed: %v", p.Name, err))
			continue
		}

		r.recordUsage(ctx, p, resp.Model, req, resp.Content, resp.TokensIn, resp.TokensOut, resp.CacheReadTokens, resp.CacheWriteTokens, resp.CostUSD, resp.LatencyMS, true, "")
		_, _ = r.store.Pool.Exec(ctx, `UPDATE llm_providers SET health_status='healthy', last_error='', last_checked_at=NOW() WHERE id=$1`, p.ID)
		return resp, nil
	}
	return nil, fmt.Errorf("all LLM providers failed: %s", strings.Join(errs, "; "))
}

// CompleteJSON invokes Complete with ExpectJSON=true, validates JSON syntax, and unmarshals into dst.
func (r *Router) CompleteJSON(ctx context.Context, req ChatRequest, dst any) (*ChatResponse, error) {
	req.ExpectJSON = true
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := r.Complete(ctx, req)
		if err != nil {
			return nil, err
		}
		cleaned := extractJSONPayload(resp.Content)
		if err := json.Unmarshal([]byte(cleaned), dst); err != nil {
			lastErr = fmt.Errorf("malformed structured JSON output from %s: %w", resp.ProviderName, err)
			req.Messages = append(req.Messages,
				ChatMessage{Role: "assistant", Content: resp.Content},
				ChatMessage{Role: "user", Content: "Your previous response was not valid JSON. Return ONLY valid raw JSON matching the schema with no markdown fences."},
			)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

// GetUserPlatformTokenQuota computes a user's starter token quota on the Super Admin's default LLM.
func (r *Router) GetUserPlatformTokenQuota(ctx context.Context, userID string) (*PlatformTokenQuotaStatus, error) {
	st := &PlatformTokenQuotaStatus{
		TokenQuota:          50000,
		DefaultProviderName: r.ActiveDefaultProviderName(ctx),
		ContactEmail:        "info@soluotech.com",
	}
	if strings.TrimSpace(userID) == "" {
		st.UnlimitedPlatformTokens = true
		return st, nil
	}
	var role string
	_ = r.store.Pool.QueryRow(ctx, `
		SELECT role, COALESCE(platform_token_quota, 50000), COALESCE(unlimited_platform_tokens, FALSE)
		FROM users WHERE id = $1
	`, userID).Scan(&role, &st.TokenQuota, &st.UnlimitedPlatformTokens)
	if role == "superadmin" || role == "admin" {
		st.UnlimitedPlatformTokens = true
	}
	var ownEnabled int
	_ = r.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM llm_providers WHERE user_id = $1 AND is_enabled = TRUE`, userID).Scan(&ownEnabled)
	st.HasOwnLLM = ownEnabled > 0
	st.UsingPlatformDefault = !st.HasOwnLLM && role != "superadmin"

	// Count tokens this user consumed on platform/default providers (providers not owned by this user)
	_ = r.store.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(u.tokens_in + u.tokens_out), 0)
		FROM llm_usage u
		LEFT JOIN llm_providers lp ON lp.id = u.provider_id
		WHERE u.user_id = $1
		  AND (lp.user_id IS NULL OR lp.user_id <> $1)
	`, userID).Scan(&st.TokensUsed)

	if st.UsingPlatformDefault && !st.UnlimitedPlatformTokens && st.TokenQuota > 0 && st.TokensUsed >= st.TokenQuota {
		st.QuotaExceeded = true
	}
	return st, nil
}

func (r *Router) resolveCandidateProviders(ctx context.Context, req ChatRequest) ([]ProviderConfig, string, error) {
	all, err := r.ListProviders(ctx)
	if err != nil {
		return nil, "", err
	}

	// Determine effective user_id from context or task ownership
	uid := userIDFromContext(ctx)
	if uid == "" && req.TaskID != "" {
		_ = r.store.Pool.QueryRow(ctx, `SELECT user_id::text FROM tasks WHERE id=$1`, req.TaskID).Scan(&uid)
	}

	// Identify Super Admin user IDs so Super Admin's active providers serve as the default fallback
	superAdminIDs := map[string]bool{}
	if saRows, err := r.store.Pool.Query(ctx, `SELECT id::text FROM users WHERE role='superadmin'`); err == nil {
		defer saRows.Close()
		for saRows.Next() {
			var sid string
			if saRows.Scan(&sid) == nil && sid != "" {
				superAdminIDs[sid] = true
			}
		}
	}

	// Partition enabled providers: user's own providers vs Super Admin / global default providers
	var userOwned []ProviderConfig
	var defaultPool []ProviderConfig
	for _, p := range all {
		if !p.IsEnabled {
			continue
		}
		if uid != "" && p.UserID == uid {
			userOwned = append(userOwned, p)
		}
		if p.UserID == "" || superAdminIDs[p.UserID] {
			defaultPool = append(defaultPool, p)
		}
	}

	// Strict per-user routing rule:
	// - If the user has configured at least one enabled LLM of their own, use ONLY their own LLMs.
	// - Otherwise (if and only if the user has not set any enabled LLM), fall back to the Super Admin / global active default
	//   as long as the user has not exceeded their free starter token quota (or has Unlimited Platform Tokens enabled).
	selectedPool := defaultPool
	if len(userOwned) > 0 {
		selectedPool = userOwned
	} else if uid != "" {
		if quota, qErr := r.GetUserPlatformTokenQuota(ctx, uid); qErr == nil && quota.QuotaExceeded {
			return nil, "", fmt.Errorf("free starter token quota exceeded (%d / %d tokens used). Please connect your own LLM provider in /providers for unlimited usage, or contact %s to activate unlimited platform tokens", quota.TokensUsed, quota.TokenQuota, quota.ContactEmail)
		}
	}

	enabledByID := map[string]ProviderConfig{}
	var enabledOrder []ProviderConfig
	for _, p := range selectedPool {
		full, err := r.getProviderWithSecret(ctx, p.ID)
		if err != nil {
			continue
		}
		enabledByID[p.ID] = *full
		enabledOrder = append(enabledOrder, *full)
	}
	if len(enabledOrder) == 0 {
		return nil, "", nil
	}

	var orderedIDs []string
	var modelOverride string

	// 1. Explicit preferred provider
	if req.PreferredProvider != "" {
		orderedIDs = append(orderedIDs, req.PreferredProvider)
	}
	// 2. Role-specific assignment
	if req.AgentRole != "" {
		var pid, mid string
		var fallbacks []string
		err := r.store.Pool.QueryRow(ctx, `
			SELECT COALESCE(provider_id::text,''), model_id, fallback_ids
			FROM llm_role_assignments WHERE agent_role=$1
		`, req.AgentRole).Scan(&pid, &mid, &fallbacks)
		if err == nil {
			if pid != "" {
				orderedIDs = append(orderedIDs, pid)
			}
			if mid != "" {
				modelOverride = mid
			}
			orderedIDs = append(orderedIDs, fallbacks...)
		}
	}
	// 3. Task-level chain with optional rotation
	if len(req.ProviderChain) > 0 {
		chain := append([]string(nil), req.ProviderChain...)
		if req.RotateProviders && len(chain) > 1 {
			idx := int(r.rotCounter.Add(1)-1) % len(chain)
			chain = append(chain[idx:], chain[:idx]...)
		}
		orderedIDs = append(orderedIDs, chain...)
	}
	// 4. All remaining enabled providers sorted by priority as automatic fallback
	for _, p := range enabledOrder {
		orderedIDs = append(orderedIDs, p.ID)
	}

	seen := map[string]bool{}
	var result []ProviderConfig
	for _, id := range orderedIDs {
		if seen[id] {
			continue
		}
		if p, ok := enabledByID[id]; ok {
			seen[id] = true
			result = append(result, p)
		}
	}
	return result, modelOverride, nil
}

func (r *Router) providerMonthlySpend(ctx context.Context, providerID string) float64 {
	var sum float64
	_ = r.store.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(cost_usd), 0) FROM llm_usage
		WHERE provider_id = $1 AND created_at >= date_trunc('month', NOW())
	`, providerID).Scan(&sum)
	return sum
}

func (r *Router) recordUsage(ctx context.Context, p ProviderConfig, model string, req ChatRequest, respText string, tin, tout, cacheRead, cacheWrite int64, cost float64, latency int, ok bool, errMsg string) {
	var taskID *string
	if strings.TrimSpace(req.TaskID) != "" {
		taskID = &req.TaskID
	}
	uid := userIDFromContext(ctx)
	if uid == "" && taskID != nil {
		_ = r.store.Pool.QueryRow(ctx, `SELECT user_id::text FROM tasks WHERE id=$1`, *taskID).Scan(&uid)
	}
	var uidPtr *string
	if uid != "" {
		uidPtr = &uid
	}
	_, _ = r.store.Pool.Exec(ctx, `
		INSERT INTO llm_usage (user_id, provider_id, provider_name, model_id, task_id, worker_id, agent_role, tokens_in, tokens_out, cache_read_tokens, cache_write_tokens, cost_usd, latency_ms, success, error_message)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	`, uidPtr, p.ID, p.Name, model, taskID, req.WorkerID, req.AgentRole, tin, tout, cacheRead, cacheWrite, cost, latency, ok, errMsg)

	var userPromptBuilder strings.Builder
	for _, m := range req.Messages {
		if userPromptBuilder.Len() > 0 {
			userPromptBuilder.WriteString("\n---\n")
		}
		userPromptBuilder.WriteString(m.Role)
		userPromptBuilder.WriteString(": ")
		userPromptBuilder.WriteString(m.Content)
	}
	_, _ = r.store.Pool.Exec(ctx, `
		INSERT INTO llm_records (
			user_id, provider_id, provider_name, provider_type, model_id, task_id, worker_id, agent_role,
			system_prompt, user_prompt, response_text, tokens_in, tokens_out, cache_read_tokens, cache_write_tokens, cost_usd, latency_ms, success, error_message
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
	`, uidPtr, p.ID, p.Name, string(p.ProviderType), model, taskID, req.WorkerID, req.AgentRole,
		truncateForLog(req.SystemPrompt, 2000), truncateForLog(userPromptBuilder.String(), 4000),
		truncateForLog(respText, 4000), tin, tout, cacheRead, cacheWrite, cost, latency, ok, errMsg)

	if taskID != nil && ok {
		_, _ = r.store.Pool.Exec(ctx, `
			UPDATE tasks SET tokens_used = tokens_used + $2, spend_usd = spend_usd + $3, updated_at = NOW()
			WHERE id = $1
		`, *taskID, tin+tout, cost)
	}
}

func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "...[truncated]"
}

// GetUsageSummary returns aggregate token & estimated cost telemetry strictly scoped to the user in ctx.
func (r *Router) GetUsageSummary(ctx context.Context) (*UsageSummary, error) {
	uid := userIDFromContext(ctx)
	sum := &UsageSummary{
		ByProvider: map[string]int64{},
		CostByRole: map[string]float64{},
	}
	err := r.store.Pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(tokens_in),0), COALESCE(SUM(tokens_out),0),
		       COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_write_tokens),0), COALESCE(SUM(cost_usd),0)
		FROM llm_usage
		WHERE ($1 = '' OR user_id::text = $1)
	`, uid).Scan(&sum.TotalRequests, &sum.TotalTokensIn, &sum.TotalTokensOut, &sum.TotalCacheRead, &sum.TotalCacheWrite, &sum.TotalCostUSD)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.Pool.Query(ctx, `
		SELECT provider_name, COALESCE(SUM(tokens_in+tokens_out),0)
		FROM llm_usage
		WHERE ($1 = '' OR user_id::text = $1)
		GROUP BY provider_name
	`, uid)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int64
			if rows.Scan(&k, &v) == nil {
				sum.ByProvider[k] = v
			}
		}
	}
	r2, err := r.store.Pool.Query(ctx, `
		SELECT agent_role, COALESCE(SUM(cost_usd),0)
		FROM llm_usage
		WHERE ($1 = '' OR user_id::text = $1)
		GROUP BY agent_role
	`, uid)
	if err == nil {
		defer r2.Close()
		for r2.Next() {
			var k string
			var v float64
			if r2.Scan(&k, &v) == nil {
				sum.CostByRole[k] = v
			}
		}
	}
	return sum, nil
}

// GetUsageAnalytics computes ARTEX-grade token, cache-hit, cost, model, role, task, and daily time-series telemetry scoped to user_id.
func (r *Router) GetUsageAnalytics(ctx context.Context, days int) (*TokenUsageAnalytics, error) {
	uid := userIDFromContext(ctx)
	if days <= 0 {
		days = 365
	}
	if days > 730 {
		days = 730
	}
	since := time.Now().UTC().AddDate(0, 0, -days)
	out := &TokenUsageAnalytics{
		Days:       days,
		ByProvider: []ProviderTokenUsage{},
		ByModel:    []ModelTokenUsage{},
		ByRole:     []RoleTokenUsage{},
		ByTask:     []TaskTokenUsage{},
		Daily:      []DailyTokenBucket{},
	}

	if err := r.store.Pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(DISTINCT task_id) FILTER (WHERE task_id IS NOT NULL),
		       COALESCE(SUM(tokens_in),0), COALESCE(SUM(tokens_out),0),
		       COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_write_tokens),0),
		       COALESCE(SUM(cost_usd),0)
		FROM llm_usage
		WHERE created_at >= $1 AND ($2 = '' OR user_id::text = $2)
	`, since, uid).Scan(
		&out.Totals.Calls, &out.Totals.Tasks,
		&out.Totals.InputTokens, &out.Totals.OutputTokens,
		&out.Totals.CacheReadTokens, &out.Totals.CacheWriteTokens,
		&out.Totals.CostUSD,
	); err != nil {
		return nil, err
	}

	var singleActiveProvider string
	var activeProviderCount int
	_ = r.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM llm_providers WHERE is_enabled=TRUE AND ($1 = '' OR user_id::text = $1)`, uid).Scan(&activeProviderCount)
	if activeProviderCount == 1 {
		_ = r.store.Pool.QueryRow(ctx, `SELECT name FROM llm_providers WHERE is_enabled=TRUE AND ($1 = '' OR user_id::text = $1) ORDER BY priority ASC LIMIT 1`, uid).Scan(&singleActiveProvider)
	}

	if rows, err := r.store.Pool.Query(ctx, `
		SELECT COALESCE(lp.name, CASE WHEN $2 <> '' THEN $2 ELSE COALESCE(NULLIF(u.provider_name,''), 'Unknown') END) AS pname,
		       COUNT(*),
		       COUNT(DISTINCT u.task_id) FILTER (WHERE u.task_id IS NOT NULL),
		       COALESCE(SUM(u.tokens_in),0), COALESCE(SUM(u.tokens_out),0),
		       COALESCE(SUM(u.cache_read_tokens),0), COALESCE(SUM(u.cache_write_tokens),0),
		       COALESCE(SUM(u.cost_usd),0)
		FROM llm_usage u
		LEFT JOIN llm_providers lp ON lp.id = u.provider_id AND lp.is_enabled = TRUE
		WHERE u.created_at >= $1 AND ($3 = '' OR u.user_id::text = $3)
		GROUP BY 1
		ORDER BY SUM(u.tokens_in + u.tokens_out) DESC
	`, since, singleActiveProvider, uid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var row ProviderTokenUsage
			if rows.Scan(&row.ProviderName, &row.Calls, &row.Tasks, &row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CacheWriteTokens, &row.CostUSD) == nil {
				out.ByProvider = append(out.ByProvider, row)
			}
		}
	}

	if rows, err := r.store.Pool.Query(ctx, `
		SELECT COALESCE(lp.name, CASE WHEN $2 <> '' THEN $2 ELSE COALESCE(NULLIF(u.provider_name,''), 'Unknown') END) AS pname,
		       COALESCE(NULLIF(u.model_id,''), 'default'), COUNT(*),
		       COALESCE(SUM(u.tokens_in),0), COALESCE(SUM(u.tokens_out),0),
		       COALESCE(SUM(u.cache_read_tokens),0), COALESCE(SUM(u.cache_write_tokens),0),
		       COALESCE(SUM(u.cost_usd),0)
		FROM llm_usage u
		LEFT JOIN llm_providers lp ON lp.id = u.provider_id AND lp.is_enabled = TRUE
		WHERE u.created_at >= $1 AND ($3 = '' OR u.user_id::text = $3)
		GROUP BY 1, 2
		ORDER BY SUM(u.tokens_in + u.tokens_out) DESC
		LIMIT 30
	`, since, singleActiveProvider, uid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var row ModelTokenUsage
			if rows.Scan(&row.ProviderName, &row.ModelID, &row.Calls, &row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CacheWriteTokens, &row.CostUSD) == nil {
				out.ByModel = append(out.ByModel, row)
			}
		}
	}

	if rows, err := r.store.Pool.Query(ctx, `
		SELECT COALESCE(NULLIF(agent_role,''), 'general'), COUNT(*),
		       COALESCE(SUM(tokens_in),0), COALESCE(SUM(tokens_out),0),
		       COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cost_usd),0)
		FROM llm_usage
		WHERE created_at >= $1 AND ($2 = '' OR user_id::text = $2)
		GROUP BY 1
		ORDER BY SUM(tokens_in + tokens_out) DESC
		LIMIT 25
	`, since, uid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var row RoleTokenUsage
			if rows.Scan(&row.AgentRole, &row.Calls, &row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CostUSD) == nil {
				out.ByRole = append(out.ByRole, row)
			}
		}
	}

	if rows, err := r.store.Pool.Query(ctx, `
		SELECT u.task_id::text, COALESCE(t.name, 'Untitled Task'), COUNT(*),
		       COALESCE(SUM(u.tokens_in),0), COALESCE(SUM(u.tokens_out),0),
		       COALESCE(SUM(u.cache_read_tokens),0), COALESCE(SUM(u.cost_usd),0)
		FROM llm_usage u
		LEFT JOIN tasks t ON t.id = u.task_id
		WHERE u.created_at >= $1 AND u.task_id IS NOT NULL AND ($2 = '' OR u.user_id::text = $2)
		GROUP BY u.task_id, t.name
		ORDER BY SUM(u.tokens_in + u.tokens_out) DESC
		LIMIT 25
	`, since, uid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var row TaskTokenUsage
			if rows.Scan(&row.TaskID, &row.TaskName, &row.Calls, &row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CostUSD) == nil {
				out.ByTask = append(out.ByTask, row)
			}
		}
	}

	if rows, err := r.store.Pool.Query(ctx, `
		SELECT TO_CHAR(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'),
		       COALESCE(NULLIF(provider_name,''), 'Unknown'),
		       COUNT(*),
		       COALESCE(SUM(tokens_in),0), COALESCE(SUM(tokens_out),0),
		       COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_write_tokens),0),
		       COALESCE(SUM(cost_usd),0)
		FROM llm_usage
		WHERE created_at >= $1 AND ($2 = '' OR user_id::text = $2)
		GROUP BY 1, 2
		ORDER BY 1 ASC, 2 ASC
	`, since, uid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var row DailyTokenBucket
			if rows.Scan(&row.Date, &row.ProviderName, &row.Calls, &row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CacheWriteTokens, &row.CostUSD) == nil {
				out.Daily = append(out.Daily, row)
			}
		}
	}

	return out, nil
}

func extractJSONPayload(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	startObj := strings.Index(s, "{")
	startArr := strings.Index(s, "[")
	start := -1
	endChar := byte('}')
	if startObj != -1 && (startArr == -1 || startObj < startArr) {
		start = startObj
		endChar = '}'
	} else if startArr != -1 {
		start = startArr
		endChar = ']'
	}
	if start >= 0 {
		if end := strings.LastIndexByte(s, endChar); end > start {
			return s[start : end+1]
		}
	}
	return s
}
