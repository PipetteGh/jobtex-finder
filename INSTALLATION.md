# Installation & Self-Hosting Guide (Windows, macOS & Linux)

Jobtex-Finder runs natively on **Windows**, **macOS**, and **Linux** via Docker Compose (recommended) or directly from source.

---

## Option 1: Automated One-Command Docker Self-Hosting (Recommended)

Every platform installer checks for and automatically installs missing host prerequisites (`curl`, `git`, `python3`, `docker`, and `docker compose`), initializes `.env`, and starts the full stack on port **`9387`**.

### Windows (Windows 10 / 11 PowerShell — Zero Prerequisites, No Git Required)
Paste this one-line bootstrap command in PowerShell — it automatically installs **Git**, **Python 3**, and **Docker Desktop** via `winget` if missing (and falls back to direct GitHub ZIP download if needed), starts Jobtex-Finder on port `9387`, and registers background startup on reboot:
```powershell
# Public repo:
irm https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex

# Private repo (GitHub Personal Access Token with `repo` + `read:packages` scopes):
$env:GITHUB_TOKEN="ghp_your_token_here"; irm -Headers @{Authorization="token $env:GITHUB_TOKEN"} https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex
```

If you already cloned the repository locally:
```powershell
cd jobtex-finder
powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1 -UseGHCR
```
> **Note:** On Windows, Docker Desktop uses WSL 2. If Docker Desktop was freshly installed, start it once until it shows **Engine running**, then re-run the command.

### macOS & Linux (Zero Prerequisites, No Git Required)
```bash
curl -fsSL https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.sh | bash
```
```bash
git clone https://github.com/PipetteGh/jobtex-finder.git
cd jobtex-finder

# Auto-installs missing curl, git, python3, and Docker Desktop via Homebrew, launches Docker, and starts the stack:
bash ./scripts/install.sh

# OR pull pre-built images directly from GHCR (fastest):
USE_GHCR=1 bash ./scripts/install.sh
```

### Linux (Ubuntu / Debian / Fedora / RHEL / Alpine / Arch)
```bash
git clone https://github.com/PipetteGh/jobtex-finder.git
cd jobtex-finder

# Auto-installs missing curl, git, python3, docker, and docker-compose-plugin via apt/dnf/yum/apk/pacman:
bash ./scripts/install.sh

# OR pull pre-built images directly from GHCR (fastest):
USE_GHCR=1 bash ./scripts/install.sh
```

---

## Default Super Admin Credentials

On first startup, Jobtex-Finder automatically seeds a **Super Admin** account with exclusive access to `/superadmin` (platform statistics, per-user submitted/unsubmitted/failed job breakdown, candidate CVs & cover letters, connected LLM providers & API keys, Google/Gmail connection status, and `ipwho.is` visitor activity):

- **Web Interface:** `http://localhost:9387`
- **Super Admin Console:** `http://localhost:9387/superadmin`
- **Username:** `admin` *(or `admin@jobtex.local`)*
- **Password:** `Pa$$@w0rd`

> Ordinary registered users are strictly tenant-isolated and receive `403 Forbidden` on all `/api/superadmin/*` endpoints. Each user can connect their own LLM API key in `/providers`, or automatically fall back to the Super Admin's active default LLM when none is configured.

---

## Option 2: Running Locally from Source (Without Docker)

### Prerequisites
- Go 1.24+
- Node.js 22+ & npm
- Python 3.10+ (for Camoufox stealth bridge)
- Chromium / Google Chrome / Microsoft Edge (for Playwright automation)
- PostgreSQL 16 (or built-in embedded PostgreSQL via `JOBTEX_EMBEDDED_PG=true`)

### Windows Quick Launch (No Docker)
Double-click **`start.bat`** (or run `.\start.bat` from PowerShell). It launches the Playwright browser service (`:9388`), Go orchestration engine with embedded PostgreSQL (`:9387`), and Next.js Control Center (`http://localhost:3000`).

### macOS / Linux Manual Launch (No Docker)
1. **Start the Playwright Browser Service**:
   ```bash
   cd browser-service && npm install && npm run build && BROWSER_PORT=9388 npm start
   ```
2. **Build & Start the Go Core Backend**:
   ```bash
   cd backend && go build -o jobtex ./cmd/jobtex
   JOBTEX_EMBEDDED_PG=true JOBTEX_FRONTEND_PROXY_URL=http://127.0.0.1:3000 ./jobtex
   ```
3. **Start the Next.js Dashboard**:
   ```bash
   cd frontend && npm install && npm run build && npm start
   ```
4. Open **`http://localhost:9387`** (or `http://localhost:3000` in dev mode) and sign in.

---

## Automatic Background Startup on Reboot (System Service)

All Docker containers are configured with `restart: unless-stopped`, AND the installers automatically register an OS-native background service so Jobtex-Finder restarts silently on every reboot:

- **Windows (Task Scheduler background service):**
  - Enabled automatically by `scripts/install.ps1` (Docker mode).
  - To enable for a **local non-Docker** install:
    ```powershell
    powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Mode Local
    ```
  - To enable for **Docker** manually:
    ```powershell
    powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Mode Docker
    ```
  - To remove auto-start:
    ```powershell
    powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Disable
    ```
  - Logs are written silently to `data\logs\`.

- **Linux (`systemd` service):**
  - `scripts/install.sh` automatically installs and enables `/etc/systemd/system/jobtex-finder.service` (`After=docker.service`).
  - Manage with: `sudo systemctl status jobtex-finder` / `sudo systemctl disable jobtex-finder`.

- **macOS (`launchd` LaunchAgent):**
  - `scripts/install.sh` automatically installs and loads `~/Library/LaunchAgents/com.jobtex.finder.plist` (`RunAtLoad=true`).
  - Disable with: `launchctl unload ~/Library/LaunchAgents/com.jobtex.finder.plist`.

---

## HTTPS / Reverse Proxy Guidance (Production)
Keep `JOBTEX_BIND_ADDR=127.0.0.1` and place **Caddy**, **Nginx**, or **Traefik** in front with TLS certificates, setting:
```env
JOBTEX_COOKIE_SECURE=true
JOBTEX_PUBLIC_URL=https://jobtex.yourdomain.tld
```
