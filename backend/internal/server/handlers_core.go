package server

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/agents"
	"github.com/jobtex-finder/backend/internal/matching"
	"github.com/jobtex-finder/backend/internal/portals"
)

func (s *Server) userTaskIDSet(ctx context.Context, userID string) map[string]bool {
	out := map[string]bool{}
	if rows, err := s.Store.Pool.Query(ctx, `SELECT id::text FROM tasks WHERE user_id=$1`, userID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var tid string
			if rows.Scan(&tid) == nil && tid != "" {
				out[tid] = true
			}
		}
	}
	return out
}

func (s *Server) filterEventsForUser(ctx context.Context, userID string, limit int) []agents.ActivityEvent {
	taskIDs := s.userTaskIDSet(ctx, userID)
	raw := s.Hub.Recent(limit * 3)
	out := make([]agents.ActivityEvent, 0, limit)
	for _, ev := range raw {
		if ev.TaskID != "" && taskIDs[ev.TaskID] {
			out = append(out, ev)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var discovered, analyzed, suitable, prepared, submitted, unsubmittedApps, pendingApprovals, failedApps, runningTasks, activeWorkers int
	var avgMatch float64

	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM vacancies v
		WHERE v.task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		   OR EXISTS (SELECT 1 FROM job_matches jm WHERE jm.vacancy_id = v.id AND jm.candidate_id=$2)
	`, u.ID, cid).Scan(&discovered)
	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM vacancies v
		WHERE v.status <> 'discovered'
		  AND (v.task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		       OR EXISTS (SELECT 1 FROM job_matches jm WHERE jm.vacancy_id = v.id AND jm.candidate_id=$2))
	`, u.ID, cid).Scan(&analyzed)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM job_matches WHERE candidate_id=$1 AND overall_score >= 65`, cid).Scan(&suitable)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE candidate_id=$1 AND status IN ('ready_for_review','pending_approval','submitting','submitted')`, cid).Scan(&prepared)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE candidate_id=$1 AND status='submitted'`, cid).Scan(&submitted)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE candidate_id=$1 AND status NOT IN ('submitted','withdrawn')`, cid).Scan(&unsubmittedApps)
	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM approval_requests ar
		WHERE ar.status='pending'
		  AND (
			ar.application_id IN (SELECT id FROM applications WHERE candidate_id=$1)
			OR ar.task_id IN (SELECT id FROM tasks WHERE user_id=$2)
			OR (ar.request_type='skill_install' AND $3 = 'admin')
		  )
	`, cid, u.ID, u.Role).Scan(&pendingApprovals)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE candidate_id=$1 AND status IN ('failed','submission_uncertain')`, cid).Scan(&failedApps)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COALESCE(ROUND(AVG(overall_score),1), 0) FROM job_matches WHERE candidate_id=$1`, cid).Scan(&avgMatch)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE user_id=$1 AND status='running'`, u.ID).Scan(&runningTasks)
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM workers WHERE status <> 'idle' AND current_task_id IN (SELECT id FROM tasks WHERE user_id=$1)`, u.ID).Scan(&activeWorkers)

	totalApps := submitted + unsubmittedApps
	submissionSuccessRate := 0.0
	if totalApps > 0 {
		submissionSuccessRate = math.Round(float64(submitted)/float64(totalApps)*1000) / 10
	}

	usage, _ := s.LLM.GetUsageSummary(ctx)
	llmQuota, _ := s.LLM.GetUserPlatformTokenQuota(ctx, u.ID)
	perf := agents.GetPerformanceIntelligenceForCandidate(ctx, s.Store, cid)

	// Score distribution histogram for Recharts (strictly scoped to current user's candidate profile)
	scoreBuckets := []map[string]any{}
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT tier, COUNT(*) FROM (
			SELECT CASE
				WHEN overall_score >= 85 THEN '85-100%'
				WHEN overall_score >= 70 THEN '70-84%'
				WHEN overall_score >= 55 THEN '55-69%'
				ELSE '<55%' END AS tier
			FROM job_matches
			WHERE candidate_id=$1
		) sub GROUP BY tier ORDER BY tier DESC
	`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var tier string
			var cnt int
			if rows.Scan(&tier, &cnt) == nil {
				scoreBuckets = append(scoreBuckets, map[string]any{"bucket": tier, "count": cnt})
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": map[string]any{
			"total_jobs_discovered":    discovered,
			"total_jobs_analyzed":      analyzed,
			"suitable_jobs":            suitable,
			"applications_prepared":    prepared,
			"applications_submitted":   submitted,
			"unsubmitted_applications": unsubmittedApps,
			"total_applications":       totalApps,
			"submission_success_rate":  submissionSuccessRate,
			"pending_approvals":        pendingApprovals,
			"failed_applications":      failedApps,
			"average_match_score":      avgMatch,
			"running_tasks":            runningTasks,
			"active_workers":           activeWorkers,
			"ai_tokens_used":           usage.TotalTokensIn + usage.TotalTokensOut,
			"estimated_ai_cost_usd":    usage.TotalCostUSD,
		},
		"llm_usage":     usage,
		"llm_quota":     llmQuota,
		"score_chart":   scoreBuckets,
		"performance":   perf,
		"recent_events": s.filterEventsForUser(ctx, u.ID, 15),
	})
}

// ============================================================================
// TASKS & AUTONOMOUS EXECUTION
// ============================================================================
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var body struct {
		Name               string   `json:"name"`
		Description        string   `json:"description"`
		Instruction        string   `json:"instruction"`
		JobTitles          []string `json:"job_titles"`
		Countries          []string `json:"countries"`
		Cities             []string `json:"cities"`
		WorkModes          []string `json:"work_modes"`
		MinSalaryEUR       int      `json:"min_salary_eur"`
		Languages          []string `json:"languages"`
		RequireVisa        bool     `json:"require_visa_sponsorship"`
		MinMatchThreshold  int      `json:"min_match_threshold"`
		TargetApplications int      `json:"target_applications"`
		UnlimitedTarget    bool     `json:"unlimited_target"`
		SubmissionPolicy   string   `json:"submission_policy"`
		WorkerConcurrency  int      `json:"worker_concurrency"`
		MaxTokenBudget     int64    `json:"max_token_budget"`
		MaxSpendUSD        float64  `json:"max_spend_usd"`
		MaxDurationMinutes int      `json:"max_duration_minutes"`
		LLMProfileChain    []string `json:"llm_profile_chain"`
		LLMRotate          bool     `json:"llm_rotate"`
		CustomURLs         []string `json:"custom_urls"`
		SelectedPortals    []string `json:"selected_portals"`
		SearchAllPortals   *bool    `json:"search_all_portals"`
		SearchWebPortals   *bool    `json:"search_web_portals"`
		ScheduleCron       string   `json:"schedule_cron"`
		AutoStart          bool     `json:"auto_start"`
		MaxAgeHours        int      `json:"max_age_hours"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid task payload")
		return
	}
	if strings.TrimSpace(body.Instruction) == "" {
		writeErr(w, http.StatusBadRequest, "job search goal is required")
		return
	}
	if ready, reason := s.checkCandidateReady(ctx, u.ID); !ready {
		writeErr(w, http.StatusBadRequest, reason)
		return
	}
	fullPrompt := strings.TrimSpace(body.Instruction)
	if d := strings.TrimSpace(body.Description); d != "" && !strings.Contains(strings.ToLower(fullPrompt), strings.ToLower(d)) {
		fullPrompt = fullPrompt + "\nContext: " + d
	}
	if body.SubmissionPolicy == "" {
		body.SubmissionPolicy = "auto_low_risk"
	}
	if body.WorkerConcurrency <= 0 {
		body.WorkerConcurrency = s.Cfg.DefaultWorkerCount
	}
	if body.MaxTokenBudget <= 0 {
		body.MaxTokenBudget = s.Cfg.DefaultMaxTokens
	}
	if body.MaxSpendUSD <= 0 {
		body.MaxSpendUSD = s.Cfg.DefaultMaxSpendUSD
	}
	if body.MaxDurationMinutes <= 0 {
		body.MaxDurationMinutes = 480
	}
	if body.TargetApplications <= 0 && !body.UnlimitedTarget {
		body.UnlimitedTarget = true
		body.TargetApplications = 0
	}

	// Goal Agent + prompt-goal-refiner skill converts NL goal + optional constraints into a fine-tuned StructuredGoal
	goal := agents.ParseGoal(ctx, s.LLM, fullPrompt, body.CustomURLs, body.SelectedPortals, body.TargetApplications, body.MinMatchThreshold)
	if len(body.JobTitles) > 0 {
		goal.JobCategories = body.JobTitles
	}
	if len(body.Countries) > 0 {
		goal.Countries = body.Countries
	}
	if len(body.Cities) > 0 {
		goal.Cities = body.Cities
	}
	if len(body.WorkModes) > 0 {
		goal.WorkModes = body.WorkModes
	}
	if body.MinSalaryEUR > 0 {
		goal.MinSalaryEUR = body.MinSalaryEUR
	}
	if len(body.Languages) > 0 {
		goal.Languages = body.Languages
	}
	if body.RequireVisa {
		goal.RequireVisa = true
	}
	if body.MaxAgeHours > 0 {
		goal.MaxAgeHours = body.MaxAgeHours
	}
	goal.UnlimitedTarget = body.UnlimitedTarget || goal.UnlimitedTarget
	if goal.UnlimitedTarget {
		goal.ApplicationTarget = 0
	}
	if body.SearchAllPortals != nil && !*body.SearchAllPortals && len(body.SelectedPortals) == 0 {
		goal.PermittedPortals = []string{}
	}
	if body.SearchWebPortals != nil {
		goal.SearchWebPortals = *body.SearchWebPortals
	} else {
		goal.SearchWebPortals = true
	}
	if strings.TrimSpace(body.Name) == "" {
		cLabel := "Global"
		if len(goal.Countries) > 0 {
			cLabel = strings.Join(goal.Countries, ", ")
		}
		ageTag := ""
		if goal.MaxAgeHours > 0 {
			ageTag = fmt.Sprintf(" (<=%dh)", goal.MaxAgeHours)
		}
		body.Name = fmt.Sprintf("%s Jobs%s", cLabel, ageTag)
	}

	var taskID string
	err = s.Store.Pool.QueryRow(ctx, `
		INSERT INTO tasks (
			user_id, candidate_id, name, instruction, status, submission_policy,
			target_applications, unlimited_target, worker_concurrency, max_token_budget,
			max_spend_usd, max_duration_minutes, llm_profile_chain, llm_rotate,
			custom_urls, selected_portals, schedule_cron
		) VALUES ($1,$2,$3,$4,'draft',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		RETURNING id
	`, u.ID, cid, body.Name, body.Instruction, body.SubmissionPolicy, goal.ApplicationTarget,
		body.UnlimitedTarget, body.WorkerConcurrency, body.MaxTokenBudget, body.MaxSpendUSD,
		body.MaxDurationMinutes, nonNilStrings(body.LLMProfileChain), body.LLMRotate,
		nonNilStrings(goal.CustomURLs), nonNilStrings(goal.PermittedPortals), body.ScheduleCron).Scan(&taskID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	_, _ = s.Store.Pool.Exec(ctx, `
		INSERT INTO task_goals (task_id, goal_type, structured_goal, missing_info, status)
		VALUES ($1, 'job_search', $2, $3, 'active')
	`, taskID, goal, nonNilStrings(goal.MissingInformation))

	s.Store.RecordAudit(ctx, &u.ID, u.Email, "task.create", "task", taskID, clientIP(r), "success", map[string]any{"name": body.Name})
	if body.AutoStart {
		_ = s.Engine.StartTask(ctx, taskID)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": taskID, "goal": goal})
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	archivedFilter := r.URL.Query().Get("archived")
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, name, instruction, status, submission_policy, target_applications, unlimited_target,
		       worker_concurrency, max_token_budget, max_spend_usd, tokens_used, spend_usd,
		       custom_urls, selected_portals, progress_summary, last_error, archived, category,
		       started_at, completed_at, created_at, updated_at
		FROM tasks
		WHERE user_id = $1 AND ($2 = '' OR archived = ($2 = 'true'))
		ORDER BY created_at DESC LIMIT 100
	`, u.ID, archivedFilter)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, instr, st, pol, lastErr, cat string
		var target, conc int
		var unlim, arch bool
		var maxTok, tokUsed int64
		var maxSpend, spend float64
		var urls, ports []string
		var prog map[string]any
		var startedAt, compAt *time.Time
		var createdAt, updatedAt time.Time
		if rows.Scan(&id, &name, &instr, &st, &pol, &target, &unlim, &conc, &maxTok, &maxSpend,
			&tokUsed, &spend, &urls, &ports, &prog, &lastErr, &arch, &cat, &startedAt, &compAt, &createdAt, &updatedAt) == nil {
			out = append(out, map[string]any{
				"id": id, "name": name, "instruction": instr, "status": st, "submission_policy": pol,
				"target_applications": target, "unlimited_target": unlim, "worker_concurrency": conc,
				"max_token_budget": maxTok, "max_spend_usd": maxSpend, "tokens_used": tokUsed, "spend_usd": spend,
				"custom_urls": urls, "selected_portals": ports, "progress_summary": prog, "last_error": lastErr,
				"archived": arch, "category": cat, "started_at": startedAt, "completed_at": compAt,
				"created_at": createdAt, "updated_at": updatedAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": out})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	id := r.PathValue("id")
	var name, instr, st, pol, lastErr, sched string
	var target, conc, maxDur int
	var unlim, rot bool
	var maxTok, tokUsed int64
	var maxSpend, spend float64
	var urls, ports, chain []string
	var prog, ckpt map[string]any
	var createdAt, updatedAt time.Time
	err := s.Store.Pool.QueryRow(ctx, `
		SELECT name, instruction, status, submission_policy, target_applications, unlimited_target,
		       worker_concurrency, max_token_budget, max_spend_usd, max_duration_minutes,
		       tokens_used, spend_usd, llm_profile_chain, llm_rotate, custom_urls, selected_portals,
		       schedule_cron, checkpoint_state, progress_summary, last_error, created_at, updated_at
		FROM tasks WHERE id=$1 AND user_id=$2
	`, id, u.ID).Scan(&name, &instr, &st, &pol, &target, &unlim, &conc, &maxTok, &maxSpend, &maxDur,
		&tokUsed, &spend, &chain, &rot, &urls, &ports, &sched, &ckpt, &prog, &lastErr, &createdAt, &updatedAt)
	if err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}

	var goal any
	_ = s.Store.Pool.QueryRow(ctx, `SELECT structured_goal FROM task_goals WHERE task_id=$1 LIMIT 1`, id).Scan(&goal)
	var todoItems any
	_ = s.Store.Pool.QueryRow(ctx, `SELECT items FROM task_todolists WHERE task_id=$1`, id).Scan(&todoItems)

	intents := []map[string]any{}
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, intent_type, worker_role, title, status, is_paused, COALESCE(steer_notes, '[]'::jsonb), claimed_by, retry_count, result, error_message, created_at, completed_at
		FROM task_intents WHERE task_id=$1 ORDER BY created_at DESC LIMIT 100
	`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var iid, itype, wrole, title, ist, cby, ierr string
			var isPaused bool
			var steerNotes []map[string]any
			var ret int
			var ires map[string]any
			var cAt time.Time
			var dAt *time.Time
			if rows.Scan(&iid, &itype, &wrole, &title, &ist, &isPaused, &steerNotes, &cby, &ret, &ires, &ierr, &cAt, &dAt) == nil {
				if steerNotes == nil {
					steerNotes = []map[string]any{}
				}
				intents = append(intents, map[string]any{
					"id": iid, "intent_type": itype, "worker_role": wrole, "title": title,
					"status": ist, "is_paused": isPaused, "steer_notes": steerNotes, "claimed_by": cby,
					"retry_count": ret, "result": ires, "error_message": ierr,
					"created_at": cAt, "completed_at": dAt,
				})
			}
		}
	}
	traces, _ := s.Graphs.SearchWorkerTraces(ctx, id, "", 50)
	checkpoints := []map[string]any{}
	if cpRows, cpErr := s.Store.Pool.Query(ctx, `
		SELECT scope_type, scope_id, stage, status, last_error, attempt_count, retry_after, state_json, updated_at
		FROM execution_checkpoints WHERE task_id=$1 ORDER BY updated_at DESC LIMIT 40
	`, id); cpErr == nil {
		defer cpRows.Close()
		for cpRows.Next() {
			var stype, sid, stage, st, lerr string
			var attempts int
			var retryAt *time.Time
			var sjson map[string]any
			var uAt time.Time
			if cpRows.Scan(&stype, &sid, &stage, &st, &lerr, &attempts, &retryAt, &sjson, &uAt) == nil {
				checkpoints = append(checkpoints, map[string]any{
					"scope_type": stype, "scope_id": sid, "stage": stage, "status": st,
					"last_error": lerr, "attempt_count": attempts, "retry_after": retryAt,
					"state": sjson, "updated_at": uAt,
				})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"task": map[string]any{
			"id": id, "name": name, "instruction": instr, "status": st, "submission_policy": pol,
			"target_applications": target, "unlimited_target": unlim, "worker_concurrency": conc,
			"max_token_budget": maxTok, "max_spend_usd": maxSpend, "max_duration_minutes": maxDur,
			"tokens_used": tokUsed, "spend_usd": spend, "llm_profile_chain": chain, "llm_rotate": rot,
			"custom_urls": urls, "selected_portals": ports, "schedule_cron": sched,
			"checkpoint_state": ckpt, "progress_summary": prog, "last_error": lastErr,
			"created_at": createdAt, "updated_at": updatedAt,
		},
		"goal":        goal,
		"todo":        todoItems,
		"intents":     intents,
		"traces":      traces,
		"checkpoints": checkpoints,
	})
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Name               string   `json:"name"`
		Instruction        string   `json:"instruction"`
		SubmissionPolicy   string   `json:"submission_policy"`
		TargetApplications int      `json:"target_applications"`
		WorkerConcurrency  int      `json:"worker_concurrency"`
		MaxTokenBudget     int64    `json:"max_token_budget"`
		MaxSpendUSD        float64  `json:"max_spend_usd"`
		LLMProfileChain    []string `json:"llm_profile_chain"`
		LLMRotate          *bool    `json:"llm_rotate"`
		CustomURLs         []string `json:"custom_urls"`
		SelectedPortals    []string `json:"selected_portals"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		UPDATE tasks SET
			name = COALESCE(NULLIF($2,''), name),
			instruction = COALESCE(NULLIF($3,''), instruction),
			submission_policy = COALESCE(NULLIF($4,''), submission_policy),
			target_applications = CASE WHEN $5 > 0 THEN $5 ELSE target_applications END,
			worker_concurrency = CASE WHEN $6 > 0 THEN $6 ELSE worker_concurrency END,
			max_token_budget = CASE WHEN $7 > 0 THEN $7 ELSE max_token_budget END,
			max_spend_usd = CASE WHEN $8 > 0 THEN $8 ELSE max_spend_usd END,
			llm_profile_chain = CASE WHEN $9::jsonb IS NOT NULL THEN $9::jsonb ELSE llm_profile_chain END,
			llm_rotate = COALESCE($10, llm_rotate),
			custom_urls = CASE WHEN $11::jsonb IS NOT NULL THEN $11::jsonb ELSE custom_urls END,
			selected_portals = CASE WHEN $12::jsonb IS NOT NULL THEN $12::jsonb ELSE selected_portals END,
			updated_at = NOW()
		WHERE id=$1 AND user_id=$13
	`, id, body.Name, body.Instruction, body.SubmissionPolicy, body.TargetApplications, body.WorkerConcurrency,
		body.MaxTokenBudget, body.MaxSpendUSD, body.LLMProfileChain, body.LLMRotate, body.CustomURLs, body.SelectedPortals, currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (s *Server) assertTaskOwner(r *http.Request, taskID string) bool {
	var ok bool
	_ = s.Store.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1 AND user_id=$2)`, taskID, currentUser(r).ID).Scan(&ok)
	return ok
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.assertTaskOwner(r, id) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	_ = s.Engine.CancelTask(r.Context(), id)
	_, err := s.Store.Pool.Exec(r.Context(), `DELETE FROM tasks WHERE id=$1 AND user_id=$2`, id, currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleStartTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.assertTaskOwner(r, id) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	if u := currentUser(r); u != nil {
		if ready, reason := s.checkCandidateReady(r.Context(), u.ID); !ready {
			writeErr(w, http.StatusBadRequest, reason)
			return
		}
	}
	if err := s.Engine.StartTask(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "running", "id": id})
}

func (s *Server) handlePauseTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.assertTaskOwner(r, id) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	if err := s.Engine.PauseTask(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "paused", "id": id})
}

func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.assertTaskOwner(r, id) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	if err := s.Engine.CancelTask(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "cancelled", "id": id})
}

// ============================================================================
// AGENTS & TRACES
// ============================================================================
func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Core logical agents + live worker records from DB
	coreAgents := []map[string]any{
		{"id": "main-brain", "role": "main_brain", "name": "Main Brain Coordinator", "status": "idle", "description": "Central intelligence, candidate context, budgets, conflict resolution, and completion evaluation."},
		{"id": "goal-agent", "role": "goal_agent", "name": "Goal Agent", "status": "idle", "description": "Converts natural language instructions into structured job-search goals and constraints."},
		{"id": "planner-agent", "role": "planner", "name": "Planner Agent", "status": "idle", "description": "Sole intent authority generating deduplicated dependency-ordered work from dual graphs."},
		{"id": "auditor-agent", "role": "auditor", "name": "Auditor Agent", "status": "idle", "description": "Independent truthfulness, duplicate prevention, and submission evidence verifier."},
	}
	var runningCount int
	_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status='running'`).Scan(&runningCount)
	if runningCount > 0 {
		coreAgents[0]["status"] = "planning"
		coreAgents[2]["status"] = "planning"
	}

	activeOnly := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("active")), "true")
	workers := []map[string]any{}
	activeCount := 0
	query := `
		SELECT w.id, w.role, w.status,
		       COALESCE(w.current_task_id::text,''),
		       COALESCE(t.name,''),
		       COALESCE(w.current_intent::text,''),
		       COALESCE(ti.title,''),
		       COALESCE(ti.intent_type,''),
		       COALESCE(lt.message,''),
		       COALESCE(lt.event_type,''),
		       w.llm_provider, w.tokens_used, w.last_heartbeat
		FROM workers w
		LEFT JOIN tasks t ON t.id = w.current_task_id
		LEFT JOIN task_intents ti ON ti.id = w.current_intent
		LEFT JOIN LATERAL (
			SELECT message, event_type FROM worker_traces
			WHERE worker_id = w.id
			ORDER BY created_at DESC LIMIT 1
		) lt ON TRUE
	`
	if activeOnly {
		query += ` WHERE w.status <> 'idle' `
	}
	query += ` ORDER BY CASE WHEN w.status <> 'idle' THEN 0 ELSE 1 END, w.last_heartbeat DESC LIMIT 80`
	if rows, err := s.Store.Pool.Query(ctx, query); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, role, st, tid, tname, iid, ititle, itype, latestMsg, latestEvt, prov string
			var toks int64
			var hb time.Time
			if rows.Scan(&id, &role, &st, &tid, &tname, &iid, &ititle, &itype, &latestMsg, &latestEvt, &prov, &toks, &hb) == nil {
				isActive := st != "idle"
				if isActive {
					activeCount++
				}
				workers = append(workers, map[string]any{
					"id": id, "role": role, "status": st, "is_active": isActive,
					"current_task_id": tid, "task_name": tname,
					"current_intent": iid, "intent_title": ititle, "intent_type": itype,
					"latest_activity": latestMsg, "latest_event_type": latestEvt,
					"llm_provider": prov, "tokens_used": toks, "last_heartbeat": hb,
				})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"core_agents": coreAgents, "workers": workers, "active_count": activeCount})
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var role, st, prov string
	var toks int64
	var hb time.Time
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT role, status, llm_provider, tokens_used, last_heartbeat FROM workers WHERE id=$1`, id).Scan(&role, &st, &prov, &toks, &hb)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": "idle"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "role": role, "status": st, "llm_provider": prov, "tokens_used": toks, "last_heartbeat": hb})
}

func (s *Server) handleAgentTraces(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, task_id, worker_id, agent_role, event_type, message, data, created_at
		FROM worker_traces WHERE worker_id=$1 OR agent_role=$1 ORDER BY created_at DESC LIMIT 100
	`, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var tid, tkid, wid, role, ev, msg string
		var data map[string]any
		var ts time.Time
		if rows.Scan(&tid, &tkid, &wid, &role, &ev, &msg, &data, &ts) == nil {
			out = append(out, map[string]any{"id": tid, "task_id": tkid, "worker_id": wid, "agent_role": role, "event_type": ev, "message": msg, "data": data, "created_at": ts})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"traces": out})
}

func (s *Server) handleSearchTraces(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimSpace(r.URL.Query().Get("task_id"))
	if taskID == "" || !s.assertTaskOwner(r, taskID) {
		writeJSON(w, http.StatusOK, map[string]any{"traces": []any{}})
		return
	}
	q := r.URL.Query().Get("q")
	traces, err := s.Graphs.SearchWorkerTraces(r.Context(), taskID, q, 60)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"traces": traces})
}

func (s *Server) handleRecentEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"events": s.filterEventsForUser(r.Context(), currentUser(r).ID, 100)})
}

// ============================================================================
// JOBS / VACANCIES & MATCHING
// ============================================================================
func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	country := strings.TrimSpace(r.URL.Query().Get("country"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	minScore, _ := strconv.ParseFloat(r.URL.Query().Get("min_score"), 64)

	rows, err := s.Store.Pool.Query(ctx, `
		SELECT v.id, v.title, v.employer_name, v.location, v.country, v.work_mode, v.employment_type,
		       v.salary_min, v.salary_max, v.salary_currency, v.required_skills, v.preferred_skills,
		       v.visa_sponsorship, v.application_url, v.source_url, v.status, v.discovered_at,
		       COALESCE(jp.name, 'Direct / Custom'),
		       COALESCE(jm.overall_score, 0), COALESCE(jm.suitability_tier, 'unrated'),
		       COALESCE(jm.salary_fit_note, ''), COALESCE(jm.visa_fit_note, ''), COALESCE(jm.recommendation, '')
		FROM vacancies v
		LEFT JOIN job_portals jp ON jp.id = v.portal_id
		LEFT JOIN LATERAL (
			SELECT overall_score, suitability_tier, salary_fit_note, visa_fit_note, recommendation
			FROM job_matches WHERE vacancy_id = v.id AND candidate_id = $6 ORDER BY updated_at DESC LIMIT 1
		) jm ON TRUE
		WHERE (v.task_id IN (SELECT id FROM tasks WHERE user_id = $5) OR EXISTS (SELECT 1 FROM job_matches jm2 WHERE jm2.vacancy_id = v.id AND jm2.candidate_id = $6))
		  AND ($1 = '' OR v.title ILIKE '%' || $1 || '%' OR v.employer_name ILIKE '%' || $1 || '%' OR v.description_raw ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR v.country ILIKE '%' || $2 || '%')
		  AND ($3 = '' OR v.status = $3)
		  AND ($4 <= 0 OR COALESCE(jm.overall_score, 0) >= $4)
		ORDER BY COALESCE(jm.overall_score, 0) DESC, v.discovered_at DESC
		LIMIT 200
	`, q, country, status, minScore, u.ID, cid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, title, emp, loc, ctry, wm, etype, scurr, appURL, srcURL, st, portal, tier, sfit, vfit, rec string
		var smin, smax *int
		var reqSk, prefSk []string
		var visa *bool
		var disc time.Time
		var score float64
		if rows.Scan(&id, &title, &emp, &loc, &ctry, &wm, &etype, &smin, &smax, &scurr, &reqSk, &prefSk,
			&visa, &appURL, &srcURL, &st, &disc, &portal, &score, &tier, &sfit, &vfit, &rec) == nil {
			out = append(out, map[string]any{
				"id": id, "title": title, "employer_name": emp, "location": loc, "country": ctry,
				"work_mode": wm, "employment_type": etype, "salary_min": smin, "salary_max": smax,
				"salary_currency": scurr, "required_skills": reqSk, "preferred_skills": prefSk,
				"visa_sponsorship": visa, "application_url": appURL, "source_url": srcURL,
				"status": st, "discovered_at": disc, "source_portal": portal,
				"match_score": score, "suitability_tier": tier, "salary_fit_note": sfit,
				"visa_fit_note": vfit, "recommendation": rec,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out})
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	var title, emp, loc, ctry, wm, etype, desc, appURL, srcURL, st string
	var reqSk, prefSk, langs []string
	var visa *bool
	err := s.Store.Pool.QueryRow(ctx, `
		SELECT title, employer_name, location, country, work_mode, employment_type, description_raw,
		       required_skills, preferred_skills, languages_required, visa_sponsorship, application_url, source_url, status
		FROM vacancies WHERE id=$1
	`, id).Scan(&title, &emp, &loc, &ctry, &wm, &etype, &desc, &reqSk, &prefSk, &langs, &visa, &appURL, &srcURL, &st)
	if err != nil {
		writeErr(w, http.StatusNotFound, "vacancy not found")
		return
	}
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	var matchObj map[string]any
	var score float64
	var comp map[string]float64
	var strong, missM, missP, trans, conc []string
	var rec, tier, sfit, vfit string
	if s.Store.Pool.QueryRow(ctx, `
		SELECT overall_score, component_scores, strong_matches, missing_mandatory, missing_preferred,
		       transferable_skills, concerns, recommendation, suitability_tier, salary_fit_note, visa_fit_note
		FROM job_matches WHERE vacancy_id=$1 AND candidate_id=$2 ORDER BY updated_at DESC LIMIT 1
	`, id, cid).Scan(&score, &comp, &strong, &missM, &missP, &trans, &conc, &rec, &tier, &sfit, &vfit) == nil {
		matchObj = map[string]any{
			"overall_score": score, "component_scores": comp, "strong_matches": strong,
			"missing_mandatory": missM, "missing_preferred": missP, "transferable_skills": trans,
			"concerns": conc, "recommendation": rec, "suitability_tier": tier,
			"salary_fit_note": sfit, "visa_fit_note": vfit,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"job": map[string]any{
			"id": id, "title": title, "employer_name": emp, "location": loc, "country": ctry,
			"work_mode": wm, "employment_type": etype, "description": desc, "required_skills": reqSk,
			"preferred_skills": prefSk, "languages_required": langs, "visa_sponsorship": visa,
			"application_url": appURL, "source_url": srcURL, "status": st,
		},
		"match": matchObj,
	})
}

func (s *Server) handleSearchJobs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	var body struct {
		AdapterKey string   `json:"adapter_key"`
		CustomURL  string   `json:"custom_url"`
		Keywords   []string `json:"keywords"`
		Countries  []string `json:"countries"`
		Limit      int      `json:"limit"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid search request")
		return
	}
	var saved []map[string]any
	var err error
	if strings.TrimSpace(body.CustomURL) != "" {
		saved, err = s.Portals.DiscoverFromCustomURL(ctx, body.CustomURL, body.Keywords, nil, cid, body.Limit)
	} else {
		key := body.AdapterKey
		if key == "" {
			key = "arbeitnow"
		}
		saved, err = s.Portals.SearchAcrossAdapter(ctx, key, nil, cid, portals.SearchQuery{
			Keywords: body.Keywords, Countries: body.Countries, Limit: body.Limit,
		})
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"discovered": saved, "count": len(saved)})
}

func (s *Server) handleAnalyzeJob(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, err := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	prof, err := s.Candidate.GetFullProfileByID(ctx, cid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	vid := r.PathValue("id")
	var vac matching.VacancyInput
	err = s.Store.Pool.QueryRow(ctx, `
		SELECT id, title, employer_name, location, country, work_mode, employment_type, seniority,
		       salary_min, salary_max, salary_currency, description_raw, required_skills, preferred_skills,
		       languages_required, visa_sponsorship, relocation_support
		FROM vacancies WHERE id=$1
	`, vid).Scan(&vac.ID, &vac.Title, &vac.EmployerName, &vac.Location, &vac.Country, &vac.WorkMode,
		&vac.EmploymentType, &vac.Seniority, &vac.SalaryMin, &vac.SalaryMax, &vac.SalaryCurrency,
		&vac.Description, &vac.RequiredSkills, &vac.PreferredSkills, &vac.LanguagesRequired,
		&vac.VisaSponsorship, &vac.RelocationSupport)
	if err != nil {
		writeErr(w, http.StatusNotFound, "vacancy not found")
		return
	}
	res := matching.Evaluate(prof, vac, matching.DefaultWeights())
	if err := matching.SaveMatch(ctx, s.Store, res); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"match": res})
}

// ============================================================================
// CANDIDATE, CV, LINKEDIN & RECONCILIATION
// ============================================================================
// checkCandidateReady verifies the user has uploaded a CV, linked LinkedIn, or filled in core CV profile details
// before allowing job-search tasks or search directives to start.
func (s *Server) checkCandidateReady(ctx context.Context, userID string) (bool, string) {
	const missingMsg = "Please upload your CV, link your LinkedIn profile, or fill in your candidate profile details in Candidate & LinkedIn (/candidate) before starting a job search."
	var cid, linkedinURL, headline, summary string
	if err := s.Store.Pool.QueryRow(ctx, `
		SELECT id, COALESCE(linkedin_url,''), COALESCE(headline,''), COALESCE(professional_summary,'')
		FROM candidate_profiles WHERE user_id=$1
	`, userID).Scan(&cid, &linkedinURL, &headline, &summary); err != nil || cid == "" {
		return false, missingMsg
	}
	if strings.TrimSpace(linkedinURL) != "" || strings.TrimSpace(headline) != "" || strings.TrimSpace(summary) != "" {
		return true, ""
	}
	var hasData int
	_ = s.Store.Pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM cv_versions WHERE candidate_id=$1) +
			(SELECT COUNT(*) FROM linkedin_profiles WHERE candidate_id=$1) +
			(SELECT COUNT(*) FROM candidate_skills WHERE candidate_id=$1) +
			(SELECT COUNT(*) FROM candidate_experience WHERE candidate_id=$1) +
			(SELECT COUNT(*) FROM candidate_education WHERE candidate_id=$1)
	`, cid).Scan(&hasData)
	if hasData > 0 {
		return true, ""
	}
	return false, missingMsg
}

func (s *Server) handleGetCandidate(w http.ResponseWriter, r *http.Request) {
	prof, err := s.Candidate.GetFullProfile(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	ready, readyMsg := s.checkCandidateReady(r.Context(), currentUser(r).ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"profile":               prof,
		"profile_ready":         ready,
		"profile_ready_message": readyMsg,
	})
}

func (s *Server) handleUpdateCandidate(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	prof, err := s.Candidate.UpdateProfile(r.Context(), currentUser(r).ID, body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": prof})
}

func (s *Server) handleDeduplicateCandidate(w http.ResponseWriter, r *http.Request) {
	report, err := s.Candidate.DeduplicateProfile(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	prof, _ := s.Candidate.GetFullProfile(r.Context(), currentUser(r).ID)
	writeJSON(w, http.StatusOK, map[string]any{"report": report, "profile": prof})
}

func (s *Server) handleUploadCV(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(s.Cfg.MaxUploadBytes); err != nil {
		writeErr(w, http.StatusBadRequest, "multipart upload error: "+err.Error())
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "missing multipart 'file' field")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, s.Cfg.MaxUploadBytes+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	doc, parsed, err := s.Candidate.UploadCV(r.Context(), currentUser(r).ID, hdr.Filename, data)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"document": doc, "extracted": parsed})
}

func (s *Server) handleListCVs(w http.ResponseWriter, r *http.Request) {
	prof, err := s.Candidate.GetFullProfile(r.Context(), currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cv_versions": prof.CVVersions, "uploaded_documents": prof.UploadedDocuments})
}

func (s *Server) handleGenerateCV(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cid, err := s.Candidate.EnsureProfileForUser(ctx, currentUser(r).ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var body struct {
		RoleFocus   string  `json:"role_focus"`
		Language    string  `json:"language"`
		Template    string  `json:"template"`
		VacancyID   *string `json:"vacancy_id"`
		VacancyDesc string  `json:"vacancy_description"`
	}
	_ = decodeJSON(r, &body)
	var vacTitle, vacDesc string
	if body.VacancyID != nil && *body.VacancyID != "" {
		_ = s.Store.Pool.QueryRow(ctx, `SELECT title, description_raw FROM vacancies WHERE id=$1`, *body.VacancyID).Scan(&vacTitle, &vacDesc)
	}
	if body.VacancyDesc != "" {
		vacDesc = body.VacancyDesc
	}
	cv, err := s.Candidate.GenerateMasterCV(ctx, cid, body.RoleFocus, body.Language, body.Template, body.VacancyID, vacTitle, vacDesc)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"cv_version": cv})
}

func (s *Server) handleConnectLinkedIn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProfileURL string `json:"profile_url"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	rec, err := s.Candidate.ConnectLinkedInURL(r.Context(), currentUser(r).ID, body.ProfileURL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"linkedin": rec})
}

func (s *Server) handleGenerateCVFromLinkedIn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProfileURL string `json:"profile_url"`
		RoleFocus  string `json:"role_focus"`
		Language   string `json:"language"`
		Template   string `json:"template"`
	}
	_ = decodeJSON(r, &body)
	cv, li, qaOK, qaIssues, err := s.Candidate.GenerateFullCVFromLinkedIn(r.Context(), currentUser(r).ID, body.ProfileURL, body.RoleFocus, body.Language, body.Template)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cv":        cv,
		"linkedin":  li,
		"qa_passed": qaOK,
		"qa_issues": qaIssues,
	})
}

func (s *Server) handleDisconnectLinkedIn(w http.ResponseWriter, r *http.Request) {
	if err := s.Candidate.DisconnectLinkedIn(r.Context(), currentUser(r).ID); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"disconnected": true})
}

func (s *Server) handleImportLinkedIn(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(s.Cfg.MaxUploadBytes); err != nil {
		writeErr(w, http.StatusBadRequest, "multipart error: "+err.Error())
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "missing multipart 'file' (LinkedIn PDF or JSON export)")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, s.Cfg.MaxUploadBytes+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	rec, parsed, conflicts, err := s.Candidate.ImportLinkedInExport(r.Context(), currentUser(r).ID, hdr.Filename, data)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"linkedin":             rec,
		"extracted":            parsed,
		"reconciliation_items": conflicts,
	})
}

func (s *Server) handleRefreshLinkedIn(w http.ResponseWriter, r *http.Request) {
	prof, err := s.Candidate.GetFullProfile(r.Context(), currentUser(r).ID)
	if err != nil || prof.LinkedIn == nil {
		writeErr(w, http.StatusNotFound, "no LinkedIn profile connected")
		return
	}
	rec, err := s.Candidate.ConnectLinkedInURL(r.Context(), currentUser(r).ID, prof.LinkedIn.ProfileURL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"linkedin": rec})
}

func (s *Server) handleResolveReconciliation(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	var body struct {
		Decision string `json:"decision"` // approved_linkedin, approved_cv, merged, dismissed
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, err := s.Candidate.ResolveReconciliationItem(r.Context(), currentUser(r).ID, itemID, body.Decision)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (s *Server) handleDownloadDocument(w http.ResponseWriter, r *http.Request) {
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
	// Strict per-user ownership check for document downloads (superadmin bypasses)
	u := currentUser(r)
	if u != nil && u.Role != "superadmin" {
		cid, _ := s.Candidate.EnsureProfileForUser(r.Context(), u.ID)
		lowReq := strings.ToLower(absReq)
		ownDocPrefix := strings.ToLower(filepath.Join(absData, "documents", cid) + string(os.PathSeparator))
		ownUpPrefix := strings.ToLower(filepath.Join(absData, "uploads", cid) + string(os.PathSeparator))
		allowed := cid != "" && (strings.HasPrefix(lowReq, ownDocPrefix) || strings.HasPrefix(lowReq, ownUpPrefix))
		if !allowed && cid != "" {
			var ownedInDB bool
			_ = s.Store.Pool.QueryRow(r.Context(), `
				SELECT EXISTS(
					SELECT 1 FROM cv_versions WHERE candidate_id=$1 AND (LOWER(pdf_path)=LOWER($2) OR LOWER(docx_path)=LOWER($2))
					UNION ALL
					SELECT 1 FROM application_documents WHERE candidate_id=$1 AND (LOWER(pdf_path)=LOWER($2) OR LOWER(docx_path)=LOWER($2))
					UNION ALL
					SELECT 1 FROM uploaded_documents WHERE candidate_id=$1 AND LOWER(storage_path)=LOWER($2)
					UNION ALL
					SELECT 1 FROM application_evidence WHERE LOWER(file_path)=LOWER($2) AND application_id IN (SELECT id FROM applications WHERE candidate_id=$1)
					UNION ALL
					SELECT 1 FROM browser_actions WHERE LOWER(screenshot_path)=LOWER($2) AND (task_id IN (SELECT id FROM tasks WHERE user_id=$3) OR application_id IN (SELECT id FROM applications WHERE candidate_id=$1))
				)
			`, cid, absReq, u.ID).Scan(&ownedInDB)
			allowed = ownedInDB
		}
		if !allowed {
			writeErr(w, http.StatusForbidden, "access to another user's workspace file denied")
			return
		}
	}
	if _, err := os.Stat(absReq); err != nil {
		writeErr(w, http.StatusNotFound, "file not found")
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(absReq)))
	http.ServeFile(w, r, absReq)
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
