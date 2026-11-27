---
name: artex-adaptive-application-loop
description: ARTEX-inspired closed-loop per-application self-planner that never stops on first failure. After every failed or uncertain submission, it inspects the exact DOM/browser outcome, pivots to a new technique (popup/iframe deep-hunt, aggressive field/radio/select repair + alternate submit, or web-search direct employer ATS discovery), and loops until verified submitted or cleanly paused on a human-only gate (CAPTCHA, MFA, Email OTP, or mailto).
---

# ARTEX Adaptive Application Loop

## Core Principle (Hard-Floor Per-Application Goal Achievement)
Never mark an application `failed` or `submission_uncertain` after a single attempt. Every application executes a closed **Plan -> Execute -> Diagnose -> Pivot -> Retry** loop:

1. **Strategy 1 (`direct`)**: Open URL, dismiss EU cookie banners, detect forms in main frame AND embedded `<iframe>`s (multilingual EU field names), fill via `LearnedFormSkill` + universal label scanner, upload CV & Cover Letter, submit, and verify confirmation across 15 European languages + confirmation URLs + XHR 2xx responses.
2. **Strategy 2 (`deep_hunt`)**: Triggered whenever Strategy 1 reports *"No application form detected"* or a redirect/navigation interruption.
   - Captures `target="_blank"` / `window.open` popups (`context.waitForEvent("page")`) across European aggregators (`karriere.at`, `stepstone.at`, `jobs.ch`, `jobup.ch`, `jobted.at`, `jooble.org`, `arbeitnow.com`, `arbeidsplassen.nav.no`).
   - Hunts up to 5 hops across main frames, iframes, and outbound ATS links (`Apply on company site`, `Zur Unternehmenswebsite`, `Weiter zur Bewerbung`, `Till ansökan`, `Ansök här`, `Postuler`, `Solliciteren`).
   - Switches automation context seamlessly into any embedded ATS `<iframe>` (`greenhouse`, `softgarden`, `personio`, `reachmee`, `zerolime`, `visma`, `teamtailor`).
3. **Strategy 3 (`dom_guided` — Zero-Shot Unknown Website Adaptation)**: Triggered automatically when a brand-new unknown website has a custom button, SPA tab, Shadow DOM widget, or non-standard submit button that deterministic heuristics did not match.
   - Inspects Playwright's compact live `dom_snapshot` (visible clickables, inputs, labels, roles, iframes) via Smart Hybrid `gemma4:12b` to produce concrete `click_selectors`, `selector_values`, and `submit_selector`.
   - Replays those actions safely (obeying SSRF, CAPTCHA, and legal consent gates) and on confirmed submission permanently records the workflow into `data/learned_form_mappings.json` (`recordDomWorkflow()`) so future jobs on that site execute deterministically with zero new skills!
4. **Strategy 4 (`field_repair`)**: Triggered whenever a form was found & Submit was clicked, but validation errors, missing required fields, or `submission_uncertain` occurred.
   - Automatically calls `learnFromSubmissionErrors()` to persist missing-field fix rules globally and per-domain, repairs unfilled required radio groups, `<select>`, ARIA/`"Start typing..."` comboboxes, `[contenteditable="true"]` boxes, ISO dates, numeric annual salaries, verified education/citizenship fields, and falls back to `form.requestSubmit()`.
5. **Strategy 5 (`ats_web_search_fallback`)**: Triggered when an aggregator URL has no form and no reachable external Apply redirect.
   - If the employer accepts email applications (`mailto:`), stages a clean approval with the exact recipient email and prepared CV/CL PDFs.
   - Otherwise uses in-house SSRF-safe Web Search (`web-search-intelligence`) to find the employer's direct ATS posting (`greenhouse`, `lever`, `ashby`, `softgarden`, `personio`, `teamtailor`, `smartrecruiters`, `workable`, `recruitee`, `breezy`), updates `application_url`, and re-executes Strategy 2/3 on the direct employer ATS!

## Non-Negotiable Safety Invariants
- **NEVER** bypass CAPTCHA, FriendlyCaptcha, Cloudflare Turnstile, MFA, or login walls -> pause cleanly as `browser_challenge` in Approvals.
- **NEVER** bypass Email OTP -> serialize 1-at-a-time via `greenhouse-otp-coordinator`.
- **NEVER** fabricate candidate credentials, employers, degrees, or certifications.
