package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/agents"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

const channelSecretAAD = "notification_channels.secrets_enc"

// ChannelConfig configures SMTP, Gmail, Telegram, Webhook, or Dashboard notifications.
type ChannelConfig struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	ChannelType  string         `json:"channel_type"` // smtp, gmail, telegram, webhook, dashboard
	Config       map[string]any `json:"config"`
	Secrets      map[string]any `json:"secrets,omitempty"`
	EventsFilter []string       `json:"events_filter"`
	IsEnabled    bool           `json:"is_enabled"`
	CreatedAt    time.Time      `json:"created_at"`
}

// Service manages dashboard alerts and external SMTP/Gmail/Telegram/Webhook delivery.
type Service struct {
	store  *db.Store
	vault  *security.Vault
	egress *security.EgressGuard
	hub    *agents.EventHub
	http   *http.Client
}

func NewService(store *db.Store, vault *security.Vault, egress *security.EgressGuard, hub *agents.EventHub) *Service {
	return &Service{
		store:  store,
		vault:  vault,
		egress: egress,
		hub:    hub,
		http:   egress.NewHTTPClient(12 * time.Second),
	}
}

// Notify persists a dashboard notification, broadcasts via SSE, and delivers asynchronously across enabled external channels.
func (s *Service) Notify(ctx context.Context, userID *string, eventType, severity, title, body string, meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO notifications (user_id, event_type, severity, title, body, channel, delivery_status, metadata)
		VALUES ($1,$2,$3,$4,$5,'dashboard','delivered',$6)
	`, userID, eventType, severity, title, body, meta)

	if s.hub != nil {
		s.hub.Publish(ctx, agents.ActivityEvent{
			AgentRole: "notifier", EventType: "notification:" + eventType, Severity: severity,
			Message: fmt.Sprintf("[%s] %s — %s", eventType, title, body), Data: meta,
		})
	}

	// Fan out asynchronously to configured external channels matching events_filter
	go s.deliverExternal(context.Background(), eventType, severity, title, body, meta)
}

func (s *Service) deliverExternal(ctx context.Context, eventType, severity, title, body string, meta map[string]any) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, channel_type, config_json, secrets_enc, events_filter
		FROM notification_channels WHERE is_enabled = TRUE
	`)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, ctype, secEnc string
		var cfg map[string]any
		var events []string
		if rows.Scan(&id, &name, &ctype, &cfg, &secEnc, &events) != nil {
			continue
		}
		if len(events) > 0 && !containsEvent(events, eventType) {
			continue
		}
		secrets := map[string]any{}
		if secEnc != "" {
			if plain, err := s.vault.Open(secEnc, channelSecretAAD); err == nil {
				_ = json.Unmarshal([]byte(plain), &secrets)
			}
		}
		switch ctype {
		case "webhook":
			if hookURL, _ := cfg["url"].(string); hookURL != "" {
				s.sendWebhook(ctx, hookURL, eventType, severity, title, body, meta)
			}
		case "telegram":
			botToken, _ := secrets["bot_token"].(string)
			chatID, _ := cfg["chat_id"].(string)
			if botToken != "" && chatID != "" {
				s.sendTelegram(ctx, botToken, chatID, fmt.Sprintf("*%s*\n%s", title, body))
			}
		case "smtp", "gmail":
			s.sendSMTP(cfg, secrets, title, body)
		}
	}
}

func (s *Service) sendWebhook(ctx context.Context, targetURL, eventType, severity, title, body string, meta map[string]any) {
	if _, err := s.egress.ValidateURL(ctx, targetURL); err != nil {
		return
	}
	raw, _ := json.Marshal(map[string]any{
		"source": "jobtex-finder", "event_type": eventType, "severity": severity,
		"title": title, "body": body, "metadata": meta, "timestamp": time.Now().UTC().Format(time.RFC3339),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if resp, err := s.http.Do(req); err == nil {
		resp.Body.Close()
	}
}

func (s *Service) sendTelegram(ctx context.Context, botToken, chatID, text string) {
	u := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	raw, _ := json.Marshal(map[string]any{"chat_id": chatID, "text": text, "parse_mode": "Markdown"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if resp, err := s.http.Do(req); err == nil {
		resp.Body.Close()
	}
}

func (s *Service) sendSMTP(cfg, secrets map[string]any, subject, body string) {
	host, _ := cfg["host"].(string)
	port, _ := cfg["port"].(string)
	from, _ := cfg["from"].(string)
	to, _ := cfg["to"].(string)
	user, _ := secrets["username"].(string)
	pass, _ := secrets["password"].(string)
	if host == "" || from == "" || to == "" {
		return
	}
	if port == "" {
		port = "587"
	}
	var auth smtp.Auth
	if user != "" && pass != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: [Jobtex-Finder] %s\r\n\r\n%s\r\n", from, to, subject, body))
	_ = smtp.SendMail(host+":"+port, auth, from, []string{to}, msg)
}

// ClassifyRecruiterEmail implements Recruitment Email Intelligence (§19 & §27):
// detects application confirmations, interview invitations, and rejections without ever auto-replying!
func ClassifyRecruiterEmail(subject, body string) (classification string, refNumber string) {
	low := strings.ToLower(subject + " " + body)
	switch {
	case strings.Contains(low, "interview") || strings.Contains(low, "vorstellungsgespräch") || strings.Contains(low, "technical screen"):
		return "interview_invitation", ""
	case strings.Contains(low, "thank you for applying") || strings.Contains(low, "application received") || strings.Contains(low, "eingangsbestätigung"):
		return "application_confirmation", ""
	case strings.Contains(low, "unfortunately") || strings.Contains(low, "not moving forward") || strings.Contains(low, "absage"):
		return "rejection", ""
	default:
		return "recruiter_message", ""
	}
}

// ListChannels returns configured notification channels without decrypting secrets.
func (s *Service) ListChannels(ctx context.Context) ([]ChannelConfig, error) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, channel_type, config_json, events_filter, is_enabled, created_at
		FROM notification_channels ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChannelConfig{}
	for rows.Next() {
		var c ChannelConfig
		if rows.Scan(&c.ID, &c.Name, &c.ChannelType, &c.Config, &c.EventsFilter, &c.IsEnabled, &c.CreatedAt) == nil {
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

// SaveChannel creates or updates an external notification channel with AES-256-GCM encrypted secrets.
func (s *Service) SaveChannel(ctx context.Context, cfg ChannelConfig) (*ChannelConfig, error) {
	encSec := ""
	if len(cfg.Secrets) > 0 {
		raw, _ := json.Marshal(cfg.Secrets)
		var err error
		encSec, err = s.vault.Seal(string(raw), channelSecretAAD)
		if err != nil {
			return nil, err
		}
	}
	if cfg.Config == nil {
		cfg.Config = map[string]any{}
	}
	if len(cfg.EventsFilter) == 0 {
		cfg.EventsFilter = []string{"high_match", "approval_required", "application_submitted", "application_failed", "interview_detected", "task_completed", "budget_limit"}
	}
	var out ChannelConfig
	err := s.store.Pool.QueryRow(ctx, `
		INSERT INTO notification_channels (name, channel_type, config_json, secrets_enc, events_filter, is_enabled)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (name) DO UPDATE SET
			channel_type=EXCLUDED.channel_type, config_json=EXCLUDED.config_json,
			secrets_enc=CASE WHEN EXCLUDED.secrets_enc <> '' THEN EXCLUDED.secrets_enc ELSE notification_channels.secrets_enc END,
			events_filter=EXCLUDED.events_filter, is_enabled=EXCLUDED.is_enabled, updated_at=NOW()
		RETURNING id, name, channel_type, config_json, events_filter, is_enabled, created_at
	`, cfg.Name, cfg.ChannelType, cfg.Config, encSec, cfg.EventsFilter, cfg.IsEnabled).Scan(
		&out.ID, &out.Name, &out.ChannelType, &out.Config, &out.EventsFilter, &out.IsEnabled, &out.CreatedAt,
	)
	return &out, err
}

func containsEvent(list []string, target string) bool {
	for _, s := range list {
		if s == "*" || strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}
