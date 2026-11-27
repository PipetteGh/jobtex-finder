---
name: playwright-form-automation
description: Zero-shot multi-step employer ATS and unknown-website form inspection (Light DOM + Shadow DOM + iframes), truthful field mapping, professional CV_FirstName_LastName.pdf upload staging, LLM dom_guided action replay, legal confirmation pausing, and submission verification.
license: MIT
metadata:
  author: jobtex-finder
  version: "2.0.0"
  category: browser-automation
---

# Playwright Employer Form Automation Playbook

## Core Invariants
1. **Truthful Mapping Only**: Map form fields strictly from approved `candidate_profiles` fields (`full_name`, `email`, `phone`, `city`, `country`, `linkedin`, `github`, `current_employer`, `current_title`, `school`, `degree`, `discipline`, `graduation_year`, `citizenship`, `notice_period`, `work_authorization`). Never invent credentials or legal eligibility.
2. **Never Bypass Challenges**: If visible interactive CAPTCHA, hCaptcha, Cloudflare Turnstile, FriendlyCaptcha, MFA, Email OTP, or login walls (`Giriş Yap & Başvur`) are detected, capture a screenshot, transition the application to `pending_approval`, and pause cleanly for human assistance.
3. **Professional Human Document Filenames**: Always generate and upload candidate documents as `CV_<FirstName>_<LastName>.pdf` and `Cover_Letter_<FirstName>_<LastName>.pdf` (never internal random hashes), and never fire duplicate `change` events after Playwright `setInputFiles()`.
4. **Zero-Shot Unknown Website Adaptation**: Walk both Light DOM and open Shadow DOM (`shadowRoot`), inspect embedded iframes, switch SPA `[role="tab"]` panels, fill `[contenteditable="true"]` editors, replay learned `dom_click_selectors` / `submit_selector` workflows, and emit compact `dom_snapshot` payloads whenever an unknown site requires `dom_guided` LLM adaptation.
5. **Submission Proof Mandate**: Never mark an application `submitted` solely because a button was clicked. Capture confirmation page text, reference number, confirmation URL, or verified HTTP 2xx submission response + screenshot into `application_evidence`.
6. **Low-Noise Precision**: Scope all fills and clicks strictly to genuine application forms — never click `"Apply with Indeed/LinkedIn/Xing"` OAuth buttons, never treat ADA/accessibility `mailto:` links as email applications, and never check conflicting checkboxes in multi-checkbox screening groups.

## Multi-Step Execution Pattern
- Step 1: Validate every URL against `EgressGuard` (5-minute cached SSRF check blocking RFC1918/loopback/metadata unless explicitly allowlisted).
- Step 2: Replay learned domain click sequence or LLM `dom_actions.click_selectors`, then inspect Light DOM + Shadow DOM + iframes.
- Step 3: Fill verified fields (stripping zero-width Unicode characters, enforcing `YYYY-MM-DD` date inputs, forcing autocomplete selection on `"Start typing..."` comboboxes, uploading `CV_<FirstName>_<LastName>.pdf` & `Cover_Letter_<FirstName>_<LastName>.pdf`).
- Step 4: If unconfirmed, learn missing required fields via `learnFromSubmissionErrors()`, run targeted repair or `dom_guided` replay, and persist winning selectors to `data/learned_form_mappings.json` so all future jobs on that unknown website succeed automatically.
