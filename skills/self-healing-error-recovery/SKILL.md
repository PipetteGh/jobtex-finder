---
name: self-healing-error-recovery
description: Deterministic + LLM-guided self-healing and error recovery for autonomous job applications. Classifies failures into actionable root-cause classes and executes bounded recovery pivots while respecting safety guardrails.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: reliability
---

# Self-Healing & Error Recovery

## Failure Classification & Automatic Healing Matrix

| Failure Class | Signals | Automated Self-Healing Action |
| --- | --- | --- |
| `transient_network` | timeout, ECONNRESET, net::ERR, 502/503/504 | Exponential backoff retry on the same canonical URL |
| `selector_drift` | no application form, submit button not found, empty fill | Screen Intelligence DOM snapshot + LLM `dom_guided` click/fill/submit repair |
| `validation_error` | missing required fields, invalid format, alert text | Learn exact field label → truthful CV-grounded fix + `field_repair` retry |
| `bot_blocked` | HTTP 403, Access Denied, empty SPA, blocked | Escalate domain to `stealth_camoufox` engine and persist `preferred_engine` |
| `no_form_aggregator` | wrapper listing with no apply trigger | `ats_web_search_fallback` to locate employer's direct ATS form |
| `expired_404` | 404, job closed, no longer accepting applications | Clean terminal skip (zero wasted retries or CVs) |
| `captcha_human_gate` | visible CAPTCHA, Turnstile, Security check, MFA/login wall | Pause/report cleanly for human action — NEVER bypass |

## Resilience Invariants
- Workers emit 10s heartbeats; stale intents (>90s) are automatically reclaimed with exponential backoff.
- Startup recovery (`RecoverOnStartup`) resumes interrupted `running` tasks and resets stale intents without losing PostgreSQL state.
- Independent Submission Auditor verifies confirmation proof before marking any application `submitted`.
