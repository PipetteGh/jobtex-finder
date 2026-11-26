package matching

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/db"
)

// Weights configures the weighted job suitability algorithm (Section 10 defaults sum to 100).
type Weights struct {
	TechnicalSkills  float64 `json:"technical_skills"`
	Experience       float64 `json:"experience"`
	Responsibilities float64 `json:"responsibilities"`
	Education        float64 `json:"education"`
	Certifications   float64 `json:"certifications"`
	Languages        float64 `json:"languages"`
	Location         float64 `json:"location"`
	Seniority        float64 `json:"seniority"`
}

func DefaultWeights() Weights {
	return Weights{
		TechnicalSkills:  25,
		Experience:       20,
		Responsibilities: 15,
		Education:        10,
		Certifications:   10,
		Languages:        10,
		Location:         5,
		Seniority:        5,
	}
}

// VacancyInput contains normalized vacancy attributes for structured suitability analysis.
type VacancyInput struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	EmployerName      string   `json:"employer_name"`
	Location          string   `json:"location"`
	Country           string   `json:"country"`
	WorkMode          string   `json:"work_mode"`
	EmploymentType    string   `json:"employment_type"`
	Seniority         string   `json:"seniority"`
	SalaryMin         *int     `json:"salary_min,omitempty"`
	SalaryMax         *int     `json:"salary_max,omitempty"`
	SalaryCurrency    string   `json:"salary_currency"`
	Description       string   `json:"description"`
	RequiredSkills    []string `json:"required_skills"`
	PreferredSkills   []string `json:"preferred_skills"`
	LanguagesRequired []string `json:"languages_required"`
	VisaSponsorship   *bool    `json:"visa_sponsorship,omitempty"`
	RelocationSupport *bool    `json:"relocation_support,omitempty"`
}

// MatchResult is the complete explainable suitability assessment stored in job_matches.
type MatchResult struct {
	VacancyID          string             `json:"vacancy_id"`
	CandidateID        string             `json:"candidate_id"`
	OverallScore       float64            `json:"overall_score"`
	ComponentScores    map[string]float64 `json:"component_scores"`
	StrongMatches      []string           `json:"strong_matches"`
	MissingMandatory   []string           `json:"missing_mandatory"`
	MissingPreferred   []string           `json:"missing_preferred"`
	TransferableSkills []string           `json:"transferable_skills"`
	Concerns           []string           `json:"concerns"`
	Recommendation     string             `json:"recommendation"`
	SuitabilityTier    string             `json:"suitability_tier"`
	SalaryFitNote      string             `json:"salary_fit_note"`
	VisaFitNote        string             `json:"visa_fit_note"`
}

// Evaluate computes a deterministic, transparent, configurable weighted match score without misrepresenting suitability.
func Evaluate(prof *candidate.FullProfile, vac VacancyInput, w Weights) MatchResult {
	totalW := w.TechnicalSkills + w.Experience + w.Responsibilities + w.Education + w.Certifications + w.Languages + w.Location + w.Seniority
	if totalW <= 0 {
		w = DefaultWeights()
		totalW = 100
	}

	res := MatchResult{
		VacancyID:          vac.ID,
		CandidateID:        prof.ID,
		ComponentScores:    map[string]float64{},
		StrongMatches:      []string{},
		MissingMandatory:   []string{},
		MissingPreferred:   []string{},
		TransferableSkills: []string{},
		Concerns:           []string{},
	}

	candSkills := map[string]bool{}
	var candSkillList []string
	for _, s := range prof.Skills {
		low := strings.ToLower(strings.TrimSpace(s.Name))
		if low != "" {
			candSkills[low] = true
			candSkillList = append(candSkillList, s.Name)
		}
	}
	candCorpus := buildCandidateCorpus(prof)
	lowDesc := strings.ToLower(vac.Title + " " + vac.Description)

	// Extract mandatory & preferred skills if caller didn't pre-populate them
	reqSkills := vac.RequiredSkills
	prefSkills := vac.PreferredSkills
	if len(reqSkills) == 0 {
		reqSkills, prefSkills = ExtractRequirementsFromText(vac.Title + "\n" + vac.Description)
	}

	// 1. Technical skills (differentiating mandatory vs preferred — never auto-rejecting on preferred only!)
	var techScore float64 = 70
	if len(reqSkills) > 0 || len(prefSkills) > 0 {
		reqHit := 0
		for _, rs := range reqSkills {
			low := strings.ToLower(rs)
			if candSkills[low] || hasWholeToken(candCorpus, low) {
				reqHit++
				res.StrongMatches = append(res.StrongMatches, rs)
			} else if hasTransferableOverlap(low, candCorpus) {
				reqHit++
				res.TransferableSkills = append(res.TransferableSkills, fmt.Sprintf("%s (transferable background)", rs))
			} else {
				res.MissingMandatory = append(res.MissingMandatory, rs)
			}
		}
		prefHit := 0
		for _, ps := range prefSkills {
			low := strings.ToLower(ps)
			if candSkills[low] || hasWholeToken(candCorpus, low) {
				prefHit++
				res.StrongMatches = append(res.StrongMatches, ps+" (preferred)")
			} else {
				res.MissingPreferred = append(res.MissingPreferred, ps)
			}
		}
		mandRatio := 1.0
		if len(reqSkills) > 0 {
			mandRatio = float64(reqHit) / float64(len(reqSkills))
		}
		prefRatio := 0.8
		if len(prefSkills) > 0 {
			prefRatio = float64(prefHit) / float64(len(prefSkills))
		}
		techScore = math.Min(100, (mandRatio*0.80+prefRatio*0.20)*100)
	} else {
		// Whole-word keyword overlap with candidate's verified skills
		hits := 0
		for _, sk := range candSkillList {
			low := strings.ToLower(strings.TrimSpace(sk))
			if len(low) < 2 {
				continue
			}
			if hasWholeToken(lowDesc, low) {
				hits++
				res.StrongMatches = append(res.StrongMatches, sk)
			}
		}
		if hits > 0 {
			techScore = math.Min(100, 45+float64(hits)*12)
		} else {
			domainHits := detectITDomainOverlap(vac.Title, lowDesc, candCorpus)
			if len(domainHits) > 0 {
				for _, dh := range domainHits {
					res.TransferableSkills = append(res.TransferableSkills, dh+" (IT domain match)")
				}
				techScore = math.Min(82, 60+float64(len(domainHits))*8)
			} else {
				techScore = 10
			}
		}
	}
	res.ComponentScores["technical_skills"] = round2(techScore)

	// 2. Professional experience
	reqYears := parseRequiredYears(vac.Description)
	expScore := 75.0
	if reqYears > 0 {
		if prof.YearsOfExperience >= reqYears {
			expScore = 95
		} else if prof.YearsOfExperience >= reqYears*0.7 {
			expScore = 75
		} else {
			expScore = math.Max(30, (prof.YearsOfExperience/reqYears)*80)
			res.Concerns = append(res.Concerns, fmt.Sprintf("Advertised %.0f+ years experience vs %.1f recorded years", reqYears, prof.YearsOfExperience))
		}
	} else if len(prof.Experience) >= 2 {
		expScore = 88
	}
	res.ComponentScores["experience"] = round2(expScore)

	// 3. Responsibilities semantic/token similarity
	respSim := CosineSimilarity(SimpleEmbedding(candCorpus), SimpleEmbedding(lowDesc))
	respScore := math.Min(100, math.Max(25, respSim*150))
	res.ComponentScores["responsibilities"] = round2(respScore)

	// 4. Education
	eduScore := 80.0
	if len(prof.Education) > 0 {
		eduScore = 92
	} else if strings.Contains(lowDesc, "degree") || strings.Contains(lowDesc, "bachelor") || strings.Contains(lowDesc, "master") {
		eduScore = 50
		res.Concerns = append(res.Concerns, "Vacancy mentions university degree; candidate education section is incomplete")
	}
	res.ComponentScores["education"] = round2(eduScore)

	// 5. Certifications
	certScore := 75.0
	knownCerts := []string{"cissp", "cism", "cisa", "oscp", "security+", "aws certified", "cka", "cks", "ccsp", "iso 27001"}
	askedCerts := 0
	matchedCerts := 0
	candCertText := ""
	for _, c := range prof.Certifications {
		candCertText += " " + strings.ToLower(c.Name)
	}
	for _, kc := range knownCerts {
		if strings.Contains(lowDesc, kc) {
			askedCerts++
			if strings.Contains(candCertText, kc) {
				matchedCerts++
				res.StrongMatches = append(res.StrongMatches, strings.ToUpper(kc))
			}
		}
	}
	if askedCerts > 0 {
		certScore = math.Min(100, 45+55*(float64(matchedCerts)/float64(askedCerts)))
	} else if len(prof.Certifications) > 0 {
		certScore = 90
	}
	res.ComponentScores["certifications"] = round2(certScore)

	// 6. Language requirements
	langScore := 85.0
	candLangs := map[string]bool{}
	for _, l := range prof.Languages {
		candLangs[strings.ToLower(l.Language)] = true
	}
	if len(candLangs) == 0 {
		candLangs["english"] = true
	}
	reqLangs := vac.LanguagesRequired
	if len(reqLangs) == 0 {
		if strings.Contains(lowDesc, "deutsch") || strings.Contains(lowDesc, "german") {
			reqLangs = append(reqLangs, "German")
		}
		if strings.Contains(lowDesc, "english") || strings.Contains(lowDesc, "englisch") || len(reqLangs) == 0 {
			reqLangs = append(reqLangs, "English")
		}
	}
	langHits := 0
	for _, rl := range reqLangs {
		if candLangs[strings.ToLower(rl)] {
			langHits++
		} else {
			res.Concerns = append(res.Concerns, fmt.Sprintf("Language requirement %s not confirmed in candidate profile", rl))
		}
	}
	if len(reqLangs) > 0 {
		langScore = math.Max(30, (float64(langHits)/float64(len(reqLangs)))*100)
	}
	res.ComponentScores["languages"] = round2(langScore)

	// 7. Location & work arrangement
	locScore := 75.0
	if vac.WorkMode == "remote" || strings.Contains(lowDesc, "remote") {
		locScore = 95
	} else if prof.Country != "" && strings.Contains(strings.ToLower(vac.Country+" "+vac.Location), strings.ToLower(prof.Country)) {
		locScore = 95
	} else if targetCountries, ok := prof.Preferences["target_countries"].([]any); ok {
		for _, tc := range targetCountries {
			if s, ok := tc.(string); ok && s != "" && strings.Contains(strings.ToLower(vac.Country+" "+vac.Location), strings.ToLower(s)) {
				locScore = 92
				break
			}
		}
	}
	res.ComponentScores["location"] = round2(locScore)

	// 8. Seniority alignment
	senScore := 82.0
	lowTitle := strings.ToLower(vac.Title)
	if strings.Contains(lowTitle, "principal") || strings.Contains(lowTitle, "director") || strings.Contains(lowTitle, "ciso") {
		if prof.YearsOfExperience < 7 {
			senScore = 50
			res.Concerns = append(res.Concerns, "Role appears executive/principal level relative to recorded experience")
		} else {
			senScore = 92
		}
	} else if strings.Contains(lowTitle, "senior") || strings.Contains(lowTitle, "lead") || strings.Contains(lowTitle, "architect") {
		if prof.YearsOfExperience >= 4 {
			senScore = 94
		} else {
			senScore = 65
		}
	}
	res.ComponentScores["seniority"] = round2(senScore)

	weighted := (techScore*w.TechnicalSkills +
		expScore*w.Experience +
		respScore*w.Responsibilities +
		eduScore*w.Education +
		certScore*w.Certifications +
		langScore*w.Languages +
		locScore*w.Location +
		senScore*w.Seniority) / totalW

	if len(res.StrongMatches) == 0 && len(res.TransferableSkills) == 0 {
		weighted = math.Min(weighted, 28.0)
		res.Concerns = append(res.Concerns, "No verified technical skill or role overlap detected with candidate profile")
	}
	if isNonITRoleTitle(vac.Title) && isITCandidate(candCorpus) {
		weighted = math.Min(weighted, 24.0)
		res.Concerns = append(res.Concerns, "Role title is outside candidate's IT/Engineering domain")
	}

	res.OverallScore = round2(weighted)
	switch {
	case res.OverallScore >= 82:
		res.SuitabilityTier = "strong"
		res.Recommendation = "Strong match: prioritize tailored CV, cover letter, and application."
	case res.OverallScore >= 70:
		res.SuitabilityTier = "good"
		res.Recommendation = "Good match: candidate meets core requirements; highlight aligned achievements."
	case res.OverallScore >= 55:
		res.SuitabilityTier = "medium"
		res.Recommendation = "Moderate match: viable with transferable skills emphasis; review missing requirements."
	case res.OverallScore >= 40:
		res.SuitabilityTier = "low"
		res.Recommendation = "Low match: significant qualification gaps; manual review advised before applying."
	default:
		res.SuitabilityTier = "unsuitable"
		res.Recommendation = "Unsuitable match: skip automated application."
	}

	// Salary & Visa Intelligence (§27 recommended enhancements)
	res.SalaryFitNote = assessSalaryFit(prof, vac)
	res.VisaFitNote = assessVisaFit(prof, vac)
	return res
}

// SaveMatch persists a computed MatchResult to job_matches and updates vacancy status.
func SaveMatch(ctx context.Context, store *db.Store, m MatchResult) error {
	_, err := store.Pool.Exec(ctx, `
		INSERT INTO job_matches (
			candidate_id, vacancy_id, overall_score, component_scores, strong_matches,
			missing_mandatory, missing_preferred, transferable_skills, concerns,
			recommendation, suitability_tier, salary_fit_note, visa_fit_note, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW())
		ON CONFLICT (candidate_id, vacancy_id) DO UPDATE SET
			overall_score=EXCLUDED.overall_score, component_scores=EXCLUDED.component_scores,
			strong_matches=EXCLUDED.strong_matches, missing_mandatory=EXCLUDED.missing_mandatory,
			missing_preferred=EXCLUDED.missing_preferred, transferable_skills=EXCLUDED.transferable_skills,
			concerns=EXCLUDED.concerns, recommendation=EXCLUDED.recommendation,
			suitability_tier=EXCLUDED.suitability_tier, salary_fit_note=EXCLUDED.salary_fit_note,
			visa_fit_note=EXCLUDED.visa_fit_note, updated_at=NOW()
	`, m.CandidateID, m.VacancyID, m.OverallScore, m.ComponentScores, m.StrongMatches,
		m.MissingMandatory, m.MissingPreferred, m.TransferableSkills, m.Concerns,
		m.Recommendation, m.SuitabilityTier, m.SalaryFitNote, m.VisaFitNote)
	if err != nil {
		return err
	}
	nextStatus := "analyzed"
	if m.OverallScore >= 65 {
		nextStatus = "shortlisted"
	}
	_, _ = store.Pool.Exec(ctx, `UPDATE vacancies SET status = CASE WHEN status='applied' THEN 'applied' ELSE $2 END, analyzed_at=NOW(), updated_at=NOW() WHERE id=$1`, m.VacancyID, nextStatus)
	return nil
}

// ExtractRequirementsFromText extracts technical mandatory vs preferred skills from a job description.
func ExtractRequirementsFromText(text string) (required []string, preferred []string) {
	low := strings.ToLower(text)
	skills := []string{
		"AWS", "Azure", "GCP", "Kubernetes", "Docker", "Terraform", "SIEM", "Splunk", "Microsoft Sentinel",
		"Zero Trust", "WAF", "DDoS", "IAM", "SOAR", "EDR", "XDR", "ISO 27001", "SOC 2", "GDPR", "NIS2",
		"Python", "Go", "Linux", "DevSecOps", "CI/CD", "Vulnerability Management", "Incident Response",
		"Penetration Testing", "Network Security", "Cloud Security", "Firewall", "Threat Hunting",
		"PKI", "Active Directory", "OAuth", "OIDC", "SAML", "Security Architecture", "SOC", "MITRE ATT&CK",
		"React", "TypeScript", "PostgreSQL", "Node.js", "Java", "Rust", "C++", "Ansible",
	}
	prefIdx := strings.Index(low, "nice to have")
	if prefIdx == -1 {
		prefIdx = strings.Index(low, "preferred")
	}
	if prefIdx == -1 {
		prefIdx = strings.Index(low, "bonus")
	}
	for _, sk := range skills {
		pos := strings.Index(low, strings.ToLower(sk))
		if pos == -1 {
			continue
		}
		if prefIdx != -1 && pos > prefIdx {
			preferred = append(preferred, sk)
		} else {
			required = append(required, sk)
		}
	}
	return required, preferred
}

func assessSalaryFit(prof *candidate.FullProfile, vac VacancyInput) string {
	minPref := 0
	if v, ok := prof.Preferences["min_salary_eur"].(int); ok {
		minPref = v
	}
	if vac.SalaryMin != nil || vac.SalaryMax != nil {
		lo, hi := 0, 0
		if vac.SalaryMin != nil {
			lo = *vac.SalaryMin
		}
		if vac.SalaryMax != nil {
			hi = *vac.SalaryMax
		}
		if minPref > 0 && hi > 0 && hi < minPref {
			return fmt.Sprintf("Below expectation: advertised %d-%d %s vs minimum %d EUR", lo, hi, vac.SalaryCurrency, minPref)
		}
		return fmt.Sprintf("Advertised range: %d-%d %s (aligned with expectations)", lo, hi, vac.SalaryCurrency)
	}
	// Regional cybersecurity/engineering market benchmark estimate
	lowTitle := strings.ToLower(vac.Title)
	if strings.Contains(lowTitle, "architect") || strings.Contains(lowTitle, "principal") {
		return "Salary undisclosed; estimated EU market range: €85,000–€125,000"
	}
	if strings.Contains(lowTitle, "senior") || strings.Contains(lowTitle, "cloud security") || strings.Contains(lowTitle, "devsecops") {
		return "Salary undisclosed; estimated EU market range: €72,000–€105,000"
	}
	return "Salary undisclosed; estimated EU market range: €58,000–€85,000"
}

func assessVisaFit(prof *candidate.FullProfile, vac VacancyInput) string {
	low := strings.ToLower(vac.Description)
	if (vac.VisaSponsorship != nil && *vac.VisaSponsorship) || strings.Contains(low, "visa sponsorship") || strings.Contains(low, "blue card") || strings.Contains(low, "relocation") {
		return "Visa sponsorship / relocation assistance explicitly mentioned."
	}
	if strings.Contains(low, "no visa sponsorship") || strings.Contains(low, "must have existing work authorization") {
		if prof.VisaSponsorshipReq {
			return "Warning: employer states no visa sponsorship available."
		}
		return "Requires local work authorization."
	}
	if prof.VisaSponsorshipReq {
		return "Visa sponsorship not explicitly confirmed; verify international eligibility."
	}
	return "No visa blockers identified."
}

func buildCandidateCorpus(p *candidate.FullProfile) string {
	var sb strings.Builder
	sb.WriteString(p.Headline + " " + p.CurrentRole + " " + p.ProfessionalSummary + " ")
	for _, s := range p.Skills {
		sb.WriteString(s.Name + " ")
	}
	for _, e := range p.Experience {
		sb.WriteString(e.JobTitle + " " + e.Employer + " " + e.Description + " " + strings.Join(e.Responsibilities, " ") + " " + strings.Join(e.Achievements, " ") + " ")
	}
	for _, c := range p.Certifications {
		sb.WriteString(c.Name + " ")
	}
	return strings.ToLower(sb.String())
}

func hasTransferableOverlap(skill, corpus string) bool {
	clusters := [][]string{
		{"aws", "azure", "gcp", "cloud security", "cloud"},
		{"splunk", "sentinel", "siem", "qradar", "elk", "soc"},
		{"kubernetes", "docker", "containers", "devsecops", "terraform"},
		{"waf", "ddos", "firewall", "network security", "zero trust"},
	}
	for _, cl := range clusters {
		inCluster := false
		for _, item := range cl {
			if skill == item {
				inCluster = true
				break
			}
		}
		if inCluster {
			for _, item := range cl {
				if strings.Contains(corpus, item) {
					return true
				}
			}
		}
	}
	return false
}

func parseRequiredYears(desc string) float64 {
	re := regexp.MustCompile(`(?i)(\d{1,2})\+?\s*(?:years|yrs|jahre)`)
	if m := re.FindStringSubmatch(desc); len(m) == 2 {
		var y float64
		_, _ = fmt.Sscanf(m[1], "%f", &y)
		if y > 0 && y <= 20 {
			return y
		}
	}
	return 0
}

// SimpleEmbedding creates a deterministic 64-dim normalized token-hash vector for semantic similarity & pgvector storage.
func SimpleEmbedding(text string) []float64 {
	const dims = 64
	vec := make([]float64, dims)
	re := regexp.MustCompile(`[a-z0-9\+\#]{2,}`)
	tokens := re.FindAllString(strings.ToLower(text), -1)
	for _, tok := range tokens {
		var h uint32 = 2166136261
		for i := 0; i < len(tok); i++ {
			h ^= uint32(tok[i])
			h *= 16777619
		}
		vec[int(h%dims)] += 1.0
	}
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}

// CosineSimilarity computes cosine similarity between two equal-length embeddings.
func CosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func hasWholeToken(corpus, needle string) bool {
	if needle == "" {
		return false
	}
	pattern := `(?i)(?:^|[^a-z0-9\+\#])` + regexp.QuoteMeta(needle) + `(?:$|[^a-z0-9\+\#])`
	return regexp.MustCompile(pattern).MatchString(corpus)
}

func isITCandidate(candCorpus string) bool {
	candITSignals := []string{"cybersecurity", "cloud", "network", "software", "linux", "aws", "devops", "system", "security", "python", "information technology", "computer science"}
	for _, sig := range candITSignals {
		if strings.Contains(candCorpus, sig) {
			return true
		}
	}
	return false
}

func isNonITRoleTitle(vacTitle string) bool {
	lowTitle := strings.ToLower(vacTitle)
	nonITBlockers := []string{
		"compliance counsel", "finance & controlling", "office manager", "administrative assistant",
		"administrative business partner", "executive assistant", "health and safety",
		"kaufmännisch", "kaufmaennisch", "buchhaltung", "rechtsanwalt", "human resources",
		"talent acquisition", "recruiter", "vertrieb", "sales manager", "inside sales",
		"account executive", "revenue operations", "accountant", "corporate accountant",
		"copywriter", "freelance writer", "content reviewer", "patient care", "customer service",
		"customer success", "payment integrity", "chief of staff", "structured finance",
		"vice president, biddable", "real estate", "marketing manager", "social media",
		"tax manager", "payroll", "nurse", "doctor", "receptionist", "driver", "warehouse",
		"waiter", "chef", "cleaner", "housekeeping", "cashier", "retail",
	}
	for _, blk := range nonITBlockers {
		if strings.Contains(lowTitle, blk) {
			return true
		}
	}
	return false
}

// detectITDomainOverlap recognizes genuine English & German IT/Tech/Cybersecurity/Cloud/SysAdmin/Software
// job titles even when a portal list page only provides a short title snippet, while keeping non-IT roles
// (Finance, Legal, Compliance, Office Manager, Sales, HR) strictly excluded.
func detectITDomainOverlap(vacTitle, lowDesc, candCorpus string) []string {
	if !isITCandidate(candCorpus) {
		return nil
	}
	if isNonITRoleTitle(vacTitle) {
		return nil
	}
	lowTitle := strings.ToLower(vacTitle)

	itTitlePatterns := []struct {
		needle string
		label  string
	}{
		{"it-security", "IT Security"},
		{"cybersecurity", "Cybersecurity"},
		{"information security", "Information Security"},
		{"it-systemadministrator", "IT System Administration"},
		{"systemadministrator", "System Administration"},
		{"sysadmin", "System Administration"},
		{"it-administration", "IT Administration"},
		{"it-notfallmanagement", "IT Continuity & Security"},
		{"application engineer", "IT Application Engineering"},
		{"cloud", "Cloud Engineering"},
		{"devops", "DevOps Engineering"},
		{"netzwerk", "Network Engineering"},
		{"network", "Network Engineering"},
		{"softwareentwickler", "Software Engineering"},
		{"software engineer", "Software Engineering"},
		{"developer", "Software Development"},
		{"entwickler", "Software Development"},
		{"it-support", "IT Support"},
		{"helpdesk", "IT Helpdesk"},
		{"service desk", "IT Service Desk"},
		{"system engineer", "Systems Engineering"},
		{"systems engineer", "Systems Engineering"},
		{"platform engineer", "Platform Engineering"},
		{"site reliability", "Site Reliability Engineering"},
		{"infrastructure", "IT Infrastructure"},
		{"infrastruktur", "IT Infrastructure"},
		{"datenbank", "Database Engineering"},
		{"database", "Database Engineering"},
		{"data engineer", "Data Engineering"},
		{"informatik", "Computer Science / IT"},
		{"it-projekt", "IT Project Management"},
		{"it project", "IT Project Management"},
		{"sap", "SAP / Enterprise IT"},
	}

	seen := map[string]bool{}
	var hits []string
	for _, p := range itTitlePatterns {
		if strings.Contains(lowTitle, p.needle) {
			if !seen[p.label] {
				seen[p.label] = true
				hits = append(hits, p.label)
			}
		}
	}
	if len(hits) == 0 && (hasWholeToken(lowTitle, "it") || strings.Contains(lowTitle, "it-")) {
		hits = append(hits, "Information Technology")
	}
	return hits
}
