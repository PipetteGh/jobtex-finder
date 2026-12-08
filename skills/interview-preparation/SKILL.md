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

## Remote & Distributed Interview Mastery (from `awesome-remote-job-mastery`)
For remote, hybrid, or distributed-company interviews, ALWAYS include:
1. **Remote Behavioral STAR Prompts**: Async decision-making across timezones, constructive written disagreement (Zapier style), self-directed delivery without micromanagement, and preventing remote burnout.
2. **Live Pair-Programming & Setup Checklist**: Shared-editor readiness (`Codeshare.io`, `Hopp`, `adaface`, `HackerRank`, `Codility`), system design whiteboarding (`Miro`), clean audio/video (`Krisp` noise suppression, backup connection).
3. **Curated Practice Resources**: Reference `github.com/Olshansk/interview`, `github.com/DopplerHQ/awesome-interview-questions`, `interviewing.io`, `tryexponent.com`, `karat.com`, and `em-tools.io/interview-prep`.
4. **Global Compensation & Compliance Prep**: Prepare concise answers for timezone overlap hours, US 1099 / international contractor invoicing, or EOR/global payroll (Wise, Gusto, Slasify, Plane).
