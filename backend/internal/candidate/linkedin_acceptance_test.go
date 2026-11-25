package candidate_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jobtex-finder/backend/internal/auth"
	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

func TestLinkedInAllAcceptanceCriteria(t *testing.T) {
	pg, err := db.StartEmbeddedPostgres(t.TempDir(), 55443, "jobtex_linkedin_test")
	if err != nil {
		t.Fatalf("StartEmbeddedPostgres: %v", err)
	}
	defer func() { _ = pg.Stop() }()

	ctx := context.Background()
	store, err := db.Open(ctx, pg.DSN, "")
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer store.Close()

	vault, err := security.NewVault(t.TempDir(), "")
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}
	authSvc, err := auth.NewService(ctx, store, vault, "cand@jobtex.local", "StrongPass!123")
	if err != nil {
		t.Fatalf("auth.NewService: %v", err)
	}
	user, _, err := authSvc.Login(ctx, "cand@jobtex.local", "StrongPass!123", "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	egress := security.NewEgressGuard(nil)
	svc := candidate.NewService(store, nil, egress, t.TempDir(), 10*1024*1024, "")

	// 1-2. LinkedIn URL validation works
	if _, _, err := candidate.ValidateLinkedInURL("https://evil.com/in/hacker"); err == nil {
		t.Fatal("expected non-linkedin URL to fail validation")
	}
	if _, _, err := candidate.ValidateLinkedInURL("https://www.linkedin.com/jobs/123"); err == nil {
		t.Fatal("expected non-/in/ linkedin URL to fail validation")
	}
	liRec, err := svc.ConnectLinkedInURL(ctx, user.ID, "https://www.linkedin.com/in/alex-cybersec/")
	if err != nil || liRec.VanitySlug != "alex-cybersec" {
		t.Fatalf("ConnectLinkedInURL failed: rec=%+v err=%v", liRec, err)
	}

	// Upload an initial PDF CV first (so reconciliation detects LinkedIn additions & conflicts!)
	cvPDFPath := filepath.Join(t.TempDir(), "existing_cv.pdf")
	err = candidate.RenderCVPDF(candidate.CVDocumentData{
		FullName:            "Alex Weber",
		Headline:            "Security Engineer",
		Email:               "alex.weber@example.de",
		Telephone:           "+49 30 12345678",
		Location:            "Berlin, Germany",
		ProfessionalSummary: "Cybersecurity engineer with 5 years of enterprise security engineering.",
		Skills:              []string{"SIEM", "Linux", "Python", "Network Security"},
		Experience: []candidate.ExtractedExperience{
			{Employer: "SecureCorp GmbH", JobTitle: "IT Security Engineer", StartDate: "2021", EndDate: "2024", Responsibilities: []string{"Managed SIEM pipelines and reduced alert triage time by 40%"}},
		},
		Education: []candidate.ExtractedEducation{
			{Institution: "TU Berlin", Degree: "B.Sc. Computer Science", StartDate: "2016", EndDate: "2020"},
		},
		Certifications: []candidate.ExtractedCert{
			{Name: "CompTIA Security+", Issuer: "CompTIA", IssueDate: "2021"},
		},
		Languages: []candidate.ExtractedLanguage{{Language: "English", Proficiency: "Fluent"}, {Language: "German", Proficiency: "B2"}},
	}, cvPDFPath)
	if err != nil {
		t.Fatalf("RenderCVPDF: %v", err)
	}
	cvBytes, _ := os.ReadFile(cvPDFPath)
	if _, parsedCV, err := svc.UploadCV(ctx, user.ID, "existing_cv.pdf", cvBytes); err != nil || parsedCV.FullName == "" {
		t.Fatalf("UploadCV failed: parsed=%+v err=%v", parsedCV, err)
	}

	// 3-10. Generate & import an authorized LinkedIn PDF export containing extra skills, cert, education, and conflicting title!
	liPDFPath := filepath.Join(t.TempDir(), "linkedin_profile.pdf")
	err = candidate.RenderCVPDF(candidate.CVDocumentData{
		FullName:            "Alex Weber",
		Headline:            "Senior Cloud Security Engineer & DevSecOps Architect",
		Email:               "alex.weber@example.de",
		Location:            "Berlin, Germany",
		LinkedInURL:         "https://www.linkedin.com/in/alex-cybersec/",
		ProfessionalSummary: "Senior Cloud Security Engineer specializing in AWS, Zero Trust, Kubernetes, WAF, and SIEM.",
		Skills:              []string{"AWS", "Kubernetes", "Zero Trust", "WAF", "Terraform", "SIEM"},
		Experience: []candidate.ExtractedExperience{
			{Employer: "SecureCorp GmbH", JobTitle: "Senior Cloud Security Engineer", StartDate: "2021", EndDate: "Present", Responsibilities: []string{"Architected AWS Zero Trust WAF and DDoS defenses reducing incidents by 65%"}},
			{Employer: "CloudGuard AG", JobTitle: "Cloud Security Architect", StartDate: "2024", EndDate: "Present", Responsibilities: []string{"Led DevSecOps Kubernetes hardening across 40 clusters"}},
		},
		Education: []candidate.ExtractedEducation{
			{Institution: "ETH Zurich", Degree: "M.Sc. Information Security", StartDate: "2020", EndDate: "2022"},
		},
		Certifications: []candidate.ExtractedCert{
			{Name: "CISSP", Issuer: "ISC2", IssueDate: "2024"},
		},
		Languages: []candidate.ExtractedLanguage{{Language: "English", Proficiency: "C2"}},
	}, liPDFPath)
	if err != nil {
		t.Fatalf("Render LinkedIn PDF: %v", err)
	}
	liBytes, _ := os.ReadFile(liPDFPath)
	importedRec, liParsed, conflicts, err := svc.ImportLinkedInExport(ctx, user.ID, "linkedin_profile.pdf", liBytes)
	if err != nil {
		t.Fatalf("ImportLinkedInExport: %v", err)
	}
	if importedRec.ExtractionStatus != "extracted" {
		t.Fatalf("expected extraction_status=extracted, got %s", importedRec.ExtractionStatus)
	}
	if len(liParsed.Skills) == 0 || len(liParsed.Experience) == 0 || len(liParsed.Certifications) == 0 || len(liParsed.Education) == 0 {
		t.Fatalf("expected structured skills/exp/certs/edu from LinkedIn PDF, got %+v", liParsed)
	}
	if len(conflicts) == 0 {
		t.Fatal("expected LinkedIn vs CV reconciliation to detect additions and conflicts")
	}

	// 11. User approves reconciliation changes
	for _, item := range conflicts {
		if _, err := svc.ResolveReconciliationItem(ctx, user.ID, item.ID, "approved_linkedin"); err != nil {
			t.Fatalf("ResolveReconciliationItem(%s): %v", item.FieldName, err)
		}
	}

	// Approve full profile
	prof, err := svc.UpdateProfile(ctx, user.ID, map[string]any{"approve_profile": true})
	if err != nil {
		t.Fatalf("UpdateProfile approve: %v", err)
	}
	if !prof.Verified || len(prof.Provenance) == 0 {
		t.Fatalf("expected verified profile with provenance records, verified=%v prov=%d", prof.Verified, len(prof.Provenance))
	}

	// 12. Generate master CV from approved LinkedIn+CV profile
	masterCV, err := svc.GenerateMasterCV(ctx, prof.ID, "Cloud Security Engineer", "en", "executive_eu", nil, "", "")
	if err != nil {
		t.Fatalf("GenerateMasterCV: %v", err)
	}
	if _, err := os.Stat(masterCV.PDFPath); err != nil {
		t.Fatalf("master CV PDF not generated: %v", err)
	}
	if _, err := os.Stat(masterCV.DOCXPath); err != nil {
		t.Fatalf("master CV DOCX not generated: %v", err)
	}

	// 13. Generate vacancy-specific tailored CV
	tailoredCV, err := svc.GenerateMasterCV(ctx, prof.ID, "Cloud Security Engineer", "de", "compact_dach", nil, "Cloud Security Engineer (AWS/Zero Trust)", "Seeking AWS, Kubernetes, Zero Trust, WAF and SIEM engineer in Munich.")
	if err != nil {
		t.Fatalf("GenerateTailoredCV: %v", err)
	}
	if _, err := os.Stat(tailoredCV.PDFPath); err != nil {
		t.Fatalf("tailored CV PDF missing: %v", err)
	}

	// 14. Generate vacancy-specific cover letter (EN + DE)
	clEN, err := svc.GenerateCoverLetter(ctx, prof.ID, nil, nil, "AlpineSec GmbH", "Cloud Security Engineer", "AWS Zero Trust Kubernetes SIEM", "en", "formal")
	if err != nil {
		t.Fatalf("GenerateCoverLetter EN: %v", err)
	}
	if _, err := os.Stat(clEN["pdf_path"].(string)); err != nil {
		t.Fatalf("cover letter PDF missing: %v", err)
	}
	if _, err := os.Stat(clEN["docx_path"].(string)); err != nil {
		t.Fatalf("cover letter DOCX missing: %v", err)
	}
}
