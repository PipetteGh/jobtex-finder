package matching_test

import (
	"testing"

	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/matching"
)

func TestWeightedMatchingAndPreferredVsMandatory(t *testing.T) {
	prof := &candidate.FullProfile{
		ID:                  "c1",
		Country:             "Germany",
		YearsOfExperience:   6,
		ProfessionalSummary: "Cloud Security Engineer building AWS Zero Trust, Kubernetes, SIEM, WAF, and Linux automation.",
		Skills: []candidate.SkillRecord{
			{Name: "AWS"}, {Name: "Kubernetes"}, {Name: "Zero Trust"}, {Name: "SIEM"}, {Name: "Python"},
		},
		Education:      []candidate.EducationRecord{{Institution: "TU Berlin", Degree: "M.Sc."}},
		Certifications: []candidate.CertRecord{{Name: "CISSP"}},
		Languages:      []candidate.LanguageRecord{{Language: "English", Proficiency: "Fluent"}},
		Preferences:    map[string]any{"min_salary_eur": 80000},
	}

	sMin, sMax := 85000, 110000
	visa := true
	vac := matching.VacancyInput{
		ID:                "v1",
		Title:             "Senior Cloud Security Engineer",
		EmployerName:      "AlpineSec GmbH",
		Location:          "Munich, Germany",
		Country:           "Germany",
		WorkMode:          "hybrid",
		SalaryMin:         &sMin,
		SalaryMax:         &sMax,
		SalaryCurrency:    "EUR",
		VisaSponsorship:   &visa,
		Description:       "Seeking 5+ years Cloud Security Engineer with AWS, Kubernetes, Zero Trust, SIEM. Nice to have: Rust.",
		RequiredSkills:    []string{"AWS", "Kubernetes", "Zero Trust", "SIEM"},
		PreferredSkills:   []string{"Rust"},
		LanguagesRequired: []string{"English"},
	}

	res := matching.Evaluate(prof, vac, matching.DefaultWeights())
	if res.OverallScore < 80 || res.SuitabilityTier != "strong" {
		t.Fatalf("expected strong match (>=80) even when only preferred skill missing, got %.2f (%s)", res.OverallScore, res.SuitabilityTier)
	}
	if len(res.MissingMandatory) != 0 {
		t.Fatalf("expected 0 missing mandatory skills, got %v", res.MissingMandatory)
	}
	if len(res.MissingPreferred) != 1 || res.MissingPreferred[0] != "Rust" {
		t.Fatalf("expected preferred skill Rust recorded cleanly, got %v", res.MissingPreferred)
	}
}
