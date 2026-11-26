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
	"strings"
	"time"

	"github.com/ledongthuc/pdf"

	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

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

func extractPDFText(data []byte) (string, error) {
	// Primary: use Poppler `pdftotext -layout -enc UTF-8` when available to preserve true multi-column visual reading order
	if pdfToTextBin, lookErr := exec.LookPath("pdftotext"); lookErr == nil && pdfToTextBin != "" {
		if tmp, err := os.CreateTemp("", "jobtex-pdf-*.pdf"); err == nil {
			tmpPath := tmp.Name()
			_, writeErr := tmp.Write(data)
			_ = tmp.Close()
			defer os.Remove(tmpPath)
			if writeErr == nil {
				tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				out, runErr := exec.CommandContext(tctx, pdfToTextBin, "-layout", "-enc", "UTF-8", tmpPath, "-").Output()
				cancel()
				if runErr == nil && len(strings.TrimSpace(string(out))) > 40 {
					return normalizeNewlines(string(out)), nil
				}
			}
		}
	}

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err == nil {
		var sb strings.Builder
		numPages := r.NumPage()
		for i := 1; i <= numPages; i++ {
			p := r.Page(i)
			if p.V.IsNull() {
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
		if len(clipped) > 14000 {
			clipped = clipped[:14000]
		}
		var llmOut ExtractedProfile
		_, err := router.CompleteJSON(ctx, llm.ChatRequest{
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
	if len(dst.Skills) == 0 {
		dst.Skills = src.Skills
	}
	if len(dst.Experience) == 0 {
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
}

func deterministicParse(raw string) *ExtractedProfile {
	p := &ExtractedProfile{}
	lines := strings.Split(normalizeNewlines(raw), "\n")
	cleanLines := make([]string, 0, len(lines))
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			cleanLines = append(cleanLines, t)
		}
	}
	if len(cleanLines) > 0 {
		// First non-contact line is typically the candidate name
		first := cleanLines[0]
		if !strings.Contains(first, "@") && len(first) <= 80 && !strings.HasPrefix(strings.ToLower(first), "contact") {
			p.FullName = first
		}
	}
	if len(cleanLines) > 1 && !strings.Contains(cleanLines[1], "@") && !strings.Contains(cleanLines[1], "http") && len(cleanLines[1]) <= 120 {
		p.Headline = cleanLines[1]
		p.CurrentRole = cleanLines[1]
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

	// Country / City heuristics
	knownLocs := map[string][2]string{
		"berlin":    {"Berlin", "Germany"},
		"munich":    {"Munich", "Germany"},
		"frankfurt": {"Frankfurt", "Germany"},
		"hamburg":   {"Hamburg", "Germany"},
		"vienna":    {"Vienna", "Austria"},
		"zurich":    {"Zurich", "Switzerland"},
		"amsterdam": {"Amsterdam", "Netherlands"},
		"london":    {"London", "United Kingdom"},
		"germany":   {"", "Germany"},
		"austria":   {"", "Austria"},
	}
	lowerRaw := strings.ToLower(raw)
	for kw, loc := range knownLocs {
		if strings.Contains(lowerRaw, kw) {
			if p.City == "" && loc[0] != "" {
				p.City = loc[0]
			}
			if p.Country == "" && loc[1] != "" {
				p.Country = loc[1]
			}
		}
	}

	// Section-based parsing
	section := ""
	var summaryBuf []string
	var curExp *ExtractedExperience
	flushExp := func() {
		if curExp != nil && (curExp.Employer != "" || curExp.JobTitle != "") {
			p.Experience = append(p.Experience, *curExp)
		}
		curExp = nil
	}

	reDateRange := regexp.MustCompile(`(?i)((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)?\.?\s*\d{4})\s*[-–—to]+\s*((?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)?\.?\s*\d{4}|present|current|heute)`)

	for idx, line := range cleanLines {
		low := strings.ToLower(strings.TrimRight(line, ":"))
		switch low {
		case "summary", "about", "professional summary", "profile", "profil":
			flushExp()
			section = "summary"
			continue
		case "experience", "work experience", "employment", "employment history", "professional experience", "berufserfahrung":
			flushExp()
			section = "experience"
			continue
		case "skills", "top skills", "technical skills", "core competencies", "kenntnisse":
			flushExp()
			section = "skills"
			continue
		case "education", "ausbildung", "studium":
			flushExp()
			section = "education"
			continue
		case "certifications", "licenses & certifications", "certificates", "zertifizierungen":
			flushExp()
			section = "certifications"
			continue
		case "languages", "sprachen":
			flushExp()
			section = "languages"
			continue
		case "projects", "projekte":
			flushExp()
			section = "projects"
			continue
		}

		if idx <= 1 {
			continue
		}
		switch section {
		case "summary":
			summaryBuf = append(summaryBuf, line)
		case "skills":
			for _, token := range splitList(line) {
				if len(token) >= 2 && len(token) <= 60 {
					p.Skills = append(p.Skills, ExtractedSkill{Name: token, Category: "technical", Proficiency: "advanced"})
				}
			}
		case "experience":
			if m := reDateRange.FindStringSubmatch(line); m != nil {
				if curExp == nil {
					curExp = &ExtractedExperience{}
				}
				curExp.StartDate = strings.TrimSpace(m[1])
				curExp.EndDate = strings.TrimSpace(m[2])
				curExp.IsCurrent = strings.Contains(strings.ToLower(curExp.EndDate), "present") || strings.Contains(strings.ToLower(curExp.EndDate), "current")
				// Extract any title/company prefix on the same line
				prefix := strings.TrimSpace(reDateRange.ReplaceAllString(line, ""))
				prefix = strings.Trim(prefix, "|-, ")
				if prefix != "" && curExp.JobTitle == "" {
					title, emp := splitTitleEmployer(prefix)
					curExp.JobTitle = title
					curExp.Employer = emp
				}
			} else if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "•") || strings.HasPrefix(line, "*") {
				bullet := strings.TrimSpace(strings.TrimLeft(line, "-•* "))
				if curExp != nil && bullet != "" {
					curExp.Responsibilities = append(curExp.Responsibilities, bullet)
					if regexp.MustCompile(`\d+%|\$\d+|reduced|improved|led|built|automated|deployed`).MatchString(strings.ToLower(bullet)) {
						curExp.Achievements = append(curExp.Achievements, bullet)
					}
				}
			} else if strings.Contains(line, " at ") || strings.Contains(line, " | ") || strings.Contains(line, " - ") || strings.Contains(line, " @ ") {
				flushExp()
				title, emp := splitTitleEmployer(line)
				curExp = &ExtractedExperience{JobTitle: title, Employer: emp}
			} else if curExp == nil {
				curExp = &ExtractedExperience{Employer: line}
			} else if curExp.JobTitle == "" {
				curExp.JobTitle = line
			} else {
				curExp.Description = strings.TrimSpace(curExp.Description + " " + line)
			}
		case "education":
			ed := ExtractedEducation{}
			if m := reDateRange.FindStringSubmatch(line); m != nil {
				ed.StartDate = strings.TrimSpace(m[1])
				ed.EndDate = strings.TrimSpace(m[2])
				line = strings.TrimSpace(reDateRange.ReplaceAllString(line, ""))
			}
			parts := splitPipeOrComma(line)
			if len(parts) >= 2 {
				ed.Degree = parts[0]
				ed.Institution = parts[1]
				if len(parts) >= 3 {
					ed.FieldOfStudy = parts[2]
				}
			} else {
				ed.Institution = line
			}
			if ed.Institution != "" {
				p.Education = append(p.Education, ed)
			}
		case "certifications":
			clean := strings.TrimSpace(strings.TrimLeft(line, "-•*▪●❖ "))
			parts := splitPipeOrComma(clean)
			if len(parts) == 0 {
				continue
			}
			c := ExtractedCert{Name: parts[0]}
			if len(parts) >= 2 {
				c.Issuer = parts[1]
			}
			if len(parts) >= 3 {
				c.IssueDate = parts[2]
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
			clean := strings.TrimSpace(strings.TrimLeft(line, "-•* "))
			if clean != "" {
				p.Projects = append(p.Projects, clean)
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
	if len(p.Experience) > 0 && p.CurrentRole == "" {
		p.CurrentRole = p.Experience[0].JobTitle
	}
	if p.YearsOfExperience == 0 && len(p.Experience) > 0 {
		p.YearsOfExperience = float64(len(p.Experience)) * 2.5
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
