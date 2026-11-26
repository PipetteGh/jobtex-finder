---
name: web-search-intelligence
description: In-house SSRF-safe live web search capability for researching employer career pages, ATS endpoints, company briefs, salary benchmarks, and form troubleshooting without external paid APIs.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: research
---

# In-House Web Search Intelligence Playbook

## Capabilities
- Executes live, SSRF-guarded HTTP web queries via `POST /api/tools/web-search` (`{ "query": "...", "limit": 8 }`).
- Extracts clean titles, URLs, and snippets for:
  1. Employer career portals & Greenhouse/Lever/SmartRecruiters/Ashby/Workable job boards across Europe, UK, US, and Türkiye.
  2. Company product/engineering intelligence for Interview Prep briefs and tailored Cover Letters.
  3. Regional salary ranges, visa sponsorship policies, and ATS form behavior.
- Enforces Jobtex's EgressGuard blocklist (never probes loopback, RFC1918 private subnets, or cloud metadata endpoints).
