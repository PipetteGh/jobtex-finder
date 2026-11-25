#!/usr/bin/env bash
set -euo pipefail

echo "=== 1. Go Backend Build, Vet & Real-Postgres Tests ==="
(cd backend && go vet ./... && go build ./cmd/jobtex && go test -p 1 -v ./...)

echo "=== 2. Playwright Browser Automation Service Build & Tests ==="
(cd browser-service && npm run build && npm test)

echo "=== 3. Next.js Frontend Typecheck, Build & Tests ==="
(cd frontend && npm run typecheck && npm run build && npm test)

echo "=== ALL VERIFICATION CHECKS PASSED ==="
