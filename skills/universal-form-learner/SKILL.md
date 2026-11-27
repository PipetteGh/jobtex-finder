---
name: universal-form-learner
description: Zero-shot universal self-adapting web discovery and form automation skill capable of discovering jobs, inspecting Light DOM + Shadow DOM + iframes, clicking unknown tabs/buttons, filling arbitrary custom widgets, uploading professionally named CVs/Cover Letters, and permanently self-learning any brand-new unknown website without ever creating separate per-site skills.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "2.1.0"
  category: universal-automation
---

# Universal Zero-Shot Website & Form Self-Learner

## Architecture (Adapts Automatically to ANY Unknown Website)
Instead of writing brittle per-site scripts or creating separate skills for each new website, `universal-form-learner` adapts to **any brand-new unknown career site or ATS** automatically through a **7-phase zero-shot adaptive loop** backed by one unified persistent memory store (`data/learned_form_mappings.json` + `skills/learned-ats-form-mappings/SKILL.md`):

1. **Zero-Shot Unknown-Site Discovery (`discoverVacancies`)**:
   - Dismisses cookie banners across 25+ languages, auto-clicks unknown career splash triggers (`View open roles`, `Open positions`, `See all jobs`, `Açık Pozisyonlar`, `Offene Stellen`, `Ledige stillinger`, `Load more`), and scrolls to mount lazy-loaded listings.
   - Filters out Cookiebot/tracker modal anchor links (`#`), broken hostnames, and `"0 Open Positions"` headers before saving vacancies so submission metrics stay accurate.
   - Traverses **Light DOM, open Shadow DOM roots (`shadowRoot`), AND embedded career `<iframe>`s**.
   - Runs a **Structural Repetition Detector** that identifies repeating sibling job cards even on completely unknown sites with obfuscated CSS classes and custom URL paths.
2. **Multi-Hop Entry Discovery & Learned Click Replay**:
   - Replays any previously learned `dom_click_selectors` for the domain first, then follows query-string-safe canonical `URL.pathname` redirects (`arbeitnow.* -> /apply`, `recruitee.com -> /c/new`, `lever.co -> /apply`, `ashbyhq.com -> /application`, `workable.com -> /apply/`) and multilingual `<a>` / `<button>` / `[role="tab"]` triggers while excluding blog/policy/OAuth (`Apply with Indeed/LinkedIn/Xing`) traps.
   - **Zero-Payment Checkout Guardrail**: Immediately aborts before entering any personal info or OTP on Stripe/PayPal/credit-card paywalls (`checkout.stripe.com`, `"Powered by stripe"`, `"Card number"`, `"Total due"`).
   - Re-checks visible interactive anti-bot & auth gates (reCAPTCHA, hCaptcha, Turnstile, FriendlyCaptcha, login modals like `Giriş Yap & Başvur`) after every click/hop and pauses cleanly without bypassing.
   - Under `approval_mode = auto_consent_all`, runs single-pass `FillOrSubmitApplication` (skipping redundant pre-analysis page load) to halve browser latency while still checking CAPTCHAs, logins, and payment gates on every page.
3. **Self-Correcting Domain, Conditional-Field Re-Scan & Error-to-Skill Memory**:
   - Loads learned `(domain, selector, label, field_key)` rules, `dom_click_selectors`, `submit_selector`, and global/per-domain `error_fix_rules` from `data/learned_form_mappings.json`.
   - Strips zero-width Unicode joiners (`\u2060`, `\u200B`, `\uFEFF`) before 25+ language label classification (EN/DE/TR/NL/EL/DA/SV/FR/ES/IT/PT/PL) including `"Do you reside in..."`, `"Are you authorized to work..."`, `"Arbejdstilladelse"`, `"What level of German/Dutch/Danish/Greek..."`, and required `"GitHub / Portfolio"` URLs.
   - **Conditional-Field Post-Radio Re-Scan**: Immediately after answering radio groups and Ashby/Greenhouse Yes/No toggles, waits `260ms` and re-scans for newly revealed conditional required fields (e.g. `"If no, please identify your most recent country of citizenship*"`) and fills them dynamically from the logged-in candidate's profile before clicking Submit.
   - Whenever any form fails with `Missing required` / `Missing entry for required field`, `learnFromSubmissionErrors()` classifies the missing field into a truthful candidate-grounded strategy (`education_school`, `education_degree`, `education_discipline`, `education_year`, `citizenship`, `language_fluent`, `salary_numeric`, `current_employer`, `current_title`, `source_channel`, `date_or_immediate`, `affirmative_policy`, `negative_declaration`, `eeo_decline`, `location_city`) and immediately applies it in-session and across all future sites.
4. **Universal Widget & Professional Document Handling**:
   - **Native `<select>`, React-Select, ARIA Combobox & `"Start typing..."` Async Autocompletes**: clicks → types value (with `Turkiye`/`Turkey` country aliasing, city-only fallback, and `"Other"` async fallback for Greenhouse international `School*` typeaheads) → waits up to `1500ms` for `[role="option"] / [role="listbox"]` → if 0 options match, clears filter WITHOUT toggling an already-focused React-Select menu closed (uses `ArrowDown` / dropdown indicator fallback) and semantically picks the truthful match (`Fluent/C1` for English level, `None/A1` for German level, `I agree/confirm` for privacy policies, `Other/LinkedIn/Job Board` for source, `Decline / Prefer not to say` for EEO & UK `"How would you describe..."` questions). Also matches `aria-label="Full name"` / `aria-label="Email"` inputs and derives neutral country-aware postal codes dynamically from `f.country` when `Zip Code*` is required.
   - **Rich-Text `[contenteditable="true"]` Editors, Controlled React Inputs, Radios, Ashby Yes/No Toggles & Smart Multi-Checkbox Groups**: commits controlled numeric inputs via click + fill/type + blur; never dumps cover letters into non-cover-letter textareas (e.g. `citizenships`); dismisses cookie modals across 25+ languages (`Agree to all`, `Allen zustimmen`, `Accept all`); checks ONLY the single matching checkbox inside multi-checkbox screening groups; supports Dutch (`Versturen`, `Verzenden`, `Solliciteer`) and German (`Senden`) submit buttons.
   - **Professional Human Document Filenames**: always uploads CVs and Cover Letters as `CV_<FirstName>_<LastName>.pdf` and `Cover_Letter_<FirstName>_<LastName>.pdf` (never internal random hashes), waits `2200ms` for async S3 uploads without firing duplicate `change` events, and fills required German/EU `Zeugnisse / Arbeitsproben` document slots on repair pass.
5. **Live Interactive DOM Snapshot & Zero-Shot LLM `dom_guided` Adaptation**:
   - When deterministic heuristics encounter an unknown site layout (custom apply button, non-standard tab, or custom widget), Playwright extracts a compact **Interactive DOM Action Map** (`dom_snapshot`: visible clickables, inputs, labels, roles, iframes across Light + Shadow DOM).
   - Smart Hybrid ARTEX (`gemma4:12b`) inspects `dom_snapshot` and returns exact `click_selectors`, `selector_values`, and `submit_selector`.
   - Playwright executes `dom_guided` safely (still obeying SSRF + CAPTCHA + legal consent rules) and on confirmed submission calls `recordDomWorkflow()` so every future job on that newly learned site runs **100% deterministically with zero LLM calls and zero new skills**.
6. **Priority-Ordered Multi-Step & Submit Resolution**:
   - Honors learned `submit_selector` first, then advances multi-step wizards up to 4 pages and resolves the bottom-of-form Submit control across 20+ languages.
7. **Post-Submit Verification & Employer-Interleaved Recovery**:
   - Marks `submitted` **ONLY** with verified confirmation text, reference number, confirmation URL, or HTTP 2xx submission POST with zero validation errors; interleaves retries across distinct employers and serializes Greenhouse Email OTPs 1-at-a-time.
