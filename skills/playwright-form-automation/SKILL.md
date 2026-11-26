---
name: playwright-form-automation
description: Multi-step employer ATS form inspection, truthful field mapping, CV/cover-letter upload staging, legal confirmation pausing, and submission verification.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: browser-automation
---

# Playwright Employer Form Automation Playbook

## Core Invariants
1. **Truthful Mapping Only**: Map form fields strictly from approved `candidate_profiles` fields (`full_name`, `email`, `phone`, `city`, `country`, `linkedin`, `github`, `notice_period`, `work_authorization`). Never invent salary history, citizenship, or certifications.
2. **Never Bypass Challenges**: If CAPTCHA, Cloudflare Turnstile, MFA, SSO login, or anti-bot gates are detected, capture a screenshot, transition the application to `pending_approval`, and pause for human assistance.
3. **Legal & Compliance Gate**: Any checkbox or question concerning work authorization, GDPR consent, criminal background, diversity/EEO, or legal declarations MUST pause for explicit operator approval unless already signed off for that application.
4. **Submission Proof Mandate**: Never mark an application `submitted` solely because a button was clicked. Capture confirmation page text, reference number (e.g., `APP-YYYY-...`), and screenshot into `application_evidence` so the independent Verification Auditor can validate it.
5. **Low-Noise Precision**: Scope all field fills and submit clicks strictly to genuine application `<form>` containers — never fill footer/newsletter inputs or click unrelated links. Abort cleanly if no application form exists on the page.

## Multi-Step Execution Pattern
- Step 1: Validate target URL against `EgressGuard` (block RFC1918/loopback/metadata unless explicitly allowlisted).
- Step 2: Inspect DOM across visible and multi-step hidden panels (`textContent` + form inputs + `input[type=file]`).
- Step 3: Stage CV PDF and Cover Letter PDF uploads and record a pre-submit screenshot.
- Step 4: Only click final submit when `submission_policy` and operator approval authorize it, then extract confirmation receipt evidence.
