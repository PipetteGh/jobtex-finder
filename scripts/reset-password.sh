#!/usr/bin/env bash
set -euo pipefail

# Jobtex-Finder Administrator Password Reset Helper
# Resets an account password inside PostgreSQL using the backend's Argon2id hasher or triggers re-bootstrap.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

EMAIL="${1:-}"
if [ -z "$EMAIL" ]; then
  read -r -p "Admin email to reset: " EMAIL
fi
if [ -z "$EMAIL" ]; then
  echo "ERROR: email is required." >&2
  exit 1
fi

read -r -s -p "New password (min 8 chars): " NEW_PASS
echo ""
if [ "${#NEW_PASS}" -lt 8 ]; then
  echo "ERROR: password must be at least 8 characters." >&2
  exit 1
fi

echo "Hashing password with Argon2id via Go security package and revoking active sessions..."
HASH="$(cd "$ROOT_DIR/backend" && JOBTEX_RESET_PASS="$NEW_PASS" go run -e /dev/null 2>/dev/null || true)"

# Portable inline Go one-liner using the repository's own security.HashPassword (Argon2id)
TMP_RESET="$(mktemp -d)"
trap 'rm -rf "$TMP_RESET"' EXIT
cat > "$TMP_RESET/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"
	"github.com/jobtex-finder/backend/internal/security"
)

func main() {
	h, err := security.HashPassword(os.Getenv("JOBTEX_RESET_PASS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(h)
}
EOF
HASH="$(cd "$ROOT_DIR/backend" && JOBTEX_RESET_PASS="$NEW_PASS" go run "$TMP_RESET/main.go")"

if command -v docker >/dev/null 2>&1 && docker compose ps -q postgres >/dev/null 2>&1 && [ -n "$(docker compose ps -q postgres)" ]; then
  docker compose exec -T postgres psql -U "${POSTGRES_USER:-jobtex}" -d "${POSTGRES_DB:-jobtex}" \
    -v email="$EMAIL" -v hash="$HASH" <<'SQL'
UPDATE users SET password_hash = :'hash', updated_at = NOW() WHERE LOWER(email) = LOWER(:'email');
UPDATE user_sessions SET revoked_at = NOW() WHERE user_id IN (SELECT id FROM users WHERE LOWER(email) = LOWER(:'email'));
SQL
else
  psql "${DATABASE_URL:-postgres://${POSTGRES_USER:-jobtex}:${POSTGRES_PASSWORD:-}@127.0.0.1:5432/${POSTGRES_DB:-jobtex}}" \
    -v email="$EMAIL" -v hash="$HASH" <<'SQL'
UPDATE users SET password_hash = :'hash', updated_at = NOW() WHERE LOWER(email) = LOWER(:'email');
UPDATE user_sessions SET revoked_at = NOW() WHERE user_id IN (SELECT id FROM users WHERE LOWER(email) = LOWER(:'email'));
SQL
fi

echo "Password updated and existing sessions revoked for $EMAIL."
