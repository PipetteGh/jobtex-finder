<div align="center">

<img src="frontend/public/logo.svg" alt="Jobtex-Finder" width="84" />

# Jobtex-Finder

**Self-hosted autonomous multi-agent AI job discovery, CV/LinkedIn intelligence, and verifiable application automation platform.**

[![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![Next.js 15](https://img.shields.io/badge/Next.js-15-000000?logo=next.js&logoColor=white)](frontend/package.json)
[![PostgreSQL 16](https://img.shields.io/badge/PostgreSQL-16%20%2B%20pgvector-4169E1?logo=postgresql&logoColor=white)](backend/internal/db/migrations)
[![Playwright](https://img.shields.io/badge/Playwright-Chromium-2EAD33?logo=playwright&logoColor=white)](browser-service/package.json)
[![Docker GHCR](https://img.shields.io/badge/GHCR-Docker%20Packages-2496ED?logo=docker&logoColor=white)](https://github.com/PipetteGh/jobtex-finder/pkgs/container/jobtex-finder)
[![shadcn/ui AI SDK](https://img.shields.io/badge/UI-shadcn%2Fui%20%2B%20AI%20SDK-14B8A6)](frontend/src/components/AgentCopilotConsole.tsx)
[![License: MIT](https://img.shields.io/badge/License-MIT-10B981)](LICENSE)

[Quick Start](#quick-start) · [Screenshots](#screenshots) · [How It Works](#how-it-works) · [Features](#features) · [Installation](#installation) · [Configuration](#configuration) · [Operations](#operations) · [Architecture](#architecture) · [Security](#security)

</div>

---

Jobtex-Finder is a **self-hosted, multi-tenant autonomous multi-agent recruitment automation platform** designed for job seekers across **all professions, industries, and countries worldwide** (Canada, Germany, UK, Netherlands, Italy, Luxembourg, Denmark, Greece, Jordan, Türkiye, Europe, North America, MENA, and global remote hubs). Rather than a single-prompt chat wrapper, Jobtex-Finder runs a genuine PostgreSQL-backed closed-loop engine—coordinating a **Main Brain**, **Goal Agent**, **Planner**, **N concurrent Worker goroutines**, an isolated **4-slot Playwright Chromium browser microservice**, **Gmail TLS IMAP Auto-OTP & Follow-Up Completion**, and an **independent Verification Auditor** that requires concrete proof before marking any application submitted.

- **True Multi-Tenant User Isolation + Public Registration with 6-Digit Email OTP** — Each account owns strictly isolated tasks, dashboard KPIs, applications, approvals, vacancies, notifications, chat conversations, SSE live activity streams, and candidate profiles. When an admin enables **Allow Registration** in Settings, new users verify their email with a 6-digit TLS SMTP OTP code and step through an interactive **5-step `shadcn/ui` Onboarding Wizard**.
- **Connected Gmail Auto-OTP & Post-Application Follow-Up Completion** — Connect a Gmail App Password (AES-256-GCM encrypted) so Greenhouse/ATS verification security codes are automatically matched strictly to the target employer over TLS IMAP (`BODY.PEEK`, zero cross-employer theft) and submitted into the kept-alive browser session, while a background watcher automatically opens and completes employer follow-up continuation links using the exact position's tailored CV & Cover Letter.
- **Hands-Free `Auto-Approve & Consent All` or Manual Review Mode** — Switch seamlessly between human-in-the-loop review and hands-free auto-consent mode (with zero pending approval clutter, ironclad zero-payment checkout guardrails, and clean CAPTCHA logging without ever bypassing anti-bot gates).
- **Grounded Per-Vacancy CV, Work Experience & Cover Letter Tailoring** — Dynamically tailors the headline/tag, professional summary, verified skill order, **work-experience role framing & vacancy-aligned task bullets**, and EN/DE cover letters per job while keeping Education, LinkedIn, Email, Phone, Country, Company Names, and Employment Dates 100% immutable and factual—always uploaded with professional dynamic filenames (`CV_<FirstName>_<LastName>.pdf` & `Cover_Letter_<FirstName>_<LastName>.pdf`).
- **650+ Default-Seeded Global Portals & Live Direct ATS Feeds** — Ships out of the box with **651+ curated portals** seeded automatically into PostgreSQL on every fresh startup (including Canada, Italy, Luxembourg, Jordan, Germany, UK, Netherlands, Denmark, Greece, Türkiye, Europe, and Global remote boards) plus live direct ATS adapters (`ca_direct`, `it_direct`, `lu_direct`, `jo_direct`, `de_direct`, `nl_direct`, `dk_direct`, `gr_direct`, `tr_direct`, `uk_ashby`, `uk_greenhouse`, `ashby`, `greenhouse`, `lever`, `workable`, `arbeitnow`, `remotive`, `remoteok`, `smartrecruiters`).
- **Persistent Execution Checkpointing & Auto-Resume Watchdog** — Records durable checkpoints (`execution_checkpoints`) across tasks, workers, and applications; if the system restarts, network drops, or an LLM disconnects, the Resilience Watchdog automatically resumes from the exact saved checkpoint until the goal is achieved.
- **Verifiable Receipts, Bulk Actions & Task-Scoped ARTEX Graph Explorer** — Applications transition to `submitted` (immutable in PostgreSQL) **only** with concrete employer confirmation proof; manage applications with multi-select bulk **Retry / Withdraw / Delete**; and inspect per-task ARTEX Exploration Graphs + universal profession-agnostic self-learning `SKILL.md` playbooks (`universal-job-application-learner`, `universal-form-learner`, `greenhouse-otp-coordinator`, `gmail-application-followup`).

---

## Quick Start

### Option A — Pre-Built GitHub Container Registry (GHCR) Packages (Fastest)

Jobtex-Finder automatically publishes multi-arch container images to GitHub Packages on every push to `main` and release tag (`v*`):
- `ghcr.io/pipettegh/jobtex-finder:latest` (Go Core Orchestrator + built-in 12-skill playbook library)
- `ghcr.io/pipettegh/jobtex-finder-frontend:latest` (Next.js 15 Light-Mode Dashboard)
- `ghcr.io/pipettegh/jobtex-finder-browser:latest` (Isolated Playwright Chromium Microservice)

```bash
git clone https://github.com/PipetteGh/jobtex-finder.git
cd jobtex-finder
./scripts/init.sh
docker compose -f docker-compose.ghcr.yml pull
docker compose -f docker-compose.ghcr.yml up -d
```

### Option B — Build Locally with Docker Compose

```bash
git clone https://github.com/PipetteGh/jobtex-finder.git
cd jobtex-finder
./scripts/init.sh          # Generates .env with strong random Postgres/Redis/Browser secrets
./scripts/start.sh         # Builds & starts PostgreSQL 16 (pgvector), Redis 7, Playwright, Go Engine & Next.js UI
```

Open **`http://localhost:9387/setup`** and paste the one-time setup token printed in backend logs:

```bash
docker compose logs backend | grep "Setup token"
```

### Option C — Local Source Run (Zero External DB Required — Uses Embedded PostgreSQL 16)

- **Windows**: Double-click **`start.bat`** (launches Playwright Browser Service on `:9388`, Go Core Engine with Embedded PostgreSQL 16 on `:9387`, and Next.js 15 Dashboard on `:3000`).
- **Linux / macOS**: Run **`./scripts/dev.sh`**.

---

## Multi-Provider Workers, Role Routing & Rotation

Jobtex-Finder lets you mix local open-weights models and frontier cloud APIs across specialized agent roles—with **AES-256-GCM encryption** (using `table.column` AAD) for every stored API key:

| Capability | How Jobtex-Finder Implements It |
| --- | --- |
| **Supported Providers** | **Ollama** (local, auto `/api/tags` discovery), **Anthropic Claude**, **OpenAI**, **DeepSeek**, **Google Gemini**, and any **OpenAI-compatible** endpoint (vLLM, LiteLLM, OpenRouter, Azure). |
| **Per-Role Allocation** | Assign distinct providers/models to `main_brain`, `goal_agent`, `planner`, `job_analysis`, `cv_extraction`, `cover_letter`, `browser_worker`, and `auditor`. |
| **Failover & Round-Robin Rotation** | Attach an ordered `llm_profile_chain` per task with optional round-robin rotation (`llm_rotate: true`) and automatic failover on timeout, rate-limit, or degraded health. |
| **Private-CV Consent Guard** | Requests flagged `ContainsPrivateCV` are blocked from cloud providers unless the provider policy is `allowed` or the candidate explicitly enables `cloud_llm_data_consent`. |
| **Structured JSON Recovery** | `CompleteJSON` validates strict JSON responses and retries automatically on malformed outputs. |
| **Wire-Level LLM Audit Trail** | Every completion attempt writes tokens, cache reads/writes, USD cost, latency, truncated prompt/response, and errors into `llm_records` (`GET /api/llm/records` + `/llm-records` page). |
| **Token Usage & Cache-Hit Dashboard** | Interactive **Token Usage & Cost Telemetry** panel on the Overview Dashboard, `/llm-records`, and `/providers` (`GET /api/llm/usage/analytics`) featuring provider filter tabs, stacked daily bar charts (`7d` / `30d` / `3mo` / `6mo` / `1y`), uncached input vs. cache hits vs. output bars, cache-hit rate %, and per-model / per-agent-role / per-task USD breakdowns. |

---

## Screenshots

All screenshots below were captured directly from a running full-stack Jobtex-Finder deployment (real PostgreSQL 16 + Go Orchestration Engine + Playwright Chromium Microservice + Next.js 15 `shadcn/ui` AI SDK Dashboard) executing a live autonomous campaign.

| Overview Dashboard (Multi-Tenant KPIs, Recharts & Live Traces) | Applications (Multi-Select Bulk Retry/Delete & Verified Receipts) |
| --- | --- |
| ![Overview Dashboard](screenshots/overview.png) | ![Applications & Bulk Actions](screenshots/applications.png) |
| **Task-Scoped ARTEX Exploration Graph Explorer** | **Settings (Gmail Auto-OTP, Follow-Ups, Auto-Approve All & Registration)** |
| ![Task Graph Explorer](screenshots/graph-explorer.png) | ![Settings & Gmail Auto-OTP](screenshots/settings.png) |

<details>
<summary><strong>View 13 More Live Screenshots (2-Step Registration OTP, Tasks & Checkpoints, 651+ Global Portals, Universal Self-Learning Skills, Candidate & LinkedIn, Jobs, AI Agents Studio, Chat, Providers, LLM Records, Tools, Guardrails, Executions, Live Activity)</strong></summary>

<br />

| Public Self-Registration with 6-Digit Email OTP | Autonomous Tasks (Templates, Checkpoints & `/btw`) |
| --- | --- |
| ![Registration Email OTP](screenshots/register-otp.png) | ![Tasks & Steering](screenshots/tasks.png) |
| **651+ Default-Seeded Global Portals (CA, IT, LU, JO, DE, UK, NL, DK, GR, TR)** | **Universal Self-Learning Skills (`universal-form-learner`, `gmail-followup`)** |
| ![Global Portal Directory](screenshots/portals.png) | ![Skills Library](screenshots/skills-mcp.png) |
| **Candidate Profile, CV & Work Experience Tailoring** | **AI Agents Studio (`@shadcn/helpers/ai-sdk`)** |
| ![Candidate & LinkedIn](screenshots/candidate-linkedin.png) | ![AI Agents Studio](screenshots/agents-studio.png) |
| **Multi-Agent Chat (Per-User Isolated)** | **Job Opportunities & 8-Factor Weighted Match Breakdown** |
| ![Multi-Agent Chat](screenshots/chat.png) | ![Job Opportunities](screenshots/jobs.png) |
| **Multi-LLM Provider Router & Role Routing** | **Token Usage, Cache-Hit Rate & LLM Wire Records** |
| ![Multi-LLM Providers](screenshots/providers.png) | ![Token Usage & LLM Records](screenshots/llm-records.png) |
| **Tools Governance & Live Invocation Counts** | **Guardrails & Interception Policy Rules** |
| ![Tools Governance](screenshots/tools.png) | ![Guardrails Rules](screenshots/guardrails.png) |
| **Unified Tool Execution Ledger** | **Live SSE Activity Stream & Shared Traces** |
| ![Tool Execution Ledger](screenshots/executions.png) | ![Live Activity Stream](screenshots/live-activity.png) |

</details>

---

## How It Works

### Dual-Graph Memory Architecture

Jobtex-Finder separates durable candidate/market facts from per-campaign execution state, linking both graphs via persistent `exploration_anchors` in PostgreSQL:

```mermaid
flowchart LR
  subgraph CG["Candidate & Opportunity Graph (Persistent)"]
    C[Candidate Profile] -->|HAS_SKILL| S[Verified Skills]
    C -->|WORKED_AT| E1[Past Employers]
    V[Vacancy] -->|BELONGS_TO_EMPLOYER| E2[Hiring Employer]
    V -->|FOUND_ON_PORTAL| P[Job Portal]
    V -->|REQUIRES_SKILL| S
  end

  subgraph EG["Per-Task Exploration Graph (Campaign Scoped)"]
    O[Observation: Portal Scan]
    F[Fact: Weighted Match 88%]
    A[Application: Prepared / Submitted]
    ERR[Error / DLQ Node]
  end

  O -.->|anchor: discovered| V
  F -.->|anchor: evaluated| V
  A -.->|anchor: applies_to| V
```

### Closed-Loop Autonomous Orchestration Engine

No static single-shot pipeline: the **Planner Agent** is the sole intent authority, workers atomically claim dependency-ready intents via PostgreSQL `SELECT ... FOR UPDATE SKIP LOCKED`, and every write-back immediately wakes the Planner for the next round.

```mermaid
sequenceDiagram
  autonumber
  participant U as Operator (Next.js UI)
  participant G as Goal Agent
  participant P as Planner Agent (Sole Intent Authority)
  participant DB as PostgreSQL 16 (SKIP LOCKED + Dual Graph)
  participant W as N Concurrent Workers
  participant B as Playwright Browser Microservice
  participant A as Independent Verification Auditor

  U->>G: Natural-language objective + wizard constraints / template
  G->>DB: Persist structured task_goals & task_todolists
  P->>DB: Inspect Candidate/LinkedIn readiness, vacancies & todolist
  P->>DB: Dispatch deduplicated task_intents (ON CONFLICT DO NOTHING)
  W->>DB: Claim non-paused intent atomically (FOR UPDATE SKIP LOCKED)
  W->>B: Inspect career portal / analyze multi-step ATS form (SSRF-guarded)
  alt CAPTCHA / MFA / Legal Declaration / Approval Policy
    B-->>W: Screenshot + staged form snapshot (never bypasses challenges)
    W->>DB: Status -> pending_approval + approval_request
    U->>DB: Operator reviews CV/CL & clicks Authorize & Submit
  end
  W->>B: Submit authorized application with CV + Cover Letter PDFs
  B-->>A: Confirmation page text, APP reference & receipt screenshot
  A->>DB: Mark "submitted" ONLY with verifiable proof (else "submission_uncertain")
  DB-->>P: Event-driven wake signal -> next Planner round or clean completion
```

### Durable Multi-Step Chains, Shared Memory & `/btw` Side Questions

- **Crash & Restart Recovery**: Active workers emit 10-second heartbeats; a background watcher automatically reclaims intents stuck >90s with exponential backoff and dead-letter queueing (`dead_letter`). On backend restart, `Engine.RecoverOnStartup` resets interrupted intents and resumes active tasks automatically.
- **Shared Worker Memory**: Workers share discoveries through `worker_traces` (PostgreSQL GIN full-text indexed) and the Dual-Graph Memory so concurrent workers never repeat the same discovery or apply twice (`UNIQUE` partial index on `(candidate_id, vacancy_id)`).
- **Adaptive Auto-Worker Creator & Multi-Approach Hard-Floor Loop**: Whenever a campaign's target goal remains unmet and the queue drains, the Adaptive Planner refuses to stall—it automatically creates a new specialized worker definition + live goroutine (`auto_calibration_*`, `auto_synonym_scout_*`, `auto_recovery_*`), records a `StrategyPivot` node in the Exploration Graph, and executes the next strategy approach cleanly within configured budgets.
- **Mid-Flight Intervention & Steering**: Pause, resume, retry, cancel, or attach operator steering notes (`steer_notes`) to individual intents, or click **Spawn Worker** to launch an additional specialist mid-run.
- **`/btw` Read-Only Side Questions**: Ask context-aware questions about a running campaign (`POST /api/tasks/{id}/side-questions`) answered against an immutable snapshot of progress, applications, and recent traces without interrupting workers.

---

## Features

### Evidence & Verification, Not Chat Logs
- **Independent Verification Auditor**: Applications transition to `submitted` **only** when verifiable confirmation text, employer reference numbers, screenshots, or email proof exist in `application_evidence`; ambiguous submissions are marked `submission_uncertain`.
- **Duplicate Application Guard**: Atomic PostgreSQL unique constraints plus multi-factor SHA-256 vacancy fingerprinting prevent double-applying across overlapping boards.
- **One-Click Verification Reports**: Export full application verification tables in **Markdown**, **CSV**, or **JSON** (`GET /api/reports/export?format=markdown|csv|json`).
- **Interview Preparation Worker**: Generates role-specific technical questions, behavioral prompts, company briefs, and gap-mitigation talking points for any application.

### Control Without Slowing Down
- **Reusable Campaign Templates**: Seeded templates (*DACH Cybersecurity & Visa Sponsorship*, *EU Remote Security*, *Custom Website Targeted Scan*) plus one-click **Save as Template** in the Task Wizard.
- **Per-Intent Intervention**: Pause, resume, retry, cancel, or inject `steer_notes` on individual queued/running intents.
- **Outbound Egress & Portal Politeness Governor**: Runtime-switchable per-host token bucket, jitter, concurrency caps, and automatic `429`/`503` `Retry-After` backoff (`off`, `quiet`, `balanced`, `aggressive`) with live per-host telemetry.
- **Live Backend Log Stream (SSE)**: Inspect redacted startup config snapshots, DB/engine events, and worker errors live in **Settings** (`GET /api/logs` + `GET /api/logs/stream`).
- **Budget & Duration Caps**: Configurable token, USD, and duration limits per task with graceful completion.

### Candidate, CV & First-Class LinkedIn Intelligence
- **Multi-Format CV Extraction**: Parses PDF, DOCX, DOC, and TXT uploads with magic-byte validation, EICAR detection, and optional ClamAV scanning.
- **First-Class LinkedIn Ingestion**: Validates LinkedIn URLs, imports official LinkedIn PDF exports and LinkedIn Data Archive JSON (supporting **LinkedIn-only** candidates with no uploaded CV), and reconciles differences against uploaded CVs with explicit user approval.
- **Truthful Document Generation**: Generates ATS-friendly downloadable **PDF** and editable **OOXML DOCX** Master CVs, vacancy-tailored CVs, and localized **English / German (*Anschreiben*)** cover letters strictly grounded in approved candidate facts.

### 651+ Default-Seeded Portal Ecosystem & Live Country Direct ATS Feeds
- **651+ Curated Portals Seeded Automatically on Fresh Install**: Worldwide, North America (**Canada — 23 portals**), Europe (**Germany — 57**, **UK — 80**, **Netherlands — 36**, **Greece — 33**, **Denmark — 27**, **Italy — 17**, **Luxembourg — 12**), **Türkiye — 72**, and MENA (**Jordan — 12**) seeded directly from `registry_seed.go` into PostgreSQL on startup so every new deployment gets the identical complete global directory.
- **Live Direct ATS & Open-Menu Playwright Automation**: Built-in live adapters (`ca_direct`, `it_direct`, `lu_direct`, `jo_direct`, `de_direct`, `nl_direct`, `dk_direct`, `gr_direct`, `tr_direct`, `uk_ashby`, `uk_greenhouse`, `arbeitnow`, `remotive`, `remoteok`, `greenhouse`, `lever`, `workable`, `ashby`, `smartrecruiters`) paired with Open-Menu-First React-Select dropdown handling, custom-domain Tellent Recruitee `/c/new` detection, Cookiebot dismissal, a 4-slot concurrency gate, and immutable `submitted` receipts.
- **8-Factor Weighted Matching (All Professions)**: Configurable scoring (Tech/Skills 25%, Experience 20%, Responsibilities 15%, Education 10%, Certifications 10%, Languages 10%, Location 5%, Seniority 5%) that adapts dynamically to any profession or industry.

### Multi-Tenant Isolation, Email OTP Registration & Resilient Checkpointing
- **Strict Per-User Isolation**: Every registered account gets its own private candidate profile, dashboard KPIs, tasks, applications, approvals, notifications, chat threads, SSE live activity stream, and task-scoped Exploration Graph.
- **Public Self-Registration with 6-Digit Email OTP + `shadcn/ui` Onboarding**: Admin toggle (`Allow Registration`, default OFF) gates `/register`, which sends a 6-digit SHA-256-hashed 10-minute OTP via TLS SMTP before activating the account and launching the 5-step onboarding wizard.
- **Gmail Auto-OTP & Post-Application Follow-Up Skill**: Strict employer-matched TLS IMAP OTP polling (`excludeCodes` skipping, zero cross-employer theft, zero pending approvals under `auto_consent_all`) plus a 3-minute background watcher that opens employer continuation emails and completes remaining forms using that position's tailored CV & Cover Letter.
- **Persistent Execution Checkpoints & Auto-Resume Watchdog**: Stores durable `execution_checkpoints` in PostgreSQL; automatically detects transient network, browser, or LLM outages and resumes interrupted steps from their exact saved checkpoint every 30s until the goal is achieved.

### Platform, `skills.sh` Sandbox & MCP
- **`shadcn/ui` AI SDK Studio**: Built with `@shadcn/helpers/ai-sdk`, `@ai-sdk/react`, and official shadcn AI Elements (`Message`, `MessageScroller`, `Trace`, `Card`, `Tabs`, `Badge`) supporting streaming reasoning traces and interactive tool approvals.
- **12 Built-In On-Disk Skill Playbooks, Runtime Metering & `skills.sh` Sandbox**: Ships 12 clean-room `SKILL.md` playbooks (+ multi-file `references/`) under [`skills/`](skills/) (including Playwright browser/session ops, third-party skill security audit, CV/LinkedIn reconciliation, ATS resume optimization, DACH cover letters, vacancy matching, verification auditing, interview prep, and recruiter email triage). Supports authoring/editing files inline, uploading `.md` or `.zip` skill bundles, per-agent role visibility toggles, live `skill_usage` metering & evidence-backed **Skill Gaps**, plus `skills.sh` & GitHub sandboxed discovery/install.
- **MCP Integration**: Supports Streamable HTTP, SSE, and Stdio MCP servers with per-tool allow/disable policies and cryptographic nonce untrusted-output framing.

---

## Installation

### Option 1 — One-Click Docker Bootstrap

```bash
./scripts/init.sh
./scripts/start.sh
```

### Option 2 — Manual Docker Compose

```bash
cp .env.example .env
# Edit .env and set strong POSTGRES_PASSWORD, REDIS_PASSWORD, and JOBTEX_BROWSER_SERVICE_TOKEN
docker compose up -d --build
```

Services bound safely to loopback (`127.0.0.1:9387`) by default:
- `postgres` (`pgvector/pgvector:pg16`)
- `redis` (`redis:7-alpine`)
- `browser-service` (isolated Playwright Chromium microservice)
- `backend` (Go orchestration engine + reverse proxy to frontend)
- `frontend` (Next.js 15 production server)

### Option 3 — Local Build From Source (Go 1.24+, Node 22+, Embedded PG16)

```bash
# 1. Build Playwright Browser Service
cd browser-service && npm install && npm run build

# 2. Build Next.js Frontend
cd ../frontend && npm install && npm run build

# 3. Build Go Orchestration Engine
cd ../backend && go build -o jobtex ./cmd/jobtex

# 4. Run full local stack (Embedded PostgreSQL 16 — no external DB needed!)
cd .. && ./scripts/dev.sh    # or start.bat on Windows
```

See [INSTALLATION.md](INSTALLATION.md) for full prerequisite details.

---

## Configuration

Jobtex-Finder reads `./config.json` (see [`config.example.json`](config.example.json)) and overlays `JOBTEX_*` environment variables (env vars always take precedence). Full reference in [CONFIGURATION.md](CONFIGURATION.md).

### Key Gotchas
- **Base URLs & Ollama inside Docker**: Inside Docker Compose, use `http://host.docker.internal:11434` for Ollama running on the host (make sure Ollama listens on `0.0.0.0:11434`) and keep `host.docker.internal:11434` in `JOBTEX_ALLOW_PRIVATE_ENDPOINTS`.
- **Loopback Default**: `JOBTEX_BIND_ADDR` defaults to `127.0.0.1` so the control center is never exposed to the public internet accidentally.

### Outbound Egress / Portal Politeness Profiles

Control how politely Jobtex-Finder queries external recruitment APIs and career sites via `JOBTEX_EGRESS_PROFILE` or live in **Settings**:

| Profile | Rate (req/s) | Burst | Max / Host | Global Cap | Jitter | 429/503 Retries | Recommended For |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `off` | Unlimited | — | — | — | — | 0 | Local mock employer tests only |
| `quiet` | 2.0 | 4 | 1 | 8 | 50% | 3 (2s–30s) | Sensitive regional career boards |
| `balanced` *(default)* | 5.0 | 10 | 2 | 16 | 20% | 3 (1s–20s) | Daily autonomous multi-portal runs |
| `aggressive` | 20.0 | 40 | 4 | 32 | 10% | 2 (0.5s–10s) | High-volume public ATS JSON APIs |

### External PostgreSQL Override

To connect Jobtex-Finder to an existing managed PostgreSQL 16 instance instead of the bundled container, set `DATABASE_URL` (or `JOBTEX_PG_DSN`):

```bash
DATABASE_URL=postgres://jobtex:strong-password@pg.internal:5432/jobtex?sslmode=require
```

### Production Reverse Proxy (Nginx + SSE + Security Headers)

SSE streams (`/api/events/stream`, `/api/logs/stream`) **require** `proxy_buffering off` so live activity and backend logs flush immediately:

```nginx
server {
    listen 443 ssl http2;
    server_name jobtex.example.com;

    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    client_max_body_size 25M;

    location / {
        proxy_pass http://127.0.0.1:9387;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Required for SSE live activity & backend log streams
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
    }
}
```

Set `JOBTEX_COOKIE_SECURE=true`, `JOBTEX_PUBLIC_URL=https://jobtex.example.com`, and `JOBTEX_TRUSTED_PROXIES=127.0.0.1,::1` when terminating TLS at Nginx.

---

## Operations

| Task | Command |
| --- | --- |
| **Start / Stop Stack** | `./scripts/start.sh` / `./scripts/stop.sh` |
| **Safe Upgrade (Backup → Pull → Rebuild → Health Check)** | `./scripts/update.sh` |
| **Backup PostgreSQL + Keys + Skills** | `./scripts/backup.sh --with-data` *(or click **Create Encrypted Backup** in Settings)* |
| **Restore Backup** | `./scripts/restore.sh backups/jobtex-db-<timestamp>.sql.gz` |
| **Reset Forgotten Admin Password** | `./scripts/reset-password.sh admin@example.com` |
| **Run Full Verification Suite** | `./scripts/verify.sh` |

> **Important Key Management**: Store `./keys/secret.key` and `./keys/jwt.key` in an offline encrypted backup separate from PostgreSQL dumps. Losing `secret.key` prevents decrypting sealed LLM API keys and browser session cookies.

See [OPERATIONS.md](OPERATIONS.md) for troubleshooting runbooks.

---

## Development

```bash
# Go Backend (runs against real Embedded PostgreSQL 16 — use -p 1 so archive cache doesn't race)
cd backend && go vet ./... && go test -p 1 -v -count=1 ./...

# Playwright Browser Automation Microservice (7 real Chromium integration tests)
cd browser-service && npm run build && npm test

# Next.js 15 + shadcn/ui AI SDK Frontend
cd frontend && npm run typecheck && npm run build && npm test
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [API.md](API.md) for coding standards and full REST/SSE endpoint documentation.

---

## Architecture

```mermaid
flowchart TB
  UI["Next.js 15 + shadcn/ui AI SDK Dashboard<br/>(16 Views, Recharts, React Flow, SSE Streams)"]
  API["Go Core Engine & REST/SSE Server (:9387)<br/>(Auth, RBAC, Vault, Rate Limiter, LogSink)"]
  ORCH["Autonomous Multi-Agent Engine<br/>(Main Brain · Goal · Planner · N Workers · Auditor)"]
  LLM["Multi-LLM Router + EgressGuard<br/>(Ollama, Claude, OpenAI, DeepSeek, Gemini)"]
  PORT["266-Portal Registry + Egress Governor<br/>(Token Bucket, Jitter, 429 Backoff)"]
  BR["Playwright Browser Microservice (:9388)<br/>(Isolated Chromium, SSRF Guard, Persistent Profiles)"]
  SK["Skills Sandbox (skills.sh + local SKILL.md) & MCP"]
  PG[("PostgreSQL 16 + pgvector<br/>(50 Tables, Dual Graphs, SKIP LOCKED)")]
  RD[("Redis 7 (Optional Pub/Sub)")]

  UI <-->|REST + SSE| API
  API --> ORCH
  ORCH --> LLM
  ORCH --> PORT
  ORCH --> BR
  ORCH --> SK
  API <--> PG
  ORCH <--> PG
  API -.-> RD
```

| Layer | Directory | Responsibility |
| --- | --- | --- |
| **Core Backend & Orchestrator** | [`backend/`](backend/) | Go 1.24+ API server, PostgreSQL migrations, AES-256-GCM vault, multi-LLM router, CV/LinkedIn engine, PDF/DOCX generator, matching engine, egress governor, autonomous Planner + N-Worker engine |
| **Browser Microservice** | [`browser-service/`](browser-service/) | Isolated TypeScript + Playwright Chromium automation with SSRF route filtering, persistent session capture, form mapping, file uploads, and Mock Employer test lab |
| **Web Control Center** | [`frontend/`](frontend/) | Next.js 15, React 19, Tailwind v4, official `shadcn/ui` AI Elements, `@shadcn/helpers/ai-sdk`, React Flow Dual-Graph Explorer, Recharts analytics |
| **Built-In Skill Playbooks** | [`skills/`](skills/) | On-disk `SKILL.md` operational playbooks loaded with SHA-256 integrity verification alongside `skills.sh` sandbox review |
| **Operations & Deployment** | [`scripts/`](scripts/), [`docker-compose.yml`](docker-compose.yml) | Hardened Docker Compose deployment, backup/restore, password reset, safe updates, and automated verification |

Full design details in [ARCHITECTURE.md](ARCHITECTURE.md) and [AGENTS.md](AGENTS.md).

---

## Security

Jobtex-Finder is designed with defense-in-depth defaults (detailed in [SECURITY.md](SECURITY.md)):
1. **Encryption at Rest**: AES-256-GCM with per-column `table.column` AAD for LLM API keys, notification secrets, browser cookies, and backups.
2. **Authentication & RBAC**: Argon2id password hashing, HS256 JWTs backed by revocable PostgreSQL `user_sessions`, one-time `/setup` token, and `admin` / `operator` / `viewer` roles.
3. **SSRF Egress Protection**: Both Go's `PinnedDialer` and Playwright's request interceptor block loopback, RFC1918 private networks, link-local, and cloud metadata endpoints (`169.254.169.254`) unless explicitly allowlisted.
4. **Prompt-Injection Defense**: External job descriptions, HTML pages, traces, and MCP outputs are wrapped in per-call cryptographic nonce untrusted-data boundaries.
5. **Upload Hardening**: 20 MiB cap, magic-byte inspection, EICAR detection, optional ClamAV scanning, and path-confined document downloads.
6. **Sandboxed Skills Review**: External `skills.sh` / GitHub packages undergo static security pattern analysis + SHA-256 integrity pinning in an isolated sandbox and **never** install or execute without admin approval.
7. **Reverse-Proxy IP Enforcement**: `X-Forwarded-For` is honored only for explicitly configured `JOBTEX_TRUSTED_PROXIES`.

---

## Ethical Use, Compliance & Attribution

- **Legitimate Employment Automation Only**: Jobtex-Finder is built strictly to help candidates discover relevant roles, tailor truthful CVs/cover letters, and manage job applications transparently.
- **No Fabricated Qualifications & No Anti-Bot Bypass**: The platform **never** invents candidate credentials and **never** attempts to bypass CAPTCHAs, Cloudflare Turnstile, MFA, or authentication walls—it pauses cleanly and requests human assistance.
- **Respect Portal Terms**: Configure the Egress Politeness Governor (`quiet` or `balanced`) and prefer official APIs, LinkedIn official data exports, and manual-assisted review where portals prohibit automated scraping.
- **Architectural Inspiration**: Jobtex-Finder's dual-graph memory, closed-loop Planner/Worker model, egress governor, and operator workflow were conceptually inspired by [ARTEX](https://github.com/BaaRai/ARTEX) while being implemented 100% clean-room from scratch for legitimate recruitment automation without copying AGPL-3.0 code.

---

## License

Released under the [MIT License](LICENSE).
