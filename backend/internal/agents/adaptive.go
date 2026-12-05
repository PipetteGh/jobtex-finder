package agents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/llm"
)

// SeedBuiltinAgentsAndTools populates default built-in agent definitions, tool policies, and guardrail rules idempotently.
func SeedBuiltinAgentsAndTools(ctx context.Context, store *db.Store) {
	builtins := []struct {
		key, name, desc, prompt, tools string
	}{
		{"main_brain", "Main Brain Coordinator", "Lifecycle orchestration, budget governance, conflict resolution, and interactive operator chat.", "You are the Main Brain Coordinator of Jobtex-Finder. Guide autonomous recruitment tasks truthfully, enforce budgets, and coordinate specialists.", `["discover_portal","vacancy_match_score","interview_prep","recruiter_email_triage"]`},
		{"goal_agent", "Goal Decomposer", "Translates natural-language prompts and wizard inputs into structured recruitment search goals.", "Decompose user job search objectives into structured roles, countries, salary, visa, and portal constraints.", `["discover_portal","discover_custom_url"]`},
		{"planner", "Adaptive Planner Agent", "Sole intent authority: inspects dual graphs, detects unmet goals, auto-creates specialist workers, and pivots approaches.", "Inspect exploration state and candidate readiness. Never stall when the target goal is unmet: pivot strategy and spawn specialist workers cleanly.", `["discover_portal","discover_custom_url","vacancy_match_score","generate_tailored_cv"]`},
		{"job_discovery", "Job Discovery Worker", "Searches 266 cataloged portals, ATS APIs, and custom employer URLs via Playwright.", "Discover and deduplicate live vacancies politely through the egress governor and anchor them into the Candidate Graph.", `["discover_portal","discover_custom_url"]`},
		{"job_analysis", "Job Analysis Worker", "Scores every vacancy with configurable 8-factor weights, salary bands, and visa intelligence.", "Evaluate mandatory vs preferred requirements using whole-word skill matching and transparent scoring rationales.", `["vacancy_match_score"]`},
		{"cv_intelligence", "CV Intelligence Worker", "Parses CVs/LinkedIn exports and generates ATS-friendly PDF & DOCX Master and Tailored CVs.", "Generate truthful, ATS-readable CVs strictly grounded in verified candidate records.", `["cv_extract","linkedin_import","generate_master_cv","generate_tailored_cv"]`},
		{"cover_letter", "Cover Letter Writer", "Authors position-specific English and German (Anschreiben) cover letters.", "Write evidence-backed cover letters linking verified achievements directly to vacancy requirements.", `["generate_cover_letter"]`},
		{"browser_automation", "Browser Automation Worker", "Drives isolated Playwright Chromium under SSRF controls; fills forms, uploads files, pauses on CAPTCHA/legal gates.", "Map verified candidate fields accurately, stage CV/CL uploads, never bypass CAPTCHAs/MFA, and capture screenshots.", `["playwright_analyze_form","playwright_fill_submit"]`},
		{"qa_worker", "Quality Assurance Worker", "Audits tailored CVs and cover letters for unsupported claims or formatting issues.", "Verify zero fabricated employers, degrees, certifications, or skills before approval.", `["generate_tailored_cv","generate_cover_letter"]`},
		{"auditor", "Verification Auditor", "Independently verifies submission receipts, reference IDs, and screenshots before marking submitted.", "Require verifiable proof before marking any application submitted; otherwise mark submission_uncertain.", `["verification_auditor","skill_sandbox_review"]`},
		{"interview_prep", "Interview Prep Coach", "Builds technical, behavioral, company intelligence, and gap-mitigation briefs.", "Prepare targeted interview coaching strictly aligned to the candidate's verified background and role stack.", `["interview_prep"]`},
	}
	for _, a := range builtins {
		_, _ = store.Pool.Exec(ctx, `
			INSERT INTO agent_definitions (agent_key, name, description, system_prompt, agent_type, enabled, allowed_tools)
			VALUES ($1,$2,$3,$4,'builtin',TRUE,$5::jsonb)
			ON CONFLICT (agent_key) DO NOTHING
		`, a.key, a.name, a.desc, a.prompt, a.tools)
	}

	tools := []struct {
		key, name, cat, desc string
		reqApp               bool
	}{
		{"discover_portal", "Portal Adapter Search", "discovery", "Queries live JSON/ATS recruitment adapters (Arbeitnow, Remotive, Remote OK, Greenhouse, Lever, SmartRecruiters) via Egress Governor.", false},
		{"discover_custom_url", "Custom Website Job Discovery", "discovery", "Inspects user-supplied career URLs using Playwright Chromium + Schema.org JobPosting JSON-LD extraction.", false},
		{"discover_web_search", "Open-Web Job & Portal Search", "discovery", "Searches the live web for direct ATS postings and regional employer career portals for any country beyond seeded database portals.", false},
		{"vacancy_match_score", "Weighted Suitability Scorer", "analysis", "Computes 8-factor match scores distinguishing mandatory vs preferred skills, salary, and visa sponsorship.", false},
		{"cv_extract", "Multi-Format CV Extractor", "candidate", "Extracts structured skills, experience, education, and languages from PDF, DOCX, DOC, and TXT uploads.", false},
		{"linkedin_import", "LinkedIn Export Importer", "candidate", "Ingests official LinkedIn PDF/JSON exports and computes non-destructive CV conflict diffs.", false},
		{"generate_master_cv", "Master CV Generator (PDF/DOCX)", "documents", "Renders ATS-compliant canonical PDF and OOXML DOCX Master CVs.", false},
		{"generate_tailored_cv", "Tailored CV Generator (PDF/DOCX)", "documents", "Tailors verified skills and bullets to a specific vacancy without fabricating qualifications.", false},
		{"generate_cover_letter", "EN/DE Cover Letter Writer", "documents", "Generates localized English or DIN 5008 German Anschreiben PDF and DOCX cover letters.", false},
		{"playwright_analyze_form", "Playwright ATS Form Inspector", "browser", "Inspects visible & hidden multi-step DOM form fields, file upload inputs, CAPTCHAs, and legal declarations.", false},
		{"screen_intelligence", "Visual & Structural Screen Intelligence", "browser", "Captures viewport screenshots, headings, modals, wizard step indicators, select options, radio groups, and alerts for planning and verification.", false},
		{"playwright_fill_submit", "Playwright Application Submitter", "browser", "Maps verified candidate fields, uploads CV/CL PDFs, and submits authorized applications.", true},
		{"verification_auditor", "Submission Verification Auditor", "audit", "Verifies employer confirmation text, reference codes, and receipt screenshots.", false},
		{"interview_prep", "Interview Brief Generator", "coaching", "Generates role-specific technical/behavioral questions and gap-mitigation notes.", false},
		{"recruiter_email_triage", "Recruiter Email Classifier", "communications", "Classifies confirmations, interview invites, assessments, offers, and rejections.", false},
		{"skill_sandbox_review", "Skills Sandbox Static Scanner", "security", "Scans skills.sh / GitHub / ZIP bundles for dangerous shell, SSRF, and prompt-injection patterns.", true},
	}
	for _, t := range tools {
		_, _ = store.Pool.Exec(ctx, `
			INSERT INTO tool_policies (tool_key, name, category, description, enabled, require_approval)
			VALUES ($1,$2,$3,$4,TRUE,$5)
			ON CONFLICT (tool_key) DO NOTHING
		`, t.key, t.name, t.cat, t.desc, t.reqApp)
	}

	rules := []struct {
		name, scope, pattern, action, desc string
	}{
		{"Legal & Work-Authorization Gate", "application", "*legal*|*gdpr*|*authorization*|*diversity*", "require_approval", "Always pause for explicit human authorization when employer forms contain legal, work-auth, or compliance declarations."},
		{"CAPTCHA / MFA Anti-Bypass Rule", "browser", "*captcha*|*turnstile*|*mfa*|*login*", "require_approval", "Never bypass CAPTCHA, Turnstile, MFA, or login challenges; capture screenshot and notify operator."},
		{"Private CV Cloud LLM Guard", "llm", "contains_private_cv=true", "require_approval", "Block sending private CV payloads to external cloud LLM APIs unless candidate cloud consent or local Ollama is enabled."},
		{"SSRF Private Network Blocklist", "portal", "127.0.0.0/8,10.0.0.0/8,169.254.169.254", "block", "Block outbound HTTP & browser requests to loopback, RFC1918, and cloud metadata IPs unless explicitly allowlisted."},
		{"Duplicate Application Prevention", "application", "unique(candidate_id,vacancy_id)", "block", "Enforce atomic PostgreSQL deduplication so workers never submit twice to the same vacancy."},
		{"Third-Party Skill Sandbox Gate", "skill", "skills.sh|github.com|*.zip", "require_approval", "Require static security review, SHA-256 pinning, and admin approval before installing any external skill."},
	}
	for _, r := range rules {
		_, _ = store.Pool.Exec(ctx, `
			INSERT INTO guardrail_rules (name, scope, match_pattern, action, description, enabled)
			VALUES ($1,$2,$3,$4,$5,TRUE)
			ON CONFLICT (name) DO NOTHING
		`, r.name, r.scope, r.pattern, r.action, r.desc)
	}
}

// RecordToolInvocation increments live tool invocation telemetry in tool_policies.
func RecordToolInvocation(ctx context.Context, store *db.Store, toolKey string) {
	if store == nil || toolKey == "" {
		return
	}
	_, _ = store.Pool.Exec(ctx, `
		UPDATE tool_policies SET invocation_count = invocation_count + 1, last_invoked_at = NOW(), updated_at = NOW()
		WHERE tool_key = $1
	`, toolKey)
}

type adaptivePivotResult struct {
	Pivoted          bool
	StrategyKey      string
	SpawnedWorkerKey string
	IntentsAdded     int
}

// AdaptiveStrategyPivot implements the ARTEX-inspired Hard-Floor Adaptive Loop:
// when the task goal is NOT yet met and no active intents remain, it automatically creates a new specialized worker
// definition + live worker goroutine and dispatches a fresh approach until the goal is satisfied or strategies exhaust.
func AdaptiveStrategyPivot(
	ctx context.Context,
	store *db.Store,
	router *llm.Router,
	graphs *GraphService,
	hub *EventHub,
	taskID, goalNodeID, candID, subPolicy string,
	goal StructuredGoal,
	enqueueIntent func(intentType, workerRole, dedupKey, title string, priority int, dependsOn []string, payload map[string]any) bool,
	spawnWorker func(workerKey, role string),
) adaptivePivotResult {
	short := taskID
	if len(short) > 6 {
		short = short[:6]
	}

	// Query strategies already attempted for this task
	tried := map[string]bool{}
	maxNum := 0
	if rows, err := store.Pool.Query(ctx, `SELECT approach_num, strategy_key FROM task_approaches WHERE task_id=$1`, taskID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var n int
			var k string
			if rows.Scan(&n, &k) == nil {
				tried[k] = true
				if n > maxNum {
					maxNum = n
				}
			}
		}
	}

	// Ensure Approach 1 (primary_discovery) is logged as completed before pivoting
	if !tried["primary_discovery"] {
		_, _ = store.Pool.Exec(ctx, `
			INSERT INTO task_approaches (task_id, approach_num, strategy_key, title, rationale, spawned_worker_key, status, completed_at)
			VALUES ($1, 1, 'primary_discovery', 'Primary Configured Sources', 'Initial pass over user-selected portals and custom URLs.', 'job_discovery', 'completed', NOW())
			ON CONFLICT (task_id, strategy_key) DO NOTHING
		`, taskID)
		tried["primary_discovery"] = true
		if maxNum < 1 {
			maxNum = 1
		}
	}

	// Strategy 2: Multi-Round Self-Learning Failure Diagnosis & Adaptive Submission Recovery (up to 5 learning rounds x 35 apps!)
	// Runs FIRST whenever failed/submission_uncertain applications exist so the agent learns from every error and retries with a NEW strategy.
	if candID != "" {
		for round := 1; round <= 5; round++ {
			stratKey := fmt.Sprintf("self_learning_recovery_r%d", round)
			if tried[stratKey] {
				continue
			}
			var retryApps []struct{ id, title, emp, reason string }
			if rows, err := store.Pool.Query(ctx, `
				SELECT id, position_title, employer_name, COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')
				FROM applications
				WHERE task_id=$1 AND status IN ('failed','submission_uncertain')
				  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%captcha%'
				  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%turnstile%'
				  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%temporarily restricted%'
				  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%requires login%'
				  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%duplicate%'
				ORDER BY updated_at ASC LIMIT 35
			`, taskID); err == nil {
				for rows.Next() {
					var r struct{ id, title, emp, reason string }
					if rows.Scan(&r.id, &r.title, &r.emp, &r.reason) == nil {
						retryApps = append(retryApps, r)
					}
				}
				rows.Close()
			}
			if len(retryApps) > 0 {
				workerKey := fmt.Sprintf("auto_learner_r%d_%s", round, short)
				modeLabel := "deep_hunt"
				switch round {
				case 1:
					modeLabel = "deep_hunt"
				case 2:
					modeLabel = "field_repair"
				case 3:
					modeLabel = "ats_web_search_fallback"
				case 4:
					modeLabel = "deep_hunt"
				default:
					modeLabel = "field_repair"
				}
				// Consult connected LLM (e.g. LAN Ollama gemma4:12b) for deep root-cause diagnosis & tactical strategy choice!
				llmInsight := ""
				if router != nil {
					var sampleLines []string
					for i, ra := range retryApps {
						if i >= 6 {
							break
						}
						sampleLines = append(sampleLines, fmt.Sprintf("- %s @ %s: %s", ra.title, ra.emp, strings.TrimSpace(ra.reason)))
					}
					type batchPlan struct {
						RootCause       string `json:"root_cause"`
						RecommendedMode string `json:"recommended_mode"`
						TacticalPlan    string `json:"tactical_plan"`
					}
					var bp batchPlan
					pCtx, pCancel := context.WithTimeout(ctx, 45*time.Second)
					if _, err := router.CompleteJSON(pCtx, llm.ChatRequest{
						TaskID:       taskID,
						WorkerID:     workerKey,
						AgentRole:    "planner",
						SystemPrompt: `You are Jobtex-Finder's Deep-Thinking Adaptive Planner. Diagnose why this batch of job applications failed and output ONLY valid JSON: {"root_cause":"...","recommended_mode":"deep_hunt|field_repair|ats_web_search_fallback","tactical_plan":"concise 1-sentence improvement plan"}`,
						Messages:     []llm.ChatMessage{{Role: "user", Content: fmt.Sprintf("Self-Learning Round #%d (%d unsubmitted apps). Sample failures:\n%s", round, len(retryApps), strings.Join(sampleLines, "\n"))}},
					}, &bp); err == nil {
						if m := strings.ToLower(strings.TrimSpace(bp.RecommendedMode)); m == "deep_hunt" || m == "field_repair" || m == "ats_web_search_fallback" {
							modeLabel = m
						}
						llmInsight = strings.TrimSpace(bp.RootCause + " — Plan: " + bp.TacticalPlan)
					}
					pCancel()
				}
				rationale := fmt.Sprintf("Self-Learning Cycle #%d: diagnosed %d unsubmitted/uncertain application(s); pivoting to %s with canonical ATS URL rewrite & learned DOM rules.", round, len(retryApps), modeLabel)
				if llmInsight != "" {
					rationale += " | LLM Deep Plan: " + llmInsight
				}
				registerAutoWorker(ctx, store, workerKey, fmt.Sprintf("Self-Learning Recovery Worker (Round %d)", round), rationale, stratKey, taskID, `["playwright_analyze_form","playwright_fill_submit","verification_auditor"]`)
				added := 0
				for _, ra := range retryApps {
					_, _ = store.Pool.Exec(ctx, `UPDATE applications SET status='ready_for_review', updated_at=NOW() WHERE id=$1`, ra.id)
					if enqueueIntent("browser_apply", workerKey, fmt.Sprintf("self_learn_r%d:%s", round, ra.id), fmt.Sprintf("[Self-Learning R%d / %s] Re-tackle %s @ %s", round, modeLabel, ra.title, ra.emp), 90, nil, map[string]any{
						"application_id":    ra.id,
						"candidate_id":      candID,
						"submission_policy": subPolicy,
						"adaptive_strategy": stratKey,
						"force_strategy":    modeLabel,
					}) {
						added++
					}
				}
				recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, stratKey, fmt.Sprintf("Self-Learning Submission Recovery (Round %d -> %s)", round, modeLabel), rationale, workerKey, added, spawnWorker)
				if added > 0 {
					return adaptivePivotResult{Pivoted: true, StrategyKey: stratKey, SpawnedWorkerKey: workerKey, IntentsAdded: added}
				}
			}
			break
		}
	}

	// Strategy 3: Stealth Camoufox Anti-Detect Recovery
	// When applications fail due to bot-detection signals (403, Access Denied, Cloudflare, empty SPA),
	// retry using the Camoufox stealth Firefox engine via the sidecar WebSocket bridge.
	if candID != "" && !tried["stealth_camoufox"] {
		var botDetected []struct{ id, title, emp, reason string }
		if rows, err := store.Pool.Query(ctx, `
			SELECT id, position_title, employer_name, COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')
			FROM applications
			WHERE task_id=$1 AND status IN ('failed','submission_uncertain')
			  AND (
			    LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%403%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%access denied%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%bot detect%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%anti-bot%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%cloudflare%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%blocked%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%empty spa%'
			    OR LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) LIKE '%access is temporarily restricted%'
			  )
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%captcha%'
			  AND LOWER(COALESCE(auditor_notes,'') || ' ' || COALESCE(notes,'')) NOT LIKE '%turnstile%'
			ORDER BY updated_at ASC LIMIT 20
		`, taskID); err == nil {
			for rows.Next() {
				var r struct{ id, title, emp, reason string }
				if rows.Scan(&r.id, &r.title, &r.emp, &r.reason) == nil {
					botDetected = append(botDetected, r)
				}
			}
			rows.Close()
		}
		if len(botDetected) > 0 {
			workerKey := fmt.Sprintf("auto_stealth_%s", short)
			rationale := fmt.Sprintf("Stealth Camoufox Recovery: detected %d application(s) blocked by bot-detection; retrying with anti-detect Firefox (Camoufox) stealth engine.", len(botDetected))
			registerAutoWorker(ctx, store, workerKey, "Stealth Anti-Detect Recovery Worker", rationale, "stealth_camoufox", taskID, `["playwright_analyze_form","playwright_fill_submit","verification_auditor"]`)
			added := 0
			for _, ra := range botDetected {
				_, _ = store.Pool.Exec(ctx, `UPDATE applications SET status='ready_for_review', updated_at=NOW() WHERE id=$1`, ra.id)
				if enqueueIntent("browser_apply", workerKey, fmt.Sprintf("stealth:%s", ra.id), fmt.Sprintf("[Stealth Camoufox] Re-tackle %s @ %s with anti-detect browser", ra.title, ra.emp), 85, nil, map[string]any{
					"application_id":    ra.id,
					"candidate_id":      candID,
					"submission_policy": subPolicy,
					"adaptive_strategy": "stealth_camoufox",
					"force_strategy":    "stealth_camoufox",
				}) {
					added++
				}
			}
			recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, "stealth_camoufox", "Stealth Camoufox Anti-Detect Recovery", rationale, workerKey, added, spawnWorker)
			if added > 0 {
				return adaptivePivotResult{Pivoted: true, StrategyKey: "stealth_camoufox", SpawnedWorkerKey: workerKey, IntentsAdded: added}
			}
		}
	}

	// Strategy 4: Continuous Multi-Round Goal-Pursuit & Near-Miss Threshold Calibration (6 rounds x 30 roles = up to 180 apps!)
	if candID != "" {
		for round := 1; round <= 6; round++ {
			stratKey := fmt.Sprintf("continuous_goal_pursuit_r%d", round)
			if tried[stratKey] {
				continue
			}
			stepDrop := float64((round - 1) * 6)
			relaxedMin := float64(goal.MinMatchThreshold) - stepDrop
			if relaxedMin < 42 {
				relaxedMin = 42
			}
			var candidates []struct {
				id, title, emp string
				score          float64
			}
			if rows, err := store.Pool.Query(ctx, `
				SELECT v.id, v.title, v.employer_name, jm.overall_score
				FROM vacancies v
				JOIN job_matches jm ON jm.vacancy_id = v.id AND jm.candidate_id = $2
				WHERE v.task_id = $1 AND jm.overall_score >= $3
				  AND v.status NOT IN ('skipped', 'applied')
				  AND NOT EXISTS (
					SELECT 1 FROM applications a
					WHERE a.candidate_id = $2
					  AND (
						a.vacancy_id = v.id
						OR (NULLIF(TRIM(v.application_url),'') IS NOT NULL AND LOWER(TRIM(a.application_url)) = LOWER(TRIM(v.application_url)))
						OR (LOWER(TRIM(a.employer_name)) = LOWER(TRIM(v.employer_name)) AND LOWER(TRIM(a.position_title)) = LOWER(TRIM(v.title)))
					  )
				  )
				ORDER BY jm.overall_score DESC LIMIT 30
			`, taskID, candID, relaxedMin); err == nil {
				for rows.Next() {
					var r struct {
						id, title, emp string
						score          float64
					}
					if rows.Scan(&r.id, &r.title, &r.emp, &r.score) == nil {
						candidates = append(candidates, r)
					}
				}
				rows.Close()
			}
			if len(candidates) > 0 {
				workerKey := fmt.Sprintf("auto_goal_pursuit_r%d_%s", round, short)
				rationale := fmt.Sprintf("Goal-Pursuit Loop #%d: target submissions still unmet; calibrated threshold to >=%.0f%% and dispatched next batch of %d verified IT role(s) via %s.", round, relaxedMin, len(candidates), workerKey)
				registerAutoWorker(ctx, store, workerKey, fmt.Sprintf("Goal-Pursuit Specialist (Round %d)", round), rationale, stratKey, taskID, `["generate_tailored_cv","generate_cover_letter","playwright_fill_submit"]`)
				added := 0
				calPolicy := subPolicy
				if calPolicy == "" {
					calPolicy = "auto_low_risk"
				}
				for _, nm := range candidates {
					if enqueueIntent("prepare_application", workerKey, fmt.Sprintf("goal_pursuit_r%d:%s", round, nm.id), fmt.Sprintf("[Goal Loop R%d] Prepare & apply for %s @ %s (%.0f%%)", round, nm.title, nm.emp, nm.score), 70, nil, map[string]any{
						"vacancy_id":        nm.id,
						"candidate_id":      candID,
						"submission_policy": calPolicy,
						"adaptive_strategy": stratKey,
					}) {
						added++
					}
				}
				recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, stratKey, fmt.Sprintf("Continuous Goal-Pursuit Batch #%d (>=%.0f%%)", round, relaxedMin), rationale, workerKey, added, spawnWorker)
				if added > 0 {
					return adaptivePivotResult{Pivoted: true, StrategyKey: stratKey, SpawnedWorkerKey: workerKey, IntentsAdded: added}
				}
			} else {
				_, _ = store.Pool.Exec(ctx, `
					INSERT INTO task_approaches (task_id, approach_num, strategy_key, title, rationale, status, completed_at)
					VALUES ($1,$2,$3,$4,'No unapplied IT vacancies remaining at this threshold; advancing to discovery expansion.','exhausted',NOW())
					ON CONFLICT (task_id, strategy_key) DO NOTHING
				`, taskID, maxNum+1, stratKey, fmt.Sprintf("Continuous Goal-Pursuit Batch #%d", round))
				maxNum++
				break
			}
		}
	}

	// Strategy 4: Auto-create Semantic Keyword Synonym & Adjacent Title Scout targeting custom URLs or active portals
	if !tried["keyword_synonym_expansion"] && (len(goal.CustomURLs) > 0 || len(goal.PermittedPortals) > 0) {
		expanded := expandRoleSynonyms(goal.JobCategories)
		workerKey := fmt.Sprintf("auto_synonym_scout_%s", short)
		rationale := fmt.Sprintf("Target applications still unmet; auto-created specialist worker %s to run semantic synonym discovery (%s).", workerKey, strings.Join(expanded, ", "))
		registerAutoWorker(ctx, store, workerKey, "Adaptive Synonym & Adjacent-Role Scout", rationale, "keyword_synonym_expansion", taskID, `["discover_portal","discover_custom_url","vacancy_match_score"]`)

		added := 0
		for _, u := range goal.CustomURLs {
			if enqueueIntent("discover_custom_url", workerKey, "synonym_url:"+u, "[Adaptive Synonym Scout] Re-scan "+u+" with expanded adjacent titles", 72, nil, map[string]any{
				"url":          u,
				"keywords":     expanded,
				"countries":    goal.Countries,
				"candidate_id": candID,
				"limit":        60,
			}) {
				added++
			}
		}
		for _, pk := range goal.PermittedPortals {
			if enqueueIntent("discover_portal", workerKey, "synonym_portal:"+pk, "[Adaptive Synonym Scout] Query "+pk+" with expanded adjacent titles", 72, nil, map[string]any{
				"adapter_key":  pk,
				"keywords":     expanded,
				"countries":    goal.Countries,
				"candidate_id": candID,
				"limit":        120,
			}) {
				added++
			}
		}
		recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, "keyword_synonym_expansion", "Semantic Synonym Role Expansion", rationale, workerKey, added, spawnWorker)
		if added > 0 {
			return adaptivePivotResult{Pivoted: true, StrategyKey: "keyword_synonym_expansion", SpawnedWorkerKey: workerKey, IntentsAdded: added}
		}
	}

	// Strategy 5: Region-Aware Broad Multi-Portal Expansion Scout (US vs UK vs Türkiye vs Europe!)
	if !tried["broad_portal_expansion"] {
		workerKey := fmt.Sprintf("auto_portal_expander_%s", short)
		isUSGoal := false
		isUKGoal := false
		isTRGoal := false
		isNLGoal := false
		isGRGoal := false
		isDKGoal := false
		isDEGoal := false
		isCAGoal := false
		isITGoal := false
		isLUGoal := false
		isJOGoal := false
		for _, c := range goal.Countries {
			lc := strings.ToLower(strings.TrimSpace(c))
			if strings.Contains(lc, "united states") || lc == "us" || lc == "usa" || strings.Contains(lc, "america") {
				isUSGoal = true
			}
			if strings.Contains(lc, "united kingdom") || lc == "uk" || strings.Contains(lc, "britain") || strings.Contains(lc, "england") || strings.Contains(lc, "scotland") {
				isUKGoal = true
			}
			if strings.Contains(lc, "turk") || strings.Contains(lc, "türk") || strings.Contains(lc, "istanbul") {
				isTRGoal = true
			}
			if strings.Contains(lc, "netherland") || strings.Contains(lc, "holland") || strings.Contains(lc, "amsterdam") || strings.Contains(lc, "rotterdam") {
				isNLGoal = true
			}
			if strings.Contains(lc, "greece") || strings.Contains(lc, "athens") || strings.Contains(lc, "thessaloniki") || strings.Contains(lc, "hellas") {
				isGRGoal = true
			}
			if strings.Contains(lc, "denmark") || strings.Contains(lc, "danmark") || strings.Contains(lc, "copenhagen") || strings.Contains(lc, "aarhus") {
				isDKGoal = true
			}
			if strings.Contains(lc, "germany") || strings.Contains(lc, "deutschland") || strings.Contains(lc, "berlin") || strings.Contains(lc, "munich") {
				isDEGoal = true
			}
			if strings.Contains(lc, "canada") || strings.Contains(lc, "toronto") || strings.Contains(lc, "vancouver") || strings.Contains(lc, "montreal") {
				isCAGoal = true
			}
			if strings.Contains(lc, "italy") || strings.Contains(lc, "italia") || strings.Contains(lc, "milan") || strings.Contains(lc, "rome") {
				isITGoal = true
			}
			if strings.Contains(lc, "luxembourg") || strings.Contains(lc, "luxemburg") {
				isLUGoal = true
			}
			if strings.Contains(lc, "jordan") || strings.Contains(lc, "amman") {
				isJOGoal = true
			}
		}
		var extraPortals []string
		var regionLabel string
		if isCAGoal && !isUSGoal && !isUKGoal && !isDEGoal {
			extraPortals = []string{"ca_direct", "greenhouse", "ashby", "workable", "remotive"}
			regionLabel = "Canada Direct ATS (Toronto/Vancouver/Montreal) & North America Portals"
		} else if isITGoal && !isUSGoal && !isUKGoal && !isDEGoal {
			extraPortals = []string{"it_direct", "greenhouse", "workable", "ashby", "arbeitnow"}
			regionLabel = "Italy Direct ATS (Milan/Rome/Turin) & European Portals"
		} else if isLUGoal && !isUSGoal && !isUKGoal && !isDEGoal {
			extraPortals = []string{"lu_direct", "greenhouse", "ashby", "workable", "arbeitnow"}
			regionLabel = "Luxembourg Direct ATS (Kirchberg/Esch) & Benelux/EU Portals"
		} else if isJOGoal && !isUSGoal && !isUKGoal && !isDEGoal {
			extraPortals = []string{"jo_direct", "workable", "greenhouse", "ashby", "remotive"}
			regionLabel = "Jordan Direct ATS (Amman) & MENA/Remote Portals"
		} else if isTRGoal && !isUSGoal && !isUKGoal && !isNLGoal && !isGRGoal && !isDKGoal && !isDEGoal {
			extraPortals = []string{"tr_direct", "ashby", "workable", "arbeitnow", "greenhouse"}
			regionLabel = "Türkiye Direct ATS, Warehouse & <=72h Fresh Portals"
		} else if isNLGoal && !isUSGoal && !isUKGoal && !isGRGoal && !isDKGoal && !isDEGoal {
			extraPortals = []string{"nl_direct", "arbeitnow", "ashby", "workable", "greenhouse"}
			regionLabel = "Netherlands Direct ATS, Warehouse/Logistics & Tech Portals"
		} else if isGRGoal && !isUSGoal && !isUKGoal && !isNLGoal && !isDKGoal && !isDEGoal {
			extraPortals = []string{"gr_direct", "workable", "ashby", "arbeitnow", "greenhouse"}
			regionLabel = "Greece Direct ATS (Athens/Thessaloniki), Warehouse & Tech Portals"
		} else if isDKGoal && !isUSGoal && !isUKGoal && !isNLGoal && !isGRGoal && !isDEGoal {
			extraPortals = []string{"dk_direct", "ashby", "workable", "greenhouse", "arbeitnow"}
			regionLabel = "Denmark Direct ATS (Copenhagen/Aarhus), Warehouse & Tech Portals"
		} else if isDEGoal && !isUSGoal && !isUKGoal && !isNLGoal && !isGRGoal && !isDKGoal {
			extraPortals = []string{"de_direct", "arbeitnow", "ashby", "workable", "greenhouse"}
			regionLabel = "Germany Direct ATS (Berlin/Munich/Frankfurt), Warehouse & Tech Portals"
		} else if isUKGoal && !isUSGoal {
			extraPortals = []string{"uk_ashby", "uk_greenhouse", "workable", "arbeitnow"}
			regionLabel = "United Kingdom Direct ATS, Warehouse & Tech Portals"
		} else if isUSGoal {
			extraPortals = []string{"us_ashby", "us_greenhouse"}
			regionLabel = "United States Direct ATS & Remote Tech Portals"
		} else {
			extraPortals = []string{"ashby", "workable", "platsbanken", "arbeitnow", "greenhouse"}
			regionLabel = "Pan-European & Remote Tech Portals"
		}
		broadKeywords := []string{"IT", "Cybersecurity", "Cloud", "DevOps", "System Administrator", "Network Engineer", "Software Engineer", "IT Support", "Security Engineer", "Infrastructure", "Platform Engineer", "Data Engineer", "Site Reliability"}
		if goal.AllCategories {
			broadKeywords = nil
		}
		rationale := fmt.Sprintf("Application target still unmet; auto-created region-aware expansion worker %s to discover fresh roles across %d live adapters (%s).", workerKey, len(extraPortals), regionLabel)
		registerAutoWorker(ctx, store, workerKey, "Adaptive Multi-Portal Expansion Scout", rationale, "broad_portal_expansion", taskID, `["discover_portal","vacancy_match_score"]`)
		added := 0
		for _, pk := range extraPortals {
			if enqueueIntent("discover_portal", workerKey, "expand_portal:"+pk, "[Adaptive Portal Expander] Broad search via "+pk, 70, nil, map[string]any{
				"adapter_key":    pk,
				"keywords":       broadKeywords,
				"countries":      goal.Countries,
				"candidate_id":   candID,
				"limit":          120,
				"max_age_hours":  goal.MaxAgeHours,
				"all_categories": goal.AllCategories,
			}) {
				added++
			}
		}
		recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, "broad_portal_expansion", "Region-Aware Multi-Portal Expansion ("+regionLabel+")", rationale, workerKey, added, spawnWorker)
		if added > 0 {
			return adaptivePivotResult{Pivoted: true, StrategyKey: "broad_portal_expansion", SpawnedWorkerKey: workerKey, IntentsAdded: added}
		}
	}

	// Strategy 6: Auto-create Dead-Letter Recovery Specialist (recovers dead_letter intents cleanly)
	if !tried["assisted_recovery_fallback"] {
		var failedCount int
		_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM task_intents WHERE task_id=$1 AND status='dead_letter'`, taskID).Scan(&failedCount)
		if failedCount > 0 {
			workerKey := fmt.Sprintf("auto_recovery_%s", short)
			rationale := fmt.Sprintf("Detected %d dead-letter intent(s); auto-created recovery specialist %s to retry failed items cleanly.", failedCount, workerKey)
			registerAutoWorker(ctx, store, workerKey, "Adaptive Recovery & Assisted Fallback Worker", rationale, "assisted_recovery_fallback", taskID, `["playwright_analyze_form","generate_tailored_cv"]`)
			tag, _ := store.Pool.Exec(ctx, `
				UPDATE task_intents SET status='pending', retry_count=0, max_retries=2, next_retry_at=NULL, worker_role=$2, error_message='', updated_at=NOW()
				WHERE task_id=$1 AND status='dead_letter'
			`, taskID, workerKey)
			added := int(tag.RowsAffected())
			recordApproachAndPivot(ctx, store, graphs, hub, taskID, goalNodeID, maxNum+1, "assisted_recovery_fallback", "Dead-Letter Recovery & Assisted Fallback", rationale, workerKey, added, spawnWorker)
			if added > 0 {
				return adaptivePivotResult{Pivoted: true, StrategyKey: "assisted_recovery_fallback", SpawnedWorkerKey: workerKey, IntentsAdded: added}
			}
		}
	}

	return adaptivePivotResult{Pivoted: false}
}

func registerAutoWorker(ctx context.Context, store *db.Store, key, name, desc, strategy, taskID, toolsJSON string) {
	prompt := fmt.Sprintf("You are an auto-spawned Jobtex-Finder specialist worker (%s) created dynamically for task %s to execute strategy %q.", name, taskID, strategy)
	_, _ = store.Pool.Exec(ctx, `
		INSERT INTO agent_definitions (agent_key, name, description, system_prompt, agent_type, strategy_tag, enabled, allowed_tools, spawned_for_task_id, runs_count)
		VALUES ($1,$2,$3,$4,'auto_spawned',$5,TRUE,$6::jsonb,$7,1)
		ON CONFLICT (agent_key) DO UPDATE SET runs_count = agent_definitions.runs_count + 1, updated_at = NOW()
	`, key, name, desc, prompt, strategy, toolsJSON, taskID)
}

func recordApproachAndPivot(
	ctx context.Context,
	store *db.Store,
	graphs *GraphService,
	hub *EventHub,
	taskID, goalNodeID string,
	num int,
	strategyKey, title, rationale, workerKey string,
	added int,
	spawnWorker func(workerKey, role string),
) {
	st := "active"
	if added == 0 {
		st = "exhausted"
	}
	_, _ = store.Pool.Exec(ctx, `
		INSERT INTO task_approaches (task_id, approach_num, strategy_key, title, rationale, spawned_worker_key, status, intents_dispatched)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (task_id, strategy_key) DO UPDATE SET status=EXCLUDED.status, intents_dispatched=EXCLUDED.intents_dispatched
	`, taskID, num, strategyKey, title, rationale, workerKey, st, added)

	pNode := graphs.AddExplorationNode(ctx, taskID, "StrategyPivot", strategyKey, fmt.Sprintf("Approach #%d (%s) -> Auto-Spawned %s", num, title, workerKey), st, "planner", map[string]any{
		"strategy": strategyKey, "spawned_worker": workerKey, "rationale": rationale, "intents_dispatched": added,
	})
	if goalNodeID != "" {
		graphs.AddExplorationEdge(ctx, taskID, goalNodeID, pNode, "GOAL_PIVOTS_STRATEGY")
	}
	hub.Publish(ctx, ActivityEvent{
		TaskID: taskID, WorkerID: workerKey, AgentRole: "planner", EventType: "strategy_pivot", Severity: "info",
		Message: fmt.Sprintf("Adaptive Planner pivoted to Approach #%d (%s) and auto-spawned specialist worker %s (%d new intents).", num, title, workerKey, added),
		Data:    map[string]any{"strategy": strategyKey, "worker_key": workerKey, "intents_dispatched": added},
	})
	if added > 0 && spawnWorker != nil {
		spawnWorker(workerKey, workerKey)
	}
}

func expandRoleSynonyms(existing []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		k := strings.ToLower(strings.TrimSpace(s))
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	for _, r := range existing {
		add(r)
		low := strings.ToLower(r)
		switch {
		case strings.Contains(low, "cyber") || strings.Contains(low, "security"):
			add("Information Security Engineer")
			add("Application Security Engineer")
			add("Cloud Security Architect")
			add("Security Operations Engineer")
		case strings.Contains(low, "devsecops") || strings.Contains(low, "devops"):
			add("Platform Security Engineer")
			add("Site Reliability Engineer")
		case strings.Contains(low, "software") || strings.Contains(low, "backend"):
			add("Full Stack Engineer")
			add("Platform Engineer")
		}
	}
	if len(out) == 0 {
		return []string{"Security Engineer", "Cloud Security Engineer", "Platform Engineer"}
	}
	return out
}
