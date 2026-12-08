package candidate

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"

	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

type ExtractedCustomEntry struct {
	Title        string   `json:"title"`
	Role         string   `json:"role,omitempty"`
	Organization string   `json:"organization,omitempty"`
	Location     string   `json:"location,omitempty"`
	Period       string   `json:"period,omitempty"`
	URL          string   `json:"url,omitempty"`
	Highlights   []string `json:"highlights,omitempty"`
}

// ExtractedProfile is the structured output extracted from a CV or LinkedIn export.
type ExtractedProfile struct {
	FullName            string                 `json:"full_name"`
	Headline            string                 `json:"headline"`
	Email               string                 `json:"email"`
	Telephone           string                 `json:"telephone"`
	Country             string                 `json:"country"`
	City                string                 `json:"city"`
	Address             string                 `json:"address"`
	LinkedInURL         string                 `json:"linkedin_url"`
	PortfolioURL        string                 `json:"portfolio_url"`
	GitHubURL           string                 `json:"github_url"`
	ProfessionalSummary string                 `json:"professional_summary"`
	CurrentRole         string                 `json:"current_role"`
	YearsOfExperience   float64                `json:"years_of_experience"`
	Skills              []ExtractedSkill       `json:"skills"`
	Experience          []ExtractedExperience  `json:"experience"`
	Education           []ExtractedEducation   `json:"education"`
	Certifications      []ExtractedCert        `json:"certifications"`
	Languages           []ExtractedLanguage    `json:"languages"`
	Projects            []string               `json:"projects"`
	ProjectEntries      []ExtractedCustomEntry `json:"project_entries,omitempty"`
	LeadershipEntries   []ExtractedCustomEntry `json:"leadership_entries,omitempty"`
	AwardEntries        []ExtractedCustomEntry `json:"award_entries,omitempty"`
	MissingFields       []string               `json:"missing_fields"`
}

type ExtractedSkill struct {
	Name        string `json:"name"`
	Category    string `json:"category"` // technical, soft, tool, domain
	Proficiency string `json:"proficiency"`
}

type ExtractedExperience struct {
	Employer         string   `json:"employer"`
	JobTitle         string   `json:"job_title"`
	Location         string   `json:"location"`
	StartDate        string   `json:"start_date"`
	EndDate          string   `json:"end_date"`
	IsCurrent        bool     `json:"is_current"`
	Description      string   `json:"description"`
	Responsibilities []string `json:"responsibilities"`
	Achievements     []string `json:"achievements"`
	Technologies     []string `json:"technologies"`
}

type ExtractedEducation struct {
	Institution  string `json:"institution"`
	Degree       string `json:"degree"`
	FieldOfStudy string `json:"field_of_study"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
}

type ExtractedCert struct {
	Name       string `json:"name"`
	Issuer     string `json:"issuer"`
	IssueDate  string `json:"issue_date"`
	ExpiryDate string `json:"expiry_date"`
}

type ExtractedLanguage struct {
	Language    string `json:"language"`
	Proficiency string `json:"proficiency"`
}

// ExtractTextFromFile extracts readable UTF-8 text from PDF, DOCX, DOC, TXT, MD, or JSON files.
func ExtractTextFromFile(filename string, data []byte) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf":
		return extractPDFText(data)
	case ".docx":
		return extractDOCXText(data)
	case ".doc":
		return extractRawPrintable(data), nil
	case ".txt", ".md", ".json":
		return string(data), nil
	default:
		return "", fmt.Errorf("unsupported document extension %q", ext)
	}
}

func extractPDFTextWithPython(tmpPath string) (string, bool) {
	pyScript := `
import sys
path = sys.argv[1]
text = ""
# 1. Fastest (C/MuPDF ~20ms): PyMuPDF (fitz) with LinkedIn 2-column sidebar split
try:
    import pymupdf as fitz
    doc = fitz.open(path)
    pages_out = []
    for idx, page in enumerate(doc):
        r = page.rect
        w, h = r.width, r.height
        full = (page.get_text("text") or "").strip()
        low = full.lower()
        is_linkedin_2col = (idx == 0 and ("top skills" in low or "contact" in low) and ("experience" in low or "summary" in low)) or ("page " in low and " of " in low and "linkedin.com/in/" in low)
        if is_linkedin_2col and w > 400:
            split_x = w * 0.335
            left_txt = (page.get_text("text", clip=fitz.Rect(0, 0, split_x, h)) or "").strip()
            right_txt = (page.get_text("text", clip=fitz.Rect(split_x, 0, w, h)) or "").strip()
            combined = "\n\n".join(p for p in (right_txt, left_txt) if p)
            if combined:
                pages_out.append(combined)
                continue
        if full:
            pages_out.append(full)
    doc.close()
    text = "\n\n".join(pages_out).strip()
except Exception:
    text = ""
# 2. Fast fallback (~80ms): pypdf
if len(text) < 40:
    try:
        from pypdf import PdfReader
        reader = PdfReader(path)
        parts = []
        for p in reader.pages:
            t = (p.extract_text() or "").strip()
            if t:
                parts.append(t)
        text = "\n\n".join(parts).strip()
    except Exception:
        pass
# 3. Layout-aware fallback: pdfplumber
if len(text) < 40:
    try:
        import pdfplumber
        pages_out = []
        with pdfplumber.open(path) as pdf:
            for idx, page in enumerate(pdf.pages):
                w, h = page.width, page.height
                full = (page.extract_text(x_tolerance=2, y_tolerance=3) or "").strip()
                low = full.lower()
                is_linkedin_2col = (idx == 0 and ("top skills" in low or "contact" in low) and ("experience" in low or "summary" in low)) or ("page " in low and " of " in low and "linkedin.com/in/" in low)
                if is_linkedin_2col and w > 400:
                    split_x = w * 0.335
                    left_txt = (page.crop((0, 0, split_x, h)).extract_text(x_tolerance=2, y_tolerance=3) or "").strip()
                    right_txt = (page.crop((split_x, 0, w, h)).extract_text(x_tolerance=2, y_tolerance=3) or "").strip()
                    combined = "\n\n".join(p for p in (right_txt, left_txt) if p)
                    if combined:
                        pages_out.append(combined)
                        continue
                if full:
                    pages_out.append(full)
        text = "\n\n".join(pages_out).strip()
    except Exception:
        pass
if text:
    sys.stdout.buffer.write(text.encode("utf-8", errors="replace"))
`
	bins := []string{"python3", "python", "py"}
	if runtime.GOOS == "windows" {
		// On Windows, prefer python/py before python3 to skip the slow Microsoft Store alias stub
		bins = []string{"python", "py", "python3"}
	}
	for _, binName := range bins {
		pyBin, err := exec.LookPath(binName)
		if err != nil || pyBin == "" {
			continue
		}
		tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		args := []string{"-c", pyScript, tmpPath}
		if binName == "py" {
			args = []string{"-3", "-c", pyScript, tmpPath}
		}
		out, runErr := exec.CommandContext(tctx, pyBin, args...).Output()
		cancel()
		if runErr == nil && len(strings.TrimSpace(string(out))) >= 40 {
			return normalizeNewlines(string(out)), true
		}
	}
	return "", false
}

func extractPDFText(data []byte) (string, error) {
	// Write PDF bytes once to a temp file for Python (pdfplumber/pypdf) and Poppler (pdftotext)
	if tmp, err := os.CreateTemp("", "jobtex-pdf-*.pdf"); err == nil {
		tmpPath := tmp.Name()
		_, writeErr := tmp.Write(data)
		_ = tmp.Close()
		defer os.Remove(tmpPath)
		if writeErr == nil {
			// Tier 1: Column-aware Python pdfplumber / pypdf (handles LinkedIn 2-column Save-to-PDF & Canva/Word/LaTeX CVs)
			if pyText, ok := extractPDFTextWithPython(tmpPath); ok {
				return pyText, nil
			}
			// Tier 2: Poppler `pdftotext -layout -enc UTF-8`
			if pdfToTextBin, lookErr := exec.LookPath("pdftotext"); lookErr == nil && pdfToTextBin != "" {
				tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				out, runErr := exec.CommandContext(tctx, pdfToTextBin, "-layout", "-enc", "UTF-8", tmpPath, "-").Output()
				cancel()
				if runErr == nil && len(strings.TrimSpace(string(out))) > 40 {
					return normalizeNewlines(string(out)), nil
				}
			}
		}
	}

	// Tier 3: Pure-Go row-grouped extraction (preserves line breaks & word spacing unlike GetPlainText)
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err == nil {
		var sb strings.Builder
		numPages := r.NumPage()
		for i := 1; i <= numPages; i++ {
			p := r.Page(i)
			if p.V.IsNull() {
				continue
			}
			if rows, rErr := p.GetTextByRow(); rErr == nil && len(rows) > 0 {
				for _, row := range rows {
					var parts []string
					for _, word := range row.Content {
						if w := strings.TrimSpace(word.S); w != "" {
							parts = append(parts, w)
						}
					}
					if len(parts) > 0 {
						sb.WriteString(strings.Join(parts, " "))
						sb.WriteString("\n")
					}
				}
				sb.WriteString("\n")
				continue
			}
			txt, err := p.GetPlainText(nil)
			if err == nil && strings.TrimSpace(txt) != "" {
				sb.WriteString(txt)
				sb.WriteString("\n")
			}
		}
		if strings.TrimSpace(sb.String()) != "" {
			return normalizeNewlines(sb.String()), nil
		}
	}
	// Fallback parser for simple uncompressed PDF text operators `(text) Tj` / `[(...)] TJ`
	reParen := regexp.MustCompile(`\(([^()\\]*(?:\\.[^()\\]*)*)\)\s*Tj`)
	matches := reParen.FindAllSubmatch(data, -1)
	if len(matches) > 0 {
		var sb strings.Builder
		for _, m := range matches {
			s := string(m[1])
			s = strings.ReplaceAll(s, `\n`, "\n")
			s = strings.ReplaceAll(s, `\(`, "(")
			s = strings.ReplaceAll(s, `\)`, ")")
			sb.WriteString(s)
			sb.WriteString(" ")
		}
		if strings.TrimSpace(sb.String()) != "" {
			return normalizeNewlines(sb.String()), nil
		}
	}
	return "", errors.New("could not extract readable text from PDF")
}

func extractDOCXText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("open docx zip: %w", err)
	}
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			defer rc.Close()
			raw, err := io.ReadAll(rc)
			if err != nil {
				return "", err
			}
			dec := xml.NewDecoder(bytes.NewReader(raw))
			var sb strings.Builder
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					break
				}
				switch t := tok.(type) {
				case xml.StartElement:
					if t.Name.Local == "p" || t.Name.Local == "br" || t.Name.Local == "tr" {
						sb.WriteString("\n")
					}
				case xml.CharData:
					sb.Write(t)
				}
			}
			return normalizeNewlines(sb.String()), nil
		}
	}
	return "", errors.New("word/document.xml not found in DOCX")
}

func extractRawPrintable(data []byte) string {
	var sb strings.Builder
	run := 0
	for _, b := range data {
		if (b >= 32 && b <= 126) || b == '\n' || b == '\r' || b == '\t' {
			sb.WriteByte(b)
			run++
		} else if run > 0 {
			sb.WriteByte(' ')
			run = 0
		}
	}
	return normalizeNewlines(sb.String())
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\f", "\n")
	reBlank := regexp.MustCompile(`\n{3,}`)
	return strings.TrimSpace(reBlank.ReplaceAllString(s, "\n\n"))
}

// ParseCandidateText converts raw CV or LinkedIn export text into a structured ExtractedProfile.
// Uses LLM structured extraction when available & authorized, always backed by deterministic extraction.
func ParseCandidateText(ctx context.Context, router *llm.Router, rawText string, sourceLabel string, cloudConsent bool) (*ExtractedProfile, error) {
	// If it's a LinkedIn JSON export, parse directly first
	trimmed := strings.TrimSpace(rawText)
	if strings.HasPrefix(trimmed, "{") {
		var direct ExtractedProfile
		if err := json.Unmarshal([]byte(trimmed), &direct); err == nil && (direct.FullName != "" || len(direct.Experience) > 0 || len(direct.Skills) > 0) {
			direct.MissingFields = detectMissingFields(&direct)
			return &direct, nil
		}
	}

	deterministic := deterministicParse(rawText)
	// Ultra-fast deterministic short-circuit: when structured extraction already captured a complete profile
	// (FullName + Skills + Experience/Education), skip the slow 25s LLM round-trip and return instantaneously!
	if deterministic != nil &&
		strings.TrimSpace(deterministic.FullName) != "" &&
		len(deterministic.Skills) >= 3 &&
		(len(deterministic.Experience) >= 1 || len(deterministic.Education) >= 1) {
		sanitizeExtractedProfile(deterministic, rawText)
		deterministic.MissingFields = detectMissingFields(deterministic)
		return deterministic, nil
	}

	if router != nil {
		sys := `You are Jobtex-Finder's CV & LinkedIn Intelligence Extractor.
Extract ONLY factual professional information explicitly present in the provided document.
NEVER invent employers, dates, skills, certifications, degrees, or achievements.
CRITICAL ACCURACY RULES:
- full_name MUST be the person's real name (e.g. "Peter Borngreat-Mensah"), NEVER a street address, city, or phone number.
- headline MUST be a complete professional title (at least 6 characters), NEVER a 2-letter fragment.
- education MUST contain only real universities, colleges, schools, or academies with their degree and programme — NEVER standalone years ("2019", "25"), conjunction fragments ("and Artificial Intelligence"), or single letters.
- certifications MUST contain complete certificate titles (e.g. "AWS Certified Cloud Practitioner"), NEVER standalone parenthetical acronyms like "(ASP)" or "(CES)".
- experience MUST contain real employers and job titles — NEVER bullet symbols ("❖") or university cohort names.
Return ONLY valid JSON with keys: full_name, headline, email, telephone, country, city, address, linkedin_url, portfolio_url, github_url, professional_summary, current_role, years_of_experience, skills ([{name,category,proficiency}]), experience ([{employer,job_title,location,start_date,end_date,is_current,description,responsibilities,achievements,technologies}]), education ([{institution,degree,field_of_study,start_date,end_date}]), certifications ([{name,issuer,issue_date,expiry_date}]), languages ([{language,proficiency}]), projects ([]).`

		clipped := rawText
		if len(clipped) > 24000 {
			clipped = clipped[:24000]
		}
		llmCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		var llmOut ExtractedProfile
		_, err := router.CompleteJSON(llmCtx, llm.ChatRequest{
			AgentRole:         "cv_extraction",
			SystemPrompt:      sys,
			ContainsPrivateCV: true,
			CloudDataConsent:  cloudConsent,
			Messages: []llm.ChatMessage{
				{Role: "user", Content: security.WrapUntrusted(sourceLabel, clipped)},
			},
		}, &llmOut)
		if err == nil && (llmOut.FullName != "" || len(llmOut.Skills) > 0 || len(llmOut.Experience) > 0) {
			mergeDeterministicBackfill(&llmOut, deterministic)
			sanitizeExtractedProfile(&llmOut, rawText)
			llmOut.MissingFields = detectMissingFields(&llmOut)
			return &llmOut, nil
		}
	}

	sanitizeExtractedProfile(deterministic, rawText)
	deterministic.MissingFields = detectMissingFields(deterministic)
	return deterministic, nil
}

func mergeDeterministicBackfill(dst, src *ExtractedProfile) {
	if dst.FullName == "" {
		dst.FullName = src.FullName
	}
	if dst.Headline == "" {
		dst.Headline = src.Headline
	}
	if dst.CurrentRole == "" {
		dst.CurrentRole = src.CurrentRole
	}
	if dst.Email == "" {
		dst.Email = src.Email
	}
	if dst.Telephone == "" {
		dst.Telephone = src.Telephone
	}
	if dst.LinkedInURL == "" {
		dst.LinkedInURL = src.LinkedInURL
	}
	if dst.GitHubURL == "" {
		dst.GitHubURL = src.GitHubURL
	}
	if dst.Country == "" {
		dst.Country = src.Country
	}
	if dst.City == "" {
		dst.City = src.City
	}
	if dst.ProfessionalSummary == "" {
		dst.ProfessionalSummary = src.ProfessionalSummary
	}
	if len(dst.Skills) < len(src.Skills) && len(dst.Skills) < 4 {
		dst.Skills = src.Skills
	}
	if len(dst.Experience) == 0 || (len(src.Experience) >= 3 && len(dst.Experience) < 2) {
		dst.Experience = src.Experience
	}
	if len(dst.Education) == 0 {
		dst.Education = src.Education
	}
	if len(dst.Certifications) == 0 {
		dst.Certifications = src.Certifications
	}
	if len(dst.Languages) == 0 {
		dst.Languages = src.Languages
	}
	if len(dst.ProjectEntries) == 0 {
		dst.ProjectEntries = src.ProjectEntries
	}
	if len(dst.LeadershipEntries) == 0 {
		dst.LeadershipEntries = src.LeadershipEntries
	}
	if len(dst.AwardEntries) == 0 {
		dst.AwardEntries = src.AwardEntries
	}
}

var (
	reMultiSpace = regexp.MustCompile(`\s{2,}`)
	reEndYear    = regexp.MustCompile(`\s+((?:19|20)\d{2})\s*$`)
	reDateRange  = regexp.MustCompile(`(?i)((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)?\.?\s*(?:19|20)\d{2})\s*(?:[-–—]+|to)\s*((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)?\.?\s*(?:19|20)\d{2}|present|current|heute)`)
	reMultiYear  = regexp.MustCompile(`\b((?:19|20)\d{2}(?:\s*,\s*(?:19|20)\d{2})+)\s*$`)
)

func splitLayoutCols(line string) []string {
	parts := reMultiSpace.Split(strings.TrimSpace(line), -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func isBulletLine(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	for _, pref := range []string{"-", "•", "*", "▪", "●", "❖", "➢", "✓", "·"} {
		if strings.HasPrefix(t, pref) {
			return true
		}
	}
	return false
}

func deterministicParse(raw string) *ExtractedProfile {
	p := &ExtractedProfile{}
	rawLines := strings.Split(normalizeNewlines(raw), "\n")
	cleanLines := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		if t := strings.TrimSpace(l); t != "" {
			cleanLines = append(cleanLines, t)
		}
	}

	// Scan top header block (up to first 12 lines) across multi-column tokens for the real person name
	headerLimit := 12
	if len(cleanLines) < headerLimit {
		headerLimit = len(cleanLines)
	}
	for _, l := range cleanLines[:headerLimit] {
		for _, col := range splitLayoutCols(l) {
			cand := stripBulletNoise(col)
			if looksLikeValidPersonName(cand) && rePersonNameLine.MatchString(cand) {
				low := strings.ToLower(cand)
				if !strings.Contains(low, "summary") && !strings.Contains(low, "curriculum") && !strings.Contains(low, "background") && !strings.Contains(low, "experience") {
					p.FullName = cand
					break
				}
			}
		}
		if p.FullName != "" {
			break
		}
	}
	if p.FullName == "" && len(cleanLines) > 0 {
		first := cleanLines[0]
		if !strings.Contains(first, "@") && len(first) <= 80 && !strings.HasPrefix(strings.ToLower(first), "contact") {
			p.FullName = first
		}
	}

	reEmail := regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	if m := reEmail.FindString(raw); m != "" {
		p.Email = m
	}
	rePhone := regexp.MustCompile(`(?:\+\s*\d{1,3}[\s\-]?)?(?:\(\+?\d{1,4}\)|\d{1,4})[\s\-]?\d{2,4}[\s\-]?\d{2,4}(?:[\s\-]?\d{2,4})?`)
	if m := rePhone.FindString(raw); m != "" {
		cleaned := strings.TrimSpace(m)
		if strings.Count(cleaned, "(") != strings.Count(cleaned, ")") {
			cleaned = strings.ReplaceAll(cleaned, "(", "")
			cleaned = strings.ReplaceAll(cleaned, ")", "")
		}
		if len(regexp.MustCompile(`\d`).FindAllString(cleaned, -1)) >= 9 {
			p.Telephone = cleaned
		}
	}
	reLI := regexp.MustCompile(`https?://(?:www\.)?linkedin\.com/in/[A-Za-z0-9\-_%]+/?`)
	if m := reLI.FindString(raw); m != "" {
		p.LinkedInURL = m
	}
	reGH := regexp.MustCompile(`https?://(?:www\.)?github\.com/[A-Za-z0-9\-_]+/?`)
	if m := reGH.FindString(raw); m != "" {
		p.GitHubURL = m
	}

	// Country / City heuristics (check top header lines first for accurate current location)
	knownLocs := map[string][2]string{
		"accra":     {"Accra", "Ghana"},
		"kumasi":    {"Kumasi", "Ghana"},
		"ghana":     {"", "Ghana"},
		"berlin":    {"Berlin", "Germany"},
		"munich":    {"Munich", "Germany"},
		"frankfurt": {"Frankfurt", "Germany"},
		"hamburg":   {"Hamburg", "Germany"},
		"bonn":      {"Bonn", "Germany"},
		"vienna":    {"Vienna", "Austria"},
		"zurich":    {"Zurich", "Switzerland"},
		"amsterdam": {"Amsterdam", "Netherlands"},
		"london":    {"London", "United Kingdom"},
		"germany":   {"", "Germany"},
		"austria":   {"", "Austria"},
	}
	headerLower := strings.ToLower(strings.Join(cleanLines[:headerLimit], " "))
	lowerRaw := strings.ToLower(raw)
	for _, scope := range []string{headerLower, lowerRaw} {
		for kw, loc := range knownLocs {
			if strings.Contains(scope, kw) {
				if p.City == "" && loc[0] != "" {
					p.City = loc[0]
				}
				if p.Country == "" && loc[1] != "" {
					p.Country = loc[1]
				}
			}
		}
	}

	// Section-based layout-aware parsing
	section := ""
	var summaryBuf []string
	var curExp *ExtractedExperience
	flushExp := func() {
		if curExp != nil && (curExp.Employer != "" || curExp.JobTitle != "") {
			p.Experience = append(p.Experience, *curExp)
		}
		curExp = nil
	}

	for _, line := range cleanLines {
		low := strings.ToLower(strings.TrimSpace(strings.TrimRight(line, ":")))
		// Normalize internal spacing around slashes for section matching
		normSec := regexp.MustCompile(`\s+`).ReplaceAllString(low, " ")
		switch normSec {
		case "summary", "about", "professional summary", "profile", "profile summary", "profil":
			flushExp()
			section = "summary"
			continue
		case "experience", "work experience", "employment", "employment history", "professional experience", "professional/ industry experience", "professional/industry experience", "industry experience", "berufserfahrung":
			flushExp()
			section = "experience"
			continue
		case "skills", "top skills", "technical skills", "core competencies", "kenntnisse":
			flushExp()
			section = "skills"
			continue
		case "education", "educational background", "academic background", "ausbildung", "studium":
			flushExp()
			section = "education"
			continue
		case "certifications", "licenses & certifications", "professional licenses & certificates", "licenses and certifications", "certificates", "zertifizierungen":
			flushExp()
			section = "certifications"
			continue
		case "languages", "sprachen":
			flushExp()
			section = "languages"
			continue
		case "projects", "projects/lead works", "projects / lead works", "key projects", "projekte":
			flushExp()
			section = "projects"
			continue
		case "leadership", "leadership experience":
			flushExp()
			section = "leadership"
			continue
		case "awards", "awards & honors", "awards & involvement", "honors & awards", "honors-awards":
			flushExp()
			section = "awards"
			continue
		case "strength/ attributes", "strengths/ attributes", "strengths & attributes", "strengths", "references", "referees":
			flushExp()
			section = "ignore"
			continue
		}

		switch section {
		case "summary":
			summaryBuf = append(summaryBuf, stripBulletNoise(line))

		case "skills":
			// Multi-column bulleted skills (e.g. "• C++/C#/Rust   • CI/CD Pipelines   • Java/Javascript")
			if strings.ContainsAny(line, "•▪●❖") {
				segs := regexp.MustCompile(`[•▪●❖]+`).Split(line, -1)
				for _, seg := range segs {
					if tok := strings.TrimSpace(seg); len(tok) >= 2 && len(tok) <= 65 {
						p.Skills = append(p.Skills, ExtractedSkill{Name: tok, Category: "technical", Proficiency: "advanced"})
					}
				}
			} else {
				for _, col := range splitLayoutCols(line) {
					for _, token := range splitList(col) {
						if len(token) >= 2 && len(token) <= 60 {
							p.Skills = append(p.Skills, ExtractedSkill{Name: token, Category: "technical", Proficiency: "advanced"})
						}
					}
				}
			}

		case "experience":
			if isBulletLine(line) {
				bullet := stripBulletNoise(line)
				if curExp != nil && bullet != "" {
					curExp.Responsibilities = append(curExp.Responsibilities, bullet)
					if regexp.MustCompile(`\d+%|\$\d+|reduced|improved|led|built|automated|deployed|designed`).MatchString(strings.ToLower(bullet)) {
						curExp.Achievements = append(curExp.Achievements, bullet)
					}
				}
				continue
			}
			// Check for tabular employer line with date range or multi-year (e.g. "Comsec Technology Solutions Ltd.   East Legon, Accra   2023 – Present")
			dateMatch := reDateRange.FindStringSubmatch(line)
			multiYrMatch := reMultiYear.FindStringSubmatch(line)
			if dateMatch != nil || multiYrMatch != nil {
				flushExp()
				var sd, ed string
				var prefix string
				if dateMatch != nil {
					sd = strings.TrimSpace(dateMatch[1])
					ed = strings.TrimSpace(dateMatch[2])
					prefix = strings.TrimSpace(reDateRange.ReplaceAllString(line, ""))
				} else {
					sd = strings.TrimSpace(multiYrMatch[1])
					prefix = strings.TrimSpace(reMultiYear.ReplaceAllString(line, ""))
				}
				cols := splitLayoutCols(prefix)
				ex := &ExtractedExperience{
					StartDate: sd,
					EndDate:   ed,
					IsCurrent: strings.Contains(strings.ToLower(ed), "present") || strings.Contains(strings.ToLower(ed), "current") || strings.Contains(strings.ToLower(ed), "heute"),
				}
				if len(cols) >= 2 {
					ex.Employer = cols[0]
					ex.Location = cols[1]
				} else if len(cols) == 1 {
					title, emp := splitTitleEmployer(cols[0])
					if emp != "" {
						ex.JobTitle = title
						ex.Employer = emp
					} else {
						ex.Employer = cols[0]
					}
				}
				curExp = ex
			} else if curExp != nil && curExp.JobTitle == "" && len(curExp.Responsibilities) == 0 {
				// Line immediately following Employer + Dates is the Job Title!
				curExp.JobTitle = strings.TrimSpace(line)
			} else if curExp != nil && len(curExp.Responsibilities) > 0 {
				// Wrapped continuation line of the previous bullet!
				last := len(curExp.Responsibilities) - 1
				curExp.Responsibilities[last] = strings.TrimSpace(curExp.Responsibilities[last] + " " + line)
			} else if strings.Contains(line, " at ") || strings.Contains(line, " | ") || strings.Contains(line, " @ ") {
				flushExp()
				title, emp := splitTitleEmployer(line)
				curExp = &ExtractedExperience{JobTitle: title, Employer: emp}
			}

		case "education":
			lowEdu := strings.ToLower(line)
			// Skip coursework/GPA continuation lines cleanly so they never become fake universities!
			if strings.HasPrefix(lowEdu, "relevant coursework") || strings.HasPrefix(lowEdu, "coursework") ||
				strings.HasPrefix(lowEdu, "fgpa") || strings.HasPrefix(lowEdu, "cgpa") || strings.HasPrefix(lowEdu, "gpa") ||
				strings.HasPrefix(lowEdu, "(first class") || strings.HasPrefix(lowEdu, "(second class") ||
				strings.HasPrefix(lowEdu, "agona ") || strings.HasPrefix(lowEdu, "& ") {
				continue
			}
			// Attach "Major: ..." directly to the most recent education entry's FieldOfStudy
			if strings.HasPrefix(lowEdu, "major:") {
				if len(p.Education) > 0 {
					maj := strings.TrimSpace(line[len("major:"):])
					// Strip any trailing FGPA column
					maj = strings.TrimSpace(regexp.MustCompile(`(?i)\s+FGPA:.*$`).ReplaceAllString(maj, ""))
					if maj != "" {
						p.Education[len(p.Education)-1].FieldOfStudy = maj
					}
				}
				continue
			}
			// Only start a new Education row when it has a date range or looks like a real institution line
			ed := ExtractedEducation{}
			workLine := line
			hasDate := false
			if m := reDateRange.FindStringSubmatch(workLine); m != nil {
				hasDate = true
				ed.StartDate = strings.TrimSpace(m[1])
				ed.EndDate = strings.TrimSpace(m[2])
				workLine = strings.TrimSpace(reDateRange.ReplaceAllString(workLine, ""))
			}
			cols := splitLayoutCols(workLine)
			if len(cols) >= 2 {
				ed.Institution = cols[0]
				ed.Degree = cols[1]
				if len(cols) >= 3 {
					ed.FieldOfStudy = cols[2]
				}
			} else if len(cols) == 1 && (hasDate || reSchoolTokens.MatchString(cols[0])) {
				parts := splitPipeOrComma(cols[0])
				if len(parts) >= 2 {
					ed.Institution = parts[0]
					ed.Degree = parts[1]
					if len(parts) >= 3 {
						ed.FieldOfStudy = parts[2]
					}
				} else {
					ed.Institution = cols[0]
				}
			}
			if ed.Institution != "" && (hasDate || reSchoolTokens.MatchString(ed.Institution)) {
				p.Education = append(p.Education, ed)
			}

		case "certifications":
			clean := stripBulletNoise(line)
			if clean == "" {
				continue
			}
			c := ExtractedCert{}
			if ym := reEndYear.FindStringSubmatch(clean); ym != nil {
				c.IssueDate = ym[1]
				clean = strings.TrimSpace(reEndYear.ReplaceAllString(clean, ""))
			}
			// Split "Certificate Name – Issuer" or "Certificate Name - Issuer" (never on commas!)
			for _, sep := range []string{" – ", " — ", " - "} {
				if idx := strings.LastIndex(clean, sep); idx > 4 {
					c.Name = strings.TrimSpace(clean[:idx])
					c.Issuer = strings.TrimSpace(clean[idx+len(sep):])
					break
				}
			}
			if c.Name == "" {
				c.Name = clean
			}
			if c.Name != "" {
				p.Certifications = append(p.Certifications, c)
			}

		case "languages":
			for _, item := range splitList(line) {
				parts := strings.SplitN(item, "(", 2)
				lang := strings.TrimSpace(parts[0])
				prof := "professional"
				if len(parts) == 2 {
					prof = strings.TrimRight(strings.TrimSpace(parts[1]), ")")
				} else if kv := strings.SplitN(item, "-", 2); len(kv) == 2 {
					lang = strings.TrimSpace(kv[0])
					prof = strings.TrimSpace(kv[1])
				}
				if lang != "" {
					p.Languages = append(p.Languages, ExtractedLanguage{Language: lang, Proficiency: prof})
				}
			}

		case "projects":
			if isBulletLine(line) {
				clean := stripBulletNoise(line)
				if clean != "" {
					p.Projects = append(p.Projects, clean)
					p.ProjectEntries = append(p.ProjectEntries, ExtractedCustomEntry{Title: clean})
				}
			} else if len(p.ProjectEntries) > 0 {
				// Wrapped continuation line
				last := len(p.ProjectEntries) - 1
				p.ProjectEntries[last].Title = strings.TrimSpace(p.ProjectEntries[last].Title + " " + line)
				p.Projects[last] = p.ProjectEntries[last].Title
			}

		case "leadership":
			clean := stripBulletNoise(line)
			if clean == "" {
				continue
			}
			entry := ExtractedCustomEntry{}
			work := clean
			if m := reDateRange.FindStringSubmatch(work); m != nil {
				entry.Period = strings.TrimSpace(m[1]) + " – " + strings.TrimSpace(m[2])
				work = strings.TrimSpace(reDateRange.ReplaceAllString(work, ""))
			} else if ym := reEndYear.FindStringSubmatch(work); ym != nil {
				entry.Period = ym[1]
				work = strings.TrimSpace(reEndYear.ReplaceAllString(work, ""))
			}
			cols := splitLayoutCols(work)
			if len(cols) >= 2 {
				entry.Organization = cols[0]
				entry.Title = cols[1]
			} else {
				entry.Title = work
			}
			if entry.Title != "" {
				p.LeadershipEntries = append(p.LeadershipEntries, entry)
			}

		case "awards":
			clean := stripBulletNoise(line)
			if clean == "" {
				continue
			}
			entry := ExtractedCustomEntry{}
			work := clean
			if m := reDateRange.FindStringSubmatch(work); m != nil {
				entry.Period = strings.TrimSpace(m[1]) + " – " + strings.TrimSpace(m[2])
				work = strings.TrimSpace(reDateRange.ReplaceAllString(work, ""))
			} else if ym := reEndYear.FindStringSubmatch(work); ym != nil {
				entry.Period = ym[1]
				work = strings.TrimSpace(reEndYear.ReplaceAllString(work, ""))
			}
			cols := splitLayoutCols(work)
			if len(cols) >= 2 {
				entry.Organization = cols[0]
				entry.Title = cols[1]
			} else {
				entry.Title = work
			}
			if entry.Title != "" {
				p.AwardEntries = append(p.AwardEntries, entry)
			}
		}
	}
	flushExp()
	p.ProfessionalSummary = strings.Join(summaryBuf, " ")

	// Deduplicate skills & enrich from known cybersecurity/engineering keywords if Skills section was sparse
	if len(p.Skills) == 0 {
		catalog := []string{"AWS", "Azure", "GCP", "Kubernetes", "Docker", "Terraform", "SIEM", "Splunk", "Sentinel", "Zero Trust", "WAF", "DDoS", "IAM", "SOAR", "EDR", "ISO 27001", "SOC 2", "GDPR", "NIS2", "Python", "Go", "Golang", "Linux", "DevSecOps", "CI/CD", "Vulnerability Management", "Incident Response", "Penetration Testing", "Network Security", "Cloud Security", "Firewall", "Threat Hunting"}
		for _, kw := range catalog {
			if strings.Contains(lowerRaw, strings.ToLower(kw)) {
				p.Skills = append(p.Skills, ExtractedSkill{Name: kw, Category: "technical", Proficiency: "advanced"})
			}
		}
	}
	p.Skills = dedupSkills(p.Skills)
	if len(p.Experience) > 0 {
		if p.CurrentRole == "" {
			p.CurrentRole = p.Experience[0].JobTitle
		}
		if p.Headline == "" {
			p.Headline = p.Experience[0].JobTitle
		}
	}
	if p.YearsOfExperience == 0 && len(p.Experience) > 0 {
		p.YearsOfExperience = float64(len(p.Experience)) * 1.5
		if p.YearsOfExperience > 8 {
			p.YearsOfExperience = 6
		}
	}
	return p
}

func splitTitleEmployer(s string) (string, string) {
	for _, sep := range []string{" at ", " @ ", " | ", " — ", " – ", " - "} {
		if parts := strings.SplitN(s, sep, 2); len(parts) == 2 {
			return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		}
	}
	return strings.TrimSpace(s), ""
}

func splitList(line string) []string {
	clean := strings.TrimLeft(line, "-•* ")
	re := regexp.MustCompile(`[,;|•·]+`)
	raw := re.Split(clean, -1)
	var out []string
	for _, item := range raw {
		if t := strings.TrimSpace(item); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func splitPipeOrComma(s string) []string {
	sep := ","
	if strings.Contains(s, "|") {
		sep = "|"
	} else if strings.Contains(s, " - ") {
		sep = " - "
	}
	parts := strings.Split(s, sep)
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func dedupSkills(in []ExtractedSkill) []ExtractedSkill {
	seen := map[string]bool{}
	var out []ExtractedSkill
	for _, s := range in {
		k := strings.ToLower(strings.TrimSpace(s.Name))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	return out
}

func detectMissingFields(p *ExtractedProfile) []string {
	var missing []string
	if p.FullName == "" {
		missing = append(missing, "full_name")
	}
	if p.Email == "" {
		missing = append(missing, "email")
	}
	if p.Telephone == "" {
		missing = append(missing, "telephone")
	}
	if p.Country == "" {
		missing = append(missing, "country")
	}
	if len(p.Experience) == 0 {
		missing = append(missing, "experience")
	}
	if len(p.Skills) == 0 {
		missing = append(missing, "skills")
	}
	return missing
}
