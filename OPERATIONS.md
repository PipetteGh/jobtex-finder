# Operations, Maintenance & Backup Guide

## Common Lifecycle Commands

```bash
# Start full Docker Compose stack
./scripts/start.sh        # or: docker compose up -d --build

# Stop cleanly (preserves all volumes, tasks, and checkpoints)
./scripts/stop.sh         # or: docker compose down

# View structured logs
docker compose logs -f backend browser-service

# Restart backend (verifies autonomous task restart recovery)
docker compose restart backend

# Update safely (automated backup + pull + rebuild + health verification)
./scripts/update.sh

# Reset forgotten administrator password (Argon2id + revoke active sessions)
./scripts/reset-password.sh admin@example.com

# Local source development stack (Embedded PostgreSQL 16 + Playwright + Go + Next.js)
./scripts/dev.sh          # Linux/macOS (or start.bat on Windows)

# Run full automated verification suite (Go + Real PG + Playwright + Frontend)
./scripts/verify.sh
```

## Database Migrations
Migrations live in `backend/internal/db/migrations/*.sql` and execute automatically inside PostgreSQL transactions on every startup, recording file names and SHA-256 checksums in `schema_migrations`. Published migrations are never edited destructively; schema changes always migrate forward.

## Backup & Restore
### Creating Backups
1. **CLI PostgreSQL Dump + Keys Archive**:
   ```bash
   ./scripts/backup.sh --with-data
   ```
   Stores gzipped SQL dumps in `./backups/jobtex-db-<timestamp>.sql.gz` (14-day rotation) and archives `./keys` + `./skills`.
2. **Dashboard / API Encrypted Snapshot**:
   Click **Create Encrypted Backup** in **Settings** (`POST /api/system/backup`) to generate an AES-256-GCM sealed snapshot under `data/backups/`.

> **Critical**: Back up `./keys/` (`secret.key`, `jwt.key`) separately under strict access controls. Without `secret.key`, sealed API keys and browser sessions cannot be decrypted.

### Restoring Backups
```bash
./scripts/restore.sh backups/jobtex-db-<timestamp>.sql.gz
```
The script restores PostgreSQL and restarts `backend`, automatically recovering any active autonomous tasks.

## Troubleshooting
- **Ollama unreachable from Docker**: Ensure Ollama listens on `0.0.0.0:11434` (`OLLAMA_HOST=0.0.0.0`) and `JOBTEX_ALLOW_PRIVATE_ENDPOINTS` includes `host.docker.internal:11434`.
- **Browser service reports SSRF blocked**: Add approved internal targets to `BROWSER_ALLOW_PRIVATE_HOSTS` and `JOBTEX_ALLOW_PRIVATE_ENDPOINTS`.
- **Forgot admin setup token**: Run `docker compose logs backend | grep "Setup token"`.
- **Stalled worker intents**: The engine's stale-worker watcher automatically reclaims intents with missed heartbeats after 90s; restarting the backend also resets interrupted intents cleanly.
