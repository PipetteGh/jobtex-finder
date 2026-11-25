# Contributing to Jobtex-Finder

1. Fork and clone the repository.
2. Follow the modular layout:
   - `backend/` — Go 1.24+ orchestration engine & PostgreSQL persistence (`gofmt`, `go vet ./...`, `go test -p 1 ./...`).
   - `browser-service/` — TypeScript Playwright microservice (`npm run build && npm test`).
   - `frontend/` — Next.js App Router TypeScript dashboard (`npm run typecheck && npm run build && npm test`).
3. **Mandatory Engineering Standards**:
   - Never commit plaintext secrets or bypass SSRF, prompt-injection, CAPTCHA/MFA, or approval controls.
   - Never write destructive schema resets; add new numbered SQL migration files under `backend/internal/db/migrations/`.
   - Never submit automated tests against real external employers — use the local Mock Employer Test Portal (`/mock-employer`).
   - Run `./scripts/verify.sh` before opening a pull request.
