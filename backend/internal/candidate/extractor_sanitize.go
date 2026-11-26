package candidate

import (
	"regexp"
	"strings"
)

var (
	reOnlyDigitsOrPunct = regexp.MustCompile(`^[\d\s\-–—/.,()&❖▪●•➢✓:;+]+$`)
	reHasLetters        = regexp.MustCompile(`[A-Za-z]{2,}`)
	reParenAcronymOnly  = regexp.MustCompile(`^\([A-Za-z0-9\s\-]{1,22}\)$`)
	reAddressTokens     = regexp.MustCompile(`(?i)\b(street|st\.|road|rd\.|avenue|ave\.|lane|ln\.|box|p\.o\.|baale|house|flat|apt|floor|accra|ghana|germany|london|berlin|munich|postal|zip)\b`)
	reSchoolTokens      = regexp.MustCompile(`(?i)\b(university|college|institute|academy|school|polytechnic|s\.h\.s|shs|high school|faculty|poly|msc|bsc|mba|phd|b\.sc|m\.sc|bachelor|master|diploma|degree|certificate)\b`)
	rePersonNameLine    = regexp.MustCompile(`^[A-Z][A-Za-z'\-]+(?:\s+[A-Z][A-Za-z'\-]+){1,3}$`)
	reLeadBullets       = regexp.MustCompile(`^[\s\-•*▪●❖➢✓·]+`)
)

func stripBulletNoise(s string) string {
	s = strings.TrimSpace(reLeadBullets.ReplaceAllString(strings.TrimSpace(s), ""))
	s = strings.Trim(s, "❖▪●•➢✓|")
	return strings.TrimSpace(s)
}

func looksLikeValidPersonName(name string) bool {
	n := stripBulletNoise(name)
	if len(n) < 4 || len(n) > 65 {
		return false
	}
	if strings.ContainsAny(n, "@0123456789/:;()[]{}&") {
		return false
	}
	if reAddressTokens.MatchString(n) {
		return false
	}
	words := strings.Fields(n)
	if len(words) < 2 || len(words) > 5 {
		return false
	}
	return true
}

func inferBestPersonName(rawText string) string {
	lines := strings.Split(normalizeNewlines(rawText), "\n")
	limit := 25
	if len(lines) < limit {
		limit = len(lines)
	}
	for _, l := range lines[:limit] {
		cand := stripBulletNoise(l)
		if looksLikeValidPersonName(cand) && rePersonNameLine.MatchString(cand) {
			low := strings.ToLower(cand)
			if low != "curriculum vitae" && low != "professional summary" && low != "work experience" && low != "technical skills" && low != "personal details" {
				return cand
			}
		}
	}
	return ""
}

// sanitizeExtractedProfile strips multi-column PDF parsing noise (addresses in full_name,
// 2-char truncated headlines, numeric/conjunction education fragments, bullet-symbol employers,
// and parenthetical acronym-only certifications) so uploaded CVs & LinkedIn exports stay clean.
func sanitizeExtractedProfile(p *ExtractedProfile, rawText string) {
	if p == nil {
		return
	}

	// 1. FullName sanity
	p.FullName = stripBulletNoise(p.FullName)
	if !looksLikeValidPersonName(p.FullName) {
		if better := inferBestPersonName(rawText); better != "" {
			p.FullName = better
		} else {
			p.FullName = ""
		}
	}

	// 2. Headline & CurrentRole sanity (reject truncated 1-5 char fragments like "Av")
	p.Headline = stripBulletNoise(p.Headline)
	if len(p.Headline) < 6 || !reHasLetters.MatchString(p.Headline) || reOnlyDigitsOrPunct.MatchString(p.Headline) {
		p.Headline = ""
	}
	p.CurrentRole = stripBulletNoise(p.CurrentRole)
	if len(p.CurrentRole) < 4 || !reHasLetters.MatchString(p.CurrentRole) || reOnlyDigitsOrPunct.MatchString(p.CurrentRole) {
		p.CurrentRole = p.Headline
	}

	// 3. Telephone sanity
	if p.Telephone != "" {
		tel := strings.TrimSpace(p.Telephone)
		if strings.Count(tel, "(") != strings.Count(tel, ")") {
			tel = strings.ReplaceAll(tel, "(", "")
			tel = strings.ReplaceAll(tel, ")", "")
		}
		if len(regexp.MustCompile(`\d`).FindAllString(tel, -1)) < 9 {
			p.Telephone = ""
		} else {
			p.Telephone = strings.TrimSpace(tel)
		}
	}

	// 4. Education strict filter
	cleanEdu := make([]ExtractedEducation, 0, len(p.Education))
	seenEdu := map[string]bool{}
	for _, ed := range p.Education {
		ed.Institution = stripBulletNoise(ed.Institution)
		ed.Degree = stripBulletNoise(ed.Degree)
		ed.FieldOfStudy = stripBulletNoise(ed.FieldOfStudy)
		ed.StartDate = strings.TrimSpace(ed.StartDate)
		ed.EndDate = strings.TrimSpace(ed.EndDate)

		if len(ed.Institution) < 4 || reOnlyDigitsOrPunct.MatchString(ed.Institution) || !reHasLetters.MatchString(ed.Institution) {
			continue
		}
		lowInst := strings.ToLower(ed.Institution)
		// Drop wrapped conjunction/continuation lines like "& Virtual Assistant", "and Artificial Intelligence (AI)"
		if strings.HasPrefix(ed.Institution, "&") || strings.HasPrefix(lowInst, "and ") || strings.HasPrefix(lowInst, "of ") || strings.HasPrefix(lowInst, "in ") || strings.HasPrefix(lowInst, "for ") {
			continue
		}
		// Require either a school/university/academy token OR an explicit degree/field of study
		if !reSchoolTokens.MatchString(ed.Institution) && ed.Degree == "" && ed.FieldOfStudy == "" {
			continue
		}
		k := normDedupKey(ed.Institution, ed.Degree, ed.FieldOfStudy)
		if k == "" || seenEdu[k] {
			continue
		}
		seenEdu[k] = true
		cleanEdu = append(cleanEdu, ed)
	}
	p.Education = cleanEdu

	// 5. Experience strict filter
	cleanExp := make([]ExtractedExperience, 0, len(p.Experience))
	seenExp := map[string]bool{}
	for _, ex := range p.Experience {
		ex.Employer = stripBulletNoise(ex.Employer)
		ex.JobTitle = stripBulletNoise(ex.JobTitle)
		ex.Location = stripBulletNoise(ex.Location)

		if reOnlyDigitsOrPunct.MatchString(ex.Employer) {
			ex.Employer = ""
		}
		if reOnlyDigitsOrPunct.MatchString(ex.JobTitle) {
			ex.JobTitle = ""
		}
		if len(ex.Employer) < 2 && len(ex.JobTitle) < 4 {
			continue
		}
		// Skip university cohort lines mistakenly parsed as work experience with no real employer
		if ex.Employer == "" && strings.Contains(strings.ToLower(ex.JobTitle), "university of") {
			continue
		}
		var cleanResp []string
		for _, r := range ex.Responsibilities {
			if c := stripBulletNoise(r); len(c) >= 6 {
				cleanResp = append(cleanResp, c)
			}
		}
		ex.Responsibilities = cleanResp
		k := normDedupKey(ex.Employer, ex.JobTitle)
		if k == "" || seenExp[k] {
			continue
		}
		seenExp[k] = true
		cleanExp = append(cleanExp, ex)
	}
	p.Experience = cleanExp

	// 6. Certifications strict filter (drop parenthetical acronym-only fragments like "(ASP)", "(CES)")
	cleanCerts := make([]ExtractedCert, 0, len(p.Certifications))
	seenCerts := map[string]bool{}
	for _, c := range p.Certifications {
		c.Name = stripBulletNoise(c.Name)
		c.Issuer = stripBulletNoise(c.Issuer)
		c.IssueDate = strings.TrimSpace(c.IssueDate)
		if len(c.Name) < 5 || reOnlyDigitsOrPunct.MatchString(c.Name) || reParenAcronymOnly.MatchString(c.Name) {
			continue
		}
		if strings.HasPrefix(c.Name, "(") && strings.HasSuffix(c.Name, ")") {
			continue
		}
		k := normDedupKey(c.Name)
		if k == "" || seenCerts[k] {
			continue
		}
		seenCerts[k] = true
		cleanCerts = append(cleanCerts, c)
	}
	p.Certifications = cleanCerts
}
