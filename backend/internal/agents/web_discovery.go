package agents

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type webSearchHit struct {
	URL   string
	Title string
	Host  string
}

// executeWebSearchJobDiscovery searches the open web (beyond seeded database portals) for both:
//  1. Direct ATS job postings (Ashby, Greenhouse, Lever, Workable, Recruitee, Teamtailor, Personio)
//  2. Regional job portals & employer career pages in the target country, scraped via Playwright.
func (e *Engine) executeWebSearchJobDiscovery(
	ctx context.Context,
	workerID string,
	ci *claimedIntent,
	country string,
	keywords []string,
	cid string,
) (map[string]any, map[string]any, error) {
	country = strings.TrimSpace(country)
	if country == "" {
		country = "Remote"
	}

	// Build concise role query terms from task keywords or candidate profile headline
	roleTerms := []string{}
	for _, kw := range keywords {
		if t := strings.TrimSpace(kw); t != "" && len(roleTerms) < 3 {
			roleTerms = append(roleTerms, t)
		}
	}
	if len(roleTerms) == 0 && cid != "" && e.candSvc != nil {
		if prof, err := e.candSvc.GetFullProfileByID(ctx, cid); err == nil && prof != nil {
			for _, seg := range strings.Split(prof.Headline, "|") {
				s := strings.TrimSpace(seg)
				if s != "" && len(s) <= 45 && len(roleTerms) < 2 {
					roleTerms = append(roleTerms, s)
				}
			}
		}
	}
	if len(roleTerms) == 0 {
		roleTerms = []string{"Software Engineer", "Cybersecurity Engineer"}
	}
	primaryRole := roleTerms[0]
	orRoles := `"` + strings.Join(roleTerms, `" OR "`) + `"`

	e.hub.Publish(ctx, ActivityEvent{
		TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "searching", Severity: "info",
		Message: fmt.Sprintf("%s searching live web for job portals & direct ATS roles in %s (%s).", workerID, country, primaryRole),
		Data:    map[string]any{"intent_id": ci.ID, "country": country, "roles": roleTerms},
	})

	queries := []string{
		fmt.Sprintf(`site:jobs.ashbyhq.com "%s" (%s)`, country, orRoles),
		fmt.Sprintf(`(site:job-boards.greenhouse.io OR site:boards.greenhouse.io) "%s" (%s)`, country, orRoles),
		fmt.Sprintf(`(site:jobs.lever.co OR site:apply.workable.com OR site:recruitee.com OR site:teamtailor.com) "%s" (%s)`, country, orRoles),
		fmt.Sprintf(`"%s" "%s" (careers OR "job board" OR "open positions") -site:linkedin.com -site:indeed.com -site:glassdoor.com`, country, primaryRole),
	}

	seenURLs := map[string]bool{}
	var directATSHits []webSearchHit
	var portalHits []webSearchHit
	seenPortalHosts := map[string]bool{}

	atsHosts := []string{
		"jobs.ashbyhq.com", "greenhouse.io", "jobs.lever.co", "apply.workable.com",
		"recruitee.com", "teamtailor.com", "personio.de", "personio.com", "breezy.hr",
	}
	skipHosts := []string{
		"linkedin.com", "indeed.com", "glassdoor.", "ziprecruiter.com", "youtube.com",
		"facebook.com", "twitter.com", "x.com", "instagram.com", "wikipedia.org",
		"reddit.com", "quora.com", "duckduckgo.com", "google.com", "bing.com",
	}

	isHostIn := func(host string, list []string) bool {
		lh := strings.ToLower(host)
		for _, item := range list {
			if strings.Contains(lh, item) {
				return true
			}
		}
		return false
	}

	for _, q := range queries {
		hits := runDuckDuckGoHTMLSearch(ctx, q, 10)
		for _, h := range hits {
			norm := strings.ToLower(strings.TrimRight(h.URL, "/"))
			if seenURLs[norm] || isHostIn(h.Host, skipHosts) {
				continue
			}
			seenURLs[norm] = true
			if isHostIn(h.Host, atsHosts) {
				directATSHits = append(directATSHits, h)
			} else if !seenPortalHosts[strings.ToLower(h.Host)] && len(portalHits) < 4 {
				seenPortalHosts[strings.ToLower(h.Host)] = true
				portalHits = append(portalHits, h)
			}
		}
	}

	inserted := 0
	obsID := e.graphs.AddExplorationNode(ctx, ci.TaskID, "Observation", ci.ID,
		fmt.Sprintf("Live web search in %s found %d direct ATS links and %d career portals", country, len(directATSHits), len(portalHits)),
		"completed", workerID, map[string]any{"country": country, "direct_ats": len(directATSHits), "portals": len(portalHits)})

	// 1. Save direct ATS job postings found on the web straight into vacancies (deduplicated)
	for _, h := range directATSHits {
		if inserted >= 20 {
			break
		}
		var exists int
		if e.store.Pool.QueryRow(ctx, `SELECT 1 FROM vacancies WHERE LOWER(TRIM(application_url))=LOWER(TRIM($1)) LIMIT 1`, h.URL).Scan(&exists) == nil && exists == 1 {
			continue
		}
		empName := inferEmployerFromWebHit(h.URL, h.Title, h.Host)
		cleanTitle := cleanWebJobTitle(h.Title, empName)
		var vid string
		err := e.store.Pool.QueryRow(ctx, `
			INSERT INTO vacancies (
				task_id, title, employer_name, location, country, application_url, source_url,
				description_raw, status, posted_at, discovered_at
			) VALUES ($1,$2,$3,$4,$5,$6,'web_search',$7,'discovered',NOW(),NOW())
			RETURNING id
		`, ci.TaskID, cleanTitle, empName, country, country, h.URL,
			fmt.Sprintf("%s at %s (%s) — discovered via live open-web ATS search.", cleanTitle, empName, country)).Scan(&vid)
		if err == nil && vid != "" {
			inserted++
			if cid != "" {
				e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, obsID, cid, "Vacancy", vid, "discovered")
			}
		}
	}

	// 2. Scrape newly discovered regional job portals / employer career pages via Playwright
	portalsScraped := 0
	for _, ph := range portalHits {
		if e.portalSvc == nil {
			break
		}
		pCtx, pCancel := context.WithTimeout(ctx, 25*time.Second)
		vacs, err := e.portalSvc.DiscoverFromCustomURL(pCtx, ph.URL, roleTerms, &ci.TaskID, cid, 10)
		pCancel()
		if err == nil && len(vacs) > 0 {
			portalsScraped++
			inserted += len(vacs)
			for _, v := range vacs {
				if vid, ok := v["id"].(string); ok && cid != "" {
					e.graphs.AnchorToCandidateEntity(ctx, ci.TaskID, obsID, cid, "Vacancy", vid, "discovered")
				}
			}
		}
	}

	e.hub.Publish(ctx, ActivityEvent{
		TaskID: ci.TaskID, WorkerID: workerID, AgentRole: "job_discovery", EventType: "vacancies_discovered", Severity: "success",
		Message: fmt.Sprintf("%s discovered %d vacancies in %s via live open-web search (%d direct ATS + %d web portals).", workerID, inserted, country, len(directATSHits), portalsScraped),
		Data:    map[string]any{"intent_id": ci.ID, "country": country, "count": inserted, "portals_scraped": portalsScraped},
	})

	return map[string]any{
		"summary":         fmt.Sprintf("Live web search in %s discovered %d vacancies (%d direct ATS, %d new portals)", country, inserted, len(directATSHits), portalsScraped),
		"count":           inserted,
		"portals_scraped": portalsScraped,
	}, map[string]any{"country": country}, nil
}

func runDuckDuckGoHTMLSearch(ctx context.Context, query string, maxResults int) []webSearchHit {
	searchURL := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(query)
	sCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(sCtx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	hc := &http.Client{Timeout: 12 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))

	reLink := regexp.MustCompile(`(?is)<a[^>]*class="result__a"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
	reTags := regexp.MustCompile(`<[^>]+>`)
	matches := reLink.FindAllStringSubmatch(string(raw), maxResults*2)

	var out []webSearchHit
	for _, m := range matches {
		if len(out) >= maxResults {
			break
		}
		rawHref := html.UnescapeString(m[1])
		cleanURL := rawHref
		if uParsed, pErr := url.Parse(rawHref); pErr == nil {
			if uddg := uParsed.Query().Get("uddg"); uddg != "" {
				cleanURL = uddg
			}
		}
		if strings.HasPrefix(cleanURL, "//") {
			cleanURL = "https:" + cleanURL
		}
		if !strings.HasPrefix(cleanURL, "http") {
			continue
		}
		uParsed, pErr := url.Parse(cleanURL)
		if pErr != nil || uParsed.Hostname() == "" {
			continue
		}
		title := strings.TrimSpace(html.UnescapeString(reTags.ReplaceAllString(m[2], "")))
		if title == "" {
			title = uParsed.Hostname()
		}
		out = append(out, webSearchHit{
			URL:   cleanURL,
			Title: title,
			Host:  uParsed.Hostname(),
		})
	}
	return out
}

func inferEmployerFromWebHit(rawURL, title, host string) string {
	if u, err := url.Parse(rawURL); err == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		lh := strings.ToLower(host)
		if (strings.Contains(lh, "ashbyhq.com") || strings.Contains(lh, "greenhouse.io") || strings.Contains(lh, "lever.co") || strings.Contains(lh, "workable.com")) && len(parts) > 0 && parts[0] != "" && parts[0] != "embed" {
			return strings.Title(strings.NewReplacer("-", " ", "_", " ").Replace(parts[0]))
		}
	}
	for _, sep := range []string{" - ", " | ", " at ", " @ "} {
		if idx := strings.LastIndex(title, sep); idx > 0 {
			cand := strings.TrimSpace(title[idx+len(sep):])
			if len(cand) >= 2 && len(cand) <= 60 {
				return cand
			}
		}
	}
	return strings.TrimPrefix(host, "www.")
}

func cleanWebJobTitle(title, employer string) string {
	t := strings.TrimSpace(title)
	for _, sep := range []string{" - " + employer, " | " + employer, " @ " + employer} {
		t = strings.TrimSpace(strings.TrimSuffix(t, sep))
	}
	if len(t) > 140 {
		t = t[:140]
	}
	if t == "" {
		return "Open Role"
	}
	return t
}
