package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

// StructuredGoal is produced by the Goal Agent from natural language + structured wizard inputs.
type StructuredGoal struct {
	RefinedObjective   string   `json:"refined_objective,omitempty"`
	Milestones         []string `json:"milestones,omitempty"`
	JobCategories      []string `json:"job_categories"`
	Countries          []string `json:"countries"`
	Cities             []string `json:"cities"`
	EmploymentTypes    []string `json:"employment_types"`
	WorkModes          []string `json:"work_modes"`
	MinSalaryEUR       int      `json:"min_salary_eur"`
	Languages          []string `json:"languages"`
	RequireVisa        bool     `json:"require_visa_sponsorship"`
	MinMatchThreshold  int      `json:"min_match_threshold"`
	ApplicationTarget  int      `json:"application_target"`
	UnlimitedTarget    bool     `json:"unlimited_target"`
	MaxAgeHours        int      `json:"max_age_hours,omitempty"`
	AllCategories      bool     `json:"all_categories,omitempty"`
	SearchWebPortals   bool     `json:"search_web_portals,omitempty"`
	PermittedPortals   []string `json:"permitted_portals"`
	CustomURLs         []string `json:"custom_urls"`
	MissingInformation []string `json:"missing_information"`
}

// ParseGoal runs the Goal Agent + Goal Refinement & Decomposition Skill to translate user natural-language instructions
// into a refined objective, concrete milestones, and structured search constraints.
func ParseGoal(ctx context.Context, router *llm.Router, instruction string, customURLs, selectedPortals []string, targetCount int, minMatch int) StructuredGoal {
	goal := deterministicGoalParse(instruction, customURLs, selectedPortals, targetCount, minMatch)
	// Smart Hybrid Mode: skip LLM Goal call when structured portals/custom URLs are already configured (instant task launch, 0 wasted tokens);
	// use LLM only for unstructured free-form natural language prompts!
	if router != nil && strings.TrimSpace(instruction) != "" && len(selectedPortals) == 0 && len(customURLs) == 0 {
		sys := `You are Jobtex-Finder's Goal Refinement & Decomposition Agent (skill: goal-refinement-decomposer).
Refine the user's raw instruction into a clear, achievable objective and break it down into 5-6 concrete, sequential milestones.
Return ONLY valid JSON with keys:
refined_objective (string), milestones ([]string), job_categories ([]string), countries ([]string), cities ([]string), employment_types ([]string), work_modes ([]string), min_salary_eur (int), languages ([]string), require_visa_sponsorship (bool), min_match_threshold (int), application_target (int), custom_urls ([]string), missing_information ([]string).`
		var llmGoal StructuredGoal
		llmCtx, cancelLLM := context.WithTimeout(ctx, 60*time.Second)
		_, llmErr := router.CompleteJSON(llmCtx, llm.ChatRequest{
			AgentRole:    "goal_agent",
			SystemPrompt: sys,
			Messages:     []llm.ChatMessage{{Role: "user", Content: security.WrapUntrusted("user_instruction", instruction)}},
		}, &llmGoal)
		cancelLLM()
		if llmErr == nil {
			if strings.TrimSpace(llmGoal.RefinedObjective) != "" {
				goal.RefinedObjective = strings.TrimSpace(llmGoal.RefinedObjective)
			}
			if len(llmGoal.Milestones) > 0 {
				goal.Milestones = llmGoal.Milestones
			}
			if len(llmGoal.JobCategories) > 0 {
				goal.JobCategories = llmGoal.JobCategories
			}
			if len(llmGoal.Countries) > 0 {
				goal.Countries = llmGoal.Countries
			}
			if len(llmGoal.Cities) > 0 {
				goal.Cities = llmGoal.Cities
			}
			if llmGoal.MinMatchThreshold > 0 {
				goal.MinMatchThreshold = llmGoal.MinMatchThreshold
			}
			if llmGoal.ApplicationTarget > 0 && targetCount == 0 {
				goal.ApplicationTarget = llmGoal.ApplicationTarget
			}
			if llmGoal.RequireVisa {
				goal.RequireVisa = true
			}
		}
	}
	if goal.RefinedObjective == "" {
		targetDesc := "unlimited matching"
		if !goal.UnlimitedTarget && goal.ApplicationTarget > 0 {
			targetDesc = fmt.Sprintf("up to %d", goal.ApplicationTarget)
		}
		roleDesc := strings.Join(goal.JobCategories, ", ")
		if goal.AllCategories || roleDesc == "" {
			roleDesc = "all matching roles"
		}
		goal.RefinedObjective = fmt.Sprintf("Discover, score (>=%d%% match), prepare verified CV/Cover Letter packages (submittable roles only), and submit %s applications for %s in %s.",
			goal.MinMatchThreshold, targetDesc, roleDesc,
			firstOr(goal.Countries, "target markets"))
	}
	if len(goal.Milestones) == 0 {
		goal.Milestones = buildDefaultMilestones(goal)
	}
	return goal
}

func buildDefaultMilestones(g StructuredGoal) []string {
	sources := append([]string(nil), g.CustomURLs...)
	sources = append(sources, g.PermittedPortals...)
	srcLabel := "configured portals"
	if len(sources) > 0 {
		srcLabel = strings.Join(sources, ", ")
	}
	return []string{
		"Verify candidate CV, LinkedIn provenance, and attachment mode",
		fmt.Sprintf("Discover fresh matching vacancies across %s", srcLabel),
		fmt.Sprintf("Score & shortlist strict domain matches (>= %d%%)", g.MinMatchThreshold),
		"Prepare verified CV & localized Cover Letter packages with QA audit",
		fmt.Sprintf("Auto-fill & submit up to %d eligible forms (triage CAPTCHA/legal gates to Approvals)", g.ApplicationTarget),
		"Verify submission receipts & synthesize self-learned skill playbook",
	}
}

func deterministicGoalParse(instruction string, customURLs, selectedPortals []string, targetCount int, minMatch int) StructuredGoal {
	low := strings.ToLower(instruction)
	g := StructuredGoal{
		EmploymentTypes:   []string{"full-time"},
		WorkModes:         []string{"remote", "hybrid", "onsite"},
		Languages:         []string{"English"},
		MinMatchThreshold: 45,
		ApplicationTarget: 0,
		UnlimitedTarget:   true,
		SearchWebPortals:  true,
		PermittedPortals:  append([]string(nil), selectedPortals...),
		CustomURLs:        append([]string(nil), customURLs...),
	}
	if strings.Contains(low, "remote") && !strings.Contains(low, "onsite") && !strings.Contains(low, "on-site") && !strings.Contains(low, "hybrid") {
		g.WorkModes = []string{"remote"}
	}
	if minMatch > 0 {
		g.MinMatchThreshold = minMatch
	}
	if targetCount > 0 {
		g.ApplicationTarget = targetCount
	} else {
		reTarget := regexp.MustCompile(`(?i)(?:find|apply\s+to|target)\s+(\d{1,4})`)
		if m := reTarget.FindStringSubmatch(instruction); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
				g.ApplicationTarget = n
			}
		} else {
			g.UnlimitedTarget = true
			g.ApplicationTarget = 0
		}
	}
	reThresh := regexp.MustCompile(`(?i)(\d{2})\s*%`)
	if m := reThresh.FindStringSubmatch(instruction); len(m) == 2 && minMatch == 0 {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 40 && n <= 95 {
			g.MinMatchThreshold = n
		}
	}
	reHours := regexp.MustCompile(`(?i)(\d{1,3})\s*(?:hours?|hrs?|\bh\b)`)
	if m := reHours.FindStringSubmatch(instruction); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= 720 {
			g.MaxAgeHours = n
		}
	} else if strings.Contains(low, "3 day") || strings.Contains(low, "three day") {
		g.MaxAgeHours = 72
	} else if strings.Contains(low, "1 day") || strings.Contains(low, "24h") {
		g.MaxAgeHours = 24
	}
	if strings.Contains(low, "not limit") || strings.Contains(low, "don't limit") || strings.Contains(low, "any open job") || strings.Contains(low, "all open job") || strings.Contains(low, "all categories") || strings.Contains(low, "not only it") || regexp.MustCompile(`(?i)\ball\s+(?:\w+\s+)?jobs\b`).MatchString(low) {
		g.AllCategories = true
	}

	// Extract explicit URLs embedded in instruction (e.g. "Visit https://www.stellenanzeigen.de/")
	reURL := regexp.MustCompile(`https?://[^\s"'<>]+`)
	for _, found := range reURL.FindAllString(instruction, -1) {
		clean := strings.TrimRight(found, ".,;)")
		if !containsStr(g.CustomURLs, clean) {
			g.CustomURLs = append(g.CustomURLs, clean)
		}
	}

	roleCatalog := []string{
		"IT Support", "IT Support Specialist", "Helpdesk", "Service Desk", "Desktop Support",
		"Technical Support", "Data Entry", "Data Entry Specialist", "Data Entry Clerk",
		"IT Administrator", "System Administrator", "Network Administrator", "IT Technician",
		"Cybersecurity Engineer", "IT Security Engineer", "Security Architect",
		"Cloud Security Engineer", "Cloud Engineer", "DevOps Engineer", "DevSecOps Engineer", "SOC Analyst",
		"Network Security Engineer", "Network Engineer", "Application Security Engineer",
		"Software Engineer", "Backend Engineer", "Frontend Engineer", "Full Stack Engineer", "Site Reliability Engineer", "QA Engineer", "Data Analyst", "Data Scientist", "Penetration Tester",
		"Product Manager", "Project Manager", "Business Analyst", "Operations Manager", "Supply Chain", "Logistics", "Warehouse Operative",
		"Accountant", "Financial Analyst", "Finance Manager", "Marketing Manager", "Sales Manager", "Account Executive", "Customer Success",
		"HR Specialist", "Recruiter", "Legal Counsel", "Compliance Officer", "Civil Engineer", "Mechanical Engineer", "Electrical Engineer",
		"UX Designer", "UI Designer", "Nurse", "Healthcare", "Consultant", "Teacher", "Administrative Assistant",
	}
	for _, r := range roleCatalog {
		if strings.Contains(low, strings.ToLower(r)) {
			g.JobCategories = append(g.JobCategories, r)
		}
	}
	if len(g.JobCategories) == 0 && !g.AllCategories {
		if strings.Contains(low, "cyber") || strings.Contains(low, "security") || strings.Contains(low, "infosec") {
			g.JobCategories = []string{"Cybersecurity Engineer", "Cloud Security Engineer", "DevSecOps Engineer", "Security Architect"}
		} else if strings.Contains(low, "support") || strings.Contains(low, "data entry") || strings.Contains(low, "data enter") || strings.Contains(low, " it ") {
			g.JobCategories = []string{"IT Support", "Technical Support", "Helpdesk", "Data Entry", "System Administrator", "IT Specialist", "Software Engineer"}
		} else if strings.Contains(low, "all jobs") || strings.Contains(low, "any job") || strings.Contains(low, "general") {
			g.AllCategories = true
		} else {
			// General profession-agnostic default: allow the candidate's own profile & matching engine to score roles across ALL industries!
			g.AllCategories = true
		}
	}

	countryCatalog := []string{
		"Germany", "Austria", "Switzerland", "United Kingdom", "Ireland", "Netherlands", "France",
		"Belgium", "Luxembourg", "Poland", "Czech Republic", "Slovakia", "Slovenia", "Croatia",
		"Sweden", "Norway", "Denmark", "Finland", "Lithuania", "Estonia", "Greece", "Cyprus",
		"Malta", "Albania", "Spain", "Italy", "Portugal", "Turkiye", "Turkey",
		"Ghana", "Nigeria", "Kenya", "South Africa", "Rwanda", "Uganda", "Tanzania", "Ethiopia", "Morocco", "Senegal",
		"Jordan", "United Arab Emirates", "Saudi Arabia", "Qatar", "Egypt",
		"United States", "Canada", "Australia", "New Zealand", "Singapore", "Japan", "South Korea",
		"India", "Philippines", "Indonesia", "Vietnam", "Brazil", "Mexico", "Colombia", "Argentina", "Chile", "Europe",
	}
	for _, c := range countryCatalog {
		if strings.Contains(low, strings.ToLower(c)) ||
			(c == "United Kingdom" && (strings.Contains(low, " uk") || strings.Contains(low, "british"))) ||
			(c == "United States" && (strings.Contains(low, "american") || strings.Contains(low, "america") || strings.Contains(low, "usa") || strings.Contains(low, "u.s.") || regexp.MustCompile(`(?i)\bus\s+jobs\b|\bin\s+us\b`).MatchString(low))) ||
			(c == "Ghana" && strings.Contains(low, "ghanaian")) ||
			(c == "Nigeria" && strings.Contains(low, "nigerian")) ||
			(c == "Kenya" && strings.Contains(low, "kenyan")) ||
			(c == "Netherlands" && strings.Contains(low, "dutch")) ||
			(c == "Greece" && strings.Contains(low, "greek")) ||
			(c == "Canada" && strings.Contains(low, "canadian")) ||
			(c == "Germany" && strings.Contains(low, "german")) {
			if !containsStr(g.Countries, c) {
				g.Countries = append(g.Countries, c)
			}
		}
	}
	if strings.Contains(low, "visa") || strings.Contains(low, "sponsorship") {
		g.RequireVisa = true
	}
	if strings.Contains(low, "german") || strings.Contains(low, "deutsch") {
		g.Languages = append(g.Languages, "German")
	}
	if len(g.PermittedPortals) == 0 && len(g.CustomURLs) == 0 {
		defaults := []string{"arbeitnow", "remotive", "remoteok", "greenhouse", "lever", "smartrecruiters"}
		for _, c := range g.Countries {
			lc := strings.ToLower(c)
			switch {
			case strings.Contains(lc, "united states"):
				defaults = append([]string{"us_ashby", "us_greenhouse"}, defaults...)
			case strings.Contains(lc, "united kingdom"):
				defaults = append([]string{"uk_ashby", "uk_greenhouse"}, defaults...)
			case strings.Contains(lc, "canada"):
				defaults = append([]string{"ca_direct"}, defaults...)
			case strings.Contains(lc, "netherlands"):
				defaults = append([]string{"nl_direct"}, defaults...)
			case strings.Contains(lc, "greece"):
				defaults = append([]string{"gr_direct"}, defaults...)
			case strings.Contains(lc, "italy"):
				defaults = append([]string{"it_direct"}, defaults...)
			case strings.Contains(lc, "luxembourg"):
				defaults = append([]string{"lu_direct"}, defaults...)
			case strings.Contains(lc, "jordan"):
				defaults = append([]string{"jo_direct"}, defaults...)
			case strings.Contains(lc, "germany"):
				defaults = append([]string{"de_direct"}, defaults...)
			}
		}
		g.PermittedPortals = defaults
	}
	return g
}

// TodoItem tracks persistent planner steps across wake-ups and server restarts.
type TodoItem struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Status string `json:"status"` // pending, in_progress, done, skipped
}

// PlannerRound evaluates current task state, candidate/LinkedIn readiness, dual graphs, and dispatches new deduplicated intents.
// If the task goal is unmet and the queue drains (Hard-Floor rule), it invokes AdaptiveStrategyPivot to auto-create a specialist worker & pivot approaches.
func PlannerRound(ctx context.Context, store *db.Store, router *llm.Router, candSvc *candidate.Service, graphs *GraphService, hub *EventHub, taskID string, spawnWorker func(workerKey, role string)) (dispatched int, done bool, err error) {
	var candID, status, subPolicy string
	var targetApps int
	var unlimited bool
	var tokensUsed, maxTokens int64
	var spendUSD, maxSpend float64
	var customURLs, selectedPortals []string

	err = store.Pool.QueryRow(ctx, `
		SELECT COALESCE(candidate_id::text,''), status, submission_policy, target_applications, unlimited_target,
		       tokens_used, max_token_budget, spend_usd, max_spend_usd, custom_urls, selected_portals
		FROM tasks WHERE id=$1
	`, taskID).Scan(&candID, &status, &subPolicy, &targetApps, &unlimited, &tokensUsed, &maxTokens, &spendUSD, &maxSpend, &customURLs, &selectedPortals)
	if err != nil {
		return 0, false, err
	}
	if status != "running" {
		return 0, false, nil
	}

	// Budget guardrails (Section 6: never allow an infinite uncontrolled loop)
	if (maxTokens > 0 && tokensUsed >= maxTokens) || (maxSpend > 0 && spendUSD >= maxSpend) {
		hub.Publish(ctx, ActivityEvent{
			TaskID: taskID, AgentRole: "main_brain", EventType: "budget_limit", Severity: "warning",
			Message: fmt.Sprintf("Task reached configured budget limit (tokens=%d/%d, spend=$%.2f/$%.2f); completing cleanly.", tokensUsed, maxTokens, spendUSD, maxSpend),
		})
		return 0, true, nil
	}

	// Load structured goal
	var goalID string
	var goalJSON []byte
	_ = store.Pool.QueryRow(ctx, `SELECT id, structured_goal FROM task_goals WHERE task_id=$1 ORDER BY created_at ASC LIMIT 1`, taskID).Scan(&goalID, &goalJSON)
	var goal StructuredGoal
	_ = json.Unmarshal(goalJSON, &goal)
	if len(goal.CustomURLs) == 0 {
		goal.CustomURLs = customURLs
	}
	if len(goal.PermittedPortals) == 0 {
		goal.PermittedPortals = selectedPortals
	}

	// Ensure Goal node exists in Exploration Graph
	var goalNodeID string
	_ = store.Pool.QueryRow(ctx, `SELECT id FROM exploration_nodes WHERE task_id=$1 AND node_type='Goal' LIMIT 1`, taskID).Scan(&goalNodeID)
	if goalNodeID == "" {
		goalNodeID = graphs.AddExplorationNode(ctx, taskID, "Goal", goalID, fmt.Sprintf("Target: %d roles (%s)", goal.ApplicationTarget, strings.Join(goal.JobCategories, ", ")), "active", "planner", map[string]any{"goal": goal})
	}

	enqueueIntent := func(intentType, workerRole, dedupKey, title string, priority int, dependsOn []string, payload map[string]any) bool {
		if dependsOn == nil {
			dependsOn = []string{}
		}
		var newID string
		err := store.Pool.QueryRow(ctx, `
			INSERT INTO task_intents (task_id, goal_id, intent_type, worker_role, dedup_key, title, payload, depends_on, priority, status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'pending')
			ON CONFLICT (task_id, dedup_key) DO NOTHING
			RETURNING id
		`, taskID, nullPtr(goalID), intentType, workerRole, dedupKey, title, payload, dependsOn, priority).Scan(&newID)
		if err == nil && newID != "" {
			iNode := graphs.AddExplorationNode(ctx, taskID, "Intent", newID, title, "pending", workerRole, map[string]any{"intent_type": intentType})
			graphs.AddExplorationEdge(ctx, taskID, goalNodeID, iNode, "GOAL_SPAWNS_INTENT")
			dispatched++
			return true
		}
		return false
	}

	// Step 0: Check Candidate & LinkedIn profile readiness (Section 9A.8)
	var todos []TodoItem
	if candID != "" {
		prof, pErr := candSvc.GetFullProfileByID(ctx, candID)
		if pErr == nil {
			hasCV := len(prof.CVVersions) > 0
			hasLinkedIn := prof.LinkedIn != nil && prof.LinkedIn.ExtractionStatus == "extracted"
			if !hasCV && (hasLinkedIn || len(prof.Experience) > 0 || len(prof.Skills) > 0) {
				if enqueueIntent("ensure_master_cv", "cv_intelligence", "ensure_master_cv", "Generate Master CV from approved candidate & LinkedIn profile", 100, nil, map[string]any{
					"candidate_id": candID,
					"role_focus":   firstOr(goal.JobCategories, "Master CV"),
				}) {
					todos = append(todos, TodoItem{Key: "master_cv", Title: "Generate master CV from profile/LinkedIn", Status: "in_progress"})
				}
			} else {
				todos = append(todos, TodoItem{Key: "master_cv", Title: "Verify candidate CV & LinkedIn context", Status: "done"})
			}
		}
	}

	// Step 1: Dispatch custom URL discovery intents (Mode A)
	for _, u := range goal.CustomURLs {
		enqueueIntent("discover_custom_url", "job_discovery", "discover_url:"+u, "Inspect & search vacancies on "+u, 95, nil, map[string]any{
			"url":          u,
			"keywords":     goal.JobCategories,
			"countries":    goal.Countries,
			"candidate_id": candID,
			"limit":        20,
		})
	}
	// Step 2: Dispatch portal discovery intents (Mode B)
	for _, portalKey := range goal.PermittedPortals {
		enqueueIntent("discover_portal", "job_discovery", "discover_portal:"+portalKey, "Search vacancies via portal adapter "+portalKey, 90, nil, map[string]any{
			"adapter_key":    portalKey,
			"keywords":       goal.JobCategories,
			"countries":      goal.Countries,
			"candidate_id":   candID,
			"limit":          120,
			"max_age_hours":  goal.MaxAgeHours,
			"all_categories": goal.AllCategories,
		})
	}
	// Step 2b: Open-Web Live Job & Portal Discovery (NEVER limited to only seeded DB portals!)
	webCountries := goal.Countries
	if len(webCountries) == 0 && goal.SearchWebPortals {
		webCountries = []string{"Remote"}
	}
	if goal.SearchWebPortals || len(goal.PermittedPortals) == 0 {
		for _, country := range webCountries {
			cTrim := strings.TrimSpace(country)
			if cTrim == "" {
				continue
			}
			enqueueIntent("discover_web_search", "job_discovery", "discover_web:"+strings.ToLower(cTrim), "Search live web for job portals & direct ATS roles in "+cTrim, 92, nil, map[string]any{
				"country":       cTrim,
				"keywords":      goal.JobCategories,
				"candidate_id":  candID,
				"max_age_hours": goal.MaxAgeHours,
				"limit":         30,
			})
		}
	}
	todos = append(todos, TodoItem{Key: "discovery", Title: "Discover vacancies across configured portals, custom URLs & live web search", Status: "in_progress"})

	// Step 3: Dispatch Job Analysis intents for discovered vacancies not yet analyzed
	if rows, err := store.Pool.Query(ctx, `
		SELECT id, title, employer_name FROM vacancies
		WHERE task_id=$1 AND status='discovered'
		ORDER BY discovered_at ASC LIMIT 120
	`, taskID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var vid, title, emp string
			if rows.Scan(&vid, &title, &emp) == nil {
				enqueueIntent("analyze_vacancy", "job_analysis", "analyze:"+vid, fmt.Sprintf("Analyze %s at %s", title, emp), 80, nil, map[string]any{
					"vacancy_id":   vid,
					"candidate_id": candID,
				})
			}
		}
	}

	// Count VERIFIED submitted applications toward target (never count failed/draft/review as goal achieved!)
	var submittedCount, inFlightApps int
	_ = store.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM applications
		WHERE task_id=$1 AND status = 'submitted'
	`, taskID).Scan(&submittedCount)
	_ = store.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM applications
		WHERE task_id=$1 AND status IN ('draft','ready_for_review','submitting')
	`, taskID).Scan(&inFlightApps)
	appCount := submittedCount + inFlightApps

	targetReached := !unlimited && goal.ApplicationTarget > 0 && submittedCount >= goal.ApplicationTarget

	// Step 4: For shortlisted vacancies above match threshold without an application yet, dispatch tailor + prepare + apply chain
	if !targetReached && candID != "" {
		minScore := float64(goal.MinMatchThreshold)
		if minScore <= 0 {
			minScore = 60
		}
		// Keep a lean preparation buffer (max 12 ready/in-flight apps) so workers immediately submit via Playwright
		// instead of piling up 200+ tailored packages before submitting application #1!
		remaining := 12 - inFlightApps
		if remaining < 0 {
			remaining = 0
		}
		if !unlimited && goal.ApplicationTarget > 0 {
			rem := goal.ApplicationTarget - submittedCount - inFlightApps
			if rem < remaining {
				remaining = rem
			}
		}
		if remaining > 0 {
			if rows, err := store.Pool.Query(ctx, `
				SELECT v.id, v.title, v.employer_name, v.application_url, jm.overall_score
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
				ORDER BY jm.overall_score DESC LIMIT $4
			`, taskID, candID, minScore, remaining); err == nil {
				defer rows.Close()
				for rows.Next() {
					var vid, title, emp, appURL string
					var score float64
					if rows.Scan(&vid, &title, &emp, &appURL, &score) == nil {
						enqueueIntent("prepare_application", "cv_intelligence", "prep:"+vid, fmt.Sprintf("Generate tailored CV, cover letter & QA for %s @ %s (%.0f%%)", title, emp, score), 70, nil, map[string]any{
							"vacancy_id":        vid,
							"candidate_id":      candID,
							"submission_policy": subPolicy,
						})
					}
				}
			}
		}
	}

	// Step 5: For applications ready for browser automation (status='ready_for_review'), dispatch BrowserAutomationWorker at HIGHEST priority (88 > 70)
	// so tailored packages are submitted LIVE immediately instead of waiting behind preparation batches!
	if rows, err := store.Pool.Query(ctx, `
		SELECT id, position_title, employer_name, application_url FROM applications
		WHERE task_id=$1 AND status='ready_for_review'
		ORDER BY created_at ASC LIMIT 40
	`, taskID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var aid, title, emp, appURL string
			if rows.Scan(&aid, &title, &emp, &appURL) == nil {
				enqueueIntent("browser_apply", "browser_automation", "apply:"+aid, fmt.Sprintf("Open & fill application form for %s @ %s", title, emp), 88, nil, map[string]any{
					"application_id":    aid,
					"candidate_id":      candID,
					"submission_policy": subPolicy,
				})
			}
		}
	}

	// Persist task todolist & progress summary
	var totalVac, analyzedVac, activeIntents, waitingApprovals int
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM vacancies WHERE task_id=$1`, taskID).Scan(&totalVac)
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM vacancies WHERE task_id=$1 AND status <> 'discovered'`, taskID).Scan(&analyzedVac)
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM task_intents WHERE task_id=$1 AND status IN ('pending','claimed','running')`, taskID).Scan(&activeIntents)
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM approval_requests WHERE task_id=$1 AND status='pending'`, taskID).Scan(&waitingApprovals)

	for idx, ms := range goal.Milestones {
		msStatus := "pending"
		switch idx {
		case 0:
			msStatus = "done"
		case 1:
			msStatus = statusIf(totalVac > 0)
		case 2:
			msStatus = statusIf(analyzedVac > 0 && analyzedVac == totalVac)
		case 3:
			msStatus = statusIf(appCount > 0)
		case 4:
			msStatus = statusIf(targetReached)
		case 5:
			msStatus = statusIf(targetReached && activeIntents == 0)
		}
		todos = append(todos, TodoItem{Key: fmt.Sprintf("milestone_%d", idx+1), Title: ms, Status: msStatus})
	}
	todos = append(todos,
		TodoItem{Key: "analysis", Title: fmt.Sprintf("Analyze discovered vacancies (%d/%d)", analyzedVac, totalVac), Status: statusIf(analyzedVac > 0 && analyzedVac == totalVac)},
		TodoItem{Key: "applications", Title: fmt.Sprintf("Prepare & submit applications (%d submitted, %d awaiting approval)", submittedCount, waitingApprovals), Status: statusIf(targetReached)},
	)
	_, _ = store.Pool.Exec(ctx, `
		INSERT INTO task_todolists (task_id, items, version, updated_at) VALUES ($1,$2,1,NOW())
		ON CONFLICT (task_id) DO UPDATE SET items=EXCLUDED.items, version=task_todolists.version+1, updated_at=NOW()
	`, taskID, todos)

	var approachesCount, failedApps int
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM task_approaches WHERE task_id=$1`, taskID).Scan(&approachesCount)
	_ = store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE task_id=$1 AND status IN ('failed','submission_uncertain')`, taskID).Scan(&failedApps)

	progress := map[string]any{
		"vacancies_discovered":   totalVac,
		"vacancies_analyzed":     analyzedVac,
		"applications_total":     appCount,
		"applications_submitted": submittedCount,
		"applications_failed":    failedApps,
		"pending_approvals":      waitingApprovals,
		"active_intents":         activeIntents,
		"adaptive_approaches":    approachesCount,
	}
	_, _ = store.Pool.Exec(ctx, `UPDATE tasks SET progress_summary=$2, updated_at=NOW() WHERE id=$1`, taskID, progress)

	if dispatched > 0 {
		hub.Publish(ctx, ActivityEvent{
			TaskID: taskID, AgentRole: "planner", EventType: "intents_dispatched", Severity: "info",
			Message: fmt.Sprintf("Planner created %d execution intents (vacancies=%d, active_queue=%d).", dispatched, totalVac, activeIntents),
			Data:    map[string]any{"dispatched": dispatched, "active_intents": activeIntents},
		})
	}

	// ARTEX Hard-Floor Adaptive Loop: if the target goal is NOT yet met and no active intents or pending approvals remain,
	// automatically spawn a new specialist worker and pivot to the next self-learning / goal-pursuit approach instead of giving up early!
	if dispatched == 0 && activeIntents == 0 && waitingApprovals == 0 && !targetReached {
		pivot := AdaptiveStrategyPivot(ctx, store, router, graphs, hub, taskID, goalNodeID, candID, subPolicy, goal, enqueueIntent, spawnWorker)
		if pivot.Pivoted && pivot.IntentsAdded > 0 {
			return pivot.IntentsAdded, false, nil
		}
	}

	// Task completes only when no pending/running intents AND no pending human approvals remain (and adaptive strategies satisfied/exhausted)!
	if dispatched == 0 && activeIntents == 0 && waitingApprovals == 0 {
		return 0, true, nil
	}
	return dispatched, false, nil
}

func statusIf(done bool) string {
	if done {
		return "done"
	}
	return "in_progress"
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}

func firstOr(list []string, def string) string {
	if len(list) > 0 && strings.TrimSpace(list[0]) != "" {
		return list[0]
	}
	return def
}

func nullPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
