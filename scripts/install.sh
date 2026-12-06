#!/usr/bin/env bash
set -euo pipefail

echo "=================================================================="
echo "  Jobtex-Finder — Automated Self-Hosting Installer"
echo "=================================================================="

SUDO=""
if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
  SUDO="sudo"
fi

detect_pkg_mgr() {
  if command -v apt-get >/dev/null 2>&1; then
    echo "apt"
  elif command -v dnf >/dev/null 2>&1; then
    echo "dnf"
  elif command -v yum >/dev/null 2>&1; then
    echo "yum"
  elif command -v apk >/dev/null 2>&1; then
    echo "apk"
  elif command -v pacman >/dev/null 2>&1; then
    echo "pacman"
  elif command -v brew >/dev/null 2>&1; then
    echo "brew"
  else
    echo "unknown"
  fi
}

PKG_MGR="$(detect_pkg_mgr)"
echo "[1/5] Detected package manager: ${PKG_MGR}"

install_pkg() {
  local pkg="$1"
  echo "  -> Installing missing package: ${pkg}..."
  case "${PKG_MGR}" in
    apt)
      ${SUDO} apt-get update -y
      ${SUDO} apt-get install -y "${pkg}"
      ;;
    dnf)
      ${SUDO} dnf install -y "${pkg}"
      ;;
    yum)
      ${SUDO} yum install -y "${pkg}"
      ;;
    apk)
      ${SUDO} apk add --no-cache "${pkg}"
      ;;
    pacman)
      ${SUDO} pacman -Sy --noconfirm "${pkg}"
      ;;
    brew)
      brew install "${pkg}"
      ;;
    *)
      echo "  [WARN] Unsupported package manager; please install '${pkg}' manually."
      return 1
      ;;
  esac
}

echo "[2/5] Checking required system packages (curl, git, python3, ca-certificates)..."
command -v curl >/dev/null 2>&1 || install_pkg curl
command -v git >/dev/null 2>&1 || install_pkg git
if ! command -v python3 >/dev/null 2>&1; then
  if [ "${PKG_MGR}" = "pacman" ]; then
    install_pkg python
  else
    install_pkg python3
  fi
fi

echo "[3/5] Checking Docker Engine & Docker Compose v2..."
if ! command -v docker >/dev/null 2>&1; then
  echo "  -> Docker not found. Installing Docker Engine..."
  if [ "${PKG_MGR}" = "brew" ]; then
    brew install --cask docker || true
  elif [ "${PKG_MGR}" = "apk" ]; then
    install_pkg docker
    install_pkg docker-cli-compose
  else
    curl -fsSL https://get.docker.com | ${SUDO} sh
  fi
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "  -> Docker Compose v2 plugin not found. Installing..."
  case "${PKG_MGR}" in
    apt) install_pkg docker-compose-plugin ;;
    dnf|yum) install_pkg docker-compose-plugin ;;
    apk) install_pkg docker-cli-compose ;;
    pacman) install_pkg docker-compose ;;
    *) echo "  [WARN] Please install docker-compose-plugin manually." ;;
  esac
fi

if [ "$(uname -s)" = "Darwin" ]; then
  if ! docker info >/dev/null 2>&1; then
    echo "  -> Launching Docker Desktop on macOS and waiting for engine..."
    open -a Docker || true
    for _ in $(seq 1 45); do
      sleep 2
      if docker info >/dev/null 2>&1; then
        break
      fi
    done
  fi
elif command -v systemctl >/dev/null 2>&1; then
  if ! ${SUDO} systemctl is-active --quiet docker 2>/dev/null; then
    echo "  -> Starting Docker daemon..."
    ${SUDO} systemctl enable --now docker || true
  fi
fi

echo "[4/5] Preparing environment configuration..."
if [ ! -f ".env" ] && [ -f ".env.example" ]; then
  cp .env.example .env
  echo "  -> Created .env from .env.example"
fi

echo "[5/6] Building & starting Jobtex-Finder Docker stack..."
COMPOSE_FILE="docker-compose.yml"
if [ "${USE_GHCR:-0}" = "1" ] && [ -f "docker-compose.ghcr.yml" ]; then
  COMPOSE_FILE="docker-compose.ghcr.yml"
  ${SUDO} docker compose -f "${COMPOSE_FILE}" pull
  ${SUDO} docker compose -f "${COMPOSE_FILE}" up -d
else
  ${SUDO} docker compose -f "${COMPOSE_FILE}" up -d --build
fi

echo "[6/6] Enabling automatic background startup on system reboot..."
INSTALL_DIR="$(pwd)"
if [ "$(uname -s)" = "Darwin" ]; then
  PLIST_DIR="${HOME}/Library/LaunchAgents"
  PLIST_PATH="${PLIST_DIR}/com.jobtex.finder.plist"
  mkdir -p "${PLIST_DIR}" "${INSTALL_DIR}/data/logs"
  cat > "${PLIST_PATH}" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.jobtex.finder</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/bash</string>
    <string>-lc</string>
    <string>open -a Docker || true; for i in \$(seq 1 45); do docker info >/dev/null 2>&1 &amp;&amp; break; sleep 2; done; cd "${INSTALL_DIR}" &amp;&amp; docker compose -f "${COMPOSE_FILE}" up -d</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>StandardOutPath</key>
  <string>${INSTALL_DIR}/data/logs/launchd.out.log</string>
  <key>StandardErrorPath</key>
  <string>${INSTALL_DIR}/data/logs/launchd.err.log</string>
</dict>
</plist>
EOF
  launchctl unload "${PLIST_PATH}" >/dev/null 2>&1 || true
  launchctl load "${PLIST_PATH}" >/dev/null 2>&1 || true
  echo "  -> Installed macOS LaunchAgent (${PLIST_PATH}) for automatic reboot startup."
elif command -v systemctl >/dev/null 2>&1; then
  SERVICE_PATH="/etc/systemd/system/jobtex-finder.service"
  ${SUDO} tee "${SERVICE_PATH}" >/dev/null <<EOF
[Unit]
Description=Jobtex-Finder Autonomous Job Discovery Platform
Requires=docker.service
After=docker.service network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=${INSTALL_DIR}
ExecStart=/usr/bin/docker compose -f ${COMPOSE_FILE} up -d
ExecStop=/usr/bin/docker compose -f ${COMPOSE_FILE} down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
EOF
  ${SUDO} systemctl daemon-reload || true
  ${SUDO} systemctl enable jobtex-finder.service || true
  echo "  -> Installed and enabled Linux systemd service (${SERVICE_PATH}) for automatic reboot startup."
fi

echo ""
echo "=================================================================="
echo "  Jobtex-Finder is now running!"
echo "=================================================================="
echo "  Web Interface       : http://localhost:9387"
echo "  Super Admin Console : http://localhost:9387/superadmin"
echo ""
echo "  DEFAULT SUPER ADMIN CREDENTIALS (Save these safely!):"
echo "    Username : admin"
echo "    Email    : admin@jobtex.local"
echo "    Password : Pa\$\$@w0rd"
echo ""
echo "  NOTE: Super Admin features (user stats, Google/Gmail connected"
echo "        overview, and ipwho.is visitor logs) are strictly"
echo "        restricted to the Super Admin role."
echo "=================================================================="
