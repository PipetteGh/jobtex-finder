#!/usr/bin/env bash
set -euo pipefail

echo "=================================================================="
echo "  Jobtex-Finder — Zero-Prerequisite macOS / Linux Installer"
echo "=================================================================="

SUDO=""
if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
  SUDO="sudo"
fi

if ! command -v git >/dev/null 2>&1; then
  echo "[1/3] Git not found — installing Git automatically..."
  if command -v apt-get >/dev/null 2>&1; then
    ${SUDO} apt-get update -y && ${SUDO} apt-get install -y git curl
  elif command -v dnf >/dev/null 2>&1; then
    ${SUDO} dnf install -y git curl
  elif command -v yum >/dev/null 2>&1; then
    ${SUDO} yum install -y git curl
  elif command -v apk >/dev/null 2>&1; then
    ${SUDO} apk add --no-cache git curl bash
  elif command -v pacman >/dev/null 2>&1; then
    ${SUDO} pacman -Sy --noconfirm git curl
  elif command -v brew >/dev/null 2>&1; then
    brew install git curl
  fi
fi

INSTALL_DIR="${HOME}/jobtex-finder"
CLONE_URL="https://github.com/PipetteGh/jobtex-finder.git"
if [ -n "${GITHUB_TOKEN:-}" ]; then
  CLONE_URL="https://x-access-token:${GITHUB_TOKEN}@github.com/PipetteGh/jobtex-finder.git"
fi

echo "[2/3] Fetching Jobtex-Finder into ${INSTALL_DIR}..."
if [ -d "${INSTALL_DIR}/.git" ]; then
  cd "${INSTALL_DIR}"
  git pull origin main
else
  git clone "${CLONE_URL}" "${INSTALL_DIR}"
  cd "${INSTALL_DIR}"
fi

if [ -n "${GITHUB_TOKEN:-}" ] && command -v docker >/dev/null 2>&1; then
  echo "${GITHUB_TOKEN}" | docker login ghcr.io -u PipetteGh --password-stdin >/dev/null 2>&1 || true
fi

echo "[3/3] Running automated prerequisite & Docker installer..."
USE_GHCR="${USE_GHCR:-1}" bash "${INSTALL_DIR}/scripts/install.sh"
