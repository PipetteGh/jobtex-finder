package candidate

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-pdf/fpdf"
)

// CVDocumentData holds verified candidate data ready to render into PDF and DOCX.
type CVDocumentData struct {
	FullName            string                `json:"full_name"`
	Headline            string                `json:"headline"`
	Email               string                `json:"email"`
	Telephone           string                `json:"telephone"`
	Location            string                `json:"location"`
	LinkedInURL         string                `json:"linkedin_url"`
	GitHubURL           string                `json:"github_url"`
	PortfolioURL        string                `json:"portfolio_url"`
	ProfessionalSummary string                `json:"professional_summary"`
	Skills              []string              `json:"skills"`
	Experience          []ExtractedExperience `json:"experience"`
	Education           []ExtractedEducation  `json:"education"`
	Certifications      []ExtractedCert       `json:"certifications"`
	Languages           []ExtractedLanguage   `json:"languages"`
	Language            string                `json:"language"` // en, de
	Template            string                `json:"template"` // executive_eu, modern_tech, compact_dach
}

// RenderCVPDF creates a clean, ATS-friendly, downloadable PDF CV at outPath.
func RenderCVPDF(data CVDocumentData, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	pdfDoc := fpdf.New("P", "mm", "A4", "")
	pdfDoc.SetMargins(16, 15, 16)
	pdfDoc.SetAutoPageBreak(true, 14)
	pdfDoc.AddPage()

	tr := pdfDoc.UnicodeTranslatorFromDescriptor("")
	accentR, accentG, accentB := 15, 76, 129 // executive_eu navy
	if data.Template == "modern_tech" {
		accentR, accentG, accentB = 16, 118, 110
	} else if data.Template == "compact_dach" {
		accentR, accentG, accentB = 45, 55, 72
	}

	// Header
	pdfDoc.SetTextColor(accentR, accentG, accentB)
	pdfDoc.SetFont("Helvetica", "B", 20)
	pdfDoc.CellFormat(0, 9, tr(nonEmpty(data.FullName, "Candidate Profile")), "", 1, "L", false, 0, "")

	if data.Headline != "" {
		pdfDoc.SetTextColor(60, 65, 75)
		pdfDoc.SetFont("Helvetica", "B", 11)
		pdfDoc.CellFormat(0, 6, tr(data.Headline), "", 1, "L", false, 0, "")
	}

	contactParts := compactStrings(data.Email, data.Telephone, data.Location, data.LinkedInURL, data.GitHubURL, data.PortfolioURL)
	if len(contactParts) > 0 {
		pdfDoc.SetTextColor(90, 95, 105)
		pdfDoc.SetFont("Helvetica", "", 9)
		pdfDoc.MultiCell(0, 4.5, tr(strings.Join(contactParts, "  |  ")), "", "L", false)
	}
	pdfDoc.Ln(2)
	pdfDoc.SetDrawColor(accentR, accentG, accentB)
	pdfDoc.SetLineWidth(0.6)
	pdfDoc.Line(16, pdfDoc.GetY(), 194, pdfDoc.GetY())
	pdfDoc.Ln(4)

	labels := sectionLabels(data.Language)
	addHeading := func(title string) {
		pdfDoc.SetTextColor(accentR, accentG, accentB)
		pdfDoc.SetFont("Helvetica", "B", 11)
		pdfDoc.CellFormat(0, 6.5, tr(strings.ToUpper(title)), "", 1, "L", false, 0, "")
		pdfDoc.SetTextColor(30, 35, 42)
		pdfDoc.SetFont("Helvetica", "", 9.5)
	}

	if data.ProfessionalSummary != "" {
		addHeading(labels["summary"])
		pdfDoc.MultiCell(0, 4.8, tr(data.ProfessionalSummary), "", "L", false)
		pdfDoc.Ln(3)
	}

	if len(data.Skills) > 0 {
		addHeading(labels["skills"])
		pdfDoc.MultiCell(0, 4.8, tr(strings.Join(data.Skills, "  •  ")), "", "L", false)
		pdfDoc.Ln(3)
	}

	if len(data.Experience) > 0 {
		addHeading(labels["experience"])
		for _, exp := range data.Experience {
			pdfDoc.SetFont("Helvetica", "B", 10)
			titleLine := exp.JobTitle
			if exp.Employer != "" {
				titleLine = fmt.Sprintf("%s — %s", exp.JobTitle, exp.Employer)
			}
			dates := strings.TrimSpace(exp.StartDate + " - " + nonEmpty(exp.EndDate, "Present"))
			if exp.StartDate == "" && exp.EndDate == "" {
				dates = ""
			}
			pdfDoc.CellFormat(132, 5.5, tr(titleLine), "", 0, "L", false, 0, "")
			pdfDoc.SetFont("Helvetica", "I", 9)
			pdfDoc.CellFormat(46, 5.5, tr(dates), "", 1, "R", false, 0, "")
			pdfDoc.SetFont("Helvetica", "", 9.2)
			if exp.Description != "" {
				pdfDoc.MultiCell(0, 4.5, tr(exp.Description), "", "L", false)
			}
			for _, b := range exp.Responsibilities {
				pdfDoc.MultiCell(0, 4.4, tr("• "+b), "", "L", false)
			}
			for _, a := range exp.Achievements {
				if !containsString(exp.Responsibilities, a) {
					pdfDoc.MultiCell(0, 4.4, tr("• "+a), "", "L", false)
				}
			}
			pdfDoc.Ln(2)
		}
	}

	if len(data.Certifications) > 0 {
		addHeading(labels["certifications"])
		for _, c := range data.Certifications {
			line := c.Name
			if c.Issuer != "" {
				line += " (" + c.Issuer + ")"
			}
			if c.IssueDate != "" {
				line += " — " + c.IssueDate
			}
			pdfDoc.MultiCell(0, 4.5, tr("• "+line), "", "L", false)
		}
		pdfDoc.Ln(2)
	}

	if len(data.Education) > 0 {
		addHeading(labels["education"])
		for _, e := range data.Education {
			line := compactStrings(e.Degree, e.FieldOfStudy, e.Institution)
			if e.StartDate != "" || e.EndDate != "" {
				line = append(line, strings.TrimSpace(e.StartDate+"-"+e.EndDate))
			}
			pdfDoc.MultiCell(0, 4.5, tr("• "+strings.Join(line, " | ")), "", "L", false)
		}
		pdfDoc.Ln(2)
	}

	if len(data.Languages) > 0 {
		addHeading(labels["languages"])
		var langs []string
		for _, l := range data.Languages {
			langs = append(langs, fmt.Sprintf("%s (%s)", l.Language, l.Proficiency))
		}
		pdfDoc.MultiCell(0, 4.5, tr(strings.Join(langs, "  •  ")), "", "L", false)
	}

	return pdfDoc.OutputFileAndClose(outPath)
}

// RenderCVDOCX writes a standards-compliant OOXML .docx file at outPath.
func RenderCVDOCX(data CVDocumentData, outPath string) error {
	labels := sectionLabels(data.Language)
	var paras []docxParagraph
	paras = append(paras, docxParagraph{Text: nonEmpty(data.FullName, "Candidate Profile"), Bold: true, SizeHalfPts: 36})
	if data.Headline != "" {
		paras = append(paras, docxParagraph{Text: data.Headline, Bold: true, SizeHalfPts: 24})
	}
	contact := compactStrings(data.Email, data.Telephone, data.Location, data.LinkedInURL, data.GitHubURL)
	if len(contact) > 0 {
		paras = append(paras, docxParagraph{Text: strings.Join(contact, " | "), SizeHalfPts: 18})
	}
	if data.ProfessionalSummary != "" {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["summary"]), Bold: true, SizeHalfPts: 22})
		paras = append(paras, docxParagraph{Text: data.ProfessionalSummary, SizeHalfPts: 20})
	}
	if len(data.Skills) > 0 {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["skills"]), Bold: true, SizeHalfPts: 22})
		paras = append(paras, docxParagraph{Text: strings.Join(data.Skills, ", "), SizeHalfPts: 20})
	}
	if len(data.Experience) > 0 {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["experience"]), Bold: true, SizeHalfPts: 22})
		for _, exp := range data.Experience {
			hdr := fmt.Sprintf("%s — %s (%s - %s)", exp.JobTitle, exp.Employer, exp.StartDate, nonEmpty(exp.EndDate, "Present"))
			paras = append(paras, docxParagraph{Text: hdr, Bold: true, SizeHalfPts: 20})
			if exp.Description != "" {
				paras = append(paras, docxParagraph{Text: exp.Description, SizeHalfPts: 20})
			}
			for _, r := range exp.Responsibilities {
				paras = append(paras, docxParagraph{Text: "• " + r, SizeHalfPts: 20})
			}
		}
	}
	if len(data.Certifications) > 0 {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["certifications"]), Bold: true, SizeHalfPts: 22})
		for _, c := range data.Certifications {
			paras = append(paras, docxParagraph{Text: fmt.Sprintf("• %s (%s) %s", c.Name, c.Issuer, c.IssueDate), SizeHalfPts: 20})
		}
	}
	if len(data.Education) > 0 {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["education"]), Bold: true, SizeHalfPts: 22})
		for _, e := range data.Education {
			paras = append(paras, docxParagraph{Text: fmt.Sprintf("• %s %s — %s (%s-%s)", e.Degree, e.FieldOfStudy, e.Institution, e.StartDate, e.EndDate), SizeHalfPts: 20})
		}
	}
	if len(data.Languages) > 0 {
		paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["languages"]), Bold: true, SizeHalfPts: 22})
		var ls []string
		for _, l := range data.Languages {
			ls = append(ls, fmt.Sprintf("%s (%s)", l.Language, l.Proficiency))
		}
		paras = append(paras, docxParagraph{Text: strings.Join(ls, ", "), SizeHalfPts: 20})
	}
	return writeDOCX(outPath, paras)
}

// RenderLetterPDF renders a formal cover letter to PDF at outPath.
func RenderLetterPDF(title, senderHeader, bodyText, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	pdfDoc := fpdf.New("P", "mm", "A4", "")
	pdfDoc.SetMargins(20, 20, 20)
	pdfDoc.SetAutoPageBreak(true, 18)
	pdfDoc.AddPage()
	tr := pdfDoc.UnicodeTranslatorFromDescriptor("")

	if senderHeader != "" {
		pdfDoc.SetTextColor(15, 76, 129)
		pdfDoc.SetFont("Helvetica", "B", 13)
		pdfDoc.MultiCell(0, 6, tr(senderHeader), "", "L", false)
		pdfDoc.Ln(3)
	}
	if title != "" {
		pdfDoc.SetTextColor(30, 35, 42)
		pdfDoc.SetFont("Helvetica", "B", 11)
		pdfDoc.MultiCell(0, 6, tr(title), "", "L", false)
		pdfDoc.Ln(3)
	}
	pdfDoc.SetTextColor(35, 40, 48)
	pdfDoc.SetFont("Helvetica", "", 10.5)
	for _, para := range strings.Split(normalizeNewlines(bodyText), "\n\n") {
		pdfDoc.MultiCell(0, 5.5, tr(strings.TrimSpace(para)), "", "L", false)
		pdfDoc.Ln(3)
	}
	return pdfDoc.OutputFileAndClose(outPath)
}

// RenderLetterDOCX renders a formal cover letter to valid OOXML .docx at outPath.
func RenderLetterDOCX(title, senderHeader, bodyText, outPath string) error {
	var paras []docxParagraph
	if senderHeader != "" {
		paras = append(paras, docxParagraph{Text: senderHeader, Bold: true, SizeHalfPts: 26})
	}
	if title != "" {
		paras = append(paras, docxParagraph{Text: title, Bold: true, SizeHalfPts: 22})
	}
	for _, p := range strings.Split(normalizeNewlines(bodyText), "\n\n") {
		if t := strings.TrimSpace(p); t != "" {
			paras = append(paras, docxParagraph{Text: t, SizeHalfPts: 22})
		}
	}
	return writeDOCX(outPath, paras)
}

type docxParagraph struct {
	Text        string
	Bold        bool
	SizeHalfPts int
}

func writeDOCX(outPath string, paras []docxParagraph) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

	var bodyXML strings.Builder
	bodyXML.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, p := range paras {
		var esc bytes.Buffer
		_ = xml.EscapeText(&esc, []byte(p.Text))
		sz := p.SizeHalfPts
		if sz <= 0 {
			sz = 20
		}
		boldTag := ""
		if p.Bold {
			boldTag = "<w:b/>"
		}
		fmt.Fprintf(&bodyXML, `<w:p><w:r><w:rPr>%s<w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, boldTag, sz, esc.String())
	}
	bodyXML.WriteString(`</w:body></w:document>`)

	files := map[string]string{
		"[Content_Types].xml": contentTypes,
		"_rels/.rels":         rels,
		"word/document.xml":   bodyXML.String(),
	}
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}

func sectionLabels(lang string) map[string]string {
	if strings.EqualFold(lang, "de") || strings.EqualFold(lang, "german") {
		return map[string]string{
			"summary":        "Berufliches Profil",
			"skills":         "Kernkompetenzen & Technologien",
			"experience":     "Berufserfahrung",
			"certifications": "Zertifizierungen",
			"education":      "Ausbildung",
			"languages":      "Sprachen",
		}
	}
	return map[string]string{
		"summary":        "Professional Summary",
		"skills":         "Technical & Core Skills",
		"experience":     "Professional Experience",
		"certifications": "Certifications",
		"education":      "Education",
		"languages":      "Languages",
	}
}

// PrioritizeSkillsForVacancy reorders verified candidate skills so vacancy-relevant skills appear first without inventing any skill.
func PrioritizeSkillsForVacancy(verifiedSkills []string, vacancyText string) []string {
	lowVac := strings.ToLower(vacancyText)
	out := append([]string(nil), verifiedSkills...)
	sort.SliceStable(out, func(i, j int) bool {
		mi := strings.Contains(lowVac, strings.ToLower(out[i]))
		mj := strings.Contains(lowVac, strings.ToLower(out[j]))
		if mi != mj {
			return mi
		}
		return false
	})
	return out
}

func compactStrings(vals ...string) []string {
	var out []string
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func nonEmpty(val, fallback string) string {
	if strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
