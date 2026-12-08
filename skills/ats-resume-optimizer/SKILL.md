---
name: ats-resume-optimizer
description: Vacancy-tailored CV optimization aligning truthful verified experience, ATS keyword phrasing, and impact bullets to job requirements without fabricating qualifications.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: document-generation
  roles: cv_intelligence,qa_worker
---

# ATS Resume Optimizer & Truthful Tailoring Playbook

## Grounding & Truthfulness Rules
1. **Strict Fact Provenance**: Every employer, date range, degree, certification, language level, and skill in a tailored CV MUST trace back to an approved `candidate_profiles` or reconciled LinkedIn record.
2. **Zero Fabrication**: Never invent unheld certifications (e.g. CISSP, OSCP), inflated years of experience, or employers the candidate never worked at.
3. **ATS Keyword Mirroring**: Where the candidate genuinely holds a skill, mirror the vacancy's exact phrasing (e.g. `Kubernetes (K8s)`, `CI/CD`, `Zero Trust`, `SIEM / SOAR`, `ISO 27001`) in the summary, skills matrix, and experience bullets.
4. **Impact-First Ordering**: Re-order verified experience bullets and core competencies so the strongest matches for the target vacancy's mandatory requirements appear in the top third of page 1.
5. **QA Cross-Check**: Before transitioning an application to `ready_for_review`, verify every claimed credential against the approved candidate database.

## Remote Employability Optimization (from `awesome-remote-job-mastery`)
When tailoring a CV or cover letter for remote or distributed roles:
1. **Async-First Written Clarity**: Structure summary and top bullets for scannable, self-contained written clarity (GitLab/Basecamp style) — zero fluff, outcome-first phrasing.
2. **Self-Directed Delivery & Ownership**: Emphasize verified projects shipped end-to-end, documentation/RFCs/runbooks authored, and cross-timezone collaboration.
3. **Remote Tooling & Timezone Clarity**: Highlight verified experience with remote stacks (Git, Slack, Jira, Notion, Linear, Zoom, CI/CD) and clarify candidate timezone overlap + contractor/EOR readiness when relevant.
4. **Avoid Generic Remote Applications**: Reference the target company's actual product, tech stack, and distributed culture without ever fabricating qualifications.
