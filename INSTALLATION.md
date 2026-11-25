# Installation Guide

## Option 1: Docker Compose (Recommended Self-Hosted Deployment)

### Prerequisites
- Linux, macOS, or Windows workstation/server with Docker Engine & Docker Compose v2 (`docker compose version`).
- Optional: local Ollama (`http://localhost:11434`) or API keys for OpenAI, Anthropic, DeepSeek, or Gemini.

### Quick Start
```bash
git clone <JOBTEX-FINDER-REPOSITORY>
cd Jobtex-Finder
cp .env.example .env
# Edit .env to set strong POSTGRES_PASSWORD, REDIS_PASSWORD, and JOBTEX_BROWSER_SERVICE_TOKEN
docker compose up -d --build
```

Or run the automated initialization helper:
```bash
./scripts/init.sh
```

### First-Run Setup
1. Retrieve the one-time setup token printed by the backend container:
   ```bash
   docker compose logs backend | grep "Setup token"
   ```
2. Open **http://localhost:9387/setup** (bound to `127.0.0.1` by default so the management interface is not exposed publicly).
3. Enter the one-time setup token and create your administrator account.

## Option 2: Running Locally from Source (Without Docker)

### Prerequisites
- Go 1.24+
- Node.js 22+ & npm
- Chromium / Google Chrome / Microsoft Edge installed (for Playwright automation)
- PostgreSQL 16 (or enable built-in embedded PostgreSQL via `JOBTEX_EMBEDDED_PG=true` for single-host development)

### Steps
1. **Start the Playwright Browser Service**:
   ```bash
   cd browser-service
   npm install
   npm run build
   BROWSER_PORT=9388 npm start
   ```
2. **Build & Start the Go Core Orchestration Backend**:
   ```bash
   cd backend
   go build -o jobtex ./cmd/jobtex
   JOBTEX_EMBEDDED_PG=true JOBTEX_FRONTEND_PROXY_URL=http://127.0.0.1:3000 ./jobtex
   ```
   *(For external PostgreSQL, set `JOBTEX_PG_HOST`, `JOBTEX_PG_PORT`, `JOBTEX_PG_USER`, `JOBTEX_PG_PASSWORD`, `JOBTEX_PG_DBNAME` instead of `JOBTEX_EMBEDDED_PG=true`.)*
3. **Start the Next.js Dashboard**:
   ```bash
   cd frontend
   npm install
   npm run build
   npm start
   ```
4. Open **http://localhost:9387** and complete `/setup`.

## HTTPS / Reverse Proxy Guidance
Keep `JOBTEX_BIND_ADDR=127.0.0.1` and place Caddy, Nginx, or Traefik in front with TLS certificates, setting `JOBTEX_COOKIE_SECURE=true` and `JOBTEX_PUBLIC_URL=https://jobtex.yourdomain.tld`.
