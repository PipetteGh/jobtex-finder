package agents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

// GenerateInterviewPrep runs the Interview Preparation Agent (§27 #2) for an application/interview.
func GenerateInterviewPrep(ctx context.Context, store *db.Store, router *llm.Router, candSvc *candidate.Service, appID string) (map[string]any, error) {
	var candID, vacID, employer, pos, desc string
	var reqSkills []string
	err := store.Pool.QueryRow(ctx, `
		SELECT a.candidate_id, a.vacancy_id, a.employer_name, a.position_title,
		       COALESCE(v.description_raw,''), COALESCE(v.required_skills,'[]'::jsonb)
		FROM applications a LEFT JOIN vacancies v ON v.id = a.vacancy_id
		WHERE a.id=$1
	`, appID).Scan(&candID, &vacID, &employer, &pos, &desc, &reqSkills)
	if err != nil {
		return nil, err
	}
	prof, _ := candSvc.GetFullProfileByID(ctx, candID)

	techQ := []string{
		fmt.Sprintf("Walk through your hands-on architecture experience relevant to %s.", pos),
		fmt.Sprintf("How would you design defense-in-depth and monitoring controls for %s's stack (%s)?", employer, strings.Join(reqSkills, ", ")),
		"Describe a production security incident or engineering failure you diagnosed and permanently remediated.",
		"How do you automate security/quality verification inside CI/CD pipelines without slowing engineering velocity?",
	}
	behavQ := []string{
		"Tell me about a time you influenced stakeholders to adopt a critical security or architectural change.",
		"How do you prioritize competing risks when delivery deadlines are tight?",
		fmt.Sprintf("Why are you interested in joining %s specifically in this %s role?", employer, pos),
	}
	gapNotes := []string{"Prepare concise stories backed by verified metrics from your CV and LinkedIn profile."}
	brief := fmt.Sprintf("Interview preparation brief for %s at %s. Focus on demonstrating verified achievements aligned to %s.", pos, employer, strings.Join(reqSkills, ", "))

	if router != nil && prof != nil {
		var llmPrep struct {
			TechnicalQuestions  []string `json:"technical_questions"`
			BehavioralQuestions []string `json:"behavioral_questions"`
			CompanyBrief        string   `json:"company_brief"`
			GapMitigationNotes  []string `json:"gap_mitigation_notes"`
		}
		llmCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		defer cancel()
		if _, err := router.CompleteJSON(llmCtx, llm.ChatRequest{
			AgentRole:    "interview_prep",
			SystemPrompt: "Generate realistic technical and behavioral interview questions grounded in the job description. Return JSON: {technical_questions:[], behavioral_questions:[], company_brief:string, gap_mitigation_notes:[]}.",
			Messages: []llm.ChatMessage{{
				Role:    "user",
				Content: fmt.Sprintf("Employer: %s\nRole: %s\n%s", employer, pos, security.WrapUntrusted("vacancy_description", desc)),
			}},
		}, &llmPrep); err == nil && len(llmPrep.TechnicalQuestions) > 0 {
			techQ = llmPrep.TechnicalQuestions
			if len(llmPrep.BehavioralQuestions) > 0 {
				behavQ = llmPrep.BehavioralQuestions
			}
			if llmPrep.CompanyBrief != "" {
				brief = llmPrep.CompanyBrief
			}
			if len(llmPrep.GapMitigationNotes) > 0 {
				gapNotes = llmPrep.GapMitigationNotes
			}
		}
	}

	var prepID string
	err = store.Pool.QueryRow(ctx, `
		INSERT INTO interview_preps (application_id, vacancy_id, technical_questions, behavioral_questions, company_brief, gap_mitigation_notes)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id
	`, appID, nullPtr(vacID), techQ, behavQ, brief, gapNotes).Scan(&prepID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"id": prepID, "application_id": appID, "employer": employer, "position": pos,
		"technical_questions": techQ, "behavioral_questions": behavQ,
		"company_brief": brief, "gap_mitigation_notes": gapNotes,
	}, nil
}

// GetPerformanceIntelligence computes §27 #5 analytics across CV versions, countries, and portals.
func GetPerformanceIntelligence(ctx context.Context, store *db.Store) map[string]any {
	return GetPerformanceIntelligenceForCandidate(ctx, store, "")
}

// GetPerformanceIntelligenceForCandidate computes per-user isolated analytics scoped strictly to candidateID.
func GetPerformanceIntelligenceForCandidate(ctx context.Context, store *db.Store, candidateID string) map[string]any {
	byCountry := []map[string]any{}
	if rows, err := store.Pool.Query(ctx, `
		SELECT COALESCE(NULLIF(country,''),'Global'), COUNT(*),
		       COUNT(*) FILTER (WHERE status='submitted'),
		       COUNT(*) FILTER (WHERE status IN ('interview','offer')),
		       COALESCE(ROUND(AVG(match_score),1), 0)
		FROM applications
		WHERE ($1 = '' OR candidate_id::text = $1)
		GROUP BY 1 ORDER BY 2 DESC LIMIT 12
	`, candidateID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var c string
			var total, sub, iv int
			var avg float64
			if rows.Scan(&c, &total, &sub, &iv, &avg) == nil {
				byCountry = append(byCountry, map[string]any{"country": c, "total": total, "submitted": sub, "interviews": iv, "avg_match": avg})
			}
		}
	}
	byPortal := []map[string]any{}
	if rows, err := store.Pool.Query(ctx, `
		SELECT COALESCE(NULLIF(source_portal,''),'Custom'), COUNT(*),
		       COUNT(*) FILTER (WHERE status='submitted'),
		       COALESCE(ROUND(AVG(match_score),1), 0)
		FROM applications
		WHERE ($1 = '' OR candidate_id::text = $1)
		GROUP BY 1 ORDER BY 2 DESC LIMIT 12
	`, candidateID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var p string
			var total, sub int
			var avg float64
			if rows.Scan(&p, &total, &sub, &avg) == nil {
				byPortal = append(byPortal, map[string]any{"portal": p, "total": total, "submitted": sub, "avg_match": avg})
			}
		}
	}
	byCV := []map[string]any{}
	if rows, err := store.Pool.Query(ctx, `
		SELECT COALESCE(cv.role_focus, 'Default'), COUNT(a.id),
		       COUNT(a.id) FILTER (WHERE a.status IN ('interview','offer')),
		       COALESCE(ROUND(AVG(a.match_score),1), 0)
		FROM applications a LEFT JOIN cv_versions cv ON cv.id = a.cv_version_id
		WHERE ($1 = '' OR a.candidate_id::text = $1)
		GROUP BY 1 ORDER BY 2 DESC LIMIT 10
	`, candidateID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var role string
			var total, iv int
			var avg float64
			if rows.Scan(&role, &total, &iv, &avg) == nil {
				byCV = append(byCV, map[string]any{"cv_focus": role, "applications": total, "interviews": iv, "avg_match": avg})
			}
		}
	}
	return map[string]any{
		"by_country":    byCountry,
		"by_portal":     byPortal,
		"by_cv_version": byCV,
	}
}
