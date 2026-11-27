package portals

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/matching"
	"github.com/jobtex-finder/backend/internal/security"
)

// SearchQuery parameterizes a portal vacancy search.
type SearchQuery struct {
	Keywords      []string `json:"keywords"`
	Countries     []string `json:"countries"`
	Cities        []string `json:"cities"`
	Remote        bool     `json:"remote"`
	CustomURL     string   `json:"custom_url"`
	Limit         int      `json:"limit"`
	MaxAgeHours   int      `json:"max_age_hours,omitempty"`
	AllCategories bool     `json:"all_categories,omitempty"`
}

// DiscoveredVacancy represents a normalized vacancy extracted from a live API or browser workflow.
type DiscoveredVacancy struct {
	ExternalID        string   `json:"external_id"`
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
	ApplicationURL    string   `json:"application_url"`
	SourceURL         string   `json:"source_url"`
	SourcePortal      string   `json:"source_portal"`
}

// PortalAdapter defines the standard recruitment portal integration contract (Section 11).
type PortalAdapter interface {
	Key() string
	DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error)
	SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error)
	GetJobDetails(ctx context.Context, jobURL string) (*DiscoveredVacancy, error)
	GetApplicationURL(vac DiscoveredVacancy) string
}

// BrowserDiscoverer lets the CustomURLAdapter delegate JS-heavy websites to the Playwright microservice.
type BrowserDiscoverer interface {
	DiscoverVacancies(ctx context.Context, targetURL string, keywords []string, limit int) ([]DiscoveredVacancy, error)
}

// Service manages the 200+ portal directory, live adapters, custom URL discovery, and vacancy persistence/deduplication.
type Service struct {
	store      *db.Store
	egress     *security.EgressGuard
	httpClient *http.Client
	browser    BrowserDiscoverer
	adapters   map[string]PortalAdapter
}

func NewService(store *db.Store, egress *security.EgressGuard, browser BrowserDiscoverer) *Service {
	hc := egress.NewHTTPClient(20 * time.Second)
	s := &Service{
		store:      store,
		egress:     egress,
		httpClient: hc,
		browser:    browser,
		adapters:   map[string]PortalAdapter{},
	}
	for _, a := range []PortalAdapter{
		&arbeitnowAdapter{http: hc},
		&remotiveAdapter{http: hc},
		&remoteOKAdapter{http: hc},
		&platsbankenAdapter{http: hc},
		&workableAdapter{http: hc},
		&ashbyAdapter{http: hc},
		&usAshbyAdapter{http: hc},
		&ukAshbyAdapter{http: hc},
		&trDirectAdapter{http: hc},
		&nlDirectAdapter{http: hc},
		&grDirectAdapter{http: hc},
		&dkDirectAdapter{http: hc},
		&deDirectAdapter{http: hc},
		newCanadaDirectAdapter(hc),
		newItalyDirectAdapter(hc),
		newLuxembourgDirectAdapter(hc),
		newJordanDirectAdapter(hc),
		&greenhouseAdapter{http: hc},
		&usGreenhouseAdapter{http: hc},
		&ukGreenhouseAdapter{http: hc},
		&leverAdapter{http: hc},
		&smartRecruitersAdapter{http: hc},
		&customURLAdapter{http: hc, egress: egress, browser: browser},
		&mockEmployerAdapter{http: hc},
	} {
		s.adapters[a.Key()] = a
	}
	return s
}

// WrapTransport wraps the shared portal HTTP transport (e.g. with the per-host egress politeness governor).
func (s *Service) WrapTransport(wrap func(http.RoundTripper) http.RoundTripper) {
	if s.httpClient != nil && wrap != nil {
		s.httpClient.Transport = wrap(s.httpClient.Transport)
	}
}

// SearchAcrossAdapter runs a live search on the named adapter and persists deduplicated vacancies to PostgreSQL.
func (s *Service) SearchAcrossAdapter(ctx context.Context, adapterKey string, taskID *string, candidateID string, q SearchQuery) ([]map[string]any, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	normKey := strings.ToLower(strings.TrimSpace(adapterKey))
	ad, ok := s.adapters[normKey]
	if !ok {
		compact := strings.NewReplacer(" ", "", "-", "", "_", "").Replace(normKey)
		ad, ok = s.adapters[compact]
	}
	if !ok && s.store != nil {
		var dbKey, baseURL string
		if err := s.store.Pool.QueryRow(ctx, `SELECT adapter_key, COALESCE(base_url,'') FROM job_portals WHERE LOWER(name)=$1 OR LOWER(adapter_key)=$1 LIMIT 1`, normKey).Scan(&dbKey, &baseURL); err == nil {
			if baseURL != "" && strings.TrimSpace(q.CustomURL) == "" {
				q.CustomURL = baseURL
			}
			if dbKey != "" {
				ad, ok = s.adapters[strings.ToLower(strings.TrimSpace(dbKey))]
			}
		}
	}
	if !ok {
		ad = s.adapters["generic_browser"]
	}
	discovered, err := ad.SearchJobs(ctx, q)
	if err != nil {
		return nil, err
	}
	return s.PersistVacancies(ctx, discovered, taskID, candidateID)
}

// DiscoverFromCustomURL implements Mode A (user-provided website URL such as stellenanzeigen.de or a mock employer site).
func (s *Service) DiscoverFromCustomURL(ctx context.Context, targetURL string, keywords []string, taskID *string, candidateID string, limit int) ([]map[string]any, error) {
	if _, err := s.egress.ValidateURL(ctx, targetURL); err != nil {
		return nil, err
	}
	q := SearchQuery{CustomURL: targetURL, Keywords: keywords, Limit: limit}
	// If pointing at a local mock employer JSON API or test portal, try mock/custom cleanly
	ad := s.adapters["generic_browser"]
	if strings.Contains(targetURL, "/mock-employer") {
		ad = s.adapters["mock_test"]
	}
	vacs, err := ad.SearchJobs(ctx, q)
	if err != nil {
		return nil, err
	}
	return s.PersistVacancies(ctx, vacs, taskID, candidateID)
}

// PersistVacancies deduplicates and stores discovered vacancies, employers, requirements, and Candidate Graph nodes.
func (s *Service) PersistVacancies(ctx context.Context, items []DiscoveredVacancy, taskID *string, candidateID string) ([]map[string]any, error) {
	var saved []map[string]any
	reJunkVacancyTitle := regexp.MustCompile(`(?i)^(tiktok|google|taboola|facebook|meta|sc-static\.net|doubleclick|snapchat|pinterest|reddit|bing|microsoft|cookie|privacy|0 open positions|it jobs|all jobs|view all|jobs in )\s*\d*$`)
	reCategoryTitle := regexp.MustCompile(`(?i)(jobs in deutschland|stellenangebote in deutschland|jobs in denmark|jobs in germany|jobs in netherlands|jobs in greece|jobs in uk|jobs in turkiye|privacypolicy|privacy policy|terms of service)`)
	reJunkPath := regexp.MustCompile(`(?i)/(privacy|privacypolicy|terms|cookie|imprint|impressum|about-us|contact-us|login|signin|signup|register)(/|$|\?)`)
	for _, v := range items {
		titleClean := strings.TrimSpace(v.Title)
		if titleClean == "" || strings.TrimSpace(v.EmployerName) == "" ||
			strings.HasPrefix(strings.ToLower(titleClean), "http://") ||
			strings.HasPrefix(strings.ToLower(titleClean), "https://") ||
			reJunkVacancyTitle.MatchString(titleClean) ||
			reCategoryTitle.MatchString(titleClean) {
			continue
		}
		rawAppURL := strings.TrimSpace(v.ApplicationURL)
		if rawAppURL == "" {
			rawAppURL = strings.TrimSpace(v.SourceURL)
		}
		if strings.HasSuffix(rawAppURL, "#") {
			continue
		}
		if parsedU, pErr := url.Parse(rawAppURL); pErr != nil || !strings.Contains(parsedU.Hostname(), ".") || reJunkPath.MatchString(parsedU.Path) {
			continue
		}
		normDesc := normalizeDesc(v.Description)
		fp := ComputeVacancyFingerprint(v.EmployerName, v.Title, v.Location, v.ExternalID, v.ApplicationURL, normDesc)

		if len(v.RequiredSkills) == 0 {
			v.RequiredSkills, v.PreferredSkills = matching.ExtractRequirementsFromText(v.Title + "\n" + v.Description)
		}
		if v.WorkMode == "" {
			v.WorkMode = inferWorkMode(v.Title + " " + v.Location + " " + v.Description)
		}
		if v.Country == "" {
			v.Country = inferCountry(v.Location + " " + v.Description)
		}
		if v.SalaryCurrency == "" {
			v.SalaryCurrency = "EUR"
		}
		if v.ApplicationURL == "" {
			v.ApplicationURL = v.SourceURL
		}

		// Upsert employer
		var empID string
		normEmp := strings.ToLower(strings.TrimSpace(v.EmployerName))
		_ = s.store.Pool.QueryRow(ctx, `
			INSERT INTO employers (name, normalized_name) VALUES ($1,$2)
			ON CONFLICT (normalized_name) DO UPDATE SET updated_at=NOW()
			RETURNING id
		`, v.EmployerName, normEmp).Scan(&empID)

		// Resolve portal ID if cataloged
		var portalID *string
		var pid string
		if err := s.store.Pool.QueryRow(ctx, `SELECT id FROM job_portals WHERE LOWER(name)=LOWER($1) OR adapter_key=$1 LIMIT 1`, v.SourcePortal).Scan(&pid); err == nil {
			portalID = &pid
		}

		emb := matching.SimpleEmbedding(v.Title + " " + v.EmployerName + " " + normDesc)
		var vacID string
		var isNew bool
		err := s.store.Pool.QueryRow(ctx, `
			INSERT INTO vacancies (
				employer_id, portal_id, task_id, external_id, dedup_fingerprint,
				title, employer_name, location, country, work_mode, employment_type, seniority,
				salary_min, salary_max, salary_currency, description_raw, description_norm,
				required_skills, preferred_skills, languages_required, visa_sponsorship, relocation_support,
				application_url, source_url, embedding
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
			ON CONFLICT (dedup_fingerprint) DO UPDATE SET
				updated_at = NOW(),
				task_id = COALESCE(EXCLUDED.task_id, vacancies.task_id),
				status = CASE WHEN vacancies.status = 'applied' THEN 'applied' ELSE 'discovered' END,
				application_url = COALESCE(NULLIF(EXCLUDED.application_url,''), vacancies.application_url)
			RETURNING id, (xmax = 0) AS inserted
		`, nullIfEmpty(empID), portalID, taskID, v.ExternalID, fp,
			v.Title, v.EmployerName, v.Location, v.Country, v.WorkMode, nonEmptyStr(v.EmploymentType, "full-time"), v.Seniority,
			v.SalaryMin, v.SalaryMax, v.SalaryCurrency, v.Description, normDesc,
			nonNilStrSlice(v.RequiredSkills), nonNilStrSlice(v.PreferredSkills), nonNilStrSlice(v.LanguagesRequired),
			v.VisaSponsorship, v.RelocationSupport, v.ApplicationURL, v.SourceURL, emb,
		).Scan(&vacID, &isNew)
		if err != nil {
			continue
		}

		if isNew {
			for _, sk := range v.RequiredSkills {
				_, _ = s.store.Pool.Exec(ctx, `INSERT INTO vacancy_requirements (vacancy_id, category, requirement, is_mandatory) VALUES ($1,'skill',$2,TRUE)`, vacID, sk)
			}
			for _, sk := range v.PreferredSkills {
				_, _ = s.store.Pool.Exec(ctx, `INSERT INTO vacancy_requirements (vacancy_id, category, requirement, is_mandatory) VALUES ($1,'skill',$2,FALSE)`, vacID, sk)
			}
		}

		// Sync into Candidate & Opportunity Graph
		if candidateID != "" {
			s.linkVacancyInGraph(ctx, candidateID, vacID, v)
		}

		saved = append(saved, map[string]any{
			"id":              vacID,
			"is_new":          isNew,
			"title":           v.Title,
			"employer_name":   v.EmployerName,
			"location":        v.Location,
			"country":         v.Country,
			"work_mode":       v.WorkMode,
			"application_url": v.ApplicationURL,
			"source_portal":   v.SourcePortal,
		})
	}
	return saved, nil
}

func (s *Service) linkVacancyInGraph(ctx context.Context, cid, vacID string, v DiscoveredVacancy) {
	upsert := func(nt, ref, lbl string, props map[string]any) string {
		var id string
		_ = s.store.Pool.QueryRow(ctx, `
			INSERT INTO candidate_graph_nodes (candidate_id, node_type, entity_ref_id, label, properties, updated_at)
			VALUES ($1,$2,$3,$4,$5,NOW())
			ON CONFLICT (candidate_id, node_type, entity_ref_id) DO UPDATE SET label=EXCLUDED.label, updated_at=NOW()
			RETURNING id
		`, cid, nt, ref, lbl, props).Scan(&id)
		return id
	}
	edge := func(src, dst, rel string) {
		if src == "" || dst == "" {
			return
		}
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO candidate_graph_edges (candidate_id, source_node_id, target_node_id, relation)
			VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
		`, cid, src, dst, rel)
	}
	vn := upsert("Vacancy", vacID, v.Title, map[string]any{"employer": v.EmployerName, "country": v.Country, "url": v.ApplicationURL})
	en := upsert("Employer", strings.ToLower(v.EmployerName), v.EmployerName, map[string]any{})
	edge(vn, en, "BELONGS_TO_EMPLOYER")
	if v.SourcePortal != "" {
		pn := upsert("JobPortal", strings.ToLower(v.SourcePortal), v.SourcePortal, map[string]any{})
		edge(vn, pn, "FOUND_ON_PORTAL")
	}
	for _, sk := range v.RequiredSkills {
		sn := upsert("Skill", strings.ToLower(sk), sk, map[string]any{})
		edge(vn, sn, "REQUIRES_SKILL")
	}
}

// ComputeVacancyFingerprint builds a deterministic multi-factor deduplication fingerprint (Section 18).
func ComputeVacancyFingerprint(employer, title, location, externalID, appURL, normDesc string) string {
	key := strings.ToLower(strings.TrimSpace(employer)) + "|" +
		strings.ToLower(strings.TrimSpace(title)) + "|" +
		strings.ToLower(strings.TrimSpace(location))
	if externalID != "" {
		key += "|ext:" + strings.ToLower(strings.TrimSpace(externalID))
	} else if appURL != "" {
		if u, err := url.Parse(appURL); err == nil {
			key += "|url:" + strings.ToLower(u.Host+u.Path)
		}
	} else if len(normDesc) > 40 {
		key += "|desc:" + normDesc[:minInt(len(normDesc), 120)]
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// ============================================================================
// LIVE PUBLIC RECRUITMENT API ADAPTERS
// ============================================================================

type arbeitnowAdapter struct{ http *http.Client }

func (a *arbeitnowAdapter) Key() string                                  { return "arbeitnow" }
func (a *arbeitnowAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *arbeitnowAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs for Arbeitnow listings (%s)", u)
}
func (a *arbeitnowAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *arbeitnowAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	maxPages := 2
	if q.Limit <= 0 || q.Limit > 20 {
		maxPages = 5
	}
	seenSlugs := map[string]bool{}
	var out []DiscoveredVacancy
	for page := 1; page <= maxPages; page++ {
		apiURL := fmt.Sprintf("https://www.arbeitnow.com/api/job-board-api?page=%d", page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		if err != nil {
			return out, err
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			if len(out) > 0 {
				return out, nil
			}
			return nil, fmt.Errorf("arbeitnow returned HTTP %d", resp.StatusCode)
		}
		var payload struct {
			Data []struct {
				Slug        string   `json:"slug"`
				CompanyName string   `json:"company_name"`
				Title       string   `json:"title"`
				Description string   `json:"description"`
				Remote      bool     `json:"remote"`
				URL         string   `json:"url"`
				Tags        []string `json:"tags"`
				Location    string   `json:"location"`
				CreatedAt   int64    `json:"created_at"`
			} `json:"data"`
		}
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		if decErr != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, decErr
		}
		if len(payload.Data) == 0 {
			break
		}
		for _, j := range payload.Data {
			if seenSlugs[j.Slug] {
				continue
			}
			seenSlugs[j.Slug] = true
			desc := stripHTML(j.Description)
			if !matchesFilters(j.Title+" "+desc+" "+strings.Join(j.Tags, " "), j.Location, q) {
				continue
			}
			wm := "onsite"
			if j.Remote {
				wm = "remote"
			}
			visa := strings.Contains(strings.ToLower(desc), "visa")
			out = append(out, DiscoveredVacancy{
				ExternalID:      j.Slug,
				Title:           j.Title,
				EmployerName:    j.CompanyName,
				Location:        j.Location,
				Country:         inferCountry(j.Location),
				WorkMode:        wm,
				Description:     desc,
				VisaSponsorship: &visa,
				ApplicationURL:  j.URL,
				SourceURL:       j.URL,
				SourcePortal:    "Arbeitnow",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				return out, nil
			}
		}
	}
	return out, nil
}

type remotiveAdapter struct{ http *http.Client }

func (a *remotiveAdapter) Key() string                                  { return "remotive" }
func (a *remotiveAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *remotiveAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("remotive single fetch via SearchJobs")
}
func (a *remotiveAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *remotiveAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	terms := []string{"IT support", "data entry", "system administrator", "software"}
	if len(q.Keywords) > 0 {
		terms = q.Keywords
		if len(terms) > 4 {
			terms = terms[:4]
		}
	}
	seen := map[int]bool{}
	var out []DiscoveredVacancy
	perTerm := maxInt(q.Limit/maxInt(len(terms), 1), 15)
	for _, searchTerm := range terms {
		endpoint := fmt.Sprintf("https://remotive.com/api/remote-jobs?search=%s&limit=%d", url.QueryEscape(searchTerm), perTerm)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				URL         string `json:"url"`
				Title       string `json:"title"`
				CompanyName string `json:"company_name"`
				JobType     string `json:"job_type"`
				Location    string `json:"candidate_required_location"`
				Description string `json:"description"`
			} `json:"jobs"`
		}
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		if decErr != nil {
			continue
		}
		for _, j := range payload.Jobs {
			if seen[j.ID] {
				continue
			}
			seen[j.ID] = true
			out = append(out, DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("%d", j.ID),
				Title:          j.Title,
				EmployerName:   j.CompanyName,
				Location:       j.Location,
				Country:        inferCountry(j.Location),
				WorkMode:       "remote",
				EmploymentType: nonEmptyStr(j.JobType, "full-time"),
				Description:    stripHTML(j.Description),
				ApplicationURL: j.URL,
				SourceURL:      j.URL,
				SourcePortal:   "Remotive",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				return out, nil
			}
		}
	}
	return out, nil
}

// platsbankenAdapter queries Sweden's official open Platsbanken JobSearch API (Arbetsförmedlingen / JobTech Dev).
// Returns real Swedish IT, Support, Helpdesk, and Data Entry vacancies with direct employer application URLs.
type platsbankenAdapter struct{ http *http.Client }

func (a *platsbankenAdapter) Key() string                                  { return "platsbanken" }
func (a *platsbankenAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *platsbankenAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *platsbankenAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *platsbankenAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	queries := []string{"IT support", "helpdesk", "data entry", "system administrator", "IT technician"}
	if len(q.Keywords) > 0 {
		queries = nil
		for _, kw := range q.Keywords {
			if strings.TrimSpace(kw) != "" {
				queries = append(queries, kw)
			}
			if len(queries) >= 5 {
				break
			}
		}
	}
	seen := map[string]bool{}
	var out []DiscoveredVacancy
	perQuery := 20
	if q.Limit > 0 && q.Limit < perQuery {
		perQuery = q.Limit
	}
	for _, term := range queries {
		endpoint := fmt.Sprintf("https://jobsearch.api.jobtechdev.se/search?q=%s&limit=%d", url.QueryEscape(term), perQuery)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Hits []struct {
				ID          string `json:"id"`
				Headline    string `json:"headline"`
				WebpageURL  string `json:"webpage_url"`
				Description struct {
					Text string `json:"text"`
				} `json:"description"`
				Employer struct {
					Name string `json:"name"`
				} `json:"employer"`
				WorkplaceAddress struct {
					Municipality string `json:"municipality"`
					Region       string `json:"region"`
					Country      string `json:"country"`
				} `json:"workplace_address"`
				ApplicationDetails struct {
					URL string `json:"url"`
				} `json:"application_details"`
			} `json:"hits"`
		}
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		if decErr != nil {
			continue
		}
		for _, h := range payload.Hits {
			if seen[h.ID] || strings.TrimSpace(h.Headline) == "" {
				continue
			}
			seen[h.ID] = true
			appURL := strings.TrimSpace(h.ApplicationDetails.URL)
			if appURL == "" || !strings.HasPrefix(appURL, "http") {
				appURL = h.WebpageURL
			}
			if appURL == "" {
				continue
			}
			loc := strings.TrimSpace(h.WorkplaceAddress.Municipality)
			if loc == "" {
				loc = strings.TrimSpace(h.WorkplaceAddress.Region)
			}
			if loc == "" {
				loc = "Sweden"
			} else {
				loc += ", Sweden"
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     "se_pb_" + h.ID,
				Title:          h.Headline,
				EmployerName:   nonEmptyStr(h.Employer.Name, "Swedish Employer"),
				Location:       loc,
				Country:        "Sweden",
				WorkMode:       inferWorkMode(h.Headline + " " + h.Description.Text),
				EmploymentType: "full-time",
				Description:    h.Description.Text,
				ApplicationURL: appURL,
				SourceURL:      h.WebpageURL,
				SourcePortal:   "Platsbanken Sweden IT",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				return out, nil
			}
		}
	}
	return out, nil
}

type remoteOKAdapter struct{ http *http.Client }

func (a *remoteOKAdapter) Key() string                                  { return "remoteok" }
func (a *remoteOKAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *remoteOKAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs")
}
func (a *remoteOKAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *remoteOKAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://remoteok.com/api", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("remoteok HTTP %d", resp.StatusCode)
	}
	var items []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}
	var out []DiscoveredVacancy
	for _, item := range items {
		title, _ := item["position"].(string)
		company, _ := item["company"].(string)
		if title == "" || company == "" {
			continue
		}
		if q.MaxAgeHours > 0 {
			var posted time.Time
			if ep, ok := item["epoch"].(float64); ok && ep > 0 {
				posted = time.Unix(int64(ep), 0).UTC()
			} else if ds, ok := item["date"].(string); ok && ds != "" {
				if t, err := time.Parse(time.RFC3339, ds); err == nil {
					posted = t.UTC()
				}
			}
			if !isWithinMaxAge(posted, q.MaxAgeHours) {
				continue
			}
		}
		descRaw, _ := item["description"].(string)
		desc := stripHTML(descRaw)
		loc, _ := item["location"].(string)
		if !matchesFilters(title+" "+desc, loc, q) {
			continue
		}
		applyURL, _ := item["apply_url"].(string)
		srcURL, _ := item["url"].(string)
		if applyURL == "" {
			applyURL = srcURL
		}
		idStr := fmt.Sprintf("%v", item["id"])
		out = append(out, DiscoveredVacancy{
			ExternalID:     idStr,
			Title:          title,
			EmployerName:   company,
			Location:       nonEmptyStr(loc, "Remote"),
			Country:        inferCountry(loc),
			WorkMode:       "remote",
			Description:    desc,
			ApplicationURL: applyURL,
			SourceURL:      srcURL,
			SourcePortal:   "Remote OK",
		})
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out, nil
}

// workableAdapter queries live Workable ATS public boards (especially strong in Greece & Europe) with direct 1-page /apply/ URLs.
type workableAdapter struct{ http *http.Client }

func (a *workableAdapter) Key() string                                  { return "workable" }
func (a *workableAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *workableAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *workableAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *workableAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name, defCountry string }{
		{"agileactors", "Agile Actors", "Greece"},
		{"epignosis", "Epignosis", "Greece"},
		{"skroutz", "Skroutz", "Greece"},
		{"novibet", "Novibet", "Greece"},
		{"blueground", "Blueground", "Greece"},
		{"hellasdirect", "Hellas Direct", "Greece"},
		{"eurobank", "Eurobank", "Greece"},
	}
	var out []DiscoveredVacancy
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		endpoint := fmt.Sprintf("https://apply.workable.com/api/v3/accounts/%s/jobs", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(`{"query":"","location":[],"department":[],"worktype":[],"remote":[]}`))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Results []struct {
				ID         string   `json:"id"`
				Shortcode  string   `json:"shortcode"`
				Title      string   `json:"title"`
				Remote     bool     `json:"remote"`
				Department []string `json:"department"`
				Type       string   `json:"type"`
				Location   struct {
					Country string `json:"country"`
					City    string `json:"city"`
				} `json:"location"`
			} `json:"results"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Results {
			if strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Shortcode) == "" {
				continue
			}
			country := nonEmptyStr(j.Location.Country, b.defCountry)
			loc := strings.TrimSpace(strings.Trim(j.Location.City+", "+country, ", "))
			dept := strings.Join(j.Department, ", ")
			if !matchesFilters(j.Title+" "+dept+" "+b.name, loc, q) {
				continue
			}
			wm := "onsite"
			if j.Remote {
				wm = "remote"
			}
			applyURL := fmt.Sprintf("https://apply.workable.com/%s/j/%s/apply/", b.slug, j.Shortcode)
			srcURL := fmt.Sprintf("https://apply.workable.com/%s/j/%s/", b.slug, j.Shortcode)
			out = append(out, DiscoveredVacancy{
				ExternalID:     "wk_" + b.slug + "_" + j.Shortcode,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        country,
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.Type, "full-time"),
				Description:    fmt.Sprintf("%s at %s (%s). Department: %s.", j.Title, b.name, loc, nonEmptyStr(dept, "Technology")),
				ApplicationURL: applyURL,
				SourceURL:      srcURL,
				SourcePortal:   "Workable Career Pages",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
		}
	}
	return out, nil
}

// ashbyAdapter queries live Ashby ATS public job boards (strong across Denmark & Europe) with direct /application URLs.
type ashbyAdapter struct{ http *http.Client }

func (a *ashbyAdapter) Key() string                                  { return "ashby" }
func (a *ashbyAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *ashbyAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *ashbyAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *ashbyAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name, defCountry string }{
		{"mollie", "Mollie", "Netherlands"},
		{"miro", "Miro", "Netherlands"},
		{"kindred", "Kindred Group", "Malta"},
		{"deepjudge", "DeepJudge", "Switzerland"},
		{"snyk", "Snyk", "Switzerland"},
		{"deepl", "DeepL", "Germany"},
		{"parloa", "Parloa", "Germany"},
		{"langdock", "Langdock", "Germany"},
		{"pleo", "Pleo", "Denmark"},
		{"lunar", "Lunar", "Denmark"},
		{"corti", "Corti", "Denmark"},
		{"apify", "Apify", "Czech Republic"},
		{"qonto", "Qonto", "France"},
		{"alan", "Alan", "France"},
		{"backmarket", "Back Market", "France"},
		{"crisp", "Crisp", "France"},
		{"pennylane", "Pennylane", "France"},
		{"clerk", "Clerk", "Europe"},
	}
	var out []DiscoveredVacancy
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		endpoint := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				Team             string `json:"team"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			if strings.TrimSpace(j.Title) == "" {
				continue
			}
			loc := nonEmptyStr(j.Location, b.defCountry)
			country := inferCountry(loc)
			if country == "Global" {
				country = b.defCountry
			}
			desc := nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name+" ("+loc+") "+j.Department+" "+j.Team)
			if !matchesFilters(j.Title+" "+j.Department+" "+j.Team+" "+desc, loc+" "+country, q) {
				continue
			}
			wm := "onsite"
			if j.IsRemote {
				wm = "remote"
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     "ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        country,
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    desc,
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Ashby Hosted Career Pages",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
		}
	}
	return out, nil
}

// usAshbyAdapter queries 22 verified live US zero-OTP Ashby ATS direct career boards (3,100+ live US tech jobs!).
type usAshbyAdapter struct{ http *http.Client }

func (a *usAshbyAdapter) Key() string                                  { return "us_ashby" }
func (a *usAshbyAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *usAshbyAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *usAshbyAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *usAshbyAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{
		{"vanta", "Vanta"},
		{"supabase", "Supabase"},
		{"linear", "Linear"},
		{"ramp", "Ramp"},
		{"notion", "Notion"},
		{"perplexity", "Perplexity"},
		{"cursor", "Cursor"},
		{"replit", "Replit"},
		{"posthog", "PostHog"},
		{"render", "Render"},
		{"modal", "Modal"},
		{"langchain", "LangChain"},
		{"benchling", "Benchling"},
		{"pinecone", "Pinecone"},
		{"zapier", "Zapier"},
		{"neon", "Neon"},
		{"elevenlabs", "ElevenLabs"},
		{"cohere", "Cohere"},
		{"plaid", "Plaid"},
		{"snowflake", "Snowflake"},
		{"harvey", "Harvey AI"},
		{"openai", "OpenAI"},
	}
	var out []DiscoveredVacancy
	perBoardCap := 12
	if q.Limit > 0 && q.Limit > 60 {
		perBoardCap = 18
	}
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		endpoint := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				Team             string `json:"team"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		boardCount := 0
		for _, j := range payload.Jobs {
			if strings.TrimSpace(j.Title) == "" {
				continue
			}
			loc := nonEmptyStr(j.Location, "United States")
			country := inferCountry(loc)
			if country == "Global" {
				country = "United States"
			}
			desc := nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name+" ("+loc+") "+j.Department+" "+j.Team)
			if !matchesFilters(j.Title+" "+j.Department+" "+j.Team+" "+desc, loc+" "+country, q) {
				continue
			}
			wm := "onsite"
			if j.IsRemote || strings.Contains(strings.ToLower(loc), "remote") {
				wm = "remote"
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     "us_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        country,
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    desc,
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "US Ashby Tech Careers",
			})
			boardCount++
			if boardCount >= perBoardCap || (q.Limit > 0 && len(out) >= q.Limit) {
				break
			}
		}
	}
	return out, nil
}

// usGreenhouseAdapter queries 25 verified live major American tech Greenhouse boards (9,000+ live US roles!).
type usGreenhouseAdapter struct{ http *http.Client }

func (a *usGreenhouseAdapter) Key() string                                  { return "us_greenhouse" }
func (a *usGreenhouseAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *usGreenhouseAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *usGreenhouseAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *usGreenhouseAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{
		{"stripe", "Stripe"},
		{"coinbase", "Coinbase"},
		{"robinhood", "Robinhood"},
		{"instacart", "Instacart"},
		{"lyft", "Lyft"},
		{"pinterest", "Pinterest"},
		{"reddit", "Reddit"},
		{"discord", "Discord"},
		{"twitch", "Twitch"},
		{"roblox", "Roblox"},
		{"figma", "Figma"},
		{"dropbox", "Dropbox"},
		{"okta", "Okta"},
		{"twilio", "Twilio"},
		{"mongodb", "MongoDB"},
		{"databricks", "Databricks"},
		{"scaleai", "Scale AI"},
		{"anthropic", "Anthropic"},
		{"rubrik", "Rubrik"},
		{"samsara", "Samsara"},
		{"verkada", "Verkada"},
		{"chime", "Chime"},
		{"brex", "Brex"},
		{"toast", "Toast"},
		{"vercel", "Vercel"},
	}
	var out []DiscoveredVacancy
	perBoardCap := 10
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct {
					Name string `json:"name"`
				} `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		boardCount := 0
		for _, j := range payload.Jobs {
			desc := stripHTML(j.Content)
			loc := nonEmptyStr(j.Location.Name, "United States")
			country := inferCountry(loc)
			if country == "Global" {
				country = "United States"
			}
			if !matchesFilters(j.Title+" "+desc, loc+" "+country, q) {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("us_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        country,
				WorkMode:       inferWorkMode(loc + " " + desc),
				Description:    desc,
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "US Greenhouse Tech Careers",
			})
			boardCount++
			if boardCount >= perBoardCap || (q.Limit > 0 && len(out) >= q.Limit) {
				break
			}
		}
	}
	return out, nil
}

// ukAshbyAdapter queries 24 verified live UK Ashby ATS direct career boards (750+ live UK tech roles!).
type ukAshbyAdapter struct{ http *http.Client }

func (a *ukAshbyAdapter) Key() string                                               { return "uk_ashby" }
func (a *ukAshbyAdapter) GetApplicationURL(v DiscoveredVacancy) string              { return v.ApplicationURL }
func (a *ukAshbyAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) { return nil, nil }
func (a *ukAshbyAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *ukAshbyAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{
		{"deliveroo", "Deliveroo"},
		{"oaknorth", "OakNorth"},
		{"synthesia", "Synthesia"},
		{"wayve", "Wayve"},
		{"elevenlabs", "ElevenLabs"},
		{"multiverse", "Multiverse"},
		{"marshmallow", "Marshmallow"},
		{"zilch", "Zilch"},
		{"incident", "incident.io"},
		{"attio", "Attio"},
		{"plain", "Plain"},
		{"snyk", "Snyk"},
		{"beamery", "Beamery"},
		{"paddle", "Paddle"},
		{"fundingcircle", "Funding Circle"},
		{"quantexa", "Quantexa"},
		{"faculty", "Faculty AI"},
		{"improbable", "Improbable"},
		{"carwow", "Carwow"},
		{"trainline", "Trainline"},
		{"causaly", "Causaly"},
		{"granola", "Granola"},
		{"resend", "Resend"},
		{"posthog", "PostHog"},
	}
	var out []DiscoveredVacancy
	perBoardCap := 12
	if q.Limit > 0 && q.Limit > 60 {
		perBoardCap = 18
	}
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		endpoint := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				Team             string `json:"team"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		boardCount := 0
		for _, j := range payload.Jobs {
			if strings.TrimSpace(j.Title) == "" {
				continue
			}
			loc := nonEmptyStr(j.Location, "London, United Kingdom")
			country := inferCountry(loc)
			if country == "Global" {
				country = "United Kingdom"
			}
			if country != "United Kingdom" && !j.IsRemote && !strings.Contains(strings.ToLower(loc), "remote") && !strings.Contains(strings.ToLower(loc), "emea") && !strings.Contains(strings.ToLower(loc), "europe") {
				continue
			}
			desc := nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name+" ("+loc+") "+j.Department+" "+j.Team)
			if !matchesFilters(j.Title+" "+j.Department+" "+j.Team+" "+desc, loc+" "+country, q) {
				continue
			}
			wm := "onsite"
			if j.IsRemote || strings.Contains(strings.ToLower(loc), "remote") {
				wm = "remote"
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     "uk_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        "United Kingdom",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    desc,
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "UK Ashby Tech Careers",
			})
			boardCount++
			if boardCount >= perBoardCap || (q.Limit > 0 && len(out) >= q.Limit) {
				break
			}
		}
	}
	return out, nil
}

// ukGreenhouseAdapter queries 9 verified live UK Greenhouse tech boards (540+ live UK roles!).
type ukGreenhouseAdapter struct{ http *http.Client }

func (a *ukGreenhouseAdapter) Key() string                                               { return "uk_greenhouse" }
func (a *ukGreenhouseAdapter) GetApplicationURL(v DiscoveredVacancy) string              { return v.ApplicationURL }
func (a *ukGreenhouseAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) { return nil, nil }
func (a *ukGreenhouseAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *ukGreenhouseAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{
		{"monzo", "Monzo"},
		{"deliveroo", "Deliveroo"},
		{"gocardless", "GoCardless"},
		{"tide", "Tide"},
		{"sumup", "SumUp"},
		{"form3", "Form3"},
		{"cloudflare", "Cloudflare"},
		{"datadog", "Datadog"},
		{"stripe", "Stripe"},
	}
	var out []DiscoveredVacancy
	perBoardCap := 15
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct {
					Name string `json:"name"`
				} `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		boardCount := 0
		for _, j := range payload.Jobs {
			loc := nonEmptyStr(j.Location.Name, "London, United Kingdom")
			country := inferCountry(loc)
			if country != "United Kingdom" && !strings.Contains(strings.ToLower(loc), "remote") {
				continue
			}
			desc := stripHTML(j.Content)
			if !matchesFilters(j.Title+" "+desc, loc+" United Kingdom", q) {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("uk_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       loc,
				Country:        "United Kingdom",
				WorkMode:       inferWorkMode(loc + " " + desc),
				Description:    desc,
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "UK Greenhouse Tech Careers",
			})
			boardCount++
			if boardCount >= perBoardCap || (q.Limit > 0 && len(out) >= q.Limit) {
				break
			}
		}
	}
	return out, nil
}

// trDirectAdapter discovers fresh (<= MaxAgeHours, e.g. 72h) ALL-category open jobs in Türkiye (Istanbul, Ankara, Izmir, Bursa, Kocaeli, Remote TR/EMEA)
// across SmartRecruiters Türkiye, Greenhouse Türkiye/EMEA, Ashby Türkiye/EMEA, and Remotive <=72h feeds!
type trDirectAdapter struct{ http *http.Client }

func (a *trDirectAdapter) Key() string                                               { return "tr_direct" }
func (a *trDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string              { return v.ApplicationURL }
func (a *trDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) { return nil, nil }
func (a *trDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *trDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	maxHours := q.MaxAgeHours
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	push := func(v DiscoveredVacancy) {
		k := strings.ToLower(strings.TrimSpace(v.ApplicationURL))
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, v)
	}

	// 1. SmartRecruiters Türkiye (country=tr) — ALL job categories, strictly filtered by releasedDate <= maxHours!
	srCompanies := []string{"BoschGroup", "AveryDennison", "Eurofins", "Visa", "PublicisGroupe", "Sodexo", "IKEA", "Experian", "WesternDigital", "ServiceNow"}
	for _, comp := range srCompanies {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://api.smartrecruiters.com/v1/companies/%s/postings?country=tr&limit=40", comp)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Content []struct {
				ID           string `json:"id"`
				Name         string `json:"name"`
				ReleasedDate string `json:"releasedDate"`
				Company      struct{ Name string `json:"name"` } `json:"company"`
				Department   struct{ Label string `json:"label"` } `json:"department"`
				Location     struct {
					City    string `json:"city"`
					Country string `json:"country"`
					Remote  bool   `json:"remote"`
				} `json:"location"`
			} `json:"content"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, p := range payload.Content {
			posted, err := time.Parse(time.RFC3339, p.ReleasedDate)
			if err != nil {
				continue
			}
			if !isWithinMaxAge(posted, maxHours) {
				continue
			}
			loc := strings.TrimSpace(strings.Trim(p.Location.City+", Turkiye", ", "))
			wm := "onsite"
			if p.Location.Remote {
				wm = "remote"
			}
			applyURL := fmt.Sprintf("https://jobs.smartrecruiters.com/%s/%s", comp, p.ID)
			push(DiscoveredVacancy{
				ExternalID:     "tr_sr_" + comp + "_" + p.ID,
				Title:          p.Name,
				EmployerName:   nonEmptyStr(p.Company.Name, comp),
				Location:       loc,
				Country:        "Turkiye",
				WorkMode:       wm,
				EmploymentType: "full-time",
				Description:    fmt.Sprintf("%s at %s (%s). Department: %s. Posted: %s.", p.Name, nonEmptyStr(p.Company.Name, comp), loc, nonEmptyStr(p.Department.Label, "General"), posted.Format("2006-01-02")),
				ApplicationURL: applyURL,
				SourceURL:      applyURL,
				SourcePortal:   "Turkiye Direct ATS (<=72h)",
			})
		}
	}

	// 2. Live Remotive API — ALL categories open to Turkiye / EMEA / Europe / Worldwide posted <= maxHours!
	if q.Limit == 0 || len(out) < q.Limit {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://remotive.com/api/remote-jobs?limit=150", nil)
		if err == nil {
			req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
			if resp, err := a.http.Do(req); err == nil && resp.StatusCode == http.StatusOK {
				var payload struct {
					Jobs []struct {
						ID                int    `json:"id"`
						URL               string `json:"url"`
						Title             string `json:"title"`
						CompanyName       string `json:"company_name"`
						Category          string `json:"category"`
						JobType           string `json:"job_type"`
						PublicationDate   string `json:"publication_date"`
						CandidateRequired string `json:"candidate_required_location"`
						Description       string `json:"description"`
					} `json:"jobs"`
				}
				_ = json.NewDecoder(resp.Body).Decode(&payload)
				resp.Body.Close()
				for _, j := range payload.Jobs {
					if q.Limit > 0 && len(out) >= q.Limit {
						break
					}
					posted, err := parseFlexTime(j.PublicationDate)
					if err != nil || !isWithinMaxAge(posted, maxHours) {
						continue
					}
					locLow := strings.ToLower(j.CandidateRequired)
					if locLow != "" && !strings.Contains(locLow, "worldwide") && !strings.Contains(locLow, "anywhere") && !strings.Contains(locLow, "emea") && !strings.Contains(locLow, "europe") && !strings.Contains(locLow, "turkey") && !strings.Contains(locLow, "türkiye") && !strings.Contains(locLow, "turkiye") {
						continue
					}
					push(DiscoveredVacancy{
						ExternalID:     fmt.Sprintf("tr_remotive_%d", j.ID),
						Title:          j.Title,
						EmployerName:   j.CompanyName,
						Location:       nonEmptyStr(j.CandidateRequired, "Remote (Turkiye / Worldwide)"),
						Country:        "Turkiye",
						WorkMode:       "remote",
						EmploymentType: nonEmptyStr(j.JobType, "full-time"),
						Description:    stripHTML(j.Description),
						ApplicationURL: j.URL,
						SourceURL:      j.URL,
						SourcePortal:   "Remotive <=72h (Turkiye Eligible)",
					})
				}
			} else if resp != nil {
				resp.Body.Close()
			}
		}
	}

	// 3. Live Ashby EMEA/Turkiye/Remote boards (zero-OTP!) — ALL job categories posted <= maxHours!
	ashbyTR := []struct{ slug, name string }{
		{"deel", "Deel"}, {"remote", "Remote"}, {"supabase", "Supabase"}, {"posthog", "PostHog"},
		{"linear", "Linear"}, {"elevenlabs", "ElevenLabs"}, {"synthesia", "Synthesia"}, {"vanta", "Vanta"},
		{"snyk", "Snyk"}, {"pleo", "Pleo"}, {"mollie", "Mollie"}, {"qonto", "Qonto"},
		{"paddle", "Paddle"}, {"multiverse", "Multiverse"}, {"attio", "Attio"}, {"incident", "incident.io"},
		{"wayve", "Wayve"}, {"oaknorth", "OakNorth"}, {"quantexa", "Quantexa"}, {"trainline", "Trainline"},
	}
	for _, b := range ashbyTR {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		endpoint := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				Team             string `json:"team"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				PublishedAt      string `json:"publishedAt"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
			posted, err := parseFlexTime(j.PublishedAt)
			if err != nil || !isWithinMaxAge(posted, maxHours) {
				continue
			}
			locLow := strings.ToLower(j.Location + " " + j.Title)
			isEligible := strings.Contains(locLow, "turkey") || strings.Contains(locLow, "türkiye") || strings.Contains(locLow, "turkiye") || strings.Contains(locLow, "istanbul") || strings.Contains(locLow, "ankara") || strings.Contains(locLow, "izmir") ||
				(j.IsRemote && (strings.Contains(locLow, "emea") || strings.Contains(locLow, "europe") || strings.Contains(locLow, "global") || strings.Contains(locLow, "worldwide") || strings.Contains(locLow, "remote") && !strings.Contains(locLow, "u.s.") && !strings.Contains(locLow, "us only") && !strings.Contains(locLow, "united states")))
			if !isEligible {
				continue
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			wm := "onsite"
			if j.IsRemote || strings.Contains(locLow, "remote") {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "tr_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, "Istanbul / Remote EMEA (Turkiye)"),
				Country:        "Turkiye",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name+" ("+j.Location+")"),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Turkiye & EMEA Ashby (<=72h)",
			})
		}
	}

	// 4. Live Greenhouse Türkiye / EMEA Remote boards — ALL categories updated <= maxHours!
	ghTR := []struct{ slug, name string }{
		{"cloudflare", "Cloudflare"}, {"gitlab", "GitLab"}, {"datadog", "Datadog"}, {"snyk", "Snyk"},
		{"elastic", "Elastic"}, {"adyen", "Adyen"}, {"stripe", "Stripe"}, {"sumup", "SumUp"},
	}
	for _, b := range ghTR {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				UpdatedAt   string `json:"updated_at"`
				Content     string `json:"content"`
				Location    struct{ Name string `json:"name"` } `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
			posted, err := parseFlexTime(j.UpdatedAt)
			if err != nil || !isWithinMaxAge(posted, maxHours) {
				continue
			}
			locLow := strings.ToLower(j.Location.Name + " " + j.Title)
			if !strings.Contains(locLow, "turkey") && !strings.Contains(locLow, "türkiye") && !strings.Contains(locLow, "turkiye") && !strings.Contains(locLow, "istanbul") && !strings.Contains(locLow, "ankara") && !strings.Contains(locLow, "izmir") && !(strings.Contains(locLow, "remote") && (strings.Contains(locLow, "emea") || strings.Contains(locLow, "europe"))) {
				continue
			}
			push(DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("tr_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location.Name, "Turkiye / Remote EMEA"),
				Country:        "Turkiye",
				WorkMode:       inferWorkMode(j.Location.Name),
				EmploymentType: "full-time",
				Description:    stripHTML(j.Content),
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "Turkiye & EMEA Greenhouse (<=72h)",
			})
		}
	}
	return out, nil
}

// nlDirectAdapter queries live Netherlands Workable, Ashby, Greenhouse & Arbeitnow NL direct ATS boards (all categories incl. warehouse/logistics & tech!).
type nlDirectAdapter struct{ http *http.Client }

func (a *nlDirectAdapter) Key() string                                  { return "nl_direct" }
func (a *nlDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *nlDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *nlDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *nlDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	push := func(v DiscoveredVacancy) {
		if q.Limit > 0 && len(out) >= q.Limit {
			return
		}
		if v.ApplicationURL == "" || seen[v.ApplicationURL] {
			return
		}
		seen[v.ApplicationURL] = true
		out = append(out, v)
	}

	// 1. Live Dutch Ashby boards (ZERO-OTP direct /application URLs!)
	ashbyNL := []struct{ slug, name string }{
		{"miro", "Miro"}, {"framer", "Framer"}, {"bunq", "bunq"}, {"backbase", "Backbase"},
		{"sendcloud", "Sendcloud"}, {"channable", "Channable"}, {"datasnipper", "DataSnipper"},
		{"mollie", "Mollie"}, {"messagebird", "Bird"}, {"we-transfer", "WeTransfer"},
		{"deel", "Deel"}, {"remote", "Remote"}, {"supabase", "Supabase"}, {"posthog", "PostHog"},
	}
	for _, b := range ashbyNL {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location + " " + j.Title)
			isNL := strings.Contains(locLow, "netherlands") || strings.Contains(locLow, "amsterdam") || strings.Contains(locLow, "rotterdam") || strings.Contains(locLow, "utrecht") || strings.Contains(locLow, "eindhoven") || strings.Contains(locLow, "groningen") || strings.Contains(locLow, "the hague") || strings.Contains(locLow, "holland") || strings.Contains(locLow, " nl") ||
				(j.IsRemote && (strings.Contains(locLow, "europe") || strings.Contains(locLow, "emea") || strings.Contains(locLow, "eu")))
			if !isNL {
				continue
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			wm := "onsite"
			if j.IsRemote {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "nl_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, "Amsterdam, Netherlands"),
				Country:        "Netherlands",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Netherlands Direct Ashby ATS",
			})
		}
	}

	// 2. Live Dutch Workable boards (fulfillment, warehouse, logistics, operations & tech!)
	workableNL := []struct{ slug, name string }{
		{"picnic", "Picnic"}, {"swapfiets", "Swapfiets"}, {"studocu", "StuDocu"},
		{"tiqets", "Tiqets"}, {"sendcloud", "Sendcloud"}, {"homerr", "Homerr"},
		{"felyx", "felyx"}, {"bunq", "bunq"}, {"orderchamp", "Orderchamp"}, {"temper", "Temper"},
	}
	for _, b := range workableNL {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://apply.workable.com/api/v3/accounts/%s/jobs", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(`{"query":"","location":[],"department":[],"worktype":[],"remote":[]}`))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Results []struct {
				Shortcode  string   `json:"shortcode"`
				Title      string   `json:"title"`
				Remote     bool     `json:"remote"`
				Department []string `json:"department"`
				Type       string   `json:"type"`
				Location   struct {
					Country string `json:"country"`
					City    string `json:"city"`
				} `json:"location"`
			} `json:"results"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Results {
			if strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Shortcode) == "" {
				continue
			}
			cLow := strings.ToLower(j.Location.Country + " " + j.Location.City)
			if cLow != "" && !strings.Contains(cLow, "netherlands") && !strings.Contains(cLow, "amsterdam") && !strings.Contains(cLow, "rotterdam") && !strings.Contains(cLow, "utrecht") && !strings.Contains(cLow, "eindhoven") && !j.Remote {
				continue
			}
			wm := "onsite"
			if j.Remote {
				wm = "remote"
			}
			applyURL := fmt.Sprintf("https://apply.workable.com/%s/j/%s/apply/", b.slug, j.Shortcode)
			push(DiscoveredVacancy{
				ExternalID:     "nl_wk_" + b.slug + "_" + j.Shortcode,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       strings.TrimSpace(strings.Trim(j.Location.City+", Netherlands", ", ")),
				Country:        "Netherlands",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.Type, "full-time"),
				Description:    fmt.Sprintf("%s at %s (%s). Department: %s.", j.Title, b.name, nonEmptyStr(j.Location.City, "Netherlands"), nonEmptyStr(strings.Join(j.Department, ", "), "General")),
				ApplicationURL: applyURL,
				SourceURL:      fmt.Sprintf("https://apply.workable.com/%s/j/%s/", b.slug, j.Shortcode),
				SourcePortal:   "Netherlands Direct Workable ATS",
			})
		}
	}

	// 3. Live Dutch Greenhouse boards (Adyen, Booking, TomTom, Catawiki, Just Eat Takeaway)
	ghNL := []struct{ slug, name string }{
		{"adyen", "Adyen"}, {"tomtom", "TomTom"}, {"catawiki", "Catawiki"}, {"justeattakeaway", "Just Eat Takeaway"},
	}
	for _, b := range ghNL {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct{ Name string `json:"name"` } `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location.Name)
			if !strings.Contains(locLow, "netherlands") && !strings.Contains(locLow, "amsterdam") && !strings.Contains(locLow, "rotterdam") && !strings.Contains(locLow, "utrecht") && !strings.Contains(locLow, "eindhoven") {
				continue
			}
			push(DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("nl_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location.Name, "Amsterdam, Netherlands"),
				Country:        "Netherlands",
				WorkMode:       inferWorkMode(j.Location.Name),
				EmploymentType: "full-time",
				Description:    stripHTML(j.Content),
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "Netherlands Direct Greenhouse ATS",
			})
		}
	}
	return out, nil
}

// grDirectAdapter queries live Greece Workable, Ashby & Greenhouse direct ATS boards (Athens & Thessaloniki — all categories incl. warehouse, logistics & tech!).
type grDirectAdapter struct{ http *http.Client }

func (a *grDirectAdapter) Key() string                                  { return "gr_direct" }
func (a *grDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *grDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *grDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *grDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	push := func(v DiscoveredVacancy) {
		if q.Limit > 0 && len(out) >= q.Limit {
			return
		}
		if v.ApplicationURL == "" || seen[v.ApplicationURL] {
			return
		}
		seen[v.ApplicationURL] = true
		out = append(out, v)
	}

	// 1. Live Greek Workable boards (Workable was founded in Athens and powers Greece's top warehouse, e-commerce, logistics & tech employers!)
	workableGR := []struct{ slug, name string }{
		{"skroutz", "Skroutz"}, {"efood", "efood"}, {"kaizen-gaming", "Kaizen Gaming"},
		{"workable", "Workable"}, {"blueground", "Blueground"}, {"dialectica", "Dialectica"},
		{"orfium", "Orfium"}, {"epignosis", "Epignosis"}, {"agileactors", "Agile Actors"},
		{"vivawallet", "Viva.com"}, {"hackthebox", "Hack The Box"}, {"novibet", "Novibet"},
		{"persado", "Persado"}, {"plum", "Plum"}, {"instashop", "InstaShop"},
		{"advantagefse", "Advantage FSE"}, {"public-group", "Public Group"}, {"boxnow", "BOX NOW"},
	}
	for _, b := range workableGR {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://apply.workable.com/api/v3/accounts/%s/jobs", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(`{"query":"","location":[],"department":[],"worktype":[],"remote":[]}`))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Results []struct {
				Shortcode  string   `json:"shortcode"`
				Title      string   `json:"title"`
				Remote     bool     `json:"remote"`
				Department []string `json:"department"`
				Type       string   `json:"type"`
				Location   struct {
					Country string `json:"country"`
					City    string `json:"city"`
				} `json:"location"`
			} `json:"results"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Results {
			if strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Shortcode) == "" {
				continue
			}
			cLow := strings.ToLower(j.Location.Country + " " + j.Location.City)
			if cLow != "" && !strings.Contains(cLow, "greece") && !strings.Contains(cLow, "athens") && !strings.Contains(cLow, "thessaloniki") && !strings.Contains(cLow, "attica") && !strings.Contains(cLow, "piraeus") && !strings.Contains(cLow, "heraklion") && !strings.Contains(cLow, "patras") && !j.Remote {
				continue
			}
			wm := "onsite"
			if j.Remote {
				wm = "remote"
			}
			applyURL := fmt.Sprintf("https://apply.workable.com/%s/j/%s/apply/", b.slug, j.Shortcode)
			push(DiscoveredVacancy{
				ExternalID:     "gr_wk_" + b.slug + "_" + j.Shortcode,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       strings.TrimSpace(strings.Trim(j.Location.City+", Greece", ", ")),
				Country:        "Greece",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.Type, "full-time"),
				Description:    fmt.Sprintf("%s at %s (%s). Department: %s.", j.Title, b.name, nonEmptyStr(j.Location.City, "Athens, Greece"), nonEmptyStr(strings.Join(j.Department, ", "), "General")),
				ApplicationURL: applyURL,
				SourceURL:      fmt.Sprintf("https://apply.workable.com/%s/j/%s/", b.slug, j.Shortcode),
				SourcePortal:   "Greece Direct Workable ATS",
			})
		}
	}

	// 2. Live Ashby EMEA/Greece boards (ZERO-OTP direct /application URLs!)
	ashbyGR := []struct{ slug, name string }{
		{"causaly", "Causaly"}, {"blueground", "Blueground"}, {"deel", "Deel"}, {"remote", "Remote"},
		{"supabase", "Supabase"}, {"posthog", "PostHog"}, {"linear", "Linear"}, {"vanta", "Vanta"},
	}
	for _, b := range ashbyGR {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				Department       string `json:"department"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location + " " + j.Title)
			isGR := strings.Contains(locLow, "greece") || strings.Contains(locLow, "athens") || strings.Contains(locLow, "thessaloniki") ||
				(j.IsRemote && (strings.Contains(locLow, "europe") || strings.Contains(locLow, "emea") || strings.Contains(locLow, "eu")))
			if !isGR {
				continue
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			wm := "onsite"
			if j.IsRemote {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "gr_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, "Athens, Greece"),
				Country:        "Greece",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Greece Direct Ashby ATS",
			})
		}
	}
	return out, nil
}

// ============================================================================
// 4d. DENMARK DIRECT ATS ADAPTER (Copenhagen/Aarhus Ashby + Workable + Greenhouse)
// ============================================================================
type dkDirectAdapter struct{ http *http.Client }

func (a *dkDirectAdapter) Key() string                                  { return "dk_direct" }
func (a *dkDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *dkDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs")
}
func (a *dkDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *dkDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	push := func(v DiscoveredVacancy) {
		if v.Title == "" || v.ApplicationURL == "" || seen[v.ApplicationURL] {
			return
		}
		if !q.AllCategories && len(q.Keywords) > 0 && !matchesFilters(v.Title+" "+v.Description, v.Location, q) {
			return
		}
		seen[v.ApplicationURL] = true
		out = append(out, v)
	}

	// 1. Live Denmark Ashby boards (ZERO-OTP direct /application URLs!)
	ashbyDK := []struct{ slug, name string }{
		{"monta", "Monta"}, {"corti", "Corti"}, {"dixa", "Dixa"}, {"deel", "Deel"},
		{"remote", "Remote"}, {"linear", "Linear"}, {"posthog", "PostHog"}, {"supabase", "Supabase"},
	}
	for _, b := range ashbyDK {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location + " " + j.Title)
			isDK := strings.Contains(locLow, "denmark") || strings.Contains(locLow, "danmark") || strings.Contains(locLow, "copenhagen") || strings.Contains(locLow, "københavn") || strings.Contains(locLow, "aarhus") || strings.Contains(locLow, "odense") || strings.Contains(locLow, "nordic") ||
				(j.IsRemote && (strings.Contains(locLow, "europe") || strings.Contains(locLow, "emea") || strings.Contains(locLow, "eu")))
			if !isDK {
				continue
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			wm := "onsite"
			if j.IsRemote {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "dk_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, "Copenhagen, Denmark"),
				Country:        "Denmark",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Denmark Direct Ashby ATS",
			})
		}
	}

	// 2. Live Denmark Workable boards (Direct /apply/ URLs!)
	workableDK := []struct{ slug, name string }{
		{"tradeshift", "Tradeshift"}, {"clerk-io", "Clerk.io"}, {"penneo", "Penneo"},
		{"orderYOYO", "OrderYOYO"}, {"labster", "Labster"}, {"podimo", "Podimo"},
	}
	for _, b := range workableDK {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://apply.workable.com/api/v3/accounts/%s/jobs", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(`{"query":"","location":[],"department":[],"worktype":[],"remote":[]}`))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Results []struct {
				Shortcode  string   `json:"shortcode"`
				Title      string   `json:"title"`
				Remote     bool     `json:"remote"`
				Department []string `json:"department"`
				Type       string   `json:"type"`
				Location   struct {
					Country string `json:"country"`
					City    string `json:"city"`
				} `json:"location"`
			} `json:"results"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Results {
			if strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Shortcode) == "" {
				continue
			}
			cLow := strings.ToLower(j.Location.Country + " " + j.Location.City)
			if cLow != "" && !strings.Contains(cLow, "denmark") && !strings.Contains(cLow, "copenhagen") && !strings.Contains(cLow, "aarhus") && !j.Remote {
				continue
			}
			wm := "onsite"
			if j.Remote {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "dk_wk_" + b.slug + "_" + j.Shortcode,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       strings.TrimSpace(strings.Trim(j.Location.City+", Denmark", ", ")),
				Country:        "Denmark",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.Type, "full-time"),
				Description:    fmt.Sprintf("%s at %s (%s). Department: %s.", j.Title, b.name, nonEmptyStr(j.Location.City, "Denmark"), nonEmptyStr(strings.Join(j.Department, ", "), "General")),
				ApplicationURL: fmt.Sprintf("https://apply.workable.com/%s/j/%s/apply/", b.slug, j.Shortcode),
				SourceURL:      fmt.Sprintf("https://apply.workable.com/%s/j/%s/", b.slug, j.Shortcode),
				SourcePortal:   "Denmark Direct Workable ATS",
			})
		}
	}

	// 3. Live Denmark Greenhouse boards (Pleo, Trustpilot, Too Good To Go, Unity, Templafy, Planday, Siteimprove)
	ghDK := []struct{ slug, name string }{
		{"pleo", "Pleo"}, {"trustpilot", "Trustpilot"}, {"toogoodtogo", "Too Good To Go"},
		{"unity3d", "Unity"}, {"templafy", "Templafy"}, {"planday", "Planday"}, {"siteimprove", "Siteimprove"},
	}
	for _, b := range ghDK {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct{ Name string `json:"name"` } `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location.Name)
			if !strings.Contains(locLow, "denmark") && !strings.Contains(locLow, "copenhagen") && !strings.Contains(locLow, "aarhus") && !strings.Contains(locLow, "danmark") && !strings.Contains(locLow, "remote") {
				continue
			}
			push(DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("dk_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location.Name, "Copenhagen, Denmark"),
				Country:        "Denmark",
				WorkMode:       inferWorkMode(j.Location.Name),
				EmploymentType: "full-time",
				Description:    stripHTML(j.Content),
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "Denmark Direct Greenhouse ATS",
			})
		}
	}
	return out, nil
}

// ============================================================================
// 4e. GERMANY DIRECT ATS ADAPTER (Berlin/Munich/Frankfurt Ashby + Workable + Greenhouse)
// ============================================================================
type deDirectAdapter struct{ http *http.Client }

func (a *deDirectAdapter) Key() string                                  { return "de_direct" }
func (a *deDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *deDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs")
}
func (a *deDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *deDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	push := func(v DiscoveredVacancy) {
		if v.Title == "" || v.ApplicationURL == "" || seen[v.ApplicationURL] {
			return
		}
		if !q.AllCategories && len(q.Keywords) > 0 && !matchesFilters(v.Title+" "+v.Description, v.Location, q) {
			return
		}
		seen[v.ApplicationURL] = true
		out = append(out, v)
	}

	// 1. Live Germany Ashby boards (ZERO-OTP direct /application URLs!)
	ashbyDE := []struct{ slug, name string }{
		{"traderepublic", "Trade Republic"}, {"n8n", "n8n"}, {"deepl", "DeepL"},
		{"langchain", "LangChain"}, {"deel", "Deel"}, {"remote", "Remote"},
		{"supabase", "Supabase"}, {"posthog", "PostHog"}, {"linear", "Linear"}, {"helsing", "Helsing"},
	}
	for _, b := range ashbyDE {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID               string `json:"id"`
				Title            string `json:"title"`
				Location         string `json:"location"`
				EmploymentType   string `json:"employmentType"`
				IsRemote         bool   `json:"isRemote"`
				DescriptionPlain string `json:"descriptionPlain"`
				JobURL           string `json:"jobUrl"`
				ApplyURL         string `json:"applyUrl"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location + " " + j.Title)
			isDE := strings.Contains(locLow, "germany") || strings.Contains(locLow, "deutschland") || strings.Contains(locLow, "berlin") || strings.Contains(locLow, "munich") || strings.Contains(locLow, "münchen") || strings.Contains(locLow, "frankfurt") || strings.Contains(locLow, "hamburg") || strings.Contains(locLow, "cologne") || strings.Contains(locLow, "köln") ||
				(j.IsRemote && (strings.Contains(locLow, "europe") || strings.Contains(locLow, "emea") || strings.Contains(locLow, "dach")))
			if !isDE {
				continue
			}
			appURL := nonEmptyStr(j.ApplyURL, j.JobURL)
			if appURL == "" {
				continue
			}
			wm := "onsite"
			if j.IsRemote {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     "de_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, "Berlin, Germany"),
				Country:        "Germany",
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   "Germany Direct Ashby ATS",
			})
		}
	}

	// 2. Live Germany Greenhouse boards (Contentful, N26, HelloFresh, Celonis, Sennder, SumUp, Taxfix, Forto)
	ghDE := []struct{ slug, name string }{
		{"contentful", "Contentful"}, {"n26", "N26"}, {"hellofresh", "HelloFresh"},
		{"celonis", "Celonis"}, {"sennder", "Sennder"}, {"sumup", "SumUp"},
		{"taxfix", "Taxfix"}, {"forto", "Forto"}, {"personio", "Personio"},
	}
	for _, b := range ghDE {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct{ Name string `json:"name"` } `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			locLow := strings.ToLower(j.Location.Name)
			if !strings.Contains(locLow, "germany") && !strings.Contains(locLow, "berlin") && !strings.Contains(locLow, "munich") && !strings.Contains(locLow, "münchen") && !strings.Contains(locLow, "frankfurt") && !strings.Contains(locLow, "hamburg") && !strings.Contains(locLow, "cologne") && !strings.Contains(locLow, "deutschland") {
				continue
			}
			push(DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("de_gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location.Name, "Berlin, Germany"),
				Country:        "Germany",
				WorkMode:       inferWorkMode(j.Location.Name),
				EmploymentType: "full-time",
				Description:    stripHTML(j.Content),
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "Germany Direct Greenhouse ATS",
			})
		}
	}
	return out, nil
}

func isWithinMaxAge(posted time.Time, maxAgeHours int) bool {
	if maxAgeHours <= 0 {
		return true
	}
	if posted.IsZero() {
		return false
	}
	age := time.Since(posted)
	return age <= time.Duration(maxAgeHours)*time.Hour && age >= -24*time.Hour
}

func parseFlexTime(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty time")
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unparsed time %q", raw)
}

type greenhouseAdapter struct{ http *http.Client }

func (a *greenhouseAdapter) Key() string                                  { return "greenhouse" }
func (a *greenhouseAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *greenhouseAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs")
}
func (a *greenhouseAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *greenhouseAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{
		{"adyen", "Adyen"},
		{"proton", "Proton"},
		{"betsson", "Betsson Group"},
		{"soft2bet", "Soft2Bet"},
		{"collibra", "Collibra"},
		{"algolia", "Algolia"},
		{"mirakl", "Mirakl"},
		{"trustpilot", "Trustpilot"},
		{"cloudflare", "Cloudflare"},
		{"datadog", "Datadog"},
		{"gitlab", "GitLab"},
		{"snyk", "Snyk"},
		{"elastic", "Elastic"},
		{"celonis", "Celonis"},
	}
	var out []DiscoveredVacancy
	for _, b := range boards {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		u := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Jobs []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Content     string `json:"content"`
				Location    struct {
					Name string `json:"name"`
				} `json:"location"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			desc := stripHTML(j.Content)
			if !matchesFilters(j.Title+" "+desc, j.Location.Name, q) {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("gh_%s_%d", b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       j.Location.Name,
				Country:        inferCountry(j.Location.Name),
				WorkMode:       inferWorkMode(j.Location.Name + " " + desc),
				Description:    desc,
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   "Greenhouse Career Pages",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
		}
	}
	return out, nil
}

type leverAdapter struct{ http *http.Client }

func (a *leverAdapter) Key() string                                  { return "lever" }
func (a *leverAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *leverAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *leverAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *leverAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	boards := []struct{ slug, name string }{{"palantir", "Palantir"}, {"spotify", "Spotify"}, {"wolt", "Wolt"}, {"personio", "Personio"}}
	var out []DiscoveredVacancy
	for _, b := range boards {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.lever.co/v0/postings/%s?mode=json&limit=30", b.slug), nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var postings []struct {
			ID               string `json:"id"`
			Text             string `json:"text"`
			DescriptionPlain string `json:"descriptionPlain"`
			ApplyURL         string `json:"applyUrl"`
			HostedURL        string `json:"hostedUrl"`
			Categories       struct {
				Location   string `json:"location"`
				Commitment string `json:"commitment"`
			} `json:"categories"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&postings)
		resp.Body.Close()
		for _, p := range postings {
			if !matchesFilters(p.Text+" "+p.DescriptionPlain, p.Categories.Location, q) {
				continue
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     p.ID,
				Title:          p.Text,
				EmployerName:   b.name,
				Location:       p.Categories.Location,
				Country:        inferCountry(p.Categories.Location),
				WorkMode:       inferWorkMode(p.Categories.Location + " " + p.DescriptionPlain),
				EmploymentType: nonEmptyStr(p.Categories.Commitment, "full-time"),
				Description:    p.DescriptionPlain,
				ApplicationURL: nonEmptyStr(p.ApplyURL, p.HostedURL),
				SourceURL:      p.HostedURL,
				SourcePortal:   "Lever Career Pages",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				return out, nil
			}
		}
	}
	return out, nil
}

type smartRecruitersAdapter struct{ http *http.Client }

func (a *smartRecruitersAdapter) Key() string { return "smartrecruiters" }
func (a *smartRecruitersAdapter) GetApplicationURL(v DiscoveredVacancy) string {
	return v.ApplicationURL
}
func (a *smartRecruitersAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *smartRecruitersAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *smartRecruitersAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	term := "security"
	if len(q.Keywords) > 0 {
		term = q.Keywords[0]
	}
	companies := []string{"ServiceNow", "WesternDigital", "Experian", "AveryDennison", "BoschGroup", "Visa", "Eurofins", "PublicisGroupe", "Sodexo", "IKEA"}
	var out []DiscoveredVacancy
	for _, comp := range companies {
		u := fmt.Sprintf("https://api.smartrecruiters.com/v1/companies/%s/postings?q=%s&limit=15", comp, url.QueryEscape(term))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := a.http.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				resp.Body.Close()
			}
			continue
		}
		var payload struct {
			Content []struct {
				ID      string `json:"id"`
				Name    string `json:"name"`
				Company struct {
					Name string `json:"name"`
				} `json:"company"`
				Location struct {
					City    string `json:"city"`
					Country string `json:"country"`
					Remote  bool   `json:"remote"`
				} `json:"location"`
			} `json:"content"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, p := range payload.Content {
			loc := strings.TrimSpace(p.Location.City + ", " + strings.ToUpper(p.Location.Country))
			applyURL := fmt.Sprintf("https://jobs.smartrecruiters.com/%s/%s", comp, p.ID)
			wm := "onsite"
			if p.Location.Remote {
				wm = "remote"
			}
			out = append(out, DiscoveredVacancy{
				ExternalID:     p.ID,
				Title:          p.Name,
				EmployerName:   nonEmptyStr(p.Company.Name, comp),
				Location:       loc,
				Country:        inferCountry(loc),
				WorkMode:       wm,
				Description:    p.Name + " at " + nonEmptyStr(p.Company.Name, comp) + " (" + loc + ")",
				ApplicationURL: applyURL,
				SourceURL:      applyURL,
				SourcePortal:   "SmartRecruiters Career Pages",
			})
			if q.Limit > 0 && len(out) >= q.Limit {
				return out, nil
			}
		}
	}
	return out, nil
}

// customURLAdapter inspects arbitrary user-supplied URLs via Playwright (when available) + Schema.org JobPosting JSON-LD extraction.
type customURLAdapter struct {
	http    *http.Client
	egress  *security.EgressGuard
	browser BrowserDiscoverer
}

func (a *customURLAdapter) Key() string                                  { return "generic_browser" }
func (a *customURLAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *customURLAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	list, err := a.SearchJobs(ctx, SearchQuery{CustomURL: u, Limit: 1})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}
func (a *customURLAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *customURLAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	if strings.TrimSpace(q.CustomURL) == "" {
		return nil, fmt.Errorf("custom URL is required for generic_browser adapter")
	}
	if _, err := a.egress.ValidateURL(ctx, q.CustomURL); err != nil {
		return nil, err
	}
	// Official open API fast-path for Sweden Platsbanken (arbetsformedlingen.se)
	lowURL := strings.ToLower(q.CustomURL)
	if strings.Contains(lowURL, "arbetsformedlingen.se") || strings.Contains(lowURL, "platsbanken") {
		pb := &platsbankenAdapter{http: a.http}
		if vacs, err := pb.SearchJobs(ctx, q); err == nil && len(vacs) > 0 {
			return vacs, nil
		}
	}
	// Prefer live Playwright Browser Service when reachable (handles JS-rendered portals like stellenanzeigen.de!)
	if a.browser != nil {
		if vacs, err := a.browser.DiscoverVacancies(ctx, q.CustomURL, q.Keywords, maxInt(q.Limit, 15)); err == nil && len(vacs) > 0 {
			return vacs, nil
		}
	}
	// HTTP fallback: parse Schema.org JobPosting JSON-LD blocks & job links
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.CustomURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	return extractJobPostingsFromHTML(q.CustomURL, string(body)), nil
}

// mockEmployerAdapter queries the local sandbox Mock Employer portal (/mock-employer/api/jobs) for deterministic E2E tests.
type mockEmployerAdapter struct{ http *http.Client }

func (a *mockEmployerAdapter) Key() string                                  { return "mock_test" }
func (a *mockEmployerAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *mockEmployerAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, nil
}
func (a *mockEmployerAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}
func (a *mockEmployerAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	base := strings.TrimRight(q.CustomURL, "/")
	if base == "" {
		base = "http://127.0.0.1:9388/mock-employer"
	}
	endpoint := base + "/api/jobs"
	if len(q.Keywords) > 0 {
		endpoint += "?q=" + url.QueryEscape(strings.Join(q.Keywords, " "))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mock employer returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Jobs []DiscoveredVacancy `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	for i := range payload.Jobs {
		if payload.Jobs[i].SourcePortal == "" {
			payload.Jobs[i].SourcePortal = "Local Mock Employer Test Portal"
		}
	}
	return payload.Jobs, nil
}

func extractJobPostingsFromHTML(pageURL, rawHTML string) []DiscoveredVacancy {
	var out []DiscoveredVacancy
	reLD := regexp.MustCompile(`(?is)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	matches := reLD.FindAllStringSubmatch(rawHTML, -1)
	parsedBase, _ := url.Parse(pageURL)
	hostLabel := pageURL
	if parsedBase != nil && parsedBase.Host != "" {
		hostLabel = parsedBase.Host
	}
	for _, m := range matches {
		var obj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj) != nil {
			continue
		}
		if t, _ := obj["@type"].(string); strings.EqualFold(t, "JobPosting") {
			title, _ := obj["title"].(string)
			desc, _ := obj["description"].(string)
			emp := hostLabel
			if org, ok := obj["hiringOrganization"].(map[string]any); ok {
				if n, _ := org["name"].(string); n != "" {
					emp = n
				}
			}
			applyURL, _ := obj["url"].(string)
			if applyURL == "" {
				applyURL = pageURL
			}
			out = append(out, DiscoveredVacancy{
				Title:          title,
				EmployerName:   emp,
				Description:    stripHTML(desc),
				ApplicationURL: applyURL,
				SourceURL:      pageURL,
				SourcePortal:   hostLabel,
			})
		}
	}
	return out
}

func matchesFilters(haystack, loc string, q SearchQuery) bool {
	low := strings.ToLower(haystack)
	// Reject clearly non-IT Sales/HR/Legal/Marketing titles ONLY when running an IT-targeted search (skip when AllCategories=true!)
	if !q.AllCategories && len(q.Keywords) > 0 {
		firstLine := low
		if idx := strings.IndexAny(firstLine, "\n."); idx > 0 && idx < 140 {
			firstLine = firstLine[:idx]
		}
		if len(firstLine) > 120 {
			firstLine = firstLine[:120]
		}
		nonITTitle := regexp.MustCompile(`(?i)\b(vp of sales|account executive|business development representative|bdr|sdr|people operations|human resources|hr partner|hr manager|recruiter|recruiting manager|talent acquisition|legal counsel|governance counsel|finance business partner|brand manager|growth marketing|paid media|content writer|payroll|sales manager|commercial strategy|event manager|marketing operations|office manager|medical writer)\b`)
		itTitleKeep := regexp.MustCompile(`(?i)\b(it|ict|engineer|developer|software|security|cyber|cloud|devops|devsecops|sre|network|system|sysadmin|admin|support|helpdesk|service desk|technician|architect|data|analyst|qa|tester|infrastructure|platform|database|linux|endpoint|application)\b`)
		if nonITTitle.MatchString(firstLine) && !itTitleKeep.MatchString(firstLine) {
			return false
		}
	}
	if !q.AllCategories && len(q.Keywords) > 0 {
		matched := false
		shortTech := map[string]bool{"it": true, "qa": true, "ai": true, "ml": true, "bi": true, "ui": true, "ux": true}
		for _, kw := range q.Keywords {
			for _, tok := range strings.Fields(strings.ToLower(kw)) {
				if len(tok) >= 3 && strings.Contains(low, tok) {
					matched = true
					break
				}
				if shortTech[tok] && (strings.Contains(low, " "+tok+" ") || strings.HasPrefix(low, tok+" ") || strings.Contains(low, "("+tok+")") || strings.Contains(low, "/"+tok)) {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(q.Countries) > 0 {
		lowLoc := strings.ToLower(loc + " " + haystack)
		if !strings.Contains(lowLoc, "remote") && !strings.Contains(lowLoc, "europe") && !strings.Contains(lowLoc, "worldwide") {
			cMatch := false
			for _, c := range q.Countries {
				if strings.Contains(lowLoc, strings.ToLower(c)) {
					cMatch = true
					break
				}
			}
			if !cMatch {
				return false
			}
		}
	}
	return true
}

func stripHTML(in string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	txt := html.UnescapeString(re.ReplaceAllString(in, " "))
	reSpace := regexp.MustCompile(`\s+`)
	return strings.TrimSpace(reSpace.ReplaceAllString(txt, " "))
}

func normalizeDesc(s string) string {
	re := regexp.MustCompile(`[^a-z0-9\s]+`)
	return strings.TrimSpace(re.ReplaceAllString(strings.ToLower(s), " "))
}

func inferWorkMode(s string) string {
	low := strings.ToLower(s)
	if strings.Contains(low, "remote") || strings.Contains(low, "homeoffice") || strings.Contains(low, "home office") {
		if strings.Contains(low, "hybrid") {
			return "hybrid"
		}
		return "remote"
	}
	if strings.Contains(low, "hybrid") {
		return "hybrid"
	}
	if strings.Contains(low, "on-site") || strings.Contains(low, "onsite") || strings.Contains(low, "vor ort") {
		return "onsite"
	}
	return "unknown"
}

func inferCountry(s string) string {
	low := strings.ToLower(s)
	table := []struct{ k, v string }{
		{"germany", "Germany"}, {"deutschland", "Germany"}, {"berlin", "Germany"}, {"munich", "Germany"}, {"münchen", "Germany"}, {"frankfurt", "Germany"}, {"hamburg", "Germany"}, {"cologne", "Germany"}, {"köln", "Germany"}, {"stuttgart", "Germany"}, {"düsseldorf", "Germany"},
		{"austria", "Austria"}, {"österreich", "Austria"}, {"vienna", "Austria"}, {"wien", "Austria"}, {"graz", "Austria"}, {"linz", "Austria"},
		{"switzerland", "Switzerland"}, {"schweiz", "Switzerland"}, {"zurich", "Switzerland"}, {"zürich", "Switzerland"}, {"geneva", "Switzerland"}, {"basel", "Switzerland"}, {"bern", "Switzerland"},
		{"united kingdom", "United Kingdom"}, {"london", "United Kingdom"}, {"manchester", "United Kingdom"}, {"edinburgh", "United Kingdom"}, {"bristol", "United Kingdom"}, {"cambridge", "United Kingdom"}, {"oxford", "United Kingdom"}, {"leeds", "United Kingdom"}, {"birmingham", "United Kingdom"}, {"glasgow", "United Kingdom"}, {"belfast", "United Kingdom"}, {"cardiff", "United Kingdom"}, {"reading", "United Kingdom"}, {"brighton", "United Kingdom"}, {"newcastle", "United Kingdom"}, {"sheffield", "United Kingdom"}, {"nottingham", "United Kingdom"}, {"liverpool", "United Kingdom"}, {"england", "United Kingdom"}, {"scotland", "United Kingdom"}, {"wales", "United Kingdom"}, {"remote uk", "United Kingdom"}, {"remote, uk", "United Kingdom"}, {"(uk)", "United Kingdom"}, {" uk ", "United Kingdom"},
		{"ireland", "Ireland"}, {"dublin", "Ireland"}, {"cork", "Ireland"},
		{"netherlands", "Netherlands"}, {"amsterdam", "Netherlands"}, {"rotterdam", "Netherlands"}, {"utrecht", "Netherlands"}, {"eindhoven", "Netherlands"},
		{"france", "France"}, {"paris", "France"}, {"lyon", "France"}, {"toulouse", "France"},
		{"belgium", "Belgium"}, {"brussels", "Belgium"}, {"antwerp", "Belgium"},
		{"luxembourg", "Luxembourg"}, {"luxemburg", "Luxembourg"}, {"esch-sur-alzette", "Luxembourg"}, {"kirchberg", "Luxembourg"}, {"belval", "Luxembourg"},
		{"greece", "Greece"}, {"athens", "Greece"}, {"thessaloniki", "Greece"}, {"ελλάδα", "Greece"},
		{"cyprus", "Cyprus"}, {"nicosia", "Cyprus"}, {"limassol", "Cyprus"},
		{"malta", "Malta"}, {"valletta", "Malta"},
		{"czech", "Czech Republic"}, {"prague", "Czech Republic"}, {"praha", "Czech Republic"}, {"brno", "Czech Republic"},
		{"slovakia", "Slovakia"}, {"bratislava", "Slovakia"}, {"košice", "Slovakia"},
		{"poland", "Poland"}, {"warsaw", "Poland"}, {"warszawa", "Poland"}, {"krakow", "Poland"}, {"kraków", "Poland"}, {"wrocław", "Poland"}, {"gdańsk", "Poland"},
		{"lithuania", "Lithuania"}, {"vilnius", "Lithuania"}, {"kaunas", "Lithuania"},
		{"estonia", "Estonia"}, {"tallinn", "Estonia"},
		{"sweden", "Sweden"}, {"stockholm", "Sweden"}, {"gothenburg", "Sweden"}, {"göteborg", "Sweden"}, {"malmö", "Sweden"},
		{"norway", "Norway"}, {"oslo", "Norway"}, {"bergen", "Norway"}, {"trondheim", "Norway"},
		{"denmark", "Denmark"}, {"copenhagen", "Denmark"}, {"københavn", "Denmark"}, {"aarhus", "Denmark"},
		{"finland", "Finland"}, {"helsinki", "Finland"}, {"espoo", "Finland"}, {"tampere", "Finland"},
		{"croatia", "Croatia"}, {"zagreb", "Croatia"},
		{"slovenia", "Slovenia"}, {"ljubljana", "Slovenia"},
		{"albania", "Albania"}, {"tirana", "Albania"},
		{"spain", "Spain"}, {"madrid", "Spain"}, {"barcelona", "Spain"},
		{"italy", "Italy"}, {"italia", "Italy"}, {"milan", "Italy"}, {"milano", "Italy"}, {"rome", "Italy"}, {"roma", "Italy"}, {"turin", "Italy"}, {"torino", "Italy"}, {"bologna", "Italy"}, {"florence", "Italy"}, {"firenze", "Italy"}, {"naples", "Italy"}, {"napoli", "Italy"}, {"genoa", "Italy"}, {"venice", "Italy"}, {"verona", "Italy"},
		{"portugal", "Portugal"}, {"lisbon", "Portugal"}, {"porto", "Portugal"},
		{"türkiye", "Turkiye"}, {"turkiye", "Turkiye"}, {"turkey", "Turkiye"}, {"istanbul", "Turkiye"}, {"i̇stanbul", "Turkiye"}, {"ankara", "Turkiye"}, {"izmir", "Turkiye"}, {"i̇zmir", "Turkiye"}, {"bursa", "Turkiye"}, {"antalya", "Turkiye"}, {"kocaeli", "Turkiye"}, {"manisa", "Turkiye"}, {"gebze", "Turkiye"},
		{"jordan", "Jordan"}, {"amman", "Jordan"}, {"irbid", "Jordan"}, {"aqaba", "Jordan"}, {"zarqa", "Jordan"},
		{"united states", "United States"}, {"usa", "United States"}, {"u.s.", "United States"}, {"remote us", "United States"}, {"remote, us", "United States"}, {"san francisco", "United States"}, {"new york", "United States"}, {"nyc", "United States"}, {"seattle", "United States"}, {"austin", "United States"}, {"boston", "United States"}, {"chicago", "United States"}, {"los angeles", "United States"}, {"denver", "United States"}, {"atlanta", "United States"}, {"miami", "United States"}, {"dallas", "United States"}, {"houston", "United States"}, {"washington, dc", "United States"}, {"california", "United States"}, {"texas", "United States"}, {"massachusetts", "United States"}, {"virginia", "United States"}, {"colorado", "United States"}, {"washington", "United States"},
		{"canada", "Canada"}, {"toronto", "Canada"}, {"vancouver", "Canada"}, {"montreal", "Canada"}, {"montréal", "Canada"}, {"ottawa", "Canada"}, {"calgary", "Canada"}, {"waterloo", "Canada"}, {"edmonton", "Canada"}, {"winnipeg", "Canada"}, {"halifax", "Canada"}, {"ontario", "Canada"}, {"quebec", "Canada"}, {"british columbia", "Canada"}, {"alberta", "Canada"},
		{"australia", "Australia"}, {"europe", "Europe"},
	}
	for _, entry := range table {
		if strings.Contains(low, entry.k) {
			return entry.v
		}
	}
	return "Global"
}

func nonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func nonNilStrSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nullIfEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
