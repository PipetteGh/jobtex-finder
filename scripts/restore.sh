#!/usr/bin/env bash
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "Usage: $0 <path-to-jobtex-db-backup.sql.gz>"
  exit 1
fi

BACKUP_FILE="$1"
if [ ! -f "$BACKUP_FILE" ]; then
  echo "Backup file not found: $BACKUP_FILE"
  exit 1
fi

source .env 2>/dev/null || true
PG_USER="${POSTGRES_USER:-jobtex}"
PG_DB="${POSTGRES_DB:-jobtex}"

echo "[restore] Restoring ${BACKUP_FILE} into PostgreSQL database ${PG_DB} ..."
gunzip -c "$BACKUP_FILE" | docker compose exec -T postgres psql -U "$PG_USER" -d "$PG_DB"
echo "[restore] Restore completed. Restarting backend to trigger task recovery..."
docker compose restart backend
