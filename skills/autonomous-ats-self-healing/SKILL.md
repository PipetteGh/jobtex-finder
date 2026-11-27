---
name: autonomous-ats-self-healing
description: Closed-loop autonomous ATS self-healing and error-to-skill learning engine. Automatically captures failed/uncertain DOM validation errors, extracts missing required fields, persists generalized fix strategies to data/learned_form_mappings.json and skills/learned-ats-form-mappings/SKILL.md, and applies proven ATS fixes across Ashby, Greenhouse, Lever, Workable, Recruitee, Arbeitnow, RemoteOK, Personio, Teamtailor, and Softgarden.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: self-learning
---

# Autonomous ATS Self-Healing & Error-to-Skill Learning

## Core Closed-Loop Self-Learning Mechanism
Every unsubmitted application feeds directly back into persistent platform intelligence via `LearnedFormSkill.learnFromSubmissionErrors()` and `resolveLearnedFixAnswer()`:
1. **Live Error Extraction**: Parses both `:invalid` DOM labels and structured ATS alerts (e.g. Ashby `"Missing entry for required field: ..."`).
2. **Automatic Strategy Classification**: Maps newly encountered missing fields to verified candidate-grounded strategies (`education_school`, `education_degree`, `education_discipline`, `education_year`, `citizenship`, `language_fluent`, `salary_numeric`, `current_employer`, `current_title`, `source_channel`, `date_or_immediate`, `affirmative_policy`, `negative_declaration`, `eeo_decline`, `location_city`, `phone`).
3. **Cross-Portal Skill Propagation**: Stores each learned rule both per-domain and under global wildcard `"*"` in `data/learned_form_mappings.json`, automatically regenerating `skills/learned-ats-form-mappings/SKILL.md` so every subsequent worker and application immediately benefits.
4. **Immediate In-Session Self-Repair**: Runs a second targeted fill+submit pass inside the same browser session right after learning new error rules before concluding the attempt.

## Verified Production ATS Fixes Encoded Into This Skill
1. **Query-String-Safe ATS Path Rewriting**: Always append `/apply`, `/application`, `/c/new`, or `/l/:id` onto `URL.pathname` (never string-concat after `?utm_source=...`), preventing 404s on `Arbeitnow -> Ashby / Lever / Workable / Recruitee` and `RemoteOK -> Employer ATS`.
2. **Ashby Single-Event S3 Resume Upload & Egress DNS Cache**: Never fire a duplicate synthetic `change` event after Playwright `setInputFiles()`; wait `2200ms` for Ashby's 3-step GraphQL + S3 upload pipeline; cache SSRF-validated DNS lookups for 5 minutes with 1 transient retry.
3. **Async Location Autocomplete & Date Pickers**: Wait up to `1400ms` for `[role="option"] / [role="listbox"]` on Location comboboxes with automatic city-only fallback (`"Istanbul"` when `"Istanbul, Turkiye"` yields 0 matches); always supply `YYYY-MM-DD` for both `<input type="date">` and `"Pick date..."` text inputs.
4. **Truthful Education, Citizenship, Numeric Salary & Policy Comboboxes**: Populate verified `school`, `degree`, `discipline`, `graduation_year`, `citizenship`, `most recent employer/title`, numeric annual salary (`55000` when GBP/EUR/USD/gross/annual/number is required), fluent languages (`English`), affirmative privacy/AI-policy confirmations (`Yes`), and truthful negative declarations (`No` for criminal convictions, employment gaps, non-competes, US export control, former employee).
5. **OAuth & ADA Email Trap Exclusion**: Never click third-party `"Apply with Indeed / LinkedIn / Xing"` buttons on Recruitee/aggregators, and ignore disability/accessibility/privacy `mailto:` links (`accessibleinterviewing@...`) when detecting genuine email-only applications.
6. **ZERO-OTP-First Queue Priority & Serialized Greenhouse OTP**: Process zero-OTP ATS platforms (`Workable`, `Recruitee`, `Lever`, `Teamtailor`, `Personio`, `Softgarden`, `Ashby`, `Arbeitnow`, `RemoteOK`) before Greenhouse OTP boards, and strictly serialize Greenhouse Email OTP prompts 1-at-a-time.
7. **Professional Human Document Filenames**: Always generate and upload candidate documents using `CV_<FirstName>_<LastName>.pdf` and `Cover_Letter_<FirstName>_<LastName>.pdf` (never internal random hashes like `cv_en_e989ew.pdf`) so employer ATS portals and recruiters see clean, authentic candidate filenames.
8. **Smart Multi-Checkbox Groups, English Proficiency & `"Start typing..."` Comboboxes**: Force combobox option selection on placeholder-based `"Start typing..."` Location inputs (Ashby), select ONLY the single truthful matching checkbox inside multi-checkbox screening groups (Workable relocate/source/language groups — never check both Yes and No), and prefer `Fluent / Proficient / C1` on English proficiency radios.
9. **Employer-Interleaved Recovery & Strict `ort` City Matching**: Interleave recovery retries across distinct employers (`ROW_NUMBER() OVER (PARTITION BY employer_name)`) so concurrent workers never burst the same employer board simultaneously, defer anti-scraper aggregators (`remoteok`, `remotive`) behind direct ATS tiers, and match German city selector `ort` strictly (`name="ort"`, `wohnort`, `standort`) so it never collides with `Portfolio URL`.

## Safety & Compliance Boundaries
- NEVER bypass CAPTCHA, reCAPTCHA, hCaptcha, Cloudflare Turnstile, FriendlyCaptcha, WAF blocks, MFA, Email OTPs, or login walls (`Techcareer.net`). Pause cleanly for human action.
- NEVER fabricate candidate credentials, employers, degrees, certifications, or legal eligibility.
