package server

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

// SeedDefaultTaskTemplates inserts reusable job-search campaign templates on startup.
func (s *Server) seedDefaultTaskTemplates(ctx context.Context) {
	templates := []struct {
		name, cat, desc, instr, titles, countries, portals string
		minMatch, target, conc                             int
	}{
		{
			"DACH Cybersecurity & Visa Sponsorship",
			"cybersecurity",
			"Discover Cloud Security, DevSecOps, and InfoSec roles across Germany, Austria, and Switzerland offering visa sponsorship.",
			"Find 100 Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer, and Security Architect positions in Germany, Austria, and Switzerland. Prioritize English-speaking teams offering visa sponsorship with >=70% CV match.",
			`["Cybersecurity Engineer","Cloud Security Engineer","DevSecOps Engineer","Security Architect"]`,
			`["Germany","Austria","Switzerland"]`,
			`["arbeitnow","greenhouse","remotive","smartrecruiters"]`,
			70, 50, 4,
		},
		{
			"EU Remote Security & Infrastructure",
			"remote",
			"Search global/European remote-first boards for Cloud Security, AppSec, and SOC roles.",
			"Find 50 remote Security Engineer, Application Security Engineer, and SOC Analyst positions open to European candidates.",
			`["Security Engineer","Application Security Engineer","SOC Analyst"]`,
			`["Europe","Germany","Netherlands","United Kingdom"]`,
			`["remotive","remoteok","greenhouse","lever"]`,
			65, 30, 3,
		},
		{
			"Custom Website Targeted Scan (Stellenanzeigen / Employer Lab)",
			"custom_url",
			"Inspect a specific user-supplied job portal or career page via Playwright browser discovery.",
			"Visit https://www.stellenanzeigen.de/ and find relevant cybersecurity jobs. Use my uploaded CV and LinkedIn profile to prepare tailored applications.",
			`["Cybersecurity Engineer","IT Security Engineer"]`,
			`["Germany"]`,
			`[]`,
			65, 20, 2,
		},
	}
	for _, t := range templates {
		_, _ = s.Store.Pool.Exec(ctx, `
			INSERT INTO task_templates (name, category, description, instruction, job_titles, countries, selected_portals, min_match_threshold, target_applications, worker_concurrency)
			VALUES ($1,$2,$3,$4,$5::jsonb,$6::jsonb,$7::jsonb,$8,$9,$10)
			ON CONFLICT (name) DO NOTHING
		`, t.name, t.cat, t.desc, t.instr, t.titles, t.countries, t.portals, t.minMatch, t.target, t.conc)
	}
}

// ============================================================================
// PER-INTENT INTERVENTION (PAUSE / CANCEL / RETRY / STEER)
// ============================================================================
func (s *Server) handleIntentAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := r.PathValue("id")
	intentID := r.PathValue("iid")
	action := r.PathValue("action")

	switch action {
	case "pause":
		_, err := s.Store.Pool.Exec(ctx, `UPDATE task_intents SET is_paused=TRUE, updated_at=NOW() WHERE id=$1 AND task_id=$2`, intentID, taskID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "intent_id": intentID, "is_paused": true})
	case "resume":
		_, err := s.Store.Pool.Exec(ctx, `UPDATE task_intents SET is_paused=FALSE, updated_at=NOW() WHERE id=$1 AND task_id=$2`, intentID, taskID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.Engine.WakeTask(taskID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "intent_id": intentID, "is_paused": false})
	case "cancel":
		_, err := s.Store.Pool.Exec(ctx, `UPDATE task_intents SET status='cancelled', updated_at=NOW() WHERE id=$1 AND task_id=$2`, intentID, taskID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "cancelled"})
	case "retry":
		_, err := s.Store.Pool.Exec(ctx, `UPDATE task_intents SET status='pending', retry_count=0, next_retry_at=NULL, error_message='', is_paused=FALSE, updated_at=NOW() WHERE id=$1 AND task_id=$2`, intentID, taskID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.Engine.WakeTask(taskID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "pending"})
	case "steer":
		var body struct {
			Note string `json:"note"`
		}
		if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Note) == "" {
			writeErr(w, http.StatusBadRequest, "steering note is required")
			return
		}
		entry := map[string]any{"by": currentUser(r).Email, "note": body.Note, "at": time.Now().UTC().Format(time.RFC3339)}
		rawEntry, _ := json.Marshal([]any{entry})
		_, err := s.Store.Pool.Exec(ctx, `
			UPDATE task_intents SET steer_notes = steer_notes || $3::jsonb, updated_at=NOW()
			WHERE id=$1 AND task_id=$2
		`, intentID, taskID, string(rawEntry))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.Engine.WakeTask(taskID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "steered": true})
	default:
		writeErr(w, http.StatusBadRequest, "unsupported intent action")
	}
}

// ============================================================================
// OPERATOR /btw SIDE QUESTIONS (Snapshot Q&A without disrupting running workers)
// ============================================================================
func (s *Server) handleListSideQuestions(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, question, answer, context_summary, model_used, status, created_at, answered_at
		FROM side_questions WHERE task_id=$1 ORDER BY created_at DESC LIMIT 50
	`, taskID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, q, a, csum, mod, st string
		var cAt time.Time
		var aAt *time.Time
		if rows.Scan(&id, &q, &a, &csum, &mod, &st, &cAt, &aAt) == nil {
			out = append(out, map[string]any{
				"id": id, "question": q, "answer": a, "context_summary": csum,
				"model_used": mod, "status": st, "created_at": cAt, "answered_at": aAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleAskSideQuestion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := r.PathValue("id")
	var body struct {
		Question string `json:"question"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Question) == "" {
		writeErr(w, http.StatusBadRequest, "question is required")
		return
	}
	if len(body.Question) > 4000 {
		writeErr(w, http.StatusBadRequest, "question exceeds 4000 characters")
		return
	}

	// Build immutable task context snapshot (vacancies, matches, applications, recent traces) without locking workers!
	var name, status, instr string
	var prog map[string]any
	if err := s.Store.Pool.QueryRow(ctx, `SELECT name, status, instruction, progress_summary FROM tasks WHERE id=$1`, taskID).Scan(&name, &status, &instr, &prog); err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	traces, _ := s.Graphs.SearchWorkerTraces(ctx, taskID, "", 12)
	var traceLines []string
	for _, tr := range traces {
		traceLines = append(traceLines, fmt.Sprintf("[%s] %s", tr["agent_role"], tr["message"]))
	}
	var appsCnt, subCnt, pendCnt int
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='submitted'), COUNT(*) FILTER (WHERE status='pending_approval') FROM applications WHERE task_id=$1`, taskID).Scan(&appsCnt, &subCnt, &pendCnt)

	ctxSummary := fmt.Sprintf("Task %q (%s): %d applications (%d submitted, %d pending approval). Objective: %s", name, status, appsCnt, subCnt, pendCnt, instr)
	modelUsed := "context-synthesizer"
	answer := fmt.Sprintf("%s\n\nRecent autonomous traces:\n- %s", ctxSummary, strings.Join(traceLines, "\n- "))

	if resp, err := s.LLM.Complete(ctx, llm.ChatRequest{
		AgentRole:    "main_brain",
		TaskID:       taskID,
		SystemPrompt: "Answer the operator's /btw side question concisely using ONLY the provided read-only task context snapshot. Do not issue tool calls.",
		Messages: []llm.ChatMessage{{
			Role:    "user",
			Content: fmt.Sprintf("Context Snapshot:\n%s\nTraces:\n%s\n\nOperator Question: %s", ctxSummary, security.WrapUntrusted("task_traces", strings.Join(traceLines, "\n")), body.Question),
		}},
	}); err == nil && strings.TrimSpace(resp.Content) != "" {
		answer = strings.TrimSpace(resp.Content)
		modelUsed = resp.ProviderName + "/" + resp.Model
	}

	u := currentUser(r)
	var id string
	err := s.Store.Pool.QueryRow(ctx, `
		INSERT INTO side_questions (task_id, user_id, question, answer, context_summary, model_used, status, answered_at)
		VALUES ($1,$2,$3,$4,$5,$6,'answered',NOW()) RETURNING id
	`, taskID, u.ID, body.Question, answer, ctxSummary, modelUsed).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": id, "question": body.Question, "answer": answer,
		"context_summary": ctxSummary, "model_used": modelUsed, "status": "answered",
	})
}

func (s *Server) handleClearSideQuestions(w http.ResponseWriter, r *http.Request) {
	_, _ = s.Store.Pool.Exec(r.Context(), `DELETE FROM side_questions WHERE task_id=$1`, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"cleared": true})
}

// ============================================================================
// EGRESS / NOISE GOVERNOR RUNTIME CONTROL
// ============================================================================
func (s *Server) handleGetEgressProfile(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Governor.Status())
}

func (s *Server) handleSetEgressProfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	p, err := s.Governor.SetProfile(body.Profile)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_, _ = s.Store.Pool.Exec(r.Context(), `
		INSERT INTO system_settings (setting_key, value_json, description, updated_at)
		VALUES ('egress_profile', to_jsonb($1::text), 'Outbound per-host portal rate pacing profile', NOW())
		ON CONFLICT (setting_key) DO UPDATE SET value_json=EXCLUDED.value_json, updated_at=NOW()
	`, p.Name)
	writeJSON(w, http.StatusOK, s.Governor.Status())
}

// ============================================================================
// LLM CALL RECORDS, TASK TEMPLATES, LIVE BACKEND LOGS & REPORT EXPORTS
// ============================================================================
func (s *Server) handleListLLMRecords(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	uid := ""
	if u != nil && u.Role != "superadmin" {
		uid = u.ID
	}
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, provider_name, provider_type, model_id, COALESCE(task_id::text,''), worker_id, agent_role,
		       LEFT(system_prompt, 400), LEFT(user_prompt, 800), LEFT(response_text, 1200),
		       tokens_in, tokens_out, cache_read_tokens, cache_write_tokens, cost_usd, latency_ms, success, error_message, created_at
		FROM llm_records
		WHERE ($1 = '' OR user_id::text = $1)
		ORDER BY created_at DESC LIMIT 80
	`, uid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, pn, pt, mid, tid, wid, role, sp, up, rt, errmsg string
		var tin, tout, cacheRead, cacheWrite int64
		var cost float64
		var lat int
		var ok bool
		var ts time.Time
		if rows.Scan(&id, &pn, &pt, &mid, &tid, &wid, &role, &sp, &up, &rt, &tin, &tout, &cacheRead, &cacheWrite, &cost, &lat, &ok, &errmsg, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "provider_name": pn, "provider_type": pt, "model_id": mid, "task_id": tid,
				"worker_id": wid, "agent_role": role, "system_prompt": sp, "user_prompt": up,
				"response_text": rt, "tokens_in": tin, "tokens_out": tout,
				"cache_read_tokens": cacheRead, "cache_write_tokens": cacheWrite,
				"cost_usd": cost, "latency_ms": lat, "success": ok, "error_message": errmsg, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": out})
}

func (s *Server) handleListTaskTemplates(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, name, category, description, instruction, job_titles, countries, selected_portals,
		       min_match_threshold, target_applications, worker_concurrency, submission_policy
		FROM task_templates ORDER BY created_at ASC
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, cat, desc, instr, pol string
		var titles, countries, ports []string
		var mm, target, conc int
		if rows.Scan(&id, &name, &cat, &desc, &instr, &titles, &countries, &ports, &mm, &target, &conc, &pol) == nil {
			out = append(out, map[string]any{
				"id": id, "name": name, "category": cat, "description": desc, "instruction": instr,
				"job_titles": titles, "countries": countries, "selected_portals": ports,
				"min_match_threshold": mm, "target_applications": target, "worker_concurrency": conc, "submission_policy": pol,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": out})
}

func (s *Server) handleCreateTaskTemplate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name               string   `json:"name"`
		Category           string   `json:"category"`
		Description        string   `json:"description"`
		Instruction        string   `json:"instruction"`
		JobTitles          []string `json:"job_titles"`
		Countries          []string `json:"countries"`
		SelectedPortals    []string `json:"selected_portals"`
		MinMatchThreshold  int      `json:"min_match_threshold"`
		TargetApplications int      `json:"target_applications"`
		WorkerConcurrency  int      `json:"worker_concurrency"`
		SubmissionPolicy   string   `json:"submission_policy"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Name) == "" || strings.TrimSpace(body.Instruction) == "" {
		writeErr(w, http.StatusBadRequest, "name and instruction are required")
		return
	}
	if body.Category == "" {
		body.Category = "custom"
	}
	if body.MinMatchThreshold <= 0 {
		body.MinMatchThreshold = 65
	}
	if body.TargetApplications <= 0 {
		body.TargetApplications = 20
	}
	if body.WorkerConcurrency <= 0 {
		body.WorkerConcurrency = 3
	}
	if body.SubmissionPolicy == "" {
		body.SubmissionPolicy = "fill_and_approve"
	}
	var id string
	err := s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO task_templates (name, category, description, instruction, job_titles, countries, selected_portals, min_match_threshold, target_applications, worker_concurrency, submission_policy)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id
	`, body.Name, body.Category, body.Description, body.Instruction, nonNilStrings(body.JobTitles),
		nonNilStrings(body.Countries), nonNilStrings(body.SelectedPortals), body.MinMatchThreshold,
		body.TargetApplications, body.WorkerConcurrency, body.SubmissionPolicy).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) handleDeleteTaskTemplate(w http.ResponseWriter, r *http.Request) {
	_, _ = s.Store.Pool.Exec(r.Context(), `DELETE FROM task_templates WHERE id=$1`, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleListLogs(w http.ResponseWriter, r *http.Request) {
	if s.LogSink == nil {
		writeJSON(w, http.StatusOK, map[string]any{"logs": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": s.LogSink.Recent(200)})
}

func (s *Server) handleLogStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok || s.LogSink == nil {
		writeErr(w, http.StatusInternalServerError, "log stream unavailable")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	for _, e := range s.LogSink.Recent(60) {
		b, _ := json.Marshal(e)
		fmt.Fprintf(w, "event: log\ndata: %s\n\n", b)
	}
	flusher.Flush()

	ch, unsub := s.LogSink.Subscribe()
	defer unsub()
	tk := time.NewTicker(20 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tk.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case e, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(e)
			fmt.Fprintf(w, "event: log\ndata: %s\n\n", b)
			flusher.Flush()
		}
	}
}

// handleExportReport generates a verifiable recruitment & application report in Markdown, CSV, or JSON.
func (s *Server) handleExportReport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "markdown"
	}
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT a.id, a.employer_name, a.position_title, a.country, a.source_portal, a.match_score,
		       a.status, a.application_reference, a.auditor_verdict, a.auditor_notes, a.application_url,
		       a.discovered_at, a.submitted_at
		FROM applications a ORDER BY a.updated_at DESC LIMIT 500
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type rowItem struct {
		ID         string     `json:"id"`
		Employer   string     `json:"employer"`
		Position   string     `json:"position"`
		Country    string     `json:"country"`
		Portal     string     `json:"source_portal"`
		MatchScore float64    `json:"match_score"`
		Status     string     `json:"status"`
		Reference  string     `json:"application_reference"`
		Verdict    string     `json:"auditor_verdict"`
		Notes      string     `json:"auditor_notes"`
		URL        string     `json:"application_url"`
		Discovered time.Time  `json:"discovered_at"`
		Submitted  *time.Time `json:"submitted_at,omitempty"`
	}
	items := []rowItem{}
	for rows.Next() {
		var it rowItem
		if rows.Scan(&it.ID, &it.Employer, &it.Position, &it.Country, &it.Portal, &it.MatchScore, &it.Status,
			&it.Reference, &it.Verdict, &it.Notes, &it.URL, &it.Discovered, &it.Submitted) == nil {
			items = append(items, it)
		}
	}

	ts := time.Now().UTC().Format("20060102-150405")
	switch format {
	case "json":
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=jobtex-report-%s.json", ts))
		writeJSON(w, http.StatusOK, map[string]any{"generated_at": time.Now().UTC(), "count": len(items), "applications": items})
	case "csv":
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		_ = cw.Write([]string{"ID", "Employer", "Position", "Country", "Portal", "MatchScore", "Status", "Reference", "AuditorVerdict", "URL", "SubmittedAt"})
		for _, it := range items {
			sub := ""
			if it.Submitted != nil {
				sub = it.Submitted.Format(time.RFC3339)
			}
			_ = cw.Write([]string{it.ID, it.Employer, it.Position, it.Country, it.Portal, fmt.Sprintf("%.1f", it.MatchScore), it.Status, it.Reference, it.Verdict, it.URL, sub})
		}
		cw.Flush()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=jobtex-report-%s.csv", ts))
		_, _ = w.Write(buf.Bytes())
	default:
		var sb strings.Builder
		fmt.Fprintf(&sb, "# Jobtex-Finder Recruitment & Application Verification Report\n\nGenerated: %s UTC · Total Applications: %d\n\n", time.Now().UTC().Format(time.RFC3339), len(items))
		sb.WriteString("| Employer | Position | Country | Match | Status | Reference | Auditor Verdict |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		for _, it := range items {
			ref := it.Reference
			if ref == "" {
				ref = "—"
			}
			fmt.Fprintf(&sb, "| %s | %s | %s | %.1f%% | `%s` | `%s` | %s |\n", it.Employer, it.Position, it.Country, it.MatchScore, it.Status, ref, it.Verdict)
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=jobtex-report-%s.md", ts))
		_, _ = w.Write([]byte(sb.String()))
	}
}
