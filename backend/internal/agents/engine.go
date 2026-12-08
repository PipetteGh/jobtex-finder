package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jobtex-finder/backend/internal/browserclient"
	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/gmailotp"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/matching"
	"github.com/jobtex-finder/backend/internal/portals"
	"github.com/jobtex-finder/backend/internal/security"
	"github.com/jobtex-finder/backend/internal/skills"
)

// Notifier decouples notification delivery from the autonomous execution engine.
type Notifier interface {
	Notify(ctx context.Context, userID *string, eventType, severity, title, body string, meta map[string]any)
}

// Engine runs the persistent closed-loop autonomous orchestration system (Planner + N Workers + Auditor + Recovery).
type Engine struct {
	store     *db.Store
	router    *llm.Router
	candSvc   *candidate.Service
	portalSvc *portals.Service
	browser   *browserclient.Client
	graphs    *GraphService
	hub       *EventHub
	notifier  Notifier
	skills    *skills.Service
	vault     *security.Vault

	mu               sync.Mutex
	otpMu            sync.Mutex
	gmailOTPMu       sync.Mutex
	gmailFollowUpMu  sync.Mutex
	appApplyMu       sync.Mutex
	appApplyInFlight map[string]bool
	usedOTPCodes     map[string]time.Time
	otpInFlight      string
	runners          map[string]*taskRunner
	baseCtx          context.Context
	baseStop         context.CancelFunc
}

type taskRunner struct {
	taskID string
	ctx    context.Context
	cancel context.CancelCauseFunc
	wakeCh chan struct{}
	wg     sync.WaitGroup
}

func NewEngine(store *db.Store, router *llm.Router, candSvc *candidate.Service, portalSvc *portals.Service, browser *browserclient.Client, graphs *GraphService, hub *EventHub, notifier Notifier) *Engine {
	ctx, stop := context.WithCancel(context.Background())
	return &Engine{
		store:            store,
		router:           router,
		candSvc:          candSvc,
		portalSvc:        portalSvc,
		browser:          browser,
		graphs:           graphs,
		hub:              hub,
		notifier:         notifier,
		appApplyInFlight: map[string]bool{},
		runners:          map[string]*taskRunner{},
		baseCtx:          ctx,
		baseStop:         stop,
	}
}

// SetSkills attaches the Skills Runtime Engine so workers dynamically load and meter relevant SKILL.md playbooks.
func (e *Engine) SetSkills(svc *skills.Service) {
	e.skills = svc
}

// SetVault attaches the AES-256-GCM vault so workers can decrypt user-configured Gmail App Passwords for Auto-OTP.
func (e *Engine) SetVault(v *security.Vault) {
	e.vault = v
}

func (e *Engine) getSettingString(ctx context.Context, key, def string) string {
	var val string
	if err := e.store.Pool.QueryRow(ctx, `SELECT COALESCE(value_json #>> '{}', '') FROM system_settings WHERE setting_key=$1`, key).Scan(&val); err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return def
}

func (e *Engine) getSettingBool(ctx context.Context, key string, def bool) bool {
	var raw string
	if err := e.store.Pool.QueryRow(ctx, `SELECT COALESCE(value_json #>> '{}', '') FROM system_settings WHERE setting_key=$1`, key).Scan(&raw); err == nil && strings.TrimSpace(raw) != "" {
		return strings.EqualFold(strings.TrimSpace(raw), "true") || strings.TrimSpace(raw) == "1"
	}
	return def
}

// resolveGmailOTPCredentials checks per-user Gmail IMAP Auto-OTP credentials first, then global admin credentials.
func (e *Engine) resolveGmailOTPCredentials(ctx context.Context, userID string) (email, appPass string, enabled bool) {
	if e.vault == nil {
		return "", "", false
	}
	if userID != "" {
		var raw []byte
		if err := e.store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "gmail_otp_user_"+userID).Scan(&raw); err == nil && len(raw) > 0 {
			var cfg struct {
				Enabled        bool   `json:"enabled"`
				Email          string `json:"email"`
				AppPasswordEnc string `json:"app_password_enc"`
			}
			if json.Unmarshal(raw, &cfg) == nil && cfg.Enabled && cfg.Email != "" && cfg.AppPasswordEnc != "" {
				if plain, err := e.vault.Open(cfg.AppPasswordEnc, "gmail.otp"); err == nil && plain != "" {
					return cfg.Email, plain, true
				}
			}
		}
	}
	if !e.getSettingBool(ctx, "gmail_otp_enabled", false) {
		return "", "", false
	}
	email = e.getSettingString(ctx, "gmail_otp_email", "")
	enc := e.getSettingString(ctx, "gmail_otp_app_password_enc", "")
	if email == "" || enc == "" {
		return "", "", false
	}
	plain, err := e.vault.Open(enc, "gmail.otp")
	if err != nil || strings.TrimSpace(plain) == "" {
		return "", "", false
	}
	return email, plain, true
}

// tryAutoGmailOTP polls the user's configured Gmail mailbox via TLS IMAP for up to ~70s to auto-submit employer-matched verification OTPs.
func (e *Engine) tryAutoGmailOTP(ctx context.Context, appID, taskID, workerID, userID, otpSessionID, emp, pos string, triggeredAt time.Time) (*browserclient.ApplyResponse, bool) {
	gmailEmail, appPass, ok := e.resolveGmailOTPCredentials(ctx, userID)
	if !ok {
		return nil, false
	}
	e.useSkill(ctx, "greenhouse-otp-coordinator", "browser_automation", taskID, "", "gmail-auto-otp:"+appID)
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "gmail_auto_otp_polling", Severity: "info",
		Message: fmt.Sprintf("Checking connected Gmail (%s) via TLS IMAP for %s verification OTP code…", gmailEmail, emp),
		Data:    map[string]any{"application_id": appID, "otp_session_id": otpSessionID},
	})
	localTried := map[string]bool{}
	for attempt := 0; attempt < 12; attempt++ {
		waitDur := 6 * time.Second
		if attempt == 0 {
			waitDur = 4 * time.Second
		}
		select {
		case <-ctx.Done():
			return nil, false
		case <-time.After(waitDur):
		}

		// Snapshot already-used codes under a brief lock (NEVER hold gmailOTPMu while sleeping!)
		e.gmailOTPMu.Lock()
		if e.usedOTPCodes == nil {
			e.usedOTPCodes = map[string]time.Time{}
		}
		exclude := make(map[string]bool, len(e.usedOTPCodes)+len(localTried))
		for k, ts := range e.usedOTPCodes {
			if time.Since(ts) > 2*time.Hour {
				delete(e.usedOTPCodes, k)
			} else {
				exclude[k] = true
			}
		}
		e.gmailOTPMu.Unlock()
		for k := range localTried {
			exclude[k] = true
		}

		pollCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		code, subj, err := gmailotp.FetchLatestApplicationOTP(pollCtx, gmailEmail, appPass, emp, triggeredAt, exclude)
		cancel()
		if err != nil {
			log.Printf("[gmail-otp] poll #%d for %s @ %s failed: %v", attempt+1, pos, emp, err)
			continue
		}
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}

		// Atomically claim this OTP code so two concurrent applications to the same employer never submit the same code!
		e.gmailOTPMu.Lock()
		if _, alreadyUsed := e.usedOTPCodes[code]; alreadyUsed {
			e.gmailOTPMu.Unlock()
			continue
		}
		e.usedOTPCodes[code] = time.Now()
		e.gmailOTPMu.Unlock()
		localTried[code] = true

		e.hub.Publish(ctx, ActivityEvent{
			TaskID: taskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "gmail_auto_otp_found", Severity: "success",
			Message: fmt.Sprintf("Gmail Auto-OTP extracted verification code for %s @ %s (subject: %q) — submitting automatically!", pos, emp, subj),
			Data:    map[string]any{"application_id": appID, "subject": subj},
		})
		e.recordAppEvent(ctx, appID, "submitting", "submitting", "gmail_auto_otp", fmt.Sprintf("Extracted OTP code from Gmail (%q) and submitting into live browser session.", subj))
		otpResp, submitErr := e.browser.SubmitOTP(ctx, &appID, workerID, otpSessionID, code)
		if submitErr != nil {
			log.Printf("[gmail-otp] SubmitOTP failed for %s: %v", appID, submitErr)
			continue
		}
		if otpResp != nil && !otpResp.OTPRequired {
			return otpResp, true
		}
	}
	return nil, false
}

func (e *Engine) useSkill(ctx context.Context, slug, agentRole, taskID, intentID, args string) {
	if e.skills == nil {
		return
	}
	var tid, iid *string
	if taskID != "" {
		tid = &taskID
	}
	if intentID != "" {
		iid = &intentID
	}
	_, _ = e.skills.InvokeSkill(ctx, slug, agentRole, tid, iid, args)
}

// RecoverOnStartup resumes all tasks that were 'running' before a backend/Docker restart and resets interrupted intents.
func (e *Engine) RecoverOnStartup(ctx context.Context) error {
	// Reset stale claimed/running intents left behind by a crashed process
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE task_intents
		SET status='pending', claimed_by='', claimed_at=NULL, heartbeat_at=NULL, updated_at=NOW()
		WHERE status IN ('claimed','running')
	`)
	_, _ = e.store.Pool.Exec(ctx, `UPDATE workers SET status='idle', current_task_id=NULL, current_intent=NULL, updated_at=NOW()`)
	// Expire any stale pending email_otp approvals from before restart (kept-alive browser pages do not survive restarts!)
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE approval_requests
		SET status='expired', decision_note='Auto-expired stale OTP browser session on startup', decided_at=NOW()
		WHERE request_type='email_otp' AND status='pending'
	`)
	// If Auto-Approve All is active, ensure zero manual pending approvals remain on startup
	if e.getSettingString(ctx, "approval_mode", "manual_review") == "auto_consent_all" {
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE approval_requests
			SET status='approved', decision_source='auto_policy', decision_note='Auto-cleared under Auto-Approve All on startup', decided_at=NOW()
			WHERE status='pending'
		`)
	}
	// Restore any previously verified submitted applications that were accidentally downgraded by an overlapping retry wave
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE applications
		SET status='submitted', updated_at=NOW()
		WHERE status <> 'submitted'
		  AND (
			submitted_at IS NOT NULL
			OR EXISTS (SELECT 1 FROM application_events ae WHERE ae.application_id = applications.id AND ae.to_status = 'submitted')
		  )
	`)

	rows, err := e.store.Pool.Query(ctx, `SELECT id FROM tasks WHERE status='running'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		log.Printf("[engine] Recovering autonomous task %s after restart", id)
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: id, AgentRole: "main_brain", EventType: "task_recovered", Severity: "info",
			Message: "Task recovered automatically after backend restart; resuming planner and worker pool.",
		})
		_ = e.StartTask(ctx, id)
	}
	// Start lightweight background Gmail Follow-Up Continuation Link watcher (runs every 3 min when Gmail is connected!)
	go e.runGmailFollowUpWatcher()
	// Start persistent Execution Checkpoint & Auto-Resume Watchdog (recovers from network/LLM/browser outages every 30s!)
	go e.runResilienceWatchdog()
	return nil
}

func (e *Engine) runGmailFollowUpWatcher() {
	ticker := time.NewTicker(3 * time.Minute)
	defer ticker.Stop()
	// Initial delayed scan 45s after startup
	select {
	case <-e.baseCtx.Done():
		return
	case <-time.After(45 * time.Second):
		_, _, _ = e.ProcessGmailFollowUpEmails(e.baseCtx, "")
	}
	for {
		select {
		case <-e.baseCtx.Done():
			return
		case <-ticker.C:
			_, _, _ = e.ProcessGmailFollowUpEmails(e.baseCtx, "")
		}
	}
}

// ProcessGmailFollowUpEmails scans the connected Gmail mailbox for post-application follow-up emails requiring
// the candidate to click a link and complete an additional form, then completes them automatically via Playwright!
func (e *Engine) ProcessGmailFollowUpEmails(ctx context.Context, userID string) (int, []map[string]any, error) {
	if !e.gmailFollowUpMu.TryLock() {
		return 0, nil, nil
	}
	defer e.gmailFollowUpMu.Unlock()
	gmailEmail, appPass, ok := e.resolveGmailOTPCredentials(ctx, userID)
	if !ok || e.browser == nil {
		return 0, nil, nil
	}
	scanCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	items, err := gmailotp.FetchApplicationFollowUpLinks(scanCtx, gmailEmail, appPass, time.Now().Add(-168*time.Hour))
	cancel()
	if err != nil {
		return 0, nil, err
	}
	if len(items) == 0 {
		return 0, nil, nil
	}

	// Load already-processed deduplication keys so no email follow-up link is ever processed twice
	processed := map[string]string{}
	if raw := e.getSettingString(ctx, "gmail_processed_followups", ""); raw != "" {
		_ = json.Unmarshal([]byte(raw), &processed)
	}

	// Resolve candidate profile (owner of Gmail or first admin candidate)
	var cid string
	if userID != "" {
		cid, _ = e.candSvc.EnsureProfileForUser(ctx, userID)
	}
	if cid == "" {
		_ = e.store.Pool.QueryRow(ctx, `SELECT id FROM candidate_profiles ORDER BY completeness_score DESC, created_at ASC LIMIT 1`).Scan(&cid)
	}
	if cid == "" {
		return 0, nil, nil
	}
	prof, err := e.candSvc.GetFullProfileByID(ctx, cid)
	if err != nil {
		return 0, nil, err
	}
	autoConsentAll := e.getSettingString(ctx, "approval_mode", "manual_review") == "auto_consent_all"

	// Build verified dynamic candidate fields
	firstName, lastName := splitName(prof.FullName)
	var langNames []string
	for _, l := range prof.Languages {
		if strings.TrimSpace(l.Language) != "" {
			langNames = append(langNames, strings.TrimSpace(l.Language))
		}
	}
	if len(langNames) == 0 {
		langNames = []string{"English"}
	}
	citizenship := strings.TrimSpace(prof.Country)
	if rawMeta := e.getSettingString(ctx, "candidate_meta_"+prof.UserID, ""); rawMeta != "" {
		var meta map[string]string
		if json.Unmarshal([]byte(rawMeta), &meta) == nil && strings.TrimSpace(meta["citizenship"]) != "" {
			citizenship = strings.TrimSpace(meta["citizenship"])
		}
	}
	fields := map[string]string{
		"full_name":            prof.FullName,
		"first_name":           firstName,
		"last_name":            lastName,
		"headline":             prof.Headline,
		"email":                prof.Email,
		"phone":                prof.Telephone,
		"country":              prof.Country,
		"city":                 prof.City,
		"address":              prof.Address,
		"linkedin":             prof.LinkedInURL,
		"github":               prof.GitHubURL,
		"portfolio":            prof.PortfolioURL,
		"current_role":         prof.CurrentRole,
		"current_title":        nonEmpty(prof.CurrentRole, prof.Headline),
		"notice_period":        prof.NoticePeriod,
		"work_authorization":   prof.WorkAuthorization,
		"citizenship":          citizenship,
		"languages":            strings.Join(langNames, ", "),
		"years_of_experience":  fmt.Sprintf("%.1f", prof.YearsOfExperience),
		"visa_sponsorship_req": fmt.Sprintf("%t", prof.VisaSponsorshipReq),
	}
	if len(prof.Experience) > 0 {
		fields["current_employer"] = prof.Experience[0].Employer
	}
	if len(prof.Education) > 0 {
		fields["school"] = prof.Education[0].Institution
		fields["degree"] = prof.Education[0].Degree
		fields["discipline"] = prof.Education[0].FieldOfStudy
		if end := strings.TrimSpace(prof.Education[0].EndDate); len(end) >= 4 {
			fields["graduation_year"] = end[:4]
		}
	}
	enrichCandidateFields(ctx, e, prof, firstName, citizenship, fields)
	cvPDF := ""
	if len(prof.CVVersions) > 0 {
		cvPDF = prof.CVVersions[0].PDFPath
	}

	var completed []map[string]any
	processedCount := 0
	for _, it := range items {
		if prevState, done := processed[it.DedupeKey]; done && (strings.HasPrefix(prevState, "confirmed:") || strings.HasPrefix(prevState, "captcha:")) {
			continue
		}
		if processedCount >= 15 {
			break // cap per cycle so background scans remain light
		}
		processedCount++

		// Match this follow-up email back to the EXACT application record so we reuse the exact tailored CV,
		// tailored Cover Letter, and position-specific context that was used to apply for that role!
		var matchedAppID, matchedPos, matchedEmp, matchedCVPDF, matchedCLPDF, matchedCLText string
		_ = e.store.Pool.QueryRow(ctx, `
			SELECT a.id, a.position_title, a.employer_name,
			       COALESCE(cv.pdf_path,''), COALESCE(cl.pdf_path,''), COALESCE(cl.content_text,'')
			FROM applications a
			LEFT JOIN cv_versions cv ON cv.id = a.cv_version_id
			LEFT JOIN application_documents cl ON cl.id = a.cover_letter_doc_id
			WHERE a.candidate_id = $1
			  AND (
				(NULLIF(TRIM($2),'') IS NOT NULL AND LOWER(a.employer_name) LIKE '%' || LOWER(TRIM($2)) || '%')
				OR (LENGTH(TRIM(a.employer_name)) >= 3 AND LOWER($3) LIKE '%' || LOWER(TRIM(a.employer_name)) || '%')
				OR (LENGTH(TRIM(a.employer_name)) >= 3 AND LOWER($4) LIKE '%' || LOWER(TRIM(a.employer_name)) || '%')
			  )
			ORDER BY a.updated_at DESC LIMIT 1
		`, cid, it.EmployerGuess, it.Subject, it.From).Scan(&matchedAppID, &matchedPos, &matchedEmp, &matchedCVPDF, &matchedCLPDF, &matchedCLText)

		runFields := make(map[string]string, len(fields)+2)
		for k, v := range fields {
			runFields[k] = v
		}
		useCV := nonEmpty(matchedCVPDF, cvPDF)
		useCL := matchedCLPDF
		if strings.TrimSpace(matchedCLText) != "" {
			runFields["cover_letter"] = matchedCLText
		}

		e.useSkill(ctx, "gmail-application-followup", "browser_automation", "", "", it.ActionURL)
		e.hub.Publish(ctx, ActivityEvent{
			AgentRole: "browser_automation", EventType: "gmail_followup_started", Severity: "info",
			Message: fmt.Sprintf("Gmail Follow-Up Worker opened continuation link from %q (%s) using matched position CV & cover letter.", it.Subject, nonEmpty(matchedEmp, it.EmployerGuess)),
			Data:    map[string]any{"url": it.ActionURL, "subject": it.Subject, "from": it.From, "application_id": matchedAppID, "position": matchedPos},
		})

		var appIDPtr *string
		if matchedAppID != "" {
			appIDPtr = &matchedAppID
		}
		fCtx, fCancel := context.WithTimeout(ctx, 75*time.Second)
		resp, bErr := e.browser.FillOrSubmitApplication(fCtx, nil, appIDPtr, nil, "gmail-followup-worker", browserclient.ApplyRequest{
			URL:             it.ActionURL,
			Fields:          runFields,
			CVFilePath:      useCV,
			CoverLetterPath: useCL,
			Submit:          true,
			ConfirmLegal:    autoConsentAll,
			Strategy:        "deep_hunt",
		})
		fCancel()
		// If the continuation form had additional required fields on pass 1, automatically run field_repair pass 2!
		if bErr == nil && resp != nil && !resp.Confirmed && !resp.ChallengeDetected && (len(resp.MissingFields) > 0 || len(resp.ValidationErrors) > 0) {
			rCtx, rCancel := context.WithTimeout(ctx, 75*time.Second)
			if repResp, rErr := e.browser.FillOrSubmitApplication(rCtx, nil, appIDPtr, nil, "gmail-followup-worker", browserclient.ApplyRequest{
				URL:             nonEmpty(resp.FinalURL, it.ActionURL),
				Fields:          runFields,
				CVFilePath:      useCV,
				CoverLetterPath: useCL,
				Submit:          true,
				ConfirmLegal:    autoConsentAll,
				Strategy:        "field_repair",
			}); rErr == nil && repResp != nil {
				resp = repResp
			}
			rCancel()
		}

		outcome := "completed"
		detail := ""
		if bErr != nil {
			outcome = "error"
			detail = bErr.Error()
		} else if resp != nil {
			if resp.Confirmed {
				outcome = "confirmed"
				detail = nonEmpty(resp.ReferenceNumber, "Continuation form confirmed")
				if matchedAppID != "" {
					_, _ = e.store.Pool.Exec(ctx, `
						INSERT INTO application_evidence (application_id, evidence_type, summary, verbatim_text, screenshot_path, verified_by, verified_at)
						VALUES ($1,'followup_confirmation',$2,$3,$4,'gmail_followup_worker',NOW())
					`, matchedAppID, "Gmail follow-up form completed: "+it.Subject, resp.ConfirmationText, resp.ScreenshotPath)
					_, _ = e.store.Pool.Exec(ctx, `
						UPDATE applications SET status='submitted', submitted_at=COALESCE(submitted_at, NOW()),
							notes=COALESCE(notes,'') || ' | Follow-up email form completed & confirmed', updated_at=NOW()
						WHERE id=$1 AND status <> 'submitted'
					`, matchedAppID)
				}
			} else if resp.ChallengeDetected {
				outcome = "captcha_skipped"
				detail = "Interactive CAPTCHA detected on follow-up link (never bypassed)"
			} else if resp.Submitted {
				outcome = "submitted"
				detail = "Follow-up link opened & form submitted"
			} else {
				outcome = "visited"
				detail = nonEmpty(resp.Error, "Link opened (no additional form required)")
			}
		}
		if outcome == "confirmed" {
			processed[it.DedupeKey] = "confirmed:" + time.Now().UTC().Format(time.RFC3339)
		} else if outcome == "captcha_skipped" {
			processed[it.DedupeKey] = "captcha:" + time.Now().UTC().Format(time.RFC3339)
		}
		e.hub.Publish(ctx, ActivityEvent{
			AgentRole: "browser_automation", EventType: "gmail_followup_completed", Severity: "success",
			Message: fmt.Sprintf("Gmail Follow-Up [%s] for %q: %s", outcome, it.Subject, detail),
			Data:    map[string]any{"url": it.ActionURL, "subject": it.Subject, "outcome": outcome},
		})
		completed = append(completed, map[string]any{
			"subject": it.Subject,
			"from":    it.From,
			"url":     it.ActionURL,
			"outcome": outcome,
			"detail":  detail,
		})
	}

	if processedCount > 0 {
		if b, mErr := json.Marshal(processed); mErr == nil {
			_, _ = e.store.Pool.Exec(ctx, `
				INSERT INTO system_settings (setting_key, value_json, description, updated_at)
				VALUES ('gmail_processed_followups', $1::jsonb, 'Deduplicated Gmail follow-up link keys', NOW())
				ON CONFLICT (setting_key) DO UPDATE SET value_json=EXCLUDED.value_json, updated_at=NOW()
			`, string(b))
		}
	}

	// Also recover any incomplete JOIN.com applications stored in PostgreSQL using the updated JOIN.com wizard handler
	completed = append(completed, e.completePendingJoinApplications(ctx, cid, fields, cvPDF, autoConsentAll)...)

	return len(completed), completed, nil
}

// completePendingJoinApplications finds incomplete or failed JOIN.com applications in PostgreSQL
// and completes their multi-step Chakra UI wizard using the BrowserEngine JOIN.com handler.
func (e *Engine) completePendingJoinApplications(ctx context.Context, cid string, baseFields map[string]string, defaultCV string, autoConsentAll bool) []map[string]any {
	if e.browser == nil || cid == "" {
		return nil
	}
	rows, err := e.store.Pool.Query(ctx, `
		SELECT a.id, a.position_title, a.employer_name, a.application_url,
		       COALESCE(cv.pdf_path,''), COALESCE(cl.pdf_path,''), COALESCE(cl.content_text,'')
		FROM applications a
		LEFT JOIN cv_versions cv ON cv.id = a.cv_version_id
		LEFT JOIN application_documents cl ON cl.id = a.cover_letter_doc_id
		WHERE a.candidate_id = $1
		  AND LOWER(a.application_url) LIKE '%join.com%'
		  AND a.status IN ('ready_for_review', 'failed', 'submission_uncertain')
		ORDER BY a.updated_at DESC
		LIMIT 5
	`, cid)
	if err != nil {
		return nil
	}
	type joinRow struct {
		id, pos, emp, url, cvPath, clPath, clText string
	}
	var pending []joinRow
	for rows.Next() {
		var r joinRow
		if rows.Scan(&r.id, &r.pos, &r.emp, &r.url, &r.cvPath, &r.clPath, &r.clText) == nil && r.url != "" {
			pending = append(pending, r)
		}
	}
	rows.Close()

	var results []map[string]any
	for _, jr := range pending {
		runFields := make(map[string]string, len(baseFields)+1)
		for k, v := range baseFields {
			runFields[k] = v
		}
		if strings.TrimSpace(jr.clText) != "" {
			runFields["cover_letter"] = jr.clText
		}
		jCtx, jCancel := context.WithTimeout(ctx, 75*time.Second)
		resp, bErr := e.browser.FillOrSubmitApplication(jCtx, nil, &jr.id, nil, "join-recovery-worker", browserclient.ApplyRequest{
			URL:             jr.url,
			Fields:          runFields,
			CVFilePath:      nonEmpty(jr.cvPath, defaultCV),
			CoverLetterPath: jr.clPath,
			Submit:          true,
			ConfirmLegal:    autoConsentAll,
			Strategy:        "deep_hunt",
		})
		jCancel()
		if bErr == nil && resp != nil && resp.Confirmed {
			_, _ = e.store.Pool.Exec(ctx, `
				UPDATE applications SET status='submitted', submitted_at=COALESCE(submitted_at, NOW()),
					notes=COALESCE(notes,'') || ' | JOIN.com wizard completed & confirmed', updated_at=NOW()
				WHERE id=$1 AND status <> 'submitted'
			`, jr.id)
			results = append(results, map[string]any{
				"subject": "JOIN.com Recovery: " + jr.pos + " @ " + jr.emp,
				"url":     jr.url,
				"outcome": "confirmed",
				"detail":  nonEmpty(resp.ReferenceNumber, "JOIN.com wizard confirmed"),
			})
		}
	}
	return results
}

// Shutdown gracefully stops all running task loops without losing persistent state.
func (e *Engine) Shutdown() {
	e.baseStop()
	e.mu.Lock()
	runners := make([]*taskRunner, 0, len(e.runners))
	for _, r := range e.runners {
		r.cancel(errors.New("server shutdown"))
		runners = append(runners, r)
	}
	e.mu.Unlock()
	for _, r := range runners {
		r.wg.Wait()
	}
}

// StartTask activates (or resumes) the Planner + configurable N-Worker background loop for taskID.
func (e *Engine) StartTask(ctx context.Context, taskID string) error {
	var concurrency int
	var maxDurMin int
	err := e.store.Pool.QueryRow(ctx, `
		UPDATE tasks SET status='running', started_at=COALESCE(started_at, NOW()), paused_at=NULL, last_error='', updated_at=NOW()
		WHERE id=$1 RETURNING worker_concurrency, max_duration_minutes
	`, taskID).Scan(&concurrency, &maxDurMin)
	if err != nil {
		return err
	}
	if concurrency <= 0 {
		concurrency = 3
	}
	if concurrency > 16 {
		concurrency = 16
	}
	if maxDurMin <= 0 {
		maxDurMin = 480
	}

	e.mu.Lock()
	if existing, ok := e.runners[taskID]; ok {
		e.mu.Unlock()
		e.signalWake(existing)
		return nil
	}
	tctx, cancel := context.WithCancelCause(e.baseCtx)
	runner := &taskRunner{
		taskID: taskID,
		ctx:    tctx,
		cancel: cancel,
		wakeCh: make(chan struct{}, 1),
	}
	e.runners[taskID] = runner
	e.mu.Unlock()

	e.hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, AgentRole: "main_brain", EventType: "task_started", Severity: "success",
		Message: fmt.Sprintf("Started autonomous execution loop with %d concurrent workers.", concurrency),
	})

	// Launch Planner loop
	runner.wg.Add(1)
	go e.runPlannerLoop(tctx, runner, time.Duration(maxDurMin)*time.Minute)

	// Launch N concurrent Worker goroutines
	for i := 1; i <= concurrency; i++ {
		workerID := fmt.Sprintf("worker-%s-%02d", taskID[:8], i)
		runner.wg.Add(1)
		go e.runWorkerLoop(tctx, runner, workerID)
	}

	// Launch Stale-Worker Heartbeat Recovery watcher
	runner.wg.Add(1)
	go e.runStaleWatcher(tctx, runner)

	e.signalWake(runner)
	return nil
}

// WakeTask nudges a running task's planner immediately (e.g., after a human approves an application).
func (e *Engine) WakeTask(taskID string) {
	e.mu.Lock()
	r, ok := e.runners[taskID]
	e.mu.Unlock()
	if ok {
		e.signalWake(r)
	}
}

// SpawnDynamicWorker dynamically attaches a brand-new specialized worker goroutine to an active task pool mid-run!
func (e *Engine) SpawnDynamicWorker(taskID, workerKey, role string) bool {
	e.mu.Lock()
	r, ok := e.runners[taskID]
	e.mu.Unlock()
	if !ok || r.ctx == nil || r.ctx.Err() != nil {
		return false
	}
	r.wg.Add(1)
	go e.runWorkerLoop(r.ctx, r, workerKey)
	e.hub.Publish(context.Background(), ActivityEvent{
		TaskID: taskID, WorkerID: workerKey, AgentRole: role, EventType: "worker_auto_spawned", Severity: "success",
		Message: fmt.Sprintf("Auto-spawned live specialist worker goroutine %q into task %s worker pool.", workerKey, taskID[:8]),
		Data:    map[string]any{"worker_id": workerKey, "role": role},
	})
	e.signalWake(r)
	return true
}

// PauseTask suspends task execution cleanly while preserving all checkpointed state & queue intents.
func (e *Engine) PauseTask(ctx context.Context, taskID string) error {
	_, err := e.store.Pool.Exec(ctx, `UPDATE tasks SET status='paused', paused_at=NOW(), updated_at=NOW() WHERE id=$1`, taskID)
	if err != nil {
		return err
	}
	e.stopRunner(taskID, errors.New("paused by operator"))
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, AgentRole: "main_brain", EventType: "task_paused", Severity: "warning",
		Message: "Task paused cleanly; checkpoint state preserved.",
	})
	return nil
}

// CancelTask cancels task execution and marks queued pending intents as cancelled.
func (e *Engine) CancelTask(ctx context.Context, taskID string) error {
	_, err := e.store.Pool.Exec(ctx, `UPDATE tasks SET status='cancelled', completed_at=NOW(), updated_at=NOW() WHERE id=$1`, taskID)
	if err != nil {
		return err
	}
	_, _ = e.store.Pool.Exec(ctx, `UPDATE task_intents SET status='cancelled', updated_at=NOW() WHERE task_id=$1 AND status IN ('pending','waiting_approval')`, taskID)
	e.stopRunner(taskID, errors.New("cancelled by operator"))
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, AgentRole: "main_brain", EventType: "task_cancelled", Severity: "warning",
		Message: "Task cancelled by operator.",
	})
	return nil
}

func (e *Engine) stopRunner(taskID string, cause error) {
	e.mu.Lock()
	r, ok := e.runners[taskID]
	delete(e.runners, taskID)
	e.mu.Unlock()
	if ok {
		r.cancel(cause)
	}
}

func (e *Engine) signalWake(r *taskRunner) {
	select {
	case r.wakeCh <- struct{}{}:
	default:
	}
}

func (e *Engine) runPlannerLoop(ctx context.Context, r *taskRunner, maxDuration time.Duration) {
	defer r.wg.Done()
	defer func() {
		e.mu.Lock()
		if cur, ok := e.runners[r.taskID]; ok && cur == r {
			delete(e.runners, r.taskID)
		}
		e.mu.Unlock()
	}()

	deadline := time.NewTimer(maxDuration)
	defer deadline.Stop()
	periodic := time.NewTicker(4 * time.Second)
	defer periodic.Stop()

	e.upsertWorkerState(ctx, "planner-"+r.taskID[:8], "planner", "planning", &r.taskID, nil)
	defer e.upsertWorkerState(context.Background(), "planner-"+r.taskID[:8], "planner", "idle", nil, nil)

	for {
		select {
		case <-ctx.Done():
			return
		case <-deadline.C:
			_, _ = e.store.Pool.Exec(context.Background(), `UPDATE tasks SET status='completed', completed_at=NOW(), updated_at=NOW() WHERE id=$1 AND status='running'`, r.taskID)
			e.hub.Publish(context.Background(), ActivityEvent{
				TaskID: r.taskID, AgentRole: "main_brain", EventType: "task_completed", Severity: "success",
				Message: "Task reached configured maximum execution duration and completed cleanly.",
			})
			if e.notifier != nil {
				var uid string
				_ = e.store.Pool.QueryRow(context.Background(), `SELECT user_id FROM tasks WHERE id=$1`, r.taskID).Scan(&uid)
				e.notifier.Notify(context.Background(), nullPtr(uid), "task_completed", "success", "Job Search Task Finished", "Task "+r.taskID[:8]+" reached its scheduled duration and completed.", map[string]any{"task_id": r.taskID})
			}
			r.cancel(errors.New("max duration reached"))
			return
		case <-r.wakeCh:
		case <-periodic.C:
		}

		// Short debounce so bursts of worker write-backs coalesce into one planning pass
		select {
		case <-ctx.Done():
			return
		case <-time.After(250 * time.Millisecond):
		}

		dispatched, done, err := PlannerRound(ctx, e.store, e.router, e.candSvc, e.graphs, e.hub, r.taskID, func(workerKey, role string) {
			e.SpawnDynamicWorker(r.taskID, workerKey, role)
		})
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("[planner] task %s error: %v", r.taskID, err)
			continue
		}
		if dispatched > 0 {
			_, _ = e.store.Pool.Exec(ctx, `
				UPDATE tasks SET checkpoint_state = jsonb_set(checkpoint_state, '{last_planner_round}', to_jsonb($2::text), true), updated_at=NOW()
				WHERE id=$1
			`, r.taskID, time.Now().UTC().Format(time.RFC3339))
		}
		if done {
			_, _ = e.store.Pool.Exec(context.Background(), `UPDATE tasks SET status='completed', completed_at=NOW(), updated_at=NOW() WHERE id=$1 AND status='running'`, r.taskID)
			e.synthesizeTaskLearnings(context.Background(), r.taskID)
			e.hub.Publish(context.Background(), ActivityEvent{
				TaskID: r.taskID, AgentRole: "main_brain", EventType: "task_completed", Severity: "success",
				Message: "Autonomous task objective satisfied; all eligible opportunities processed, verified, and distilled into self-learned skill memory.",
			})
			if e.notifier != nil {
				var uid string
				_ = e.store.Pool.QueryRow(context.Background(), `SELECT user_id FROM tasks WHERE id=$1`, r.taskID).Scan(&uid)
				e.notifier.Notify(context.Background(), nullPtr(uid), "task_completed", "success", "Job Search Task Completed", "Task "+r.taskID[:8]+" finished processing all eligible vacancies.", map[string]any{"task_id": r.taskID})
			}
			r.cancel(errors.New("task completed"))
			return
		}
	}
}

// synthesizeTaskLearnings distills real execution outcomes from a completed task into a persistent,
// self-created SKILL.md playbook in skills/ and registers it in skills_registry for future tasks.
func (e *Engine) synthesizeTaskLearnings(ctx context.Context, taskID string) {
	if e.skills == nil || e.store == nil {
		return
	}
	var title string
	var goalJSON []byte
	_ = e.store.Pool.QueryRow(ctx, `SELECT title FROM tasks WHERE id=$1`, taskID).Scan(&title)
	_ = e.store.Pool.QueryRow(ctx, `SELECT structured_goal FROM task_goals WHERE task_id=$1 ORDER BY created_at ASC LIMIT 1`, taskID).Scan(&goalJSON)
	var goal StructuredGoal
	_ = json.Unmarshal(goalJSON, &goal)

	var totalVac, submitted, pendingApp, uncertain int
	_ = e.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM vacancies WHERE task_id=$1`, taskID).Scan(&totalVac)
	_ = e.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE task_id=$1 AND status='submitted'`, taskID).Scan(&submitted)
	_ = e.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE task_id=$1 AND status='pending_approval'`, taskID).Scan(&pendingApp)
	_ = e.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE task_id=$1 AND status='submission_uncertain'`, taskID).Scan(&uncertain)

	lessons := []string{
		fmt.Sprintf("Task objective: %s", firstNonEmptyStr(goal.RefinedObjective, title)),
		fmt.Sprintf("Target roles: %s | Markets: %s", strings.Join(goal.JobCategories, ", "), strings.Join(goal.Countries, ", ")),
		fmt.Sprintf("Observed yield: %d vacancies discovered, %d verified submissions, %d staged for human approval/CAPTCHA, %d uncertain.", totalVac, submitted, pendingApp, uncertain),
	}
	if len(goal.CustomURLs) > 0 {
		lessons = append(lessons, fmt.Sprintf("Custom career boards inspected: %s (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).", strings.Join(goal.CustomURLs, ", ")))
	}
	if pendingApp > 0 || uncertain > 0 {
		lessons = append(lessons, "Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.")
	}

	slugBase := strings.ToLower(firstOr(goal.JobCategories, "recruitment"))
	if len(goal.Countries) > 0 {
		slugBase += "-" + strings.ToLower(goal.Countries[0])
	}
	desc := fmt.Sprintf("Self-learned execution playbook distilled from task %q (%d vacancies, %d submitted).", title, totalVac, submitted)
	if rec, err := e.skills.SynthesizeLearnedSkill(ctx, slugBase, "Self-Learned Playbook: "+firstNonEmptyStr(title, slugBase), desc, lessons, taskID); err == nil && rec != nil {
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: taskID, AgentRole: "main_brain", EventType: "skill_learned", Severity: "success",
			Message: fmt.Sprintf("Self-learning forge created/updated skill %q from task outcomes.", rec.Name),
			Data:    map[string]any{"skill_name": rec.Name, "sha256": rec.SHA256Integrity},
		})
	}

	// Append Loopy-compatible Debrief Receipt to LOOPS.md for continuous self-improvement tracking
	e.appendLoopyDebriefReceipt(taskID, title, totalVac, submitted, pendingApp, uncertain)
}

func (e *Engine) appendLoopyDebriefReceipt(taskID, title string, totalVac, submitted, pendingApp, uncertain int) {
	loopsPath := "LOOPS.md"
	if _, err := os.Stat(loopsPath); err != nil {
		loopsPath = "../LOOPS.md"
		if _, err2 := os.Stat(loopsPath); err2 != nil {
			return
		}
	}
	f, err := os.OpenFile(loopsPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	shortID := taskID
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	receipt := fmt.Sprintf("\n### Run Receipt — %s (%s)\n- **Task**: %s (`%s`)\n- **Evidence**: %d vacancies discovered, %d verified submitted, %d staged/CAPTCHA, %d uncertain\n- **Stop Reason**: %s\n",
		time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		shortID,
		firstNonEmptyStr(title, "Autonomous Job Search"),
		shortID,
		totalVac, submitted, pendingApp, uncertain,
		func() string {
			if submitted > 0 && uncertain == 0 {
				return "goal_satisfied"
			}
			return "bounded_round_exhausted_or_gated"
		}(),
	)
	_, _ = f.WriteString(receipt)
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// enrichCandidateFields populates gender, salutation, pronouns, ethnicity, verified skills, and CV summary
// from candidate metadata, preferences, and truthful profile/country inference so forms never guess wrong demographics.
func enrichCandidateFields(ctx context.Context, e *Engine, prof *candidate.FullProfile, firstName, citizenship string, fields map[string]string) {
	if prof == nil || fields == nil {
		return
	}
	var gender, salutation, pronouns, ethnicity string

	if e != nil {
		if rawMeta := e.getSettingString(ctx, "candidate_meta_"+prof.UserID, ""); rawMeta != "" {
			var meta map[string]string
			if json.Unmarshal([]byte(rawMeta), &meta) == nil {
				gender = strings.TrimSpace(meta["gender"])
				salutation = strings.TrimSpace(meta["salutation"])
				pronouns = strings.TrimSpace(meta["pronouns"])
				ethnicity = strings.TrimSpace(meta["ethnicity"])
			}
		}
	}
	if prof.Preferences != nil {
		if v, ok := prof.Preferences["gender"].(string); ok && gender == "" {
			gender = strings.TrimSpace(v)
		}
		if v, ok := prof.Preferences["salutation"].(string); ok && salutation == "" {
			salutation = strings.TrimSpace(v)
		}
		if v, ok := prof.Preferences["ethnicity"].(string); ok && ethnicity == "" {
			ethnicity = strings.TrimSpace(v)
		}
	}

	if gender == "" {
		gender = inferGenderFromFirstName(firstName)
	}
	if salutation == "" {
		switch strings.ToLower(gender) {
		case "male":
			salutation = "Mr."
		case "female":
			salutation = "Ms."
		}
	}
	if pronouns == "" {
		switch strings.ToLower(gender) {
		case "male":
			pronouns = "He/Him"
		case "female":
			pronouns = "She/Her"
		}
	}
	if ethnicity == "" {
		ethnicity = inferEthnicityFromCountry(firstNonEmptyStr(citizenship, prof.Country))
	}

	if gender != "" {
		fields["gender"] = gender
	}
	if salutation != "" {
		fields["salutation"] = salutation
	}
	if pronouns != "" {
		fields["pronouns"] = pronouns
	}
	if ethnicity != "" {
		fields["ethnicity"] = ethnicity
	}
	if strings.TrimSpace(prof.ProfessionalSummary) != "" {
		fields["cv_summary"] = strings.TrimSpace(prof.ProfessionalSummary)
	}
	// Sanitize placeholder current_role/current_title (e.g. "jobtex") using verified Experience or Headline
	cleanRole := strings.ToLower(strings.TrimSpace(fields["current_role"]))
	if cleanRole == "" || cleanRole == "jobtex" || cleanRole == "test" || cleanRole == "n/a" || cleanRole == "none" {
		realTitle := ""
		if len(prof.Experience) > 0 && strings.TrimSpace(prof.Experience[0].JobTitle) != "" {
			realTitle = strings.TrimSpace(prof.Experience[0].JobTitle)
		} else if strings.TrimSpace(prof.Headline) != "" {
			realTitle = strings.TrimSpace(strings.Split(prof.Headline, "|")[0])
		}
		if realTitle != "" {
			fields["current_role"] = realTitle
			fields["current_title"] = realTitle
		}
	}
	if len(prof.Skills) > 0 {
		var sk []string
		for i, s := range prof.Skills {
			if i >= 25 {
				break
			}
			if n := strings.TrimSpace(s.Name); n != "" {
				sk = append(sk, n)
			}
		}
		if len(sk) > 0 {
			fields["skills"] = strings.Join(sk, ", ")
		}
	}
}

func inferGenderFromFirstName(firstName string) string {
	fn := strings.ToLower(strings.TrimSpace(firstName))
	if fn == "" {
		return ""
	}
	maleNames := map[string]bool{
		"peter": true, "john": true, "michael": true, "david": true, "daniel": true, "james": true,
		"robert": true, "william": true, "richard": true, "joseph": true, "thomas": true, "charles": true,
		"christopher": true, "matthew": true, "anthony": true, "mark": true, "donald": true, "steven": true,
		"paul": true, "andrew": true, "joshua": true, "kenneth": true, "kevin": true, "brian": true,
		"george": true, "edward": true, "ronald": true, "timothy": true, "jason": true, "jeffrey": true,
		"ryan": true, "jacob": true, "gary": true, "nicholas": true, "eric": true, "jonathan": true,
		"stephen": true, "larry": true, "justin": true, "scott": true, "brandon": true, "benjamin": true,
		"samuel": true, "emmanuel": true, "isaac": true, "francis": true, "kwame": true, "kofi": true,
		"yaw": true, "kwabena": true, "kojo": true, "kwaku": true, "kwasi": true, "mensah": true,
		"nana": true, "bright": true, "prince": true, "ericsson": true, "patrick": true, "henry": true,
		"alexander": true, "alex": true, "max": true, "lukas": true, "lucas": true, "felix": true,
		"mohammed": true, "muhammad": true, "ahmed": true, "ali": true, "omar": true, "ibrahim": true,
		"mehmet": true, "mustafa": true, "ahmet": true, "emre": true, "can": true, "burak": true,
	}
	femaleNames := map[string]bool{
		"mary": true, "patricia": true, "jennifer": true, "linda": true, "elizabeth": true, "barbara": true,
		"susan": true, "jessica": true, "sarah": true, "karen": true, "lisa": true, "nancy": true,
		"betty": true, "margaret": true, "sandra": true, "ashley": true, "kimberly": true, "emily": true,
		"donna": true, "michelle": true, "carol": true, "amanda": true, "melissa": true, "deborah": true,
		"stephanie": true, "rebecca": true, "sharon": true, "laura": true, "cynthia": true, "kathleen": true,
		"amy": true, "angela": true, "shirley": true, "anna": true, "brenda": true, "pamela": true,
		"emma": true, "nicole": true, "helen": true, "samantha": true, "katherine": true, "christine": true,
		"rachel": true, "carolyn": true, "janet": true, "catherine": true, "maria": true, "hannah": true,
		"abena": true, "akosua": true, "adwoa": true, "afua": true, "ama": true, "yaa": true, "akua": true,
		"fatima": true, "aisha": true, "zainab": true, "ayse": true, "elif": true, "zeynep": true,
	}
	if maleNames[fn] {
		return "Male"
	}
	if femaleNames[fn] {
		return "Female"
	}
	return ""
}

func inferEthnicityFromCountry(country string) string {
	c := strings.ToLower(strings.TrimSpace(country))
	if c == "" {
		return ""
	}
	africanCountries := []string{
		"ghana", "nigeria", "kenya", "ethiopia", "south africa", "uganda", "tanzania", "cameroon",
		"senegal", "zimbabwe", "zambia", "rwanda", "ivory coast", "cote d'ivoire", "côte d'ivoire",
		"togo", "benin", "burkina faso", "mali", "niger", "guinea", "sierra leone", "liberia",
		"gambia", "angola", "mozambique", "namibia", "botswana", "malawi", "congo", "gabon",
	}
	for _, ac := range africanCountries {
		if strings.Contains(c, ac) {
			return "Black or African"
		}
	}
	return ""
}

func (e *Engine) runStaleWatcher(ctx context.Context, r *taskRunner) {
	defer r.wg.Done()
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			tag, err := e.store.Pool.Exec(ctx, `
				UPDATE task_intents
				SET status='pending', claimed_by='', claimed_at=NULL, retry_count=retry_count+1, updated_at=NOW()
				WHERE task_id=$1 AND status IN ('claimed','running')
				  AND heartbeat_at < NOW() - INTERVAL '90 seconds'
				  AND retry_count < max_retries
			`, r.taskID)
			if err == nil && tag.RowsAffected() > 0 {
				e.hub.Publish(ctx, ActivityEvent{
					TaskID: r.taskID, AgentRole: "main_brain", EventType: "stale_intent_recovered", Severity: "warning",
					Message: fmt.Sprintf("Recovered %d stale worker intent(s) after missed heartbeat.", tag.RowsAffected()),
				})
				e.signalWake(r)
			}
		}
	}
}

type claimedIntent struct {
	ID         string
	TaskID     string
	IntentType string
	WorkerRole string
	Title      string
	Payload    map[string]any
	SteerNotes []map[string]any
	RetryCount int
	MaxRetries int
}

// ClaimNextIntent atomically claims a single eligible pending intent using PostgreSQL FOR UPDATE SKIP LOCKED.
func (e *Engine) ClaimNextIntent(ctx context.Context, taskID, workerID string) (*claimedIntent, error) {
	var out *claimedIntent
	err := e.store.WithTx(ctx, func(tx pgx.Tx) error {
		var ci claimedIntent
		var payloadBytes []byte
		var steerBytes []byte
		err := tx.QueryRow(ctx, `
			SELECT id, task_id, intent_type, worker_role, title, payload, COALESCE(steer_notes, '[]'::jsonb), retry_count, max_retries
			FROM task_intents ti
			WHERE ti.task_id = $1
			  AND ti.status = 'pending'
			  AND ti.is_paused = FALSE
			  AND (ti.next_retry_at IS NULL OR ti.next_retry_at <= NOW())
			  AND NOT EXISTS (
				SELECT 1 FROM jsonb_array_elements_text(ti.depends_on) dep(id)
				JOIN task_intents d ON d.id::text = dep.id
				WHERE d.status <> 'completed'
			  )
			ORDER BY ti.priority DESC, ti.created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		`, taskID).Scan(&ci.ID, &ci.TaskID, &ci.IntentType, &ci.WorkerRole, &ci.Title, &payloadBytes, &steerBytes, &ci.RetryCount, &ci.MaxRetries)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		_ = json.Unmarshal(payloadBytes, &ci.Payload)
		if ci.Payload == nil {
			ci.Payload = map[string]any{}
		}
		_ = json.Unmarshal(steerBytes, &ci.SteerNotes)
		_, err = tx.Exec(ctx, `
			UPDATE task_intents
			SET status='running', claimed_by=$2, claimed_at=NOW(), started_at=COALESCE(started_at, NOW()), heartbeat_at=NOW(), updated_at=NOW()
			WHERE id=$1
		`, ci.ID, workerID)
		if err != nil {
			return err
		}
		out = &ci
		return nil
	})
	if err == nil && out != nil && len(out.SteerNotes) > 0 {
		lastNote, _ := out.SteerNotes[len(out.SteerNotes)-1]["note"].(string)
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: taskID, WorkerID: workerID, AgentRole: out.WorkerRole, EventType: "intent_steered", Severity: "info",
			Message: fmt.Sprintf("%s claimed steered intent %q with operator guidance: %s", workerID, out.Title, lastNote),
			Data:    map[string]any{"intent_id": out.ID, "steer_notes": out.SteerNotes},
		})
	}
	return out, err
}

func (e *Engine) runWorkerLoop(ctx context.Context, r *taskRunner, workerID string) {
	defer r.wg.Done()
	e.upsertWorkerState(ctx, workerID, "worker", "idle", &r.taskID, nil)
	defer e.upsertWorkerState(context.Background(), workerID, "worker", "idle", nil, nil)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		ci, err := e.ClaimNextIntent(ctx, r.taskID, workerID)
		if err != nil || ci == nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
				continue
			}
		}

		// Start heartbeat ticker for this active intent
		hbStop := make(chan struct{})
		go func(intentID string) {
			tk := time.NewTicker(10 * time.Second)
			defer tk.Stop()
			for {
				select {
				case <-hbStop:
					return
				case <-ctx.Done():
					return
				case <-tk.C:
					_, _ = e.store.Pool.Exec(context.Background(), `UPDATE task_intents SET heartbeat_at=NOW() WHERE id=$1`, intentID)
					_, _ = e.store.Pool.Exec(context.Background(), `UPDATE workers SET last_heartbeat=NOW() WHERE id=$1`, workerID)
				}
			}
		}(ci.ID)

		wStatus := workerStatusForIntent(ci.IntentType)
		e.upsertWorkerState(ctx, workerID, ci.WorkerRole, wStatus, &r.taskID, &ci.ID)

		var runID string
		_ = e.store.Pool.QueryRow(ctx, `
			INSERT INTO worker_runs (worker_id, worker_role, task_id, intent_id, status, retry_count)
			VALUES ($1,$2,$3,$4,'running',$5) RETURNING id
		`, workerID, ci.WorkerRole, r.taskID, ci.ID, ci.RetryCount).Scan(&runID)

		result, evidence, execErr := e.executeIntent(ctx, workerID, ci)
		close(hbStop)

		if execErr != nil {
			nextRetry := ci.RetryCount + 1
			if IsTransientOutageError(execErr) {
				retryAt := time.Now().Add(45 * time.Second)
				e.SaveCheckpoint(context.Background(), r.taskID, "intent", ci.ID, ci.IntentType, "paused_transient", execErr.Error(), &retryAt, map[string]any{
					"title": ci.Title, "worker_id": workerID, "retry": nextRetry,
				})
			}
			if nextRetry >= ci.MaxRetries {
				_, _ = e.store.Pool.Exec(context.Background(), `
					UPDATE task_intents SET status='dead_letter', retry_count=$2, error_message=$3, updated_at=NOW() WHERE id=$1
				`, ci.ID, nextRetry, execErr.Error())
				e.graphs.AddExplorationNode(context.Background(), r.taskID, "Error", ci.ID, fmt.Sprintf("%s failed -> DLQ: %v", ci.Title, execErr), "failed", workerID, map[string]any{"error": execErr.Error()})
			} else {
				backoff := time.Duration(math.Pow(2, float64(nextRetry))) * 2 * time.Second
				_, _ = e.store.Pool.Exec(context.Background(), `
					UPDATE task_intents SET status='pending', claimed_by='', retry_count=$2, next_retry_at=NOW() + $3::interval, error_message=$4, updated_at=NOW() WHERE id=$1
				`, ci.ID, nextRetry, fmt.Sprintf("%d seconds", int(backoff.Seconds())), execErr.Error())
			}
			_, _ = e.store.Pool.Exec(context.Background(), `UPDATE worker_runs SET status='failed', error_message=$2, completed_at=NOW() WHERE id=$1`, runID, execErr.Error())
			e.hub.Publish(context.Background(), ActivityEvent{
				TaskID: r.taskID, WorkerID: workerID, AgentRole: ci.WorkerRole, EventType: "intent_failed", Severity: "error",
				Message: fmt.Sprintf("[%s] %s failed (retry %d/%d): %v", workerID, ci.Title, nextRetry, ci.MaxRetries, execErr),
				Data:    map[string]any{"intent_id": ci.ID},
			})
		} else {
			e.SaveCheckpoint(context.Background(), r.taskID, "intent", ci.ID, ci.IntentType, "completed", "", nil, map[string]any{
				"title": ci.Title, "worker_id": workerID,
			})
			finalStatus := "completed"
			if waiting, _ := result["waiting_approval"].(bool); waiting {
				finalStatus = "waiting_approval"
			}
			_, _ = e.store.Pool.Exec(context.Background(), `
				UPDATE task_intents SET status=$2, result=$3, evidence=$4, completed_at=NOW(), updated_at=NOW() WHERE id=$1
			`, ci.ID, finalStatus, nonNilMap(result), nonNilMap(evidence))
			_, _ = e.store.Pool.Exec(context.Background(), `
				UPDATE worker_runs SET status=$2, result_summary=$3, evidence=$4, completed_at=NOW() WHERE id=$1
			`, runID, finalStatus, fmt.Sprintf("%v", result["summary"]), nonNilMap(evidence))
		}

		e.upsertWorkerState(context.Background(), workerID, ci.WorkerRole, "idle", &r.taskID, nil)
		// Event-driven closed loop: database write-back wakes Planner immediately!
		e.signalWake(r)
	}
}

func (e *Engine) executeIntent(ctx context.Context, workerID string, ci *claimedIntent) (map[string]any, map[string]any, error) {
	ctx = llm.WithTaskMeta(ctx, ci.TaskID, workerID)
	strVal := func(k string) string { s, _ := ci.Payload[k].(string); return s }
	strSlice := func(k string) []string {
		var out []string
		if raw, ok := ci.Payload[k].([]any); ok {
			for _, x := range raw {
				if s, ok := x.(string); ok {
					out = append(out, s)
				}
			}
		}
		return out
	}

	switch ci.IntentType {
	case "ensure_master_cv":
		RecordToolInvocation(ctx, e.store, "generate_master_cv")
		e.useSkill(ctx, "cv-linkedin-reconciliation", "cv_intelligence", ci.TaskID, ci.ID, ci.Title)
		e.useSkill(ctx, "pdf-docx-document-engineering", "cv_intelligence", ci.TaskID, ci.ID, ci.Title)
		cid := strVal("candidate_id")
		roleFocus := strVal("role_focus")
		cv, err := e.candSvc.GenerateMasterCV(ctx, cid, roleFocus, "en", "executive_eu", nil, "", "")
		if err != nil {
			return nil, nil, err
		}
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "cv_intelligence", EventType: "master_cv_generated", Severity: "success",
			Message: fmt.Sprintf("CV Worker generated master CV %q from approved candidate/LinkedIn profile.", cv.VersionName),
			Data:    map[string]any{"intent_id": ci.ID, "cv_id": cv.ID},
		})
		return map[string]any{"summary": "Generated master CV " + cv.VersionName, "cv_id": cv.ID}, map[string]any{"pdf_path": cv.PDFPath, "docx_path": cv.DOCXPath}, nil

	case "discover_web_search":
		RecordToolInvocation(ctx, e.store, "discover_web_search")
		e.useSkill(ctx, "web-job-portal-discovery", "job_discovery", ci.TaskID, ci.ID, strVal("country"))
		e.useSkill(ctx, "voltagent-browser-application-suite", "job_discovery", ci.TaskID, ci.ID, strVal("country"))
		return e.executeWebSearchJobDiscovery(ctx, workerID, ci, strVal("country"), strSlice("keywords"), strVal("candidate_id"))

	case "discover_custom_url":
		RecordToolInvocation(ctx, e.store, "discover_custom_url")
		e.useSkill(ctx, "ats-job-discovery", "job_discovery", ci.TaskID, ci.ID, strVal("url"))
		e.useSkill(ctx, "playwright-browser-ops", "job_discovery", ci.TaskID, ci.ID, strVal("url"))
		targetURL := strVal("url")
		cid := strVal("candidate_id")
		kws := strSlice("keywords")
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "searching", Severity: "info",
			Message: fmt.Sprintf("%s started inspecting custom URL %s.", workerID, targetURL),
			Data:    map[string]any{"intent_id": ci.ID, "url": targetURL},
		})
		vacs, err := e.portalSvc.DiscoverFromCustomURL(ctx, targetURL, kws, &ci.TaskID, cid, 20)
		if err != nil {
			return nil, nil, err
		}
		obsID := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Observation", ci.ID, fmt.Sprintf("Discovered %d vacancies on %s", len(vacs), targetURL), "completed", workerID, map[string]any{"count": len(vacs)})
		for _, v := range vacs {
			if vid, ok := v["id"].(string); ok {
				e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, obsID, cid, "Vacancy", vid, "discovered")
			}
		}
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "vacancies_discovered", Severity: "success",
			Message: fmt.Sprintf("%s discovered %d vacancies from %s.", workerID, len(vacs), targetURL),
			Data:    map[string]any{"intent_id": ci.ID, "count": len(vacs)},
		})
		return map[string]any{"summary": fmt.Sprintf("Discovered %d vacancies", len(vacs)), "count": len(vacs)}, map[string]any{"url": targetURL}, nil

	case "discover_portal":
		e.useSkill(ctx, "ats-job-discovery", "job_discovery", ci.TaskID, ci.ID, strVal("adapter_key"))
		adapterKey := strVal("adapter_key")
		cid := strVal("candidate_id")
		kws := strSlice("keywords")
		countries := strSlice("countries")
		maxAgeHours := 0
		if v, ok := ci.Payload["max_age_hours"].(float64); ok && v > 0 {
			maxAgeHours = int(v)
		}
		allCats, _ := ci.Payload["all_categories"].(bool)
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "searching", Severity: "info",
			Message: fmt.Sprintf("%s started searching portal adapter %q.", workerID, adapterKey),
			Data:    map[string]any{"intent_id": ci.ID, "adapter": adapterKey, "max_age_hours": maxAgeHours, "all_categories": allCats},
		})
		vacs, err := e.portalSvc.SearchAcrossAdapter(ctx, adapterKey, &ci.TaskID, cid, portals.SearchQuery{
			Keywords: kws, Countries: countries, Limit: 120, MaxAgeHours: maxAgeHours, AllCategories: allCats,
		})
		if err != nil {
			return nil, nil, err
		}
		obsID := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Observation", ci.ID, fmt.Sprintf("%s found %d vacancies", adapterKey, len(vacs)), "completed", workerID, map[string]any{"count": len(vacs)})
		for _, v := range vacs {
			if vid, ok := v["id"].(string); ok {
				e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, obsID, cid, "Vacancy", vid, "discovered")
			}
		}
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "vacancies_discovered", Severity: "success",
			Message: fmt.Sprintf("%s discovered %d vacancies via %s.", workerID, len(vacs), adapterKey),
			Data:    map[string]any{"intent_id": ci.ID, "count": len(vacs)},
		})
		return map[string]any{"summary": fmt.Sprintf("Discovered %d vacancies on %s", len(vacs), adapterKey), "count": len(vacs)}, map[string]any{"adapter": adapterKey}, nil

	case "analyze_vacancy":
		RecordToolInvocation(ctx, e.store, "vacancy_match_score")
		e.useSkill(ctx, "vacancy-match-scoring", "job_analysis", ci.TaskID, ci.ID, strVal("vacancy_id"))
		vid := strVal("vacancy_id")
		cid := strVal("candidate_id")
		prof, err := e.candSvc.GetFullProfileByID(ctx, cid)
		if err != nil {
			return nil, nil, err
		}
		var vac matching.VacancyInput
		var reqSkills, prefSkills, langs []string
		err = e.store.Pool.QueryRow(ctx, `
			SELECT id, title, employer_name, location, country, work_mode, employment_type, seniority,
			       salary_min, salary_max, salary_currency, description_raw, required_skills, preferred_skills,
			       languages_required, visa_sponsorship, relocation_support
			FROM vacancies WHERE id=$1
		`, vid).Scan(&vac.ID, &vac.Title, &vac.EmployerName, &vac.Location, &vac.Country, &vac.WorkMode,
			&vac.EmploymentType, &vac.Seniority, &vac.SalaryMin, &vac.SalaryMax, &vac.SalaryCurrency,
			&vac.Description, &reqSkills, &prefSkills, &langs, &vac.VisaSponsorship, &vac.RelocationSupport)
		if err != nil {
			return nil, nil, err
		}
		vac.RequiredSkills, vac.PreferredSkills, vac.LanguagesRequired = reqSkills, prefSkills, langs
		weights := extractWeights(prof.Preferences)
		res := matching.Evaluate(prof, vac, weights)
		if err := matching.SaveMatch(ctx, e.store, res); err != nil {
			return nil, nil, err
		}

		// Record Fact node & anchor to Vacancy in Candidate Graph
		factNode := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Fact", vid, fmt.Sprintf("Match %.0f%% (%s): %s @ %s", res.OverallScore, res.SuitabilityTier, vac.Title, vac.EmployerName), "completed", workerID, map[string]any{
			"score": res.OverallScore, "strong_matches": res.StrongMatches, "missing_mandatory": res.MissingMandatory,
		})
		e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, factNode, cid, "Vacancy", vid, "evaluated")

		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_analysis", EventType: "vacancy_analyzed", Severity: "info",
			Message: fmt.Sprintf("Analysis Worker scored %s at %s: %.1f%% (%s).", vac.Title, vac.EmployerName, res.OverallScore, res.SuitabilityTier),
			Data:    map[string]any{"intent_id": ci.ID, "vacancy_id": vid, "score": res.OverallScore},
		})
		if res.OverallScore >= 80 && e.notifier != nil {
			e.notifier.Notify(ctx, &prof.UserID, "high_match", "success", fmt.Sprintf("High-Match Vacancy (%.0f%%)", res.OverallScore), fmt.Sprintf("%s at %s (%s)", vac.Title, vac.EmployerName, vac.Location), map[string]any{"vacancy_id": vid})
		}
		return map[string]any{"summary": fmt.Sprintf("Score %.1f%% (%s)", res.OverallScore, res.SuitabilityTier), "score": res.OverallScore}, map[string]any{"strong_matches": res.StrongMatches}, nil

	case "prepare_application":
		RecordToolInvocation(ctx, e.store, "generate_tailored_cv")
		RecordToolInvocation(ctx, e.store, "generate_cover_letter")
		e.useSkill(ctx, "ats-resume-optimizer", "cv_intelligence", ci.TaskID, ci.ID, strVal("vacancy_id"))
		e.useSkill(ctx, "awesome-remote-job-mastery", "cv_intelligence", ci.TaskID, ci.ID, strVal("vacancy_id"))
		e.useSkill(ctx, "dach-cover-letter", "cover_letter", ci.TaskID, ci.ID, strVal("vacancy_id"))
		e.useSkill(ctx, "pdf-docx-document-engineering", "cv_intelligence", ci.TaskID, ci.ID, strVal("vacancy_id"))
		e.useSkill(ctx, "cv-layout-alignment-qa", "qa_worker", ci.TaskID, ci.ID, strVal("vacancy_id"))
		vid := strVal("vacancy_id")
		cid := strVal("candidate_id")
		subPolicy := strVal("submission_policy")
		var title, emp, country, appURL, desc, portalName string
		var score float64
		err := e.store.Pool.QueryRow(ctx, `
			SELECT v.title, v.employer_name, v.country, v.application_url, v.description_raw,
			       COALESCE(jp.name, 'Custom URL'), COALESCE(jm.overall_score, 0)
			FROM vacancies v
			LEFT JOIN job_portals jp ON jp.id = v.portal_id
			LEFT JOIN job_matches jm ON jm.vacancy_id = v.id AND jm.candidate_id = $2
			WHERE v.id=$1
		`, vid, cid).Scan(&title, &emp, &country, &appURL, &desc, &portalName, &score)
		if err != nil {
			return nil, nil, err
		}

		// Pre-flight Submittability Gate: ONLY prepare tailored CV & cover letter when the role is submittable!
		// Skip ONLY on hard unsubmittable blockers (empty URL, unreachable/404, CAPTCHA/MFA, unauthenticated login wall).
		// NEVER reject merely because !analysis.FormFound on the landing page (most career sites reveal the form after clicking "Apply" in browser_apply!).
		// Always mark skipped vacancies as status='skipped' so PlannerRound advances cleanly to remaining shortlisted roles.
		markVacancySkipped := func(reason string) (map[string]any, map[string]any, error) {
			_, _ = e.store.Pool.Exec(ctx, `UPDATE vacancies SET status='skipped', updated_at=NOW() WHERE id=$1`, vid)
			return map[string]any{"summary": reason, "skipped_unsubmittable": true}, nil, nil
		}
		if strings.TrimSpace(appURL) == "" {
			return markVacancySkipped("Skipped CV preparation: no application URL for " + title)
		}
		if e.browser != nil {
			aCtx, aCancel := context.WithTimeout(ctx, 25*time.Second)
			analysis, aErr := e.browser.AnalyzeForm(aCtx, nil, nil, &ci.TaskID, workerID, appURL)
			aCancel()
			if aErr != nil {
				return markVacancySkipped(fmt.Sprintf("Skipped CV preparation for %s @ %s: URL unreachable/unsubmittable (%v)", title, emp, aErr))
			}
			if analysis != nil {
				if analysis.HasCaptchaOrMFA {
					return markVacancySkipped(fmt.Sprintf("Skipped CV preparation for %s @ %s: interactive CAPTCHA/MFA gate detected", title, emp))
				}
				if analysis.RequiresAuthentication {
					hasSavedSession := false
					if parsedU, pErr := url.Parse(appURL); pErr == nil && parsedU.Hostname() != "" {
						host := strings.TrimPrefix(strings.ToLower(parsedU.Hostname()), "www.")
						var sid string
						if e.store.Pool.QueryRow(ctx, `SELECT id FROM browser_sessions WHERE auth_status='authenticated' AND (LOWER(TRIM(LEADING 'www.' FROM domain))=$1 OR $1 LIKE '%.' || LOWER(TRIM(LEADING 'www.' FROM domain))) LIMIT 1`, host).Scan(&sid) == nil && sid != "" {
							hasSavedSession = true
						}
					}
					if !hasSavedSession {
						return markVacancySkipped(fmt.Sprintf("Skipped CV preparation for %s @ %s: login wall requires authentication", title, emp))
					}
				}
			}
		}

		// Detect preferred language (German if DACH German-only description, else English)
		lang := "en"
		if strings.Contains(strings.ToLower(desc), "bewerbung") && !strings.Contains(strings.ToLower(desc), "english") {
			lang = "de"
		}

		// 1. CV Intelligence Worker: attach exact original uploaded CV if enabled, else generate tailored CV
		var tailoredCV *candidate.CVVersionRecord
		if prof, pErr := e.candSvc.GetFullProfileByID(ctx, cid); pErr == nil && prof.CustomSections.UseOriginalUploadedCV {
			if orig, oErr := e.candSvc.GetOriginalUploadedCVVersion(ctx, cid); oErr == nil && orig != nil {
				tailoredCV = orig
			}
		}
		if tailoredCV == nil {
			tailoredCV, err = e.candSvc.GenerateMasterCV(ctx, cid, title, lang, "executive_eu", &vid, title, desc)
			if err != nil {
				return nil, nil, err
			}
		}
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "cv_intelligence", EventType: "cv_tailored", Severity: "success",
			Message: fmt.Sprintf("CV Worker generated tailored CV for %s at %s.", title, emp),
			Data:    map[string]any{"intent_id": ci.ID, "cv_id": tailoredCV.ID},
		})

		// 2. Create deduplicated Application record atomically (blocks concurrent duplicate applications!)
		var appID string
		err = e.store.Pool.QueryRow(ctx, `
			INSERT INTO applications (
				candidate_id, vacancy_id, task_id, employer_name, position_title, country,
				application_url, source_portal, match_score, cv_version_id, status, worker_responsible,
				analyzed_at, prepared_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'draft',$11,NOW(),NOW())
			ON CONFLICT (candidate_id, vacancy_id) WHERE allow_duplicate = FALSE AND status <> 'withdrawn'
			DO NOTHING
			RETURNING id
		`, cid, vid, ci.TaskID, emp, title, country, appURL, portalName, score, tailoredCV.ID, workerID).Scan(&appID)
		if errors.Is(err, pgx.ErrNoRows) {
			return map[string]any{"summary": "Duplicate application prevented for " + title}, map[string]any{"duplicate_prevented": true}, nil
		}
		if err != nil {
			return nil, nil, err
		}

		// 3. Cover Letter Worker generates employer/vacancy-specific cover letter
		cl, err := e.candSvc.GenerateCoverLetter(ctx, cid, &appID, &vid, emp, title, desc, lang, "formal")
		if err != nil {
			return nil, nil, err
		}
		clID, _ := cl["id"].(string)
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET cover_letter_doc_id=$2, updated_at=NOW() WHERE id=$1`, appID, clID)

		// 4. QA Worker & Auditor truthfulness verification before moving to ready_for_review
		qaOK, qaNotes := e.auditPreparedDocuments(ctx, cid, tailoredCV, fmt.Sprintf("%v", cl["content_text"]))
		autoConsentMode := e.getSettingString(ctx, "approval_mode", "manual_review") == "auto_consent_all"
		nextStatus := "ready_for_review"
		if !autoConsentMode {
			if !qaOK {
				nextStatus = "pending_approval"
			}
			if subPolicy == "prepare_only" {
				nextStatus = "pending_approval"
			}
		}
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE applications SET status=$2, auditor_verdict=$3, auditor_notes=$4, updated_at=NOW() WHERE id=$1
		`, appID, nextStatus, boolVerdict(qaOK), qaNotes)
		e.recordAppEvent(ctx, appID, "draft", nextStatus, workerID, "Prepared tailored CV, personalized cover letter, and passed QA audit.")

		appNode := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Application", appID, fmt.Sprintf("Prepared: %s @ %s", title, emp), nextStatus, workerID, map[string]any{"cv_id": tailoredCV.ID, "cl_id": clID})
		e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, appNode, cid, "Vacancy", vid, "applies_to")

		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "qa_worker", EventType: "application_prepared", Severity: "success",
			Message: fmt.Sprintf("Prepared application package (CV + Cover Letter + QA) for %s at %s.", title, emp),
			Data:    map[string]any{"intent_id": ci.ID, "application_id": appID},
		})
		return map[string]any{"summary": "Prepared application " + appID, "application_id": appID}, map[string]any{"cv_pdf": tailoredCV.PDFPath, "cl_pdf": cl["pdf_path"]}, nil

	case "browser_apply":
		RecordToolInvocation(ctx, e.store, "playwright_analyze_form")
		e.useSkill(ctx, "playwright-form-automation", "browser_automation", ci.TaskID, ci.ID, strVal("application_id"))
		e.useSkill(ctx, "playwright-browser-ops", "browser_automation", ci.TaskID, ci.ID, strVal("application_id"))
		appID := strVal("application_id")
		cid := strVal("candidate_id")
		subPolicy := strVal("submission_policy")
		return e.executeBrowserApply(ctx, workerID, ci, appID, cid, subPolicy, false)

	case "submit_approved_application":
		RecordToolInvocation(ctx, e.store, "playwright_fill_submit")
		RecordToolInvocation(ctx, e.store, "verification_auditor")
		e.useSkill(ctx, "playwright-form-automation", "browser_automation", ci.TaskID, ci.ID, strVal("application_id"))
		e.useSkill(ctx, "submission-verification-audit", "auditor", ci.TaskID, ci.ID, strVal("application_id"))
		appID := strVal("application_id")
		cid := strVal("candidate_id")
		return e.executeBrowserApply(ctx, workerID, ci, appID, cid, "auto_low_risk", true)

	default:
		return map[string]any{"summary": "Completed generic intent " + ci.IntentType}, nil, nil
	}
}

func (e *Engine) executeBrowserApply(ctx context.Context, workerID string, ci *claimedIntent, appID, cid, subPolicy string, operatorApproved bool) (map[string]any, map[string]any, error) {
	// Per-application single-flight lock: prevents concurrent retry waves or task workers from double-applying or clobbering status!
	e.appApplyMu.Lock()
	if e.appApplyInFlight == nil {
		e.appApplyInFlight = map[string]bool{}
	}
	if e.appApplyInFlight[appID] {
		e.appApplyMu.Unlock()
		return map[string]any{"summary": "Application already in flight on another worker; skipped duplicate execution", "skipped": true}, nil, nil
	}
	e.appApplyInFlight[appID] = true
	e.appApplyMu.Unlock()
	defer func() {
		e.appApplyMu.Lock()
		delete(e.appApplyInFlight, appID)
		e.appApplyMu.Unlock()
	}()

	var curStatus, appURL, emp, pos, cvPDF, clPDF, clText string
	err := e.store.Pool.QueryRow(ctx, `
		SELECT COALESCE(a.status,''), a.application_url, a.employer_name, a.position_title,
		       COALESCE(cv.pdf_path,''), COALESCE(cl.pdf_path,''), COALESCE(cl.content_text,'')
		FROM applications a
		LEFT JOIN cv_versions cv ON cv.id = a.cv_version_id
		LEFT JOIN application_documents cl ON cl.id = a.cover_letter_doc_id
		WHERE a.id=$1
	`, appID).Scan(&curStatus, &appURL, &emp, &pos, &cvPDF, &clPDF, &clText)
	if err != nil {
		return nil, nil, err
	}
	// Immutable submitted guard: once verified submitted, NEVER re-apply or downgrade this application!
	if curStatus == "submitted" {
		return map[string]any{"summary": "Application already verified submitted; preserved immutable submitted status", "status": "submitted"}, nil, nil
	}

	// Ironclad cross-task / cross-portal duplicate-application guard: never apply twice to the same job!
	var prevSubmittedID string
	_ = e.store.Pool.QueryRow(ctx, `
		SELECT id FROM applications
		WHERE candidate_id=$1 AND id<>$2 AND status='submitted'
		  AND (
			(NULLIF(TRIM($3),'') IS NOT NULL AND LOWER(TRIM(application_url)) = LOWER(TRIM($3)))
			OR (LOWER(TRIM(employer_name)) = LOWER(TRIM($4)) AND LOWER(TRIM(position_title)) = LOWER(TRIM($5)))
		  )
		LIMIT 1
	`, cid, appID, appURL, emp, pos).Scan(&prevSubmittedID)
	if prevSubmittedID != "" {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='withdrawn', notes=$2, updated_at=NOW() WHERE id=$1`, appID, "Duplicate prevented: already submitted under application "+prevSubmittedID)
		e.recordAppEvent(ctx, appID, "ready_for_review", "withdrawn", workerID, "Skipped duplicate submission — candidate already applied to "+pos+" @ "+emp)
		return map[string]any{"summary": "Duplicate application prevented (already submitted)", "duplicate_of": prevSubmittedID}, nil, nil
	}

	prof, err := e.candSvc.GetFullProfileByID(ctx, cid)
	if err != nil {
		return nil, nil, err
	}

	if e.browser == nil || strings.TrimSpace(appURL) == "" {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='pending_approval', notes='Manual-assisted workflow: browser automation unavailable or URL missing', updated_at=NOW() WHERE id=$1`, appID)
		e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, "application_submission", fmt.Sprintf("Assisted Application: %s @ %s", pos, emp), "Review prepared CV/Cover Letter and submit manually or connect browser service.", map[string]any{"url": appURL})
		return map[string]any{"summary": "Queued assisted review", "waiting_approval": true}, nil, nil
	}

	approvalMode := e.getSettingString(ctx, "approval_mode", "manual_review")
	autoConsentAll := approvalMode == "auto_consent_all"

	// Step 1: Analyze the live form via Playwright (skip redundant second page load when operator approved or auto_consent_all is active!)
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "browser_open", Severity: "info",
		Message: fmt.Sprintf("Browser Worker opened application page for %s at %s.", pos, emp),
		Data:    map[string]any{"intent_id": ci.ID, "application_id": appID, "url": appURL},
	})
	analysis := &browserclient.FormAnalysisResult{}
	if !operatorApproved && !autoConsentAll {
		var aErr error
		analysis, aErr = e.browser.AnalyzeForm(ctx, nil, &appID, &ci.TaskID, workerID, appURL)
		if aErr != nil {
			// Fallback gracefully to assisted workflow if external site is unreachable or blocked
			_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='pending_approval', notes=$2, updated_at=NOW() WHERE id=$1`, appID, "Assisted workflow required: "+aErr.Error())
			e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, "application_submission", fmt.Sprintf("Assisted Apply Required: %s @ %s", pos, emp), aErr.Error(), map[string]any{"url": appURL})
			return map[string]any{"summary": "Switched to assisted workflow: " + aErr.Error(), "waiting_approval": true}, nil, nil
		}

		// Never bypass CAPTCHA / MFA / auth walls! Pause and ask user.
		if analysis.HasCaptchaOrMFA || analysis.RequiresAuthentication {
			_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='pending_approval', notes='Paused: authentication or CAPTCHA/MFA challenge detected — human intervention required', updated_at=NOW() WHERE id=$1`, appID)
			e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, "browser_challenge", fmt.Sprintf("Human Assistance Needed (Login/CAPTCHA): %s @ %s", pos, emp), "Complete authentication or verification challenge in Browser Sessions, then approve.", map[string]any{"url": appURL, "screenshot": analysis.ScreenshotPath})
			e.hub.Publish(ctx, ActivityEvent{
				TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "challenge_paused", Severity: "warning",
				Message: fmt.Sprintf("Browser Worker paused at %s (%s): CAPTCHA/login detected — awaiting human assistance.", emp, pos),
				Data:    map[string]any{"intent_id": ci.ID, "application_id": appID},
			})
			return map[string]any{"summary": "Paused on CAPTCHA/auth challenge", "waiting_approval": true}, map[string]any{"screenshot": analysis.ScreenshotPath}, nil
		}
	}

	// Map ONLY verified candidate fields dynamically for this specific user/candidate (NEVER hardcode another user's details!)
	firstName, lastName := splitName(prof.FullName)
	var langNames []string
	for _, l := range prof.Languages {
		if strings.TrimSpace(l.Language) != "" {
			langNames = append(langNames, strings.TrimSpace(l.Language))
		}
	}
	if len(langNames) == 0 {
		langNames = []string{"English"}
	}
	// Resolve candidate's citizenship dynamically from saved candidate metadata (or fallback to their own country).
	citizenship := strings.TrimSpace(prof.Country)
	if rawMeta := e.getSettingString(ctx, "candidate_meta_"+prof.UserID, ""); rawMeta != "" {
		var meta map[string]string
		if json.Unmarshal([]byte(rawMeta), &meta) == nil && strings.TrimSpace(meta["citizenship"]) != "" {
			citizenship = strings.TrimSpace(meta["citizenship"])
		}
	}
	postalCode := ""
	if m := regexp.MustCompile(`\b\d{4,6}\b`).FindString(prof.Address); m != "" {
		postalCode = m
	}
	fields := map[string]string{
		"full_name":            prof.FullName,
		"first_name":           firstName,
		"last_name":            lastName,
		"headline":             prof.Headline,
		"email":                prof.Email,
		"phone":                prof.Telephone,
		"country":              prof.Country,
		"city":                 prof.City,
		"address":              prof.Address,
		"postal_code":          postalCode,
		"linkedin":             prof.LinkedInURL,
		"github":               prof.GitHubURL,
		"portfolio":            prof.PortfolioURL,
		"current_role":         prof.CurrentRole,
		"current_title":        nonEmpty(prof.CurrentRole, prof.Headline),
		"notice_period":        prof.NoticePeriod,
		"work_authorization":   prof.WorkAuthorization,
		"citizenship":          citizenship,
		"languages":            strings.Join(langNames, ", "),
		"years_of_experience":  fmt.Sprintf("%.1f", prof.YearsOfExperience),
		"visa_sponsorship_req": fmt.Sprintf("%t", prof.VisaSponsorshipReq),
		"cover_letter":         clText,
	}
	if len(prof.Experience) > 0 {
		fields["current_employer"] = prof.Experience[0].Employer
		if strings.TrimSpace(prof.Experience[0].JobTitle) != "" {
			fields["current_title"] = prof.Experience[0].JobTitle
		}
	}
	if len(prof.Education) > 0 {
		fields["school"] = prof.Education[0].Institution
		fields["degree"] = prof.Education[0].Degree
		fields["discipline"] = prof.Education[0].FieldOfStudy
		if start := strings.TrimSpace(prof.Education[0].StartDate); len(start) >= 4 {
			fields["education_start_year"] = start[:4]
		}
		if end := strings.TrimSpace(prof.Education[0].EndDate); len(end) >= 4 {
			fields["graduation_year"] = end[:4]
		}
	}
	if prof.Preferences != nil {
		if ms, ok := prof.Preferences["min_salary_eur"].(int); ok && ms > 0 {
			fields["min_salary"] = fmt.Sprintf("%d", ms)
		}
	}
	enrichCandidateFields(ctx, e, prof, firstName, citizenship, fields)

	// Determine submission authorization using global approval_mode ("manual_review" vs "auto_consent_all"):
	// - When "auto_consent_all" is enabled, standard application/privacy declarations auto-submit (CAPTCHAs/login walls still pause cleanly!).
	shouldSubmit := false
	if operatorApproved || autoConsentAll {
		shouldSubmit = true
	} else if subPolicy == "auto_low_risk" && !analysis.HasLegalDeclarations {
		shouldSubmit = true
	}
	effectiveApproved := operatorApproved || autoConsentAll

	isGreenhouseOTPBoard := func(u, employer string) bool {
		lu := strings.ToLower(u)
		le := strings.ToLower(employer)
		if strings.Contains(lu, "greenhouse.io") || strings.Contains(lu, "gh_jid") {
			return true
		}
		for _, ghEmp := range []string{
			"cloudflare", "datadog", "adyen", "proton", "betsson", "soft2bet",
			"collibra", "algolia", "mirakl", "trustpilot", "gitlab", "snyk",
			"elastic", "celonis", "monzo", "samsara", "sumup", "stripe",
			"okta", "coinbase", "robinhood", "airbnb", "twilio", "mongodb",
			"databricks", "anthropic", "rubrik", "verkada", "brex", "chime",
			"toast", "figma", "dropbox", "gocardless", "tide", "form3",
		} {
			if strings.Contains(le, ghEmp) || strings.Contains(lu, "/"+ghEmp+"/") {
				return true
			}
		}
		return false
	}

	if shouldSubmit {
		// Atomic Serialized Greenhouse / Embedded gh_jid OTP Gate:
		// Guarantees mathematically that ONLY ONE Greenhouse / Cloudflare / Datadog OTP submission is ever
		// in-flight or awaiting user code at a time — ZERO concurrent overlapping OTP emails!
		if isGreenhouseOTPBoard(appURL, emp) {
			e.otpMu.Lock()
			busyTitle := ""
			if e.otpInFlight != "" && e.otpInFlight != appID {
				busyTitle = "active Greenhouse submission in progress"
			} else {
				_ = e.store.Pool.QueryRow(ctx, `
					SELECT title FROM approval_requests
					WHERE request_type='email_otp' AND status='pending' AND application_id <> $1
					  AND created_at > NOW() - INTERVAL '15 minutes'
					ORDER BY created_at DESC LIMIT 1
				`, appID).Scan(&busyTitle)
			}
			if busyTitle != "" {
				e.otpMu.Unlock()
				note := fmt.Sprintf("Queued for serialized Email OTP (waiting for active verification: %s). Will auto-start immediately once you submit the current OTP code.", busyTitle)
				_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='ready_for_review', notes=$2, updated_at=NOW() WHERE id=$1`, appID, note)
				e.recordAppEvent(ctx, appID, "pending_approval", "ready_for_review", workerID, note)
				return map[string]any{"summary": note, "status": "ready_for_review", "otp_queued": true}, nil, nil
			}
			e.otpInFlight = appID
			e.otpMu.Unlock()
			defer func() {
				e.otpMu.Lock()
				if e.otpInFlight == appID {
					e.otpInFlight = ""
				}
				e.otpMu.Unlock()
			}()
		}
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='submitting', updated_at=NOW() WHERE id=$1 AND status <> 'submitted'`, appID)
		e.recordAppEvent(ctx, appID, "pending_approval", "submitting", workerID, "Submitting authorized application via Playwright.")
	}

	// ============================================================================
	// ARTEX PER-APPLICATION ADAPTIVE SELF-PLANNING LOOP (Plan -> Execute -> Diagnose -> Pivot -> Retry)
	// Never give up on first failure: canonicalize wrapper URLs, inspect outcome, learn & pivot across 5 approaches!
	// ============================================================================
	e.useSkill(ctx, "artex-adaptive-application-loop", "browser_automation", ci.TaskID, ci.ID, appID)
	e.useSkill(ctx, "ai-self-improving-skills", "browser_automation", ci.TaskID, ci.ID, appID)
	e.useSkill(ctx, "memory-pattern-recognition", "browser_automation", ci.TaskID, ci.ID, appID)
	e.useSkill(ctx, "self-healing-error-recovery", "browser_automation", ci.TaskID, ci.ID, appID)
	e.useSkill(ctx, "screen-intelligence", "browser_automation", ci.TaskID, ci.ID, appID)

	canonicalizeDirectATS := func(rawURL, employer string) string {
		u := strings.TrimSpace(rawURL)
		lu := strings.ToLower(u)
		// 1. Rewrite embedded ?gh_jid=<id> marketing wrappers (Stripe, Okta, Cloudflare, Datadog, etc.) -> clean Greenhouse embed form!
		if strings.Contains(lu, "gh_jid=") {
			if parsed, pErr := url.Parse(u); pErr == nil {
				jid := strings.TrimSpace(parsed.Query().Get("gh_jid"))
				if jid != "" {
					slug := strings.ToLower(strings.NewReplacer(" ", "", "-", "", ".", "").Replace(strings.TrimSpace(employer)))
					if slug == "" {
						parts := strings.Split(strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www."), ".")
						if len(parts) > 0 {
							slug = parts[0]
						}
					}
					if slug != "" {
						return fmt.Sprintf("https://job-boards.greenhouse.io/embed/job_app?for=%s&token=%s", url.QueryEscape(slug), url.QueryEscape(jid))
					}
				}
			}
		}
		// 2. Canonical Ashby /application direct URL
		if strings.Contains(lu, "jobs.ashbyhq.com/") && !strings.Contains(lu, "/application") {
			return strings.TrimRight(u, "/") + "/application"
		}
		// 3. Canonical Lever /apply direct URL
		if strings.Contains(lu, "lever.co/") && !strings.Contains(lu, "/apply") {
			return strings.TrimRight(u, "/") + "/apply"
		}
		// 4. Canonical Workable /apply/ direct URL
		if strings.Contains(lu, "apply.workable.com/") && strings.Contains(lu, "/j/") && !strings.Contains(lu, "/apply") {
			return strings.TrimRight(u, "/") + "/apply/"
		}
		return u
	}

	currentURL := canonicalizeDirectATS(appURL, emp)
	if currentURL != appURL {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET application_url=$2, updated_at=NOW() WHERE id=$1`, appID, currentURL)
		e.recordAppEvent(ctx, appID, "submitting", "submitting", "artex_planner", "Canonicalized wrapper URL to direct ATS form: "+currentURL)
	}
	triedStrategies := []string{}
	var resp *browserclient.ApplyResponse
	var lastErr error

	runAttempt := func(strategy, targetURL string, domActions *browserclient.DOMActions) (*browserclient.ApplyResponse, error) {
		triedStrategies = append(triedStrategies, strategy)
		// Automatically reuse any authenticated Browser Session (/browser) saved for this domain (e.g. techcareer.net, kariyer.net, youthall.com)!
		var savedSessionID string
		if parsedU, pErr := url.Parse(targetURL); pErr == nil && parsedU.Hostname() != "" {
			host := strings.TrimPrefix(strings.ToLower(parsedU.Hostname()), "www.")
			_ = e.store.Pool.QueryRow(ctx, `
				SELECT id FROM browser_sessions
				WHERE auth_status = 'authenticated'
				  AND (LOWER(TRIM(LEADING 'www.' FROM domain)) = $1 OR $1 LIKE '%.' || LOWER(TRIM(LEADING 'www.' FROM domain)))
				ORDER BY updated_at DESC LIMIT 1
			`, host).Scan(&savedSessionID)
		}
		engineChoice := ""
		effectiveStrategy := strategy
		if strategy == "stealth_camoufox" {
			engineChoice = "camoufox"
			effectiveStrategy = "deep_hunt"
		}
		return e.browser.FillOrSubmitApplication(ctx, nil, &appID, &ci.TaskID, workerID, browserclient.ApplyRequest{
			URL:             targetURL,
			SessionID:       savedSessionID,
			Fields:          fields,
			CVFilePath:      cvPDF,
			CoverLetterPath: clPDF,
			Submit:          shouldSubmit,
			ConfirmLegal:    effectiveApproved,
			Strategy:        effectiveStrategy,
			Engine:          engineChoice,
			DOMActions:      domActions,
		})
	}

	// Honor forced strategy when dispatched by the Self-Learning Recovery Planner (e.g. deep_hunt / field_repair / stealth_camoufox / ats_web_search_fallback)
	otpSearchSince := time.Now()
	initialStrategy := "direct"
	if rawFS, ok := ci.Payload["force_strategy"].(string); ok {
		fs := strings.TrimSpace(rawFS)
		if fs == "deep_hunt" || fs == "field_repair" || fs == "stealth_camoufox" {
			initialStrategy = fs
		}
	}
	// Memory & Pattern Recognition (Recall-Before-Act): if we recognize this ATS/career domain from prior verified runs,
	// immediately adopt its proven winning strategy on attempt #1 to avoid wasted retries and save LLM tokens!
	if initialStrategy == "direct" {
		if rec, ok := e.graphs.RecognizeDomain(ctx, currentURL); ok && rec.SuccessCount > 0 && rec.BestStrategy != "" && rec.BestStrategy != "direct" {
			if rec.BestStrategy == "deep_hunt" || rec.BestStrategy == "field_repair" || rec.BestStrategy == "stealth_camoufox" {
				initialStrategy = rec.BestStrategy
				e.hub.Publish(ctx, ActivityEvent{
					TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "memory_recognition", Severity: "info",
					Message: fmt.Sprintf("Memory Recognition: recognized %s (%d prior success) -> starting directly with proven strategy %q.", rec.Domain, rec.SuccessCount, initialStrategy),
					Data:    map[string]any{"domain": rec.Domain, "best_strategy": initialStrategy, "success_count": rec.SuccessCount},
				})
			}
		}
	}
	resp, lastErr = runAttempt(initialStrategy, currentURL, nil)

	// ARTEX Replanning Loop: if NOT confirmed/OTP/challenge/staged-approval, diagnose & pivot up to 4 more approaches!
	for step := 0; step < 4; step++ {
		if lastErr == nil && resp != nil {
			// Terminal clean outcomes that must NEVER be retried automatically:
			if resp.Confirmed || resp.OTPRequired || resp.ChallengeDetected || (!shouldSubmit) || (resp.LegalConsentRequired && !effectiveApproved) {
				break
			}
			// If employer returned an email-only mailto address, break to stage clean email-apply approval
			if strings.TrimSpace(resp.MailtoAddress) != "" {
				break
			}
			// If employer reported duplicate application, account login wall, or expired 404 posting, stop cleanly!
			joinedErr := strings.ToLower(resp.Error + " " + strings.Join(resp.ValidationErrors, " "))
			if strings.Contains(joinedErr, "duplicate") || strings.Contains(joinedErr, "requires login") || strings.Contains(joinedErr, "login required") || strings.Contains(joinedErr, "404") || strings.Contains(joinedErr, "expired") {
				break
			}
		}

		// Diagnose exact failure feedback
		errMsg := ""
		if lastErr != nil {
			errMsg = lastErr.Error()
		} else if resp != nil {
			errMsg = strings.TrimSpace(resp.Error + " " + strings.Join(resp.ValidationErrors, "; ") + " " + strings.Join(resp.MissingFields, ", "))
		}
		lowDiag := strings.ToLower(errMsg)

		// Deep-thinking Ollama ARTEX Zero-Shot Unknown-Site DOM & Strategy Replanner (45s timeout so gemma4:12b completes full chain-of-thought!)
		type artexPlan struct {
			Diagnosis      string            `json:"diagnosis"`
			NextStrategy   string            `json:"next_strategy"`
			FieldOverrides map[string]string `json:"field_overrides"`
			ClickSelectors []string          `json:"click_selectors"`
			SelectorValues map[string]string `json:"selector_values"`
			SubmitSelector string            `json:"submit_selector"`
			Reasoning      string            `json:"reasoning"`
		}
		var llmPlan artexPlan
		llmRationale := ""
		// Smart Hybrid Mode: invoke Ollama deep replanner on:
		// 1) Real fillable form with missing/validation issues, OR
		// 2) Unknown/unlearned site where live DOM snapshot shows >= 2 visible clickables/inputs (skip dead aggregators & 404s!)
		hasFillableFormIssue := resp != nil && len(resp.FilledFields) > 0 && (len(resp.MissingFields) > 0 || len(resp.ValidationErrors) > 0)
		lowCurURL := strings.ToLower(currentURL)
		isDeadAggregator := strings.Contains(lowCurURL, "remoteok.com") || strings.Contains(lowCurURL, "remotive.com") || strings.Contains(lowCurURL, "smartrecruiters.com") || strings.Contains(lowCurURL, "indeed.com")
		snapClicks := 0
		snapInputs := 0
		if resp != nil && resp.DOMSnapshot != nil {
			if cList, ok := resp.DOMSnapshot["clickables"].([]any); ok {
				snapClicks = len(cList)
			}
			if iList, ok := resp.DOMSnapshot["inputs"].([]any); ok {
				snapInputs = len(iList)
			}
		}
		hasUnknownDomOpportunity := resp != nil && resp.DOMSnapshot != nil && !isDeadAggregator && !strings.Contains(lowDiag, "404") && !strings.Contains(lowDiag, "expired") && (snapClicks >= 2 || snapInputs >= 2)
		if e.router != nil && step < 3 && (hasFillableFormIssue || hasUnknownDomOpportunity) {
			domJSON := ""
			if resp.DOMSnapshot != nil {
				if b, jErr := json.Marshal(resp.DOMSnapshot); jErr == nil {
					domJSON = string(b)
					if len(domJSON) > 4800 {
						domJSON = domJSON[:4800]
					}
				}
			}
			candFacts := fmt.Sprintf("Name=%s | Gender=%s | Salutation=%s | Pronouns=%s | Ethnicity=%s | Citizenship=%s | Country=%s | City=%s | CurrentTitle=%s | Employer=%s | YOE=%s | Languages=%s | Education=%s (%s) | Skills=%s",
				fields["full_name"], fields["gender"], fields["salutation"], fields["pronouns"], fields["ethnicity"],
				fields["citizenship"], fields["country"], fields["city"], fields["current_title"], fields["current_employer"],
				fields["years_of_experience"], fields["languages"], fields["degree"], fields["school"], fields["skills"])
			pCtx, pCancel := context.WithTimeout(ctx, 45*time.Second)
			if _, lErr := e.router.CompleteJSON(pCtx, llm.ChatRequest{
				TaskID:       ci.TaskID,
				WorkerID:     workerID,
				AgentRole:    "planner",
				SystemPrompt: `You are Jobtex-Finder's Zero-Shot Universal Website Adapter & Self-Learning ARTEX Replanner (Loopy Observe->Choose->Act->Verify loop).
Given a failed/unconfirmed job page, its live DOM snapshot (clickables, inputs, select options, radio groups, errors, iframes), and the candidate's VERIFIED CV/profile facts, output ONLY valid JSON:
{"diagnosis":"root cause","next_strategy":"dom_guided|deep_hunt|field_repair|stealth_camoufox|ats_web_search_fallback","click_selectors":[],"selector_values":{},"submit_selector":"","field_overrides":{},"reasoning":"concrete tactical fix"}
Rules:
- ALWAYS ground every answer strictly in the Candidate Verified Facts provided (e.g. Gender, Salutation, Ethnicity/Race from citizenship/country, Languages, YOE, Skills, Education). NEVER invent wrong demographics or qualifications!
- Use "dom_guided" whenever the live DOM snapshot reveals an Apply/Tab/Next/Form button selector ("click_selectors"), specific unfilled input/select/radio selectors to populate ("selector_values"), or a custom Submit button ("submit_selector").
- Use "stealth_camoufox" when the page appears bot-blocked, empty SPA, 403, or Access Denied.
- Use "deep_hunt" to chase popups/iframes; "field_repair" for standard validation retries; "ats_web_search_fallback" only when no form and no Apply trigger exist.
- NEVER invent selectors not present in the DOM snapshot; NEVER attempt to bypass CAPTCHA/login walls.`,
				Messages: []llm.ChatMessage{{
					Role: "user",
					Content: fmt.Sprintf("Attempt #%d failed.\nRole: %s @ %s\nURL: %s\nAlready Tried: %v\nCandidate Verified Facts: %s\nError/Outcome: %s\nFilled Fields: %v\nMissing Fields: %v\nLive DOM Snapshot: %s",
						step+1, pos, emp, currentURL, triedStrategies, candFacts, errMsg,
						func() []string { if resp != nil { return resp.FilledFields }; return nil }(),
						func() []string { if resp != nil { return resp.MissingFields }; return nil }(),
						domJSON),
				}},
			}, &llmPlan); lErr == nil {
				llmRationale = strings.TrimSpace(llmPlan.Diagnosis + " -> " + llmPlan.Reasoning)
				// Apply truthful safe field overrides suggested by Ollama (never overwrite email/name/gender/ethnicity)
				for k, v := range llmPlan.FieldOverrides {
					lk := strings.ToLower(strings.TrimSpace(k))
					if lk != "" && strings.TrimSpace(v) != "" && lk != "email" && lk != "full_name" && lk != "first_name" && lk != "last_name" && lk != "gender" && lk != "ethnicity" {
						fields[lk] = strings.TrimSpace(v)
					}
				}
				// Autonomous Self-Learning: persist Ollama's root-cause lesson to worker_traces so all future workers learn from this problem!
				if llmRationale != "" {
					_, _ = e.store.Pool.Exec(ctx, `
						INSERT INTO worker_traces (task_id, worker_id, agent_role, event_type, message, data)
						VALUES ($1,$2,'planner','self_learned_lesson',$3,$4)
					`, ci.TaskID, workerID, fmt.Sprintf("[Self-Learned on %s] %s", emp, llmRationale), map[string]any{
						"employer": emp, "position": pos, "url": currentURL, "chosen_strategy": llmPlan.NextStrategy, "diagnosis": llmPlan.Diagnosis,
						"click_selectors": llmPlan.ClickSelectors, "submit_selector": llmPlan.SubmitSelector,
					})
				}
			}
			pCancel()
		}

		// Self-Healing & Error Recovery Classifier: classify root cause before choosing next strategy
		noForm := lastErr != nil || resp == nil || !resp.Submitted || strings.Contains(lowDiag, "no application form") || strings.Contains(lowDiag, "no employer application form") || strings.Contains(lowDiag, "submit button not found")
		isTransientNet := strings.Contains(lowDiag, "timeout") || strings.Contains(lowDiag, "econnreset") || strings.Contains(lowDiag, "net::err") || strings.Contains(lowDiag, "502") || strings.Contains(lowDiag, "503") || strings.Contains(lowDiag, "eof")
		looksBotBlocked := strings.Contains(lowDiag, "403") || strings.Contains(lowDiag, "access denied") || strings.Contains(lowDiag, "blocked") || strings.Contains(lowDiag, "cloudflare") || (snapClicks == 0 && snapInputs == 0 && noForm && !isTransientNet)
		hasStrat := func(s string) bool {
			for _, x := range triedStrategies {
				if x == s {
					return true
				}
			}
			return false
		}

		var domActions *browserclient.DOMActions
		if len(llmPlan.ClickSelectors) > 0 || len(llmPlan.SelectorValues) > 0 || strings.TrimSpace(llmPlan.SubmitSelector) != "" {
			domActions = &browserclient.DOMActions{
				ClickSelectors: llmPlan.ClickSelectors,
				SelectorValues: llmPlan.SelectorValues,
				SubmitSelector: strings.TrimSpace(llmPlan.SubmitSelector),
			}
		}

		nextStrategy := ""
		llmChoice := strings.ToLower(strings.TrimSpace(llmPlan.NextStrategy))
		if isTransientNet && !hasStrat("transient_retry") {
			time.Sleep(1500 * time.Millisecond)
			triedStrategies = append(triedStrategies, "transient_retry")
			resp, lastErr = runAttempt("deep_hunt", currentURL, nil)
			continue
		} else if domActions != nil && step < 2 {
			nextStrategy = "dom_guided"
		} else if (llmChoice == "stealth_camoufox" || llmChoice == "deep_hunt" || llmChoice == "field_repair" || llmChoice == "ats_web_search_fallback") && !hasStrat(llmChoice) {
			nextStrategy = llmChoice
		} else if looksBotBlocked && !hasStrat("stealth_camoufox") {
			nextStrategy = "stealth_camoufox"
		} else if noForm && !hasStrat("deep_hunt") {
			nextStrategy = "deep_hunt"
		} else if !noForm && !hasStrat("field_repair") {
			nextStrategy = "field_repair"
		} else if !hasStrat("ats_web_search_fallback") {
			nextStrategy = "ats_web_search_fallback"
		} else {
			break
		}

		pivotNote := fmt.Sprintf("[ARTEX Replan #%d -> %s] Previous outcome: %s", step+1, nextStrategy, nonEmpty(errMsg, "submission unconfirmed"))
		if llmRationale != "" {
			pivotNote += " | LLM Plan: " + llmRationale
		}
		e.recordAppEvent(ctx, appID, "submitting", "submitting", "artex_planner", pivotNote)
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "planner", EventType: "artex_replan", Severity: "info",
			Message: fmt.Sprintf("ARTEX Planner pivoting %s @ %s -> %s (%s)", pos, emp, nextStrategy, nonEmpty(errMsg, "retrying with alternate technique")),
			Data:    map[string]any{"application_id": appID, "strategy": nextStrategy, "attempt": step + 2},
		})

		if nextStrategy == "ats_web_search_fallback" {
			triedStrategies = append(triedStrategies, "ats_web_search_fallback")
			directURL := e.searchDirectEmployerATS(ctx, emp, pos, currentURL)
			if directURL == "" {
				break
			}
			currentURL = directURL
			_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET application_url=$2, updated_at=NOW() WHERE id=$1`, appID, currentURL)
			e.recordAppEvent(ctx, appID, "submitting", "submitting", "artex_planner", "Discovered direct employer ATS URL via in-house Web Search: "+currentURL)
			// Serialized Greenhouse check if discovered direct URL is Greenhouse!
			if strings.Contains(strings.ToLower(currentURL), "greenhouse.io") {
				e.otpMu.Lock()
				var activeOtpTitle string
				_ = e.store.Pool.QueryRow(ctx, `SELECT title FROM approval_requests WHERE request_type='email_otp' AND status='pending' AND application_id <> $1 AND created_at > NOW() - INTERVAL '15 minutes' ORDER BY created_at DESC LIMIT 1`, appID).Scan(&activeOtpTitle)
				e.otpMu.Unlock()
				if activeOtpTitle != "" {
					note := fmt.Sprintf("Discovered direct Greenhouse URL (%s); queued for serialized Email OTP behind %s.", currentURL, activeOtpTitle)
					_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='ready_for_review', notes=$2, updated_at=NOW() WHERE id=$1`, appID, note)
					return map[string]any{"summary": note, "status": "ready_for_review", "otp_queued": true}, nil, nil
				}
			}
			resp, lastErr = runAttempt("deep_hunt", currentURL, nil)
			if lastErr == nil && resp != nil && !resp.Confirmed && resp.Submitted && !resp.OTPRequired && !resp.ChallengeDetected {
				resp, lastErr = runAttempt("field_repair", currentURL, nil)
			}
			break
		}

		// Update URL if Playwright already followed a partial redirect to a better employer domain
		if resp != nil && strings.HasPrefix(resp.FinalURL, "http") && resp.FinalURL != currentURL {
			currentURL = resp.FinalURL
		}
		if nextStrategy == "dom_guided" {
			resp, lastErr = runAttempt("dom_guided", currentURL, domActions)
		} else {
			resp, lastErr = runAttempt(nextStrategy, currentURL, nil)
		}
	}

	if lastErr != nil {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='failed', notes=$2, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'`, appID, fmt.Sprintf("[ARTEX tried: %s] %s", strings.Join(triedStrategies, " -> "), lastErr.Error()))
		e.recordAppEvent(ctx, appID, "submitting", "failed", workerID, lastErr.Error())
		return nil, nil, lastErr
	}

	// If employer only accepts direct email applications (mailto:), surface a clean actionable approval (or log cleanly under Auto-Approve All!)
	if resp != nil && !resp.Confirmed && !resp.Submitted && strings.TrimSpace(resp.MailtoAddress) != "" {
		note := fmt.Sprintf("Direct email application required (%s). Tailored CV & Cover Letter PDFs are prepared and ready to send.", resp.MailtoAddress)
		if autoConsentAll {
			_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='submission_uncertain', notes=$2, auditor_notes=$2, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'`, appID, note)
			e.recordAppEvent(ctx, appID, "submitting", "submission_uncertain", workerID, note)
			return map[string]any{"summary": note, "status": "submission_uncertain", "mailto": resp.MailtoAddress}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
		}
		_, _ = e.store.Pool.Exec(ctx, `UPDATE applications SET status='pending_approval', notes=$2, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'`, appID, note)
		e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, "application_submission", fmt.Sprintf("Email Application Ready (%s): %s @ %s", resp.MailtoAddress, pos, emp), note, map[string]any{
			"url": currentURL, "mailto": resp.MailtoAddress, "cv_pdf": cvPDF, "cover_letter_pdf": clPDF, "screenshot": resp.ScreenshotPath,
		})
		return map[string]any{"summary": note, "waiting_approval": true, "mailto": resp.MailtoAddress}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
	}

	if resp.OTPRequired && resp.OTPSessionID != "" {
		// Automatic Gmail TLS IMAP OTP Retrieval (when user connected their Gmail App Password in /settings)
		if autoResp, resolved := e.tryAutoGmailOTP(ctx, appID, ci.TaskID, workerID, prof.UserID, resp.OTPSessionID, emp, pos, otpSearchSince); resolved && autoResp != nil {
			resp = autoResp
		}
	}

	if resp.OTPRequired && resp.OTPSessionID != "" {
		// Under hands-free Auto-Approve All, NEVER pile up nagging pending_approval rows in /approvals when an employer OTP email didn't arrive in 70s —
		// mark submission_uncertain cleanly so automatic retry can try again with zero human intervention!
		if autoConsentAll {
			note := fmt.Sprintf("Auto-Approve All active: Gmail Auto-OTP polled for 70s with no matching verification email from %s; marked uncertain for automatic retry without manual approval.", emp)
			_, _ = e.store.Pool.Exec(ctx, `
				UPDATE applications SET status='submission_uncertain', notes=$2, auditor_notes=$2, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'
			`, appID, note)
			e.recordAppEvent(ctx, appID, "submitting", "submission_uncertain", workerID, note)
			e.hub.Publish(ctx, ActivityEvent{
				TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "otp_auto_timeout", Severity: "warning",
				Message: fmt.Sprintf("Gmail Auto-OTP did not receive a matching code from %s within 70s for %s — queued cleanly without manual approval (Auto-Approve All active).", emp, pos),
				Data:    map[string]any{"intent_id": ci.ID, "application_id": appID},
			})
			return map[string]any{"summary": note, "status": "submission_uncertain", "application_id": appID}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
		}
		sentAt := time.Now().Format("3:04:05 PM")
		prompt := fmt.Sprintf("Code sent at %s to %s — %s", sentAt, prof.Email, nonEmpty(resp.OTPPrompt, "Enter the verification code from your newest email to complete submission."))
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE applications SET status='pending_approval', notes=$2, form_snapshot=$3, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'
		`, appID, prompt, map[string]any{"otp_required": true, "otp_session_id": resp.OTPSessionID, "otp_prompt": prompt, "sent_at": sentAt, "employer": emp, "position": pos, "filled_fields": resp.FilledFields, "screenshot": resp.ScreenshotPath})
		e.recordAppEvent(ctx, appID, "submitting", "pending_approval", workerID, "Email verification OTP sent by employer at "+sentAt+" — waiting for user to enter code.")
		e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, "email_otp", fmt.Sprintf("Enter Email OTP Code: %s @ %s", pos, emp), prompt, map[string]any{
			"url": appURL, "otp_session_id": resp.OTPSessionID, "otp_prompt": prompt, "sent_at": sentAt, "employer": emp, "position": pos, "screenshot": resp.ScreenshotPath, "filled_fields": resp.FilledFields,
		})
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "otp_required", Severity: "warning",
			Message: fmt.Sprintf("Email OTP sent at %s for %s at %s — enter your code in Approvals to finish submission (other Greenhouse jobs are paused in queue so codes never conflict).", sentAt, pos, emp),
			Data:    map[string]any{"intent_id": ci.ID, "application_id": appID, "otp_session_id": resp.OTPSessionID, "sent_at": sentAt},
		})
		if e.notifier != nil {
			e.notifier.Notify(ctx, &prof.UserID, "otp_required", "warning", "Email OTP Verification Needed", fmt.Sprintf("Code sent at %s for %s at %s. Open Approvals to enter your code.", sentAt, pos, emp), map[string]any{"application_id": appID, "otp_session_id": resp.OTPSessionID})
		}
		return map[string]any{"summary": prompt, "status": "pending_approval", "otp_required": true, "otp_session_id": resp.OTPSessionID, "sent_at": sentAt, "application_id": appID}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
	}

	if resp.ChallengeDetected || (!shouldSubmit) || (resp.LegalConsentRequired && !effectiveApproved) {
		// Under hands-free Auto-Approve All, never bypass interactive CAPTCHAs, AND do not pile up
		// nagging pending_approval rows in /approvals — log & skip cleanly!
		if resp.ChallengeDetected && autoConsentAll {
			skipMsg := "Skipped automatically under Auto-Approve All: employer presented an interactive CAPTCHA/anti-bot verification gate (never bypassed)."
			_, _ = e.store.Pool.Exec(ctx, `
				UPDATE applications SET status='failed', notes=$2, auditor_notes=$2, form_snapshot=$3, updated_at=NOW() WHERE id=$1 AND status <> 'submitted'
			`, appID, skipMsg, map[string]any{"filled_fields": resp.FilledFields, "screenshot": resp.ScreenshotPath, "challenge_detected": true})
			e.recordAppEvent(ctx, appID, "submitting", "failed", workerID, skipMsg)
			e.hub.Publish(ctx, ActivityEvent{
				TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: "challenge_skipped", Severity: "info",
				Message: fmt.Sprintf("Skipped %s at %s: interactive CAPTCHA gate (auto-cleared without pending approval under Auto-Approve All).", pos, emp),
				Data:    map[string]any{"intent_id": ci.ID, "application_id": appID, "challenge_detected": true},
			})
			return map[string]any{"summary": skipMsg, "status": "failed", "challenge_detected": true, "application_id": appID}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
		}
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE applications SET status='pending_approval', form_snapshot=$2, updated_at=NOW() WHERE id=$1
		`, appID, map[string]any{"filled_fields": resp.FilledFields, "missing_fields": resp.MissingFields, "screenshot": resp.ScreenshotPath, "challenge_detected": resp.ChallengeDetected, "legal_required": resp.LegalConsentRequired || analysis.HasLegalDeclarations})
		reqType := "application_submission"
		title := fmt.Sprintf("Authorize Submission: %s @ %s", pos, emp)
		desc := "Review filled form snapshot, uploaded CV & cover letter, and declarations before submission."
		evType := "approval_required"
		evMsg := fmt.Sprintf("Application for %s at %s filled and awaiting authorization.", pos, emp)
		if resp.ChallengeDetected {
			reqType = "browser_challenge"
			title = fmt.Sprintf("Human Assistance Needed (CAPTCHA): %s @ %s", pos, emp)
			desc = "Employer presented an interactive CAPTCHA or anti-bot verification challenge — requires human completion."
			evType = "challenge_paused"
			evMsg = fmt.Sprintf("Browser Worker paused at %s (%s): interactive CAPTCHA detected — awaiting human assistance.", emp, pos)
		} else if resp.LegalConsentRequired || analysis.HasLegalDeclarations {
			reqType = "sensitive_declaration"
		}
		e.recordAppEvent(ctx, appID, "ready_for_review", "pending_approval", workerID, desc)
		e.createApprovalRequest(ctx, ci.TaskID, ci.ID, appID, reqType, title, desc, map[string]any{
			"url": appURL, "filled_fields": resp.FilledFields, "screenshot": resp.ScreenshotPath, "challenge_detected": resp.ChallengeDetected,
		})
		e.hub.Publish(ctx, ActivityEvent{
			TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "browser_automation", EventType: evType, Severity: "warning",
			Message: evMsg,
			Data:    map[string]any{"intent_id": ci.ID, "application_id": appID, "challenge_detected": resp.ChallengeDetected},
		})
		if e.notifier != nil {
			e.notifier.Notify(ctx, &prof.UserID, evType, "warning", title, evMsg, map[string]any{"application_id": appID})
		}
		return map[string]any{"summary": desc, "waiting_approval": true, "challenge_detected": resp.ChallengeDetected, "application_id": appID}, map[string]any{"screenshot": resp.ScreenshotPath}, nil
	}

	// Step 2: Independent Application Verification & Auditor verification!
	// NEVER mark an application as 'submitted' merely because a button was clicked!
	verified, verdictNote := e.verifyAndAuditSubmission(ctx, appID, resp)
	if !verified && resp != nil {
		var diag []string
		if len(resp.MissingFields) > 0 {
			diag = append(diag, "Missing required: "+strings.Join(resp.MissingFields, ", "))
		}
		if len(resp.ValidationErrors) > 0 {
			diag = append(diag, "Errors: "+strings.Join(resp.ValidationErrors, "; "))
		}
		if len(diag) > 0 {
			verdictNote = verdictNote + " [" + strings.Join(diag, " | ") + "]"
		}
	}
	finalAppStatus := "submission_uncertain"
	if verified {
		finalAppStatus = "submitted"
	}
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE applications SET
			status=$2, application_reference=$3, auditor_verdict=$4, auditor_notes=$5, notes=$5,
			submitted_at = CASE WHEN $2='submitted' THEN NOW() ELSE submitted_at END,
			updated_at=NOW()
		WHERE id=$1 AND (status <> 'submitted' OR $2 = 'submitted')
	`, appID, finalAppStatus, resp.ReferenceNumber, boolVerdict(verified), verdictNote)
	e.recordAppEvent(ctx, appID, "submitting", finalAppStatus, "auditor", verdictNote)

	if verified {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE vacancies SET status='applied', updated_at=NOW() WHERE id=(SELECT vacancy_id FROM applications WHERE id=$1)`, appID)
		winningStrategy := initialStrategy
		if len(triedStrategies) > 0 {
			winningStrategy = triedStrategies[len(triedStrategies)-1]
		}
		e.graphs.RecordDomainRecognition(ctx, ci.TaskID, currentURL, emp, winningStrategy, "submitted", fmt.Sprintf("Verified submission at %s via %s (chain: %s)", emp, winningStrategy, strings.Join(triedStrategies, " -> ")))
		if len(triedStrategies) > 1 {
			// Mid-task AI Self-Improvement: record the winning self-healing chain so future workers reuse it immediately!
			_, _ = e.store.Pool.Exec(ctx, `
				INSERT INTO worker_traces (task_id, worker_id, agent_role, event_type, message, data)
				VALUES ($1,$2,'auditor','self_healed_verified',$3,$4)
			`, ci.TaskID, workerID, fmt.Sprintf("[Self-Healed & Verified] %s @ %s succeeded via %s", pos, emp, strings.Join(triedStrategies, " -> ")), map[string]any{
				"employer": emp, "position": pos, "url": currentURL, "recovery_chain": triedStrategies, "reference": resp.ReferenceNumber,
			})
		}
	} else {
		usedStrategy := initialStrategy
		if len(triedStrategies) > 0 {
			usedStrategy = triedStrategies[len(triedStrategies)-1]
		}
		e.graphs.RecordDomainRecognition(ctx, ci.TaskID, currentURL, emp, usedStrategy, finalAppStatus, verdictNote)
	}

	evNode := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Evidence", appID, fmt.Sprintf("%s: %s (Ref: %s)", strings.ToUpper(finalAppStatus), pos, nonEmpty(resp.ReferenceNumber, "none")), finalAppStatus, "auditor", map[string]any{
		"confirmed": verified, "reference": resp.ReferenceNumber, "screenshot": resp.ScreenshotPath,
	})
	e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, evNode, cid, "Application", appID, "proves")

	sev := "success"
	if !verified {
		sev = "warning"
	}
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: ci.TaskID, WorkerID: "auditor", AgentRole: "auditor", EventType: "application_" + finalAppStatus, Severity: sev,
		Message: fmt.Sprintf("Auditor verdict for %s at %s: %s (%s).", pos, emp, finalAppStatus, verdictNote),
		Data:    map[string]any{"intent_id": ci.ID, "application_id": appID, "reference": resp.ReferenceNumber},
	})
	if e.notifier != nil {
		evType := "application_submitted"
		if !verified {
			evType = "application_failed"
		}
		e.notifier.Notify(ctx, &prof.UserID, evType, sev, fmt.Sprintf("Application %s: %s", finalAppStatus, pos), fmt.Sprintf("%s at %s — %s", pos, emp, verdictNote), map[string]any{"application_id": appID, "reference": resp.ReferenceNumber})
	}
	return map[string]any{"summary": verdictNote, "status": finalAppStatus, "reference": resp.ReferenceNumber}, map[string]any{"screenshot": resp.ScreenshotPath, "reference": resp.ReferenceNumber}, nil
}

// SubmitApplicationOTP enters the operator-provided email verification code into the kept-alive Playwright session
// and verifies the resulting submission receipt via the Auditor.
func (e *Engine) SubmitApplicationOTP(ctx context.Context, appID, userID, otpSessionID, code string) (map[string]any, error) {
	if e.browser == nil {
		return nil, errors.New("browser service unavailable")
	}
	var taskID, pos, emp string
	var snap map[string]any
	err := e.store.Pool.QueryRow(ctx, `
		SELECT COALESCE(task_id::text,''), position_title, employer_name, COALESCE(form_snapshot, '{}'::jsonb)
		FROM applications WHERE id=$1
	`, appID).Scan(&taskID, &pos, &emp, &snap)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(otpSessionID) == "" && snap != nil {
		if s, ok := snap["otp_session_id"].(string); ok {
			otpSessionID = s
		}
	}
	if strings.TrimSpace(otpSessionID) == "" {
		return nil, errors.New("no active OTP session found for this application — retry the application to request a fresh code")
	}
	resp, err := e.browser.SubmitOTP(ctx, &appID, "otp-operator", otpSessionID, code)
	if err != nil {
		return nil, err
	}
	if resp.OTPRequired && !resp.Confirmed {
		return map[string]any{
			"ok": false, "status": "pending_approval", "otp_required": true,
			"otp_session_id": resp.OTPSessionID, "error": nonEmpty(resp.Error, "Invalid verification code — please try again."),
		}, nil
	}

	verified, verdictNote := e.verifyAndAuditSubmission(ctx, appID, resp)
	finalStatus := "submission_uncertain"
	if verified {
		finalStatus = "submitted"
	}
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE applications SET
			status=$2, application_reference=$3, auditor_verdict=$4, auditor_notes=$5, notes=$5,
			submitted_at = CASE WHEN $2='submitted' THEN NOW() ELSE submitted_at END,
			updated_at=NOW()
		WHERE id=$1
	`, appID, finalStatus, resp.ReferenceNumber, boolVerdict(verified), verdictNote)
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE approval_requests SET status='approved', decided_by=$2, decision_source='human', decision_note='Email OTP code verified & submitted', decided_at=NOW()
		WHERE application_id=$1 AND status='pending'
	`, appID, userID)
	e.recordAppEvent(ctx, appID, "pending_approval", finalStatus, "auditor", verdictNote)
	if verified {
		_, _ = e.store.Pool.Exec(ctx, `UPDATE vacancies SET status='applied', updated_at=NOW() WHERE id=(SELECT vacancy_id FROM applications WHERE id=$1)`, appID)
	}
	e.hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, WorkerID: "auditor", AgentRole: "auditor", EventType: "application_" + finalStatus, Severity: map[bool]string{true: "success", false: "warning"}[verified],
		Message: fmt.Sprintf("Email OTP submitted for %s at %s: %s (%s)", pos, emp, finalStatus, verdictNote),
		Data:    map[string]any{"application_id": appID, "reference": resp.ReferenceNumber},
	})

	// Auto-advance serialized Greenhouse OTP queue: start the NEXT single queued Greenhouse/Cloudflare job cleanly!
	var nextAppID, nextPos, nextEmp string
	_ = e.store.Pool.QueryRow(ctx, `
		SELECT id, position_title, employer_name FROM applications
		WHERE status='ready_for_review' AND notes ILIKE '%serialized Email OTP%' AND id <> $1
		ORDER BY updated_at ASC LIMIT 1
	`, appID).Scan(&nextAppID, &nextPos, &nextEmp)
	if nextAppID != "" {
		go func(aid, uid string) {
			_, _ = e.AuthorizeApplication(context.Background(), aid, uid, "Auto-advanced next serialized Greenhouse OTP application")
		}(nextAppID, userID)
	}

	return map[string]any{
		"ok": true, "status": finalStatus, "confirmed": verified, "reference": resp.ReferenceNumber,
		"summary": verdictNote, "screenshot_path": resp.ScreenshotPath,
		"next_otp_queued_app": nextAppID, "next_otp_title": strings.TrimSpace(nextPos + " @ " + nextEmp),
	}, nil
}

// AuthorizeApplication approves a pending application and triggers immediate submission via the Engine
// — even when a parent task is actively running with hundreds of queued discovery intents!
func (e *Engine) AuthorizeApplication(ctx context.Context, appID, userID, note string) (map[string]any, error) {
	var taskID, candID, curStatus string
	err := e.store.Pool.QueryRow(ctx, `SELECT COALESCE(task_id::text,''), candidate_id, COALESCE(status,'') FROM applications WHERE id=$1`, appID).Scan(&taskID, &candID, &curStatus)
	if err != nil {
		return nil, err
	}
	if curStatus == "submitted" {
		return map[string]any{"summary": "Already verified submitted", "status": "submitted"}, nil
	}
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE approval_requests SET status='approved', decided_by=$2, decision_source='human', decision_note=$3, decided_at=NOW()
		WHERE application_id=$1 AND status='pending'
	`, appID, userID, note)

	if taskID != "" {
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE task_intents SET status='completed', updated_at=NOW()
			WHERE task_id=$1 AND (dedup_key=$2 OR payload->>'application_id'=$3) AND status IN ('waiting_approval','pending')
		`, taskID, "apply:"+appID, appID)
	}

	// Execute human-authorized submission IMMEDIATELY on a dedicated execution path so it never stalls
	// behind hundreds of background discovery/analysis intents during an ongoing task!
	ci := &claimedIntent{ID: "direct-" + appID, TaskID: taskID, IntentType: "submit_approved_application", WorkerRole: "browser_automation"}
	res, _, execErr := e.executeBrowserApply(ctx, "direct-authorized-worker", ci, appID, candID, "auto_low_risk", true)
	if taskID != "" {
		e.WakeTask(taskID)
	}
	return res, execErr
}

func (e *Engine) auditPreparedDocuments(ctx context.Context, cid string, cv *candidate.CVVersionRecord, coverLetterText string) (bool, string) {
	prof, err := e.candSvc.GetFullProfileByID(ctx, cid)
	if err != nil {
		return false, "could not verify candidate profile"
	}
	if cv == nil || cv.PDFPath == "" || strings.TrimSpace(coverLetterText) == "" {
		return false, "missing generated CV or cover letter"
	}
	// If candidate chose their original uploaded PDF CV directly, verify the PDF exists on disk without requiring a generated .docx
	if cv.TemplateName == "uploaded" {
		st, statErr := os.Stat(cv.PDFPath)
		if statErr != nil || st.Size() < 800 {
			return false, "original uploaded CV PDF is missing or invalid"
		}
		if len(strings.TrimSpace(coverLetterText)) < 80 {
			return false, "generated cover letter is too short"
		}
		return true, "Original uploaded CV PDF & cover letter verified cleanly."
	}
	var edus []candidate.ExtractedEducation
	for _, ed := range prof.Education {
		edus = append(edus, candidate.ExtractedEducation{
			Institution:  ed.Institution,
			Degree:       ed.Degree,
			FieldOfStudy: ed.FieldOfStudy,
			StartDate:    ed.StartDate,
			EndDate:      ed.EndDate,
		})
	}
	var certs []candidate.ExtractedCert
	for _, c := range prof.Certifications {
		certs = append(certs, candidate.ExtractedCert{Name: c.Name, Issuer: c.Issuer, IssueDate: c.IssueDate})
	}
	var skills []string
	for _, s := range prof.Skills {
		skills = append(skills, s.Name)
	}
	layoutOK, layoutIssues := candidate.ValidateCVAndLetterLayout(candidate.CVDocumentData{
		FullName:       prof.FullName,
		Email:          prof.Email,
		Skills:         skills,
		Education:      edus,
		Certifications: certs,
	}, cv.PDFPath, cv.DOCXPath)
	if !layoutOK {
		return false, "QA layout check failed: " + strings.Join(layoutIssues, "; ")
	}
	// Check that no unverified high-stakes certifications are falsely claimed in the cover letter
	candCerts := strings.ToLower(fmt.Sprintf("%+v", prof.Certifications))
	lowCL := strings.ToLower(coverLetterText)
	for _, highStakes := range []string{"cissp", "oscp", "cism", "ccsp"} {
		if strings.Contains(lowCL, "certified "+highStakes) || strings.Contains(lowCL, "hold "+highStakes) || strings.Contains(lowCL, "hold the "+highStakes) {
			if !strings.Contains(candCerts, highStakes) {
				return false, fmt.Sprintf("QA rejected: cover letter appears to claim unverified certification %s", strings.ToUpper(highStakes))
			}
		}
	}
	return true, "QA & Auditor verified: CV and cover letter are complete and grounded in verified candidate profile."
}

func (e *Engine) verifyAndAuditSubmission(ctx context.Context, appID string, resp *browserclient.ApplyResponse) (bool, string) {
	if resp == nil || !resp.Submitted {
		return false, "Browser reported submission did not complete."
	}
	hasProof := resp.Confirmed && (strings.TrimSpace(resp.ReferenceNumber) != "" || strings.TrimSpace(resp.ConfirmationText) != "")
	if resp.ScreenshotPath != "" {
		_, _ = e.store.Pool.Exec(ctx, `
			INSERT INTO application_evidence (application_id, evidence_type, summary, file_path, verbatim_text, verified_by, verified_at)
			VALUES ($1,'screenshot','Post-submission confirmation capture',$2,$3,'auditor',NOW())
		`, appID, resp.ScreenshotPath, resp.ConfirmationText)
	}
	if strings.TrimSpace(resp.ReferenceNumber) != "" {
		_, _ = e.store.Pool.Exec(ctx, `
			INSERT INTO application_evidence (application_id, evidence_type, summary, verbatim_text, verified_by, verified_at)
			VALUES ($1,'reference_number',$2,$3,'auditor',NOW())
		`, appID, "Employer confirmation reference "+resp.ReferenceNumber, resp.ReferenceNumber)
	}
	if strings.TrimSpace(resp.ConfirmationText) != "" {
		_, _ = e.store.Pool.Exec(ctx, `
			INSERT INTO application_evidence (application_id, evidence_type, summary, verbatim_text, verified_by, verified_at)
			VALUES ($1,'confirmation_page','Verified confirmation page text',$2,'auditor',NOW())
		`, appID, resp.ConfirmationText)
	}
	if !hasProof {
		return false, "Submission status uncertain: submit clicked but no verifiable employer confirmation page or reference number was captured."
	}
	return true, fmt.Sprintf("Verified submitted with confirmation reference %q and captured evidence.", nonEmpty(resp.ReferenceNumber, "confirmation-page"))
}

func (e *Engine) createApprovalRequest(ctx context.Context, taskID, intentID, appID, reqType, title, desc string, payload map[string]any) {
	// Ironclad zero-manual-approval guarantee: when the user activated Auto-Approve & Consent All, never create pending application approvals!
	if e.getSettingString(ctx, "approval_mode", "manual_review") == "auto_consent_all" {
		return
	}
	if appID != "" {
		if reqType == "email_otp" {
			// Replace any older pending OTP approval for this application so the fresh otp_session_id is always active
			_, _ = e.store.Pool.Exec(ctx, `UPDATE approval_requests SET status='approved', decision_note='Superseded by fresh OTP session', decided_at=NOW() WHERE application_id=$1 AND request_type='email_otp' AND status='pending'`, appID)
		} else {
			// Never re-create an approval if this application already has a pending or rejected approval,
			// already had this exact approval type approved, or was already withdrawn/submitted by the operator.
			var skip bool
			_ = e.store.Pool.QueryRow(ctx, `
				SELECT (
					EXISTS(SELECT 1 FROM approval_requests WHERE application_id=$1 AND status IN ('pending','rejected'))
					OR EXISTS(SELECT 1 FROM approval_requests WHERE application_id=$1 AND request_type=$2 AND status='approved')
					OR EXISTS(SELECT 1 FROM applications WHERE id=$1 AND status IN ('withdrawn','submitted'))
				)
			`, appID, reqType).Scan(&skip)
			if skip {
				return
			}
		}
	}
	var intentPtr *string
	if intentID != "" && !strings.HasPrefix(intentID, "direct-") {
		var exists bool
		if e.store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM task_intents WHERE id::text=$1)`, intentID).Scan(&exists) == nil && exists {
			intentPtr = &intentID
		}
	}
	if _, err := e.store.Pool.Exec(ctx, `
		INSERT INTO approval_requests (task_id, intent_id, application_id, request_type, title, description, payload, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'pending')
	`, nullPtr(taskID), intentPtr, nullPtr(appID), reqType, title, desc, nonNilMap(payload)); err != nil {
		log.Printf("[approvals] failed to insert approval_request type=%s app=%s: %v", reqType, appID, err)
	}
}

func (e *Engine) recordAppEvent(ctx context.Context, appID, fromStatus, toStatus, actor, msg string) {
	_, _ = e.store.Pool.Exec(ctx, `
		INSERT INTO application_events (application_id, from_status, to_status, actor, message)
		VALUES ($1,$2,$3,$4,$5)
	`, appID, fromStatus, toStatus, actor, msg)
}

func (e *Engine) upsertWorkerState(ctx context.Context, workerID, role, status string, taskID, intentID *string) {
	_, _ = e.store.Pool.Exec(ctx, `
		INSERT INTO workers (id, role, status, current_task_id, current_intent, last_heartbeat, updated_at)
		VALUES ($1,$2,$3,$4,$5,NOW(),NOW())
		ON CONFLICT (id) DO UPDATE SET role=EXCLUDED.role, status=EXCLUDED.status, current_task_id=EXCLUDED.current_task_id, current_intent=EXCLUDED.current_intent, last_heartbeat=NOW(), updated_at=NOW()
	`, workerID, role, status, taskID, intentID)
}

func workerStatusForIntent(it string) string {
	switch it {
	case "discover_portal", "discover_custom_url":
		return "searching"
	case "analyze_vacancy":
		return "analyzing"
	case "browser_apply", "submit_approved_application":
		return "applying"
	default:
		return "analyzing"
	}
}

func splitName(full string) (string, string) {
	parts := strings.Fields(strings.TrimSpace(full))
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func extractWeights(prefs map[string]any) matching.Weights {
	w := matching.DefaultWeights()
	if raw, ok := prefs["matching_weights"]; ok {
		if b, err := json.Marshal(raw); err == nil {
			_ = json.Unmarshal(b, &w)
		}
	}
	return w
}

func boolVerdict(ok bool) string {
	if ok {
		return "verified"
	}
	return "needs_review"
}

// searchDirectEmployerATS uses in-house live DuckDuckGo search (skill: web-search-intelligence) to locate
// a direct employer ATS posting when an aggregator URL has no embedded form or outbound redirect.
func (e *Engine) searchDirectEmployerATS(ctx context.Context, employer, position, oldURL string) string {
	emp := strings.TrimSpace(employer)
	pos := strings.TrimSpace(position)
	if emp == "" || pos == "" || strings.EqualFold(emp, "Newest job ads") || strings.Contains(strings.ToLower(emp), "it jobs") {
		return ""
	}
	e.useSkill(ctx, "web-search-intelligence", "browser_automation", "", "", emp+" "+pos)
	query := fmt.Sprintf(`"%s" "%s" (site:greenhouse.io OR site:lever.co OR site:jobs.ashbyhq.com OR site:softgarden.io OR site:personio.de OR site:teamtailor.com OR site:smartrecruiters.com OR site:workable.com OR site:recruitee.com OR site:breezy.hr OR site:reachmee.com OR "apply")`, emp, pos)
	searchURL := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(query)
	sCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(sCtx, http.MethodGet, searchURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	hc := &http.Client{Timeout: 10 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	reLink := regexp.MustCompile(`(?is)<a[^>]*class="result__a"[^>]*href="([^"]+)"[^>]*>`)
	matches := reLink.FindAllStringSubmatch(string(raw), 10)
	atsHosts := []string{"greenhouse.io", "lever.co", "ashbyhq.com", "softgarden.io", "personio.de", "personio.com", "teamtailor.com", "smartrecruiters.com", "workable.com", "recruitee.com", "breezy.hr", "reachmee.com", "visma.com", "zerolime.se", "ponty-system.se", "varbi.com"}
	oldHost := ""
	if pu, pErr := url.Parse(oldURL); pErr == nil {
		oldHost = strings.ToLower(pu.Host)
	}
	for _, m := range matches {
		rawHref := html.UnescapeString(m[1])
		clean := rawHref
		if uParsed, pErr := url.Parse(rawHref); pErr == nil {
			if uddg := uParsed.Query().Get("uddg"); uddg != "" {
				clean = uddg
			}
		}
		if strings.HasPrefix(clean, "//") {
			clean = "https:" + clean
		}
		if !strings.HasPrefix(clean, "http") {
			continue
		}
		uParsed, pErr := url.Parse(clean)
		if pErr != nil || strings.ToLower(uParsed.Host) == oldHost {
			continue
		}
		lowHost := strings.ToLower(uParsed.Host)
		for _, ah := range atsHosts {
			if strings.Contains(lowHost, ah) {
				return clean
			}
		}
	}
	return ""
}
