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
