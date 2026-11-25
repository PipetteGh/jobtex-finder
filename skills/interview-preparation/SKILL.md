---
name: interview-preparation
description: Generate role-specific technical and behavioral interview questions, employer intelligence briefs, and truthful gap-mitigation talking points for shortlisted applications.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: career-coaching
  roles: interview_prep,main_brain
---

# Technical & Behavioral Interview Preparation Playbook

## Brief Structure
When an application advances to interview (or an operator requests prep via `POST /api/applications/{id}/interview-prep`), generate:
1. **Employer & Role Brief**: Core product/domain summary, team mission, tech stack extracted from the vacancy, and DACH/EU cultural expectations.
2. **Targeted Technical Questions (6–8)**: Grounded in the vacancy's mandatory stack (e.g., AWS IAM/WAF, Kubernetes network policies, Zero Trust architecture, SIEM detection rules, CI/CD security gates).
3. **Behavioral & STAR Prompts (4–5)**: Anchored directly to the candidate's real past projects and quantifiable metrics from `candidate_profiles`.
4. **Gap Mitigation Strategy**: Honest framing for every missing preferred requirement—highlighting adjacent verified experience and concrete ramp-up plans without misrepresenting skills.
5. **Candidate Questions for the Interviewer**: High-signal questions on engineering security posture, on-call cadence, visa/relocation timeline, and 90-day success metrics.
