package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jobtex-finder/backend/internal/agents"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

var validAgentKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,48}$`)

// ============================================================================
// AGENT DEFINITIONS (BUILT-IN, CUSTOM USER AGENTS & AUTO-SPAWNED WORKERS)
// ============================================================================
func (s *Server) handleListAgentDefinitions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	isAdmin := u != nil && (u.Role == "admin" || u.Role == "superadmin")
	var rows pgx.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.Pool.Query(ctx, `
			SELECT id, agent_key, name, description, system_prompt, agent_type, strategy_tag,
			       enabled, allowed_tools, COALESCE(preferred_provider_id::text,''),
			       COALESCE(spawned_for_task_id::text,''), runs_count, created_at, updated_at
			FROM agent_definitions
			ORDER BY CASE agent_type WHEN 'builtin' THEN 0 WHEN 'custom' THEN 1 ELSE 2 END, created_at ASC
		`)
	} else {
		rows, err = s.Store.Pool.Query(ctx, `
			SELECT ad.id, ad.agent_key, ad.name, ad.description, ad.system_prompt, ad.agent_type, ad.strategy_tag,
			       ad.enabled, ad.allowed_tools, COALESCE(ad.preferred_provider_id::text,''),
			       COALESCE(ad.spawned_for_task_id::text,''),
			       (SELECT COUNT(*) FROM worker_runs wr WHERE wr.worker_role = ad.agent_key AND wr.task_id IN (SELECT id FROM tasks WHERE user_id = $1)) AS user_runs,
			       ad.created_at, ad.updated_at
			FROM agent_definitions ad
			WHERE ad.spawned_for_task_id IS NULL
			   OR ad.spawned_for_task_id IN (SELECT id FROM tasks WHERE user_id = $1)
			ORDER BY CASE ad.agent_type WHEN 'builtin' THEN 0 WHEN 'custom' THEN 1 ELSE 2 END, ad.created_at ASC
		`, u.ID)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, key, name, desc, prompt, atype, stag, pid, tid string
		var enabled bool
		var tools []string
		var runs int
		var cAt, uAt time.Time
		if rows.Scan(&id, &key, &name, &desc, &prompt, &atype, &stag, &enabled, &tools, &pid, &tid, &runs, &cAt, &uAt) == nil {
			if tools == nil {
				tools = []string{}
			}
			out = append(out, map[string]any{
				"id": id, "agent_key": key, "name": name, "description": desc,
				"system_prompt": prompt, "agent_type": atype, "strategy_tag": stag,
				"enabled": enabled, "allowed_tools": tools, "preferred_provider_id": pid,
				"spawned_for_task_id": tid, "runs_count": runs, "created_at": cAt, "updated_at": uAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": out})
}

func (s *Server) handleCreateAgentDefinition(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AgentKey     string   `json:"agent_key"`
		Name         string   `json:"name"`
		Description  string   `json:"description"`
		SystemPrompt string   `json:"system_prompt"`
		StrategyTag  string   `json:"strategy_tag"`
		AllowedTools []string `json:"allowed_tools"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	key := strings.ToLower(strings.TrimSpace(body.AgentKey))
	if !validAgentKeyRe.MatchString(key) || strings.TrimSpace(body.Name) == "" {
		writeErr(w, http.StatusBadRequest, "agent_key (lowercase alphanumeric/underscore) and name are required")
		return
	}
	if strings.TrimSpace(body.SystemPrompt) == "" {
		body.SystemPrompt = fmt.Sprintf("You are %s (%s), a specialized Jobtex-Finder recruitment agent.", body.Name, key)
	}
	var id string
	err := s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO agent_definitions (agent_key, name, description, system_prompt, agent_type, strategy_tag, enabled, allowed_tools)
		VALUES ($1,$2,$3,$4,'custom',$5,TRUE,$6) RETURNING id
	`, key, body.Name, body.Description, body.SystemPrompt, body.StrategyTag, nonNilStrings(body.AllowedTools)).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "agent_key": key, "name": body.Name})
}

func (s *Server) handleUpdateAgentDefinition(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	var body struct {
		Name         *string  `json:"name"`
		Description  *string  `json:"description"`
		SystemPrompt *string  `json:"system_prompt"`
		Enabled      *bool    `json:"enabled"`
		AllowedTools []string `json:"allowed_tools"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		UPDATE agent_definitions SET
			name = COALESCE($2, name),
			description = COALESCE($3, description),
			system_prompt = COALESCE($4, system_prompt),
			enabled = COALESCE($5, enabled),
			allowed_tools = CASE WHEN $6::jsonb IS NOT NULL THEN $6::jsonb ELSE allowed_tools END,
			updated_at = NOW()
		WHERE agent_key = $1
	`, key, body.Name, body.Description, body.SystemPrompt, body.Enabled, body.AllowedTools)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "agent_key": key})
}

func (s *Server) handleDeleteAgentDefinition(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	tag, err := s.Store.Pool.Exec(r.Context(), `DELETE FROM agent_definitions WHERE agent_key=$1 AND agent_type <> 'builtin'`, key)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusBadRequest, "cannot delete built-in agent or agent not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "agent_key": key})
}

// ============================================================================
// ADAPTIVE TASK APPROACHES, DYNAMIC WORKER SPAWN & ARCHIVING
// ============================================================================
func (s *Server) handleListTaskApproaches(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	if !s.assertTaskOwner(r, taskID) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, approach_num, strategy_key, title, rationale, spawned_worker_key, status, intents_dispatched, started_at, completed_at
		FROM task_approaches WHERE task_id=$1 ORDER BY approach_num ASC
	`, taskID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, sk, title, rat, wk, st string
		var num, disp int
		var sAt time.Time
		var cAt *time.Time
		if rows.Scan(&id, &num, &sk, &title, &rat, &wk, &st, &disp, &sAt, &cAt) == nil {
			out = append(out, map[string]any{
				"id": id, "approach_num": num, "strategy_key": sk, "title": title,
				"rationale": rat, "spawned_worker_key": wk, "status": st,
				"intents_dispatched": disp, "started_at": sAt, "completed_at": cAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"approaches": out})
}

func (s *Server) handleSpawnTaskWorker(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := r.PathValue("id")
	if !s.assertTaskOwner(r, taskID) {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	var body struct {
		Name        string `json:"name"`
		Strategy    string `json:"strategy"`
		Instruction string `json:"instruction"`
	}
	_ = decodeJSON(r, &body)
	if strings.TrimSpace(body.Strategy) == "" {
		body.Strategy = "custom_specialist"
	}
	if strings.TrimSpace(body.Name) == "" {
		body.Name = "Specialist Recruitment Worker"
	}
	key := fmt.Sprintf("auto_specialist_%d", time.Now().Unix()%100000)
	prompt := body.Instruction
	if prompt == "" {
		prompt = "Dynamically spawned specialist worker pursuing alternative recruitment strategy for task " + taskID
	}
	_, _ = s.Store.Pool.Exec(ctx, `
		INSERT INTO agent_definitions (agent_key, name, description, system_prompt, agent_type, strategy_tag, enabled, allowed_tools, spawned_for_task_id, runs_count)
		VALUES ($1,$2,$3,$4,'auto_spawned',$5,TRUE,'["discover_portal","vacancy_match_score","generate_tailored_cv"]'::jsonb,$6,1)
		ON CONFLICT (agent_key) DO NOTHING
	`, key, body.Name, prompt, prompt, body.Strategy, taskID)

	spawned := s.Engine.SpawnDynamicWorker(taskID, key, key)
	writeJSON(w, http.StatusCreated, map[string]any{
		"agent_key":     key,
		"name":          body.Name,
		"strategy":      body.Strategy,
		"live_attached": spawned,
	})
}

func (s *Server) handleArchiveTask(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	u := currentUser(r)
	var body struct {
		Archived bool `json:"archived"`
	}
	_ = decodeJSON(r, &body)
	tag, err := s.Store.Pool.Exec(r.Context(), `UPDATE tasks SET archived=$2, updated_at=NOW() WHERE id=$1 AND user_id=$3`, taskID, body.Archived, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "archived": body.Archived})
}

// ============================================================================
// MULTI-CONVERSATION CHAT (/chat)
// ============================================================================
func (s *Server) handleListChatConversations(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT c.id, c.title, c.agent_key, COALESCE(c.task_id::text,''), c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM chat_messages m WHERE m.conversation_id = c.id)
		FROM chat_conversations c
		WHERE c.user_id = $1
		ORDER BY c.updated_at DESC LIMIT 80
	`, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, title, akey, tid string
		var cAt, uAt time.Time
		var cnt int
		if rows.Scan(&id, &title, &akey, &tid, &cAt, &uAt, &cnt) == nil {
			out = append(out, map[string]any{
				"id": id, "title": title, "agent_key": akey, "task_id": tid,
				"message_count": cnt, "created_at": cAt, "updated_at": uAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": out})
}

func (s *Server) handleCreateChatConversation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title    string `json:"title"`
		AgentKey string `json:"agent_key"`
		TaskID   string `json:"task_id"`
	}
	_ = decodeJSON(r, &body)
	if strings.TrimSpace(body.Title) == "" {
		body.Title = "Recruitment Strategy Session"
	}
	if strings.TrimSpace(body.AgentKey) == "" {
		body.AgentKey = "main_brain"
	}
	var tid *string
	if strings.TrimSpace(body.TaskID) != "" {
		tid = &body.TaskID
	}
	u := currentUser(r)
	var id string
	err := s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO chat_conversations (user_id, title, agent_key, task_id)
		VALUES ($1,$2,$3,$4) RETURNING id
	`, u.ID, body.Title, body.AgentKey, tid).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "title": body.Title, "agent_key": body.AgentKey})
}

func (s *Server) handleDeleteChatConversation(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	tag, err := s.Store.Pool.Exec(r.Context(), `DELETE FROM chat_conversations WHERE id=$1 AND user_id=$2`, r.PathValue("id"), u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "conversation not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleListChatMessages(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	convID := r.PathValue("id")
	var owned bool
	_ = s.Store.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM chat_conversations WHERE id=$1 AND user_id=$2)`, convID, u.ID).Scan(&owned)
	if !owned {
		writeErr(w, http.StatusNotFound, "conversation not found")
		return
	}
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, role, agent_key, content, model_used, tool_events, created_at
		FROM chat_messages WHERE conversation_id=$1 ORDER BY created_at ASC LIMIT 200
	`, convID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, role, akey, content, model string
		var tools any
		var ts time.Time
		if rows.Scan(&id, &role, &akey, &content, &model, &tools, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "role": role, "agent_key": akey, "content": content,
				"model_used": model, "tool_events": tools, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": out})
}

func (s *Server) handleSendChatMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	convID := r.PathValue("id")
	var body struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Content) == "" {
		writeErr(w, http.StatusBadRequest, "message content is required")
		return
	}
	userText := strings.TrimSpace(body.Content)

	var agentKey, taskID string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT agent_key, COALESCE(task_id::text,'') FROM chat_conversations WHERE id=$1 AND user_id=$2`, convID, u.ID).Scan(&agentKey, &taskID); err != nil {
		writeErr(w, http.StatusNotFound, "conversation not found")
		return
	}

	// Store user message
	_, _ = s.Store.Pool.Exec(ctx, `INSERT INTO chat_messages (conversation_id, role, agent_key, content) VALUES ($1,'user','operator',$2)`, convID, userText)

	// Load agent's system prompt & live workspace metrics
	var agentName, sysPrompt string
	_ = s.Store.Pool.QueryRow(ctx, `SELECT name, system_prompt FROM agent_definitions WHERE agent_key=$1`, agentKey).Scan(&agentName, &sysPrompt)
	if agentName == "" {
		agentName = agentKey
	}
	if sysPrompt == "" {
		sysPrompt = "You are Jobtex-Finder's autonomous recruitment assistant. Provide accurate, grounded guidance based strictly on real workspace telemetry."
	}

	lowMsg := strings.ToLower(userText)
	isActionDirective := (strings.Contains(lowMsg, "apply") || strings.Contains(lowMsg, "search") || strings.Contains(lowMsg, "find") || strings.Contains(lowMsg, "discover")) &&
		(strings.Contains(lowMsg, "job") || strings.Contains(lowMsg, "role") || strings.Contains(lowMsg, "position") || strings.Contains(lowMsg, "vacanc"))

	toolEvents := []map[string]any{}
	modelUsed := "workspace-orchestrator"
	var reply string

	if isActionDirective && u != nil {
		if ready, reason := s.checkCandidateReady(ctx, u.ID); !ready {
			reply = "⚠️ **Candidate Profile Incomplete — Cannot Start Job Search Yet**\n\n" +
				reason + "\n\n" +
				"Once you upload a CV (PDF/DOCX), connect/import LinkedIn, or fill in your headline/summary/skills/experience at **/candidate**, send your search request again and I will launch the autonomous search immediately."
			modelUsed = "readiness-guard"
		} else if cid, cErr := s.Candidate.EnsureProfileForUser(ctx, u.ID); cErr == nil && cid != "" {
			goal := agents.ParseGoal(ctx, nil, userText, nil, nil, 0, 45)
			if goal.MinMatchThreshold <= 0 {
				goal.MinMatchThreshold = 45
			}
			// Default to UNLIMITED applications unless the user explicitly requested a numeric cap (e.g. "apply to 15 jobs")
			isUnlimited := goal.UnlimitedTarget || goal.ApplicationTarget <= 0
			if isUnlimited {
				goal.UnlimitedTarget = true
				goal.ApplicationTarget = 0
			}
			countryLabel := "Target Markets"
			if len(goal.Countries) > 0 {
				countryLabel = strings.Join(goal.Countries, ", ")
			}
			ageLabel := ""
			if goal.MaxAgeHours > 0 {
				ageLabel = fmt.Sprintf(" (<=%dh)", goal.MaxAgeHours)
			}
			taskName := fmt.Sprintf("%s Jobs%s", countryLabel, ageLabel)

			var newTaskID string
			insErr := s.Store.Pool.QueryRow(ctx, `
				INSERT INTO tasks (
					user_id, candidate_id, name, instruction, status, submission_policy,
					target_applications, unlimited_target, worker_concurrency, max_token_budget,
					max_spend_usd, max_duration_minutes, llm_profile_chain, llm_rotate,
					custom_urls, selected_portals, schedule_cron
				) VALUES ($1,$2,$3,$4,'draft','auto_low_risk',$5,$6,$7,$8,$9,480,$10,FALSE,$11,$12,'')
				RETURNING id
			`, u.ID, cid, taskName, userText, goal.ApplicationTarget, isUnlimited,
				s.Cfg.DefaultWorkerCount, s.Cfg.DefaultMaxTokens, s.Cfg.DefaultMaxSpendUSD,
				[]string{}, nonNilStrings(goal.CustomURLs), nonNilStrings(goal.PermittedPortals)).Scan(&newTaskID)

			if insErr == nil && newTaskID != "" {
				_, _ = s.Store.Pool.Exec(ctx, `
					INSERT INTO task_goals (task_id, goal_type, structured_goal, missing_info, status)
					VALUES ($1, 'job_search', $2, $3, 'active')
				`, newTaskID, goal, nonNilStrings(goal.MissingInformation))
				_, _ = s.Store.Pool.Exec(ctx, `UPDATE chat_conversations SET task_id=$2, title=$3, updated_at=NOW() WHERE id=$1`, convID, newTaskID, taskName)
				_ = s.Engine.StartTask(context.Background(), newTaskID)

				toolEvents = append(toolEvents, map[string]any{
					"tool":          "create_and_start_task",
					"task_id":       newTaskID,
					"name":          taskName,
					"countries":     goal.Countries,
					"max_age_hours": goal.MaxAgeHours,
					"portals":       goal.PermittedPortals,
					"status":        "running",
				})
				ageNote := "any posting age"
				if goal.MaxAgeHours > 0 {
					ageNote = fmt.Sprintf("<= %d hours since posted", goal.MaxAgeHours)
				}
				targetNote := "unlimited (all submittable matching roles)"
				if !isUnlimited && goal.ApplicationTarget > 0 {
					targetNote = fmt.Sprintf("up to %d applications", goal.ApplicationTarget)
				}
				reply = fmt.Sprintf("Launched autonomous job-search & application task **%s** (`%s`).\n\n• **Countries**: %s\n• **Freshness filter**: %s\n• **Portals**: %s + live open-web discovery\n• **Target**: %s (CV prepared only when role is submittable)\n• **Status**: Running now — workers are discovering, scoring, and applying using your verified candidate profile.",
					taskName, newTaskID[:8], countryLabel, ageNote, strings.Join(goal.PermittedPortals, ", "), targetNote)
			}
		}
	}

	if reply == "" {
		var vacCnt, appCnt, subCnt, pendCnt, skillCnt int
		_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM vacancies`).Scan(&vacCnt)
		_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='submitted'), COUNT(*) FILTER (WHERE status='pending_approval') FROM applications`).Scan(&appCnt, &subCnt, &pendCnt)
		_ = s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM skills_registry WHERE install_status='installed'`).Scan(&skillCnt)

		var activeLines []string
		if rows, err := s.Store.Pool.Query(ctx, `
			SELECT name, status,
			       (SELECT COUNT(*) FROM vacancies v WHERE v.task_id=t.id),
			       (SELECT COUNT(*) FROM applications a WHERE a.task_id=t.id AND a.status='submitted')
			FROM tasks t ORDER BY updated_at DESC LIMIT 6
		`); err == nil {
			for rows.Next() {
				var tn, ts string
				var vc, sc int
				if rows.Scan(&tn, &ts, &vc, &sc) == nil {
					activeLines = append(activeLines, fmt.Sprintf("- %s [%s]: %d vacancies, %d submitted", tn, ts, vc, sc))
				}
			}
			rows.Close()
		}

		snapshot := fmt.Sprintf("Live Workspace State: %d vacancies discovered, %d applications (%d verified submitted, %d awaiting human approval), %d installed skills.\nRecent Tasks:\n%s",
			vacCnt, appCnt, subCnt, pendCnt, skillCnt, strings.Join(activeLines, "\n"))
		skillIndex := s.Skills.BuildAgentSkillIndex(ctx, agentKey)

		// Include recent conversation history (last 8 messages) for real multi-turn context
		chatMsgs := []llm.ChatMessage{}
		if hRows, hErr := s.Store.Pool.Query(ctx, `
			SELECT role, content FROM (
				SELECT role, content, created_at FROM chat_messages WHERE conversation_id=$1 ORDER BY created_at DESC LIMIT 8
			) sub ORDER BY created_at ASC
		`, convID); hErr == nil {
			for hRows.Next() {
				var hr, hc string
				if hRows.Scan(&hr, &hc) == nil {
					if hr == "user" {
						chatMsgs = append(chatMsgs, llm.ChatMessage{Role: "user", Content: security.WrapUntrusted("operator_chat", hc)})
					} else {
						chatMsgs = append(chatMsgs, llm.ChatMessage{Role: "assistant", Content: hc})
					}
				}
			}
			hRows.Close()
		}
		if len(chatMsgs) == 0 {
			chatMsgs = []llm.ChatMessage{{Role: "user", Content: security.WrapUntrusted("operator_chat", userText)}}
		}

		modelUsed = "workspace-synthesizer"
		reply = fmt.Sprintf("[%s] %s\n\nI received your message: %q.", agentName, snapshot, userText)

		llmCtx, llmCancel := context.WithTimeout(ctx, 20*time.Second)
		if resp, err := s.LLM.Complete(llmCtx, llm.ChatRequest{
			AgentRole:    agentKey,
			TaskID:       taskID,
			SystemPrompt: sysPrompt + "\n\n" + snapshot + "\n" + skillIndex,
			Messages:     chatMsgs,
		}); err == nil && strings.TrimSpace(resp.Content) != "" {
			reply = strings.TrimSpace(resp.Content)
			modelUsed = resp.ProviderName + "/" + resp.Model
		}
		llmCancel()
	}

	var replyID string
	_ = s.Store.Pool.QueryRow(ctx, `
		INSERT INTO chat_messages (conversation_id, role, agent_key, content, model_used, tool_events)
		VALUES ($1,'assistant',$2,$3,$4,$5) RETURNING id
	`, convID, agentKey, reply, modelUsed, toolEvents).Scan(&replyID)
	_, _ = s.Store.Pool.Exec(ctx, `UPDATE chat_conversations SET updated_at=NOW() WHERE id=$1`, convID)

	writeJSON(w, http.StatusCreated, map[string]any{
		"id": replyID, "role": "assistant", "agent_key": agentKey, "content": reply, "model_used": modelUsed, "tool_events": toolEvents,
	})
}

// ============================================================================
// TOOL EXECUTION LEDGER (/executions) & TOOL POLICIES (/tools)
// ============================================================================
func (s *Server) handleListExecutions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	items := []map[string]any{}

	// 1. Worker Runs (strictly scoped to current user's tasks)
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, worker_id, worker_role, status, COALESCE(result_summary,''), COALESCE(error_message,''), started_at
		FROM worker_runs
		WHERE task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		ORDER BY started_at DESC LIMIT 40
	`, u.ID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, wid, role, st, sum, errm string
			var ts time.Time
			if rows.Scan(&id, &wid, &role, &st, &sum, &errm, &ts) == nil {
				items = append(items, map[string]any{
					"id": id, "source": "worker_run", "actor": wid, "tool": role,
					"status": st, "summary": sum, "error": errm, "timestamp": ts,
				})
			}
		}
	}
	// 2. Browser Actions (strictly scoped to current user's tasks/applications)
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, worker_id, action, result, url, COALESCE(error_details,''), created_at
		FROM browser_actions
		WHERE task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		   OR application_id IN (SELECT id FROM applications WHERE candidate_id=$2)
		ORDER BY created_at DESC LIMIT 40
	`, u.ID, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, wid, atype, st, url, errm string
			var ts time.Time
			if rows.Scan(&id, &wid, &atype, &st, &url, &errm, &ts) == nil {
				items = append(items, map[string]any{
					"id": id, "source": "playwright_browser", "actor": wid, "tool": atype,
					"status": st, "summary": url, "error": errm, "timestamp": ts,
				})
			}
		}
	}
	// 3. Skill Invocations (strictly scoped to current user's tasks)
	if rows, err := s.Store.Pool.Query(ctx, `
		SELECT id, agent_role, skill_slug, found, args_len, created_at
		FROM skill_usage
		WHERE task_id IN (SELECT id FROM tasks WHERE user_id=$1)
		ORDER BY created_at DESC LIMIT 40
	`, u.ID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, role, slug string
			var found bool
			var alen int
			var ts time.Time
			if rows.Scan(&id, &role, &slug, &found, &alen, &ts) == nil {
				st := "completed"
				if !found {
					st = "error"
				}
				items = append(items, map[string]any{
					"id": id, "source": "skill_runtime", "actor": role, "tool": "skill:" + slug,
					"status": st, "summary": fmt.Sprintf("Loaded playbook %s (args=%d bytes)", slug, alen), "error": "", "timestamp": ts,
				})
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		ti, _ := items[i]["timestamp"].(time.Time)
		tj, _ := items[j]["timestamp"].(time.Time)
		return ti.After(tj)
	})
	writeJSON(w, http.StatusOK, map[string]any{"executions": items})
}

func (s *Server) handleListTools(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	isAdmin := u != nil && (u.Role == "admin" || u.Role == "superadmin")
	cid := ""
	if !isAdmin && u != nil {
		cid, _ = s.Candidate.EnsureProfileForUser(ctx, u.ID)
	}
	rows, err := s.Store.Pool.Query(ctx, `
		SELECT tool_key, name, category, description, enabled, require_approval, invocation_count, last_invoked_at
		FROM tool_policies ORDER BY category ASC, name ASC
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	// For non-admin users, compute strictly per-user tool invocation counts so they never see other users' telemetry
	userCounts := map[string]int64{}
	userLast := map[string]*time.Time{}
	if !isAdmin && u != nil {
		var c int64
		var ts *time.Time
		if cid != "" {
			if s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), MAX(updated_at) FROM job_matches WHERE candidate_id=$1`, cid).Scan(&c, &ts) == nil && c > 0 {
				userCounts["vacancy_match_score"] = c
				userLast["vacancy_match_score"] = ts
			}
			c, ts = 0, nil
			if s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), MAX(updated_at) FROM applications WHERE candidate_id=$1 AND status='submitted'`, cid).Scan(&c, &ts) == nil && c > 0 {
				userCounts["verification_auditor"] = c
				userLast["verification_auditor"] = ts
				userCounts["playwright_fill_submit"] = c
				userLast["playwright_fill_submit"] = ts
			}
			c, ts = 0, nil
			if s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), MAX(created_at) FROM browser_actions WHERE task_id IN (SELECT id FROM tasks WHERE user_id=$1) OR application_id IN (SELECT id FROM applications WHERE candidate_id=$2)`, u.ID, cid).Scan(&c, &ts) == nil && c > 0 {
				userCounts["playwright_analyze_form"] = c
				userLast["playwright_analyze_form"] = ts
			}
			c, ts = 0, nil
			if s.Store.Pool.QueryRow(ctx, `SELECT COUNT(*), MAX(created_at) FROM cv_versions WHERE candidate_id=$1`, cid).Scan(&c, &ts) == nil && c > 0 {
				userCounts["generate_tailored_cv"] = c
				userLast["generate_tailored_cv"] = ts
			}
		}
	}

	out := []map[string]any{}
	for rows.Next() {
		var key, name, cat, desc string
		var en, reqApp bool
		var cnt int64
		var last *time.Time
		if rows.Scan(&key, &name, &cat, &desc, &en, &reqApp, &cnt, &last) == nil {
			if !isAdmin {
				cnt = userCounts[key]
				last = userLast[key]
			}
			out = append(out, map[string]any{
				"tool_key": key, "name": name, "category": cat, "description": desc,
				"enabled": en, "require_approval": reqApp, "invocation_count": cnt, "last_invoked_at": last,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tools": out})
}

func (s *Server) handleUpdateToolPolicy(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	var body struct {
		Enabled         *bool `json:"enabled"`
		RequireApproval *bool `json:"require_approval"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		UPDATE tool_policies SET
			enabled = COALESCE($2, enabled),
			require_approval = COALESCE($3, require_approval),
			updated_at = NOW()
		WHERE tool_key=$1
	`, key, body.Enabled, body.RequireApproval)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tool_key": key})
}

// ============================================================================
// GUARDRAIL / INTERCEPTION POLICY RULES (/guardrails)
// ============================================================================
func (s *Server) handleListGuardrails(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Pool.Query(r.Context(), `
		SELECT id, name, scope, match_pattern, action, description, enabled, hit_count, created_at
		FROM guardrail_rules ORDER BY created_at ASC
	`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, scope, pat, act, desc string
		var en bool
		var hits int
		var ts time.Time
		if rows.Scan(&id, &name, &scope, &pat, &act, &desc, &en, &hits, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "name": name, "scope": scope, "match_pattern": pat,
				"action": act, "description": desc, "enabled": en, "hit_count": hits, "created_at": ts,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": out})
}

func (s *Server) handleCreateGuardrail(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name         string `json:"name"`
		Scope        string `json:"scope"`
		MatchPattern string `json:"match_pattern"`
		Action       string `json:"action"`
		Description  string `json:"description"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Name) == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	if body.Scope == "" {
		body.Scope = "application"
	}
	if body.Action == "" {
		body.Action = "require_approval"
	}
	if body.MatchPattern == "" {
		body.MatchPattern = "*"
	}
	var id string
	err := s.Store.Pool.QueryRow(r.Context(), `
		INSERT INTO guardrail_rules (name, scope, match_pattern, action, description, enabled)
		VALUES ($1,$2,$3,$4,$5,TRUE) RETURNING id
	`, body.Name, body.Scope, body.MatchPattern, body.Action, body.Description).Scan(&id)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) handleUpdateGuardrail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled *bool   `json:"enabled"`
		Action  *string `json:"action"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, err := s.Store.Pool.Exec(r.Context(), `
		UPDATE guardrail_rules SET enabled=COALESCE($2,enabled), action=COALESCE($3,action), updated_at=NOW() WHERE id=$1
	`, id, body.Enabled, body.Action)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteGuardrail(w http.ResponseWriter, r *http.Request) {
	_, _ = s.Store.Pool.Exec(r.Context(), `DELETE FROM guardrail_rules WHERE id=$1`, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// ============================================================================
// WORKSPACE ARTIFACT EXPLORER (/workspace)
// ============================================================================
func (s *Server) handleListWorkspaceFiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := currentUser(r)
	cid, _ := s.Candidate.EnsureProfileForUser(ctx, u.ID)
	files := []map[string]any{}
	scanDir := func(root, category string) {
		if root == "" {
			return
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			files = append(files, map[string]any{
				"name":        d.Name(),
				"category":    category,
				"relative":    filepath.ToSlash(rel),
				"path":        p,
				"size_bytes":  info.Size(),
				"modified_at": info.ModTime().UTC(),
			})
			return nil
		})
	}
	if u != nil && u.Role == "superadmin" {
		scanDir(filepath.Join(s.Cfg.DataDir, "documents"), "Generated CVs & Cover Letters")
		scanDir(filepath.Join(s.Cfg.DataDir, "uploads"), "Uploaded Candidate Files")
		scanDir(filepath.Join(s.Cfg.DataDir, "screenshots"), "Playwright Screenshots")
		scanDir(filepath.Join(s.Cfg.DataDir, "backups"), "Encrypted Backups")
	} else if cid != "" {
		// Strict multi-tenant isolation: only this user's own candidate directories & application screenshots
		scanDir(filepath.Join(s.Cfg.DataDir, "documents", cid), "Generated CVs & Cover Letters")
		scanDir(filepath.Join(s.Cfg.DataDir, "uploads", cid), "Uploaded Candidate Files")
		seen := map[string]bool{}
		if rows, err := s.Store.Pool.Query(ctx, `
			SELECT DISTINCT file_path FROM application_evidence
			WHERE file_path <> '' AND application_id IN (SELECT id FROM applications WHERE candidate_id = $1)
			UNION
			SELECT DISTINCT screenshot_path FROM browser_actions
			WHERE screenshot_path <> '' AND (
				task_id IN (SELECT id FROM tasks WHERE user_id = $2)
				OR application_id IN (SELECT id FROM applications WHERE candidate_id = $1)
			)
			LIMIT 100
		`, cid, u.ID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var p string
				if rows.Scan(&p) == nil && p != "" && !seen[p] {
					seen[p] = true
					if info, err := os.Stat(p); err == nil && !info.IsDir() {
						files = append(files, map[string]any{
							"name":        filepath.Base(p),
							"category":    "Playwright Screenshots",
							"relative":    filepath.Base(p),
							"path":        p,
							"size_bytes":  info.Size(),
							"modified_at": info.ModTime().UTC(),
						})
					}
				}
			}
		}
	}

	sort.Slice(files, func(i, j int) bool {
		ti, _ := files[i]["modified_at"].(time.Time)
		tj, _ := files[j]["modified_at"].(time.Time)
		return ti.After(tj)
	})
	writeJSON(w, http.StatusOK, map[string]any{"files": files, "data_dir": "isolated-workspace"})
}

// ============================================================================
// ARTEX-PARITY TOKEN USAGE ANALYTICS (/api/llm/usage/analytics)
// ============================================================================
func (s *Server) handleLLMUsageAnalytics(w http.ResponseWriter, r *http.Request) {
	days := 365
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			days = parsed
		}
	}
	analytics, err := s.LLM.GetUsageAnalytics(r.Context(), days)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, analytics)
}
