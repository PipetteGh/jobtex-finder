# Project Loops

Registered bounded improvement loops powered by `loopy` and Jobtex-Finder's ARTEX runtime.

## Gmail & Portal Incomplete-Application Recovery Loop

Checks the connected Gmail inbox and active ATS candidate portals (including JOIN.com) for incomplete applications, finishes pending wizards with verified candidate facts, verifies submission receipts, and stops cleanly when none remain or a human-only CAPTCHA gate is reached.

Prompt:
> Check connected Gmail IMAP and authenticated ATS dashboards (`join.com/talent/applications`) for incomplete applications. Refresh expired magic-link sessions via Gmail IMAP when needed, complete each remaining step truthfully using the candidate's verified profile and tailored CV, verify the final submission confirmation, and keep durable state so no item is marked done unless confirmed or CAPTCHA-gated.

Saved: 2026-11-29

## Application Failure Self-Improvement & Camoufox Escalation Loop

Diagnoses failed or uncertain job applications using live DOM snapshots and validation errors, evolves per-domain/global rules (`learned_form_mappings.json` + `skills/universal-job-application-learner/SKILL.md`), escalates stealth-blocked domains to `camoufox`, and retries until verified submitted or bounded attempts exhaust.

Prompt:
> When an application fails or ends uncertain, inspect the error, DOM snapshot, and HTTP/anti-bot signals. Mutate one strategy at a time (`direct` -> `deep_hunt` -> `stealth_camoufox` -> `dom_guided` -> `field_repair` -> `ats_web_search_fallback`), re-run the independent Submission Auditor check, keep only verified improvements in the universal skill playbook, and stop on confirmation, human CAPTCHA/MFA gate, or exhausted approaches.

Saved: 2026-11-29
