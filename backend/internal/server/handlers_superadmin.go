package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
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

// handleTrackVisitor records a visitor IP address and enriches geolocation/ISP via ipwho.is.
func (s *Server) handleTrackVisitor(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := extractVisitorIP(r)
	if ip == "" {
		ip = "unknown"
	}
	var body struct {
		Path string `json:"path"`
	}
	_ = decodeJSON(r, &body)
	path := strings.TrimSpace(body.Path)
	if path == "" {
		path = "/"
	}
	if len(path) > 256 {
		path = path[:256]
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
		       (SELECT COUNT(*) FROM tasks t WHERE t.user_id = u.id) AS tasks_count,
		       (SELECT COUNT(*) FROM applications a JOIN candidate_profiles cp ON cp.id = a.candidate_id WHERE cp.user_id = u.id) AS apps_count,
		       (SELECT COUNT(*) FROM applications a JOIN candidate_profiles cp ON cp.id = a.candidate_id WHERE cp.user_id = u.id AND a.status = 'submitted') AS submitted_count,
		       (SELECT COUNT(*) FROM cv_versions cv JOIN candidate_profiles cp ON cp.id = cv.candidate_id WHERE cp.user_id = u.id) AS cv_count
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
		var isActive bool
		var lastLogin *time.Time
		var createdAt time.Time
		var tasksCnt, appsCnt, subCnt, cvCnt int
		if rows.Scan(&id, &uname, &email, &fullName, &role, &isActive, &lastLogin, &createdAt, &tasksCnt, &appsCnt, &subCnt, &cvCnt) != nil {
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
			"cv_count":             cvCnt,
			"gmail_connected":      gmailConnected,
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
	})
}
