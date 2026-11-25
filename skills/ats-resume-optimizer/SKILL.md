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
