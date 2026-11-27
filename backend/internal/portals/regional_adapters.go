package portals

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
)

var reRegHTML = regexp.MustCompile(`<[^>]+>`)

func cleanRegHTML(s string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(html.UnescapeString(reRegHTML.ReplaceAllString(s, " "))), " "))
}

type regionalBoard struct {
	slug string
	name string
}

// regionalDirectAdapter queries verified Ashby, Greenhouse, and Workable public ATS boards
// filtered cleanly to a target country (used for Canada, Italy, Luxembourg, and Jordan direct ATS feeds).
type regionalDirectAdapter struct {
	http            *http.Client
	key             string
	countryName     string
	portalLabel     string
	locationNeedles []string
	ashbyBoards     []regionalBoard
	ghBoards        []regionalBoard
	workableBoards  []regionalBoard
}

func newCanadaDirectAdapter(hc *http.Client) *regionalDirectAdapter {
	return &regionalDirectAdapter{
		http:            hc,
		key:             "ca_direct",
		countryName:     "Canada",
		portalLabel:     "Canada Direct ATS",
		locationNeedles: []string{"canada", "toronto", "vancouver", "montreal", "montréal", "ottawa", "calgary", "waterloo", "edmonton", "winnipeg", "halifax", "ontario", "quebec", "british columbia", "alberta", "remote - ca", "remote (canada)", ", ca"},
		ashbyBoards: []regionalBoard{
			{"1password", "1Password"}, {"cohere", "Cohere"}, {"wealthsimple", "Wealthsimple"},
			{"float", "Float"}, {"tailscale", "Tailscale"}, {"ada", "Ada"}, {"deel", "Deel"},
			{"remote", "Remote"}, {"posthog", "PostHog"}, {"supabase", "Supabase"},
		},
		ghBoards: []regionalBoard{
			{"wealthsimple", "Wealthsimple"}, {"clio", "Clio"}, {"hootsuite", "Hootsuite"},
			{"pointclickcare", "PointClickCare"}, {"lightspeed", "Lightspeed Commerce"},
			{"hopper", "Hopper"}, {"applyboard", "ApplyBoard"}, {"bamboohr", "BambooHR"},
			{"cloudflare", "Cloudflare"}, {"datadog", "Datadog"}, {"stripe", "Stripe"},
			{"gitlab", "GitLab"}, {"elastic", "Elastic"},
		},
		workableBoards: []regionalBoard{
			{"jobber", "Jobber"}, {"benevity", "Benevity"}, {"thinkific", "Thinkific"},
		},
	}
}

func newItalyDirectAdapter(hc *http.Client) *regionalDirectAdapter {
	return &regionalDirectAdapter{
		http:            hc,
		key:             "it_direct",
		countryName:     "Italy",
		portalLabel:     "Italy Direct ATS",
		locationNeedles: []string{"italy", "italia", "milan", "milano", "rome", "roma", "turin", "torino", "bologna", "florence", "firenze", "naples", "napoli", "genoa", "venice", "padua", "bergamo", "verona", "remote - it", "emea", "europe"},
		ashbyBoards: []regionalBoard{
			{"deel", "Deel"}, {"remote", "Remote"}, {"linear", "Linear"}, {"supabase", "Supabase"},
			{"posthog", "PostHog"}, {"n8n", "n8n"}, {"deepl", "DeepL"},
		},
		ghBoards: []regionalBoard{
			{"satispay", "Satispay"}, {"bending-spoons", "Bending Spoons"}, {"scalapay", "Scalapay"},
			{"casavo", "Casavo"}, {"contentsquare", "Contentsquare"}, {"adyen", "Adyen"},
			{"deliveroo", "Deliveroo"}, {"celonis", "Celonis"}, {"datadog", "Datadog"},
			{"cloudflare", "Cloudflare"}, {"gitlab", "GitLab"}, {"elastic", "Elastic"},
		},
		workableBoards: []regionalBoard{
			{"subito", "Subito"}, {"prima", "Prima Assicurazioni"}, {"cortilia", "Cortilia"},
			{"unoBravo", "Unobravo"}, {"qapla", "Qapla"},
		},
	}
}

func newLuxembourgDirectAdapter(hc *http.Client) *regionalDirectAdapter {
	return &regionalDirectAdapter{
		http:            hc,
		key:             "lu_direct",
		countryName:     "Luxembourg",
		portalLabel:     "Luxembourg Direct ATS",
		locationNeedles: []string{"luxembourg", "luxemburg", "esch-sur-alzette", "kirchberg", "belval", "benelux", "europe", "emea"},
		ashbyBoards: []regionalBoard{
			{"deel", "Deel"}, {"remote", "Remote"}, {"mollie", "Mollie"}, {"miro", "Miro"},
			{"supabase", "Supabase"}, {"posthog", "PostHog"}, {"n8n", "n8n"},
		},
		ghBoards: []regionalBoard{
			{"talkwalker", "Talkwalker"}, {"dokkan", "Luxembourg Tech"}, {"adyen", "Adyen"},
			{"wise", "Wise"}, {"celonis", "Celonis"}, {"cloudflare", "Cloudflare"},
			{"datadog", "Datadog"}, {"gitlab", "GitLab"}, {"elastic", "Elastic"},
		},
		workableBoards: []regionalBoard{
			{"vesta", "Vesta"}, {"wealins", "Wealins"}, {"clearstream", "Clearstream"},
		},
	}
}

func newJordanDirectAdapter(hc *http.Client) *regionalDirectAdapter {
	return &regionalDirectAdapter{
		http:            hc,
		key:             "jo_direct",
		countryName:     "Jordan",
		portalLabel:     "Jordan Direct ATS",
		locationNeedles: []string{"jordan", "amman", "irbid", "aqaba", "zarqa", "mena", "middle east", "emea", "remote"},
		ashbyBoards: []regionalBoard{
			{"deel", "Deel"}, {"remote", "Remote"}, {"supabase", "Supabase"}, {"posthog", "PostHog"},
			{"n8n", "n8n"}, {"linear", "Linear"},
		},
		ghBoards: []regionalBoard{
			{"careem", "Careem"}, {"talabat", "Talabat"}, {"tabby", "Tabby"}, {"noon", "Noon"},
			{"amazon", "Amazon MENA"}, {"cloudflare", "Cloudflare"}, {"gitlab", "GitLab"},
			{"elastic", "Elastic"}, {"canonical", "Canonical"},
		},
		workableBoards: []regionalBoard{
			{"mawdoo3", "Mawdoo3"}, {"arabiaweather", "ArabiaWeather"}, {"abwaab", "Abwaab"},
			{"hyperpay", "HyperPay"}, {"tamatem", "Tamatem Games"}, {"whyise", "Whyise"},
			{"bitoasis", "BitOasis"}, {"jawwy", "Jawwy"},
		},
	}
}

func (a *regionalDirectAdapter) Key() string                                  { return a.key }
func (a *regionalDirectAdapter) GetApplicationURL(v DiscoveredVacancy) string { return v.ApplicationURL }
func (a *regionalDirectAdapter) GetJobDetails(ctx context.Context, u string) (*DiscoveredVacancy, error) {
	return nil, fmt.Errorf("use SearchJobs")
}
func (a *regionalDirectAdapter) DiscoverJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	return a.SearchJobs(ctx, q)
}

func (a *regionalDirectAdapter) locationMatchesRegion(loc string, isRemote bool) bool {
	low := strings.ToLower(loc)
	for _, needle := range a.locationNeedles {
		if strings.Contains(low, needle) {
			return true
		}
	}
	if isRemote && (strings.Contains(low, "anywhere") || strings.Contains(low, "global") || strings.Contains(low, "worldwide")) {
		return true
	}
	return false
}

func (a *regionalDirectAdapter) SearchJobs(ctx context.Context, q SearchQuery) ([]DiscoveredVacancy, error) {
	var out []DiscoveredVacancy
	seen := map[string]bool{}
	limit := q.Limit
	if limit <= 0 {
		limit = 80
	}
	push := func(v DiscoveredVacancy) {
		if v.Title == "" || v.ApplicationURL == "" || seen[v.ApplicationURL] {
			return
		}
		if !q.AllCategories && len(q.Keywords) > 0 && !matchesFilters(v.Title+" "+v.Description, v.Location+" "+v.Country, q) {
			return
		}
		seen[v.ApplicationURL] = true
		out = append(out, v)
	}

	// 1. Ashby public job boards
	for _, b := range a.ashbyBoards {
		if len(out) >= limit {
			break
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", b.slug), nil)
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
			if len(out) >= limit {
				break
			}
			if !a.locationMatchesRegion(j.Location, j.IsRemote) {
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
				ExternalID:     a.key + "_ashby_" + b.slug + "_" + j.ID,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(j.Location, a.countryName),
				Country:        a.countryName,
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    nonEmptyStr(j.DescriptionPlain, j.Title+" at "+b.name+" ("+j.Location+")"),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.JobURL, appURL),
				SourcePortal:   a.portalLabel + " (Ashby)",
			})
		}
	}

	// 2. Workable public career pages
	for _, b := range a.workableBoards {
		if len(out) >= limit {
			break
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://apply.workable.com/api/v1/widget/accounts/%s", b.slug), nil)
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
				Shortcode      string `json:"shortcode"`
				Title          string `json:"title"`
				Country        string `json:"country"`
				City           string `json:"city"`
				Telecommuting  bool   `json:"telecommuting"`
				EmploymentType string `json:"employment_type"`
				URL            string `json:"url"`
				ApplicationURL string `json:"application_url"`
			} `json:"jobs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		for _, j := range payload.Jobs {
			if len(out) >= limit {
				break
			}
			loc := strings.TrimSpace(strings.Trim(j.City+", "+j.Country, ", "))
			if loc != "" && !a.locationMatchesRegion(loc, j.Telecommuting) && !strings.EqualFold(j.Country, a.countryName) {
				continue
			}
			appURL := nonEmptyStr(j.ApplicationURL, fmt.Sprintf("https://apply.workable.com/%s/j/%s/apply/", b.slug, j.Shortcode))
			wm := "onsite"
			if j.Telecommuting {
				wm = "remote"
			}
			push(DiscoveredVacancy{
				ExternalID:     a.key + "_wk_" + b.slug + "_" + j.Shortcode,
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(loc, a.countryName),
				Country:        a.countryName,
				WorkMode:       wm,
				EmploymentType: nonEmptyStr(j.EmploymentType, "full-time"),
				Description:    fmt.Sprintf("%s at %s (%s).", j.Title, b.name, nonEmptyStr(loc, a.countryName)),
				ApplicationURL: appURL,
				SourceURL:      nonEmptyStr(j.URL, appURL),
				SourcePortal:   a.portalLabel + " (Workable)",
			})
		}
	}

	// 3. Greenhouse public job boards
	for _, b := range a.ghBoards {
		if len(out) >= limit {
			break
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", b.slug), nil)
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
				ID          int64  `json:"id"`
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
			if len(out) >= limit {
				break
			}
			loc := j.Location.Name
			isRemote := strings.Contains(strings.ToLower(loc), "remote")
			if !a.locationMatchesRegion(loc, isRemote) {
				continue
			}
			if j.AbsoluteURL == "" {
				continue
			}
			wm := inferWorkMode(loc + " " + j.Title)
			push(DiscoveredVacancy{
				ExternalID:     fmt.Sprintf("%s_gh_%s_%d", a.key, b.slug, j.ID),
				Title:          j.Title,
				EmployerName:   b.name,
				Location:       nonEmptyStr(loc, a.countryName),
				Country:        a.countryName,
				WorkMode:       wm,
				EmploymentType: "full-time",
				Description:    cleanRegHTML(j.Content),
				ApplicationURL: j.AbsoluteURL,
				SourceURL:      j.AbsoluteURL,
				SourcePortal:   a.portalLabel + " (Greenhouse)",
			})
		}
	}
	return out, nil
}
