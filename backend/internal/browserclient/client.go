package browserclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/portals"
)

// Client communicates with the separate Playwright Browser Automation Service (:9388)
// and records every browser action in PostgreSQL (browser_actions / browser_sessions).
type Client struct {
	baseURL string
	token   string
	http    *http.Client
	store   *db.Store
	sem     chan struct{}
}

func NewClient(baseURL, token string, store *db.Store) *Client {
	transport := &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 24,
		IdleConnTimeout:     90 * time.Second,
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 120 * time.Second, Transport: transport},
		store:   store,
		sem:     make(chan struct{}, 10), // High-throughput concurrency (10 parallel browser tabs across tasks)
	}
}

// Health verifies connectivity to the Playwright Browser Automation microservice.
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// DiscoverVacancies instructs Playwright to open a target website, run search, and extract vacancy listings.
func (c *Client) DiscoverVacancies(ctx context.Context, targetURL string, keywords []string, limit int) ([]portals.DiscoveredVacancy, error) {
	var resp struct {
		OK        bool                        `json:"ok"`
		Jobs      []portals.DiscoveredVacancy `json:"jobs"`
		Screenshot string                     `json:"screenshot_path"`
		Error     string                      `json:"error"`
	}
	err := c.postJSON(ctx, "/api/browser/discover", map[string]any{
		"url":      targetURL,
		"keywords": keywords,
		"limit":    limit,
	}, &resp)
	c.recordAction(ctx, nil, nil, nil, "browser-discovery", targetURL, targetURL, "discover_vacancies", resultLabel(err), resp.Screenshot, errString(err), map[string]any{"found": len(resp.Jobs)})
	if err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("browser discover failed: %s", resp.Error)
	}
	return resp.Jobs, nil
}

// FormAnalysisResult reports detected application form fields, sensitive legal declarations, and CAPTCHA/MFA flags.
type FormAnalysisResult struct {
	OK                     bool                   `json:"ok"`
	URL                    string                 `json:"url"`
	FormFound              bool                   `json:"form_found"`
	Fields                 []map[string]any       `json:"fields"`
	RequiresAuthentication bool                   `json:"requires_authentication"`
	HasCaptchaOrMFA        bool                   `json:"has_captcha_or_mfa"`
	HasLegalDeclarations   bool                   `json:"has_legal_declarations"`
	IsMultiStep            bool                   `json:"is_multi_step"`
	ScreenshotPath         string                 `json:"screenshot_path"`
	Error                  string                 `json:"error"`
}

// AnalyzeForm asks Playwright to inspect an employer application URL and identify form fields & safety gates.
func (c *Client) AnalyzeForm(ctx context.Context, sessionID *string, appID, taskID *string, workerID, targetURL string) (*FormAnalysisResult, error) {
	var out FormAnalysisResult
	err := c.postJSON(ctx, "/api/browser/analyze-form", map[string]any{
		"url":        targetURL,
		"session_id": ptrStr(sessionID),
	}, &out)
	c.recordAction(ctx, sessionID, appID, taskID, workerID, targetURL, targetURL, "analyze_form", resultLabel(err), out.ScreenshotPath, errString(err), map[string]any{
		"form_found": out.FormFound, "fields": len(out.Fields), "captcha": out.HasCaptchaOrMFA, "legal": out.HasLegalDeclarations,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DOMActions carries zero-shot LLM-planned DOM interactions for adapting to unknown websites.
type DOMActions struct {
	ClickSelectors []string          `json:"click_selectors,omitempty"`
	SelectorValues map[string]string `json:"selector_values,omitempty"`
	SubmitSelector string            `json:"submit_selector,omitempty"`
}

// ApplyRequest sends verified candidate fields and generated CV/Cover Letter file paths to Playwright.
type ApplyRequest struct {
	URL             string            `json:"url"`
	SessionID       string            `json:"session_id,omitempty"`
	Fields          map[string]string `json:"fields"`
	CVFilePath      string            `json:"cv_file_path,omitempty"`
	CoverLetterPath string            `json:"cover_letter_path,omitempty"`
	Submit          bool              `json:"submit"` // false = fill & review only; true = submit authorized application
	ConfirmLegal    bool              `json:"confirm_legal"`
	Strategy        string            `json:"strategy,omitempty"` // direct, deep_hunt, field_repair, dom_guided
	Engine          string            `json:"engine,omitempty"`   // chromium, camoufox
	DOMActions      *DOMActions       `json:"dom_actions,omitempty"`
}

// ApplyResponse captures real Playwright form completion, submission evidence, confirmation reference, and screenshots.
type ApplyResponse struct {
	OK                   bool           `json:"ok"`
	Submitted            bool           `json:"submitted"`
	Confirmed            bool           `json:"confirmed"`
	OTPRequired          bool           `json:"otp_required"`
	OTPSessionID         string         `json:"otp_session_id"`
	OTPPrompt            string         `json:"otp_prompt"`
	ReferenceNumber      string         `json:"reference_number"`
	ConfirmationText     string         `json:"confirmation_text"`
	ScreenshotPath       string         `json:"screenshot_path"`
	FinalURL             string         `json:"final_url"`
	MailtoAddress        string         `json:"mailto_address"`
	StrategyUsed         string         `json:"strategy_used"`
	FilledFields         []string       `json:"filled_fields"`
	MissingFields        []string       `json:"missing_fields"`
	ValidationErrors     []string       `json:"validation_errors"`
	ChallengeDetected    bool           `json:"challenge_detected"`
	LegalConsentRequired bool           `json:"legal_consent_required"`
	StepsCompleted       int            `json:"steps_completed"`
	DOMSnapshot          map[string]any `json:"dom_snapshot,omitempty"`
	Error                string         `json:"error"`
}

// SubmitOTP enters a user-provided email verification code into a kept-alive Playwright application session and finishes submission.
func (c *Client) SubmitOTP(ctx context.Context, appID *string, workerID, otpSessionID, code string) (*ApplyResponse, error) {
	var out ApplyResponse
	err := c.postJSON(ctx, "/api/browser/submit-otp", map[string]any{
		"otp_session_id": otpSessionID,
		"code":           code,
	}, &out)
	c.recordAction(ctx, nil, appID, nil, workerID, "otp-session", otpSessionID, "submit_email_otp", resultLabel(err), out.ScreenshotPath, errString(err), map[string]any{
		"submitted": out.Submitted, "confirmed": out.Confirmed, "reference": out.ReferenceNumber,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// FillOrSubmitApplication drives real multi-step form filling, CV/CL upload, validation, and optional authorized submission.
func (c *Client) FillOrSubmitApplication(ctx context.Context, sessionID, appID, taskID *string, workerID string, req ApplyRequest) (*ApplyResponse, error) {
	var out ApplyResponse
	err := c.postJSON(ctx, "/api/browser/apply", req, &out)
	act := "fill_application_form"
	if req.Submit {
		act = "submit_application_form"
	}
	c.recordAction(ctx, sessionID, appID, taskID, workerID, req.URL, req.URL, act, resultLabel(err), out.ScreenshotPath, errString(err), map[string]any{
		"submitted": out.Submitted, "confirmed": out.Confirmed, "reference": out.ReferenceNumber,
		"filled_count": len(out.FilledFields), "challenge": out.ChallengeDetected,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StartInteractiveSession launches a persistent Playwright browser context for user manual login (LinkedIn, StepStone, etc.).
func (c *Client) StartInteractiveSession(ctx context.Context, sessionID, portalName, targetURL string) (map[string]any, error) {
	var out map[string]any
	err := c.postJSON(ctx, "/api/browser/sessions/start", map[string]any{
		"session_id":  sessionID,
		"portal_name": portalName,
		"url":         targetURL,
	}, &out)
	return out, err
}

// CaptureSessionState exports encrypted-ready Playwright storage state & live screenshot for a session.
func (c *Client) CaptureSessionState(ctx context.Context, sessionID string) (map[string]any, error) {
	var out map[string]any
	err := c.postJSON(ctx, "/api/browser/sessions/capture", map[string]any{
		"session_id": sessionID,
	}, &out)
	return out, err
}

func (c *Client) postJSON(ctx context.Context, path string, body any, dst any) error {
	// Gate heavy Chromium page-navigation endpoints (apply/analyze/discover) to 4 concurrent slots
	// while letting instant kept-alive OTP submissions and session capture bypass the queue immediately!
	if c.sem != nil && (path == "/api/browser/apply" || path == "/api/browser/analyze-form" || path == "/api/browser/discover") {
		select {
		case c.sem <- struct{}{}:
			defer func() { <-c.sem }()
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("X-Jobtex-Browser-Token", c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("browser service unreachable (%s): %w", c.baseURL+path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("browser service HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if dst != nil {
		return json.Unmarshal(data, dst)
	}
	return nil
}

func (c *Client) recordAction(ctx context.Context, sessionID, appID, taskID *string, workerID, website, u, action, result, screenshot, errDetails string, meta map[string]any) {
	if c.store == nil {
		return
	}
	_, _ = c.store.Pool.Exec(ctx, `
		INSERT INTO browser_actions (session_id, application_id, task_id, worker_id, website, url, action, result, screenshot_path, error_details, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`, sessionID, appID, taskID, workerID, website, u, action, result, screenshot, errDetails, meta)
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func resultLabel(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

func errString(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}
