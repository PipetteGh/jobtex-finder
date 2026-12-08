---
name: vacancy-match-scoring
description: Configurable 8-factor vacancy suitability scoring separating mandatory vs preferred qualifications with European salary benchmarking and visa/relocation intelligence.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: job-analysis
  roles: job_analysis,planner
---

# Vacancy Suitability, Salary & Visa Intelligence Playbook

## Weighted Scoring Framework
Evaluate every discovered vacancy across 8 transparent dimensions (configurable per candidate):
- **Technical Skills (25%)**: Whole-word token matching (avoid false substrings like `"rust"` inside `"zero trust"`); penalize missing mandatory skills more heavily than preferred bonuses.
- **Relevant Experience (20%)**: Compare candidate years and role domains against stated seniority requirements.
- **Responsibilities Alignment (15%)**: Overlap between past achievements and role deliverables.
- **Education (10%)**, **Certifications (10%)**, **Languages (10%)**, **Location & Work Mode (5%)**, **Seniority Fit (5%)**.

## Salary & Visa Intelligence
- Detect explicit EUR/CHF/GBP/USD bands and estimate market benchmarks when omitted.
- Surface explicit visa sponsorship, EU Blue Card eligibility, relocation packages, and English-only working-language signals for DACH and EU roles.
- Anchor every evaluation as a `Fact` node in the Exploration Graph linked to the `Vacancy` node in the Candidate Graph.

## Remote-First & Global Eligibility Signals (from `awesome-remote-job-mastery`)
- Recognize **Remote-DNA companies** (e.g., GitLab, Automattic, Zapier, Doist, Buffer, Canonical, Elastic, HashiCorp, Sourcegraph, Stripe, DuckDuckGo, and the 232 seeded Remote-DNA employers) as high-compatibility remote targets.
- Distinguish **"Work From Anywhere" (global async)** vs. **region/timezone-restricted remote** (e.g. US-only, EU-only, CET +/- 3h) vs. **contractor/1099/EOR-friendly** roles so candidates never waste applications on ineligible geo-locks.
- Highlight remote-friendly benefits (4-day work week, relocation grants such as Tulsa Remote / Vermont / Remote Shoals / Visto, or D8 nomad-visa compatibility) in match notes.
