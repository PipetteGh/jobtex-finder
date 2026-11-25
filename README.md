<div align="center">

# Jobtex-Finder

**Self-hosted, autonomous multi-agent AI job discovery, recruitment intelligence, and application automation platform.**

*Discover relevant roles across 200+ global portals, reconcile your CV & LinkedIn profile, generate truthful tailored PDF/DOCX application materials, complete multi-step forms with real Playwright automation, and verify every submission with immutable evidence.*

[![Go](https://img.shields.io/badge/Backend-Go%201.24%2B-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![Next.js](https://img.shields.io/badge/Frontend-Next.js%2015%20%2B%20shadcn%2Fui-000000?logo=nextdotjs&logoColor=white)](frontend/package.json)
[![Playwright](https://img.shields.io/badge/Automation-Playwright%20Chromium-2EAD33?logo=playwright&logoColor=white)](browser-service/package.json)
[![PostgreSQL](https://img.shields.io/badge/Storage-PostgreSQL%2016%20%2B%20pgvector-336791?logo=postgresql&logoColor=white)](backend/internal/db/migrations/001_initial_schema.sql)
[![License: MIT](https://img.shields.io/badge/License-MIT-0d9488)](LICENSE)

[Quick Start](#docker-installation) · [Screenshots](#screenshots) · [Architecture](#architecture-diagram) · [Agents](#agent-responsibilities) · [AI Providers](#ai-provider-configuration) · [API](API.md) · [Security](SECURITY.md)

</div>

---

## 1. Project Overview

**Jobtex-Finder** is a genuine multi-agent autonomous recruitment platform—not a single-prompt chatbot wrapper or static dashboard. Give it a natural-language objective (e.g., *"Find 150 Cybersecurity Engineer & Cloud Security positions in Germany and Austria offering visa sponsorship with ≥75% CV match"*) or a specific website URL (e.g., `https://www.stellenanzeigen.de/`), and its persistent Go orchestration engine runs a closed-loop **Goal Agent → Planner → Concurrent Worker Pool → Playwright Browser Engine → Independent Auditor** pipeline in the background.

Closing your browser tab does not stop workers. Restarting the backend or Docker container automatically recovers active tasks and interrupted intents from PostgreSQL checkpoints.

> **Architectural Inspiration & Clean-Room License Note**: Jobtex-Finder draws conceptual inspiration from documented autonomous orchestration patterns popularized by ARTEX (dual-graph memory, planner-dispatched intents, event-driven wakeups, approval gates, and evidence-backed verification) and is an independently authored MIT-licensed implementation tailored for legitimate employment workflows.

---

## 2. Feature Overview

- **Genuine Closed-Loop Autonomy**: Main Brain Coordinator, Goal Agent, Planner (sole intent authority), configurable concurrent Worker Pool (`SELECT ... FOR UPDATE SKIP LOCKED`), worker heartbeats, stale-intent recovery, exponential backoff, dead-letter queue, pause/resume/cancel, budget caps, and startup restart recovery.
- **Dual-Graph Memory Architecture**: Shared **Candidate & Opportunity Graph** linked via persistent `exploration_anchors` to each task's **Exploration & Execution Graph**, visualized interactively with React Flow (`@xyflow/react`).
- **CV & First-Class LinkedIn Intelligence**: Multi-format CV upload (`.pdf`, `.docx`, `.doc`, `.txt`), LinkedIn URL validation & official LinkedIn PDF/JSON export ingestion, CV vs. LinkedIn conflict reconciliation UI (never silently overwrites verified data), field-level source provenance, and ATS-ready downloadable **PDF & DOCX** Master CVs, vacancy-tailored CVs, and localized EN/DE Cover Letters—strictly grounded in verified facts.
- **Weighted Job Matching + Salary & Visa Intelligence**: Configurable 8-factor scoring (Tech 25%, Experience 20%, Responsibilities 15%, Education 10%, Certs 10%, Languages 10%, Location 5%, Seniority 5%) separating mandatory vs. preferred requirements, plus EU salary benchmarking and visa/relocation detection.
- **260+ Global Recruitment Portal Directory**: Curated worldwide & European directory (Germany, Austria, Switzerland, UK, Netherlands, France, Belgium, Poland, Nordics, Türkiye, US, Canada, Australia, Africa, Remote, Tech, Cybersecurity, Government, University) with live API adapters (**Arbeitnow**, **Remotive**, **Remote OK**, **Greenhouse**, **Lever**, **SmartRecruiters**), Mode A custom URL inspection, and honest capability classification (`fully_supported`, `search_only`, `manual_assisted`, `requires_auth`, `requires_integration`).
- **Real Playwright Browser Automation Microservice**: Isolated Chromium service (`:9388`) with SSRF network egress protection, persistent encrypted portal sessions, DOM form inspection, multi-step navigation, real CV & Cover Letter file uploads, CAPTCHA/MFA pause checkpoints (never bypassed), mandatory human approval for legal/work-auth/GDPR declarations, screenshot audit trail, and an embedded local Mock Employer Test Portal.
- **No False Completion Claims**: The independent **Auditor Agent** marks an application `submitted` **only** when verifiable confirmation evidence (employer reference number, confirmation page text, receipt, screenshot, or confirmation email) is captured; otherwise it records `submission_uncertain`.
- **Multi-LLM Provider Router**: Native adapters for **Ollama**, **Anthropic Claude**, **OpenAI**, **DeepSeek**, **Google Gemini**, any **OpenAI-compatible** endpoint, and extensible provider plugins—with AES-256-GCM encrypted keys, per-agent role allocation, failover, round-robin rotation, token/cost accounting, and private-CV cloud-consent enforcement.
- **Skills Discovery, Sandbox Review & MCP**: Live `skills.sh` and GitHub capability discovery, isolated sandbox static security & SHA-256 integrity verification, administrator install approval, and Streamable HTTP / SSE / Stdio MCP server governance with cryptographic nonce untrusted-output framing.
- **Modern shadcn/ui + AI SDK Dashboard**: Next.js 15 / React 19 dashboard featuring `@shadcn/helpers/ai-sdk` + `@ai-sdk/react` + official shadcn/ui AI Elements (`Message`, `MessageScroller`, `Trace`, `Card`, `Tabs`, `Button`, `Badge`), dark/light theme, Recharts analytics, SSE live activity stream, Interview Preparation generator, and recruitment email intelligence.

---

## 3. Screenshots

*All screenshots below were captured directly via Playwright from a live running Jobtex-Finder instance executing a real end-to-end autonomous cybersecurity recruitment workflow against PostgreSQL 16 and the local Mock Employer portal.*

| Overview Dashboard | AI Agents Studio (`@shadcn/helpers/ai-sdk` + AI Elements) |
| :---: | :---: |
| ![Overview Dashboard](screenshots/overview.png) | ![AI Agents Studio](screenshots/agents-studio.png) |

| Applications, Approval Gates & Verified Receipts | Dual-Graph Memory Explorer (React Flow) |
| :---: | :---: |
| ![Applications & Approvals](screenshots/applications.png) | ![Dual-Graph Memory Explorer](screenshots/graph-explorer.png) |

| Candidate Profile, LinkedIn Import & Conflict Reconciliation | 266-Portal Global Recruitment Directory |
| :---: | :---: |
| ![Candidate & LinkedIn Intelligence](screenshots/candidate-linkedin.png) | ![Global Job Portals Directory](screenshots/portals.png) |

<details>
<summary>More live screenshots (Tasks, Jobs, AI Providers, Skills & MCP, Live Activity SSE)</summary>

| Autonomous Tasks & Planner | Job Opportunities & Match Scores |
| :---: | :---: |
| ![Tasks](screenshots/tasks.png) | ![Jobs](screenshots/jobs.png) |

| Multi-LLM Provider Router | Skills Discovery Sandbox & MCP |
| :---: | :---: |
| ![AI Providers](screenshots/providers.png) | ![Skills & MCP](screenshots/skills-mcp.png) |

| Live Activity SSE Stream |
| :---: |
| ![Live Activity](screenshots/live-activity.png) |

</details>

---

## 4. Architecture Diagram

```mermaid
flowchart TB
    UI["Next.js 15 + shadcn/ui AI Elements Dashboard<br/>React Flow · Recharts · @shadcn/helpers/ai-sdk · SSE"]
    subgraph CORE["Go Core Orchestration Engine (:9387)"]
        API["REST API + SSE EventHub + Auth/RBAC"]
        BRAIN["Main Brain · Goal Agent · Planner · Auditor"]
        POOL["Concurrent Worker Pool (1..N)<br/>Discovery · Analysis · CV · CoverLetter · LinkedIn · Browser · QA · Verify"]
        LLM["Multi-LLM Router (Ollama · Claude · OpenAI · DeepSeek · Gemini)"]
        PORT["260+ Portal Registry & Live Adapters"]
        SK["Skills Sandbox & MCP Client · Notifications"]
    end
    BR["Playwright Browser Service (:9388)<br/>Chromium · Persistent Sessions · SSRF Egress Guard · Mock Employer Lab"]
    PG[("PostgreSQL 16 + pgvector<br/>46+ Tables · Dual Graphs")]
    RD[("Redis 7<br/>Pub/Sub & Coordination")]

    UI <-->|REST + SSE| API
    API --> BRAIN <--> POOL
    POOL --> LLM
    POOL --> PORT
    POOL --> SK
    POOL <-->|HTTP| BR
    CORE <--> PG
    CORE <--> RD
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the complete system blueprint, dual-graph schema diagram, and application state machine.

---

## 5. Autonomous Execution Diagram

```mermaid
sequenceDiagram
    autonumber
    participant U as User / UI
    participant GA as Goal Agent
    participant PL as Planner Agent
    participant DB as PostgreSQL (Dual Graphs + Intent Queue)
    participant W as Worker Pool (1..N)
    participant PW as Playwright Browser Service
    participant AU as Independent Auditor

    U->>GA: Natural-language objective or custom URL
    GA->>DB: Persist structured task_goals & constraints
    DB-->>PL: Debounced event wake-up
    PL->>DB: Inspect Candidate/LinkedIn profile + Dual Graphs + task_todolists
    PL->>DB: Dispatch deduplicated, dependency-ordered task_intents
    W->>DB: Atomic claim (FOR UPDATE SKIP LOCKED) + 10s heartbeats
    W->>PW: Live job search / multi-step form fill / CV & CL upload
    PW-->>W: Form state, screenshots, confirmation page & reference
    W->>AU: Request independent verification
    AU->>DB: Persist application_evidence; mark submitted ONLY with proof
    DB-->>PL: Graph write-back wakes Planner for next opportunity
```

---

## 6. Agent Responsibilities

Jobtex-Finder coordinates 13 specialized autonomous roles (Main Brain, Goal Agent, Planner, Job Discovery, Job Analysis, LinkedIn Intelligence, CV Intelligence, Cover Letter, Browser Automation, QA, Application Verification/Auditor, Interview Preparation, and Skills Discovery). Full roster and concurrency guarantees are documented in [AGENTS.md](AGENTS.md).

---

## 7. Technology Stack

| Layer | Technologies |
| --- | --- |
| **Core Orchestration & API** | Go 1.24+, `pgx/v5`, `go-redis/v9`, `golang-jwt/jwt/v5`, Argon2id, AES-256-GCM, `go-pdf/fpdf`, `ledongthuc/pdf`, OOXML DOCX |
| **Database & Search** | PostgreSQL 16, `pgvector` extension (with JSONB vector fallback), Redis 7, 46+ normalized tables |
| **Browser Automation** | Node.js 22, TypeScript, Express, Playwright (`playwright-core` + Chromium), Multer, SSRF egress guard |
| **Frontend Dashboard** | Next.js 15, React 19, TypeScript, Tailwind CSS v4, official `shadcn/ui` + AI Elements (`Message`, `MessageScroller`, `Trace`), `@shadcn/helpers/ai-sdk`, `@ai-sdk/react`, `@xyflow/react`, `recharts` |
| **Deployment** | Multi-stage Dockerfiles, `docker-compose.yml`, persistent volumes, health checks, unprivileged UID `10001` |

---

## 8. AI Provider Configuration

Configure providers at **AI Providers (`/providers`)**:
- **Ollama** (`http://localhost:11434` or `http://host.docker.internal:11434` in Docker): automatic `/api/tags` model discovery, keyless local inference, zero data egress.
- **Anthropic Claude**, **OpenAI**, **DeepSeek**, **Google Gemini**, and **OpenAI-Compatible** endpoints: API keys are encrypted at rest using AES-256-GCM (`llm_providers.api_key_enc`), support per-role model allocation (Main Brain, Planner, Analysis, CV Extraction, Cover Letter, Browser, Auditor), automatic failover, and round-robin worker rotation.
- See [CONFIGURATION.md](CONFIGURATION.md) for privacy policies and budget caps.

---

## 9. CV Setup & LinkedIn Intelligence

1. Navigate to **Candidate & LinkedIn (`/candidate`)**.
2. Upload an existing CV (`.pdf`, `.docx`, `.doc`, or `.txt`) and/or connect your LinkedIn profile URL (`https://www.linkedin.com/in/<slug>/`).
3. Import your official LinkedIn PDF export (*LinkedIn Profile → More → Save to PDF*) or authorized JSON data export.
4. Review detected additions and conflicts in the **Reconciliation Queue**—Jobtex-Finder never overwrites verified CV fields without your explicit approval.
5. Click **Verify & Approve Profile**, then generate downloadable **PDF & DOCX** Master CVs (English or German).

---

## 10. Job Portal Integration & Browser Authentication

- **Mode A (Custom URLs)**: Paste one or more URLs (e.g., `https://www.stellenanzeigen.de/` or company career sites) directly in the Task Wizard or Job Opportunities search bar.
- **Mode B (260+ Portal Registry)**: Browse, filter, enable/disable, or add portals under **Job Portals (`/portals`)**.
- **Interactive Browser Authentication**: Under **Browser Sessions (`/browser`)**, launch an authenticated persistent browser context for portals requiring login, sign in manually (including any CAPTCHA/MFA), and click **Save State** to encrypt cookies for authorized workers.

---

## 11. Task Creation & Application Workflow

1. Open **Tasks (`/tasks`)** or **AI Agents Studio (`/agents`)**.
2. Enter a natural-language instruction (and optional structured filters, budgets, concurrency, and authorization policy: `prepare_only`, `fill_and_approve`, or `auto_low_risk`).
3. Track real-time Planner intents, Live SSE activity (`/activity`), and Dual-Graph progress (`/graph`).
4. Review staged forms, tailored CVs, cover letters, and legal declarations in **Applications (`/applications`)**, then click **Authorize & Submit**.
5. Inspect Auditor verification receipts (`APP-...`), captured screenshots, and AI-generated Interview Prep briefs.

---

## 12. Skills Installation & MCP Integration

- Open **Skills & MCP (`/skills`)** to search live `skills.sh` and GitHub repositories.
- Click **Sandbox Review** to fetch the definition into an isolated sandbox, scan for malicious shell/exfiltration/prompt-injection payloads, compute SHA-256 integrity, and review permissions.
- Only administrator-approved skills passing static analysis can be installed into `./skills/`.
- Connect external Streamable HTTP, Legacy SSE, or Stdio MCP servers with per-tool allow/disable rules and audited execution logs.

---

## 13. Docker Installation

```bash
git clone <JOBTEX-FINDER-REPOSITORY>
cd Jobtex-Finder
cp .env.example .env
# Edit .env to set strong POSTGRES_PASSWORD, REDIS_PASSWORD, and JOBTEX_BROWSER_SERVICE_TOKEN
docker compose up -d --build
```

Retrieve the one-time setup token and initialize the admin account:

```bash
docker compose logs backend | grep "Setup token"
# Open http://localhost:9387/setup
```

Detailed installation (Docker & local source without Docker) is in [INSTALLATION.md](INSTALLATION.md).

---

## 14. Environment Variables, Database & API

- **Environment Variables**: See [.env.example](.env.example) and [CONFIGURATION.md](CONFIGURATION.md).
- **Database Configuration & Migrations**: Automatic transactional PostgreSQL 16 migrations (`backend/internal/db/migrations/001_initial_schema.sql`) with SHA-256 tracking in `schema_migrations`.
- **REST & SSE API Reference**: Complete endpoint documentation in [API.md](API.md).

---

## 15. Security, Backup, Recovery & Troubleshooting

- **Security Controls**: Argon2id, HS256 JWT + revocable sessions, RBAC, AES-256-GCM at rest, SSRF dial-time pinning, cryptographic nonce prompt-injection boundary, upload scanning, container `no-new-privileges`. Full details in [SECURITY.md](SECURITY.md).
- **Backup, Restore & Troubleshooting**: `./scripts/backup.sh --with-data`, `./scripts/restore.sh <dump.sql.gz>`, dashboard encrypted snapshots, and troubleshooting runbook in [OPERATIONS.md](OPERATIONS.md).

---

## 16. Development & Testing Instructions

Run the complete automated verification suite (Go unit/integration + real PostgreSQL 16 + 20-step E2E & restart recovery + Playwright browser suite + Next.js typecheck/build/tests):

```bash
./scripts/verify.sh
```

Or per module:
```bash
# 1. Go Backend + Real PostgreSQL 16 + 20-Step E2E & Restart Recovery
cd backend && go test -p 1 -v ./...

# 2. Playwright Browser Automation Suite (Local Mock Employer)
cd browser-service && npm run build && npm test

# 3. Next.js Frontend Typecheck, Production Build & Integrity Tests
cd frontend && npm run typecheck && npm run build && npm test
```

> **Safety Rule**: Automated tests strictly target the built-in local Mock Employer Test Portal (`/mock-employer`) and mock LLM endpoints. Tests never submit applications to real employers.

---

## 17. Known Limitations & Roadmap

### Known Limitations
- No platform can guarantee automated submission across all 260+ external recruitment websites due to portal-specific authentication walls, CAPTCHAs, MFA, and anti-automation terms. Jobtex-Finder explicitly categorizes each portal and seamlessly falls back to a compliant **manual-assisted workflow** where automated submission is prohibited.
- External commercial LLM APIs, SMTP/Gmail OAuth connectors, Telegram bots, and authenticated third-party portals require user-supplied credentials.

### Roadmap
- Native interactive noVNC web viewport inside Browser Sessions for zero-friction remote portal login.
- Full Gmail OAuth2 background polling daemon for automatic recruiter reply classification and interview calendar draft suggestions.
- Vector semantic similarity ranking via `pgvector` HNSW indexes with configurable local Ollama embedding models (`nomic-embed-text`).

---

## 18. License

Released under the [MIT License](LICENSE). See [CONTRIBUTING.md](CONTRIBUTING.md) and [CHANGELOG.md](CHANGELOG.md).
