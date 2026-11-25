#!/usr/bin/env bash
set -euo pipefail
echo "[migrate] Migrations execute automatically on backend startup inside PostgreSQL transactions."
echo "[migrate] Verifying applied migrations table in PostgreSQL..."
source .env 2>/dev/null || true
docker compose exec -T postgres psql -U "${POSTGRES_USER:-jobtex}" -d "${POSTGRES_DB:-jobtex}" \
  -c "SELECT name, left(sha256, 16) AS sha256_prefix, applied_at FROM schema_migrations ORDER BY name;"
