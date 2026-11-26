---
name: playwright-browser-ops
description: Manage isolated Playwright browser sessions, persistent portal auth state (cookies/storageState), DOM attribute inspection, and screenshot/trace diagnostics for recruitment portals.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: browser-automation
  roles: browser_automation,job_discovery
---

# Playwright Browser Operations & Persistent Session Playbook

Use this skill whenever operating Jobtex-Finder's isolated Playwright Chromium microservice (`browser-service`) against JavaScript-rendered job boards, multi-step ATS portals, or authenticated employer accounts.

## Session Isolation & Persistence
- Allocate one isolated persistent profile per portal (`browser_sessions.id`) so cookies, `localStorage`, and `sessionStorage` never leak across unrelated employers.
- When a portal requires interactive sign-in (LinkedIn, StepStone, Workday, XING), launch an interactive capture session (`POST /api/browser/sessions`), let the operator authenticate directly in the browser, and encrypt the resulting `storageState` via AES-256-GCM before persisting (`POST /api/browser/sessions/{id}/capture`).
- Always clean up ephemeral incognito contexts immediately after form analysis or job discovery to prevent zombie Chromium processes.

## Smart, Low-Noise Browsing Rules
- **Single-Pass Inspection**: Inspect a target page once (`analyze-form`) before attempting any form fill or submission. Never reload or hammer the same URL repeatedly.
- **Early Abort on External Redirects / Non-Forms**: If a job board page lacks real application fields (`first_name`, `last_name`, `cv`/`resume` upload) or redirects externally, stop immediately without touching footer/newsletter/subscribe forms.
- **Polite Egress & Jitter**: Respect per-host rate limits (`429`/`503` `Retry-After` backoff), use randomized human-like pacing (`450ms-1000ms`), and prefer `quiet` or `balanced` egress profiles to minimize website noise.
- **DOM & Element Inspection**: Inspect BOTH visible `innerText` and hidden multi-step panel `textContent` when detecting required fields, `input[type=file]` upload slots, and legal/GDPR/work-authorization declarations.
- **Diagnostic Screenshots**: Capture full-page diagnostic screenshots into `data/screenshots/` before submission, on any validation error, and on confirmation receipts.

## Deep References
- [Session Isolation & Lifecycle](references/session-management.md)
- [Encrypted Storage State & Cookies](references/storage-state.md)
- [DOM Form Field & Attribute Inspection](references/element-attributes.md)
