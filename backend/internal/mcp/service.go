package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

const mcpHeadersAAD = "mcp_servers.headers_enc"

// ServerConfig represents a configured external MCP server.
type ServerConfig struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Transport       string            `json:"transport"` // http, sse, stdio
	EndpointURL     string            `json:"endpoint_url"`
	Command         string            `json:"command,omitempty"`
	Args            []string          `json:"args,omitempty"`
	Headers         map[string]string `json:"headers,omitempty"`
	AllowedTools    []string          `json:"allowed_tools"`
	DisabledTools   []string          `json:"disabled_tools"`
	DiscoveredTools []map[string]any  `json:"discovered_tools"`
	IsEnabled       bool              `json:"is_enabled"`
	HealthStatus    string            `json:"health_status"`
	LastCheckedAt   *time.Time        `json:"last_checked_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
}

// Service manages MCP server configurations, tool discovery, permission enforcement, and untrusted output framing.
type Service struct {
	store  *db.Store
	vault  *security.Vault
	egress *security.EgressGuard
	http   *http.Client
}

func NewService(store *db.Store, vault *security.Vault, egress *security.EgressGuard) *Service {
	return &Service{
		store:  store,
		vault:  vault,
		egress: egress,
		http:   egress.NewHTTPClient(20 * time.Second),
	}
}

// ListServers returns configured MCP servers (without exposing encrypted auth headers).
func (s *Service) ListServers(ctx context.Context) ([]ServerConfig, error) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, transport, endpoint_url, command, args, allowed_tools, disabled_tools,
		       discovered_tools, is_enabled, health_status, last_checked_at, created_at
		FROM mcp_servers ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ServerConfig{}
	for rows.Next() {
		var r ServerConfig
		if err := rows.Scan(&r.ID, &r.Name, &r.Transport, &r.EndpointURL, &r.Command, &r.Args,
			&r.AllowedTools, &r.DisabledTools, &r.DiscoveredTools, &r.IsEnabled, &r.HealthStatus,
			&r.LastCheckedAt, &r.CreatedAt); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

// CreateServer validates SSRF policy, encrypts headers at rest, and saves an MCP server.
func (s *Service) CreateServer(ctx context.Context, cfg ServerConfig) (*ServerConfig, error) {
	if strings.TrimSpace(cfg.Name) == "" {
		return nil, errors.New("MCP server name is required")
	}
	if cfg.Transport == "" {
		cfg.Transport = "http"
	}
	if cfg.Transport != "stdio" {
		if _, err := s.egress.ValidateURL(ctx, cfg.EndpointURL); err != nil {
			return nil, err
		}
	}
	encHdr := ""
	if len(cfg.Headers) > 0 {
		raw, _ := json.Marshal(cfg.Headers)
		var err error
		encHdr, err = s.vault.Seal(string(raw), mcpHeadersAAD)
		if err != nil {
			return nil, err
		}
	}
	if cfg.Args == nil {
		cfg.Args = []string{}
	}
	if cfg.AllowedTools == nil {
		cfg.AllowedTools = []string{}
	}
	if cfg.DisabledTools == nil {
		cfg.DisabledTools = []string{}
	}
	var out ServerConfig
	err := s.store.Pool.QueryRow(ctx, `
		INSERT INTO mcp_servers (name, transport, endpoint_url, command, args, headers_enc, allowed_tools, disabled_tools, is_enabled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, name, transport, endpoint_url, command, args, allowed_tools, disabled_tools, discovered_tools, is_enabled, health_status, last_checked_at, created_at
	`, cfg.Name, cfg.Transport, cfg.EndpointURL, cfg.Command, cfg.Args, encHdr, cfg.AllowedTools, cfg.DisabledTools, cfg.IsEnabled).Scan(
		&out.ID, &out.Name, &out.Transport, &out.EndpointURL, &out.Command, &out.Args,
		&out.AllowedTools, &out.DisabledTools, &out.DiscoveredTools, &out.IsEnabled, &out.HealthStatus,
		&out.LastCheckedAt, &out.CreatedAt,
	)
	return &out, err
}

// ToggleServer enables or revokes access to an MCP server.
func (s *Service) ToggleServer(ctx context.Context, id string, enabled bool, disabledTools []string) error {
	if disabledTools != nil {
		_, err := s.store.Pool.Exec(ctx, `UPDATE mcp_servers SET is_enabled=$2, disabled_tools=$3, updated_at=NOW() WHERE id=$1`, id, enabled, disabledTools)
		return err
	}
	_, err := s.store.Pool.Exec(ctx, `UPDATE mcp_servers SET is_enabled=$2, updated_at=NOW() WHERE id=$1`, id, enabled)
	return err
}

// DeleteServer removes an MCP server permanently.
func (s *Service) DeleteServer(ctx context.Context, id string) error {
	_, err := s.store.Pool.Exec(ctx, `DELETE FROM mcp_servers WHERE id=$1`, id)
	return err
}

// DiscoverTools sends a standard MCP JSON-RPC 2.0 `tools/list` request to an HTTP MCP server.
func (s *Service) DiscoverTools(ctx context.Context, serverID string) ([]map[string]any, error) {
	srv, headers, err := s.loadServer(ctx, serverID)
	if err != nil {
		return nil, err
	}
	if srv.Transport == "stdio" {
		return srv.DiscoveredTools, nil
	}
	rpcResp, err := s.callJSONRPC(ctx, srv.EndpointURL, headers, "tools/list", map[string]any{})
	if err != nil {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE mcp_servers SET health_status='unavailable', last_checked_at=NOW() WHERE id=$1`, serverID)
		return nil, err
	}
	var parsed struct {
		Tools []map[string]any `json:"tools"`
	}
	_ = json.Unmarshal(rpcResp, &parsed)
	if parsed.Tools == nil {
		parsed.Tools = []map[string]any{}
	}
	_, _ = s.store.Pool.Exec(ctx, `UPDATE mcp_servers SET discovered_tools=$2, health_status='healthy', last_checked_at=NOW(), updated_at=NOW() WHERE id=$1`, serverID, parsed.Tools)
	return parsed.Tools, nil
}

// CallTool invokes an authorized MCP tool, records execution audit history, and frames the output as UNTRUSTED_DATA.
func (s *Service) CallTool(ctx context.Context, serverID, toolName, workerID string, taskID *string, args map[string]any) (string, error) {
	srv, headers, err := s.loadServer(ctx, serverID)
	if err != nil {
		return "", err
	}
	if !srv.IsEnabled {
		return "", fmt.Errorf("MCP server %q is disabled", srv.Name)
	}
	for _, dis := range srv.DisabledTools {
		if strings.EqualFold(dis, toolName) {
			return "", fmt.Errorf("MCP tool %q is explicitly disabled by policy", toolName)
		}
	}
	if len(srv.AllowedTools) > 0 {
		allowed := false
		for _, a := range srv.AllowedTools {
			if strings.EqualFold(a, toolName) || a == "*" {
				allowed = true
				break
			}
		}
		if !allowed {
			return "", fmt.Errorf("MCP tool %q is not in server allow-list", toolName)
		}
	}

	start := time.Now()
	rawRes, callErr := s.callJSONRPC(ctx, srv.EndpointURL, headers, "tools/call", map[string]any{
		"name":      toolName,
		"arguments": args,
	})
	durMS := int(time.Since(start).Milliseconds())

	summary := string(rawRes)
	if len(summary) > 500 {
		summary = summary[:500]
	}
	ok := callErr == nil
	if callErr != nil {
		summary = callErr.Error()
	}
	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO mcp_executions (server_id, tool_name, worker_id, task_id, arguments_json, result_summary, success, duration_ms)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, serverID, toolName, workerID, taskID, args, summary, ok, durMS)
	if callErr != nil {
		return "", callErr
	}
	return security.WrapUntrusted("mcp:"+srv.Name+":"+toolName, string(rawRes)), nil
}

// ListExecutions returns recent audited MCP tool calls.
func (s *Service) ListExecutions(ctx context.Context, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.store.Pool.Query(ctx, `
		SELECT e.id, m.name, e.tool_name, e.worker_id, e.result_summary, e.success, e.duration_ms, e.created_at
		FROM mcp_executions e JOIN mcp_servers m ON m.id = e.server_id
		ORDER BY e.created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, sname, tool, wid, sum string
		var ok bool
		var dur int
		var ts time.Time
		if rows.Scan(&id, &sname, &tool, &wid, &sum, &ok, &dur, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "server_name": sname, "tool_name": tool, "worker_id": wid,
				"result_summary": sum, "success": ok, "duration_ms": dur, "created_at": ts,
			})
		}
	}
	return out, rows.Err()
}

func (s *Service) loadServer(ctx context.Context, id string) (*ServerConfig, map[string]string, error) {
	var srv ServerConfig
	var encHdr string
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id, name, transport, endpoint_url, command, args, headers_enc, allowed_tools, disabled_tools, discovered_tools, is_enabled, health_status
		FROM mcp_servers WHERE id=$1
	`, id).Scan(&srv.ID, &srv.Name, &srv.Transport, &srv.EndpointURL, &srv.Command, &srv.Args, &encHdr,
		&srv.AllowedTools, &srv.DisabledTools, &srv.DiscoveredTools, &srv.IsEnabled, &srv.HealthStatus)
	if err != nil {
		return nil, nil, err
	}
	headers := map[string]string{}
	if encHdr != "" {
		if plain, err := s.vault.Open(encHdr, mcpHeadersAAD); err == nil {
			_ = json.Unmarshal([]byte(plain), &headers)
		}
	}
	return &srv, headers, nil
}

func (s *Service) callJSONRPC(ctx context.Context, endpoint string, headers map[string]string, method string, params any) (json.RawMessage, error) {
	payload, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      time.Now().UnixNano(),
		"method":  method,
		"params":  params,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("MCP HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var rpc struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &rpc); err != nil {
		return nil, err
	}
	if rpc.Error != nil {
		return nil, errors.New(rpc.Error.Message)
	}
	return rpc.Result, nil
}
