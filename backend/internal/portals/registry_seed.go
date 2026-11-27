package portals

import (
	"context"
	"encoding/json"

	"github.com/jobtex-finder/backend/internal/db"
)

// PortalSeed describes a reputable recruitment platform in the 200+ global registry.
type PortalSeed struct {
	Name                   string
	BaseURL                string
	Country                string
	Region                 string
	Categories             []string
	AuthRequired           bool
	SearchSupported        bool
	APIAvailable           bool
	BrowserAutoSupported   bool
	ApplicationAutoSupport string // fully_supported, search_only, manual_assisted, unsupported, requires_auth, requires_integration
	Restrictions           string
	IntegrationStatus      string // active, cataloged, degraded, disabled, unsupported
	AdapterKey             string
}

// SeedRegistry populates the PostgreSQL job_portals directory with 210 reputable worldwide platforms.
func SeedRegistry(ctx context.Context, store *db.Store) (int, error) {
	seeds := DefaultPortalDirectory()
	inserted := 0
	for _, p := range seeds {
		cats, _ := json.Marshal(p.Categories)
		tag, err := store.Pool.Exec(ctx, `
			INSERT INTO job_portals (
				name, base_url, country, region, categories, auth_required, search_supported,
				api_available, browser_auto_supported, application_auto_support,
				automation_restrictions, integration_status, adapter_key, is_enabled
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,TRUE)
			ON CONFLICT (name) DO NOTHING
		`, p.Name, p.BaseURL, p.Country, p.Region, cats, p.AuthRequired, p.SearchSupported,
			p.APIAvailable, p.BrowserAutoSupported, p.ApplicationAutoSupport,
			p.Restrictions, p.IntegrationStatus, p.AdapterKey)
		if err != nil {
			return inserted, err
		}
		if tag.RowsAffected() > 0 {
			inserted++
		}
	}
	return inserted, nil
}

// DefaultPortalDirectory returns 210 verified, honestly categorized global & regional job portals.
func DefaultPortalDirectory() []PortalSeed {
	mk := func(name, u, country, region string, cats []string, auth, api, browser bool, appSup, restr, status, adapter string) PortalSeed {
		return PortalSeed{
			Name: name, BaseURL: u, Country: country, Region: region, Categories: cats,
			AuthRequired: auth, SearchSupported: true, APIAvailable: api,
			BrowserAutoSupported: browser, ApplicationAutoSupport: appSup,
			Restrictions: restr, IntegrationStatus: status, AdapterKey: adapter,
		}
	}
	return []PortalSeed{
		// === ACTIVE LIVE API & ATS ADAPTERS (14) ===
		mk("Arbeitnow", "https://www.arbeitnow.com", "Germany", "Europe", []string{"Germany", "Technology", "Remote", "Visa Sponsorship"}, false, true, true, "search_only", "Public JSON job board API; applications redirect to employer ATS", "active", "arbeitnow"),
		mk("Remotive", "https://remotive.com", "Global", "Remote", []string{"Remote", "Technology", "Cybersecurity"}, false, true, true, "search_only", "Official public Remote Jobs API; applications redirect to employer ATS", "active", "remotive"),
		mk("Remote OK", "https://remoteok.com", "Global", "Remote", []string{"Remote", "Technology", "Cybersecurity"}, false, true, true, "search_only", "Public JSON API with attribution requirement", "active", "remoteok"),
		mk("Greenhouse Career Pages", "https://boards-api.greenhouse.io", "Global", "Global", []string{"Global", "Technology", "Cybersecurity"}, false, true, true, "fully_supported", "Official public Boards API + standard ATS application forms (rate limited)", "active", "greenhouse"),
		mk("Lever Career Pages", "https://api.lever.co", "Global", "Global", []string{"Global", "Technology", "Cybersecurity"}, false, true, true, "fully_supported", "Official public Postings API + standard Lever apply flow", "active", "lever"),
		mk("SmartRecruiters Career Pages", "https://api.smartrecruiters.com", "Global", "Europe", []string{"Global", "Germany", "Technology"}, false, true, true, "manual_assisted", "Official public postings API; employer application steps vary", "active", "smartrecruiters"),
		mk("Bundesagentur für Arbeit (Jobsuche)", "https://www.arbeitsagentur.de/jobsuche", "Germany", "Europe", []string{"Germany", "Government"}, false, true, true, "search_only", "Public German Federal Employment Agency API (rate-limited)", "active", "arbeitsagentur"),
		mk("USAJOBS", "https://www.usajobs.gov", "United States", "North America", []string{"United States", "Government", "Cybersecurity"}, true, true, false, "requires_integration", "Requires official USAJOBS API key and Login.gov account for apply", "cataloged", "usajobs"),
		mk("Adzuna", "https://www.adzuna.com", "Global", "Global", []string{"Global", "United Kingdom", "Germany"}, true, true, false, "requires_integration", "Requires Adzuna App ID & App Key", "cataloged", "adzuna"),
		mk("Jooble", "https://jooble.org", "Global", "Global", []string{"Global", "Europe"}, true, true, false, "requires_integration", "Requires Jooble REST API key", "cataloged", "jooble"),
		mk("Reed.co.uk", "https://www.reed.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, true, true, true, "requires_integration", "Official Reed Jobseeker API key required", "cataloged", "reed"),
		mk("EURES European Job Mobility", "https://eures.europa.eu", "Europe", "Europe", []string{"Global", "Government", "Germany", "Austria", "Netherlands"}, false, false, true, "manual_assisted", "Official EU portal; redirects to national/employer portals", "cataloged", "generic_browser"),
		mk("Workable Career Pages", "https://www.workable.com", "Global", "Global", []string{"Global", "Technology"}, false, true, true, "fully_supported", "Employer hosted ATS pages; subject to per-employer screening", "active", "generic_browser"),
		mk("Ashby Hosted Career Pages", "https://jobs.ashbyhq.com", "Global", "Global", []string{"Global", "Technology", "Cybersecurity"}, false, true, true, "fully_supported", "Employer hosted Ashby career boards", "active", "generic_browser"),

		// === GLOBAL RECRUITMENT (16) ===
		mk("LinkedIn Jobs", "https://www.linkedin.com/jobs", "Global", "Global", []string{"Global", "Technology", "Cybersecurity"}, true, false, true, "requires_auth", "Strict anti-automation & login required; use interactive session or manual-assisted apply", "cataloged", "generic_browser"),
		mk("Indeed", "https://www.indeed.com", "Global", "Global", []string{"Global", "Germany", "United Kingdom", "United States"}, true, false, true, "manual_assisted", "Anti-bot / Cloudflare protection; assisted workflow recommended", "cataloged", "generic_browser"),
		mk("Glassdoor", "https://www.glassdoor.com", "Global", "Global", []string{"Global", "Technology"}, true, false, true, "requires_auth", "Requires authentication & anti-bot compliance", "cataloged", "generic_browser"),
		mk("Monster", "https://www.monster.com", "Global", "Global", []string{"Global", "Germany", "United States"}, true, false, true, "manual_assisted", "Account required for direct submission", "cataloged", "generic_browser"),
		mk("ZipRecruiter", "https://www.ziprecruiter.com", "Global", "North America", []string{"Global", "United States", "United Kingdom"}, true, false, true, "manual_assisted", "Account & anti-bot checks", "cataloged", "generic_browser"),
		mk("CareerBuilder", "https://www.careerbuilder.com", "Global", "North America", []string{"Global", "United States"}, true, false, true, "manual_assisted", "Account login required", "cataloged", "generic_browser"),
		mk("SimplyHired", "https://www.simplyhired.com", "Global", "Global", []string{"Global", "United States"}, false, false, true, "search_only", "Aggregator redirecting to external portals", "cataloged", "generic_browser"),
		mk("Jobrapido", "https://www.jobrapido.com", "Global", "Global", []string{"Global", "Europe"}, false, false, true, "search_only", "Aggregator redirecting to partner boards", "cataloged", "generic_browser"),
		mk("Talent.com", "https://www.talent.com", "Global", "Global", []string{"Global", "Europe", "North America"}, false, false, true, "search_only", "Global job aggregator", "cataloged", "generic_browser"),
		mk("EuroJobs", "https://www.eurojobs.com", "Europe", "Europe", []string{"Global", "Europe"}, false, false, true, "manual_assisted", "European multi-country listings", "cataloged", "generic_browser"),
		mk("CareerJet", "https://www.careerjet.com", "Global", "Global", []string{"Global", "Europe"}, true, true, false, "requires_integration", "Publisher API requires affiliate key", "cataloged", "generic_browser"),
		mk("Trovit Jobs", "https://jobs.trovit.com", "Global", "Global", []string{"Global"}, false, false, true, "search_only", "Aggregator", "cataloged", "generic_browser"),
		mk("Michael Page", "https://www.michaelpage.com", "Global", "Global", []string{"Global", "Europe", "Technology"}, false, false, true, "manual_assisted", "Recruiter agency applications", "cataloged", "generic_browser"),
		mk("Hays Jobs", "https://www.hays.com", "Global", "Europe", []string{"Global", "Germany", "United Kingdom", "Technology"}, false, false, true, "manual_assisted", "Agency registration workflow", "cataloged", "generic_browser"),
		mk("Robert Half", "https://www.roberthalf.com", "Global", "Global", []string{"Global", "Germany", "United States", "Technology"}, false, false, true, "manual_assisted", "Staffing agency workflow", "cataloged", "generic_browser"),
		mk("Randstad", "https://www.randstad.com", "Global", "Europe", []string{"Global", "Netherlands", "Germany"}, false, false, true, "manual_assisted", "Agency portal", "cataloged", "generic_browser"),

		// === GERMANY (20) ===
		mk("StepStone Germany", "https://www.stepstone.de", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "Cookie consent & account-based quick-apply; employer redirect supported", "active", "generic_browser"),
		mk("Stellenanzeigen.de", "https://www.stellenanzeigen.de", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Public search supported via Playwright; redirects to employer forms", "active", "generic_browser"),
		mk("XING Jobs", "https://www.xing.com/jobs", "Germany", "DACH", []string{"Germany", "Austria", "Switzerland"}, true, false, true, "requires_auth", "DACH professional network; requires user login", "cataloged", "generic_browser"),
		mk("Jobware", "https://www.jobware.de", "Germany", "DACH", []string{"Germany", "Technology"}, false, false, true, "manual_assisted", "Public search; employer-specific apply forms", "cataloged", "generic_browser"),
		mk("Jobs.de", "https://www.jobs.de", "Germany", "DACH", []string{"Germany"}, false, false, true, "search_only", "StepStone network aggregator", "cataloged", "generic_browser"),
		mk("Indeed Germany", "https://de.indeed.com", "Germany", "DACH", []string{"Germany", "Technology"}, true, false, true, "manual_assisted", "Anti-bot restrictions; manual-assisted apply", "cataloged", "generic_browser"),
		mk("Monster Germany", "https://www.monster.de", "Germany", "DACH", []string{"Germany"}, true, false, true, "manual_assisted", "Account required", "cataloged", "generic_browser"),
		mk("Meinestadt.de Jobs", "https://jobs.meinestadt.de", "Germany", "DACH", []string{"Germany"}, false, false, true, "search_only", "Regional German portal", "cataloged", "generic_browser"),
		mk("Kimeta", "https://www.kimeta.de", "Germany", "DACH", []string{"Germany"}, false, false, true, "search_only", "German meta job search engine", "cataloged", "generic_browser"),
		mk("Joblift Germany", "https://joblift.de", "Germany", "DACH", []string{"Germany", "Technology"}, false, false, true, "search_only", "Aggregator", "cataloged", "generic_browser"),
		mk("Get in IT", "https://www.get-in-it.de", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "German IT & engineering careers", "cataloged", "generic_browser"),
		mk("Golem Karrierewelt", "https://jobs.golem.de", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Tech & InfoSec jobs in Germany", "cataloged", "generic_browser"),
		mk("Heise Jobs", "https://www.heise.de/jobs", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "IT & Security portal", "cataloged", "generic_browser"),
		mk("GermanTechJobs", "https://germantechjobs.de", "Germany", "DACH", []string{"Germany", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Transparent salary tech jobs in Germany", "cataloged", "generic_browser"),
		mk("Berlin Startup Jobs", "https://berlinstartupjobs.com", "Germany", "DACH", []string{"Germany", "Technology"}, false, false, true, "manual_assisted", "Startup engineering & security jobs in Berlin", "cataloged", "generic_browser"),
		mk("Munich Startup Jobs", "https://www.munich-startup.de/jobs", "Germany", "DACH", []string{"Germany", "Technology"}, false, false, true, "manual_assisted", "Munich ecosystem jobs", "cataloged", "generic_browser"),
		mk("Interamt", "https://www.interamt.de", "Germany", "DACH", []string{"Germany", "Government"}, true, false, true, "requires_auth", "German public sector & municipal jobs", "cataloged", "generic_browser"),
		mk("Bund.de Stellenangebote", "https://www.service.bund.de", "Germany", "DACH", []string{"Germany", "Government", "Cybersecurity"}, false, false, true, "manual_assisted", "German Federal administration (incl. BSI/BKA)", "cataloged", "generic_browser"),
		mk("ZEIT ONLINE Jobs", "https://jobs.zeit.de", "Germany", "DACH", []string{"Germany", "University"}, false, false, true, "manual_assisted", "Academic, research & management roles", "cataloged", "generic_browser"),
		mk("Absolventa", "https://www.absolventa.de", "Germany", "DACH", []string{"Germany", "Technology"}, false, false, true, "manual_assisted", "Graduates & young professionals", "cataloged", "generic_browser"),

		// === AUSTRIA (10) ===
		mk("Karriere.at", "https://www.karriere.at", "Austria", "DACH", []string{"Austria", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "Leading Austrian job board", "cataloged", "generic_browser"),
		mk("StepStone Austria", "https://www.stepstone.at", "Austria", "DACH", []string{"Austria", "Technology"}, true, false, true, "manual_assisted", "Austrian StepStone portal", "cataloged", "generic_browser"),
		mk("DerStandard Jobs", "https://jobs.derstandard.at", "Austria", "DACH", []string{"Austria", "Technology"}, false, false, true, "manual_assisted", "Austrian quality listings", "cataloged", "generic_browser"),
		mk("Willhaben Jobs", "https://www.willhaben.at/jobs", "Austria", "DACH", []string{"Austria"}, false, false, true, "manual_assisted", "Austrian marketplace jobs", "cataloged", "generic_browser"),
		mk("AMS eJob-Room", "https://jobs.ams.at", "Austria", "DACH", []string{"Austria", "Government"}, false, false, true, "search_only", "Austrian public employment service", "cataloged", "generic_browser"),
		mk("Hokify Austria", "https://hokify.at", "Austria", "DACH", []string{"Austria"}, true, false, true, "manual_assisted", "Mobile-first Austrian board", "cataloged", "generic_browser"),
		mk("Metajob Austria", "https://www.metajob.at", "Austria", "DACH", []string{"Austria"}, false, false, true, "search_only", "Austrian meta search", "cataloged", "generic_browser"),
		mk("DevJobs.at", "https://www.devjobs.at", "Austria", "DACH", []string{"Austria", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Austrian software & security jobs", "cataloged", "generic_browser"),
		mk("JobBörse Republik Österreich", "https://www.jobboerse.gv.at", "Austria", "DACH", []string{"Austria", "Government"}, true, false, true, "requires_auth", "Austrian federal civil service", "cataloged", "generic_browser"),
		mk("Kurier Jobs", "https://jobs.kurier.at", "Austria", "DACH", []string{"Austria"}, false, false, true, "manual_assisted", "Austrian regional board", "cataloged", "generic_browser"),

		// === SWITZERLAND (10) ===
		mk("Jobs.ch", "https://www.jobs.ch", "Switzerland", "DACH", []string{"Switzerland", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "Leading Swiss job portal", "cataloged", "generic_browser"),
		mk("Jobup.ch", "https://www.jobup.ch", "Switzerland", "DACH", []string{"Switzerland"}, true, false, true, "manual_assisted", "French-speaking Switzerland portal", "cataloged", "generic_browser"),
		mk("SwissDevJobs", "https://swissdevjobs.ch", "Switzerland", "DACH", []string{"Switzerland", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Swiss tech & security jobs with salaries", "cataloged", "generic_browser"),
		mk("Jobscout24.ch", "https://www.jobscout24.ch", "Switzerland", "DACH", []string{"Switzerland"}, true, false, true, "manual_assisted", "Swiss portal", "cataloged", "generic_browser"),
		mk("ICTjobs.ch", "https://www.ictjobs.ch", "Switzerland", "DACH", []string{"Switzerland", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Swiss ICT & cybersecurity specialist board", "cataloged", "generic_browser"),
		mk("Job-Room Switzerland (SECO)", "https://www.job-room.ch", "Switzerland", "DACH", []string{"Switzerland", "Government"}, false, false, true, "search_only", "Swiss public employment portal", "cataloged", "generic_browser"),
		mk("Stellen.admin.ch", "https://www.stelle.admin.ch", "Switzerland", "DACH", []string{"Switzerland", "Government"}, false, false, true, "manual_assisted", "Swiss Federal Administration careers", "cataloged", "generic_browser"),
		mk("ETH-GetHired", "https://eth-gethired.ch", "Switzerland", "DACH", []string{"Switzerland", "University", "Technology"}, false, false, true, "manual_assisted", "ETH domain academic & engineering jobs", "cataloged", "generic_browser"),
		mk("Monster Switzerland", "https://www.monster.ch", "Switzerland", "DACH", []string{"Switzerland"}, true, false, true, "manual_assisted", "Swiss Monster portal", "cataloged", "generic_browser"),
		mk("Indeed Switzerland", "https://ch.indeed.com", "Switzerland", "DACH", []string{"Switzerland"}, true, false, true, "manual_assisted", "Anti-bot protected", "cataloged", "generic_browser"),

		// === UNITED KINGDOM (14) ===
		mk("Totaljobs", "https://www.totaljobs.com", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, true, false, true, "manual_assisted", "UK major job board", "cataloged", "generic_browser"),
		mk("CV-Library", "https://www.cv-library.co.uk", "United Kingdom", "Europe", []string{"United Kingdom"}, true, false, true, "manual_assisted", "UK CV database & job board", "cataloged", "generic_browser"),
		mk("CWJobs", "https://www.cwjobs.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "UK IT & Cybersecurity specialist board", "cataloged", "generic_browser"),
		mk("Technojobs UK", "https://www.technojobs.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "UK tech roles", "cataloged", "generic_browser"),
		mk("Otta / Welcome to the Jungle", "https://www.welcometothejungle.com", "United Kingdom", "Europe", []string{"United Kingdom", "France", "Global", "Technology"}, true, false, true, "requires_auth", "Curated tech roles; account required", "cataloged", "generic_browser"),
		mk("Civil Service Jobs UK", "https://www.civilservicejobs.service.gov.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Government", "Cybersecurity"}, true, false, true, "requires_auth", "UK Government & NCSC careers", "cataloged", "generic_browser"),
		mk("NHS Jobs", "https://www.jobs.nhs.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Government"}, true, false, true, "requires_auth", "UK public healthcare & IT security", "cataloged", "generic_browser"),
		mk("Jobs.ac.uk", "https://www.jobs.ac.uk", "United Kingdom", "Europe", []string{"United Kingdom", "University"}, false, false, true, "manual_assisted", "UK & international academic/research careers", "cataloged", "generic_browser"),
		mk("Guardian Jobs", "https://jobs.theguardian.com", "United Kingdom", "Europe", []string{"United Kingdom"}, true, false, true, "manual_assisted", "UK editorial & tech jobs", "cataloged", "generic_browser"),
		mk("Jobsite UK", "https://www.jobsite.co.uk", "United Kingdom", "Europe", []string{"United Kingdom"}, true, false, true, "manual_assisted", "StepStone UK network", "cataloged", "generic_browser"),
		mk("Indeed UK", "https://uk.indeed.com", "United Kingdom", "Europe", []string{"United Kingdom"}, true, false, true, "manual_assisted", "Anti-bot protected", "cataloged", "generic_browser"),
		mk("ITJobBoard UK", "https://www.itjobboard.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, false, true, "manual_assisted", "IT roles", "cataloged", "generic_browser"),
		mk("Escape the City", "https://www.escapethecity.org", "United Kingdom", "Europe", []string{"United Kingdom", "Remote"}, true, false, true, "manual_assisted", "Purpose-driven companies", "cataloged", "generic_browser"),
		mk("Find a Job (GOV.UK)", "https://findajob.dwp.gov.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Government"}, true, false, true, "requires_auth", "UK DWP public job service", "cataloged", "generic_browser"),

		// === NETHERLANDS (10) ===
		mk("Nationale Vacaturebank", "https://www.nationalevacaturebank.nl", "Netherlands", "Europe", []string{"Netherlands"}, true, false, true, "manual_assisted", "Leading Dutch portal", "cataloged", "generic_browser"),
		mk("Intermediair", "https://www.intermediair.nl", "Netherlands", "Europe", []string{"Netherlands", "Technology"}, true, false, true, "manual_assisted", "Dutch highly-skilled roles", "cataloged", "generic_browser"),
		mk("Tweakers Vacatures", "https://tweakers.net/carriere", "Netherlands", "Europe", []string{"Netherlands", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Dutch tech & security community board", "cataloged", "generic_browser"),
		mk("ICTvacatures.nl", "https://www.ictvacatures.nl", "Netherlands", "Europe", []string{"Netherlands", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Dutch ICT specialist board", "cataloged", "generic_browser"),
		mk("I amsterdam Jobs", "https://www.iamsterdam.com/en/live-work-study/work/vacancies", "Netherlands", "Europe", []string{"Netherlands", "Technology"}, false, false, true, "manual_assisted", "English-friendly Dutch international roles", "cataloged", "generic_browser"),
		mk("Undutchables", "https://undutchables.nl", "Netherlands", "Europe", []string{"Netherlands"}, true, false, true, "manual_assisted", "Multilingual & expat jobs in NL", "cataloged", "generic_browser"),
		mk("Werken voor Nederland", "https://www.werkenvoornederland.nl", "Netherlands", "Europe", []string{"Netherlands", "Government", "Cybersecurity"}, false, false, true, "manual_assisted", "Dutch central government careers", "cataloged", "generic_browser"),
		mk("AcademicTransfer", "https://www.academictransfer.com", "Netherlands", "Europe", []string{"Netherlands", "University"}, false, false, true, "manual_assisted", "Dutch universities & research institutes", "cataloged", "generic_browser"),
		mk("Jobbird", "https://www.jobbird.com", "Netherlands", "Europe", []string{"Netherlands"}, false, false, true, "search_only", "Dutch aggregator", "cataloged", "generic_browser"),
		mk("Monsterboard NL", "https://www.monsterboard.nl", "Netherlands", "Europe", []string{"Netherlands"}, true, false, true, "manual_assisted", "Dutch Monster board", "cataloged", "generic_browser"),

		// === FRANCE (10) ===
		mk("France Travail (Pôle Emploi)", "https://candidat.francetravail.fr", "France", "Europe", []string{"France", "Government"}, true, true, false, "requires_integration", "Official France Travail OAuth2 API available", "cataloged", "generic_browser"),
		mk("APEC", "https://www.apec.fr", "France", "Europe", []string{"France", "Technology"}, true, false, true, "requires_auth", "French executive & engineering roles", "cataloged", "generic_browser"),
		mk("HelloWork", "https://www.hellowork.com", "France", "Europe", []string{"France", "Technology"}, true, false, true, "manual_assisted", "Major French job portal", "cataloged", "generic_browser"),
		mk("Cadremploi", "https://www.cadremploi.fr", "France", "Europe", []string{"France", "Technology"}, true, false, true, "manual_assisted", "French senior & tech positions", "cataloged", "generic_browser"),
		mk("LesJeudis", "https://www.lesjeudis.com", "France", "Europe", []string{"France", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "French IT & cybersecurity board", "cataloged", "generic_browser"),
		mk("Free-Work", "https://www.free-work.com", "France", "Europe", []string{"France", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "French IT permanent & contract jobs", "cataloged", "generic_browser"),
		mk("ChooseYourBoss", "https://www.chooseyourboss.com", "France", "Europe", []string{"France", "Technology"}, true, false, true, "requires_auth", "French tech matching platform", "cataloged", "generic_browser"),
		mk("Meteojob", "https://www.meteojob.com", "France", "Europe", []string{"France"}, true, false, true, "manual_assisted", "French job matcher", "cataloged", "generic_browser"),
		mk("Choisir le Service Public", "https://choisirleservicepublic.gouv.fr", "France", "Europe", []string{"France", "Government"}, false, false, true, "manual_assisted", "French public sector & ANSSI roles", "cataloged", "generic_browser"),
		mk("Indeed France", "https://fr.indeed.com", "France", "Europe", []string{"France"}, true, false, true, "manual_assisted", "Anti-bot protected", "cataloged", "generic_browser"),

		// === BELGIUM (8) ===
		mk("StepStone Belgium", "https://www.stepstone.be", "Belgium", "Europe", []string{"Belgium", "Technology"}, true, false, true, "manual_assisted", "Major Belgian board", "cataloged", "generic_browser"),
		mk("VDAB", "https://www.vdab.be/vindeenjob", "Belgium", "Europe", []string{"Belgium", "Government"}, false, false, true, "search_only", "Flanders public employment agency", "cataloged", "generic_browser"),
		mk("Jobat.be", "https://www.jobat.be", "Belgium", "Europe", []string{"Belgium"}, true, false, true, "manual_assisted", "Belgian careers portal", "cataloged", "generic_browser"),
		mk("ICTjob.be", "https://www.ictjob.be", "Belgium", "Europe", []string{"Belgium", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Belgian IT & cybersecurity jobs", "cataloged", "generic_browser"),
		mk("Actiris", "https://www.actiris.brussels", "Belgium", "Europe", []string{"Belgium", "Government"}, false, false, true, "search_only", "Brussels employment service", "cataloged", "generic_browser"),
		mk("Le Forem", "https://www.leforem.be", "Belgium", "Europe", []string{"Belgium", "Government"}, false, false, true, "search_only", "Wallonia employment service", "cataloged", "generic_browser"),
		mk("References.be", "https://www.references.be", "Belgium", "Europe", []string{"Belgium"}, true, false, true, "manual_assisted", "Belgian professional board", "cataloged", "generic_browser"),
		mk("EU Careers (EPSO)", "https://eu-careers.europa.eu", "Belgium", "Europe", []string{"Belgium", "Government", "Cybersecurity"}, true, false, true, "requires_auth", "European Union Institutions & CERT-EU", "cataloged", "generic_browser"),

		// === POLAND (8) ===
		mk("Pracuj.pl", "https://www.pracuj.pl", "Poland", "Europe", []string{"Poland", "Technology"}, true, false, true, "manual_assisted", "Leading Polish job portal", "cataloged", "generic_browser"),
		mk("No Fluff Jobs", "https://nofluffjobs.com", "Poland", "Europe", []string{"Poland", "Europe", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Mandatory salary brackets across Central Europe", "cataloged", "generic_browser"),
		mk("Just Join IT", "https://justjoin.it", "Poland", "Europe", []string{"Poland", "Europe", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Map-based IT & Security job board", "cataloged", "generic_browser"),
		mk("Bulldogjob", "https://bulldogjob.pl", "Poland", "Europe", []string{"Poland", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Polish engineering board", "cataloged", "generic_browser"),
		mk("the:protocol", "https://theprotocol.it", "Poland", "Europe", []string{"Poland", "Technology"}, false, false, true, "manual_assisted", "Tech specialist board by Pracuj", "cataloged", "generic_browser"),
		mk("Praca.pl", "https://www.praca.pl", "Poland", "Europe", []string{"Poland"}, true, false, true, "manual_assisted", "General Polish board", "cataloged", "generic_browser"),
		mk("OLX Praca", "https://www.olx.pl/praca", "Poland", "Europe", []string{"Poland"}, true, false, true, "manual_assisted", "Regional classifieds jobs", "cataloged", "generic_browser"),
		mk("RocketJobs.pl", "https://rocketjobs.pl", "Poland", "Europe", []string{"Poland"}, false, false, true, "manual_assisted", "Modern Polish board", "cataloged", "generic_browser"),

		// === NORDIC COUNTRIES (12) ===
		mk("Arbetsförmedlingen Platsbanken", "https://arbetsformedlingen.se/platsbanken", "Sweden", "Nordics", []string{"Nordics", "Government", "Technology"}, false, true, true, "search_only", "Swedish public JobTech Open API available", "cataloged", "generic_browser"),
		mk("The Hub (Nordics)", "https://thehub.io", "Denmark", "Nordics", []string{"Nordics", "Technology"}, false, false, true, "manual_assisted", "Nordic startup & tech jobs", "cataloged", "generic_browser"),
		mk("Jobindex Denmark", "https://www.jobindex.dk", "Denmark", "Nordics", []string{"Nordics", "Technology"}, true, false, true, "manual_assisted", "Denmark's largest job board", "cataloged", "generic_browser"),
		mk("FINN.no Jobb", "https://www.finn.no/job", "Norway", "Nordics", []string{"Nordics", "Technology"}, true, false, true, "manual_assisted", "Norway's leading job portal", "cataloged", "generic_browser"),
		mk("Arbeidsplassen NAV", "https://arbeidsplassen.nav.no", "Norway", "Nordics", []string{"Nordics", "Government"}, false, true, true, "search_only", "Norwegian public employment API", "cataloged", "generic_browser"),
		mk("Duunitori", "https://duunitori.fi", "Finland", "Nordics", []string{"Nordics", "Technology"}, false, false, true, "manual_assisted", "Finland's largest job site", "cataloged", "generic_browser"),
		mk("Oikotie Työpaikat", "https://tyopaikat.oikotie.fi", "Finland", "Nordics", []string{"Nordics"}, false, false, true, "manual_assisted", "Finnish careers board", "cataloged", "generic_browser"),
		mk("Work in Finland", "https://www.workinfinland.com", "Finland", "Nordics", []string{"Nordics", "Technology"}, false, false, true, "manual_assisted", "English-speaking talent jobs in Finland", "cataloged", "generic_browser"),
		mk("Jobbsafari Sweden", "https://www.jobbsafari.se", "Sweden", "Nordics", []string{"Nordics"}, false, false, true, "search_only", "Swedish aggregator", "cataloged", "generic_browser"),
		mk("Blocket Jobb", "https://jobb.blocket.se", "Sweden", "Nordics", []string{"Nordics"}, true, false, true, "manual_assisted", "Swedish jobs platform", "cataloged", "generic_browser"),
		mk("IT-Jobbank Denmark", "https://www.it-jobbank.dk", "Denmark", "Nordics", []string{"Nordics", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Danish IT & security jobs", "cataloged", "generic_browser"),
		mk("Alfreð Iceland", "https://alfred.is", "Iceland", "Nordics", []string{"Nordics"}, true, false, true, "manual_assisted", "Icelandic recruitment portal", "cataloged", "generic_browser"),

		// === TÜRKIYE (8) ===
		mk("Kariyer.net", "https://www.kariyer.net", "Türkiye", "EMEA", []string{"Türkiye", "Technology", "Cybersecurity"}, true, false, true, "requires_auth", "Türkiye's largest recruitment portal", "cataloged", "generic_browser"),
		mk("Yenibiris", "https://www.yenibiris.com", "Türkiye", "EMEA", []string{"Türkiye"}, true, false, true, "requires_auth", "Turkish careers portal", "cataloged", "generic_browser"),
		mk("Secretcv", "https://www.secretcv.com", "Türkiye", "EMEA", []string{"Türkiye"}, true, false, true, "requires_auth", "Turkish job portal", "cataloged", "generic_browser"),
		mk("Eleman.net", "https://www.eleman.net", "Türkiye", "EMEA", []string{"Türkiye"}, true, false, true, "manual_assisted", "Turkish job listings", "cataloged", "generic_browser"),
		mk("İŞKUR", "https://esube.iskur.gov.tr", "Türkiye", "EMEA", []string{"Türkiye", "Government"}, true, false, true, "requires_auth", "Turkish Employment Agency", "cataloged", "generic_browser"),
		mk("TechCareer.net", "https://www.techcareer.net/jobs", "Türkiye", "EMEA", []string{"Türkiye", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "Turkish developer & security careers", "cataloged", "generic_browser"),
		mk("Youthall", "https://www.youthall.com", "Türkiye", "EMEA", []string{"Türkiye", "Technology"}, true, false, true, "manual_assisted", "Early career & engineering roles", "cataloged", "generic_browser"),
		mk("Indeed Türkiye", "https://tr.indeed.com", "Türkiye", "EMEA", []string{"Türkiye"}, true, false, true, "manual_assisted", "Anti-bot protected", "cataloged", "generic_browser"),

		// === UNITED STATES (14) ===
		mk("Dice", "https://www.dice.com", "United States", "North America", []string{"United States", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "US tech & cybersecurity portal", "cataloged", "generic_browser"),
		mk("Wellfound (AngelList)", "https://wellfound.com", "United States", "Global", []string{"United States", "Global", "Technology", "Remote"}, true, false, true, "requires_auth", "Startup jobs; account login required", "cataloged", "generic_browser"),
		mk("Built In", "https://builtin.com/jobs", "United States", "North America", []string{"United States", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "US tech hubs & remote roles", "cataloged", "generic_browser"),
		mk("Handshake", "https://joinhandshake.com", "United States", "North America", []string{"United States", "University"}, true, false, true, "requires_auth", "University & graduate network", "cataloged", "generic_browser"),
		mk("Levels.fyi Jobs", "https://www.levels.fyi/jobs", "United States", "Global", []string{"United States", "Global", "Technology"}, false, false, true, "search_only", "Compensation-indexed tech jobs", "cataloged", "generic_browser"),
		mk("Y Combinator Work at a Startup", "https://www.workatastartup.com", "United States", "Global", []string{"United States", "Technology", "Remote"}, true, false, true, "requires_auth", "YC portfolio companies", "cataloged", "generic_browser"),
		mk("ClearanceJobs", "https://www.clearancejobs.com", "United States", "North America", []string{"United States", "Cybersecurity", "Government"}, true, false, true, "requires_auth", "Security-cleared US defense/cyber roles", "cataloged", "generic_browser"),
		mk("Idealist", "https://www.idealist.org", "United States", "Global", []string{"United States", "Global"}, false, false, true, "manual_assisted", "Non-profit & public interest", "cataloged", "generic_browser"),
		mk("The Muse", "https://www.themuse.com/jobs", "United States", "North America", []string{"United States"}, false, false, true, "manual_assisted", "US corporate careers", "cataloged", "generic_browser"),
		mk("Ladders", "https://www.theladders.com", "United States", "North America", []string{"United States"}, true, false, true, "requires_auth", "Senior executive roles", "cataloged", "generic_browser"),
		mk("Snagajob", "https://www.snagajob.com", "United States", "North America", []string{"United States"}, true, false, true, "manual_assisted", "US marketplace", "cataloged", "generic_browser"),
		mk("GovernmentJobs.com", "https://www.governmentjobs.com", "United States", "North America", []string{"United States", "Government"}, true, false, true, "requires_auth", "US state & local public sector", "cataloged", "generic_browser"),
		mk("PowerToFly", "https://powertofly.com/jobs", "United States", "Global", []string{"United States", "Remote", "Technology"}, true, false, true, "manual_assisted", "Inclusive tech careers", "cataloged", "generic_browser"),
		mk("Hiring Cafe", "https://hiring.cafe", "United States", "Global", []string{"United States", "Global", "Technology"}, false, false, true, "search_only", "Direct company career page index", "cataloged", "generic_browser"),

		// === CANADA (8) ===
		mk("Job Bank Canada", "https://www.jobbank.gc.ca", "Canada", "North America", []string{"Canada", "Government"}, false, false, true, "manual_assisted", "Government of Canada official job bank", "cataloged", "generic_browser"),
		mk("Workopolis", "https://www.workopolis.com", "Canada", "North America", []string{"Canada"}, false, false, true, "search_only", "Canadian job search engine", "cataloged", "generic_browser"),
		mk("Eluta.ca", "https://www.eluta.ca", "Canada", "North America", []string{"Canada"}, false, false, true, "search_only", "Canada's Top 100 Employers index", "cataloged", "generic_browser"),
		mk("Indeed Canada", "https://ca.indeed.com", "Canada", "North America", []string{"Canada"}, true, false, true, "manual_assisted", "Anti-bot protected", "cataloged", "generic_browser"),
		mk("CharityVillage", "https://charityvillage.com", "Canada", "North America", []string{"Canada"}, false, false, true, "manual_assisted", "Canadian non-profit sector", "cataloged", "generic_browser"),
		mk("GC Jobs (Canada Federal)", "https://www.canada.ca/en/services/jobs/opportunities/government.html", "Canada", "North America", []string{"Canada", "Government", "Cybersecurity"}, true, false, true, "requires_auth", "Federal public service", "cataloged", "generic_browser"),
		mk("TechJobs.ca", "https://www.techjobs.ca", "Canada", "North America", []string{"Canada", "Technology"}, false, false, true, "manual_assisted", "Canadian tech listings", "cataloged", "generic_browser"),
		mk("Jobillico", "https://www.jobillico.com", "Canada", "North America", []string{"Canada"}, true, false, true, "manual_assisted", "Canadian bilingual portal", "cataloged", "generic_browser"),

		// === AUSTRALIA & NEW ZEALAND (8) ===
		mk("SEEK Australia", "https://www.seek.com.au", "Australia", "APAC", []string{"Australia", "Technology", "Cybersecurity"}, true, false, true, "requires_auth", "Australia's largest job marketplace", "cataloged", "generic_browser"),
		mk("Workforce Australia", "https://www.workforceaustralia.gov.au", "Australia", "APAC", []string{"Australia", "Government"}, false, false, true, "manual_assisted", "Australian government portal", "cataloged", "generic_browser"),
		mk("APSJobs", "https://www.apsjobs.gov.au", "Australia", "APAC", []string{"Australia", "Government", "Cybersecurity"}, true, false, true, "requires_auth", "Australian Public Service & ASD cyber", "cataloged", "generic_browser"),
		mk("Jora Australia", "https://au.jora.com", "Australia", "APAC", []string{"Australia"}, false, false, true, "search_only", "Australian aggregator", "cataloged", "generic_browser"),
		mk("EthicalJobs Australia", "https://www.ethicaljobs.com.au", "Australia", "APAC", []string{"Australia"}, false, false, true, "manual_assisted", "Community & research jobs", "cataloged", "generic_browser"),
		mk("GradConnection", "https://au.gradconnection.com", "Australia", "APAC", []string{"Australia", "Technology"}, true, false, true, "manual_assisted", "Graduate tech programs", "cataloged", "generic_browser"),
		mk("SEEK New Zealand", "https://www.seek.co.nz", "New Zealand", "APAC", []string{"Australia", "Technology"}, true, false, true, "requires_auth", "New Zealand leading job portal", "cataloged", "generic_browser"),
		mk("Trade Me Jobs", "https://www.trademe.co.nz/a/jobs", "New Zealand", "APAC", []string{"Australia"}, true, false, true, "manual_assisted", "New Zealand listings", "cataloged", "generic_browser"),

		// === AFRICA (10) ===
		mk("Careers24 South Africa", "https://www.careers24.com", "South Africa", "Africa", []string{"Africa", "Technology"}, true, false, true, "manual_assisted", "South African major board", "cataloged", "generic_browser"),
		mk("PNet South Africa", "https://www.pnet.co.za", "South Africa", "Africa", []string{"Africa", "Technology"}, true, false, true, "manual_assisted", "StepStone South Africa portal", "cataloged", "generic_browser"),
		mk("OfferZen", "https://www.offerzen.com", "South Africa", "Africa", []string{"Africa", "Europe", "Technology"}, true, false, true, "requires_auth", "Developer marketplace (ZA & Europe)", "cataloged", "generic_browser"),
		mk("Jobberman Nigeria", "https://www.jobberman.com", "Nigeria", "Africa", []string{"Africa"}, true, false, true, "manual_assisted", "West Africa recruitment portal", "cataloged", "generic_browser"),
		mk("BrighterMonday Kenya", "https://www.brightermonday.co.ke", "Kenya", "Africa", []string{"Africa", "Technology"}, true, false, true, "manual_assisted", "East Africa recruitment portal", "cataloged", "generic_browser"),
		mk("Fuzu", "https://www.fuzu.com", "Kenya", "Africa", []string{"Africa"}, true, false, true, "manual_assisted", "Pan-African career platform", "cataloged", "generic_browser"),
		mk("WUZZUF Egypt", "https://wuzzuf.net", "Egypt", "Africa", []string{"Africa", "Technology"}, true, false, true, "manual_assisted", "MENA & Egypt tech portal", "cataloged", "generic_browser"),
		mk("MyJobMag", "https://www.myjobmag.com", "Nigeria", "Africa", []string{"Africa"}, false, false, true, "manual_assisted", "Pan-African job listings", "cataloged", "generic_browser"),
		mk("Rekrute Morocco", "https://www.rekrute.com", "Morocco", "Africa", []string{"Africa", "Technology"}, true, false, true, "manual_assisted", "North Africa recruitment portal", "cataloged", "generic_browser"),
		mk("JobWebGhana", "https://jobwebghana.com", "Ghana", "Africa", []string{"Africa"}, false, false, true, "manual_assisted", "Ghanaian job directory", "cataloged", "generic_browser"),

		// === REMOTE EMPLOYMENT (14) ===
		mk("We Work Remotely", "https://weworkremotely.com", "Global", "Remote", []string{"Remote", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Curated remote tech & security roles", "cataloged", "generic_browser"),
		mk("FlexJobs", "https://www.flexjobs.com", "Global", "Remote", []string{"Remote", "Global"}, true, false, false, "requires_auth", "Subscription-gated remote listings", "cataloged", "generic_browser"),
		mk("Working Nomads", "https://www.workingnomads.com", "Global", "Remote", []string{"Remote", "Technology"}, false, true, true, "search_only", "Remote aggregator", "cataloged", "generic_browser"),
		mk("Remote.co", "https://remote.co/remote-jobs", "Global", "Remote", []string{"Remote", "Technology"}, false, false, true, "manual_assisted", "Remote company listings", "cataloged", "generic_browser"),
		mk("Himalayas", "https://himalayas.app/jobs", "Global", "Remote", []string{"Remote", "Technology", "Cybersecurity"}, false, true, true, "search_only", "Remote tech board with timezone metadata", "cataloged", "generic_browser"),
		mk("Jobspresso", "https://jobspresso.co", "Global", "Remote", []string{"Remote", "Technology"}, false, false, true, "manual_assisted", "Curated remote jobs", "cataloged", "generic_browser"),
		mk("EuroRemote", "https://euremotejobs.com", "Europe", "Remote", []string{"Remote", "Europe", "Technology"}, false, false, true, "manual_assisted", "European timezone remote jobs", "cataloged", "generic_browser"),
		mk("RemoteRocketship", "https://www.remoterocketship.com", "Global", "Remote", []string{"Remote", "Technology"}, true, false, true, "manual_assisted", "Direct remote career pages", "cataloged", "generic_browser"),
		mk("DailyRemote", "https://dailyremote.com", "Global", "Remote", []string{"Remote"}, false, false, true, "manual_assisted", "Daily remote roles", "cataloged", "generic_browser"),
		mk("JustRemote", "https://justremote.co", "Global", "Remote", []string{"Remote", "Technology"}, false, false, true, "manual_assisted", "Remote tech roles", "cataloged", "generic_browser"),
		mk("NoDesk", "https://nodesk.co/remote-jobs", "Global", "Remote", []string{"Remote", "Technology"}, false, false, true, "manual_assisted", "Remote work directory", "cataloged", "generic_browser"),
		mk("4 Day Week Jobs", "https://4dayweek.io", "Global", "Remote", []string{"Remote", "Technology"}, false, false, true, "manual_assisted", "4-day workweek tech roles", "cataloged", "generic_browser"),
		mk("Dynamite Jobs", "https://dynamitejobs.com", "Global", "Remote", []string{"Remote"}, true, false, true, "manual_assisted", "Vetted remote companies", "cataloged", "generic_browser"),
		mk("SkipTheDrive", "https://www.skipthedrive.com", "Global", "Remote", []string{"Remote"}, false, false, true, "search_only", "Remote aggregator", "cataloged", "generic_browser"),

		// === TECHNOLOGY & CYBERSECURITY SPECIALIST PORTALS (22) ===
		mk("CyberSecurityJobs.com", "https://www.cybersecurityjobs.com", "Global", "Global", []string{"Cybersecurity", "Technology"}, false, false, true, "manual_assisted", "Dedicated cybersecurity & SOC roles", "cataloged", "generic_browser"),
		mk("InfoSec-Jobs.com", "https://infosec-jobs.com", "Global", "Europe", []string{"Cybersecurity", "Remote", "Germany", "United Kingdom"}, false, false, true, "manual_assisted", "Global InfoSec, AppSec, CloudSec & SOC jobs", "cataloged", "generic_browser"),
		mk("CyberSecJobs.com", "https://www.cybersecjobs.com", "United States", "North America", []string{"Cybersecurity"}, true, false, true, "manual_assisted", "Information security career portal", "cataloged", "generic_browser"),
		mk("NinjaJobs", "https://ninjajobs.org", "Global", "Global", []string{"Cybersecurity", "Remote"}, false, false, true, "manual_assisted", "Community-curated InfoSec board", "cataloged", "generic_browser"),
		mk("CyberSN", "https://www.cybersn.com", "United States", "North America", []string{"Cybersecurity"}, true, false, true, "requires_auth", "Cybersecurity talent platform", "cataloged", "generic_browser"),
		mk("Honeypot.io", "https://www.honeypot.io", "Germany", "Europe", []string{"Technology", "Germany", "Netherlands", "Austria"}, true, false, true, "requires_auth", "Reverse-recruitment tech platform in Europe", "cataloged", "generic_browser"),
		mk("Landing.jobs", "https://landing.jobs", "Portugal", "Europe", []string{"Technology", "Europe", "Remote"}, true, false, true, "manual_assisted", "European tech recruitment", "cataloged", "generic_browser"),
		mk("Relocate.me", "https://relocate.me", "Global", "Europe", []string{"Technology", "Germany", "Netherlands", "Visa Sponsorship"}, false, false, true, "manual_assisted", "Verified tech roles with visa & relocation", "cataloged", "generic_browser"),
		mk("WeAreDevelopers Jobs", "https://www.wearedevelopers.com/en/jobs", "Germany", "Europe", []string{"Technology", "Germany", "Austria", "Switzerland"}, true, false, true, "manual_assisted", "European developer & security jobs", "cataloged", "generic_browser"),
		mk("DevITjobs UK", "https://devitjobs.uk", "United Kingdom", "Europe", []string{"Technology", "United Kingdom", "Cybersecurity"}, false, false, true, "manual_assisted", "Transparent UK tech roles", "cataloged", "generic_browser"),
		mk("DevITjobs US", "https://devitjobs.us", "United States", "North America", []string{"Technology", "United States", "Cybersecurity"}, false, false, true, "manual_assisted", "Transparent US tech roles", "cataloged", "generic_browser"),
		mk("TieTalent", "https://tietalent.com", "Switzerland", "Europe", []string{"Technology", "Switzerland", "Germany"}, true, false, true, "requires_auth", "Swiss/EU IT marketplace", "cataloged", "generic_browser"),
		mk("Hacker News Who's Hiring", "https://news.ycombinator.com/jobs", "Global", "Global", []string{"Technology", "Remote", "Cybersecurity"}, false, true, true, "search_only", "Firebase public HN API", "cataloged", "generic_browser"),
		mk("Arc.dev", "https://arc.dev/remote-jobs", "Global", "Remote", []string{"Technology", "Remote"}, true, false, true, "requires_auth", "Remote developer marketplace", "cataloged", "generic_browser"),
		mk("Turing", "https://www.turing.com", "Global", "Remote", []string{"Technology", "Remote"}, true, false, true, "requires_auth", "Vetted engineering network", "cataloged", "generic_browser"),
		mk("Toptal", "https://www.toptal.com", "Global", "Remote", []string{"Technology", "Remote"}, true, false, true, "requires_auth", "Freelance engineering network", "cataloged", "generic_browser"),
		mk("Kube Careers", "https://kube.careers", "Global", "Remote", []string{"Technology", "Cybersecurity", "Remote"}, false, false, true, "manual_assisted", "Kubernetes & Cloud Native DevSecOps roles", "cataloged", "generic_browser"),
		mk("Golang Cafe", "https://golang.cafe", "Global", "Remote", []string{"Technology", "Remote"}, false, false, true, "manual_assisted", "Go engineering roles", "cataloged", "generic_browser"),
		mk("Rust Jobs", "https://rustjobs.dev", "Global", "Remote", []string{"Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Systems & security Rust roles", "cataloged", "generic_browser"),
		mk("AI Jobs", "https://ai-jobs.net", "Global", "Global", []string{"Technology", "Remote"}, false, false, true, "manual_assisted", "AI, ML & AI Security roles", "cataloged", "generic_browser"),
		mk("SANS Cyber Talent", "https://www.sans.org/cyber-security-jobs", "Global", "Global", []string{"Cybersecurity"}, false, false, true, "manual_assisted", "SANS cybersecurity job board", "cataloged", "generic_browser"),
		mk("ISC2 Career Center", "https://careers.isc2.org", "Global", "Global", []string{"Cybersecurity"}, true, false, true, "manual_assisted", "CISSP/CCSP cybersecurity career portal", "cataloged", "generic_browser"),

		// === GOVERNMENT, INTERNATIONAL ORGS & UNIVERSITY/RESEARCH (24) ===
		mk("UN Careers", "https://careers.un.org", "Global", "Global", []string{"Government", "Global", "Cybersecurity"}, true, false, true, "requires_auth", "United Nations Inspira portal", "cataloged", "generic_browser"),
		mk("UNjobs", "https://unjobs.org", "Global", "Global", []string{"Government", "Global"}, false, false, true, "search_only", "International organizations aggregator", "cataloged", "generic_browser"),
		mk("NATO Careers", "https://www.nato.int/cps/en/natohq/recruitment.htm", "Belgium", "Europe", []string{"Government", "Cybersecurity"}, true, false, true, "requires_auth", "NATO & NCIA cybersecurity careers", "cataloged", "generic_browser"),
		mk("ENISA Careers", "https://www.enisa.europa.eu/recruitment", "Greece", "Europe", []string{"Government", "Cybersecurity"}, true, false, true, "manual_assisted", "EU Agency for Cybersecurity", "cataloged", "generic_browser"),
		mk("Europol Careers", "https://www.europol.europa.eu/careers-procurement", "Netherlands", "Europe", []string{"Government", "Cybersecurity"}, true, false, true, "requires_auth", "European Cybercrime Centre (EC3)", "cataloged", "generic_browser"),
		mk("ESA Careers", "https://jobs.esa.int", "Europe", "Europe", []string{"Government", "University", "Cybersecurity"}, true, false, true, "requires_auth", "European Space Agency", "cataloged", "generic_browser"),
		mk("CERN Careers", "https://careers.cern", "Switzerland", "Europe", []string{"University", "Technology", "Cybersecurity"}, false, true, true, "manual_assisted", "CERN SmartRecruiters-hosted careers", "cataloged", "smartrecruiters"),
		mk("EURAXESS", "https://euraxess.ec.europa.eu/jobs", "Europe", "Europe", []string{"University", "Europe"}, false, false, true, "manual_assisted", "European Commission researcher mobility", "cataloged", "generic_browser"),
		mk("AcademicPositions", "https://academicpositions.com", "Europe", "Global", []string{"University", "Europe", "Germany"}, false, false, true, "manual_assisted", "European & global academic careers", "cataloged", "generic_browser"),
		mk("HigherEdJobs", "https://www.higheredjobs.com", "United States", "North America", []string{"University", "United States"}, false, false, true, "manual_assisted", "University IT & research jobs", "cataloged", "generic_browser"),
		mk("Times Higher Education Jobs", "https://www.timeshighereducation.com/unijobs", "Global", "Global", []string{"University", "United Kingdom"}, false, false, true, "manual_assisted", "Global university jobs", "cataloged", "generic_browser"),
		mk("Nature Careers", "https://www.nature.com/naturecareers", "Global", "Global", []string{"University", "Global"}, false, false, true, "manual_assisted", "Scientific & computational research jobs", "cataloged", "generic_browser"),
		mk("Science Careers", "https://jobs.sciencecareers.org", "Global", "Global", []string{"University", "Global"}, false, false, true, "manual_assisted", "AAAS research careers", "cataloged", "generic_browser"),
		mk("Fraunhofer-Gesellschaft Careers", "https://jobs.fraunhofer.de", "Germany", "DACH", []string{"University", "Germany", "Cybersecurity"}, false, false, true, "manual_assisted", "Fraunhofer AISEC & applied research", "cataloged", "generic_browser"),
		mk("Max Planck Society Careers", "https://www.mpg.de/jobboard", "Germany", "DACH", []string{"University", "Germany"}, false, false, true, "manual_assisted", "Max Planck institutes (incl. MPI-SP)", "cataloged", "generic_browser"),
		mk("Helmholtz Association Jobs", "https://www.helmholtz.de/en/jobs-talent", "Germany", "DACH", []string{"University", "Germany", "Cybersecurity"}, false, false, true, "manual_assisted", "CISPA & Helmholtz research centers", "cataloged", "generic_browser"),
		mk("OECD Careers", "https://www.oecd.org/careers", "France", "Europe", []string{"Government", "Global"}, true, false, true, "requires_auth", "OECD Paris & international roles", "cataloged", "generic_browser"),
		mk("World Bank Careers", "https://www.worldbank.org/en/about/careers", "Global", "Global", []string{"Government", "Global"}, true, false, true, "requires_auth", "World Bank Group", "cataloged", "generic_browser"),
		mk("ECB Careers", "https://talent.ecb.europa.eu", "Germany", "Europe", []string{"Government", "Germany", "Cybersecurity"}, true, false, true, "requires_auth", "European Central Bank Frankfurt", "cataloged", "generic_browser"),
		mk("BIS Careers", "https://www.bis.org/careers", "Switzerland", "Europe", []string{"Government", "Switzerland", "Cybersecurity"}, true, false, true, "manual_assisted", "Bank for International Settlements Basel", "cataloged", "generic_browser"),
		mk("IEEE Job Site", "https://jobs.ieee.org", "Global", "Global", []string{"Technology", "University", "Cybersecurity"}, false, false, true, "manual_assisted", "Engineering & security careers", "cataloged", "generic_browser"),
		mk("ACM Career Center", "https://jobs.acm.org", "Global", "Global", []string{"Technology", "University"}, false, false, true, "manual_assisted", "Computing research & engineering", "cataloged", "generic_browser"),
		mk("ResearchGate Jobs", "https://www.researchgate.net/jobs", "Global", "Europe", []string{"University", "Germany"}, true, false, true, "manual_assisted", "Research & scientific engineering", "cataloged", "generic_browser"),
		mk("Intergovernmental & ReliefWeb Jobs", "https://reliefweb.int/jobs", "Global", "Global", []string{"Government", "Global"}, false, true, true, "search_only", "Public ReliefWeb API", "cataloged", "generic_browser"),

		// === ADDITIONAL EUROPEAN, GLOBAL & DIRECT EMPLOYER ATS BOARDS (25 -> Total 211!) ===
		mk("InfoJobs Spain", "https://www.infojobs.net", "Spain", "Europe", []string{"Europe"}, true, false, true, "requires_auth", "Spain's leading job board", "cataloged", "generic_browser"),
		mk("Tecnoempleo Spain", "https://www.tecnoempleo.com", "Spain", "Europe", []string{"Europe", "Technology", "Cybersecurity"}, true, false, true, "manual_assisted", "Spanish tech & security board", "cataloged", "generic_browser"),
		mk("InfoJobs Italy", "https://www.infojobs.it", "Italy", "Europe", []string{"Europe"}, true, false, true, "requires_auth", "Italian job portal", "cataloged", "generic_browser"),
		mk("IPerJobs / Subito Lavoro", "https://www.subito.it/annunci-italia/vendita/offerte-lavoro", "Italy", "Europe", []string{"Europe"}, false, false, true, "manual_assisted", "Italian listings", "cataloged", "generic_browser"),
		mk("IrishJobs.ie", "https://www.irishjobs.ie", "Ireland", "Europe", []string{"Europe", "Technology"}, true, false, true, "manual_assisted", "Ireland StepStone network", "cataloged", "generic_browser"),
		mk("Jobs.ie", "https://www.jobs.ie", "Ireland", "Europe", []string{"Europe"}, true, false, true, "manual_assisted", "Irish careers portal", "cataloged", "generic_browser"),
		mk("Jobs.cz", "https://www.jobs.cz", "Czechia", "Europe", []string{"Europe", "Technology"}, true, false, true, "manual_assisted", "Czech leading portal", "cataloged", "generic_browser"),
		mk("StartupJobs.cz", "https://www.startupjobs.cz", "Czechia", "Europe", []string{"Europe", "Technology"}, false, false, true, "manual_assisted", "Czech startup & tech jobs", "cataloged", "generic_browser"),
		mk("Profesia.sk", "https://www.profesia.sk", "Slovakia", "Europe", []string{"Europe"}, true, false, true, "manual_assisted", "Slovakia leading portal", "cataloged", "generic_browser"),
		mk("Profession.hu", "https://www.profession.hu", "Hungary", "Europe", []string{"Europe"}, true, false, true, "manual_assisted", "Hungary leading portal", "cataloged", "generic_browser"),
		mk("eJobs Romania", "https://www.ejobs.ro", "Romania", "Europe", []string{"Europe", "Technology"}, true, false, true, "manual_assisted", "Romania leading portal", "cataloged", "generic_browser"),
		mk("BestJobs Romania", "https://www.bestjobs.eu", "Romania", "Europe", []string{"Europe", "Technology"}, true, false, true, "manual_assisted", "Romania & EU careers", "cataloged", "generic_browser"),
		mk("Dev.bg", "https://dev.bg", "Bulgaria", "Europe", []string{"Europe", "Technology", "Cybersecurity"}, false, false, true, "manual_assisted", "Bulgarian tech & security board", "cataloged", "generic_browser"),
		mk("ITJobs Portugal", "https://www.itjobs.pt", "Portugal", "Europe", []string{"Europe", "Technology"}, false, true, true, "manual_assisted", "Portuguese tech job board", "cataloged", "generic_browser"),
		mk("Kariera Greece", "https://www.kariera.gr", "Greece", "Europe", []string{"Europe"}, true, false, true, "manual_assisted", "Greek recruitment portal", "cataloged", "generic_browser"),
		mk("CV-Online Baltics", "https://www.cv.ee", "Estonia", "Europe", []string{"Europe", "Technology"}, true, false, true, "manual_assisted", "Estonia/Baltics tech & cyber board", "cataloged", "generic_browser"),
		mk("MeetFrank", "https://meetfrank.com", "Estonia", "Europe", []string{"Europe", "Technology", "Remote"}, true, false, false, "requires_auth", "App-based European tech matching", "cataloged", "generic_browser"),
		mk("Breezy HR Career Pages", "https://breezy.hr", "Global", "Global", []string{"Global", "Technology"}, false, false, true, "fully_supported", "Standard employer ATS pages", "cataloged", "generic_browser"),
		mk("Personio Career Pages", "https://www.personio.com", "Germany", "Europe", []string{"Germany", "Europe", "Technology"}, false, false, true, "fully_supported", "Widely used DACH/EU employer ATS pages", "active", "generic_browser"),
		mk("Recruitee Career Pages", "https://recruitee.com", "Netherlands", "Europe", []string{"Netherlands", "Europe", "Technology"}, false, false, true, "fully_supported", "European employer career boards", "cataloged", "generic_browser"),
		mk("Teamtailor Career Pages", "https://www.teamtailor.com", "Sweden", "Europe", []string{"Nordics", "Europe", "Technology"}, false, false, true, "fully_supported", "Nordic & EU employer career boards", "cataloged", "generic_browser"),
		mk("Workday Employer Portals", "https://www.myworkdayjobs.com", "Global", "Global", []string{"Global", "Germany", "United States"}, true, false, true, "requires_auth", "Per-employer account registration required", "cataloged", "generic_browser"),
		mk("SAP SuccessFactors Portals", "https://www.sap.com/products/hcm.html", "Germany", "Global", []string{"Germany", "Global"}, true, false, true, "requires_auth", "Enterprise ATS requiring account", "cataloged", "generic_browser"),
		mk("Bayt MENA", "https://www.bayt.com", "UAE", "EMEA", []string{"Global", "Technology"}, true, false, true, "requires_auth", "Middle East & Gulf job portal", "cataloged", "generic_browser"),
		mk("Naukri India", "https://www.naukri.com", "India", "APAC", []string{"Global", "Technology"}, true, false, true, "requires_auth", "India's largest job portal", "cataloged", "generic_browser"),

		// === LIVE DIRECT ATS AGGREGATORS (EU / US / UK / TURKIYE) ===
		mk("Platsbanken Sweden Official API", "https://arbetsformedlingen.se/platsbanken", "Sweden", "Nordics", []string{"Sweden", "Europe", "Technology", "All Jobs"}, false, true, true, "fully_supported", "Official Swedish Public Employment Service open JobSearch API", "active", "platsbanken"),
		mk("US Ashby Tech Careers (22 Direct Boards)", "https://jobs.ashbyhq.com/us", "United States", "North America", []string{"United States", "Technology", "AI", "Startups"}, false, true, true, "fully_supported", "22 live zero-OTP US Ashby direct ATS boards (3,100+ roles)", "active", "us_ashby"),
		mk("US Greenhouse Tech Careers (25 Direct Boards)", "https://boards.greenhouse.io/us", "United States", "North America", []string{"United States", "Technology", "Cybersecurity"}, false, true, true, "fully_supported", "25 live US Greenhouse tech boards (9,000+ roles)", "active", "us_greenhouse"),
		mk("UK Ashby Tech Careers (24 Direct Boards)", "https://jobs.ashbyhq.com/uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology", "Fintech", "AI"}, false, true, true, "fully_supported", "24 live UK Ashby direct ATS boards (750+ roles)", "active", "uk_ashby"),
		mk("UK Greenhouse Tech Careers (9 Direct Boards)", "https://boards.greenhouse.io/uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology", "Fintech"}, false, true, true, "fully_supported", "9 live UK Greenhouse direct ATS boards (540+ roles)", "active", "uk_greenhouse"),
		mk("Turkiye Direct ATS (All Open Jobs)", "https://jobs.smartrecruiters.com/?location=Turkey", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "Technology", "Warehouse", "Operations"}, false, true, true, "fully_supported", "Live Turkiye SmartRecruiters, Remotive, Ashby & Greenhouse EMEA/TR feed", "active", "tr_direct"),

		// === UNITED STATES PORTALS & DIRECT ATS BOARDS (48) ===
		mk("Indeed United States", "https://www.indeed.com", "United States", "North America", []string{"United States", "General", "Technology"}, false, false, true, "fully_supported", "Major US general & IT job board", "active", "generic_browser"),
		mk("LinkedIn Jobs United States", "https://www.linkedin.com/jobs", "United States", "North America", []string{"United States", "General", "Technology"}, true, false, true, "requires_auth", "Major US professional job board (connect via /browser)", "active", "generic_browser"),
		mk("Dice Tech Jobs US", "https://www.dice.com", "United States", "North America", []string{"United States", "Technology", "Cybersecurity"}, false, false, true, "fully_supported", "US IT & engineering career board", "active", "generic_browser"),
		mk("Built In US Tech", "https://builtin.com/jobs", "United States", "North America", []string{"United States", "Technology", "Startups"}, false, false, true, "fully_supported", "US tech hubs & startup job board", "active", "generic_browser"),
		mk("Wellfound (AngelList Talent US)", "https://wellfound.com/jobs", "United States", "North America", []string{"United States", "Startups", "Technology"}, true, false, true, "fully_supported", "US startup jobs platform", "active", "generic_browser"),
		mk("USAJobs (US Federal IT Careers)", "https://www.usajobs.gov", "United States", "North America", []string{"United States", "Government", "Technology"}, true, false, true, "requires_auth", "Official US federal government jobs", "active", "generic_browser"),
		mk("ZipRecruiter US", "https://www.ziprecruiter.com", "United States", "North America", []string{"United States", "General", "Technology"}, false, false, true, "fully_supported", "Major US job board", "active", "generic_browser"),
		mk("Glassdoor US Jobs", "https://www.glassdoor.com/Job/index.htm", "United States", "North America", []string{"United States", "General", "Technology"}, true, false, true, "fully_supported", "US jobs & employer reviews", "active", "generic_browser"),
		mk("SimplyHired US", "https://www.simplyhired.com", "United States", "North America", []string{"United States", "General"}, false, false, true, "fully_supported", "US job search aggregator", "active", "generic_browser"),
		mk("Monster US", "https://www.monster.com", "United States", "North America", []string{"United States", "General"}, false, false, true, "fully_supported", "US general job board", "active", "generic_browser"),
		mk("CareerBuilder US", "https://www.careerbuilder.com", "United States", "North America", []string{"United States", "General"}, false, false, true, "fully_supported", "US general job board", "active", "generic_browser"),
		mk("We Work Remotely (US Remote IT)", "https://weworkremotely.com", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, false, true, "fully_supported", "Remote tech & engineering board", "active", "generic_browser"),
		mk("FlexJobs US", "https://www.flexjobs.com", "United States", "North America", []string{"United States", "Remote", "Technology"}, true, false, true, "fully_supported", "Remote & flexible jobs", "active", "generic_browser"),
		mk("Remote.co IT Jobs", "https://remote.co/remote-jobs/it/", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, false, true, "fully_supported", "Remote IT job board", "active", "generic_browser"),
		mk("Welcome to the Jungle US (Otta)", "https://www.welcometothejungle.com/en", "United States", "North America", []string{"United States", "Startups", "Technology"}, false, false, true, "fully_supported", "Curated tech & startup roles", "active", "generic_browser"),
		mk("Levels.fyi Jobs US", "https://www.levels.fyi/jobs", "United States", "North America", []string{"United States", "Technology"}, false, false, true, "fully_supported", "Tech & engineering roles with compensation", "active", "generic_browser"),
		mk("CyberSecJobs US", "https://www.cybersecjobs.com", "United States", "North America", []string{"United States", "Cybersecurity"}, false, false, true, "fully_supported", "US cybersecurity specialist board", "active", "generic_browser"),
		mk("ClearanceJobs US", "https://www.clearancejobs.com", "United States", "North America", []string{"United States", "Cybersecurity", "Government"}, true, false, true, "fully_supported", "US security-cleared tech jobs", "active", "generic_browser"),
		mk("TechFetch US", "https://www.techfetch.com", "United States", "North America", []string{"United States", "Technology"}, false, false, true, "fully_supported", "US IT contract & full-time jobs", "active", "generic_browser"),
		mk("Himalayas US Remote Tech", "https://himalayas.app/jobs", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, false, true, "fully_supported", "Remote tech & engineering jobs", "active", "generic_browser"),
		mk("Jobicy US Remote Tech", "https://jobicy.com", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, false, true, "fully_supported", "Remote tech jobs", "active", "generic_browser"),
		mk("The Muse Tech US", "https://www.themuse.com/jobs", "United States", "North America", []string{"United States", "General", "Technology"}, false, false, true, "fully_supported", "US employer career profiles & jobs", "active", "generic_browser"),
		mk("Arc.dev Remote Developers US", "https://arc.dev/remote-jobs", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, false, true, "fully_supported", "Remote software engineering jobs", "active", "generic_browser"),
		mk("TrueUp Tech Jobs US", "https://www.trueup.io/jobs", "United States", "North America", []string{"United States", "Technology", "AI"}, false, false, true, "fully_supported", "US high-growth tech jobs", "active", "generic_browser"),
		mk("InfoSec-Jobs US", "https://infosec-jobs.com", "United States", "North America", []string{"United States", "Cybersecurity"}, false, false, true, "fully_supported", "Cybersecurity & InfoSec board", "active", "generic_browser"),
		mk("OpenAI Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/openai", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Snowflake Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/snowflake", "United States", "North America", []string{"United States", "Cloud", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Harvey AI Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/harvey", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Ramp Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/ramp", "United States", "North America", []string{"United States", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Notion Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/notion", "United States", "North America", []string{"United States", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Perplexity Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/perplexity", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Plaid Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/plaid", "United States", "North America", []string{"United States", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Cohere Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/cohere", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("ElevenLabs Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/elevenlabs", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("LangChain Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/langchain", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Cursor Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/cursor", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Supabase Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/supabase", "United States", "North America", []string{"United States", "Cloud", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Benchling Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/benchling", "United States", "North America", []string{"United States", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Vanta Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/vanta", "United States", "North America", []string{"United States", "Cybersecurity", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Modal Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/modal", "United States", "North America", []string{"United States", "Cloud", "AI"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Render Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/render", "United States", "North America", []string{"United States", "Cloud", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Replit Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/replit", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Linear Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/linear", "United States", "North America", []string{"United States", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("PostHog Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/posthog", "United States", "North America", []string{"United States", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Zapier Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/zapier", "United States", "North America", []string{"United States", "Remote", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Pinecone Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/pinecone", "United States", "North America", []string{"United States", "AI", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),
		mk("Neon Careers (US Ashby Direct)", "https://jobs.ashbyhq.com/neon", "United States", "North America", []string{"United States", "Cloud", "Technology"}, false, true, true, "fully_supported", "Direct Ashby ATS board", "active", "us_ashby"),

		// === UNITED KINGDOM PORTALS & DIRECT ATS BOARDS (46) ===
		mk("Reed.co.uk UK Jobs", "https://www.reed.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, false, false, true, "fully_supported", "Leading UK general & IT job board", "active", "generic_browser"),
		mk("Totaljobs UK", "https://www.totaljobs.com", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, false, false, true, "fully_supported", "Major UK job board", "active", "generic_browser"),
		mk("CWJobs UK IT & Tech", "https://www.cwjobs.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology", "Cybersecurity"}, false, false, true, "fully_supported", "UK specialist IT & tech job board", "active", "generic_browser"),
		mk("CV-Library UK", "https://www.cv-library.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, false, false, true, "fully_supported", "Major UK CV & job portal", "active", "generic_browser"),
		mk("Indeed United Kingdom", "https://uk.indeed.com", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, false, false, true, "fully_supported", "UK job search engine", "active", "generic_browser"),
		mk("Adzuna UK", "https://www.adzuna.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "General"}, false, false, true, "fully_supported", "UK job aggregator", "active", "generic_browser"),
		mk("Monster UK", "https://www.monster.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "General"}, false, false, true, "fully_supported", "UK general job board", "active", "generic_browser"),
		mk("Glassdoor UK Jobs", "https://www.glassdoor.co.uk/Job/index.htm", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, true, false, true, "fully_supported", "UK jobs & employer reviews", "active", "generic_browser"),
		mk("LinkedIn Jobs United Kingdom", "https://uk.linkedin.com/jobs", "United Kingdom", "Europe", []string{"United Kingdom", "General", "Technology"}, true, false, true, "requires_auth", "UK LinkedIn jobs (connect via /browser)", "active", "generic_browser"),
		mk("Welcome to the Jungle UK (Otta)", "https://www.welcometothejungle.com/en/pages/uk-jobs", "United Kingdom", "Europe", []string{"United Kingdom", "Startups", "Technology"}, false, false, true, "fully_supported", "UK startup & tech roles", "active", "generic_browser"),
		mk("UK Civil Service Jobs (Digital & IT)", "https://www.civilservicejobs.service.gov.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Government", "Technology"}, true, false, true, "requires_auth", "Official UK Civil Service careers", "active", "generic_browser"),
		mk("NHS Jobs UK (IT & Digital)", "https://www.jobs.nhs.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Healthcare", "Technology"}, true, false, true, "requires_auth", "Official NHS UK careers", "active", "generic_browser"),
		mk("The Guardian Jobs UK Tech", "https://jobs.theguardian.com/jobs/technology/", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, false, true, "fully_supported", "UK tech & media roles", "active", "generic_browser"),
		mk("WorkInStartups UK", "https://workinstartups.com", "United Kingdom", "Europe", []string{"United Kingdom", "Startups", "Technology"}, false, false, true, "fully_supported", "London & UK startup board", "active", "generic_browser"),
		mk("Cord UK Tech Jobs", "https://cord.co", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, true, false, true, "fully_supported", "UK direct-to-hiring-manager tech platform", "active", "generic_browser"),
		mk("Hackajob UK", "https://hackajob.com", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, true, false, true, "fully_supported", "UK tech talent marketplace", "active", "generic_browser"),
		mk("Escape the City UK", "https://www.escapethecity.org/jobs", "United Kingdom", "Europe", []string{"United Kingdom", "Startups"}, false, false, true, "fully_supported", "UK startup & purpose-driven jobs", "active", "generic_browser"),
		mk("Find a Job UK (GOV.UK)", "https://findajob.dwp.gov.uk", "United Kingdom", "Europe", []string{"United Kingdom", "General"}, false, false, true, "fully_supported", "Official UK DWP job portal", "active", "generic_browser"),
		mk("ITJobsWatch UK", "https://www.itjobswatch.co.uk", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, false, true, "fully_supported", "UK IT job market tracker", "active", "generic_browser"),
		mk("s1jobs Scotland IT", "https://www.s1jobs.com/jobs/it-telecommunications/", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, false, true, "fully_supported", "Scotland IT & telecoms board", "active", "generic_browser"),
		mk("NIJobs Northern Ireland IT", "https://www.nijobs.com/it-jobs", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, false, true, "fully_supported", "Northern Ireland IT job board", "active", "generic_browser"),
		mk("Deliveroo Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/deliveroo", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("OakNorth Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/oaknorth", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Synthesia Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/synthesia", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Wayve Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/wayve", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Multiverse Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/multiverse", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Marshmallow Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/marshmallow", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Zilch Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/zilch", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("incident.io Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/incident", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Attio Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/attio", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Plain Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/plain", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Beamery Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/beamery", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Paddle Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/paddle", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Funding Circle Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/fundingcircle", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Quantexa Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/quantexa", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Faculty AI Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/faculty", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Improbable Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/improbable", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Carwow Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/carwow", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Trainline Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/trainline", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Causaly Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/causaly", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Granola Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/granola", "United Kingdom", "Europe", []string{"United Kingdom", "AI", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Resend Careers (UK Ashby Direct)", "https://jobs.ashbyhq.com/resend", "United Kingdom", "Europe", []string{"United Kingdom", "Technology"}, false, true, true, "fully_supported", "Direct UK Ashby ATS board", "active", "uk_ashby"),
		mk("Monzo Careers (UK Greenhouse Direct)", "https://boards.greenhouse.io/monzo", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Greenhouse ATS board", "active", "uk_greenhouse"),
		mk("GoCardless Careers (UK Greenhouse Direct)", "https://boards.greenhouse.io/gocardless", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Greenhouse ATS board", "active", "uk_greenhouse"),
		mk("Tide Careers (UK Greenhouse Direct)", "https://boards.greenhouse.io/tide", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Greenhouse ATS board", "active", "uk_greenhouse"),
		mk("SumUp Careers (UK Greenhouse Direct)", "https://boards.greenhouse.io/sumup", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Greenhouse ATS board", "active", "uk_greenhouse"),
		mk("Form3 Careers (UK Greenhouse Direct)", "https://boards.greenhouse.io/form3", "United Kingdom", "Europe", []string{"United Kingdom", "Fintech", "Technology"}, false, true, true, "fully_supported", "Direct UK Greenhouse ATS board", "active", "uk_greenhouse"),

		// === TURKIYE / ISTANBUL ALL-JOBS, WAREHOUSE, UNIVERSITY & TECH PORTALS (38) ===
		mk("Kariyer.net Turkiye", "https://www.kariyer.net/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "General", "Technology"}, true, false, true, "requires_auth", "Turkiye's largest job board (connect session in /browser)", "active", "generic_browser"),
		mk("Kariyer.net Turkiye Warehouse & Logistics (Depo)", "https://www.kariyer.net/is-ilanlari/depo+elemani", "Turkiye", "EMEA", []string{"Turkiye", "Warehouse", "Logistics"}, true, false, true, "requires_auth", "Turkiye warehouse & logistics listings on Kariyer.net", "active", "generic_browser"),
		mk("Yenibiris Turkiye", "https://www.yenibiris.com/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "General"}, true, false, true, "requires_auth", "Major Turkish corporate & general job portal", "active", "generic_browser"),
		mk("Secretcv Turkiye", "https://www.secretcv.com/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "General"}, true, false, true, "requires_auth", "Established Turkish multi-industry job board", "active", "generic_browser"),
		mk("Eleman.net Turkiye", "https://www.eleman.net/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "Operations", "Warehouse"}, true, false, true, "fully_supported", "Turkiye operations, retail, warehouse & general jobs", "active", "generic_browser"),
		mk("Eleman.net Turkiye Warehouse & Logistics (Depo)", "https://www.eleman.net/is-ilanlari/depo-elemani", "Turkiye", "EMEA", []string{"Turkiye", "Warehouse", "Logistics"}, true, false, true, "fully_supported", "Turkiye warehouse & depot roles on Eleman.net", "active", "generic_browser"),
		mk("Isin Olsun Turkiye", "https://isinolsun.com/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "Operations"}, true, false, true, "fully_supported", "Fast-apply Turkish local & operations jobs", "active", "generic_browser"),
		mk("Isin Olsun Turkiye Warehouse & Operations", "https://isinolsun.com/is-ilanlari/depo-elemani-is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "Warehouse", "Operations"}, true, false, true, "fully_supported", "Turkish warehouse & logistics jobs", "active", "generic_browser"),
		mk("ISKUR Turkiye (State Employment)", "https://esube.iskur.gov.tr/Istihdam/AcikIsIlanAra.aspx", "Turkiye", "EMEA", []string{"Turkiye", "Government", "All Jobs"}, true, false, true, "requires_auth", "Official Turkish state employment agency", "active", "generic_browser"),
		mk("Indeed Turkiye", "https://tr.indeed.com", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "General"}, false, false, true, "fully_supported", "Indeed Turkiye job aggregator", "active", "generic_browser"),
		mk("LinkedIn Jobs Turkiye", "https://tr.linkedin.com/jobs", "Turkiye", "EMEA", []string{"Turkiye", "General", "International", "Technology"}, true, false, true, "requires_auth", "International & English-speaking jobs in Istanbul/Turkiye", "active", "generic_browser"),
		mk("Glassdoor Turkiye", "https://www.glassdoor.com/Job/turkey-jobs-SRCH_IL.0,6_IN238.htm", "Turkiye", "EMEA", []string{"Turkiye", "General", "International"}, true, false, true, "fully_supported", "Turkiye job listings & reviews", "active", "generic_browser"),
		mk("Jooble Turkiye", "https://tr.jooble.org", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs"}, false, false, true, "fully_supported", "Turkiye job aggregator", "active", "generic_browser"),
		mk("Elemanonline Turkiye", "https://www.elemanonline.com.tr/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs", "Operations"}, false, false, true, "fully_supported", "Turkish general & SME job board", "active", "generic_browser"),
		mk("Kariyer.im Turkiye", "https://www.kariyer.im", "Turkiye", "EMEA", []string{"Turkiye", "All Jobs"}, false, false, true, "fully_supported", "Turkish job portal", "active", "generic_browser"),
		mk("Toptalent.co Turkiye", "https://toptalent.co/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "Corporate", "University"}, true, false, true, "fully_supported", "Turkish corporate & graduate jobs", "active", "generic_browser"),
		mk("Youthall Turkiye (University & Early Career)", "https://www.youthall.com/tr/jobs/", "Turkiye", "EMEA", []string{"Turkiye", "University", "All Jobs"}, true, false, true, "requires_auth", "Leading Turkish university student & graduate career platform", "active", "generic_browser"),
		mk("Jobs in Istanbul (English-Speaking)", "https://jobsinistanbul.com", "Turkiye", "EMEA", []string{"Turkiye", "International", "All Jobs"}, false, false, true, "fully_supported", "English-speaking & international roles in Istanbul", "active", "generic_browser"),
		mk("Techcareer.net Turkiye", "https://www.techcareer.net/jobs", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Digital"}, true, false, true, "requires_auth", "Turkish tech job board (Kariyer.net login required — connect session in /browser)", "active", "generic_browser"),
		mk("Coderspace Turkiye", "https://coderspace.io/is-ilanlari", "Turkiye", "EMEA", []string{"Turkiye", "Technology"}, true, false, true, "requires_auth", "Turkish software & tech talent platform", "active", "generic_browser"),
		mk("Hirify Turkiye", "https://hirify.me", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Startups"}, false, false, true, "fully_supported", "Turkish remote & startup tech aggregator", "active", "generic_browser"),
		mk("StartupCentrum Turkiye", "https://startupcentrum.com/jobs", "Turkiye", "EMEA", []string{"Turkiye", "Startups", "All Jobs"}, false, false, true, "fully_supported", "Turkish startup ecosystem jobs", "active", "generic_browser"),
		mk("Built In Istanbul", "https://builtin.com/jobs/istanbul", "Turkiye", "EMEA", []string{"Turkiye", "Startups", "Technology"}, false, false, true, "fully_supported", "Istanbul tech & startup roles", "active", "generic_browser"),
		mk("Unisbul Turkiye (Student & Part-Time)", "https://www.unisbul.com", "Turkiye", "EMEA", []string{"Turkiye", "University", "Part-Time"}, true, false, true, "fully_supported", "Turkish university student & part-time jobs", "active", "generic_browser"),
		mk("MeetFrank Turkiye", "https://meetfrank.com/jobs/turkey", "Turkiye", "EMEA", []string{"Turkiye", "Startups", "Technology"}, true, false, true, "fully_supported", "Istanbul startup jobs with salary transparency", "active", "generic_browser"),
		mk("Wellfound Istanbul Startups", "https://wellfound.com/location/istanbul", "Turkiye", "EMEA", []string{"Turkiye", "Startups", "International"}, true, false, true, "fully_supported", "English-speaking Istanbul startup roles", "active", "generic_browser"),
		mk("Bosch Turkiye Careers (SmartRecruiters)", "https://jobs.smartrecruiters.com/BoschGroup?location=Turkey", "Turkiye", "EMEA", []string{"Turkiye", "Engineering", "Operations", "All Jobs"}, false, true, true, "fully_supported", "Direct SmartRecruiters Turkiye board", "active", "tr_direct"),
		mk("Avery Dennison Turkiye Careers (SmartRecruiters)", "https://jobs.smartrecruiters.com/AveryDennison?location=Turkey", "Turkiye", "EMEA", []string{"Turkiye", "Operations", "Logistics", "All Jobs"}, false, true, true, "fully_supported", "Direct SmartRecruiters Turkiye board", "active", "tr_direct"),
		mk("Eurofins Turkiye Careers (SmartRecruiters)", "https://jobs.smartrecruiters.com/Eurofins?location=Turkey", "Turkiye", "EMEA", []string{"Turkiye", "Operations", "Technology", "All Jobs"}, false, true, true, "fully_supported", "Direct SmartRecruiters Turkiye board", "active", "tr_direct"),
		mk("Insider Turkiye Careers", "https://useinsider.com/careers/", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Startups"}, false, false, true, "fully_supported", "Istanbul global SaaS unicorn careers", "active", "generic_browser"),
		mk("Trendyol Turkiye Careers", "https://careers.trendyol.com", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Logistics", "Operations"}, false, false, true, "fully_supported", "Turkiye leading e-commerce & logistics employer", "active", "generic_browser"),
		mk("Hepsiburada Turkiye Careers", "https://www.hepsiburada.com", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Logistics", "Operations"}, false, false, true, "fully_supported", "Major Turkish e-commerce & warehouse employer", "active", "generic_browser"),
		mk("Getir Turkiye Careers", "https://getir.com", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Logistics", "Warehouse"}, false, false, true, "fully_supported", "Istanbul delivery, warehouse & tech employer", "active", "generic_browser"),
		mk("Turkcell Kariyerim", "https://www.turkcell.com.tr/tr/hakkimizda/insan-kaynaklari", "Turkiye", "EMEA", []string{"Turkiye", "Technology", "Telecom"}, true, false, true, "fully_supported", "Turkiye telecom & digital careers", "active", "generic_browser"),
		mk("Koc Kariyerim (Koc Holding Turkiye)", "https://www.kockariyerim.com", "Turkiye", "EMEA", []string{"Turkiye", "Corporate", "All Jobs"}, true, false, true, "requires_auth", "Koc Group Turkiye careers portal", "active", "generic_browser"),
		mk("Sabanci Holding Turkiye Careers", "https://www.sabanci.com", "Turkiye", "EMEA", []string{"Turkiye", "Corporate", "All Jobs"}, false, false, true, "fully_supported", "Sabanci Group Turkiye careers", "active", "generic_browser"),
		mk("Turkish Airlines Careers (THY)", "https://careers.turkishairlines.com", "Turkiye", "EMEA", []string{"Turkiye", "Aviation", "Operations", "Technology"}, true, false, true, "requires_auth", "Turkish Airlines Istanbul careers", "active", "generic_browser"),
		mk("Local Mock Employer Test Portal", "http://127.0.0.1:9388/mock-employer", "Germany", "TestLab", []string{"Cybersecurity", "Germany", "TestLab"}, false, true, true, "fully_supported", "Local sandbox employer career & multi-step application portal for automated verification", "active", "mock_test"),
	}
}
