---
name: ats-job-discovery
description: Polite, deduplicated multi-portal job discovery across Greenhouse, Lever, SmartRecruiters, Arbeitnow, Remotive, Remote OK, and custom career websites.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: job-discovery
---

# ATS & Multi-Portal Job Discovery Playbook

## Discovery & Politeness Guidelines
1. **Egress Pacing**: Route every outbound portal HTTP call through the per-host `egress.Governor` (`quiet`, `balanced`, or `aggressive`) honoring HTTP `429`/`503` `Retry-After` headers.
2. **Schema.org First on Custom URLs**: When inspecting arbitrary employer career websites (Mode A), extract structured `application/ld+json` `JobPosting` blocks alongside Playwright rendered DOM extraction for SPA career pages.
3. **Deterministic Deduplication**: Compute SHA-256 vacancy fingerprints over `(employer, title, location, external_id | canonical_url | normalized_description)` so overlapping boards never trigger duplicate applications.
4. **Dual-Graph Anchoring**: Record every discovery run as an `Observation` node in the Exploration Graph and anchor each persisted `Vacancy` into the Candidate & Opportunity Graph with `BELONGS_TO_EMPLOYER`, `FOUND_ON_PORTAL`, and `REQUIRES_SKILL` edges.
