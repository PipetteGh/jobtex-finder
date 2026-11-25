#!/usr/bin/env bash
set -euo pipefail

# Jobtex-Finder Safe Upgrade Script (Pull -> Backup -> Rebuild -> Rolling Restart -> Health Check)
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "==> [1/5] Backing up database & keys before upgrade..."
if [ -x "$ROOT_DIR/scripts/backup.sh" ]; then
  "$ROOT_DIR/scripts/backup.sh" || echo "WARN: backup skipped (database not currently running)."
fi

echo "==> [2/5] Pulling latest source updates (if git remote configured)..."
if git remote get-url origin >/dev/null 2>&1; then
  git pull --ff-only
else
  echo "INFO: No git remote 'origin' configured; rebuilding from local workspace."
fi

echo "==> [3/5] Rebuilding Docker images..."
docker compose build --pull

echo "==> [4/5] Applying updates via Docker Compose..."
docker compose up -d

echo "==> [5/5] Verifying live API health..."
for i in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:${JOBTEX_PORT:-9387}/api/health" >/dev/null 2>&1; then
    echo "Jobtex-Finder upgraded and healthy at http://localhost:${JOBTEX_PORT:-9387}"
    exit 0
  fi
  sleep 2
done
echo "ERROR: Backend health check did not pass within 60s." >&2
exit 1
