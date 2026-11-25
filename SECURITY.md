# Security Architecture & Policy

Jobtex-Finder processes sensitive personal career records, resumes, API credentials, and authenticated browser sessions. Security controls are enforced by default.

## Implemented Security Controls
1. **Authentication & RBAC**:
   - Passwords hashed using **Argon2id** (`m=64MiB, t=2, p=4`, 16-byte random salt, constant-time verification).
   - First-run initialization protected by a cryptographically random **one-time Setup Token** logged only to startup output.
   - Session tokens are signed **HS256 JWTs** cross-checked against revocable PostgreSQL `user_sessions` rows (supporting immediate logout revocation).
   - Role-based access control (`admin`, `operator`, `viewer`) enforced on user provisioning, settings, MCP servers, skill installation, and backups.
2. **Encryption at Rest**:
   - All LLM API keys, MCP auth headers, notification credentials, encrypted browser storage states, and backup snapshots are sealed with **AES-256-GCM** using random per-value nonces and table/column Additional Authenticated Data (`table.column`).
   - Keys (`secret.key`, `jwt.key`) reside in `JOBTEX_KEY_DIR` (`0700` dir, `0600` files) separate from browsable `JOBTEX_DATA_DIR`.
3. **SSRF & Network Egress Protection**:
   - Both the Go backend (`security.EgressGuard` with dial-time IP pinning and redirect re-validation) and Playwright microservice (`egressGuard.ts` with request route interception) block RFC1918 private networks, loopback, CGNAT (`100.64.0.0/10`), non-HTTP(S) schemes, and cloud metadata (`169.254.169.254`) unless explicitly allowlisted by `host:port`.
4. **Prompt Injection Defense**:
   - All job descriptions, scraped HTML, uploaded CVs, LinkedIn exports, recruiter emails, and MCP tool outputs are enclosed in per-call cryptographic nonce delimiters (`<<<UNTRUSTED_DATA:<nonce>...>>>`) with explicit data-only framing.
5. **File Upload Hardening**:
   - Strict extension allow-list (`.pdf`, `.docx`, `.doc`, `.txt`, `.json`), magic-byte header validation, 20 MiB size cap, executable/EICAR signature rejection, optional live **ClamAV `INSTREAM`** TCP integration, and path-traversal confinement on all document downloads.
6. **Ethical Automation & Human-in-the-Loop Controls**:
   - **Never bypasses CAPTCHA, MFA, login walls, or anti-bot safeguards**: workers pause cleanly and notify the user.
   - **Legal, work-authorization, background-check, and GDPR/diversity declarations** always require explicit operator authorization.
   - **Controlled Skills Sandbox**: discovered third-party skills are never executed automatically; they are inspected statically in an isolated sandbox, verified via SHA-256 hash, and require administrator approval before installation.
7. **Container Isolation & Audit Trail**:
   - All Docker services run with `no-new-privileges:true`, unprivileged container UIDs (`10001`), loopback-only host binding by default, rate limiting on auth & API routes, and immutable PostgreSQL `audit_logs`.
