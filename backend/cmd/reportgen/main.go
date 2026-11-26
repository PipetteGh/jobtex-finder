package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-pdf/fpdf"
)

func main() {
	outPath := filepath.Join("..", "jobs_applied.pdf")
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Title Banner
	pdf.SetTextColor(15, 76, 129)
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 9, tr("Jobtex-Finder — Live Application & Verification Report"), "", 1, "L", false, 0, "")
	pdf.SetTextColor(75, 85, 99)
	pdf.SetFont("Helvetica", "", 9.5)
	pdf.CellFormat(0, 5, tr("Candidate: Peter Borngreat-Mensah  |  Email: peterborngreatmensah@gmail.com  |  Date: 2026-11-26"), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, tr("LLM Endpoint: http://192.168.101.60:11434/v1 (Model: gemma4:12b)  |  LinkedIn: https://linkedin.com/in/peterborngreatmensah"), "", 1, "L", false, 0, "")
	pdf.Ln(2)
	pdf.SetDrawColor(15, 76, 129)
	pdf.SetLineWidth(0.6)
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(5)

	addSection := func(title string) {
		if pdf.GetY() > 255 {
			pdf.AddPage()
		}
		pdf.SetTextColor(15, 76, 129)
		pdf.SetFont("Helvetica", "B", 11.5)
		pdf.CellFormat(0, 6.5, tr(title), "", 1, "L", false, 0, "")
		pdf.SetDrawColor(215, 220, 228)
		pdf.SetLineWidth(0.25)
		pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
		pdf.Ln(2.5)
		pdf.SetTextColor(30, 35, 42)
		pdf.SetFont("Helvetica", "", 9.5)
	}

	// 1. Executive Summary & Actions Taken
	addSection("1. Summary of Work Performed & Quality Assurance Fixes")
	bullets := []string{
		"Cleaned Candidate Profile: Purged messy PDF-split tokens and verified exact Universities & Programmes (WorldQuant University MSc Financial Engineering; University of Ghana MSc Computer Science - Cybersecurity & AI; University for Development Studies BSc Information Technology & Systems, First Class FGPA 4.71/5.00; ALX Academy AWS Cloud Computing & Solutions Architecture) and 16 relevant IT/Cybersecurity/Cloud certifications.",
		"Upgraded CV & Cover Letter Typography (PDF & DOCX): Fixed horizontal title/date overlaps, added Calibri formatting and section borders in DOCX, stripped stray LLM markdown/refusal text in Cover Letters, and ensured ATS-standard section headers.",
		"Added cv-layout-alignment-qa Skill & Gate: Created skills/cv-layout-alignment-qa/SKILL.md and wired ValidateCVAndLetterLayout into the pre-apply QA pipeline so malformed or misaligned CVs/letters are blocked before submission.",
		"LinkedIn-to-Full-CV Generator: Added POST /api/candidate/linkedin/generate-cv and UI controls on /candidate to generate a full, readable, executive-standard CV (PDF + DOCX) directly from a connected/imported LinkedIn profile.",
		"Ollama /v1 Endpoint & Browser Verification Fix: Switched Ollama to http://192.168.101.60:11434/v1 (gemma4:12b) and fixed browserEngine.ts so external-redirect or newsletter-only pages are never falsely marked as submitted.",
	}
	for _, b := range bullets {
		pdf.MultiCell(0, 4.6, tr("• "+b), "", "L", false)
		pdf.Ln(1)
	}
	pdf.Ln(2)

	// 2. Jobs Applied & Attempted Outcome Table
	addSection("2. Detailed Audit of Jobs Applied For & Attempted")
	type jobRow struct {
		role     string
		employer string
		portal   string
		status   string
		details  string
	}
	rows := []jobRow{
		{
			"Cloud Architect (m/w/d) — Hamburg",
			"Royal Runtimes GmbH",
			"Arbeitnow",
			"CONFIRMED SUBMITTED",
			"Submitted via Playwright with CV_Peter_Borngreat_Mensah_2026_2.pdf & peterborngreatmensah@gmail.com. Confirmation: 'Your job application has been sent successfully. Good luck!' Screenshot: data/browser-screenshots/confirmation_1795643912318_6351b1.png.",
		},
		{
			"Cloud Infrastructure Engineer — Munich",
			"Microagi",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow Apply button redirects to external employer ATS; no direct form on Arbeitnow. Fixed browserEngine.ts to prevent false-positive submission.",
		},
		{
			"Data Delivery Engineer — Munich",
			"Microagi",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow listing redirects externally to employer careers page.",
		},
		{
			"Full Stack Software Developer (React/Python/PostgreSQL)",
			"isaraerospace",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow listing redirects externally to employer careers page.",
		},
		{
			"PMT Architect (All genders)",
			"Skdse",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow listing redirects externally to employer careers page.",
		},
		{
			"GTM & Growth Engineer — Berlin",
			"Cosuno",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow listing redirects externally to employer careers page.",
		},
		{
			"Working Student Systems Engineering (m/f/d)",
			"isaraerospace",
			"Arbeitnow",
			"External Redirect (Not Submitted)",
			"Arbeitnow listing redirects externally to employer careers page.",
		},
		{
			"IT Security- und Netzwerkadministrator / Systemadministrator / IT-Administrator (40+ IT roles)",
			"Various German IT Employers",
			"stellenanzeigen.de",
			"Discovered & Tailored (External ATS)",
			"Discovered 40+ German IT/Cybersecurity vacancies on stellenanzeigen.de/jobs/it/ and generated tailored CVs/cover letters; Apply links redirect to third-party employer portals.",
		},
		{
			"Data Center Infrastructure Management (DCIM) Admin & Data Center Architect",
			"Cloudflare",
			"Greenhouse",
			"Paused at Legal/Work-Auth Gate",
			"Inspected live Greenhouse form (19-22 fields including US work authorization, visa sponsorship, and EEO declarations). Paused per safety policy to avoid guessing legal declarations.",
		},
	}

	for _, r := range rows {
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}
		pdf.SetFont("Helvetica", "B", 9.6)
		pdf.SetTextColor(20, 25, 33)
		pdf.MultiCell(0, 4.8, tr(fmt.Sprintf("%s — %s (%s)", r.role, r.employer, r.portal)), "", "L", false)
		if r.status == "CONFIRMED SUBMITTED" {
			pdf.SetTextColor(5, 120, 85)
		} else if r.status == "Paused at Legal/Work-Auth Gate" {
			pdf.SetTextColor(180, 83, 9)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.SetFont("Helvetica", "B", 8.8)
		pdf.CellFormat(0, 4.5, tr("Status: "+r.status), "", 1, "L", false, 0, "")
		pdf.SetTextColor(45, 55, 72)
		pdf.SetFont("Helvetica", "", 8.9)
		pdf.MultiCell(0, 4.4, tr(r.details), "", "L", false)
		pdf.Ln(2)
	}

	// 3. Generated Documents & Telemetry
	addSection("3. Generated Documents & Ollama /v1 Telemetry")
	pdf.MultiCell(0, 4.6, tr("• Master CV (PDF & DOCX): Clean executive layout verified via cv-layout-alignment-qa skill in data/generated/ef83669f-bde4-4e8c-ac9f-59cff18541bc/cvs/."), "", "L", false)
	pdf.MultiCell(0, 4.6, tr("• Tailored Cover Letters (PDF & DOCX): Cleanly formatted business letters without markdown artifacts in data/generated/ef83669f-bde4-4e8c-ac9f-59cff18541bc/cover_letters/."), "", "L", false)
	pdf.MultiCell(0, 4.6, tr("• LLM Provider Verified: http://192.168.101.60:11434/v1 (gemma4:12b, OpenAI-compatible /v1 endpoint, 6 models discovered, 0 USD external spend)."), "", "L", false)

	if err := pdf.OutputFileAndClose(outPath); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Println("Wrote", outPath)
}
