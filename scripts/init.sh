#!/usr/bin/env bash
set -euo pipefail

echo "=== Jobtex-Finder Initialization ==="
if [ ! -f .env ]; then
  cp .env.example .env
  echo "[init] Created .env from .env.example — edit POSTGRES_PASSWORD & REDIS_PASSWORD before production use."
fi

mkdir -p keys skills data backups
docker compose up -d --build

echo "[init] Waiting for backend health on http://localhost:${JOBTEX_PORT:-9387}/api/health ..."
for i in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:${JOBTEX_PORT:-9387}/api/health" >/dev/null 2>&1; then
    echo "[init] Service healthy!"
    break
  fi
  sleep 2
done

echo "[init] First-run setup token (if no admin exists yet):"
docker compose logs backend | grep -E "Setup token|listening on" | tail -n 5 || true
echo "[init] Open http://localhost:${JOBTEX_PORT:-9387}/setup"
