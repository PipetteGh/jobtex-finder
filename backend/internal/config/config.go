package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the runtime configuration for Jobtex-Finder.
type Config struct {
	ListenAddr             string   `json:"listen_addr"`
	PublicURL              string   `json:"public_url"`
	FrontendProxyURL       string   `json:"frontend_proxy_url"`
	FrontendStaticDir      string   `json:"frontend_static_dir"`
	DataDir                string   `json:"data_dir"`
	KeyDir                 string   `json:"key_dir"`
	SkillDir               string   `json:"skill_dir"`
	PostgresDSN            string   `json:"postgres_dsn"`
	PGHost                 string   `json:"pg_host"`
	PGPort                 int      `json:"pg_port"`
	PGUser                 string   `json:"pg_user"`
	PGPassword             string   `json:"pg_password"`
	PGDatabase             string   `json:"pg_database"`
	PGSSLMode              string   `json:"pg_sslmode"`
	EmbeddedPG             bool     `json:"embedded_pg"`
	EmbeddedPGPort         int      `json:"embedded_pg_port"`
	RedisURL               string   `json:"redis_url"`
	BrowserServiceURL      string   `json:"browser_service_url"`
	BrowserServiceToken    string   `json:"browser_service_token"`
	SecretKeyHex           string   `json:"secret_key_hex"`
	AllowPrivateEndpoints  []string `json:"allow_private_endpoints"`
	UntrustedBoundary      bool     `json:"untrusted_boundary"`
	DefaultWorkerCount     int      `json:"default_worker_count"`
	DefaultMaxTokens       int64    `json:"default_max_tokens"`
	DefaultMaxSpendUSD     float64  `json:"default_max_spend_usd"`
	MaxUploadBytes         int64    `json:"max_upload_bytes"`
	ClamAVAddr             string   `json:"clamav_addr"`
	CookieSecure           bool     `json:"cookie_secure"`
	CORSAllowedOrigins     []string `json:"cors_allowed_origins"`
	InitialAdminEmail      string   `json:"initial_admin_email"`
	InitialAdminPassword   string   `json:"initial_admin_password"`
	OllamaDefaultURL       string   `json:"ollama_default_url"`
	LogLevel               string   `json:"log_level"`
	RetentionDays          int      `json:"retention_days"`
	EgressProfile          string   `json:"egress_profile"`
	TrustedProxies         []string `json:"trusted_proxies"`
}

// Load reads config.json (if present) and applies JOBTEX_* environment overrides.
func Load() (*Config, error) {
	cfg := &Config{
		ListenAddr:            "127.0.0.1:9387",
		PublicURL:             "http://localhost:9387",
		DataDir:               "./data",
		KeyDir:                "./keys",
		SkillDir:              "./skills",
		PGHost:                "127.0.0.1",
		PGPort:                5432,
		PGUser:                "jobtex",
		PGDatabase:            "jobtex",
		PGSSLMode:             "disable",
		EmbeddedPGPort:        55432,
		BrowserServiceURL:     "http://127.0.0.1:9388",
		UntrustedBoundary:     true,
		DefaultWorkerCount:    8,
		DefaultMaxTokens:      2_000_000,
		DefaultMaxSpendUSD:    25.0,
		MaxUploadBytes:        20 * 1024 * 1024, // 20 MiB
		AllowPrivateEndpoints: []string{"127.0.0.1:11434", "localhost:11434", "host.docker.internal:11434"},
		CORSAllowedOrigins:    []string{"http://localhost:9387", "http://127.0.0.1:9387", "http://localhost:3000", "http://127.0.0.1:3000"},
		OllamaDefaultURL:      "http://localhost:11434",
		LogLevel:              "info",
		RetentionDays:         365,
		EgressProfile:         "balanced",
		TrustedProxies:        []string{"127.0.0.1", "::1"},
	}

	cfgPath := os.Getenv("JOBTEX_CONFIG")
	if cfgPath == "" {
		cfgPath = "./config.json"
	}
	if raw, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("parse %s: %w", cfgPath, err)
		}
	}

	applyEnvString(&cfg.ListenAddr, "JOBTEX_LISTEN_ADDR")
	if bind := os.Getenv("JOBTEX_BIND_ADDR"); bind != "" {
		port := os.Getenv("JOBTEX_PORT")
		if port == "" {
			port = "9387"
		}
		cfg.ListenAddr = fmt.Sprintf("%s:%s", bind, port)
	}
	applyEnvString(&cfg.PublicURL, "JOBTEX_PUBLIC_URL")
	applyEnvString(&cfg.FrontendProxyURL, "JOBTEX_FRONTEND_PROXY_URL")
	applyEnvString(&cfg.FrontendStaticDir, "JOBTEX_FRONTEND_STATIC_DIR")
	applyEnvString(&cfg.DataDir, "JOBTEX_DATA_DIR")
	applyEnvString(&cfg.KeyDir, "JOBTEX_KEY_DIR")
	applyEnvString(&cfg.SkillDir, "JOBTEX_SKILL_DIR")
	applyEnvString(&cfg.PostgresDSN, "DATABASE_URL")
	applyEnvString(&cfg.PostgresDSN, "JOBTEX_PG_DSN")
	applyEnvString(&cfg.PGHost, "JOBTEX_PG_HOST")
	applyEnvInt(&cfg.PGPort, "JOBTEX_PG_PORT")
	applyEnvString(&cfg.PGUser, "JOBTEX_PG_USER")
	applyEnvString(&cfg.PGPassword, "JOBTEX_PG_PASSWORD")
	if cfg.PGPassword == "" {
		applyEnvString(&cfg.PGPassword, "POSTGRES_PASSWORD")
	}
	applyEnvString(&cfg.PGDatabase, "JOBTEX_PG_DBNAME")
	applyEnvString(&cfg.PGSSLMode, "JOBTEX_PG_SSLMODE")
	applyEnvBool(&cfg.EmbeddedPG, "JOBTEX_EMBEDDED_PG")
	applyEnvInt(&cfg.EmbeddedPGPort, "JOBTEX_EMBEDDED_PG_PORT")
	applyEnvString(&cfg.RedisURL, "REDIS_URL")
	applyEnvString(&cfg.RedisURL, "JOBTEX_REDIS_URL")
	applyEnvString(&cfg.BrowserServiceURL, "JOBTEX_BROWSER_SERVICE_URL")
	applyEnvString(&cfg.BrowserServiceToken, "JOBTEX_BROWSER_SERVICE_TOKEN")
	applyEnvString(&cfg.SecretKeyHex, "JOBTEX_SECRET_KEY")
	applyEnvBool(&cfg.UntrustedBoundary, "JOBTEX_UNTRUSTED_BOUNDARY")
	applyEnvInt(&cfg.DefaultWorkerCount, "JOBTEX_DEFAULT_WORKERS")
	applyEnvInt64(&cfg.DefaultMaxTokens, "JOBTEX_TASK_BUDGET_TOKENS")
	applyEnvFloat64(&cfg.DefaultMaxSpendUSD, "JOBTEX_TASK_BUDGET_USD")
	applyEnvInt64(&cfg.MaxUploadBytes, "JOBTEX_MAX_UPLOAD_BYTES")
	applyEnvString(&cfg.ClamAVAddr, "JOBTEX_CLAMAV_ADDR")
	applyEnvBool(&cfg.CookieSecure, "JOBTEX_COOKIE_SECURE")
	applyEnvString(&cfg.InitialAdminEmail, "JOBTEX_ADMIN_EMAIL")
	applyEnvString(&cfg.InitialAdminPassword, "JOBTEX_ADMIN_PASSWORD")
	applyEnvString(&cfg.OllamaDefaultURL, "OLLAMA_HOST")
	applyEnvString(&cfg.LogLevel, "JOBTEX_LOG_LEVEL")
	applyEnvInt(&cfg.RetentionDays, "JOBTEX_RETENTION_DAYS")
	applyEnvString(&cfg.EgressProfile, "JOBTEX_EGRESS_PROFILE")

	if raw := os.Getenv("JOBTEX_TRUSTED_PROXIES"); raw != "" {
		parts := strings.Split(raw, ",")
		cfg.TrustedProxies = nil
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				cfg.TrustedProxies = append(cfg.TrustedProxies, t)
			}
		}
	}

	if raw := os.Getenv("JOBTEX_ALLOW_PRIVATE_ENDPOINTS"); raw != "" {
		parts := strings.Split(raw, ",")
		cfg.AllowPrivateEndpoints = nil
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				cfg.AllowPrivateEndpoints = append(cfg.AllowPrivateEndpoints, t)
			}
		}
	}
	if raw := os.Getenv("JOBTEX_CORS_ORIGINS"); raw != "" {
		parts := strings.Split(raw, ",")
		cfg.CORSAllowedOrigins = nil
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, t)
			}
		}
	}

	absData, err := filepath.Abs(cfg.DataDir)
	if err == nil {
		cfg.DataDir = absData
	}
	absKey, err := filepath.Abs(cfg.KeyDir)
	if err == nil {
		cfg.KeyDir = absKey
	}
	absSkill, err := filepath.Abs(cfg.SkillDir)
	if err == nil {
		cfg.SkillDir = absSkill
	}

	return cfg, nil
}

// EffectivePostgresDSN returns the PostgreSQL connection string with safely escaped credentials.
func (c *Config) EffectivePostgresDSN() string {
	if c.PostgresDSN != "" {
		return c.PostgresDSN
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.PGUser, c.PGPassword),
		Host:   fmt.Sprintf("%s:%d", c.PGHost, c.PGPort),
		Path:   "/" + c.PGDatabase,
	}
	q := u.Query()
	if c.PGSSLMode != "" {
		q.Set("sslmode", c.PGSSLMode)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// RedactedSnapshot returns a log-safe snapshot of active configuration without secrets.
func (c *Config) RedactedSnapshot() map[string]any {
	dsn := c.EffectivePostgresDSN()
	if parsed, err := url.Parse(dsn); err == nil && parsed.User != nil {
		parsed.User = url.UserPassword(parsed.User.Username(), "***")
		dsn = parsed.String()
	}
	return map[string]any{
		"listen_addr":             c.ListenAddr,
		"public_url":              c.PublicURL,
		"data_dir":                c.DataDir,
		"key_dir":                 c.KeyDir,
		"skill_dir":               c.SkillDir,
		"postgres_dsn":            dsn,
		"embedded_pg":             c.EmbeddedPG,
		"redis_configured":        c.RedisURL != "",
		"browser_service_url":     c.BrowserServiceURL,
		"untrusted_boundary":      c.UntrustedBoundary,
		"default_worker_count":    c.DefaultWorkerCount,
		"allow_private_endpoints": c.AllowPrivateEndpoints,
		"retention_days":          c.RetentionDays,
		"egress_profile":          c.EgressProfile,
		"trusted_proxies":         c.TrustedProxies,
	}
}

func applyEnvString(dst *string, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		*dst = v
	}
}

func applyEnvInt(dst *int, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}

func applyEnvInt64(dst *int64, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			*dst = n
		}
	}
}

func applyEnvFloat64(dst *float64, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			*dst = n
		}
	}
}

func applyEnvBool(dst *bool, key string) {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv(key))); v != "" {
		switch v {
		case "1", "true", "yes", "on":
			*dst = true
		case "0", "false", "no", "off":
			*dst = false
		}
	}
}
