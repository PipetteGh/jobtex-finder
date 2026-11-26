---
name: goal-refinement-decomposer
description: Refines natural-language user goals into concrete, measurable recruitment objectives and breaks them into dependency-ordered achievable milestones.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: planning
---

# Goal Refinement & Task Decomposition Playbook

## Purpose
Transform broad or ambiguous user task requests (e.g., "apply for 50 IT jobs posted within 72 hours on two German portals") into a clear, achievable execution plan broken into verifiable milestones.

## Refinement Procedure
1. **Normalize Scope**: Extract target job categories, countries/cities, freshness windows (e.g., <=72h), minimum match threshold, submission policy, and explicit custom URLs or portals.
2. **Decompose into Achievable Milestones**:
   - **Milestone 1 (Readiness)**: Verify candidate profile, CV attachment mode (original uploaded PDF vs tailored), and LinkedIn reconciliation.
   - **Milestone 2 (Discovery)**: Query each custom URL and portal adapter with polite egress pacing and deduplication.
   - **Milestone 3 (Qualification)**: Score all discovered vacancies with strict domain filtering so off-domain roles never waste budget.
   - **Milestone 4 (Package Preparation)**: Generate or attach verified CVs and position-specific EN/DE cover letters with truthfulness QA.
   - **Milestone 5 (Execution & Triage)**: Fill and submit eligible forms; pause cleanly for CAPTCHA, MFA, or legal declarations into Pending Approvals.
   - **Milestone 6 (Audit & Self-Learning)**: Verify confirmation receipts and distill lessons learned into reusable skills for future tasks.
3. **Hard-Floor Adaptation**: If the target application count is unmet after the primary pass, pivot via synonym expansion, near-miss calibration, or ATS deep-follow until the goal is achieved or all safe avenues are exhausted.
