package candidate

import (
	"strings"
	"testing"
)

func TestTailorCVContentForVacancyPreservesImmutableFactsAndTailorsPerRole(t *testing.T) {
	prof := &FullProfile{
		FullName:          "Alex Morgan",
		Headline:          "IT & Operations Specialist",
		CurrentRole:       "Systems & Operations Engineer",
		Email:             "alex@example.com",
		Country:           "Netherlands",
		LinkedInURL:       "https://linkedin.com/in/alexmorgan",
		YearsOfExperience: 5,
		Education:         []EducationRecord{{Institution: "TU Delft", Degree: "BSc", FieldOfStudy: "Computer Science", EndDate: "2020"}},
	}
	skills := []string{"Linux", "SIEM", "Inventory Management", "Warehouse Logistics", "Kubernetes", "Incident Response"}
	exps := []ExtractedExperience{
		{
			Employer:  "Acme Corp",
			JobTitle:  "Systems & Operations Engineer",
			StartDate: "2021",
			EndDate:   "Present",
			Responsibilities: []string{
				"Coordinated daily warehouse inventory tracking and shipment dispatch workflows",
				"Led SIEM alert triage, Linux server hardening, and incident response playbooks",
			},
		},
	}

	secSkills := PrioritizeSkillsForVacancy(skills, "Cloud Security Engineer Linux SIEM Incident Response")
	h1, s1, e1 := TailorCVContentForVacancy(prof, "Cloud Security Engineer (m/f/d)", "Need Linux, SIEM monitoring, and incident response.", secSkills, exps, "en")

	whSkills := PrioritizeSkillsForVacancy(skills, "Warehouse Operations Coordinator inventory shipment logistics")
	h2, s2, e2 := TailorCVContentForVacancy(prof, "Warehouse Operations Coordinator", "Manage warehouse inventory tracking and shipment dispatch workflows.", whSkills, exps, "en")

	if h1 == h2 {
		t.Fatalf("expected distinct tailored headlines per vacancy, both were %q", h1)
	}
	if s1 == s2 {
		t.Fatalf("expected distinct tailored summaries per vacancy")
	}
	if !strings.Contains(strings.ToLower(e1[0].Responsibilities[0]), "siem") {
		t.Fatalf("expected security bullet ranked first for Security role, got %q", e1[0].Responsibilities[0])
	}
	if !strings.Contains(strings.ToLower(e2[0].Responsibilities[0]), "warehouse") {
		t.Fatalf("expected warehouse bullet ranked first for Warehouse role, got %q", e2[0].Responsibilities[0])
	}
	if e1[0].Employer != "Acme Corp" || e2[0].Employer != "Acme Corp" {
		t.Fatalf("immutable employer name changed")
	}
	if e1[0].StartDate != "2021" || e1[0].EndDate != "Present" {
		t.Fatalf("immutable employment dates changed")
	}
	if e1[0].JobTitle == e2[0].JobTitle {
		t.Fatalf("expected work experience role framing to adapt per vacancy, both were %q", e1[0].JobTitle)
	}
}
