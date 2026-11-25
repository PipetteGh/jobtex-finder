---
name: submission-verification-audit
description: Independent post-submission auditing requiring concrete employer confirmation receipts, reference numbers, or screenshots before marking any application submitted.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: verification-audit
  roles: auditor,browser_automation
---

# Independent Submission Verification Audit Playbook

## Non-Negotiable Verification Standard
1. **Never Assume Success on Click**: Clicking a submit button does NOT prove an application was accepted.
2. **Required Proof Artifacts**: Transition status to `submitted` ONLY when at least one verifiable artifact is persisted in `application_evidence`:
   - Employer confirmation reference ID (e.g. `APP-2026-...`, Greenhouse/Workday confirmation code)
   - Verbatim confirmation page text (`"Application received"`, `"Thank you for applying"`, `"Vielen Dank für Ihre Bewerbung"`) + post-submit screenshot
   - Verified employer acknowledgement email matched to the employer and position
3. **Uncertain Handling**: If the page times out, redirects ambiguously, or returns unclear state, mark status `submission_uncertain`, attach the diagnostic screenshot, and alert the operator — never fabricate success.
4. **Duplicate Prevention**: Before authorizing submission, verify no non-withdrawn application already exists for `(candidate_id, vacancy_id)` and check employer duplicate warnings.
