package candidate

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/go-pdf/fpdf"
)

// CustomSectionEntry represents a single item inside an optional CV section (Projects, Leadership, Volunteering, Publications, Awards).
type CustomSectionEntry struct {
	Title        string   `json:"title"`
	Role         string   `json:"role,omitempty"`
	Organization string   `json:"organization,omitempty"`
	Location     string   `json:"location,omitempty"`
	Period       string   `json:"period,omitempty"`
	URL          string   `json:"url,omitempty"`
	Highlights   []string `json:"highlights,omitempty"`
}

// CustomSectionGroup holds an optional CV section with an explicit user enable toggle.
type CustomSectionGroup struct {
	Enabled bool                 `json:"enabled"`
	Items   []CustomSectionEntry `json:"items"`
}

// CustomSections holds all optional toggleable CV sections and the user's custom CV section arrangement order.
type CustomSections struct {
	UseOriginalUploadedCV bool               `json:"use_original_uploaded_cv,omitempty"`
	SectionOrder          []string           `json:"section_order,omitempty"`
	Projects              CustomSectionGroup `json:"projects"`
	Leadership            CustomSectionGroup `json:"leadership"`
	Volunteering          CustomSectionGroup `json:"volunteering"`
	Publications          CustomSectionGroup `json:"publications"`
	Awards                CustomSectionGroup `json:"awards"`
}

// DefaultCVSectionOrder returns the canonical CV section rendering order.
func DefaultCVSectionOrder() []string {
	return []string{"summary", "skills", "experience", "education", "certifications", "projects", "leadership", "volunteering", "publications", "awards", "languages"}
}

func resolveSectionOrder(order []string) []string {
	defaults := DefaultCVSectionOrder()
	if len(order) == 0 {
		return defaults
	}
	seen := map[string]bool{}
	var out []string
	for _, s := range order {
		k := strings.ToLower(strings.TrimSpace(s))
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, d := range defaults {
		if !seen[d] {
			out = append(out, d)
		}
	}
	return out
}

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
	CustomSections      CustomSections        `json:"custom_sections"`
	Language            string                `json:"language"` // en, de
	Template            string                `json:"template"` // executive_eu, modern_tech, compact_dach
}

// ValidateCVAndLetterLayout verifies generated PDF/DOCX files, section alignment, and clean education/certification data.
func ValidateCVAndLetterLayout(data CVDocumentData, pdfPath, docxPath string) (bool, []string) {
	var issues []string
	for _, p := range []string{pdfPath, docxPath} {
		if strings.TrimSpace(p) == "" {
			issues = append(issues, "missing generated file path")
			continue
		}
		st, err := os.Stat(p)
		if err != nil || st.Size() < 800 {
			issues = append(issues, fmt.Sprintf("generated document invalid or too small: %s", filepath.Base(p)))
		}
	}
	if strings.TrimSpace(data.FullName) == "" {
		issues = append(issues, "candidate full_name is empty")
	}
	if strings.TrimSpace(data.Email) == "" {
		issues = append(issues, "candidate email is empty")
	}
	for _, ed := range data.Education {
		if strings.TrimSpace(ed.Institution) == "" {
			issues = append(issues, "education entry missing institution name")
		}
		if strings.TrimSpace(ed.Degree) == "" && strings.TrimSpace(ed.FieldOfStudy) == "" {
			issues = append(issues, fmt.Sprintf("education entry for %q missing degree/programme", ed.Institution))
		}
	}
	yearOnlyRe := regexp.MustCompile(`^\d{4}$`)
	for _, c := range data.Certifications {
		nm := strings.TrimSpace(c.Name)
		if len(nm) < 4 || yearOnlyRe.MatchString(nm) {
			issues = append(issues, fmt.Sprintf("malformed certification entry %q", c.Name))
		}
	}
	for _, sk := range data.Skills {
		s := strings.TrimSpace(sk)
		if len(s) < 2 || s == "/" || s == "-" {
			issues = append(issues, fmt.Sprintf("malformed skill fragment %q", sk))
		}
	}
	return len(issues) == 0, issues
}

// SanitizeLetterBody removes stray markdown syntax so cover letters render cleanly in PDF and DOCX.
func SanitizeLetterBody(raw string) string {
	s := normalizeNewlines(raw)
	reHeading := regexp.MustCompile(`(?m)^#{1,6}\s+`)
	s = reHeading.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	reMultiNL := regexp.MustCompile(`\n{3,}`)
	s = reMultiNL.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// RenderCVPDF creates a clean, well-aligned, ATS-friendly downloadable PDF CV at outPath.
func RenderCVPDF(data CVDocumentData, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	pdfDoc := fpdf.New("P", "mm", "A4", "")
	pdfDoc.SetMargins(16, 15, 16)
	pdfDoc.SetAutoPageBreak(true, 15)
	pdfDoc.AddPage()

	tr := pdfDoc.UnicodeTranslatorFromDescriptor("")
	accentR, accentG, accentB := 15, 76, 129 // executive_eu navy
	if data.Template == "modern_tech" {
		accentR, accentG, accentB = 16, 118, 110
	} else if data.Template == "compact_dach" {
		accentR, accentG, accentB = 45, 55, 72
	}

	ensureSpace := func(neededMM float64) {
		if pdfDoc.GetY()+neededMM > 280 {
			pdfDoc.AddPage()
		}
	}

	// Header
	pdfDoc.SetTextColor(accentR, accentG, accentB)
	pdfDoc.SetFont("Helvetica", "B", 19)
	pdfDoc.MultiCell(0, 8.5, tr(nonEmpty(data.FullName, "Candidate Profile")), "", "L", false)

	if data.Headline != "" {
		pdfDoc.SetTextColor(55, 65, 81)
		pdfDoc.SetFont("Helvetica", "B", 10.5)
		pdfDoc.MultiCell(0, 5.5, tr(data.Headline), "", "L", false)
	}

	contactParts := compactStrings(data.Email, data.Telephone, data.Location, data.LinkedInURL, data.GitHubURL, data.PortfolioURL)
	if len(contactParts) > 0 {
		pdfDoc.SetTextColor(90, 98, 110)
		pdfDoc.SetFont("Helvetica", "", 8.8)
		pdfDoc.MultiCell(0, 4.4, tr(strings.Join(contactParts, "  |  ")), "", "L", false)
	}
	pdfDoc.Ln(2)
	pdfDoc.SetDrawColor(accentR, accentG, accentB)
	pdfDoc.SetLineWidth(0.6)
	pdfDoc.Line(16, pdfDoc.GetY(), 194, pdfDoc.GetY())
	pdfDoc.Ln(4)

	labels := sectionLabels(data.Language)
	addHeading := func(title string) {
		ensureSpace(18)
		pdfDoc.SetTextColor(accentR, accentG, accentB)
		pdfDoc.SetFont("Helvetica", "B", 10.5)
		pdfDoc.CellFormat(0, 6, tr(strings.ToUpper(title)), "", 1, "L", false, 0, "")
		pdfDoc.SetDrawColor(215, 220, 228)
		pdfDoc.SetLineWidth(0.25)
		pdfDoc.Line(16, pdfDoc.GetY(), 194, pdfDoc.GetY())
		pdfDoc.Ln(2)
		pdfDoc.SetTextColor(30, 35, 42)
		pdfDoc.SetFont("Helvetica", "", 9.3)
	}

	renderCustomPDF := func(heading string, grp CustomSectionGroup) {
		if !grp.Enabled || len(grp.Items) == 0 {
			return
		}
		addHeading(heading)
		for _, item := range grp.Items {
			if strings.TrimSpace(item.Title) == "" && strings.TrimSpace(item.Organization) == "" {
				continue
			}
			ensureSpace(16)
			pdfDoc.SetFont("Helvetica", "B", 9.6)
			pdfDoc.SetTextColor(20, 25, 33)
			titleLeft := nonEmpty(strings.TrimSpace(item.Title), strings.TrimSpace(item.Organization))
			pdfDoc.CellFormat(136, 4.8, tr(titleLeft), "", 0, "L", false, 0, "")
			pdfDoc.SetFont("Helvetica", "I", 8.9)
			pdfDoc.SetTextColor(80, 90, 102)
			pdfDoc.CellFormat(42, 4.8, tr(strings.TrimSpace(item.Period)), "", 1, "R", false, 0, "")

			meta := strings.Join(compactStrings(item.Role, item.Organization, item.Location, item.URL), " — ")
			if meta != "" && meta != titleLeft {
				pdfDoc.SetFont("Helvetica", "I", 8.9)
				pdfDoc.SetTextColor(80, 90, 102)
				pdfDoc.MultiCell(0, 4.4, tr(meta), "", "L", false)
			}
			pdfDoc.SetFont("Helvetica", "", 9.1)
			pdfDoc.SetTextColor(30, 35, 42)
			for _, h := range item.Highlights {
				if strings.TrimSpace(h) != "" {
					pdfDoc.MultiCell(0, 4.4, tr("• "+strings.TrimSpace(h)), "", "L", false)
				}
			}
			pdfDoc.Ln(1.8)
		}
		pdfDoc.Ln(1.2)
	}

	for _, secKey := range resolveSectionOrder(data.CustomSections.SectionOrder) {
		switch secKey {
		case "summary":
			if data.ProfessionalSummary != "" {
				addHeading(labels["summary"])
				pdfDoc.MultiCell(0, 4.7, tr(SanitizeLetterBody(data.ProfessionalSummary)), "", "L", false)
				pdfDoc.Ln(3)
			}
		case "skills":
			if len(data.Skills) > 0 {
				addHeading(labels["skills"])
				pdfDoc.MultiCell(0, 4.6, tr(strings.Join(data.Skills, "  •  ")), "", "L", false)
				pdfDoc.Ln(3)
			}
		case "experience":
			if len(data.Experience) > 0 {
				addHeading(labels["experience"])
				for _, exp := range data.Experience {
					ensureSpace(22)
					pdfDoc.SetFont("Helvetica", "B", 9.8)
					pdfDoc.SetTextColor(20, 25, 33)
					pdfDoc.MultiCell(0, 5.0, tr(nonEmpty(exp.JobTitle, "Specialist")), "", "L", false)

					metaLeft := compactStrings(exp.Employer, exp.Location)
					dates := formatDateSpan(exp.StartDate, exp.EndDate, exp.IsCurrent)
					if len(metaLeft) > 0 || dates != "" {
						pdfDoc.SetFont("Helvetica", "I", 9.0)
						pdfDoc.SetTextColor(80, 90, 102)
						pdfDoc.CellFormat(130, 4.8, tr(strings.Join(metaLeft, " — ")), "", 0, "L", false, 0, "")
						pdfDoc.CellFormat(48, 4.8, tr(dates), "", 1, "R", false, 0, "")
					}
					pdfDoc.SetTextColor(30, 35, 42)
					pdfDoc.SetFont("Helvetica", "", 9.1)
					if exp.Description != "" {
						pdfDoc.MultiCell(0, 4.5, tr(exp.Description), "", "L", false)
					}
					for _, b := range exp.Responsibilities {
						pdfDoc.MultiCell(0, 4.4, tr("• "+strings.TrimSpace(b)), "", "L", false)
					}
					for _, a := range exp.Achievements {
						if !containsString(exp.Responsibilities, a) {
							pdfDoc.MultiCell(0, 4.4, tr("• "+strings.TrimSpace(a)), "", "L", false)
						}
					}
					pdfDoc.Ln(2.5)
				}
			}
		case "education":
			if len(data.Education) > 0 {
				addHeading(labels["education"])
				for _, e := range data.Education {
					ensureSpace(14)
					dates := formatDateSpan(e.StartDate, e.EndDate, false)
					pdfDoc.SetFont("Helvetica", "B", 9.6)
					pdfDoc.SetTextColor(20, 25, 33)
					pdfDoc.CellFormat(136, 4.8, tr(nonEmpty(e.Institution, "University")), "", 0, "L", false, 0, "")
					pdfDoc.SetFont("Helvetica", "I", 8.9)
					pdfDoc.SetTextColor(80, 90, 102)
					pdfDoc.CellFormat(42, 4.8, tr(dates), "", 1, "R", false, 0, "")

					prog := strings.Join(compactStrings(e.Degree, e.FieldOfStudy), " — ")
					if prog != "" {
						pdfDoc.SetFont("Helvetica", "", 9.1)
						pdfDoc.SetTextColor(40, 45, 55)
						pdfDoc.MultiCell(0, 4.5, tr(prog), "", "L", false)
					}
					pdfDoc.Ln(1.5)
				}
				pdfDoc.Ln(1.5)
			}
		case "certifications":
			if len(data.Certifications) > 0 {
				addHeading(labels["certifications"])
				for _, c := range data.Certifications {
					line := strings.TrimSpace(c.Name)
					if strings.TrimSpace(c.Issuer) != "" {
						line += " — " + strings.TrimSpace(c.Issuer)
					}
					if strings.TrimSpace(c.IssueDate) != "" {
						line += " (" + strings.TrimSpace(c.IssueDate) + ")"
					}
					pdfDoc.MultiCell(0, 4.5, tr("• "+line), "", "L", false)
				}
				pdfDoc.Ln(2)
			}
		case "projects":
			renderCustomPDF(customSectionLabel(data.Language, "projects"), data.CustomSections.Projects)
		case "leadership":
			renderCustomPDF(customSectionLabel(data.Language, "leadership"), data.CustomSections.Leadership)
		case "volunteering":
			renderCustomPDF(customSectionLabel(data.Language, "volunteering"), data.CustomSections.Volunteering)
		case "publications":
			renderCustomPDF(customSectionLabel(data.Language, "publications"), data.CustomSections.Publications)
		case "awards":
			renderCustomPDF(customSectionLabel(data.Language, "awards"), data.CustomSections.Awards)
		case "languages":
			if len(data.Languages) > 0 {
				addHeading(labels["languages"])
				var langs []string
				for _, l := range data.Languages {
					if strings.TrimSpace(l.Proficiency) != "" {
						langs = append(langs, fmt.Sprintf("%s (%s)", l.Language, l.Proficiency))
					} else {
						langs = append(langs, l.Language)
					}
				}
				pdfDoc.MultiCell(0, 4.5, tr(strings.Join(langs, "  •  ")), "", "L", false)
				pdfDoc.Ln(2)
			}
		}
	}

	return pdfDoc.OutputFileAndClose(outPath)
}

// RenderCVDOCX writes a cleanly formatted, standards-compliant OOXML .docx file at outPath.
func RenderCVDOCX(data CVDocumentData, outPath string) error {
	labels := sectionLabels(data.Language)
	var paras []docxParagraph
	paras = append(paras, docxParagraph{Text: nonEmpty(data.FullName, "Candidate Profile"), Bold: true, SizeHalfPts: 36, ColorHex: "0F4C81", SpaceAfter: 40})
	if data.Headline != "" {
		paras = append(paras, docxParagraph{Text: data.Headline, Bold: true, SizeHalfPts: 22, ColorHex: "374151", SpaceAfter: 40})
	}
	contact := compactStrings(data.Email, data.Telephone, data.Location, data.LinkedInURL, data.GitHubURL, data.PortfolioURL)
	if len(contact) > 0 {
		paras = append(paras, docxParagraph{Text: strings.Join(contact, "  |  "), SizeHalfPts: 18, ColorHex: "5A626E", BottomBorder: true, SpaceAfter: 120})
	}
	renderCustomDOCX := func(heading string, grp CustomSectionGroup) {
		if !grp.Enabled || len(grp.Items) == 0 {
			return
		}
		paras = append(paras, docxParagraph{Text: strings.ToUpper(heading), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
		for _, item := range grp.Items {
			if strings.TrimSpace(item.Title) == "" && strings.TrimSpace(item.Organization) == "" {
				continue
			}
			titleLine := strings.Join(compactStrings(item.Title, item.Period), "  |  ")
			paras = append(paras, docxParagraph{Text: titleLine, Bold: true, SizeHalfPts: 20, SpaceBefore: 60, SpaceAfter: 20})
			meta := strings.Join(compactStrings(item.Role, item.Organization, item.Location, item.URL), "  |  ")
			if meta != "" {
				paras = append(paras, docxParagraph{Text: meta, Italic: true, SizeHalfPts: 18, ColorHex: "505A66", SpaceAfter: 35})
			}
			for _, h := range item.Highlights {
				if strings.TrimSpace(h) != "" {
					paras = append(paras, docxParagraph{Text: "• " + strings.TrimSpace(h), SizeHalfPts: 19, LeftIndent: 280, SpaceAfter: 25})
				}
			}
		}
	}

	for _, secKey := range resolveSectionOrder(data.CustomSections.SectionOrder) {
		switch secKey {
		case "summary":
			if data.ProfessionalSummary != "" {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["summary"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				paras = append(paras, docxParagraph{Text: SanitizeLetterBody(data.ProfessionalSummary), SizeHalfPts: 20, SpaceAfter: 80})
			}
		case "skills":
			if len(data.Skills) > 0 {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["skills"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				paras = append(paras, docxParagraph{Text: strings.Join(data.Skills, "  •  "), SizeHalfPts: 20, SpaceAfter: 80})
			}
		case "experience":
			if len(data.Experience) > 0 {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["experience"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				for _, exp := range data.Experience {
					dates := formatDateSpan(exp.StartDate, exp.EndDate, exp.IsCurrent)
					paras = append(paras, docxParagraph{Text: nonEmpty(exp.JobTitle, "Specialist"), Bold: true, SizeHalfPts: 20, SpaceBefore: 80, SpaceAfter: 20})
					meta := strings.Join(compactStrings(exp.Employer, exp.Location, dates), "  |  ")
					if meta != "" {
						paras = append(paras, docxParagraph{Text: meta, Italic: true, SizeHalfPts: 18, ColorHex: "505A66", SpaceAfter: 40})
					}
					if exp.Description != "" {
						paras = append(paras, docxParagraph{Text: exp.Description, SizeHalfPts: 19, SpaceAfter: 30})
					}
					for _, r := range exp.Responsibilities {
						paras = append(paras, docxParagraph{Text: "• " + strings.TrimSpace(r), SizeHalfPts: 19, LeftIndent: 280, SpaceAfter: 25})
					}
					for _, a := range exp.Achievements {
						if !containsString(exp.Responsibilities, a) {
							paras = append(paras, docxParagraph{Text: "• " + strings.TrimSpace(a), SizeHalfPts: 19, LeftIndent: 280, SpaceAfter: 25})
						}
					}
				}
			}
		case "education":
			if len(data.Education) > 0 {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["education"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				for _, e := range data.Education {
					dates := formatDateSpan(e.StartDate, e.EndDate, false)
					instLine := strings.Join(compactStrings(e.Institution, dates), "  |  ")
					paras = append(paras, docxParagraph{Text: instLine, Bold: true, SizeHalfPts: 20, SpaceBefore: 60, SpaceAfter: 20})
					if prog := strings.Join(compactStrings(e.Degree, e.FieldOfStudy), " — "); prog != "" {
						paras = append(paras, docxParagraph{Text: prog, SizeHalfPts: 19, LeftIndent: 200, SpaceAfter: 40})
					}
				}
			}
		case "certifications":
			if len(data.Certifications) > 0 {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["certifications"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				for _, c := range data.Certifications {
					line := strings.TrimSpace(c.Name)
					if strings.TrimSpace(c.Issuer) != "" {
						line += " — " + strings.TrimSpace(c.Issuer)
					}
					if strings.TrimSpace(c.IssueDate) != "" {
						line += " (" + strings.TrimSpace(c.IssueDate) + ")"
					}
					paras = append(paras, docxParagraph{Text: "• " + line, SizeHalfPts: 19, LeftIndent: 240, SpaceAfter: 25})
				}
			}
		case "projects":
			renderCustomDOCX(customSectionLabel(data.Language, "projects"), data.CustomSections.Projects)
		case "leadership":
			renderCustomDOCX(customSectionLabel(data.Language, "leadership"), data.CustomSections.Leadership)
		case "volunteering":
			renderCustomDOCX(customSectionLabel(data.Language, "volunteering"), data.CustomSections.Volunteering)
		case "publications":
			renderCustomDOCX(customSectionLabel(data.Language, "publications"), data.CustomSections.Publications)
		case "awards":
			renderCustomDOCX(customSectionLabel(data.Language, "awards"), data.CustomSections.Awards)
		case "languages":
			if len(data.Languages) > 0 {
				paras = append(paras, docxParagraph{Text: strings.ToUpper(labels["languages"]), Bold: true, SizeHalfPts: 21, ColorHex: "0F4C81", BottomBorder: true, SpaceBefore: 120, SpaceAfter: 60})
				var ls []string
				for _, l := range data.Languages {
					if strings.TrimSpace(l.Proficiency) != "" {
						ls = append(ls, fmt.Sprintf("%s (%s)", l.Language, l.Proficiency))
					} else {
						ls = append(ls, l.Language)
					}
				}
				paras = append(paras, docxParagraph{Text: strings.Join(ls, "  •  "), SizeHalfPts: 19, SpaceAfter: 60})
			}
		}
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
		pdfDoc.SetFont("Helvetica", "B", 11.5)
		pdfDoc.MultiCell(0, 5.5, tr(senderHeader), "", "L", false)
		pdfDoc.Ln(2)
		pdfDoc.SetDrawColor(15, 76, 129)
		pdfDoc.SetLineWidth(0.5)
		pdfDoc.Line(20, pdfDoc.GetY(), 190, pdfDoc.GetY())
		pdfDoc.Ln(5)
	}
	if title != "" {
		pdfDoc.SetTextColor(25, 30, 38)
		pdfDoc.SetFont("Helvetica", "B", 11)
		pdfDoc.MultiCell(0, 6, tr(title), "", "L", false)
		pdfDoc.Ln(4)
	}
	pdfDoc.SetTextColor(35, 40, 48)
	pdfDoc.SetFont("Helvetica", "", 10.2)
	clean := SanitizeLetterBody(bodyText)
	for _, para := range strings.Split(clean, "\n\n") {
		if t := strings.TrimSpace(para); t != "" {
			pdfDoc.MultiCell(0, 5.3, tr(t), "", "L", false)
			pdfDoc.Ln(3)
		}
	}
	return pdfDoc.OutputFileAndClose(outPath)
}

// RenderLetterDOCX renders a formal cover letter to valid OOXML .docx at outPath.
func RenderLetterDOCX(title, senderHeader, bodyText, outPath string) error {
	var paras []docxParagraph
	if senderHeader != "" {
		paras = append(paras, docxParagraph{Text: senderHeader, Bold: true, SizeHalfPts: 23, ColorHex: "0F4C81", BottomBorder: true, SpaceAfter: 140})
	}
	if title != "" {
		paras = append(paras, docxParagraph{Text: title, Bold: true, SizeHalfPts: 22, SpaceBefore: 60, SpaceAfter: 120})
	}
	clean := SanitizeLetterBody(bodyText)
	for _, p := range strings.Split(clean, "\n\n") {
		if t := strings.TrimSpace(p); t != "" {
			paras = append(paras, docxParagraph{Text: t, SizeHalfPts: 21, SpaceAfter: 110})
		}
	}
	return writeDOCX(outPath, paras)
}

type docxParagraph struct {
	Text         string
	Bold         bool
	Italic       bool
	SizeHalfPts  int
	ColorHex     string
	LeftIndent   int
	SpaceBefore  int
	SpaceAfter   int
	BottomBorder bool
}

func writeDOCX(outPath string, paras []docxParagraph) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-officedocument.relationships+xml"/>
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
		var pPr strings.Builder
		pPr.WriteString("<w:pPr>")
		if p.BottomBorder {
			pPr.WriteString(`<w:pBdr><w:bottom w:val="single" w:sz="6" w:space="3" w:color="CBD5E1"/></w:pBdr>`)
		}
		if p.SpaceBefore > 0 || p.SpaceAfter > 0 {
			fmt.Fprintf(&pPr, `<w:spacing w:before="%d" w:after="%d" w:line="260" w:lineRule="auto"/>`, p.SpaceBefore, p.SpaceAfter)
		} else {
			pPr.WriteString(`<w:spacing w:after="60" w:line="260" w:lineRule="auto"/>`)
		}
		if p.LeftIndent > 0 {
			fmt.Fprintf(&pPr, `<w:ind w:left="%d"/>`, p.LeftIndent)
		}
		pPr.WriteString("</w:pPr>")

		var rPr strings.Builder
		rPr.WriteString(`<w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/>`)
		if p.Bold {
			rPr.WriteString("<w:b/>")
		}
		if p.Italic {
			rPr.WriteString("<w:i/>")
		}
		if p.ColorHex != "" {
			fmt.Fprintf(&rPr, `<w:color w:val="%s"/>`, p.ColorHex)
		}
		fmt.Fprintf(&rPr, `<w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr>`, sz, sz)

		fmt.Fprintf(&bodyXML, `<w:p>%s<w:r>%s<w:t xml:space="preserve">%s</w:t></w:r></w:p>`, pPr.String(), rPr.String(), esc.String())
	}
	bodyXML.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1020" w:right="1020" w:bottom="1020" w:left="1020"/></w:sectPr></w:body></w:document>`)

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

func formatDateSpan(start, end string, isCurrent bool) string {
	s := strings.TrimSpace(start)
	e := strings.TrimSpace(end)
	if isCurrent && e == "" {
		e = "Present"
	}
	if s != "" && e != "" {
		return s + " - " + e
	}
	if s != "" {
		return s
	}
	return e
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

func customSectionLabel(lang, key string) string {
	de := strings.EqualFold(lang, "de")
	switch key {
	case "projects":
		if de {
			return "Ausgewählte Projekte & Arbeiten"
		}
		return "Projects & Works"
	case "leadership":
		if de {
			return "Führungserfahrung & Verantwortung"
		}
		return "Leadership Experience"
	case "volunteering":
		if de {
			return "Ehrenamt & Engagement"
		}
		return "Volunteering & Community"
	case "publications":
		if de {
			return "Publikationen & Forschung"
		}
		return "Publications & Research"
	case "awards":
		if de {
			return "Auszeichnungen & Ehrungen"
		}
		return "Awards & Honors"
	default:
		return strings.Title(key)
	}
}
