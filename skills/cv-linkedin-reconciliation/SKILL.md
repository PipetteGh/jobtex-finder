---
name: cv-linkedin-reconciliation
description: Non-destructive candidate profile reconciliation comparing uploaded CVs against official LinkedIn PDF/JSON exports with field-level provenance tracking.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: candidate-intelligence
---

# CV & LinkedIn Intelligence Reconciliation Playbook

## Core Principles
1. **No Silent Overwrites**: Whenever an uploaded CV and an imported LinkedIn profile disagree on headline, location, job dates, employer name, education, or certifications, emit a row in `profile_reconciliation_items` instead of overwriting either value.
2. **Field Provenance**: Record the authoritative origin (`cv`, `linkedin`, `manual`, or `merged`) in `candidate_field_provenance` for every canonical profile attribute.
3. **LinkedIn-Only Support**: Candidates without a pre-existing CV file may bootstrap a complete canonical profile directly from an official LinkedIn PDF export or LinkedIn Data Archive JSON, then generate a clean Master CV (`.pdf` + `.docx`).
4. **Anti-Fabrication Verification**: Before any Master CV or vacancy-tailored CV passes QA, verify that all claimed employers, degrees, certifications, and languages trace directly back to approved candidate records.
