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

### Run Receipt — 2026-12-03 00:06 UTC (ace2eb2d)
- **Task**: Autonomous Job Search (`ace2eb2d`)
- **Evidence**: 664 vacancies discovered, 9 verified submitted, 0 staged/CAPTCHA, 5 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-03 04:49 UTC (87f1d601)
- **Task**: Autonomous Job Search (`87f1d601`)
- **Evidence**: 748 vacancies discovered, 23 verified submitted, 0 staged/CAPTCHA, 14 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-03 04:56 UTC (4ab3866b)
- **Task**: Autonomous Job Search (`4ab3866b`)
- **Evidence**: 780 vacancies discovered, 28 verified submitted, 0 staged/CAPTCHA, 9 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-03 04:56 UTC (2136a8cd)
- **Task**: Autonomous Job Search (`2136a8cd`)
- **Evidence**: 146 vacancies discovered, 30 verified submitted, 0 staged/CAPTCHA, 15 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-03 05:20 UTC (95e2d4cf)
- **Task**: Autonomous Job Search (`95e2d4cf`)
- **Evidence**: 619 vacancies discovered, 37 verified submitted, 0 staged/CAPTCHA, 2 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-04 01:30 UTC (f92fc73f)
- **Task**: Autonomous Job Search (`f92fc73f`)
- **Evidence**: 742 vacancies discovered, 25 verified submitted, 0 staged/CAPTCHA, 2 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-04 02:22 UTC (08201b7f)
- **Task**: Autonomous Job Search (`08201b7f`)
- **Evidence**: 511 vacancies discovered, 32 verified submitted, 0 staged/CAPTCHA, 2 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-04 04:06 UTC (f1a54b98)
- **Task**: Autonomous Job Search (`f1a54b98`)
- **Evidence**: 719 vacancies discovered, 23 verified submitted, 0 staged/CAPTCHA, 5 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-04 05:35 UTC (2e278c0f)
- **Task**: Autonomous Job Search (`2e278c0f`)
- **Evidence**: 810 vacancies discovered, 12 verified submitted, 0 staged/CAPTCHA, 5 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-04 20:28 UTC (2c1951c7)
- **Task**: Autonomous Job Search (`2c1951c7`)
- **Evidence**: 819 vacancies discovered, 14 verified submitted, 0 staged/CAPTCHA, 0 uncertain
- **Stop Reason**: goal_satisfied

### Run Receipt — 2026-12-04 21:01 UTC (1e790552)
- **Task**: Autonomous Job Search (`1e790552`)
- **Evidence**: 873 vacancies discovered, 4 verified submitted, 0 staged/CAPTCHA, 0 uncertain
- **Stop Reason**: goal_satisfied

### Run Receipt — 2026-12-04 21:13 UTC (8cb914a6)
- **Task**: Autonomous Job Search (`8cb914a6`)
- **Evidence**: 917 vacancies discovered, 21 verified submitted, 0 staged/CAPTCHA, 44 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated

### Run Receipt — 2026-12-05 05:01 UTC (3efccd22)
- **Task**: Autonomous Job Search (`3efccd22`)
- **Evidence**: 716 vacancies discovered, 92 verified submitted, 0 staged/CAPTCHA, 62 uncertain
- **Stop Reason**: bounded_round_exhausted_or_gated
