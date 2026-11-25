#!/usr/bin/env bash
set -euo pipefail

# Jobtex-Finder Local Source Development Runner (Embedded PG16 + Browser Service + Go API + Next.js Dev)
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export JOBTEX_EMBEDDED_PG="${JOBTEX_EMBEDDED_PG:-true}"
export JOBTEX_LISTEN_ADDR="${JOBTEX_LISTEN_ADDR:-127.0.0.1:9387}"
export JOBTEX_BROWSER_SERVICE_URL="${JOBTEX_BROWSER_SERVICE_URL:-http://127.0.0.1:9388}"
export JOBTEX_SKILL_DIR="$ROOT_DIR/skills"
export BROWSER_PORT="${BROWSER_PORT:-9388}"
export NEXT_PUBLIC_API_URL="${NEXT_PUBLIC_API_URL:-http://127.0.0.1:9387}"

PIDS=()
cleanup() {
  echo ""
  echo "Stopping Jobtex-Finder dev processes..."
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
}
trap cleanup INT TERM EXIT

echo "==> Starting Playwright Browser Service on :$BROWSER_PORT ..."
(cd "$ROOT_DIR/browser-service" && npm run build && node dist/index.js) &
PIDS+=($!)

echo "==> Starting Go Orchestration Engine on $JOBTEX_LISTEN_ADDR (embedded PG=$JOBTEX_EMBEDDED_PG) ..."
(cd "$ROOT_DIR/backend" && go run ./cmd/jobtex) &
PIDS+=($!)

echo "==> Starting Next.js 15 Dashboard on http://localhost:3000 ..."
(cd "$ROOT_DIR/frontend" && npm run dev) &
PIDS+=($!)

wait
