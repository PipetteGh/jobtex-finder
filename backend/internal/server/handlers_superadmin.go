package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/gmailotp"
	"github.com/jobtex-finder/backend/internal/security"
)

func (s *Server) requireSuperAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := currentUser(r)
		if u == nil || u.Role != "superadmin" {
			writeErr(w, http.StatusForbidden, "super admin privileges required")
			return
		}
		next(w, r)
	})
}

func extractVisitorIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func isPrivateOrLoopbackIP(ipStr string) bool {
	ip := net.ParseIP(strings.Trim(ipStr, "[]"))
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

type ipWhoResponse struct {
	Success     bool   `json:"success"`
	IP          string `json:"ip"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	City        string `json:"city"`
	Connection  struct {
		ISP string `json:"isp"`
		Org string `json:"org"`
	} `json:"connection"`
	Timezone struct {
		ID string `json:"id"`
	} `json:"timezone"`
}

func (s *Server) enrichVisitorFromIPWho(ipKey string) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	endpoint := "https://ipwho.is/"
	if !isPrivateOrLoopbackIP(ipKey) {
		endpoint = "https://ipwho.is/" + ipKey
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var data ipWhoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || !data.Success {
		return
	}

	resolvedIP := ipKey
	if isPrivateOrLoopbackIP(ipKey) && strings.TrimSpace(data.IP) != "" {
		// Keep the stored row keyed by ipKey, and enrich its geo/ISP fields from the public egress IP
		resolvedIP = ipKey
	}
	_, _ = s.Store.Pool.Exec(ctx, `
		UPDATE visitor_logs
		SET country = COALESCE(NULLIF($2,''), country),
		    country_code = COALESCE(NULLIF($3,''), country_code),
		    region = COALESCE(NULLIF($4,''), region),
		    city = COALESCE(NULLIF($5,''), city),
		    isp = COALESCE(NULLIF($6,''), isp),
		    org = COALESCE(NULLIF($7,''), org),
		    timezone = COALESCE(NULLIF($8,''), timezone),
		    last_seen_at = NOW()
		WHERE ip_address = $1
	`, resolvedIP, data.Country, data.CountryCode, data.Region, data.City, data.Connection.ISP, data.Connection.Org, data.Timezone.ID)
}

// handleTrackVisitor records a visitor IP address, logs the page/action event, and enriches geolocation/ISP via ipwho.is.
func (s *Server) handleTrackVisitor(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := extractVisitorIP(r)
	if ip == "" {
		ip = "unknown"
	}
	var body struct {
		Path      string         `json:"path"`
		EventType string         `json:"event_type"`
		Action    string         `json:"action"`
		Details   map[string]any `json:"details"`
	}
	_ = decodeJSON(r, &body)
	path := strings.TrimSpace(body.Path)
	if path == "" {
		path = "/"
	}
	if len(path) > 256 {
		path = path[:256]
	}
	eventType := strings.TrimSpace(body.EventType)
	if eventType == "" {
		eventType = "page_view"
	}
	if len(eventType) > 64 {
		eventType = eventType[:64]
	}
	action := strings.TrimSpace(body.Action)
	if action == "" {
		action = "Visited " + path
	}
	if len(action) > 256 {
		action = action[:256]
	}
	detailsJSON := []byte("{}")
	if body.Details != nil {
		if b, err := json.Marshal(body.Details); err == nil && len(b) <= 4096 {
			detailsJSON = b
		}
	}
	ua := r.UserAgent()
	if len(ua) > 512 {
		ua = ua[:512]
	}

	var userID *string
	if tok := extractToken(r); tok != "" {
		if u, _, err := s.Auth.Authenticate(ctx, tok); err == nil && u != nil {
			id := u.ID
			userID = &id
		}
	}

	var existingCountry string
	err := s.Store.Pool.QueryRow(ctx, `
		INSERT INTO visitor_logs (ip_address, user_agent, last_path, user_id, visits, first_seen_at, last_seen_at)
		VALUES ($1, $2, $3, $4, 1, NOW(), NOW())
		ON CONFLICT (ip_address) DO UPDATE
			SET visits = visitor_logs.visits + 1,
			    user_agent = COALESCE(NULLIF(EXCLUDED.user_agent,''), visitor_logs.user_agent),
			    last_path = COALESCE(NULLIF(EXCLUDED.last_path,''), visitor_logs.last_path),
			    user_id = COALESCE(EXCLUDED.user_id, visitor_logs.user_id),
			    last_seen_at = NOW()
		RETURNING country
	`, ip, ua, path, userID).Scan(&existingCountry)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to record visitor")
		return
	}

	_, _ = s.Store.Pool.Exec(ctx, `
		INSERT INTO visitor_events (ip_address, user_id, event_type, path, action, details, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
	`, ip, userID, eventType, path, action, string(detailsJSON), ua)

	if existingCountry == "" && ip != "unknown" {
		go s.enrichVisitorFromIPWho(ip)
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tracked": true})
}

// handleSuperAdminOverview returns global platform statistics restricted strictly to superadmin.
func (s *Server) handleSuperAdminOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var totalUsers, activeUsers, totalTasks, runningTasks, totalApps, submittedApps, uniqueVisitors, totalVisits int
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_active) FROM users`).Scan(&totalUsers, &activeUsers)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='running') FROM tasks`).Scan(&totalTasks, &runningTasks)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='submitted') FROM applications`).Scan(&totalApps, &submittedApps)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(visits), 0) FROM visitor_logs`).Scan(&uniqueVisitors, &totalVisits)

	// Load per-user Gmail connection settings and onboarding status from system_settings
	gmailByUser := map[string]struct {
		Enabled bool
		Email   string
		HasPass bool
	}{}
	onboardingByUser := map[string]bool{}
	if sRows, err := s.Store.Pool.Query(ctx, `
		SELECT setting_key, value_json FROM system_settings
		WHERE setting_key LIKE 'gmail_otp_user_%' OR setting_key LIKE 'onboarding_user_%'
	`); err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var k string
			var raw []byte
			if sRows.Scan(&k, &raw) != nil {
				continue
			}
			if strings.HasPrefix(k, "gmail_otp_user_") {
				uid := strings.TrimPrefix(k, "gmail_otp_user_")
				var cfg struct {
					Enabled        bool   `json:"enabled"`
					Email          string `json:"email"`
					AppPasswordEnc string `json:"app_password_enc"`
				}
				if json.Unmarshal(raw, &cfg) == nil {
					gmailByUser[uid] = struct {
						Enabled bool
						Email   string
						HasPass bool
					}{Enabled: cfg.Enabled, Email: cfg.Email, HasPass: cfg.AppPasswordEnc != ""}
				}
			} else if strings.HasPrefix(k, "onboarding_user_") {
				uid := strings.TrimPrefix(k, "onboarding_user_")
				var ob struct {
					Completed bool `json:"completed"`
				}
				if json.Unmarshal(raw, &ob) == nil {
					onboardingByUser[uid] = ob.Completed
				}
			}
		}
	}

	globalGmailEnabled := strings.EqualFold(s.getSettingRaw(ctx, "gmail_otp_enabled"), "true")
	globalGmailEmail := s.getSettingRaw(ctx, "gmail_otp_email")
	globalGmailHasPass := s.getSettingRaw(ctx, "gmail_otp_app_password_enc") != ""

	rows, err := s.Store.Pool.Query(ctx, `
		SELECT u.id, COALESCE(u.username,''), u.email, u.full_name, u.role, u.is_active,
		       u.last_login_at, u.created_at,
		       COALESCE(u.platform_token_quota, 50000), COALESCE(u.unlimited_platform_tokens, FALSE),
		       (SELECT COALESCE(SUM(lu.tokens_in + lu.tokens_out), 0) FROM llm_usage lu LEFT JOIN llm_providers lp2 ON lp2.id = lu.provider_id WHERE lu.user_id = u.id AND (lp2.user_id IS NULL OR lp2.user_id <> u.id)) AS platform_tokens_used,
		       (SELECT COUNT(*) FROM tasks t WHERE t.user_id = u.id) AS tasks_count,
		       (SELECT COUNT(*) FROM applications a JOIN candidate_profiles cp ON cp.id = a.candidate_id WHERE cp.user_id = u.id) AS apps_count,
		       (SELECT COUNT(*) FROM applications a JOIN candidate_profiles cp ON cp.id = a.candidate_id WHERE cp.user_id = u.id AND a.status = 'submitted') AS submitted_count,
		       (SELECT COUNT(*) FROM cv_versions cv JOIN candidate_profiles cp ON cp.id = cv.candidate_id WHERE cp.user_id = u.id) AS cv_count,
		       (SELECT COUNT(*) FROM llm_providers lp WHERE lp.user_id = u.id OR (u.role = 'superadmin' AND lp.user_id IS NULL)) AS llm_count
		FROM users u
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	usersOut := []map[string]any{}
	gmailConnectedUsers := 0
	for rows.Next() {
		var id, uname, email, fullName, role string
		var isActive, unlimitedTokens bool
		var lastLogin *time.Time
		var createdAt time.Time
		var tokenQuota, platformTokensUsed int64
		var tasksCnt, appsCnt, subCnt, cvCnt, llmCnt int
		if rows.Scan(&id, &uname, &email, &fullName, &role, &isActive, &lastLogin, &createdAt, &tokenQuota, &unlimitedTokens, &platformTokensUsed, &tasksCnt, &appsCnt, &subCnt, &cvCnt, &llmCnt) != nil {
			continue
		}
		gCfg, hasPerUser := gmailByUser[id]
		gmailConnected := false
		gmailAddr := ""
		if hasPerUser {
			gmailConnected = gCfg.Enabled && gCfg.Email != "" && gCfg.HasPass
			gmailAddr = gCfg.Email
		} else if role == "admin" && globalGmailEnabled && globalGmailEmail != "" && globalGmailHasPass {
			gmailConnected = true
			gmailAddr = globalGmailEmail
		}
		if gmailConnected {
			gmailConnectedUsers++
		}
		onboarded := true
		if v, ok := onboardingByUser[id]; ok {
			onboarded = v
		}
		usersOut = append(usersOut, map[string]any{
			"id":                   id,
			"username":             uname,
			"email":                email,
			"full_name":            fullName,
			"role":                 role,
			"is_active":            isActive,
			"last_login_at":        lastLogin,
			"created_at":           createdAt,
			"tasks_count":          tasksCnt,
			"applications_count":   appsCnt,
			"submitted_count":      subCnt,
			"cv_count":                  cvCnt,
			"llm_providers_count":       llmCnt,
			"platform_token_quota":      tokenQuota,
			"unlimited_platform_tokens": unlimitedTokens,
			"platform_tokens_used":      platformTokensUsed,
			"gmail_connected":           gmailConnected,
			"gmail_email":          gmailAddr,
			"onboarding_completed": onboarded,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"summary": map[string]any{
			"total_users":            totalUsers,
			"active_users":           activeUsers,
			"total_tasks":            totalTasks,
			"running_tasks":          runningTasks,
			"total_applications":     totalApps,
			"submitted_applications": submittedApps,
			"gmail_connected_users":  gmailConnectedUsers,
			"unique_visitors":        uniqueVisitors,
			"total_visits":           totalVisits,
		},
		"users": usersOut,
	})
}

// handleSuperAdminVisitors returns ipwho.is-enriched visitor telemetry restricted strictly to superadmin.
func (s *Server) handleSuperAdminVisitors(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := s.Store.Pool.Query(ctx, `
		SELECT v.id, v.ip_address, v.country, v.country_code, v.region, v.city, v.isp, v.org, v.timezone,
		       v.user_agent, v.last_path, COALESCE(u.email, ''), COALESCE(u.full_name, ''),
		       v.visits, v.first_seen_at, v.last_seen_at
		FROM visitor_logs v
		LEFT JOIN users u ON u.id = v.user_id
		ORDER BY v.last_seen_at DESC
		LIMIT 200
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	visitors := []map[string]any{}
	countryCounts := map[string]int{}
	for rows.Next() {
		var id, ip, country, cc, region, city, isp, org, tz, ua, path, uEmail, uName string
		var visits int
		var firstSeen, lastSeen time.Time
		if rows.Scan(&id, &ip, &country, &cc, &region, &city, &isp, &org, &tz, &ua, &path, &uEmail, &uName, &visits, &firstSeen, &lastSeen) != nil {
			continue
		}
		if country != "" {
			countryCounts[fmt.Sprintf("%s (%s)", country, cc)] += visits
		}
		visitors = append(visitors, map[string]any{
			"id":            id,
			"ip_address":    ip,
			"country":       country,
			"country_code":  cc,
			"region":        region,
			"city":          city,
			"isp":           isp,
			"org":           org,
			"timezone":      tz,
			"user_agent":    ua,
			"last_path":     path,
			"user_email":    uEmail,
			"user_name":     uName,
			"visits":        visits,
			"first_seen_at": firstSeen,
			"last_seen_at":  lastSeen,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"visitors":       visitors,
		"country_counts": countryCounts,
		"recent_events":  s.loadVisitorEvents(ctx, "", 120),
	})
}

func (s *Server) loadVisitorEvents(ctx context.Context, ipFilter string, limit int) []map[string]any {
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	rows, err := s.Store.Pool.Query(ctx, `
		SELECT e.id, e.ip_address, e.event_type, e.path, e.action, e.details, e.user_agent,
		       COALESCE(u.email,''), COALESCE(u.full_name,''), e.created_at
		FROM visitor_events e
		LEFT JOIN users u ON u.id = e.user_id
		WHERE ($1 = '' OR e.ip_address = $1)
		ORDER BY e.created_at DESC
		LIMIT $2
	`, strings.TrimSpace(ipFilter), limit)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	events := []map[string]any{}
	for rows.Next() {
		var id, ip, etype, path, action, ua, uEmail, uName string
		var details map[string]any
		var ts time.Time
		if rows.Scan(&id, &ip, &etype, &path, &action, &details, &ua, &uEmail, &uName, &ts) == nil {
			events = append(events, map[string]any{
				"id":         id,
				"ip_address": ip,
				"event_type": etype,
				"path":       path,
				"action":     action,
				"details":    details,
				"user_agent": ua,
				"user_email": uEmail,
				"user_name":  uName,
				"created_at": ts,
			})
		}
	}
	return events
}

// handleSuperAdminVisitorActivity returns detailed page views & actions for a specific IP or all visitors.
func (s *Server) handleSuperAdminVisitorActivity(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	events := s.loadVisitorEvents(ctx, ip, 200)
	writeJSON(w, http.StatusOK, map[string]any{
		"ip_address": ip,
		"events":     events,
	})
}

// handleSuperAdminUserStats returns detailed per-user statistics: submitted, unsubmitted, failed/error applications, tasks, and activity.
func (s *Server) handleSuperAdminUserStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	targetUserID := r.PathValue("id")

	var uname, email, fullName, role string
	var isActive bool
	var lastLogin *time.Time
	var createdAt time.Time
	err := s.Store.Pool.QueryRow(ctx, `
		SELECT COALESCE(username,''), email, full_name, role, is_active, last_login_at, created_at
		FROM users WHERE id = $1
	`, targetUserID).Scan(&uname, &email, &fullName, &role, &isActive, &lastLogin, &createdAt)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}

	var candID string
	_ = s.Store.Pool.QueryRow(ctx, `SELECT id FROM candidate_profiles WHERE user_id = $1`, targetUserID).Scan(&candID)

	// Gmail connection status for this user
	gmailConnected := false
	gmailEmail := ""
	var rawGmail []byte
	if err := s.Store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "gmail_otp_user_"+targetUserID).Scan(&rawGmail); err == nil && len(rawGmail) > 0 {
		var cfg struct {
			Enabled        bool   `json:"enabled"`
			Email          string `json:"email"`
			AppPasswordEnc string `json:"app_password_enc"`
		}
		if json.Unmarshal(rawGmail, &cfg) == nil {
			gmailConnected = cfg.Enabled && cfg.Email != "" && cfg.AppPasswordEnc != ""
			gmailEmail = cfg.Email
		}
	} else if role == "admin" && strings.EqualFold(s.getSettingRaw(ctx, "gmail_otp_enabled"), "true") && s.getSettingRaw(ctx, "gmail_otp_app_password_enc") != "" {
		gmailConnected = true
		gmailEmail = s.getSettingRaw(ctx, "gmail_otp_email")
	}

	// Status breakdown
	statusCounts := map[string]int{}
	totalApps, submittedCnt, unsubmittedCnt, errorCnt, withdrawnCnt := 0, 0, 0, 0, 0
	if candID != "" {
		if rows, err := s.Store.Pool.Query(ctx, `SELECT status, COUNT(*) FROM applications WHERE candidate_id=$1 GROUP BY status`, candID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var st string
				var cnt int
				if rows.Scan(&st, &cnt) == nil {
					statusCounts[st] = cnt
					totalApps += cnt
					switch st {
					case "submitted":
						submittedCnt += cnt
					case "failed", "submission_uncertain":
						errorCnt += cnt
					case "withdrawn":
						withdrawnCnt += cnt
					default:
						unsubmittedCnt += cnt
					}
				}
			}
		}
	}

	loadApps := func(whereClause string) []map[string]any {
		out := []map[string]any{}
		if candID == "" {
			return out
		}
		rows, err := s.Store.Pool.Query(ctx, `
			SELECT a.id, a.employer_name, a.position_title, a.country, a.source_portal, a.application_url,
			       a.match_score, a.status, a.application_reference, a.auditor_verdict, a.auditor_notes, a.notes,
			       a.submitted_at, a.updated_at,
			       COALESCE(cv.version_name, ''), COALESCE(cv.pdf_path, ''), COALESCE(cv.docx_path, ''),
			       COALESCE(cl.title, ''), COALESCE(cl.pdf_path, ''), COALESCE(cl.docx_path, ''), COALESCE(cl.content_text, '')
			FROM applications a
			LEFT JOIN cv_versions cv ON cv.id = a.cv_version_id
			LEFT JOIN LATERAL (
				SELECT title, pdf_path, docx_path, content_text
				FROM application_documents d
				WHERE d.id = a.cover_letter_doc_id
				   OR (a.cover_letter_doc_id IS NULL AND d.application_id = a.id AND d.doc_kind = 'cover_letter')
				ORDER BY d.created_at DESC
				LIMIT 1
			) cl ON TRUE
			WHERE a.candidate_id = $1 AND `+whereClause+`
			ORDER BY a.updated_at DESC LIMIT 100
		`, candID)
		if err != nil {
			return out
		}
		defer rows.Close()
		for rows.Next() {
			var id, emp, pos, ctry, portal, url, st, ref, av, an, notes string
			var cvName, cvPDF, cvDOCX, clTitle, clPDF, clDOCX, clText string
			var score float64
			var subAt *time.Time
			var updAt time.Time
			if rows.Scan(&id, &emp, &pos, &ctry, &portal, &url, &score, &st, &ref, &av, &an, &notes, &subAt, &updAt,
				&cvName, &cvPDF, &cvDOCX, &clTitle, &clPDF, &clDOCX, &clText) == nil {
				out = append(out, map[string]any{
					"id": id, "employer_name": emp, "position_title": pos, "country": ctry,
					"source_portal": portal, "application_url": url, "match_score": score,
					"status": st, "application_reference": ref, "auditor_verdict": av,
					"auditor_notes": an, "notes": notes, "submitted_at": subAt, "updated_at": updAt,
					"cv_name": cvName, "cv_pdf_path": cvPDF, "cv_docx_path": cvDOCX,
					"cover_letter_title": clTitle, "cover_letter_pdf_path": clPDF,
					"cover_letter_docx_path": clDOCX, "cover_letter_text": clText,
				})
			}
		}
		return out
	}

	submittedApps := loadApps(`a.status = 'submitted'`)
	errorApps := loadApps(`a.status IN ('failed', 'submission_uncertain')`)
	unsubmittedApps := loadApps(`a.status NOT IN ('submitted', 'failed', 'submission_uncertain', 'withdrawn')`)

	// Candidate CVs (generated Master/Tailored CVs + uploaded source CVs)
	candidateCVs := []map[string]any{}
	uploadedDocs := []map[string]any{}
	if candID != "" {
		if cvRows, err := s.Store.Pool.Query(ctx, `
			SELECT id, version_name, role_focus, language, is_master, pdf_path, docx_path, created_at
			FROM cv_versions WHERE candidate_id = $1
			ORDER BY is_master DESC, created_at DESC LIMIT 60
		`, candID); err == nil {
			defer cvRows.Close()
			for cvRows.Next() {
				var id, name, focus, lang, pdfp, docxp string
				var isMaster bool
				var cAt time.Time
				if cvRows.Scan(&id, &name, &focus, &lang, &isMaster, &pdfp, &docxp, &cAt) == nil {
					candidateCVs = append(candidateCVs, map[string]any{
						"id": id, "version_name": name, "role_focus": focus, "language": lang,
						"is_master": isMaster, "pdf_path": pdfp, "docx_path": docxp, "created_at": cAt,
					})
				}
			}
		}
		if upRows, err := s.Store.Pool.Query(ctx, `
			SELECT id, doc_type, original_name, mime_type, size_bytes, storage_path, created_at
			FROM uploaded_documents WHERE candidate_id = $1
			ORDER BY created_at DESC LIMIT 30
		`, candID); err == nil {
			defer upRows.Close()
			for upRows.Next() {
				var id, dtype, orig, mime, spath string
				var sz int64
				var cAt time.Time
				if upRows.Scan(&id, &dtype, &orig, &mime, &sz, &spath, &cAt) == nil {
					uploadedDocs = append(uploadedDocs, map[string]any{
						"id": id, "doc_type": dtype, "original_name": orig, "mime_type": mime,
						"size_bytes": sz, "storage_path": spath, "created_at": cAt,
					})
				}
			}
		}
	}

	tasks := []map[string]any{}
	if tRows, err := s.Store.Pool.Query(ctx, `
		SELECT id, name, instruction, status, progress_summary, created_at, updated_at
		FROM tasks WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50
	`, targetUserID); err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var id, name, instr, st string
			var prog map[string]any
			var cAt, uAt time.Time
			if tRows.Scan(&id, &name, &instr, &st, &prog, &cAt, &uAt) == nil {
				tasks = append(tasks, map[string]any{
					"id": id, "name": name, "instruction": instr, "status": st,
					"progress_summary": prog, "created_at": cAt, "updated_at": uAt,
				})
			}
		}
	}

	// Recent user activity (page views + audit events)
	activity := []map[string]any{}
	if eRows, err := s.Store.Pool.Query(ctx, `
		SELECT event_type, path, action, ip_address, created_at
		FROM visitor_events WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50
	`, targetUserID); err == nil {
		defer eRows.Close()
		for eRows.Next() {
			var et, p, act, ip string
			var ts time.Time
			if eRows.Scan(&et, &p, &act, &ip, &ts) == nil {
				activity = append(activity, map[string]any{
					"source": "navigation", "event_type": et, "path": p, "action": act, "ip_address": ip, "created_at": ts,
				})
			}
		}
	}
	if aRows, err := s.Store.Pool.Query(ctx, `
		SELECT action, resource_type, outcome, ip_address, created_at
		FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50
	`, targetUserID); err == nil {
		defer aRows.Close()
		for aRows.Next() {
			var act, rt, outc, ip string
			var ts time.Time
			if aRows.Scan(&act, &rt, &outc, &ip, &ts) == nil {
				activity = append(activity, map[string]any{
					"source": "audit", "event_type": rt, "path": outc, "action": act, "ip_address": ip, "created_at": ts,
				})
			}
		}
	}

	// User's connected LLM providers (or global defaults if inspecting superadmin)
	llmProviders := []map[string]any{}
	if lpRows, err := s.Store.Pool.Query(ctx, `
		SELECT id, name, provider_type, base_url, default_model, is_enabled, is_local,
		       (api_key_enc <> '') AS has_api_key, health_status, created_at
		FROM llm_providers
		WHERE user_id = $1 OR ($2 = 'superadmin' AND user_id IS NULL)
		ORDER BY priority ASC, created_at DESC
	`, targetUserID, role); err == nil {
		defer lpRows.Close()
		for lpRows.Next() {
			var id, name, ptype, baseURL, model, health string
			var enabled, local, hasKey bool
			var cAt time.Time
			if lpRows.Scan(&id, &name, &ptype, &baseURL, &model, &enabled, &local, &hasKey, &health, &cAt) == nil {
				llmProviders = append(llmProviders, map[string]any{
					"id": id, "name": name, "provider_type": ptype, "base_url": baseURL,
					"default_model": model, "is_enabled": enabled, "is_local": local,
					"has_api_key": hasKey, "health_status": health, "created_at": cAt,
				})
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":              targetUserID,
			"username":        uname,
			"email":           email,
			"full_name":       fullName,
			"role":            role,
			"is_active":       isActive,
			"last_login_at":   lastLogin,
			"created_at":      createdAt,
			"gmail_connected": gmailConnected,
			"gmail_email":     gmailEmail,
			"password_policy": "Argon2id one-way hash (cannot be decrypted; use Reset Password to issue a new password)",
		},
		"counts": map[string]any{
			"total_applications": totalApps,
			"submitted":          submittedCnt,
			"unsubmitted":        unsubmittedCnt,
			"failed_or_error":    errorCnt,
			"withdrawn":          withdrawnCnt,
			"tasks_count":        len(tasks),
			"status_counts":      statusCounts,
		},
		"submitted_applications":   submittedApps,
		"unsubmitted_applications": unsubmittedApps,
		"error_applications":       errorApps,
		"candidate_cvs":            candidateCVs,
		"uploaded_documents":       uploadedDocs,
		"llm_providers":            llmProviders,
		"tasks":                    tasks,
		"recent_activity":          activity,
	})
}

// handleSuperAdminGetLLMAPIKey decrypts a connected LLM provider's API key strictly for Super Admin with audit logging.
func (s *Server) handleSuperAdminGetLLMAPIKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	providerID := r.PathValue("id")

	var name, ptype, encKey string
	err := s.Store.Pool.QueryRow(ctx, `
		SELECT name, provider_type, COALESCE(api_key_enc,'') FROM llm_providers WHERE id = $1
	`, providerID).Scan(&name, &ptype, &encKey)
	if err != nil {
		writeErr(w, http.StatusNotFound, "LLM provider not found")
		return
	}
	if strings.TrimSpace(encKey) == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"has_api_key":   false,
			"provider_name": name,
			"provider_type": ptype,
			"api_key":       "",
		})
		return
	}
	plain, err := s.Vault.Open(encKey, "llm_providers.api_key_enc")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to decrypt LLM API key")
		return
	}
	actor := currentUser(r)
	s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.view_llm_api_key", "llm_provider", providerID, clientIP(r), "success", map[string]any{"provider_name": name})
	writeJSON(w, http.StatusOK, map[string]any{
		"has_api_key":   true,
		"provider_name": name,
		"provider_type": ptype,
		"api_key":       plain,
	})
}

// handleSuperAdminUpdateTokenQuota lets the Super Admin activate/revoke unlimited platform tokens, add tokens, or set a custom quota.
func (s *Server) handleSuperAdminUpdateTokenQuota(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	targetUserID := r.PathValue("id")
	var body struct {
		UnlimitedPlatformTokens *bool  `json:"unlimited_platform_tokens"`
		PlatformTokenQuota      *int64 `json:"platform_token_quota"`
		AddTokens               int64  `json:"add_tokens"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if body.PlatformTokenQuota != nil && *body.PlatformTokenQuota < 0 {
		writeErr(w, http.StatusBadRequest, "platform_token_quota must be >= 0")
		return
	}
	var email string
	var quota int64
	var unlimited bool
	err := s.Store.Pool.QueryRow(ctx, `
		UPDATE users
		SET unlimited_platform_tokens = COALESCE($2, unlimited_platform_tokens),
		    platform_token_quota = GREATEST(0, COALESCE($3, platform_token_quota) + $4),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING email, platform_token_quota, unlimited_platform_tokens
	`, targetUserID, body.UnlimitedPlatformTokens, body.PlatformTokenQuota, body.AddTokens).Scan(&email, &quota, &unlimited)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	actor := currentUser(r)
	s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.update_token_quota", "user", targetUserID, clientIP(r), "success", map[string]any{
		"target_email":              email,
		"unlimited_platform_tokens": unlimited,
		"platform_token_quota":      quota,
		"add_tokens":                body.AddTokens,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                        true,
		"user_id":                   targetUserID,
		"email":                     email,
		"platform_token_quota":      quota,
		"unlimited_platform_tokens": unlimited,
	})
}

// handleSuperAdminViewDocument streams a candidate CV or cover letter file inline (or as download) strictly for Super Admin.
func (s *Server) handleSuperAdminViewDocument(w http.ResponseWriter, r *http.Request) {
	reqPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if reqPath == "" {
		writeErr(w, http.StatusBadRequest, "missing path")
		return
	}
	absReq, err := filepath.Abs(reqPath)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid path")
		return
	}
	absData, _ := filepath.Abs(s.Cfg.DataDir)
	if !strings.HasPrefix(strings.ToLower(absReq), strings.ToLower(absData+string(os.PathSeparator))) {
		writeErr(w, http.StatusForbidden, "access outside application data directory denied")
		return
	}
	if _, err := os.Stat(absReq); err != nil {
		writeErr(w, http.StatusNotFound, "file not found")
		return
	}
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, filepath.Base(absReq)))
	http.ServeFile(w, r, absReq)
}

// handleSuperAdminResetUserPassword lets the Super Admin securely set or generate a new Argon2id password for a user.
func (s *Server) handleSuperAdminResetUserPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	targetUserID := r.PathValue("id")
	var body struct {
		NewPassword string `json:"new_password"`
	}
	_ = decodeJSON(r, &body)

	newPass := strings.TrimSpace(body.NewPassword)
	if newPass == "" {
		tok, err := security.RandomToken(8)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to generate password")
			return
		}
		newPass = "Jt!" + tok[:10]
	}
	if err := security.ValidatePasswordStrength(newPass); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := security.HashPassword(newPass)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	sealedPass, _ := s.Vault.Seal(newPass, "users.password_enc")

	var targetEmail string
	err = s.Store.Pool.QueryRow(ctx, `
		UPDATE users SET password_hash = $2, password_enc = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING email
	`, targetUserID, hash, sealedPass).Scan(&targetEmail)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	// Revoke existing sessions for security when password is reset
	_, _ = s.Store.Pool.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, targetUserID)

	actor := currentUser(r)
	s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.reset_password", "user", targetUserID, clientIP(r), "success", map[string]any{"target_email": targetEmail})

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"user_id":      targetUserID,
		"email":        targetEmail,
		"new_password": newPass,
		"message":      "Password updated securely (Argon2id) and previous sessions revoked.",
	})
}

// handleSuperAdminGetUserPassword decrypts a user's Vault-sealed password strictly for Super Admin with audit logging.
func (s *Server) handleSuperAdminGetUserPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	targetUserID := r.PathValue("id")

	var email, enc string
	err := s.Store.Pool.QueryRow(ctx, `SELECT email, COALESCE(password_enc,'') FROM users WHERE id = $1`, targetUserID).Scan(&email, &enc)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	if strings.TrimSpace(enc) == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"email":     email,
			"message":   "Not captured yet (account was created before encrypted escrow). It will appear automatically after the user's next login, or click Reset Password to set one now.",
		})
		return
	}
	plain, err := s.Vault.Open(enc, "users.password_enc")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to decrypt stored password")
		return
	}
	actor := currentUser(r)
	s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.view_password", "user", targetUserID, clientIP(r), "success", map[string]any{"target_email": email})
	writeJSON(w, http.StatusOK, map[string]any{
		"available": true,
		"email":     email,
		"password":  plain,
	})
}

// getRegistrationSMTPConfig loads the Super Admin-configured SMTP server strictly for user registration OTP emails.
// Empty by default until configured by the Super Admin (never falls back to any personal Gmail IMAP inbox).
func (s *Server) getRegistrationSMTPConfig(ctx context.Context) gmailotp.SMTPConfig {
	cfg := gmailotp.SMTPConfig{
		Host:     strings.TrimSpace(s.getSettingRaw(ctx, "registration_smtp_host")),
		Port:     strings.TrimSpace(s.getSettingRaw(ctx, "registration_smtp_port")),
		Username: strings.TrimSpace(s.getSettingRaw(ctx, "registration_smtp_user")),
		From:     strings.TrimSpace(s.getSettingRaw(ctx, "registration_smtp_from")),
	}
	if enc := s.getSettingRaw(ctx, "registration_smtp_pass_enc"); enc != "" && s.Vault != nil {
		if plain, err := s.Vault.Open(enc, "registration.smtp"); err == nil {
			cfg.Password = plain
		}
	}
	return cfg
}

func (s *Server) handleSuperAdminGetSMTP(w http.ResponseWriter, r *http.Request) {
	cfg := s.getRegistrationSMTPConfig(r.Context())
	configured := cfg.Host != "" && cfg.Username != "" && cfg.Password != ""
	writeJSON(w, http.StatusOK, map[string]any{
		"configured":   configured,
		"host":         cfg.Host,
		"port":         cfg.Port,
		"username":     cfg.Username,
		"from_email":   cfg.From,
		"has_password": cfg.Password != "",
	})
}

func (s *Server) handleSuperAdminUpdateSMTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body struct {
		Host      string `json:"host"`
		Port      string `json:"port"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		FromEmail string `json:"from_email"`
		Clear     bool   `json:"clear"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid SMTP payload")
		return
	}
	setVal := func(key, val string) error {
		return s.setSettingJSON(ctx, key, strings.TrimSpace(val), "Super Admin SMTP Email for User Registration OTP")
	}
	if body.Clear {
		for _, k := range []string{
			"registration_smtp_host",
			"registration_smtp_port",
			"registration_smtp_user",
			"registration_smtp_pass_enc",
			"registration_smtp_from",
		} {
			if err := setVal(k, ""); err != nil {
				writeErr(w, http.StatusInternalServerError, "failed to clear SMTP setting: "+err.Error())
				return
			}
		}
		actor := currentUser(r)
		s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.clear_registration_smtp", "system_settings", "registration_smtp", clientIP(r), "success", nil)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "configured": false, "message": "Registration OTP SMTP settings cleared."})
		return
	}

	host := strings.TrimSpace(body.Host)
	port := strings.TrimSpace(body.Port)
	if port == "" && host != "" {
		port = "587"
	}
	user := strings.TrimSpace(body.Username)
	from := strings.TrimSpace(body.FromEmail)
	if from == "" {
		from = user
	}
	for k, v := range map[string]string{
		"registration_smtp_host": host,
		"registration_smtp_port": port,
		"registration_smtp_user": user,
		"registration_smtp_from": from,
	} {
		if err := setVal(k, v); err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to save SMTP setting: "+err.Error())
			return
		}
	}
	if strings.TrimSpace(body.Password) != "" && s.Vault != nil {
		enc, err := s.Vault.Seal(strings.TrimSpace(body.Password), "registration.smtp")
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to encrypt SMTP password")
			return
		}
		if err := setVal("registration_smtp_pass_enc", enc); err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to save encrypted SMTP password: "+err.Error())
			return
		}
	}

	cfg := s.getRegistrationSMTPConfig(ctx)
	configured := cfg.Host != "" && cfg.Username != "" && cfg.Password != ""
	actor := currentUser(r)
	s.Store.RecordAudit(ctx, &actor.ID, actor.Email, "superadmin.update_registration_smtp", "system_settings", "registration_smtp", clientIP(r), "success", map[string]any{"host": cfg.Host, "port": cfg.Port, "from": cfg.From})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"configured":   configured,
		"host":         cfg.Host,
		"port":         cfg.Port,
		"username":     cfg.Username,
		"from_email":   cfg.From,
		"has_password": cfg.Password != "",
		"message":      "SMTP Email for User Registration OTP saved securely (AES-256-GCM).",
	})
}

func (s *Server) handleSuperAdminTestSMTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var body struct {
		TestEmail string `json:"test_email"`
	}
	_ = decodeJSON(r, &body)
	cfg := s.getRegistrationSMTPConfig(ctx)
	recipient := strings.TrimSpace(body.TestEmail)
	if recipient == "" {
		recipient = cfg.From
	}
	if recipient == "" {
		recipient = cfg.Username
	}
	testCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := gmailotp.SendRegistrationOTPEmail(testCtx, cfg, recipient, "Super Admin", "123456"); err != nil {
		writeErr(w, http.StatusBadRequest, "SMTP test failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": fmt.Sprintf("Test registration OTP email delivered successfully to %s!", recipient),
	})
}
