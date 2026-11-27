package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	pluginMu sync.RWMutex
	plugins  = map[string]PluginFactory{}
)

// RegisterPlugin registers a custom provider adapter type at runtime.
func RegisterPlugin(providerType string, factory PluginFactory) {
	pluginMu.Lock()
	defer pluginMu.Unlock()
	plugins[strings.ToLower(strings.TrimSpace(providerType))] = factory
}

func clientForProvider(providerType string, httpClient *http.Client) (Client, error) {
	pt := strings.ToLower(strings.TrimSpace(providerType))
	pluginMu.RLock()
	if f, ok := plugins[pt]; ok {
		pluginMu.RUnlock()
		return f(), nil
	}
	pluginMu.RUnlock()

	switch pt {
	case ProviderOllama:
		return &ollamaClient{http: httpClient}, nil
	case ProviderAnthropic:
		return &anthropicClient{http: httpClient}, nil
	case ProviderOpenAI:
		return &openAIClient{http: httpClient, defaultBase: "https://api.openai.com/v1", useResponsesAPI: true}, nil
	case ProviderDeepSeek:
		return &openAIClient{http: httpClient, defaultBase: "https://api.deepseek.com/v1", useResponsesAPI: false}, nil
	case ProviderOpenAICompatible:
		return &openAIClient{http: httpClient, defaultBase: "http://localhost:11434/v1", useResponsesAPI: false}, nil
	case ProviderGemini:
		return &geminiClient{http: httpClient}, nil
	default:
		return nil, fmt.Errorf("unsupported LLM provider type %q", providerType)
	}
}

// ============================================================================
// 1. OLLAMA CLIENT (Local & Remote Ollama API: /api/tags, /api/chat)
// ============================================================================
type ollamaClient struct {
	http *http.Client
}

func (c *ollamaClient) baseURL(cfg ProviderConfig) string {
	b := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if b == "" {
		return "http://localhost:11434"
	}
	return strings.TrimSuffix(b, "/v1")
}

func (c *ollamaClient) TestConnection(ctx context.Context, cfg ProviderConfig) error {
	_, err := c.ListModels(ctx, cfg)
	return err
}

func (c *ollamaClient) ListModels(ctx context.Context, cfg ProviderConfig) ([]ModelInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama /api/tags returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make([]ModelInfo, 0, len(payload.Models))
	for _, m := range payload.Models {
		out = append(out, ModelInfo{
			ModelID:           m.Name,
			DisplayName:       m.Name,
			ContextWindow:     maxInt(cfg.ContextWindow, 32768),
			SupportsJSON:      true,
			SupportsStreaming: true,
		})
	}
	return out, nil
}

func (c *ollamaClient) Complete(ctx context.Context, cfg ProviderConfig, req ChatRequest) (*ChatResponse, error) {
	start := time.Now()
	model := pickModel(req.Model, cfg.DefaultModel, "llama3.1:8b")
	temp := pickTemp(req.Temperature, cfg.Temperature)
	stream := req.OnStreamChunk != nil

	msgs := make([]map[string]string, 0, len(req.Messages)+1)
	if req.SystemPrompt != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": req.SystemPrompt})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	body := map[string]any{
		"model":    model,
		"messages": msgs,
		"stream":   stream,
		"options": map[string]any{
			"temperature": temp,
			"num_ctx":     maxInt(cfg.ContextWindow, 16384),
		},
	}
	if req.ExpectJSON {
		body["format"] = "json"
	}
	rawBody, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(cfg)+"/api/chat", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("ollama HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	var content strings.Builder
	var tin, tout int64
	if stream {
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			var chunk struct {
				Message         struct{ Content string `json:"content"` } `json:"message"`
				Done            bool                                      `json:"done"`
				PromptEvalCount int64                                     `json:"prompt_eval_count"`
				EvalCount       int64                                     `json:"eval_count"`
			}
			if err := json.Unmarshal(scanner.Bytes(), &chunk); err == nil {
				if chunk.Message.Content != "" {
					content.WriteString(chunk.Message.Content)
					req.OnStreamChunk(chunk.Message.Content)
				}
				if chunk.Done {
					tin = chunk.PromptEvalCount
					tout = chunk.EvalCount
				}
			}
		}
	} else {
		var parsed struct {
			Message         struct{ Content string `json:"content"` } `json:"message"`
			PromptEvalCount int64                                     `json:"prompt_eval_count"`
			EvalCount       int64                                     `json:"eval_count"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return nil, fmt.Errorf("decode ollama response: %w", err)
		}
		content.WriteString(parsed.Message.Content)
		tin = parsed.PromptEvalCount
		tout = parsed.EvalCount
	}

	return &ChatResponse{
		Content:      content.String(),
		ProviderID:   cfg.ID,
		ProviderName: cfg.Name,
		ProviderType: cfg.ProviderType,
		Model:        model,
		TokensIn:     tin,
		TokensOut:    tout,
		CostUSD:      0, // Local Ollama execution
		LatencyMS:    int(time.Since(start).Milliseconds()),
	}, nil
}

// ============================================================================
// 2. ANTHROPIC CLAUDE CLIENT (/v1/messages)
// ============================================================================
type anthropicClient struct {
	http *http.Client
}

func (c *anthropicClient) baseURL(cfg ProviderConfig) string {
	b := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if b == "" {
		return "https://api.anthropic.com"
	}
	return b
}

func (c *anthropicClient) TestConnection(ctx context.Context, cfg ProviderConfig) error {
	if cfg.APIKey == "" {
		return errors.New("Anthropic API key is required")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/v1/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("anthropic connection check returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *anthropicClient) ListModels(ctx context.Context, cfg ProviderConfig) ([]ModelInfo, error) {
	defaults := []ModelInfo{
		{ModelID: "claude-sonnet-4-5", DisplayName: "Claude Sonnet 4.5", ContextWindow: 200000, CostInPer1M: 3.0, CostOutPer1M: 15.0, SupportsJSON: true, SupportsStreaming: true},
		{ModelID: "claude-3-7-sonnet-latest", DisplayName: "Claude 3.7 Sonnet", ContextWindow: 200000, CostInPer1M: 3.0, CostOutPer1M: 15.0, SupportsJSON: true, SupportsStreaming: true},
		{ModelID: "claude-3-5-haiku-latest", DisplayName: "Claude 3.5 Haiku", ContextWindow: 200000, CostInPer1M: 0.8, CostOutPer1M: 4.0, SupportsJSON: true, SupportsStreaming: true},
	}
	if cfg.APIKey == "" {
		return defaults, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/v1/models", nil)
	if err != nil {
		return defaults, nil
	}
	req.Header.Set("x-api-key", cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.http.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return defaults, nil
	}
	defer resp.Body.Close()
	var payload struct {
		Data []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || len(payload.Data) == 0 {
		return defaults, nil
	}
	out := make([]ModelInfo, 0, len(payload.Data))
	for _, m := range payload.Data {
		name := m.DisplayName
		if name == "" {
			name = m.ID
		}
		out = append(out, ModelInfo{ModelID: m.ID, DisplayName: name, ContextWindow: 200000, CostInPer1M: 3.0, CostOutPer1M: 15.0, SupportsJSON: true, SupportsStreaming: true})
	}
	return out, nil
}

func (c *anthropicClient) Complete(ctx context.Context, cfg ProviderConfig, req ChatRequest) (*ChatResponse, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Anthropic API key is not configured")
	}
	start := time.Now()
	model := pickModel(req.Model, cfg.DefaultModel, "claude-sonnet-4-5")
	maxTok := req.MaxTokens
	if maxTok <= 0 {
		maxTok = 4096
	}
	msgs := make([]map[string]string, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := m.Role
		if role == "system" {
			continue
		}
		msgs = append(msgs, map[string]string{"role": role, "content": m.Content})
	}
	body := map[string]any{
		"model":       model,
		"max_tokens":  maxTok,
		"temperature": pickTemp(req.Temperature, cfg.Temperature),
		"messages":    msgs,
	}
	if req.SystemPrompt != "" {
		body["system"] = req.SystemPrompt
	}
	rawBody, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(cfg)+"/v1/messages", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", cfg.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("anthropic rate limited (429)")
	}
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("anthropic HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode anthropic response: %w", err)
	}
	var out strings.Builder
	for _, b := range parsed.Content {
		if b.Type == "text" {
			out.WriteString(b.Text)
		}
	}
	totalInput := parsed.Usage.InputTokens + parsed.Usage.CacheReadInputTokens + parsed.Usage.CacheCreationInputTokens
	cost := estimateCost(cfg.ProviderType, model, parsed.Usage.InputTokens, parsed.Usage.OutputTokens)
	return &ChatResponse{
		Content:          out.String(),
		ProviderID:       cfg.ID,
		ProviderName:     cfg.Name,
		ProviderType:     cfg.ProviderType,
		Model:            model,
		TokensIn:         totalInput,
		TokensOut:        parsed.Usage.OutputTokens,
		CacheReadTokens:  parsed.Usage.CacheReadInputTokens,
		CacheWriteTokens: parsed.Usage.CacheCreationInputTokens,
		CostUSD:          cost,
		LatencyMS:        int(time.Since(start).Milliseconds()),
	}, nil
}

// ============================================================================
// 3. OPENAI / DEEPSEEK / OPENAI-COMPATIBLE CLIENT
// ============================================================================
type openAIClient struct {
	http            *http.Client
	defaultBase     string
	useResponsesAPI bool
}

func (c *openAIClient) baseURL(cfg ProviderConfig) string {
	b := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if b == "" {
		return c.defaultBase
	}
	return b
}

func (c *openAIClient) TestConnection(ctx context.Context, cfg ProviderConfig) error {
	if cfg.ProviderType != ProviderOpenAICompatible && cfg.APIKey == "" {
		return fmt.Errorf("%s API key is required", cfg.ProviderType)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/models", nil)
	if err != nil {
		return err
	}
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s /models returned HTTP %d", cfg.ProviderType, resp.StatusCode)
	}
	return nil
}

func (c *openAIClient) ListModels(ctx context.Context, cfg ProviderConfig) ([]ModelInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/models", nil)
	if err != nil {
		return nil, err
	}
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return defaultModelsFor(cfg.ProviderType), nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return defaultModelsFor(cfg.ProviderType), nil
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || len(payload.Data) == 0 {
		return defaultModelsFor(cfg.ProviderType), nil
	}
	out := make([]ModelInfo, 0, len(payload.Data))
	for _, m := range payload.Data {
		out = append(out, ModelInfo{ModelID: m.ID, DisplayName: m.ID, ContextWindow: 128000, SupportsJSON: true, SupportsStreaming: true})
	}
	return out, nil
}

func (c *openAIClient) Complete(ctx context.Context, cfg ProviderConfig, req ChatRequest) (*ChatResponse, error) {
	if cfg.ProviderType != ProviderOpenAICompatible && cfg.APIKey == "" {
		return nil, fmt.Errorf("%s API key is not configured", cfg.ProviderType)
	}
	start := time.Now()
	fallbackModel := "gpt-4.1-mini"
	if cfg.ProviderType == ProviderDeepSeek {
		fallbackModel = "deepseek-chat"
	}
	model := pickModel(req.Model, cfg.DefaultModel, fallbackModel)

	msgs := make([]map[string]string, 0, len(req.Messages)+1)
	if req.SystemPrompt != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": req.SystemPrompt})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}

	body := map[string]any{
		"model":       model,
		"messages":    msgs,
		"temperature": pickTemp(req.Temperature, cfg.Temperature),
	}
	if req.MaxTokens > 0 {
		maxTok := req.MaxTokens
		if strings.Contains(strings.ToLower(model), "gemma4") && maxTok < 900 {
			maxTok = 900
		}
		body["max_tokens"] = maxTok
	} else if strings.Contains(strings.ToLower(model), "gemma4") {
		body["max_tokens"] = 1400
	}
	if req.ExpectJSON {
		body["response_format"] = map[string]string{"type": "json_object"}
	}

	rawBody, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(cfg)+"/chat/completions", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%s rate limited (429)", cfg.ProviderType)
	}
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("%s HTTP %d: %s", cfg.ProviderType, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				Reasoning string `json:"reasoning"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens        int64 `json:"prompt_tokens"`
			CompletionTokens    int64 `json:"completion_tokens"`
			PromptCacheHit      int64 `json:"prompt_cache_hit_tokens"`
			PromptTokensDetails struct {
				CachedTokens int64 `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode %s response: %w", cfg.ProviderType, err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("%s returned empty choices", cfg.ProviderType)
	}
	cached := parsed.Usage.PromptTokensDetails.CachedTokens
	if cached == 0 && parsed.Usage.PromptCacheHit > 0 {
		cached = parsed.Usage.PromptCacheHit
	}
	outContent := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if outContent == "" {
		outContent = strings.TrimSpace(parsed.Choices[0].Message.Reasoning)
	}
	cost := estimateCost(cfg.ProviderType, model, parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens)
	return &ChatResponse{
		Content:         outContent,
		ProviderID:      cfg.ID,
		ProviderName:    cfg.Name,
		ProviderType:    cfg.ProviderType,
		Model:           model,
		TokensIn:        parsed.Usage.PromptTokens,
		TokensOut:       parsed.Usage.CompletionTokens,
		CacheReadTokens: cached,
		CostUSD:         cost,
		LatencyMS:       int(time.Since(start).Milliseconds()),
	}, nil
}

// ============================================================================
// 4. GOOGLE GEMINI CLIENT (/v1beta/models/{model}:generateContent)
// ============================================================================
type geminiClient struct {
	http *http.Client
}

func (c *geminiClient) baseURL(cfg ProviderConfig) string {
	b := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if b == "" {
		return "https://generativelanguage.googleapis.com"
	}
	return b
}

func (c *geminiClient) TestConnection(ctx context.Context, cfg ProviderConfig) error {
	if cfg.APIKey == "" {
		return errors.New("Gemini API key is required")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/v1beta/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-goog-api-key", cfg.APIKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("gemini /v1beta/models returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *geminiClient) ListModels(ctx context.Context, cfg ProviderConfig) ([]ModelInfo, error) {
	defaults := defaultModelsFor(ProviderGemini)
	if cfg.APIKey == "" {
		return defaults, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(cfg)+"/v1beta/models", nil)
	if err != nil {
		return defaults, nil
	}
	req.Header.Set("x-goog-api-key", cfg.APIKey)
	resp, err := c.http.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return defaults, nil
	}
	defer resp.Body.Close()
	var payload struct {
		Models []struct {
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || len(payload.Models) == 0 {
		return defaults, nil
	}
	out := make([]ModelInfo, 0, len(payload.Models))
	for _, m := range payload.Models {
		id := strings.TrimPrefix(m.Name, "models/")
		out = append(out, ModelInfo{ModelID: id, DisplayName: m.DisplayName, ContextWindow: 1000000, SupportsJSON: true, SupportsStreaming: true})
	}
	return out, nil
}

func (c *geminiClient) Complete(ctx context.Context, cfg ProviderConfig, req ChatRequest) (*ChatResponse, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Gemini API key is not configured")
	}
	start := time.Now()
	model := pickModel(req.Model, cfg.DefaultModel, "gemini-2.5-flash")
	contents := make([]map[string]any, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": m.Content}},
		})
	}
	genCfg := map[string]any{
		"temperature": pickTemp(req.Temperature, cfg.Temperature),
	}
	if req.MaxTokens > 0 {
		genCfg["maxOutputTokens"] = req.MaxTokens
	}
	if req.ExpectJSON {
		genCfg["responseMimeType"] = "application/json"
	}
	body := map[string]any{
		"contents":         contents,
		"generationConfig": genCfg,
	}
	if req.SystemPrompt != "" {
		body["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": req.SystemPrompt}},
		}
	}
	rawBody, _ := json.Marshal(body)
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL(cfg), model)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", cfg.APIKey)
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, errors.New("gemini rate limited (429)")
	}
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("gemini HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount        int64 `json:"promptTokenCount"`
			CandidatesTokenCount    int64 `json:"candidatesTokenCount"`
			CachedContentTokenCount int64 `json:"cachedContentTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 {
		return nil, errors.New("gemini returned empty candidates")
	}
	var out strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		out.WriteString(p.Text)
	}
	cost := estimateCost(cfg.ProviderType, model, parsed.UsageMetadata.PromptTokenCount, parsed.UsageMetadata.CandidatesTokenCount)
	return &ChatResponse{
		Content:         out.String(),
		ProviderID:      cfg.ID,
		ProviderName:    cfg.Name,
		ProviderType:    cfg.ProviderType,
		Model:           model,
		TokensIn:        parsed.UsageMetadata.PromptTokenCount,
		TokensOut:       parsed.UsageMetadata.CandidatesTokenCount,
		CacheReadTokens: parsed.UsageMetadata.CachedContentTokenCount,
		CostUSD:         cost,
		LatencyMS:       int(time.Since(start).Milliseconds()),
	}, nil
}

func pickModel(reqModel, cfgModel, def string) string {
	if strings.TrimSpace(reqModel) != "" {
		return strings.TrimSpace(reqModel)
	}
	if strings.TrimSpace(cfgModel) != "" {
		return strings.TrimSpace(cfgModel)
	}
	return def
}

func pickTemp(reqTemp *float64, cfgTemp float64) float64 {
	if reqTemp != nil {
		return *reqTemp
	}
	if cfgTemp >= 0 {
		return cfgTemp
	}
	return 0.2
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func defaultModelsFor(pt string) []ModelInfo {
	switch pt {
	case ProviderOpenAI:
		return []ModelInfo{
			{ModelID: "gpt-4.1", DisplayName: "GPT-4.1", ContextWindow: 1000000, CostInPer1M: 2.0, CostOutPer1M: 8.0, SupportsJSON: true, SupportsStreaming: true},
			{ModelID: "gpt-4.1-mini", DisplayName: "GPT-4.1 Mini", ContextWindow: 1000000, CostInPer1M: 0.4, CostOutPer1M: 1.6, SupportsJSON: true, SupportsStreaming: true},
			{ModelID: "o3-mini", DisplayName: "o3-mini", ContextWindow: 200000, CostInPer1M: 1.1, CostOutPer1M: 4.4, SupportsJSON: true, SupportsStreaming: true},
		}
	case ProviderDeepSeek:
		return []ModelInfo{
			{ModelID: "deepseek-chat", DisplayName: "DeepSeek V3 Chat", ContextWindow: 128000, CostInPer1M: 0.27, CostOutPer1M: 1.10, SupportsJSON: true, SupportsStreaming: true},
			{ModelID: "deepseek-reasoner", DisplayName: "DeepSeek R1 Reasoner", ContextWindow: 128000, CostInPer1M: 0.55, CostOutPer1M: 2.19, SupportsJSON: true, SupportsStreaming: true},
		}
	case ProviderGemini:
		return []ModelInfo{
			{ModelID: "gemini-2.5-pro", DisplayName: "Gemini 2.5 Pro", ContextWindow: 1000000, CostInPer1M: 1.25, CostOutPer1M: 10.0, SupportsJSON: true, SupportsStreaming: true},
			{ModelID: "gemini-2.5-flash", DisplayName: "Gemini 2.5 Flash", ContextWindow: 1000000, CostInPer1M: 0.15, CostOutPer1M: 0.60, SupportsJSON: true, SupportsStreaming: true},
		}
	default:
		return []ModelInfo{
			{ModelID: "llama3.1:8b", DisplayName: "Llama 3.1 8B", ContextWindow: 128000, SupportsJSON: true, SupportsStreaming: true},
		}
	}
}

func estimateCost(providerType, model string, tin, tout int64) float64 {
	var inRate, outRate float64
	m := strings.ToLower(model)
	switch providerType {
	case ProviderOllama:
		return 0
	case ProviderAnthropic:
		if strings.Contains(m, "haiku") {
			inRate, outRate = 0.8, 4.0
		} else if strings.Contains(m, "opus") {
			inRate, outRate = 15.0, 75.0
		} else {
			inRate, outRate = 3.0, 15.0
		}
	case ProviderOpenAI:
		if strings.Contains(m, "mini") {
			inRate, outRate = 0.4, 1.6
		} else {
			inRate, outRate = 2.0, 8.0
		}
	case ProviderDeepSeek:
		if strings.Contains(m, "reasoner") {
			inRate, outRate = 0.55, 2.19
		} else {
			inRate, outRate = 0.27, 1.10
		}
	case ProviderGemini:
		if strings.Contains(m, "pro") {
			inRate, outRate = 1.25, 10.0
		} else {
			inRate, outRate = 0.15, 0.60
		}
	default:
		inRate, outRate = 0.5, 1.5
	}
	return (float64(tin)/1_000_000.0)*inRate + (float64(tout)/1_000_000.0)*outRate
}
