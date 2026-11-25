#!/usr/bin/env bash
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-./backups}"
KEEP="${KEEP:-14}"
TS="$(date -u +%Y%m%d-%H%M%S)"
mkdir -p "$BACKUP_DIR"

source .env 2>/dev/null || true
PG_USER="${POSTGRES_USER:-jobtex}"
PG_DB="${POSTGRES_DB:-jobtex}"

OUT_SQL="${BACKUP_DIR}/jobtex-db-${TS}.sql.gz"
echo "[backup] Dumping PostgreSQL database ${PG_DB} to ${OUT_SQL} ..."
docker compose exec -T postgres pg_dump -U "$PG_USER" -d "$PG_DB" | gzip -9 > "$OUT_SQL"

if [ "${1:-}" = "--with-data" ]; then
  OUT_DATA="${BACKUP_DIR}/jobtex-data-${TS}.tar.gz"
  echo "[backup] Archiving keys & runtime data to ${OUT_DATA} ..."
  tar -czf "$OUT_DATA" keys skills 2>/dev/null || true
fi

# Rotate old backups
ls -1t "${BACKUP_DIR}"/jobtex-db-*.sql.gz 2>/dev/null | tail -n +"$((KEEP + 1))" | xargs -r rm -f
echo "[backup] Complete: ${OUT_SQL}"
