<div align="center">

<img src="frontend/public/logo.svg" alt="Jobtex-Finder" width="84" />

# Jobtex-Finder

**Self-hosted autonomous multi-agent AI job discovery, CV/LinkedIn intelligence, and verifiable application automation platform written in Go (with Next.js 15 / TypeScript & PostgreSQL 16).**

**Live Demo:** [https://jobs.soluotech.com](https://jobs.soluotech.com) · Developed by **Peter Borngreat-Mensah** ([@PipetteGh](https://github.com/PipetteGh))

[![Live Demo](https://img.shields.io/badge/Live%20Demo-jobs.soluotech.com-0D9488?style=for-the-badge&logo=googlechrome&logoColor=white)](https://jobs.soluotech.com)

> **Personal Use & Responsibility Disclaimer:** Jobtex-Finder is provided strictly for **personal use**—please use it responsibly and in compliance with applicable laws and portal terms of service. The author (**Peter Borngreat-Mensah**) is not responsible or liable for any misuse, harm, account restrictions, or damages caused by using this software.

[![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![Next.js 15](https://img.shields.io/badge/Next.js-15-000000?logo=next.js&logoColor=white)](frontend/package.json)
[![PostgreSQL 16](https://img.shields.io/badge/PostgreSQL-16%20%2B%20pgvector-4169E1?logo=postgresql&logoColor=white)](backend/internal/db/migrations)
[![Playwright](https://img.shields.io/badge/Playwright-Chromium-2EAD33?logo=playwright&logoColor=white)](browser-service/package.json)
[![Docker GHCR](https://img.shields.io/badge/GHCR-Docker%20Packages-2496ED?logo=docker&logoColor=white)](https://github.com/PipetteGh/jobtex-finder/pkgs/container/jobtex-finder)
[![shadcn/ui AI SDK](https://img.shields.io/badge/UI-shadcn%2Fui%20%2B%20AI%20SDK-14B8A6)](frontend/src/components/AgentCopilotConsole.tsx)
[![License: MIT](https://img.shields.io/badge/License-MIT-10B981)](LICENSE)

[Quick Start](#quick-start-windows-macos--linux) · [Ultra-Low Token Engine](#ultra-low-ai-token-consumption-deterministic-first-engine) · [Agent Skills & Capabilities](#autonomous-agent-skills--capabilities) · [Screenshots](#screenshots) · [How It Works](#how-it-works) · [Features](#features) · [Installation](#installation--automatic-reboot-startup) · [Configuration](#configuration) · [Security](#security)

</div>

---

Jobtex-Finder is a **self-hosted, multi-tenant autonomous multi-agent recruitment automation platform** designed for job seekers across **all work modes (on-site, hybrid, and remote), all professions, industries, and every continent worldwide** — **Africa** (Ghana, Nigeria, Kenya, South Africa, Egypt, Morocco, Rwanda, and all African countries), **Europe** (Germany, UK, Netherlands, France, Spain, Italy, Ireland, Poland, Sweden, Denmark, Switzerland, Luxembourg, Greece, and all European countries), **North America** (USA, Canada, Mexico), **South America** (Brazil, Argentina, Colombia, Chile), **Asia & Middle East / MENA** (UAE, Saudi Arabia, Jordan, Türkiye, India, Singapore, Japan, South Korea), **Oceania** (Australia, New Zealand), and **Worldwide** job hubs. Rather than a single-prompt chat wrapper, Jobtex-Finder runs a genuine PostgreSQL-backed closed-loop engine—coordinating a **Main Brain**, **Goal Agent**, **Prompt-Goal-Refiner**, **Planner**, **8 concurrent Worker goroutines**, an isolated **Playwright + Camoufox Stealth Browser microservice**, **Gmail TLS IMAP Auto-OTP & Follow-Up Completion**, and an **independent Verification Auditor** that requires concrete proof before marking any application submitted.

- **Fully Automated Command-Driven Execution (Just Type What You Want)** — Give a single plain-English instruction in **Chat** (`/chat`) or **Create Task** (`/tasks`) for **on-site, hybrid, or remote** roles—such as *"Apply for all on-site, hybrid, and remote IT & software jobs in Ghana and Canada posted within the last 72 hours"* or *"Find and apply to all cybersecurity roles in Germany with visa sponsorship"*—and Jobtex-Finder automatically refines your prompt (`prompt-goal-refiner`), searches all 651+ portals + the open web, scores every match, tailors your CV & cover letter per job, fills and submits applications via Playwright/Camoufox, resolves Gmail OTPs & follow-up emails, and verifies every submission receipt autonomously.
- **Ultra-Low AI Token Consumption (Deterministic-First Engine)** — Unlike browser-agent frameworks that burn millions of vision/LLM tokens clicking every button, Jobtex-Finder runs discovery, 8-factor scoring, learned ATS form filling, PDF/DOCX rendering, email OTP matching, and follow-up completion in **deterministic Go + Playwright/Camoufox** — often completing hundreds of verified job applications with **0 to minimal AI tokens**, plus full support for free local Ollama models.
- **True Multi-Tenant User Isolation + Super Admin Console (`/superadmin`)** — Every registered account owns strictly isolated candidate profiles, CVs, tasks, applications, approvals, vacancies, notifications, chat threads, browser sessions, audit logs, and LLM API keys. A dedicated **Super Admin** role (strictly restricted with `403 Forbidden` for ordinary users) provides platform-wide KPIs, per-user **Stats & CVs** drill-downs (Submitted, Unsubmitted, Errors/Uncertain, Candidate CVs, per-application CV & Cover Letter PDF viewers, connected LLMs & API keys, password management), and **`ipwho.is` Visitor IP & Page/Action Analytics**.
- **Per-User Multi-LLM Providers with Super Admin Default Fallback** — Each user connects their own LLM provider(s) & AES-256-GCM encrypted API keys in `/providers`. If a user has not configured an active LLM of their own, Jobtex automatically falls back to the Super Admin's active default LLM.
- **New-User & New-Device Onboarding Wizard** — Automatically welcomes newly registered users and returning users signing in on a new device with a 5-step `shadcn/ui` setup flow covering identity, Master CV upload, approval mode, and connecting Google/Gmail (with a clear explanation of why Gmail Auto-OTP & follow-up completion matter).
- **Streamlined Task Creation, Unlimited Applications & Action-Capable Chat** — Create campaigns with just **Task Name**, **Description**, and a **Prompt-Refined Job Search Goal** (powered by `prompt-goal-refiner`), apply to **unlimited** matching roles by default (no 30-job cap), search **all 651+ seeded portals + Open Web Search** (`discover_web_search`), or issue direct job-application directives right inside `/chat`.
- **Camoufox Stealth Browser, Self-Healing, Screen Intelligence & AI Self-Improvement** — Pairs Playwright Chromium with a **Camoufox** anti-detect Firefox bridge (`camoufox-stealth-browser`), plus autonomous skills for **Self-Healing Error Recovery**, **Screen Intelligence**, **AI Self-Improvement**, **Open-Web Job Portal Discovery**, and **Loopy** continuous verification (`LOOPS.md` + 20+ built-in `SKILL.md` playbooks).
- **Connected Gmail Auto-OTP & Post-Application Follow-Up Completion** — Server-side IMAP subject search (`"Complete your application"`, employer security codes) automatically retrieves OTPs and completes follow-up continuation emails (e.g., JOIN.com) using the exact tailored CV & Cover Letter.
- **Cross-Platform Automated Installers & Reboot Background Services (Windows, macOS & Linux)** — One-command installers (`scripts/install.ps1` for Windows, `scripts/install.sh` for macOS & Linux) automatically install missing host prerequisites (`curl`, `git`, `python3`, `docker`, `docker compose`) and register OS-native background auto-start services (Windows Task Scheduler, Linux `systemd`, macOS `launchd`) so Jobtex-Finder restarts silently on every reboot.

---

## Quick Start (Windows, macOS & Linux)

All installers automatically install missing prerequisites (`curl`, `git`, `python3`, `docker`, `docker compose`), start the stack on port **`9387`**, and enable **automatic background startup on reboot**.

### Windows (PowerShell — Zero Prerequisites Needed, NO Docker Desktop Required!)
Paste this single command into PowerShell on any Windows 10/11 PC — it runs **100% natively on Windows** using built-in **Embedded PostgreSQL 16** (no Docker Desktop or WSL 2 needed!), automatically installs **Git**, **Go**, **Node.js**, and **Python 3** if missing, builds & launches Jobtex-Finder (`http://localhost:3000`), and enables silent background startup on reboot:
```powershell
irm https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex
```
> **Prefer Docker Desktop on Windows?** Set `$env:JOBTEX_USE_DOCKER="1"; irm https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.ps1 | iex` (or run `.\scripts\install.ps1 -Docker -UseGHCR`).
> **Already cloned the repo?** Run `powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1` (native, no Docker) or double-click **`start.bat`**.

### macOS & Linux (Zero Prerequisites Needed, Not Even Git!)
```bash
curl -fsSL https://raw.githubusercontent.com/PipetteGh/jobtex-finder/main/scripts/bootstrap.sh | bash
```
> **Already cloned the repo?** Run `USE_GHCR=1 bash ./scripts/install.sh` (or `bash ./scripts/install.sh` to build locally). Automatically installs missing `curl`, `git`, `python3`, `docker`, and `docker compose`, and enables `launchd` (macOS) or `systemd` (Linux) background startup on reboot.

### Default Access & Super Admin Login
- **Web Interface:** `http://localhost:9387` *(or `http://localhost:3000` in native Windows / local mode)*
- **Super Admin Console:** `http://localhost:9387/superadmin` *(or `http://localhost:3000/superadmin`)*
- **Super Admin Credentials:** Shown directly in your terminal right after installation completes. Save them securely and change the password after your first sign-in.

> Pre-built multi-arch images are published automatically to GitHub Container Registry on every push to `main`:
> `ghcr.io/pipettegh/jobtex-finder:latest`, `ghcr.io/pipettegh/jobtex-finder-frontend:latest`, `ghcr.io/pipettegh/jobtex-finder-browser:latest`.

---

## Ultra-Low AI Token Consumption (Deterministic-First Engine)

Most AI browser agents send full page screenshots or giant DOM trees to an LLM on every single click—burning through \$10–\$50+ in API credits just to submit a handful of jobs. **Jobtex-Finder is engineered to be the opposite:**

| Stage | How Jobtex-Finder Saves Tokens | Typical Token Cost |
| --- | --- | --- |
| **Job Discovery (651+ Portals + Open Web)** | Native Go ATS adapters (`greenhouse`, `ashby`, `lever`, `workable`, `arbeitnow`, `remotive`, `remoteok`, `smartrecruiters`, country direct feeds) & deterministic web search | **0 tokens** |
| **8-Factor Vacancy Scoring** | Fast deterministic weighted scoring (Skills, Experience, Responsibilities, Education, Certs, Languages, Location, Seniority) with optional LLM enrichment | **0 tokens** |
| **Form Filling & ATS Submission** | Candidate-grounded field mapper + persisted `learned-ats-form-mappings` playbook cache + Playwright/Camoufox automation | **0 tokens** on known/learned ATS layouts |
| **CV & Cover Letter Rendering** | Native Go PDF & OOXML DOCX generator with dynamic filenames (`CV_<Name>.pdf`, `Cover_Letter_<Name>.pdf`) | **0 tokens** (or compact phrasing call when LLM tailoring is enabled) |
| **Gmail Auto-OTP & Follow-Up Completion** | Direct TLS IMAP subject/employer matching & automated continuation link completion | **0 tokens** |
| **Prompt Refinement & Unseen Edge Cases** | Compact, targeted LLM calls only when refining ambiguous goals (`prompt-goal-refiner`) or adapting to brand-new/unseen layouts (`screen-intelligence`), with prompt caching & strict per-task USD/token caps | **Minimal** (or **\$0** with local Ollama) |

---

## Autonomous Agent Skills & Capabilities

Jobtex-Finder ships with **30+ built-in `SKILL.md` operational playbooks** (plus dynamically forged `learned-*` playbooks under [`skills/`](skills/)) that give its multi-agent workers specialized, self-improving capabilities:

| Capability Domain | Key Skills (`skills/`) | What the Agents Do Automatically |
| --- | --- | --- |
| **Prompt & Goal Intelligence** | `prompt-goal-refiner`, `goal-refinement-decomposer` | Transforms short or casual chat/task instructions into precise, structured multi-country, salary, recency (`<=72h`), and role-search goals. |
| **Open-Web & Portal Discovery** | `web-job-portal-discovery`, `web-search-intelligence`, `ats-job-discovery` | Searches both 651+ seeded portals **and** the open web for new employer career sites and live ATS boards matching any country or profession. |
| **Stealth & Form Automation** | `camoufox-stealth-browser`, `playwright-form-automation`, `playwright-browser-ops`, `voltagent-browser-application-suite` | Combines Playwright Chromium with a **Camoufox** anti-detect Firefox bridge, multi-step wizard navigation, React-Select dropdowns, file uploads, and persistent session cookies—while safely pausing on CAPTCHAs/MFA without bypassing anti-bot gates. |
| **Self-Healing & Screen Intelligence** | `self-healing-error-recovery`, `screen-intelligence`, `uncertain-submission-recovery`, `loopy` | Diagnoses blocked fields, validation errors, redirects, and incomplete submissions from live DOM/visual state, adapts selectors automatically, and loops until submission is concretely verified. |
| **AI Self-Improvement & Memory** | `ai-self-improving-skills`, `self-learning-skill-forge`, `universal-form-learner`, `universal-job-application-learner`, `learned-ats-form-mappings` | Automatically saves newly discovered ATS form mappings and market insights into reusable on-disk `SKILL.md` playbooks so every future application runs faster with **zero repeated trial-and-error or LLM calls**. |
| **CV, LinkedIn & Cover Letters** | `ats-resume-optimizer`, `cv-linkedin-reconciliation`, `cv-layout-alignment-qa`, `dach-cover-letter`, `pdf-docx-document-engineering`, `linkedin-cv-deep-extraction` | Extracts verified career facts, reconciles CV vs. LinkedIn conflicts without silent overwrites, and generates truthful ATS-ready PDF/DOCX CVs & localized EN/DE cover letters. |
| **Email OTP, Follow-Ups & Auditing** | `greenhouse-otp-coordinator`, `gmail-application-followup`, `submission-verification-audit`, `recruiter-email-triage`, `interview-preparation` | Automatically retrieves employer verification codes over TLS IMAP, completes `"Complete your application"` follow-up emails (e.g. JOIN.com), verifies concrete confirmation receipts before marking `submitted`, and generates tailored interview prep briefs. |
| **Security & Multilingual Support** | `third-party-skill-audit`, `multilingual-page-translator`, `vacancy-match-scoring`, `artex-adaptive-application-loop` | Sandboxes & statically audits external `skills.sh`/GitHub packages, translates non-English career pages cleanly, and spawns specialist adaptive workers whenever goals need broader coverage. |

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

All screenshots below were freshly captured directly from the live full-stack Jobtex-Finder deployment (PostgreSQL 16 + Go Orchestration Engine + Playwright/Camoufox Microservice + Next.js 15 `shadcn/ui` Dashboard).

| Public Landing Page (First Page Before Join / Login) | Overview Dashboard (964+ Verified Submitted Applications & Live KPIs) |
| --- | --- |
| ![Public Landing Page](screenshots/landing.png) | ![Overview Dashboard](screenshots/overview.png) |
| **Applications Tracker (Verified Receipts & Bulk Actions)** | **Candidate Profile, Master CV & LinkedIn Intelligence** |
| ![Applications & Bulk Actions](screenshots/applications.png) | ![Candidate & LinkedIn](screenshots/candidate-linkedin.png) |

<details>
<summary><strong>View 16 More Live Screenshots (Autonomous Tasks, Onboarding Wizard, Action-Capable Chat, Multi-LLM Providers, 30+ Autonomous Skills, 651+ Portals, Settings, Graph Explorer, Job Opportunities, AI Agents Studio, LLM Records, Tools, Guardrails, Executions, Live Activity, Email OTP Registration)</strong></summary>

<br />

| Autonomous Tasks (Prompt-Refined Goal & Open-Web Search) | New-User & New-Device Onboarding Wizard (Gmail Auto-OTP Rationale) |
| --- | --- |
| ![Autonomous Tasks](screenshots/tasks.png) | ![Onboarding Wizard](screenshots/onboarding.png) |
| **Action-Capable Multi-Agent Chat** | **Per-User Multi-LLM Providers & Super Admin Fallback** |
| ![Multi-Agent Chat](screenshots/chat.png) | ![Multi-LLM Providers](screenshots/providers.png) |
| **651+ Default-Seeded Global Portals & Open Web Discovery** | **Settings (Gmail Auto-OTP, Follow-Ups, Auto-Approve All & Registration)** |
| ![Global Portal Directory](screenshots/portals.png) | ![Settings & Gmail Auto-OTP](screenshots/settings.png) |
| **Task-Scoped ARTEX Exploration Graph Explorer** | **Job Opportunities & 8-Factor Weighted Match Breakdown** |
| ![Task Graph Explorer](screenshots/graph-explorer.png) | ![Job Opportunities](screenshots/jobs.png) |
| **AI Agents Studio (`@shadcn/helpers/ai-sdk`)** | **Token Usage, Cache-Hit Rate & LLM Wire Records** |
| ![AI Agents Studio](screenshots/agents-studio.png) | ![Token Usage & LLM Records](screenshots/llm-records.png) |
| **Tools Governance & Live Invocation Counts** | **Guardrails & Interception Policy Rules** |
| ![Tools Governance](screenshots/tools.png) | ![Guardrails Rules](screenshots/guardrails.png) |
| **Unified Tool Execution Ledger** | **Live SSE Activity Stream & Shared Traces** |
| ![Tool Execution Ledger](screenshots/executions.png) | ![Live Activity Stream](screenshots/live-activity.png) |
| **Public Self-Registration with 6-Digit Email OTP** | |
| ![Registration Email OTP](screenshots/register-otp.png) | |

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

### 651+ Default-Seeded Global Portal Ecosystem & Open-Web Discovery Across Every Continent
- **Worldwide Coverage Across All Continents (651+ Curated Portals + Live Open-Web Search)**:
  - **Africa**: Ghana, Nigeria, Kenya, South Africa, Egypt, Morocco, Rwanda, and all African countries via global ATS feeds & open-web portal discovery (`web-job-portal-discovery`).
  - **Europe**: All European countries — including seeded directories for **UK (80)**, **Germany (57)**, **Netherlands (36)**, **Greece (33)**, **Denmark (27)**, **Italy (17)**, **Luxembourg (12)**, plus France, Spain, Ireland, Sweden, Poland, Switzerland, and pan-EU boards.
  - **North America**: USA, **Canada (23 seeded portals)**, Mexico, and on-site, hybrid & remote tech/enterprise boards.
  - **South America**: Brazil, Argentina, Colombia, Chile, Peru, and LATAM local & remote boards.
  - **Asia & Middle East / MENA**: **Türkiye (72)**, **Jordan (12)**, UAE, Saudi Arabia, Qatar, India, Singapore, Japan, South Korea, and APAC boards.
  - **Oceania & Worldwide**: Australia, New Zealand, and global on-site, hybrid, and remote-anywhere job boards.
- **Live Direct ATS & Open-Menu Playwright Automation**: Built-in live adapters (`ca_direct`, `it_direct`, `lu_direct`, `jo_direct`, `de_direct`, `nl_direct`, `dk_direct`, `gr_direct`, `tr_direct`, `uk_ashby`, `uk_greenhouse`, `arbeitnow`, `remotive`, `remoteok`, `greenhouse`, `lever`, `workable`, `ashby`, `smartrecruiters`) paired with Open-Menu-First React-Select dropdown handling, custom-domain Tellent Recruitee `/c/new` detection, Cookiebot dismissal, a 4-slot concurrency gate, and immutable `submitted` receipts.
- **8-Factor Weighted Matching (All Professions)**: Configurable scoring (Tech/Skills 25%, Experience 20%, Responsibilities 15%, Education 10%, Certifications 10%, Languages 10%, Location 5%, Seniority 5%) that adapts dynamically to any profession or industry.

### Multi-Tenant Isolation, Super Admin Console, Per-User LLMs & Resilient Checkpointing
- **Strict Per-User Isolation**: Every registered account gets its own private candidate profile, dashboard KPIs, tasks, applications, approvals, notifications, chat threads, browser sessions, audit logs, LLM providers, SSE live activity stream, and task-scoped Exploration Graph.
- **Super Admin Console (`/superadmin`)**: Strictly gated to `role === "superadmin"` (`403 Forbidden` for all ordinary users). View platform totals, per-user **Stats & CVs** (successful submitted, unsubmitted, failed/uncertain applications, candidate CVs, inline CV & Cover Letter PDF viewers per job, connected LLM providers & revealable API keys, password management), and live **`ipwho.is` Visitor IP, Geolocation, Pages & Actions** analytics.
- **Per-User LLM Isolation + Super Admin Default Fallback**: Each user connects their own LLM API key(s) in `/providers`; if and only if a user has no enabled LLM of their own, their tasks and chats automatically fall back to the Super Admin's active default LLM.
- **New-User & New-Device Onboarding + 6-Digit Email OTP Registration**: Admin toggle (`Allow Registration`, default OFF) gates `/register` with 6-digit TLS SMTP OTP verification; new users and returning users on new devices are automatically guided through the 5-step onboarding wizard including Google/Gmail setup.
- **Gmail Auto-OTP & Post-Application Follow-Up Skill**: Server-side IMAP subject search (`"Complete your application"`, employer verification codes) automatically enters OTPs and completes follow-up continuation emails using that position's tailored CV & Cover Letter.
- **Persistent Execution Checkpoints & Auto-Resume Watchdog**: Stores durable `execution_checkpoints` in PostgreSQL; automatically detects transient network, browser, or LLM outages and resumes interrupted steps from their exact saved checkpoint every 30s until the goal is achieved.

### Platform, Camoufox Stealth, 20+ Autonomous Skills & MCP
- **Camoufox Stealth Browser & Playwright Hybrid**: Combines fast Playwright Chromium with a `camoufox_bridge.py` stealth Firefox worker (`camoufox-stealth-browser`), media/tracker blocking for speed, and strict non-bypass CAPTCHA/Security-Check pausing.
- **20+ Built-In On-Disk Skill Playbooks & `skills.sh` Sandbox**: Ships 20+ clean-room `SKILL.md` playbooks under [`skills/`](skills/) including `prompt-goal-refiner`, `web-job-portal-discovery`, `camoufox-stealth-browser`, `ai-self-improving-skills`, `self-healing-error-recovery`, `screen-intelligence`, `voltagent-browser-application-suite`, `loopy`, `universal-form-learner`, `gmail-application-followup`, and `greenhouse-otp-coordinator`.
- **MCP Integration**: Supports Streamable HTTP, SSE, and Stdio MCP servers with per-tool allow/disable policies and cryptographic nonce untrusted-output framing.

---

## Installation & Automatic Reboot Startup

Jobtex-Finder runs on **Windows**, **macOS**, and **Linux** and automatically configures background startup on reboot:

- **Windows (Docker + Task Scheduler):** `powershell -ExecutionPolicy Bypass -File .\scripts\install.ps1` *(add `-UseGHCR` for pre-built images)*
- **Windows (Local No-Docker + Background Reboot Service):** `powershell -ExecutionPolicy Bypass -File .\scripts\enable-autostart.ps1 -Mode Local` *(or double-click `start.bat`)*
- **macOS (Docker + `launchd` LaunchAgent):** `bash ./scripts/install.sh` *(or `USE_GHCR=1 bash ./scripts/install.sh`)*
- **Linux (Docker + `systemd` Service):** `bash ./scripts/install.sh` *(or `USE_GHCR=1 bash ./scripts/install.sh`)*

See [INSTALLATION.md](INSTALLATION.md) for full Windows, macOS, and Linux instructions, prerequisite auto-installation details, and service management commands.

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

## Ethical Use, Personal Use Disclaimer & Attribution

- **Personal Use Only — Use Responsibly**: Jobtex-Finder is intended strictly for **personal use**. Users are solely responsible for how they configure and run the software, including complying with local laws and third-party website/portal terms of service. **The author (Peter Borngreat-Mensah) and contributors assume no responsibility or liability for any misuse, harm, account bans, or damages arising from the use of this application.**
- **Legitimate Employment Automation Only**: Jobtex-Finder is built strictly to help candidates discover relevant roles, tailor truthful CVs/cover letters, and manage job applications transparently.
- **No Fabricated Qualifications & No Anti-Bot Bypass**: The platform **never** invents candidate credentials and **never** attempts to bypass CAPTCHAs, Cloudflare Turnstile, MFA, or authentication walls—it pauses cleanly and requests human assistance.
- **Respect Portal Terms**: Configure the Egress Politeness Governor (`quiet` or `balanced`) and prefer official APIs, LinkedIn official data exports, and manual-assisted review where portals prohibit automated scraping.
- **Architectural Inspiration**: Jobtex-Finder's dual-graph memory, closed-loop Planner/Worker model, egress governor, and operator workflow were conceptually inspired by [ARTEX](https://github.com/BaaRai/ARTEX) while being implemented 100% clean-room from scratch for legitimate recruitment automation without copying AGPL-3.0 code.

---

## Author & Developer

- **Peter Borngreat-Mensah** — Creator & Lead Developer ([@PipetteGh](https://github.com/PipetteGh))

---

## License

Released under the [MIT License](LICENSE). © Peter Borngreat-Mensah.
