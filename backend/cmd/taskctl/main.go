package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jobtex-finder/backend/internal/agents"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("JOBTEX_POSTGRES_DSN"), "PostgreSQL DSN")
	countriesFlag := flag.String("countries", "", "Comma-separated list of countries to create tasks for (e.g. Germany,Canada,Netherlands,Greece)")
	maxAgeHours := flag.Int("max-age-hours", 96, "Maximum posting age in hours")
	targetApps := flag.Int("target", 0, "Target applications per country task (0 = unlimited)")
	unlimited := flag.Bool("unlimited", true, "Run unlimited applications as long as submittable roles exist")
	minMatch := flag.Int("min-match", 45, "Minimum match score threshold")
	policy := flag.String("policy", "auto_low_risk", "Submission policy (auto_low_risk | fill_and_approve)")
	status := flag.String("status", "running", "Initial task status (running | draft)")
	flag.Parse()

	if strings.TrimSpace(*dsn) == "" {
		*dsn = "postgres://jobtex:jobtex_local_dev@127.0.0.1:55432/jobtex?sslmode=disable"
	}
	if strings.TrimSpace(*countriesFlag) == "" {
		fmt.Fprintln(os.Stderr, "error: -countries is required (e.g. -countries Germany,Canada,Netherlands,Greece)")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	var candID, userID, fullName, headline, currentRole string
	err = pool.QueryRow(ctx, `
		SELECT id, user_id, COALESCE(full_name,''), COALESCE(headline,''), COALESCE(current_role,'')
		FROM candidate_profiles
		ORDER BY completeness_score DESC, created_at ASC
		LIMIT 1
	`).Scan(&candID, &userID, &fullName, &headline, &currentRole)
	if err != nil {
		fmt.Fprintf(os.Stderr, "find candidate profile: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Candidate: %s (id=%s, user_id=%s, role=%s)\n", fullName, candID, userID, currentRole)

	for _, rawC := range strings.Split(*countriesFlag, ",") {
		country := strings.TrimSpace(rawC)
		if country == "" {
			continue
		}
		name := fmt.Sprintf("%s Jobs (<=%dh)", country, *maxAgeHours)
		instruction := fmt.Sprintf(
			"Discover and apply for matching jobs in %s posted within the last %d hours using my candidate profile (%s). Only prepare tailored CV and cover letter when the role is submittable.",
			country, *maxAgeHours, strings.TrimSpace(headline+" "+currentRole),
		)

		goal := agents.ParseGoal(ctx, nil, instruction, nil, nil, *targetApps, *minMatch)
		goal.Countries = []string{country}
		goal.MaxAgeHours = *maxAgeHours
		goal.UnlimitedTarget = *unlimited || *targetApps <= 0
		if goal.UnlimitedTarget {
			goal.ApplicationTarget = 0
		} else {
			goal.ApplicationTarget = *targetApps
		}
		goal.MinMatchThreshold = *minMatch

		if goal.CustomURLs == nil {
			goal.CustomURLs = []string{}
		}
		if goal.PermittedPortals == nil {
			goal.PermittedPortals = []string{}
		}
		if goal.MissingInformation == nil {
			goal.MissingInformation = []string{}
		}

		var taskID string
		err = pool.QueryRow(ctx, `
			INSERT INTO tasks (
				user_id, candidate_id, name, instruction, status, submission_policy,
				target_applications, unlimited_target, worker_concurrency, max_token_budget,
				max_spend_usd, max_duration_minutes, llm_profile_chain, llm_rotate,
				custom_urls, selected_portals, schedule_cron, started_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,8,2000000,25.0,480,$9,FALSE,$10,$11,'',NOW())
			RETURNING id
		`, userID, candID, name, instruction, *status, *policy, goal.ApplicationTarget,
			goal.UnlimitedTarget, []string{}, goal.CustomURLs, goal.PermittedPortals).Scan(&taskID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "insert task for %s: %v\n", country, err)
			os.Exit(1)
		}

		_, err = pool.Exec(ctx, `
			INSERT INTO task_goals (task_id, goal_type, structured_goal, missing_info, status)
			VALUES ($1, 'job_search', $2, $3, 'active')
		`, taskID, goal, goal.MissingInformation)
		if err != nil {
			fmt.Fprintf(os.Stderr, "insert task_goals for %s: %v\n", country, err)
			os.Exit(1)
		}

		fmt.Printf("CREATED task=%s | name=%q | country=%s | max_age_hours=%d | portals=%v | status=%s\n",
			taskID, name, country, goal.MaxAgeHours, goal.PermittedPortals, *status)
	}
}
