---
name: api-security-audit
description: Defensive OWASP API Top 10 & BugHunter-methodology security verification checklist covering BOLA/IDOR ownership checks, BFLA role gates, strict CORS origin validation, secret redaction, SSRF egress isolation, rate limiting, and modern HTTP security headers.
version: 1.0.0
author: Jobtex-Finder Security Engineering
tags:
  - security
  - owasp
  - api-audit
  - defense-in-depth
  - rbac
  - idor
---

# Defensive API & Application Security Audit (`api-security-audit`)

## Core Security Gates (Verified Across All Jobtex-Finder Endpoints)

1. **BOLA / IDOR Prevention (Object-Level Ownership):**
   - Every `{id}` endpoint (`tasks`, `applications`, `approvals`, `documents`, `llm/providers`, `browser/sessions`, `notifications`, `chat/conversations`, `traces/search`, `notifications/classify-email`) MUST verify `user_id` or `candidate_id` ownership against the authenticated JWT user before reading or mutating any row.
2. **BFLA Prevention (Function-Level Role Isolation):**
   - Global or administrative endpoints (`GET/PUT /api/settings`, `POST/PUT/DELETE /api/agent-definitions`, `POST/PUT /api/portals`, `PUT /api/llm/roles`, `POST /api/mcp/servers/*/call`, `PUT /api/tools/*`, `POST/PUT/DELETE /api/guardrails`, `POST /api/system/backup`) MUST enforce `requireRole("admin", ...)`.
   - Super Admin endpoints (`/api/superadmin/*`, `GET /api/logs`, `GET /api/logs/stream`) MUST enforce `requireSuperAdmin(...)` (`403 Forbidden` for all non-superadmin users).
3. **Secret & Credential Redaction:**
   - Never expose `*_enc`, `*password*`, `*secret*`, or `*token*` values in generic settings or telemetry APIs. Encrypt secrets at rest with AES-256-GCM + table/column AAD.
4. **Strict CORS Origin Validation:**
   - Never match `Origin` via naive `HasPrefix("http://localhost:")` (which can be bypassed by `http://localhost:3000.evil.com`). Always parse `Origin` with `url.Parse` and match exact `Hostname()` (`localhost`, `127.0.0.1`, or explicit `CORSAllowedOrigins`) plus `Vary: Origin`.
5. **Defense-in-Depth HTTP Security Headers & Rate Limiting:**
   - Emit `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy`, `Cross-Origin-Opener-Policy: same-origin`, `X-Permitted-Cross-Domain-Policies: none`, and `Strict-Transport-Security` over TLS.
   - Rate-limit login, registration OTP, password change, and setup endpoints.
6. **SSRF & Path Traversal Confinement:**
   - Isolate LLM Router's `EgressGuard` clone from general web-scraping `EgressGuard`; unconditionally block cloud metadata (`169.254.0.0/16`), link-local, and `0.0.0.0/8`.
   - Confine all file download endpoints strictly to `DataDir` + per-user `candidate_id` ownership.
