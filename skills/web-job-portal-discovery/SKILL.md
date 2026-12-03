---
name: web-job-portal-discovery
description: Open-web live job & portal discovery skill inspired by VoltAgent awesome-agent-skills (SerpApi/Brave/Crawlbase patterns). Searches the live web for direct ATS postings and regional employer career portals for ANY country without being limited to seeded database portals.
license: MIT
metadata:
  author: jobtex-voltagent-suite
  version: "1.0.0"
  category: discovery
---

# Open-Web Job & Portal Discovery Skill

## Purpose
Never limit job discovery to only the job portals seeded in PostgreSQL. For any target country (e.g., Canada, Germany, United States, Netherlands, Greece, or any market worldwide), actively search the live web to uncover:
1. **Direct ATS job postings** (`jobs.ashbyhq.com`, `job-boards.greenhouse.io`, `boards.greenhouse.io`, `jobs.lever.co`, `apply.workable.com`, `recruitee.com`, `teamtailor.com`, `personio.de`).
2. **Regional job boards & employer career pages** not yet in the database, then extract open roles via Playwright (`browser.DiscoverVacancies`) under SSRF egress guardrails.

## Multi-Query Discovery Strategy
For each target country `<C>` and candidate role `<R>`:
1. `site:jobs.ashbyhq.com "<C>" "<R>"`
2. `(site:job-boards.greenhouse.io OR site:boards.greenhouse.io) "<C>" "<R>"`
3. `(site:jobs.lever.co OR site:apply.workable.com OR site:recruitee.com OR site:teamtailor.com) "<C>" "<R>"`
4. `"<C>" "<R>" (careers OR "apply now" OR "open positions") -site:linkedin.com -site:indeed.com -site:glassdoor.com`

## Verification & Deduplication
- Extract clean destination URLs (unwrap redirect parameters like DuckDuckGo `uddg`).
- Deduplicate against existing `vacancies` by normalized `application_url` and `(employer_name, title)`.
- Feed every newly discovered vacancy straight into `analyze_vacancy` → `prepare_application` (submittability pre-check) → `browser_apply`.
- Respect SSRF egress rules and never bypass CAPTCHA or login walls.
