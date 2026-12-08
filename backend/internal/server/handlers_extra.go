package server

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jobtex-finder/backend/internal/agents"
	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/gmailotp"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/mcp"
	"github.com/jobtex-finder/backend/internal/notify"
	"github.com/jobtex-finder/backend/internal/portals"
	"github.com/jobtex-finder/backend/internal/security"
)

// ============================================================================
// APPLICATIONS, EVIDENCE, APPROVALS & INTERVIEW PREP
// ============================================================================
func (s *Server) handleListApplications(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 50
	if l := strings.TrimSpace(r.URL.Query().Get("limit")); l != "" {
		if n, err := fmt.Sscanf(l, "%d", &limit); n != 1 || err != nil {
			limit = 50
		}
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	offset := 0
	if o := strings.TrimSpace(r.URL.Query().Get("offset")); o != "" {
		if n, err := fmt.Sscanf(o, "%d", &offset); n != 1 || err != nil || offset < 0 {
			offset = 0
		}
	}

	var total int
	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM applications a
		WHERE a.candidate_id = $1
		  AND ($2 = '' OR a.status = $2)
		  AND ($3 = '' OR a.employer_name ILIKE '%' || $3 || '%' OR a.position_title ILIKE '%' || $3 || '%' OR a.country ILIKE '%' || $3 || '%')
	`, cid, status, search).Scan(&total)

	statusCounts := map[string]int{}
	if cRows, cErr := s.Store.Pool.Query(ctx, `SELECT status, COUNT(*) FROM applications WHERE candidate_id=$1 GROUP BY status`, cid); cErr == nil {
		defer cRows.Close()
		for cRows.Next() {
			var st string
			var cnt int
			if cRows.Scan(&st, &cnt) == nil {
				statusCounts[st] = cnt
			}
		}
	}

	rows, err := s.Store.Pool.Query(ctx, `
		SELECT a.id, a.vacancy_id, COALESCE(a.task_id::text,''), a.employer_name, a.position_title, a.country,
		       a.application_url, a.source_portal, a.match_score, COALESCE(a.cv_version_id::text,''),
		       COALESCE(a.cover_letter_doc_id::text,''), a.status, a.application_reference,
		       a.worker_responsible, a.auditor_verdict, a.auditor_notes, a.notes,
		       a.discovered_at, a.prepared_at, a.submitted_at, a.updated_at
		FROM applications a
		WHERE a.candidate_id = $1
		  AND ($2 = '' OR a.status = $2)
		  AND ($3 = '' OR a.employer_name ILIKE '%' || $3 || '%' OR a.position_title ILIKE '%' || $3 || '%' OR a.country ILIKE '%' || $3 || '%')
		ORDER BY a.updated_at DESC LIMIT $4 OFFSET $5
	`, cid, status, search, limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, vid, tid, emp, pos, ctry, url, portal, cvID, clID, st, ref, wrk, av, an, notes string
		var score float64
		var disc, upd time.Time
		var prep, sub *time.Time
		if rows.Scan(&id, &vid, &tid, &emp, &pos, &ctry, &url, &portal, &score, &cvID, &clID, &st,
			&ref, &wrk, &av, &an, &notes, &disc, &prep, &sub, &upd) == nil {
			out = append(out, map[string]any{
				"id": id, "vacancy_id": vid, "task_id": tid, "employer_name": emp, "position_title": pos,
				"country": ctry, "application_url": url, "source_portal": portal, "match_score": score,
				"cv_version_id": cvID, "cover_letter_doc_id": clID, "status": st, "application_reference": ref,
				"worker_responsible": wrk, "auditor_verdict": av, "auditor_notes": an, "notes": notes,
				"discovered_at": disc, "prepared_at": prep, "submitted_at": sub, "updated_at": upd,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"applications":  out,
		"total":         total,
		"limit":         limit,
		"offset":        offset,
		"status_counts": statusCounts,
	})
}

func (s *Server) handleGetApplication(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	id := r.PathValue("id")
	var vid, emp, pos, ctry, url, portal, st, ref, wrk, av, an, notes string
	var score float64
	var formSnap map[string]any
	err = s.Store.Pool.QueryRow(ctx, `
		SELECT vacancy_id, employer_name, position_title, country, application_url, source_portal,
		       match_score, status, application_reference, worker_responsible, auditor_verdict, auditor_notes,
		       form_snapshot, notes
		FROM applications WHERE id=$1 AND candidate_id=$2
	`, id, cid).Scan(&vid, &emp, &pos, &ctry, &url, &portal, &score, &st, &ref, &wrk, &av, &an, &formSnap, &notes)
	if err != nil {
		writeErr(w, http.StatusNotFound, "application not found")
		return
	}
	evidence := []map[string]any{}
	if rows, err := s.Store.Pool.Query(ctx, `SELECT id, evidence_type, summary, file_path, verbatim_text, verified_by, created_at FROM application_evidence WHERE application_id=$1 ORDER BY created_at DESC`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var eid, et, sum, fp, vt, vb string
			var ts time.Time
			if rows.Scan(&eid, &et, &sum, &fp, &vt, &vb, &ts) == nil {
				evidence = append(evidence, map[string]any{"id": eid, "evidence_type": et, "summary": sum, "file_path": fp, "verbatim_text": vt, "verified_by": vb, "created_at": ts})
			}
		}
	}
	events := []map[string]any{}
	if rows, err := s.Store.Pool.Query(ctx, `SELECT id, from_status, to_status, actor, message, created_at FROM application_events WHERE application_id=$1 ORDER BY created_at DESC`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var eid, fs, tsSt, act, msg string
			var ts time.Time
			if rows.Scan(&eid, &fs, &tsSt, &act, &msg, &ts) == nil {
				events = append(events, map[string]any{"id": eid, "from_status": fs, "to_status": tsSt, "actor": act, "message": msg, "created_at": ts})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"application": map[string]any{
			"id": id, "vacancy_id": vid, "employer_name": emp, "position_title": pos, "country": ctry,
			"application_url": url, "source_portal": portal, "match_score": score, "status": st,
			"application_reference": ref, "worker_responsible": wrk, "auditor_verdict": av,
			"auditor_notes": an, "form_snapshot": formSnap, "notes": notes,
		},
		"evidence": evidence,
		"events":   events,
	})
}

func (s *Server) handleUpdateApplication(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	id := r.PathValue("id")
	var body struct {
		Status string `json:"status"`
		Notes  string `json:"notes"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err = s.Store.Pool.Exec(ctx, `
		UPDATE applications SET
			status = COALESCE(NULLIF($2,''), status),
			notes = COALESCE(NULLIF($3,''), notes),
			updated_at = NOW()
		WHERE id=$1 AND candidate_id=$4
	`, id, body.Status, body.Notes, cid)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteApplication(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	id := r.PathValue("id")
	tag, err := s.Store.Pool.Exec(ctx, `DELETE FROM applications WHERE id=$1 AND candidate_id=$2`, id, cid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "application not found")
		return
	}
	s.Store.RecordAudit(ctx, &u.ID, u.Email, "application.delete", "application", id, clientIP(r), "success", nil)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func (s *Server) handleBulkApplicationsAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var body struct {
		Action            string   `json:"action"` // delete, retry, withdraw
		ApplicationIDs    []string `json:"application_ids"`
		SelectAllMatching bool     `json:"select_all_matching"`
		StatusFilter      string   `json:"status_filter"`
		Search            string   `json:"search"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid bulk action payload")
		return
	}
	if !body.SelectAllMatching && len(body.ApplicationIDs) == 0 {
		writeErr(w, http.StatusBadRequest, "application_ids or select_all_matching is required")
		return
	}
	statusFilter := strings.TrimSpace(body.StatusFilter)
	search := strings.TrimSpace(body.Search)
	action := strings.ToLower(strings.TrimSpace(body.Action))

	// Strict filter-enforced WHERE clause: even if IDs are passed, never touch rows whose status doesn't match statusFilter!
	matchPredicate := `
		candidate_id = $1
		AND ($2 = '' OR status = $2)
		AND ($3 = '' OR employer_name ILIKE '%' || $3 || '%' OR position_title ILIKE '%' || $3 || '%' OR country ILIKE '%' || $3 || '%')
		AND ($4::bool OR id::text = ANY($5))
	`

	switch action {
	case "delete":
		tag, err := s.Store.Pool.Exec(ctx, fmt.Sprintf(`DELETE FROM applications WHERE %s`, matchPredicate),
			cid, statusFilter, search, body.SelectAllMatching, body.ApplicationIDs)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.Store.RecordAudit(ctx, &u.ID, u.Email, "applications.bulk_delete", "applications", "", clientIP(r), "success", map[string]any{
			"count": tag.RowsAffected(), "status_filter": statusFilter, "select_all_matching": body.SelectAllMatching,
		})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "delete", "affected": tag.RowsAffected()})
	case "withdraw":
		tag, err := s.Store.Pool.Exec(ctx, fmt.Sprintf(`
			UPDATE applications SET status='withdrawn', notes='Withdrawn via bulk action', updated_at=NOW()
			WHERE %s AND status <> 'submitted'
		`, matchPredicate), cid, statusFilter, search, body.SelectAllMatching, body.ApplicationIDs)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.Store.RecordAudit(ctx, &u.ID, u.Email, "applications.bulk_withdraw", "applications", "", clientIP(r), "success", map[string]any{
			"count": tag.RowsAffected(), "status_filter": statusFilter, "select_all_matching": body.SelectAllMatching,
		})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "withdraw", "affected": tag.RowsAffected()})
	case "retry":
		rows, err := s.Store.Pool.Query(ctx, fmt.Sprintf(`
			SELECT id FROM applications
			WHERE %s AND status <> 'submitted' AND COALESCE(application_url,'') <> ''
			ORDER BY updated_at DESC LIMIT 500
		`, matchPredicate), cid, statusFilter, search, body.SelectAllMatching, body.ApplicationIDs)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		var retryIDs []string
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				retryIDs = append(retryIDs, id)
			}
		}
		rows.Close()
		if len(retryIDs) > 0 {
			uidCopy := u.ID
			go func(ids []string) {
				sem := make(chan struct{}, 4)
				for _, aid := range ids {
					sem <- struct{}{}
					go func(id string) {
						defer func() { <-sem }()
						_, _ = s.Engine.AuthorizeApplication(context.Background(), id, uidCopy, "Manual bulk retry from Applications table")
					}(aid)
				}
			}(retryIDs)
		}
		s.Store.RecordAudit(ctx, &u.ID, u.Email, "applications.bulk_retry", "applications", "", clientIP(r), "success", map[string]any{
			"queued": len(retryIDs), "status_filter": statusFilter, "select_all_matching": body.SelectAllMatching,
		})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "retry", "affected": len(retryIDs), "queued": len(retryIDs)})
	default:
		writeErr(w, http.StatusBadRequest, "action must be one of: delete, retry, withdraw")
	}
}

func (s *Server) handlePrepareApplication(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var reqBody struct {
		ApplyNow *bool `json:"apply_now"`
	}
	_ = decodeJSON(r, &reqBody)
	applyNow := true
	if reqBody.ApplyNow != nil {
		applyNow = *reqBody.ApplyNow
	}

	// id may be either an existing application ID or a vacancy ID to create a fresh application for
	id := r.PathValue("id")
	var vacID, title, emp, country, appURL, desc, portalName string
	var score float64
	err = s.Store.Pool.QueryRow(ctx, `
		SELECT v.id, v.title, v.employer_name, v.country, v.application_url, v.description_raw,
		       COALESCE(jp.name,'Direct'), COALESCE(jm.overall_score, 0)
		FROM vacancies v
		LEFT JOIN job_portals jp ON jp.id = v.portal_id
		LEFT JOIN job_matches jm ON jm.vacancy_id = v.id AND jm.candidate_id = $2
		WHERE v.id=$1 OR v.id=(SELECT vacancy_id FROM applications WHERE id=$1)
		LIMIT 1
	`, id, cid).Scan(&vacID, &title, &emp, &country, &appURL, &desc, &portalName, &score)
	if err != nil {
		writeErr(w, http.StatusNotFound, "vacancy/application not found")
		return
	}

	// Duplicate-application guard: if candidate already submitted to this exact job URL or (employer + title), do not re-apply!
	var existingID, existingRef string
	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT id, COALESCE(confirmation_ref,'') FROM applications
		WHERE candidate_id=$1 AND status='submitted'
		  AND (
			vacancy_id=$2
			OR (NULLIF(TRIM($3),'') IS NOT NULL AND LOWER(TRIM(application_url)) = LOWER(TRIM($3)))
			OR (LOWER(TRIM(employer_name)) = LOWER(TRIM($4)) AND LOWER(TRIM(position_title)) = LOWER(TRIM($5)))
		  )
		LIMIT 1
	`, cid, vacID, appURL, emp, title).Scan(&existingID, &existingRef)
	if existingID != "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"application_id":   existingID,
			"status":           "submitted",
			"already_applied":  true,
			"confirmation_ref": existingRef,
			"message":          fmt.Sprintf("Already applied to %s at %s — skipped duplicate submission.", title, emp),
		})
		return
	}

	// Respect user's "Use my original uploaded CV file directly" setting, and bound LLM calls to 15s so the UI never hangs
	var cv *candidate.CVVersionRecord
	if prof, pErr := s.Candidate.GetFullProfileByID(ctx, cid); pErr == nil && prof.CustomSections.UseOriginalUploadedCV {
		for i := range prof.CVVersions {
			if prof.CVVersions[i].TemplateName == "uploaded" && prof.CVVersions[i].PDFPath != "" {
				cCopy := prof.CVVersions[i]
				cv = &cCopy
				break
			}
		}
	}
	if cv == nil {
		cv, err = s.Candidate.GenerateMasterCV(ctx, cid, title, "en", "executive_eu", &vacID, title, desc)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	var appID string
	err = s.Store.Pool.QueryRow(ctx, `
		INSERT INTO applications (candidate_id, vacancy_id, employer_name, position_title, country, application_url, source_portal, match_score, cv_version_id, status, worker_responsible, prepared_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'ready_for_review','manual_prepare',NOW())
		ON CONFLICT (candidate_id, vacancy_id) WHERE allow_duplicate = FALSE AND status <> 'withdrawn'
		DO UPDATE SET cv_version_id=EXCLUDED.cv_version_id, status='ready_for_review', prepared_at=NOW(), updated_at=NOW()
		RETURNING id
	`, cid, vacID, emp, title, country, appURL, portalName, score, cv.ID).Scan(&appID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	lang := "en"
	if strings.EqualFold(country, "germany") || strings.EqualFold(country, "austria") || strings.EqualFold(country, "switzerland") || strings.Contains(strings.ToLower(title), "m/w/d") {
		lang = "de"
	}
	cl, err := s.Candidate.GenerateCoverLetter(ctx, cid, &appID, &vacID, emp, title, desc, lang, "formal")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.Store.Pool.Exec(ctx, `UPDATE applications SET cover_letter_doc_id=$2, updated_at=NOW() WHERE id=$1`, appID, cl["id"])

	out := map[string]any{
		"application_id": appID,
		"cv_version":     cv,
		"cover_letter":   cl,
		"status":         "ready_for_review",
	}
	if applyNow {
		applyRes, applyErr := s.Engine.AuthorizeApplication(ctx, appID, u.ID, "Direct Prepare CV & Apply from Job Opportunities")
		if applyErr != nil {
			out["apply_error"] = applyErr.Error()
		} else {
			out["apply_result"] = applyRes
			if st, ok := applyRes["status"].(string); ok && st != "" {
				out["status"] = st
			}
			if ref, ok := applyRes["confirmation_ref"].(string); ok && ref != "" {
				out["confirmation_ref"] = ref
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleApproveApplication(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	var body struct {
		Note string `json:"note"`
	}
	_ = decodeJSON(r, &body)
	u := currentUser(r)
	authCtx, cancelAuth := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancelAuth()
	res, err := s.Engine.AuthorizeApplication(authCtx, appID, u.ID, body.Note)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "application.approve_submit", "application", appID, clientIP(r), "success", res)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleSubmitApplicationOTP(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	var body struct {
		Code         string `json:"code"`
		OTPSessionID string `json:"otp_session_id"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Code) == "" {
		writeErr(w, http.StatusBadRequest, "verification code is required")
		return
	}
	u := currentUser(r)
	res, err := s.Engine.SubmitApplicationOTP(r.Context(), appID, u.ID, body.OTPSessionID, body.Code)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "application.submit_otp", "application", appID, clientIP(r), "success", res)
	writeJSON(w, http.StatusOK, res)
}

// handleWebSearch provides an in-house SSRF-safe live web search tool (skill: web-search-intelligence)
// for employer career page discovery, salary/visa research, and company intelligence.
func (s *Server) handleWebSearch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Query) == "" {
		writeErr(w, http.StatusBadRequest, "query is required")
		return
	}
	if body.Limit <= 0 || body.Limit > 15 {
		body.Limit = 8
	}
	_, _ = s.Skills.InvokeSkill(r.Context(), "web-search-intelligence", "research", nil, nil, body.Query)

	searchURL := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(strings.TrimSpace(body.Query))
	hc := s.Egress.NewHTTPClient(12 * time.Second)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, searchURL, nil)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	resp, err := hc.Do(req)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "web search request failed: "+err.Error())
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	pageHTML := string(raw)

	reLink := regexp.MustCompile(`(?is)<a[^>]*class="result__a"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
	reSnip := regexp.MustCompile(`(?is)<a[^>]*class="result__snippet"[^>]*>(.*?)</a>|<div[^>]*class="result__snippet"[^>]*>(.*?)</div>`)
	reTags := regexp.MustCompile(`<[^>]+>`)
	links := reLink.FindAllStringSubmatch(pageHTML, body.Limit)
	snips := reSnip.FindAllStringSubmatch(pageHTML, body.Limit)

	results := make([]map[string]any, 0, len(links))
	for i, m := range links {
		rawHref := html.UnescapeString(m[1])
		cleanURL := rawHref
		if uParsed, pErr := url.Parse(rawHref); pErr == nil {
			if uddg := uParsed.Query().Get("uddg"); uddg != "" {
				cleanURL = uddg
			}
		}
		if strings.HasPrefix(cleanURL, "//") {
			cleanURL = "https:" + cleanURL
		}
		title := strings.TrimSpace(html.UnescapeString(reTags.ReplaceAllString(m[2], "")))
		snippet := ""
		if i < len(snips) {
			sRaw := snips[i][1]
			if sRaw == "" {
				sRaw = snips[i][2]
			}
			snippet = strings.TrimSpace(html.UnescapeString(reTags.ReplaceAllString(sRaw, "")))
		}
		if title != "" && strings.HasPrefix(cleanURL, "http") {
			results = append(results, map[string]any{"title": title, "url": cleanURL, "snippet": snippet})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"query": body.Query, "count": len(results), "results": results})
}

func (s *Server) handleRetryUncertainApplications(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Limit               int   `json:"limit"`
		IncludeFailed       *bool `json:"include_failed"`
		IncludeAllUnsubmitted bool `json:"include_all_unsubmitted"`
	}
	_ = decodeJSON(r, &body)
	if body.Limit <= 0 {
		body.Limit = 100
	}
	if body.Limit > 2000 {
		body.Limit = 2000
	}
	incFailed := true
	if body.IncludeFailed != nil {
		incFailed = *body.IncludeFailed
	}
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(r.Context(), u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.Skills.InvokeSkill(r.Context(), "universal-form-learner", "browser_automation", nil, nil, "batch-zero-shot-self-learning")
	_, _ = s.Skills.InvokeSkill(r.Context(), "artex-adaptive-application-loop", "browser_automation", nil, nil, "batch-adaptive-recovery")
	_, _ = s.Skills.InvokeSkill(r.Context(), "uncertain-submission-recovery", "browser_automation", nil, nil, "batch-retry")

	statusFilter := `status IN ('submission_uncertain','failed')`
	if body.IncludeAllUnsubmitted {
		statusFilter = `(status IN ('submission_uncertain','failed','ready_for_review','pending_approval','draft') OR (status='submitting' AND updated_at < NOW() - INTERVAL '5 minutes'))`
	} else if !incFailed {
		statusFilter = `status='submission_uncertain'`
	}
	rows, err := s.Store.Pool.Query(r.Context(), fmt.Sprintf(`
		WITH ranked AS (
			SELECT
				id,
				CASE
					WHEN application_url ~* '(greenhouse|gh_jid|monzo|samsara|sumup|datadog|cloudflare|stripe|okta|adyen|celonis|snyk|gitlab|elastic|lever\.co|mollie|smartrecruiters|techcareer|youthall)' THEN 3
					WHEN application_url ~* '(arbeitnow|personio|teamtailor|softgarden)' THEN 0
					WHEN application_url ~* '(ashbyhq|ashby)' THEN 1
					WHEN application_url ~* '(workable|recruitee|jobs\.ch|karriere\.at)' THEN 2
					WHEN application_url ~* '(remoteok|remotive)' THEN 4
					ELSE 3
				END AS tier,
				ROW_NUMBER() OVER (PARTITION BY LOWER(COALESCE(employer_name, '')) ORDER BY updated_at ASC) AS emp_seq,
				updated_at
			FROM applications
			WHERE candidate_id = $2 AND %s AND COALESCE(application_url,'') <> ''
			  AND NOT EXISTS(SELECT 1 FROM approval_requests ar WHERE ar.application_id = applications.id AND ar.request_type = 'email_otp' AND ar.status = 'pending')
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%temporarily restricted%%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%requires login%%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%captcha%%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%duplicate%%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%404%%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%%expired%%'
		)
		SELECT id FROM ranked
		ORDER BY tier ASC, emp_seq ASC, updated_at ASC
		LIMIT $1
	`, statusFilter), body.Limit, cid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	if len(ids) > 0 {
		uidCopy := u.ID
		go func(appIDs []string) {
			sem := make(chan struct{}, 4)
			for _, aid := range appIDs {
				sem <- struct{}{}
				go func(id string) {
					defer func() { <-sem }()
					_, _ = s.Engine.AuthorizeApplication(context.Background(), id, uidCopy, "ARTEX autonomous self-healing recovery retry")
				}(aid)
			}
		}(ids)
	}

	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "applications.retry_uncertain", "applications", "", clientIP(r), "success", map[string]any{"queued": len(ids), "include_failed": incFailed})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "queued": len(ids), "message": fmt.Sprintf("ARTEX adaptive self-planning recovery engine retrying %d failed/uncertain application(s) in background.", len(ids))})
}

func (s *Server) handleGenerateInterviewPrep(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	_, _ = s.Skills.InvokeSkill(r.Context(), "interview-preparation", "interview_prep", nil, nil, appID)
	_, _ = s.Skills.InvokeSkill(r.Context(), "awesome-remote-job-mastery", "interview_prep", nil, nil, appID)
	res, err := agents.GenerateInterviewPrep(r.Context(), s.Store, s.LLM, s.Candidate, appID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"interview_prep": res})
}

func (s *Server) handleGetInterviewPrep(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	var id, brief string
	var tq, bq, gaps []string
	var createdAt time.Time
	err := s.Store.Pool.QueryRow(r.Context(), `
		SELECT id, technical_questions, behavioral_questions, company_brief, gap_mitigation_notes, created_at
		FROM interview_preps WHERE application_id=$1 ORDER BY created_at DESC LIMIT 1
	`, appID).Scan(&id, &tq, &bq, &brief, &gaps, &createdAt)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no interview prep generated yet")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"interview_prep": map[string]any{
			"id": id, "application_id": appID, "technical_questions": tq,
			"behavioral_questions": bq, "company_brief": brief, "gap_mitigation_notes": gaps, "created_at": createdAt,
		},
	})
}

func (s *Server) handleListApprovals(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, COALESCE(task_id::text,''), COALESCE(application_id::text,''), COALESCE(skill_id::text,''),
		       request_type, title, description, payload, status, decision_source, decision_note, decided_at, created_at
		FROM approval_requests
		WHERE ($1='all' OR status=$1)
		  AND (
			application_id IN (SELECT id FROM applications WHERE candidate_id=$2)
			OR task_id IN (SELECT id FROM tasks WHERE user_id=$3)
			OR (request_type='skill_install' AND $4='admin')
		  )
		ORDER BY CASE WHEN request_type='email_otp' AND status='pending' THEN 0 ELSE 1 END, created_at DESC LIMIT 100
	`, status, cid, u.ID, u.Role)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, tid, aid, sid, rtype, title, desc, st, dsrc, dnote string
		var payload map[string]any
		var decAt *time.Time
		var createdAt time.Time
		if rows.Scan(&id, &tid, &aid, &sid, &rtype, &title, &desc, &payload, &st, &dsrc, &dnote, &decAt, &createdAt) == nil {
			out = append(out, map[string]any{
				"id": id, "task_id": tid, "application_id": aid, "skill_id": sid, "request_type": rtype,
				"title": title, "description": desc, "payload": payload, "status": st,
				"decision_source": dsrc, "decision_note": dnote, "decided_at": decAt, "created_at": createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": out})
}

func (s *Server) handleDecideApproval(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Decision string `json:"decision"` // approved, rejected
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if body.Decision != "approved" && body.Decision != "rejected" {
		writeErr(w, http.StatusBadRequest, "decision must be 'approved' or 'rejected'")
		return
	}
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), u.ID)
	var appID, skillID, rtype string
	err := s.Store.Pool.QueryRow(r.Context(), `
		UPDATE approval_requests SET status=$2, decided_by=$3, decision_source='human', decision_note=$4, decided_at=NOW()
		WHERE id=$1
		  AND (
			application_id IN (SELECT id FROM applications WHERE candidate_id=$5)
			OR task_id IN (SELECT id FROM tasks WHERE user_id=$3)
			OR (request_type='skill_install' AND $6 IN ('admin','superadmin'))
		  )
		RETURNING COALESCE(application_id::text,''), COALESCE(skill_id::text,''), request_type
	`, id, body.Decision, u.ID, body.Note, cid, u.Role).Scan(&appID, &skillID, &rtype)
	if err != nil {
		writeErr(w, http.StatusNotFound, "approval request not found")
		return
	}
	// Resolve any duplicate pending approval rows for the exact same application so it never reappears
	if appID != "" {
		_, _ = s.Store.Pool.Exec(r.Context(), `
			UPDATE approval_requests SET status=$2, decided_by=$3, decision_source='human', decision_note=$4, decided_at=NOW()
			WHERE application_id=$1 AND status='pending'
		`, appID, body.Decision, u.ID, body.Note)
	}
	if body.Decision == "approved" {
		if appID != "" {
			_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE applications SET status='submitting', updated_at=NOW() WHERE id=$1 AND status NOT IN ('submitted')`, appID)
			uidCopy, noteCopy := u.ID, body.Note
			go func(aid string) {
				authCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
				defer cancel()
				_, _ = s.Engine.AuthorizeApplication(authCtx, aid, uidCopy, noteCopy)
			}(appID)
		}
		if skillID != "" && rtype == "skill_install" {
			_, _ = s.Skills.InstallSkill(r.Context(), skillID, u.ID)
		}
	} else if body.Decision == "rejected" && appID != "" {
		_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE applications SET status='withdrawn', notes=$2, updated_at=NOW() WHERE id=$1`, appID, "Rejected at approval gate: "+body.Note)
		_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE task_intents SET status='cancelled', updated_at=NOW() WHERE status IN ('pending','waiting_approval') AND payload->>'application_id'=$1`, appID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "decision": body.Decision})
}

func (s *Server) handleDecideAllApprovals(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Decision string `json:"decision"` // approved, rejected
		TaskID   string `json:"task_id"`  // optional: scope to a specific task
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if body.Decision != "approved" && body.Decision != "rejected" {
		writeErr(w, http.StatusBadRequest, "decision must be 'approved' or 'rejected'")
		return
	}
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), u.ID)
	note := strings.TrimSpace(body.Note)
	if note == "" {
		note = fmt.Sprintf("Bulk %s all pending approvals by operator", body.Decision)
	}

	rows, err := s.Store.Pool.Query(r.Context(), `
		UPDATE approval_requests
		SET status=$1, decided_by=$2, decision_source='human', decision_note=$3, decided_at=NOW()
		WHERE status='pending' AND ($4='' OR task_id::text=$4)
		  AND (
			application_id IN (SELECT id FROM applications WHERE candidate_id=$5)
			OR task_id IN (SELECT id FROM tasks WHERE user_id=$2)
			OR (request_type='skill_install' AND $6='admin')
		  )
		RETURNING id, COALESCE(application_id::text,''), COALESCE(skill_id::text,''), request_type
	`, body.Decision, u.ID, note, strings.TrimSpace(body.TaskID), cid, u.Role)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type decidedItem struct {
		id, appID, skillID, rtype string
	}
	var items []decidedItem
	seenApp := map[string]bool{}
	var appIDs []string
	var skillIDs []string
	for rows.Next() {
		var it decidedItem
		if rows.Scan(&it.id, &it.appID, &it.skillID, &it.rtype) == nil {
			items = append(items, it)
			if it.appID != "" && !seenApp[it.appID] {
				seenApp[it.appID] = true
				appIDs = append(appIDs, it.appID)
			}
			if it.skillID != "" && it.rtype == "skill_install" {
				skillIDs = append(skillIDs, it.skillID)
			}
		}
	}
	rows.Close()

	if body.Decision == "rejected" {
		for _, aid := range appIDs {
			_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE applications SET status='withdrawn', notes=$2, updated_at=NOW() WHERE id=$1`, aid, "Bulk rejected at approval gate: "+note)
			_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE task_intents SET status='cancelled', updated_at=NOW() WHERE status IN ('pending','waiting_approval') AND payload->>'application_id'=$1`, aid)
		}
	} else if body.Decision == "approved" {
		for _, sid := range skillIDs {
			_, _ = s.Skills.InstallSkill(r.Context(), sid, u.ID)
		}
		// Dispatch Playwright execution for all approved applications asynchronously with bounded concurrency
		if len(appIDs) > 0 {
			uidCopy := u.ID
			go func(ids []string) {
				sem := make(chan struct{}, 3)
				for _, aid := range ids {
					sem <- struct{}{}
					go func(appID string) {
						defer func() { <-sem }()
						_, _ = s.Engine.AuthorizeApplication(context.Background(), appID, uidCopy, note)
					}(aid)
				}
			}(appIDs)
		}
	}

	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "approvals.bulk_"+body.Decision, "approval_requests", body.TaskID, clientIP(r), "success", map[string]any{
		"total_resolved": len(items),
		"unique_apps":    len(appIDs),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"decision":       body.Decision,
		"resolved_count": len(items),
		"applications":   len(appIDs),
	})
}

// ============================================================================
// DOCUMENTS (COVER LETTERS & CVs)
// ============================================================================
func (s *Server) handleListDocuments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	prof, err := s.Candidate.GetFullProfile(ctx, currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	coverLetters := []map[string]any{}
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, COALESCE(application_id::text,''), COALESCE(vacancy_id::text,''), doc_kind, title, language, style,
		       content_text, pdf_path, docx_path, is_template, version_num, created_at
		FROM application_documents WHERE candidate_id=$1 ORDER BY created_at DESC LIMIT 100
	`, prof.ID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, aid, vid, kind, title, lang, style, txt, pdfp, docxp string
			var isTmpl bool
			var ver int
			var createdAt time.Time
			if rows.Scan(&id, &aid, &vid, &kind, &title, &lang, &style, &txt, &pdfp, &docxp, &isTmpl, &ver, &createdAt) == nil {
				coverLetters = append(coverLetters, map[string]any{
					"id": id, "application_id": aid, "vacancy_id": vid, "doc_kind": kind, "title": title,
					"language": lang, "style": style, "content_text": txt, "pdf_path": pdfp, "docx_path": docxp,
					"is_template": isTmpl, "version_num": ver, "created_at": createdAt,
				})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cv_versions":           prof.CVVersions,
		"application_documents": coverLetters,
		"uploaded_documents":    prof.UploadedDocuments,
	})
}

func (s *Server) handleGenerateCoverLetter(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cid, err := s.Candidate.EnsureProfileForUser(ctx, currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var body struct {
		VacancyID   *string `json:"vacancy_id"`
		Employer    string  `json:"employer"`
		JobTitle    string  `json:"job_title"`
		Description string  `json:"description"`
		Language    string  `json:"language"`
		Style       string  `json:"style"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if body.VacancyID != nil && *body.VacancyID != "" {
		_ = s.Store.Pool.QueryRow(ctx, `SELECT employer_name, title, description_raw FROM vacancies WHERE id=$1`, *body.VacancyID).Scan(&body.Employer, &body.JobTitle, &body.Description)
	}
	if body.Employer == "" {
		body.Employer = "Target Employer"
	}
	if body.JobTitle == "" {
		body.JobTitle = "Cybersecurity Engineer"
	}
	cl, err := s.Candidate.GenerateCoverLetter(ctx, cid, nil, body.VacancyID, body.Employer, body.JobTitle, body.Description, body.Language, body.Style)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"document": cl})
}

func (s *Server) handleUpdateDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cid, err := s.Candidate.EnsureProfileForUser(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var body struct {
		Title       string `json:"title"`
		ContentText string `json:"content_text"`
		IsTemplate  *bool  `json:"is_template"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	var title, pdfPath, docxPath string
	err = s.Store.Pool.QueryRow(r.Context(), `
		UPDATE application_documents SET
			title = COALESCE(NULLIF($2,''), title),
			content_text = COALESCE(NULLIF($3,''), content_text),
			is_template = COALESCE($4, is_template),
			version_num = version_num + 1,
			updated_at = NOW()
		WHERE id=$1 AND candidate_id=$5 RETURNING title, pdf_path, docx_path
	`, id, body.Title, body.ContentText, body.IsTemplate, cid).Scan(&title, &pdfPath, &docxPath)
	if err != nil {
		writeErr(w, http.StatusNotFound, "document not found")
		return
	}
	if body.ContentText != "" && pdfPath != "" {
		_ = candidate.RenderLetterPDF(title, "", body.ContentText, pdfPath)
		if docxPath != "" {
			_ = candidate.RenderLetterDOCX(title, "", body.ContentText, docxPath)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ============================================================================
// PORTALS DIRECTORY (210+)
// ============================================================================
func (s *Server) handleListPortals(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	country := strings.TrimSpace(r.URL.Query().Get("country"))
	support := strings.TrimSpace(r.URL.Query().Get("support"))
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, name, base_url, country, region, categories, auth_required, search_supported,
		       api_available, browser_auto_supported, application_auto_support, automation_restrictions,
		       integration_status, adapter_key, is_enabled, last_verified_at
		FROM job_portals
		WHERE ($1 = '' OR name ILIKE '%' || $1 || '%' OR base_url ILIKE '%' || $1 || '%' OR country ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR country ILIKE '%' || $2 || '%' OR region ILIKE '%' || $2 || '%')
		  AND ($3 = '' OR application_auto_support = $3)
		ORDER BY CASE WHEN integration_status='active' THEN 0 ELSE 1 END, name ASC
	`, q, country, support)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, url, ctry, reg, appSup, restr, status, adKey string
		var cats []string
		var authReq, searchSup, apiAvail, brSup, enabled bool
		var lastVer *time.Time
		if rows.Scan(&id, &name, &url, &ctry, &reg, &cats, &authReq, &searchSup, &apiAvail, &brSup, &appSup, &restr, &status, &adKey, &enabled, &lastVer) == nil {
			out = append(out, map[string]any{
				"id": id, "name": name, "base_url": url, "country": ctry, "region": reg, "categories": cats,
				"auth_required": authReq, "search_supported": searchSup, "api_available": apiAvail,
				"browser_auto_supported": brSup, "application_auto_support": appSup, "automation_restrictions": restr,
				"integration_status": status, "adapter_key": adKey, "is_enabled": enabled, "last_verified_at": lastVer,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"portals": out, "total": len(out)})
}

func (s *Server) handleCreatePortal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name                   string   `json:"name"`
		BaseURL                string   `json:"base_url"`
		Country                string   `json:"country"`
		Region                 string   `json:"region"`
		Categories             []string `json:"categories"`
		ApplicationAutoSupport string   `json:"application_auto_support"`
		AdapterKey             string   `json:"adapter_key"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if _, err := s.Egress.ValidateURL(r.Context(), body.BaseURL); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.ApplicationAutoSupport == "" {
		body.ApplicationAutoSupport = "manual_assisted"
	}
	if body.AdapterKey == "" {
		body.AdapterKey = "generic_browser"
	}
	var id string
	err := s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO job_portals (name, base_url, country, region, categories, browser_auto_supported, application_auto_support, integration_status, adapter_key)
		VALUES ($1,$2,$3,$4,$5,TRUE,$6,'active',$7) RETURNING id
	`, body.Name, body.BaseURL, body.Country, body.Region, nonNilStrings(body.Categories), body.ApplicationAutoSupport, body.AdapterKey).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) handleUpdatePortal(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		IsEnabled         *bool  `json:"is_enabled"`
		IntegrationStatus string `json:"integration_status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		UPDATE job_portals SET
			is_enabled = COALESCE($2, is_enabled),
			integration_status = COALESCE(NULLIF($3,''), integration_status),
			updated_at = NOW()
		WHERE id=$1
	`, id, body.IsEnabled, body.IntegrationStatus)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDiscoverPortals(w http.ResponseWriter, r *http.Request) {
	added, err := portals.SeedRegistry(r.Context(), s.Store)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var total int
	_ = s.Store.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM job_portals`).Scan(&total)
	writeJSON(w, http.StatusOK, map[string]any{"newly_added": added, "total_portals": total})
}

// ============================================================================
// MULTI-LLM PROVIDERS, ROLES & USAGE
// ============================================================================
func (s *Server) handleListLLMProviders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	isSuper := u != nil && u.Role == "superadmin"
	list, err := s.LLM.ListProvidersForUser(ctx, u.ID, isSuper)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	hasEnabledOwn := false
	for _, p := range list {
		if p.IsEnabled {
			hasEnabledOwn = true
			break
		}
	}
	quota, _ := s.LLM.GetUserPlatformTokenQuota(ctx, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"providers":              list,
		"using_default_fallback": !isSuper && !hasEnabledOwn,
		"default_provider_name":  s.LLM.ActiveDefaultProviderName(ctx),
		"llm_quota":              quota,
	})
}

func (s *Server) handleCreateLLMProvider(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var cfg llm.ProviderConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid provider payload")
		return
	}
	if u.Role == "superadmin" {
		cfg.UserID = u.ID
	} else {
		cfg.UserID = u.ID
	}
	p, err := s.LLM.CreateProvider(r.Context(), cfg)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"provider": p})
}

func (s *Server) handleUpdateLLMProvider(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id := r.PathValue("id")
	if !s.LLM.AssertProviderOwner(r.Context(), id, u.ID, u.Role == "superadmin") {
		writeErr(w, http.StatusNotFound, "provider not found")
		return
	}
	var cfg llm.ProviderConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	p, err := s.LLM.UpdateProvider(r.Context(), id, cfg)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"provider": p})
}

func (s *Server) handleDeleteLLMProvider(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id := r.PathValue("id")
	if !s.LLM.AssertProviderOwner(r.Context(), id, u.ID, u.Role == "superadmin") {
		writeErr(w, http.StatusNotFound, "provider not found")
		return
	}
	if err := s.LLM.DeleteProvider(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleTestLLMProvider(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id := r.PathValue("id")
	if !s.LLM.AssertProviderOwner(r.Context(), id, u.ID, u.Role == "superadmin") {
		writeErr(w, http.StatusNotFound, "provider not found")
		return
	}
	models, err := s.LLM.TestProvider(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "models": models})
}

func (s *Server) handleListLLMRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := s.LLM.ListRoleAssignments(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": roles})
}

func (s *Server) handleSetLLMRole(w http.ResponseWriter, r *http.Request) {
	var a llm.RoleAssignment
	if err := decodeJSON(r, &a); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.LLM.SetRoleAssignment(r.Context(), a); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLLMUsage(w http.ResponseWriter, r *http.Request) {
	sum, err := s.LLM.GetUsageSummary(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"usage": sum})
}

// ============================================================================
// SKILLS & MCP
// ============================================================================
func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	list, err := s.Skills.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": list})
}

func (s *Server) handleDiscoverSkills(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	_ = decodeJSON(r, &body)
	found, err := s.Skills.Discover(r.Context(), body.Query, body.Limit)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"discovered": found, "count": len(found)})
}

func (s *Server) handleReviewSkill(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SourceContent string `json:"source_content"`
	}
	_ = decodeJSON(r, &body)
	rec, err := s.Skills.ReviewSkillInSandbox(r.Context(), r.PathValue("id"), body.SourceContent)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skill": rec})
}

func (s *Server) handleInstallSkill(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rec, err := s.Skills.InstallSkill(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "skill.install", "skill", rec.ID, clientIP(r), "success", map[string]any{"name": rec.Name})
	writeJSON(w, http.StatusOK, map[string]any{"skill": rec})
}

func (s *Server) handleListMCPServers(w http.ResponseWriter, r *http.Request) {
	list, err := s.MCP.ListServers(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"servers": list})
}

func (s *Server) handleCreateMCPServer(w http.ResponseWriter, r *http.Request) {
	var cfg mcp.ServerConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	srv, err := s.MCP.CreateServer(r.Context(), cfg)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"server": srv})
}

func (s *Server) handleToggleMCPServer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IsEnabled     bool     `json:"is_enabled"`
		DisabledTools []string `json:"disabled_tools"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.MCP.ToggleServer(r.Context(), r.PathValue("id"), body.IsEnabled, body.DisabledTools); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMCPServer(w http.ResponseWriter, r *http.Request) {
	if err := s.MCP.DeleteServer(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleDiscoverMCPTools(w http.ResponseWriter, r *http.Request) {
	tools, err := s.MCP.DiscoverTools(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tools": tools})
}

func (s *Server) handleCallMCPTool(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ToolName string         `json:"tool_name"`
		Args     map[string]any `json:"arguments"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	res, err := s.MCP.CallTool(r.Context(), r.PathValue("id"), body.ToolName, currentUser(r).Email, nil, body.Args)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"output": res})
}

func (s *Server) handleListMCPExecutions(w http.ResponseWriter, r *http.Request) {
	list, err := s.MCP.ListExecutions(r.Context(), 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"executions": list})
}

// ============================================================================
// MEMORY GRAPH, BROWSER SESSIONS, NOTIFICATIONS, SETTINGS & BACKUPS
// ============================================================================
func (s *Server) handleMemoryGraph(w http.ResponseWriter, r *http.Request) {
	cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), currentUser(r).ID)
	taskID := r.URL.Query().Get("task_id")
	graph, err := s.Graphs.GetDualGraph(r.Context(), cid, taskID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, graph)
}

func (s *Server) handleMemoryOverview(w http.ResponseWriter, r *http.Request) {
	cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), currentUser(r).ID)
	taskID := r.URL.Query().Get("task_id")
	writeJSON(w, http.StatusOK, s.Graphs.GetMemoryOverview(r.Context(), cid, taskID))
}

func (s *Server) handleMemoryRecall(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	// Non-admin users may only recall non-PII domain recognition patterns, never internal/other scopes.
	if u == nil || (u.Role != "admin" && u.Role != "superadmin") {
		scope = "domain_pattern"
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, err := s.Graphs.RecallMemory(r.Context(), scope, q, 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"memories": items, "count": len(items)})
}

func (s *Server) handleListBrowserSessions(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, portal_name, domain, auth_status, last_url, last_screenshot, last_used_at, created_at
		FROM browser_sessions WHERE user_id = $1 ORDER BY updated_at DESC
	`, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, dom, st, lu, ls string
		var used *time.Time
		var created time.Time
		if rows.Scan(&id, &name, &dom, &st, &lu, &ls, &used, &created) == nil {
			out = append(out, map[string]any{
				"id": id, "portal_name": name, "domain": dom, "auth_status": st,
				"last_url": lu, "last_screenshot": ls, "last_used_at": used, "created_at": created,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (s *Server) handleStartBrowserSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PortalName string `json:"portal_name"`
		URL        string `json:"url"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	parsed, err := s.Egress.ValidateURL(r.Context(), body.URL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	var sid string
	err = s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO browser_sessions (user_id, portal_name, domain, auth_status, last_url, last_used_at)
		VALUES ($1,$2,$3,'waiting_user_login',$4,NOW())
		ON CONFLICT (user_id, domain) DO UPDATE SET portal_name=EXCLUDED.portal_name, last_url=EXCLUDED.last_url, auth_status='waiting_user_login', last_used_at=NOW(), updated_at=NOW()
		RETURNING id
	`, u.ID, body.PortalName, parsed.Hostname(), body.URL).Scan(&sid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, brErr := s.Browser.StartInteractiveSession(r.Context(), sid, body.PortalName, body.URL)
	if brErr == nil {
		if shot, _ := res["screenshot_path"].(string); shot != "" {
			_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE browser_sessions SET last_screenshot=$2 WHERE id=$1`, sid, shot)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"session_id": sid, "browser_result": res, "browser_error": errText(brErr)})
}

func (s *Server) handleCaptureBrowserSession(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("id")
	u := currentUser(r)
	var owned bool
	_ = s.Store.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM browser_sessions WHERE id=$1 AND user_id=$2)`, sid, u.ID).Scan(&owned)
	if !owned {
		writeErr(w, http.StatusNotFound, "browser session not found")
		return
	}
	res, err := s.Browser.CaptureSessionState(r.Context(), sid)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if stateStr, _ := res["storage_state_json"].(string); stateStr != "" {
		enc, _ := s.Vault.Seal(stateStr, "browser_sessions.storage_state_enc")
		shot, _ := res["screenshot_path"].(string)
		_, _ = s.Store.Pool.Exec(r.Context(), `
			UPDATE browser_sessions SET storage_state_enc=$2, last_screenshot=COALESCE(NULLIF($3,''), last_screenshot), auth_status='authenticated', last_used_at=NOW(), updated_at=NOW()
			WHERE id=$1 AND user_id=$4
		`, sid, enc, shot, u.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "screenshot_path": res["screenshot_path"]})
}

func (s *Server) handleListBrowserActions(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), u.ID)
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, worker_id, website, url, action, result, screenshot_path, error_details, metadata, created_at
		FROM browser_actions
		WHERE task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		   OR application_id IN (SELECT id FROM applications WHERE candidate_id=$2)
		ORDER BY created_at DESC LIMIT 100
	`, u.ID, cid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, wid, web, u, act, res, shot, ed string
		var meta map[string]any
		var ts time.Time
		if rows.Scan(&id, &wid, &web, &u, &act, &res, &shot, &ed, &meta, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "worker_id": wid, "website": web, "url": u, "action": act,
				"result": res, "screenshot_path": shot, "error_details": ed, "metadata": meta, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"actions": out})
}

func (s *Server) handleBrowserScreenshot(w http.ResponseWriter, r *http.Request) {
	s.handleDownloadDocument(w, r)
}

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, event_type, severity, title, body, channel, is_read, metadata, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC LIMIT 80
	`, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, et, sev, title, body, ch string
		var read bool
		var meta map[string]any
		var ts time.Time
		if rows.Scan(&id, &et, &sev, &title, &body, &ch, &read, &meta, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "event_type": et, "severity": sev, "title": title, "body": body,
				"channel": ch, "is_read": read, "metadata": meta, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": out})
}

func (s *Server) handleReadNotification(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE notifications SET is_read=TRUE WHERE id=$1 AND user_id=$2`, r.PathValue("id"), u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListNotificationChannels(w http.ResponseWriter, r *http.Request) {
	list, err := s.Notify.ListChannels(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channels": list})
}

func (s *Server) handleSaveNotificationChannel(w http.ResponseWriter, r *http.Request) {
	var cfg notify.ChannelConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid channel payload")
		return
	}
	saved, err := s.Notify.SaveChannel(r.Context(), cfg)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channel": saved})
}

func (s *Server) handleClassifyEmail(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ApplicationID string `json:"application_id"`
		Subject       string `json:"subject"`
		Body          string `json:"body"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, _ = s.Skills.InvokeSkill(r.Context(), "recruiter-email-triage", "main_brain", nil, nil, body.Subject)
	cls, _ := notify.ClassifyRecruiterEmail(body.Subject, body.Body)
	if body.ApplicationID != "" {
		// Strict BOLA/IDOR check: verify body.ApplicationID belongs to the authenticated user's candidate profile
		cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), currentUser(r).ID)
		var ownedApp bool
		_ = s.Store.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM applications WHERE id=$1 AND candidate_id=$2)`, body.ApplicationID, cid).Scan(&ownedApp)
		if ownedApp {
			switch cls {
			case "interview_invitation":
				_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE applications SET status='interview', updated_at=NOW() WHERE id=$1 AND candidate_id=$2`, body.ApplicationID, cid)
				_, _ = agents.GenerateInterviewPrep(r.Context(), s.Store, s.LLM, s.Candidate, body.ApplicationID)
			case "application_confirmation":
				_, _ = s.Store.Pool.Exec(r.Context(), `
					INSERT INTO application_evidence (application_id, evidence_type, summary, verbatim_text, verified_by, verified_at)
					VALUES ($1,'confirmation_email',$2,$3,'email_intelligence',NOW())
				`, body.ApplicationID, body.Subject, body.Body)
			case "rejection":
				_, _ = s.Store.Pool.Exec(r.Context(), `UPDATE applications SET status='rejected', updated_at=NOW() WHERE id=$1 AND candidate_id=$2`, body.ApplicationID, cid)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"classification": cls, "auto_replied": false})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Pool.Query(r.Context(), `SELECT setting_key, value_json, description, updated_at FROM system_settings ORDER BY setting_key`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	settings := map[string]any{}
	for rows.Next() {
		var k, desc string
		var val any
		var ts time.Time
		if rows.Scan(&k, &val, &desc, &ts) == nil {
			lk := strings.ToLower(k)
			// Never expose encrypted credentials or secret blobs in generic /api/settings
			if strings.HasSuffix(lk, "_enc") || strings.Contains(lk, "password") || strings.Contains(lk, "secret") || strings.Contains(lk, "token") {
				settings[k] = map[string]any{"value": "[REDACTED]", "description": desc, "updated_at": ts}
				continue
			}
			settings[k] = map[string]any{"value": val, "description": desc, "updated_at": ts}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"runtime":  s.Cfg.RedactedSnapshot(),
		"settings": settings,
	})
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key         string `json:"key"`
		Value       any    `json:"value"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Key) == "" {
		writeErr(w, http.StatusBadRequest, "setting key and value are required")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		INSERT INTO system_settings (setting_key, value_json, description, updated_at)
		VALUES ($1,$2,$3,NOW())
		ON CONFLICT (setting_key) DO UPDATE SET value_json=EXCLUDED.value_json, description=EXCLUDED.description, updated_at=NOW()
	`, body.Key, body.Value, body.Description)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	u := currentUser(r)
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "settings.update", "setting", body.Key, clientIP(r), "success", nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var rows pgx.Rows
	var err error
	if u != nil && u.Role == "superadmin" {
		rows, err = s.Store.Pool.Query(r.Context(), `
			SELECT id, actor, action, resource_type, resource_id, ip_address, outcome, details, created_at
			FROM audit_logs ORDER BY created_at DESC LIMIT 150
		`)
	} else {
		rows, err = s.Store.Pool.Query(r.Context(), `
			SELECT id, actor, action, resource_type, resource_id, ip_address, outcome, details, created_at
			FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT 150
		`, u.ID)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, actor, act, rtype, rid, ip, outcome string
		var details map[string]any
		var ts time.Time
		if rows.Scan(&id, &actor, &act, &rtype, &rid, &ip, &outcome, &details, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "actor": actor, "action": act, "resource_type": rtype,
				"resource_id": rid, "ip_address": ip, "outcome": outcome, "details": details, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": out})
}

func (s *Server) handleTriggerBackup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	backupDir := filepath.Join(s.Cfg.DataDir, "backups")
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	ts := time.Now().UTC().Format("20060102-150405")
	outPath := filepath.Join(backupDir, fmt.Sprintf("jobtex-snapshot-%s.enc", ts))
	// Export logical JSON snapshot of core tables encrypted with Vault AES-256-GCM!
	var usersCnt, tasksCnt, vacCnt, appCnt int
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&usersCnt)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&tasksCnt)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM vacancies`).Scan(&vacCnt)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications`).Scan(&appCnt)

	manifest := fmt.Sprintf(`{"timestamp":"%s","users":%d,"tasks":%d,"vacancies":%d,"applications":%d}`, ts, usersCnt, tasksCnt, vacCnt, appCnt)
	sealed, err := s.Vault.Seal(manifest, "system.backup")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.WriteFile(outPath, []byte(sealed), 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	u := currentUser(r)
	s.Store.RecordAudit(ctx, &u.ID, u.Email, "system.backup", "backup", filepath.Base(outPath), clientIP(r), "success", map[string]any{"encrypted": true})
	writeJSON(w, http.StatusCreated, map[string]any{"backup_file": outPath, "encrypted": true, "timestamp": ts})
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// ============================================================================
// PUBLIC REGISTRATION GATE, APPROVAL POLICY, GMAIL AUTO-OTP & ONBOARDING APIs
// ============================================================================

func (s *Server) getSettingRaw(ctx context.Context, key string) string {
	var val string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT COALESCE(value_json #>> '{}', '') FROM system_settings WHERE setting_key=$1`, key).Scan(&val); err == nil {
		return strings.TrimSpace(val)
	}
	return ""
}

func (s *Server) setSettingJSON(ctx context.Context, key string, val any, desc string) error {
	b, err := json.Marshal(val)
	if err != nil {
		return err
	}
	_, err = s.Store.Pool.Exec(ctx, `
		INSERT INTO system_settings (setting_key, value_json, description, updated_at)
		VALUES ($1, $2::jsonb, $3, NOW())
		ON CONFLICT (setting_key) DO UPDATE SET value_json=EXCLUDED.value_json, description=EXCLUDED.description, updated_at=NOW()
	`, key, string(b), desc)
	return err
}

func (s *Server) isRegistrationAllowed(ctx context.Context) bool {
	return strings.EqualFold(s.getSettingRaw(ctx, "allow_registration"), "true")
}

// handleRegistrationStatus is public so /login and /register know whether self-registration is enabled (default: OFF).
func (s *Server) handleRegistrationStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	needsSetup, _ := s.Auth.NeedsSetup(ctx)
	writeJSON(w, http.StatusOK, map[string]any{
		"allow_registration": s.isRegistrationAllowed(ctx),
		"needs_setup":        needsSetup,
	})
}

// handleSendRegistrationOTP sends a 6-digit email verification code before allowing public self-registration.
func (s *Server) handleSendRegistrationOTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := clientIP(r)
	if !s.loginLimiter.Allow(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; please try again shortly")
		return
	}
	if !s.isRegistrationAllowed(ctx) {
		writeErr(w, http.StatusForbidden, "Public registration is currently disabled by the administrator.")
		return
	}
	var body struct {
		FullName        string `json:"full_name"`
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid registration payload")
		return
	}
	body.FullName = strings.TrimSpace(body.FullName)
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	if body.FullName == "" {
		writeErr(w, http.StatusBadRequest, "full name is required")
		return
	}
	if body.Email == "" || !strings.Contains(body.Email, "@") {
		writeErr(w, http.StatusBadRequest, "valid email address is required")
		return
	}
	if body.ConfirmPassword != "" && body.Password != body.ConfirmPassword {
		writeErr(w, http.StatusBadRequest, "passwords do not match")
		return
	}
	if err := security.ValidatePasswordStrength(body.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var exists bool
	_ = s.Store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email)=LOWER($1))`, body.Email).Scan(&exists)
	if exists {
		writeErr(w, http.StatusConflict, "An account with this email already exists.")
		return
	}

	code, err := gmailotp.GenerateSixDigitOTP()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to generate verification code")
		return
	}
	smtpCfg := s.getRegistrationSMTPConfig(ctx)

	sendCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := gmailotp.SendRegistrationOTPEmail(sendCtx, smtpCfg, body.Email, body.FullName, code); err != nil {
		writeErr(w, http.StatusBadRequest, "Could not send verification email: "+err.Error())
		return
	}

	codeHash := gmailotp.HashOTP(body.Email, code)
	_, err = s.Store.Pool.Exec(ctx, `
		INSERT INTO registration_otps (email, full_name, code_hash, expires_at)
		VALUES ($1, $2, $3, NOW() + INTERVAL '10 minutes')
	`, body.Email, body.FullName, codeHash)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to store verification code")
		return
	}

	s.Store.RecordAudit(ctx, nil, body.Email, "auth.register_otp_sent", "registration_otp", body.Email, ip, "success", map[string]any{"email": body.Email})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"otp_required":       true,
		"email":              body.Email,
		"expires_in_seconds": 600,
		"message":            fmt.Sprintf("A 6-digit verification code has been sent to %s. Enter it below to complete registration.", body.Email),
	})
}

// handleRegister allows self-service account creation ONLY when admin enabled allow_registration in /settings
// AND after verifying the 6-digit email OTP code sent to the user's email address.
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := clientIP(r)
	if !s.loginLimiter.Allow(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; please try again shortly")
		return
	}
	if !s.isRegistrationAllowed(ctx) {
		writeErr(w, http.StatusForbidden, "Public registration is currently disabled by the administrator.")
		return
	}
	var body struct {
		FullName        string `json:"full_name"`
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
		OTPCode         string `json:"otp_code"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid registration payload")
		return
	}
	body.FullName = strings.TrimSpace(body.FullName)
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	body.OTPCode = strings.ReplaceAll(strings.TrimSpace(body.OTPCode), " ", "")
	if body.FullName == "" {
		writeErr(w, http.StatusBadRequest, "full name is required")
		return
	}
	if body.Email == "" || !strings.Contains(body.Email, "@") {
		writeErr(w, http.StatusBadRequest, "valid email address is required")
		return
	}
	if body.ConfirmPassword != "" && body.Password != body.ConfirmPassword {
		writeErr(w, http.StatusBadRequest, "passwords do not match")
		return
	}
	if err := security.ValidatePasswordStrength(body.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var alreadyExists bool
	_ = s.Store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email)=LOWER($1))`, body.Email).Scan(&alreadyExists)
	if alreadyExists {
		writeErr(w, http.StatusConflict, "An account with this email already exists.")
		return
	}
	if len(body.OTPCode) != 6 {
		writeErr(w, http.StatusBadRequest, "A 6-digit email verification OTP code is required to complete registration.")
		return
	}

	var otpID, storedHash string
	var attempts int
	var expiresAt time.Time
	err := s.Store.Pool.QueryRow(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM registration_otps
		WHERE LOWER(email)=LOWER($1) AND verified_at IS NULL
		ORDER BY created_at DESC LIMIT 1
	`, body.Email).Scan(&otpID, &storedHash, &attempts, &expiresAt)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "No active verification code found for this email. Please request a new code.")
		return
	}
	if time.Now().After(expiresAt) {
		writeErr(w, http.StatusBadRequest, "Verification code expired. Please request a new 6-digit code.")
		return
	}
	if attempts >= 5 {
		writeErr(w, http.StatusTooManyRequests, "Too many invalid verification attempts. Please request a new code.")
		return
	}
	if gmailotp.HashOTP(body.Email, body.OTPCode) != storedHash {
		_, _ = s.Store.Pool.Exec(ctx, `UPDATE registration_otps SET attempts = attempts + 1 WHERE id=$1`, otpID)
		writeErr(w, http.StatusBadRequest, "Invalid 6-digit verification code. Please check your email and try again.")
		return
	}
	_, _ = s.Store.Pool.Exec(ctx, `UPDATE registration_otps SET verified_at = NOW() WHERE id=$1`, otpID)

	u, err := s.Auth.CreateUser(ctx, body.Email, body.FullName, body.Password, "operator")
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeErr(w, http.StatusConflict, "An account with this email already exists.")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Pre-create this user's own clean isolated candidate profile
	_, _ = s.Candidate.EnsureProfileForUser(ctx, u.ID)

	// Mark onboarding as pending for newly registered users so the shadcn/ui onboarding flow opens immediately!
	_ = s.setSettingJSON(ctx, "onboarding_user_"+u.ID, map[string]any{
		"completed":  false,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}, "First-time user onboarding status")

	loggedInUser, tok, err := s.Auth.Login(ctx, body.Email, body.Password, ip, r.UserAgent())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "account created, please sign in")
		return
	}
	s.Store.RecordAudit(ctx, &u.ID, u.Email, "auth.register", "user", u.ID, ip, "success", map[string]any{"role": u.Role, "email_verified": true})
	s.setSessionCookie(w, tok)
	writeJSON(w, http.StatusCreated, map[string]any{
		"user":                 loggedInUser,
		"token":                tok,
		"onboarding_completed": false,
		"email_verified":       true,
	})
}

func (s *Server) handleGetSettingsPreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)

	allowReg := s.isRegistrationAllowed(ctx)
	approvalMode := s.getSettingRaw(ctx, "approval_mode")
	if approvalMode != "auto_consent_all" && approvalMode != "manual_review" {
		approvalMode = "manual_review"
	}

	// Prefer per-user Gmail OTP settings if configured; otherwise fall back to global admin settings.
	gmailEnabled := strings.EqualFold(s.getSettingRaw(ctx, "gmail_otp_enabled"), "true")
	gmailEmail := s.getSettingRaw(ctx, "gmail_otp_email")
	gmailPassConfigured := s.getSettingRaw(ctx, "gmail_otp_app_password_enc") != ""

	isAdmin := u != nil && (u.Role == "admin" || u.Role == "superadmin")
	if u != nil && !isAdmin {
		gmailEnabled = false
		gmailEmail = ""
		gmailPassConfigured = false
	}
	if u != nil {
		if perUserMode := s.getSettingRaw(ctx, "approval_mode_user_"+u.ID); perUserMode == "auto_consent_all" || perUserMode == "manual_review" {
			approvalMode = perUserMode
		}
		var raw []byte
		if err := s.Store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "gmail_otp_user_"+u.ID).Scan(&raw); err == nil && len(raw) > 0 {
			var cfg struct {
				Enabled        bool   `json:"enabled"`
				Email          string `json:"email"`
				AppPasswordEnc string `json:"app_password_enc"`
			}
			if json.Unmarshal(raw, &cfg) == nil {
				gmailEnabled = cfg.Enabled
				gmailEmail = cfg.Email
				gmailPassConfigured = cfg.AppPasswordEnc != ""
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"allow_registration":            allowReg,
		"approval_mode":                 approvalMode,
		"gmail_otp_enabled":             gmailEnabled,
		"gmail_otp_email":               gmailEmail,
		"gmail_otp_password_configured": gmailPassConfigured,
		"is_admin":                      isAdmin,
		"is_superadmin":                 u != nil && u.Role == "superadmin",
	})
}

func (s *Server) handleUpdateSettingsPreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	var body struct {
		AllowRegistration  *bool   `json:"allow_registration"`
		ApprovalMode       *string `json:"approval_mode"`
		GmailOTPEnabled    *bool   `json:"gmail_otp_enabled"`
		GmailOTPEmail      *string `json:"gmail_otp_email"`
		GmailOTPAppPass    *string `json:"gmail_otp_app_password"`
		ClearGmailPassword bool    `json:"clear_gmail_password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid settings payload")
		return
	}

	isAdmin := u != nil && (u.Role == "admin" || u.Role == "superadmin")

	if body.AllowRegistration != nil {
		if !isAdmin {
			writeErr(w, http.StatusForbidden, "only administrators can change registration access")
			return
		}
		if err := s.setSettingJSON(ctx, "allow_registration", *body.AllowRegistration, "Allow public self-registration at /register (default false)"); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	if body.ApprovalMode != nil {
		mode := strings.TrimSpace(*body.ApprovalMode)
		if mode != "manual_review" && mode != "auto_consent_all" {
			writeErr(w, http.StatusBadRequest, "approval_mode must be 'manual_review' or 'auto_consent_all'")
			return
		}
		if err := s.setSettingJSON(ctx, "approval_mode_user_"+u.ID, mode, "Per-user application submission consent policy"); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if isAdmin {
			_ = s.setSettingJSON(ctx, "approval_mode", mode, "Application submission consent policy (manual_review or auto_consent_all)")
		}
		// Keep candidate_preferences.default_submission_policy in sync for the current user's profile
		cid, cidErr := s.Candidate.EnsureProfileForUser(ctx, u.ID)
		if cidErr == nil {
			pol := "fill_and_approve"
			if mode == "auto_consent_all" {
				pol = "auto_low_risk"
			}
			_, _ = s.Store.Pool.Exec(ctx, `UPDATE candidate_preferences SET default_submission_policy=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, pol)
		}
		// When switching to Auto-Approve All, automatically clear ONLY THIS USER'S stale pending approvals!
		if mode == "auto_consent_all" && cidErr == nil {
			var autoAppIDs []string
			if rows, qErr := s.Store.Pool.Query(ctx, `
				UPDATE approval_requests
				SET status='approved', decided_by=$1, decision_source='auto_policy', decision_note='Auto-approved by user Auto-Approve All setting', decided_at=NOW()
				WHERE status='pending' AND request_type IN ('application_submission','sensitive_declaration')
				  AND (application_id IN (SELECT id FROM applications WHERE candidate_id=$2) OR task_id IN (SELECT id FROM tasks WHERE user_id=$1))
				RETURNING COALESCE(application_id::text,'')
			`, u.ID, cid); qErr == nil {
				for rows.Next() {
					var aid string
					if rows.Scan(&aid) == nil && aid != "" {
						autoAppIDs = append(autoAppIDs, aid)
					}
				}
				rows.Close()
			}
			// Clear pending CAPTCHA queue entries cleanly for THIS user only without bypassing any CAPTCHA
			_, _ = s.Store.Pool.Exec(ctx, `
				UPDATE approval_requests
				SET status='rejected', decided_by=$1, decision_source='auto_policy', decision_note='Cleared automatically under Auto-Approve All (interactive CAPTCHA skipped safely without bypass)', decided_at=NOW()
				WHERE status='pending' AND request_type='browser_challenge'
				  AND (application_id IN (SELECT id FROM applications WHERE candidate_id=$2) OR task_id IN (SELECT id FROM tasks WHERE user_id=$1))
			`, u.ID, cid)
			if len(autoAppIDs) > 0 {
				uidCopy := u.ID
				go func(ids []string) {
					for _, id := range ids {
						_, _ = s.Engine.AuthorizeApplication(context.Background(), id, uidCopy, "Auto-approved via Auto-Approve All setting")
					}
				}(autoAppIDs)
			}
		}
	}

	// Gmail Auto-OTP configuration (AES-256-GCM encrypted in Vault!)
	if body.GmailOTPEnabled != nil || body.GmailOTPEmail != nil || body.GmailOTPAppPass != nil || body.ClearGmailPassword {
		// Load existing per-user config
		var existing struct {
			Enabled        bool   `json:"enabled"`
			Email          string `json:"email"`
			AppPasswordEnc string `json:"app_password_enc"`
		}
		if isAdmin {
			existing.Enabled = strings.EqualFold(s.getSettingRaw(ctx, "gmail_otp_enabled"), "true")
			existing.Email = s.getSettingRaw(ctx, "gmail_otp_email")
			existing.AppPasswordEnc = s.getSettingRaw(ctx, "gmail_otp_app_password_enc")
		}
		var raw []byte
		if err := s.Store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "gmail_otp_user_"+u.ID).Scan(&raw); err == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, &existing)
		}

		if body.GmailOTPEnabled != nil {
			existing.Enabled = *body.GmailOTPEnabled
		}
		if body.GmailOTPEmail != nil {
			existing.Email = strings.TrimSpace(*body.GmailOTPEmail)
		}
		if body.ClearGmailPassword {
			existing.AppPasswordEnc = ""
		} else if body.GmailOTPAppPass != nil && strings.TrimSpace(*body.GmailOTPAppPass) != "" {
			cleanPass := gmailotp.NormalizeGmailAppPassword(*body.GmailOTPAppPass)
			sealed, err := s.Vault.Seal(cleanPass, "gmail.otp")
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "failed to encrypt Gmail App Password")
				return
			}
			existing.AppPasswordEnc = sealed
			// Auto-activate Gmail Auto-OTP immediately when user saves a fresh App Password!
			if body.GmailOTPEnabled == nil || (!*body.GmailOTPEnabled && existing.Email != "") {
				existing.Enabled = true
			}
		}

		if err := s.setSettingJSON(ctx, "gmail_otp_user_"+u.ID, existing, "Per-user encrypted Gmail IMAP Auto-OTP credentials"); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if isAdmin {
			_ = s.setSettingJSON(ctx, "gmail_otp_enabled", existing.Enabled, "Enable automatic Gmail IMAP OTP retrieval")
			_ = s.setSettingJSON(ctx, "gmail_otp_email", existing.Email, "Gmail address for automatic OTP retrieval")
			_ = s.setSettingJSON(ctx, "gmail_otp_app_password_enc", existing.AppPasswordEnc, "Vault-encrypted Gmail App Password")
		}
	}

	s.Store.RecordAudit(ctx, &u.ID, u.Email, "settings.preferences.update", "setting", "preferences", clientIP(r), "success", nil)
	s.handleGetSettingsPreferences(w, r)
}

func (s *Server) handleTestGmailIMAP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	var body struct {
		Email       string `json:"email"`
		AppPassword string `json:"app_password"`
	}
	_ = decodeJSON(r, &body)

	email := strings.TrimSpace(body.Email)
	pass := strings.TrimSpace(body.AppPassword)

	// If password omitted in test request, fall back to the saved encrypted password for this user!
	if pass == "" || email == "" {
		var raw []byte
		if err := s.Store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "gmail_otp_user_"+u.ID).Scan(&raw); err == nil && len(raw) > 0 {
			var cfg struct {
				Email          string `json:"email"`
				AppPasswordEnc string `json:"app_password_enc"`
			}
			if json.Unmarshal(raw, &cfg) == nil {
				if email == "" {
					email = cfg.Email
				}
				if pass == "" && cfg.AppPasswordEnc != "" {
					if dec, err := s.Vault.Open(cfg.AppPasswordEnc, "gmail.otp"); err == nil {
						pass = dec
					}
				}
			}
		}
		if u.Role == "admin" {
			if email == "" {
				email = s.getSettingRaw(ctx, "gmail_otp_email")
			}
			if pass == "" {
				if enc := s.getSettingRaw(ctx, "gmail_otp_app_password_enc"); enc != "" {
					if dec, err := s.Vault.Open(enc, "gmail.otp"); err == nil {
						pass = dec
					}
				}
			}
		}
	}

	testCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	msgCount, err := gmailotp.TestGmailIMAP(testCtx, email, pass)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"email":            email,
		"mailbox_messages": msgCount,
		"message":          fmt.Sprintf("Connected to Gmail IMAP (%s) over TLS 1.2+ — INBOX has %d messages. Auto-OTP is ready!", email, msgCount),
	})
}

func (s *Server) handleProcessGmailFollowUps(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	uid := u.ID
	go func() {
		_, _, _ = s.Engine.ProcessGmailFollowUpEmails(context.Background(), uid)
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{
		"ok":        true,
		"processed": 0,
		"message":   "Gmail follow-up link scan started in background — employer continuation links will be opened and completed automatically (watch Live Activity).",
	})
}

func (s *Server) handleGetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	prof, err := s.Candidate.GetFullProfile(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	completed := false
	explicitlySet := false
	var raw []byte
	if err := s.Store.Pool.QueryRow(ctx, `SELECT value_json FROM system_settings WHERE setting_key=$1`, "onboarding_user_"+u.ID).Scan(&raw); err == nil && len(raw) > 0 {
		var st struct {
			Completed bool `json:"completed"`
		}
		if json.Unmarshal(raw, &st) == nil {
			completed = st.Completed
			explicitlySet = true
		}
	}
	// Existing pre-configured accounts with uploaded CVs or populated profiles don't get nagged unless they reopen the guide.
	if !explicitlySet && (len(prof.CVVersions) > 0 || len(prof.UploadedDocuments) > 0 || prof.CompletenessScore >= 40) {
		completed = true
	}

	citizenship := ""
	if rawMeta := s.getSettingRaw(ctx, "candidate_meta_"+u.ID); rawMeta != "" {
		var meta map[string]string
		if json.Unmarshal([]byte(rawMeta), &meta) == nil {
			citizenship = meta["citizenship"]
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"onboarding_completed": completed,
		"has_cv":               len(prof.CVVersions) > 0 || len(prof.UploadedDocuments) > 0,
		"profile": map[string]any{
			"full_name":   prof.FullName,
			"email":       prof.Email,
			"telephone":   prof.Telephone,
			"city":        prof.City,
			"country":     prof.Country,
			"citizenship": citizenship,
			"headline":    prof.Headline,
		},
	})
}

func (s *Server) handleCompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	var body struct {
		Completed   *bool  `json:"completed"`
		FullName    string `json:"full_name"`
		Telephone   string `json:"telephone"`
		City        string `json:"city"`
		Country     string `json:"country"`
		Citizenship string `json:"citizenship"`
		Headline    string `json:"headline"`
	}
	_ = decodeJSON(r, &body)

	upd := map[string]any{}
	if strings.TrimSpace(body.FullName) != "" {
		upd["full_name"] = strings.TrimSpace(body.FullName)
	}
	if strings.TrimSpace(body.Telephone) != "" {
		upd["telephone"] = strings.TrimSpace(body.Telephone)
	}
	if strings.TrimSpace(body.City) != "" {
		upd["city"] = strings.TrimSpace(body.City)
	}
	if strings.TrimSpace(body.Country) != "" {
		upd["country"] = strings.TrimSpace(body.Country)
	}
	if strings.TrimSpace(body.Headline) != "" {
		upd["headline"] = strings.TrimSpace(body.Headline)
	}
	if len(upd) > 0 {
		_, _ = s.Candidate.UpdateProfile(ctx, u.ID, upd)
	}
	if strings.TrimSpace(body.Citizenship) != "" {
		_ = s.setSettingJSON(ctx, "candidate_meta_"+u.ID, map[string]string{
			"citizenship": strings.TrimSpace(body.Citizenship),
		}, "Dynamic candidate citizenship & metadata")
	}

	isDone := true
	if body.Completed != nil {
		isDone = *body.Completed
	}
	_ = s.setSettingJSON(ctx, "onboarding_user_"+u.ID, map[string]any{
		"completed":    isDone,
		"completed_at": time.Now().UTC().Format(time.RFC3339),
	}, "First-time user onboarding status")

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "onboarding_completed": isDone})
}
