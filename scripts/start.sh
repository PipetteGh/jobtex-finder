#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

# Run prerequisite check & installer if curl, python3, docker, or docker compose is missing
if ! command -v curl >/dev/null 2>&1 || ! command -v python3 >/dev/null 2>&1 || ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
  echo "[Jobtex-Finder] Missing system prerequisites detected — running scripts/install.sh..."
  exec bash "${SCRIPT_DIR}/install.sh"
fi

docker compose up -d --build

echo ""
echo "=================================================================="
echo "  Jobtex-Finder is up on http://localhost:9387"
echo "  Super Admin Console : http://localhost:9387/superadmin"
echo "  Super Admin Login   : username=admin  password=Pa\$\$@w0rd"
echo "=================================================================="
