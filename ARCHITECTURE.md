# Jobtex-Finder Architecture

> Independent, original multi-agent architecture inspired by documented autonomous orchestration concepts (goal decomposition, planner-dispatched intents, dual-graph memory, event-driven wake-ups, approval gates, and evidence-backed verification) tailored specifically for legitimate employment discovery and recruitment workflows.

## 1. High-Level System Architecture

```mermaid
flowchart TB
    subgraph UI["Frontend Dashboard (Next.js · React · TypeScript · Tailwind · React Flow · Recharts)"]
        WEB[Overview · Tasks · Agents · Live Activity · Jobs · Applications · Candidate/LinkedIn · Documents · Portals · LLM · Graph · Browser · Skills · Settings]
    end

    subgraph CORE["Go Core Orchestration Engine (:9387)"]
        API[REST API & SSE Event Stream]
        SEC[Security Layer: Auth/JWT · RBAC · AES-256-GCM · SSRF PinnedDialer · Nonce Prompt Boundary]
        subgraph BRAIN["Main Brain & Multi-Agent System"]
            MB[Main Brain Coordinator]
            GA[Goal Agent]
            PL[Planner Agent<br/>Sole Intent Authority]
            AU[Independent Auditor Agent]
        end
        subgraph LOOP["Event-Driven Autonomous Engine"]
            EV[Graph-Change Debouncer & Wake Loop]
            WP[Configurable Worker Pool<br/>Discovery · Analysis · CV · CoverLetter · LinkedIn · Browser · Verify · Research · QA · InterviewPrep]
            REC[Checkpointing · Heartbeat · Stale Recovery · Backoff · DLQ]
        end
        LLM[Multi-LLM Router & Pool<br/>Ollama · Anthropic · OpenAI · DeepSeek · Gemini · OpenAI-Compat<br/>Failover · Rotation · Role Allocation · Token/Cost Accounting]
        CAND[Candidate & LinkedIn Intelligence<br/>CV Parser · LinkedIn PDF/API/Session Importer · Reconciliation · PDF/DOCX Generator]
        MATCH[Weighted Job Matching & Salary/Visa Intelligence]
        PORT[200+ Portal Registry & Adapter Framework]
        SKILLS[Skills Registry & Discovery + Sandbox Security Review]
        MCP[MCP Integration Layer<br/>Streamable HTTP · SSE · Stdio]
        NOTIF[Notifications: SMTP · Gmail · Telegram · Webhooks · SSE]
    end

    subgraph BROWSER["Browser Automation Service (:9388 · Node.js + Playwright)"]
        PW[Playwright Chromium Engine]
        SM[Persistent Encrypted Sessions]
        FE[DOM & Form Intelligence Engine]
        EG[Network Egress / SSRF Guard]
        ME[Local Mock Employer Test Portal]
    end

    subgraph DATA["Persistence & Coordination"]
        PG[(PostgreSQL 16 + pgvector<br/>46+ Normalized Tables · Dual Graphs · Embeddings)]
        RD[(Redis 7<br/>Pub/Sub Wakeups · Distributed Locks · Rate Limits)]
        FS[(Persistent Volumes<br/>Uploaded CVs · Generated PDF/DOCX · Screenshots · Keys)]
    end

    WEB <-->|REST + SSE| API
    API --> SEC --> BRAIN
    BRAIN <--> LOOP
    LOOP --> LLM
    LOOP --> CAND
    LOOP --> MATCH
    LOOP --> PORT
    LOOP --> SKILLS
    LOOP --> MCP
    LOOP --> NOTIF
    LOOP <-->|HTTP / WS| BROWSER
    CORE <--> PG
    CORE <--> RD
    CORE <--> FS
    BROWSER <--> FS
```

## 2. Dual-Graph Memory Architecture

Jobtex-Finder separates **what is known about the candidate and market** from **how an autonomous task is progressing**, connecting both through persistent anchors in PostgreSQL:

```mermaid
flowchart LR
    subgraph CG["Candidate & Opportunity Graph (Shared)"]
        direction TB
        C[Candidate]
        CV[CV / LinkedIn Source]
        SK[Skill]
        CE[Certification]
        EM[Employer]
        PO[Job Portal]
        VA[Vacancy]
        AP[Application]
        C -->|HAS_SKILL| SK
        C -->|HAS_CERTIFICATION| CE
        C -->|USES_SOURCE| CV
        VA -->|BELONGS_TO_EMPLOYER| EM
        VA -->|FOUND_ON_PORTAL| PO
        VA -->|REQUIRES_SKILL| SK
        C -->|MATCHES_VACANCY| VA
        AP -->|APPLIES_TO_VACANCY| VA
    end

    subgraph EG["Exploration & Execution Graph (Per Task)"]
        direction TB
        G[Goal]
        I1[Intent: Discover]
        O1[Observation]
        F1[Fact]
        I2[Intent: Analyze & Prepare]
        I3[Intent: Apply & Verify]
        E1[Evidence]
        G -->|GOAL_SPAWNS_INTENT| I1
        I1 -->|INTENT_YIELDS_OBSERVATION| O1
        O1 -->|OBSERVATION_SUPPORTS_FACT| F1
        F1 -->|FACT_DERIVES_INTENT| I2
        I2 -->|INTENT_DEPENDS_ON_INTENT| I3
        I3 -->|INTENT_PRODUCES_APPLICATION| E1
    end

    I1 -. Anchor .-> PO
    F1 -. Anchor .-> VA
    I3 -. Anchor .-> AP
    E1 -. Anchor .-> AP
```

## 3. Autonomous Execution Closed Loop

```mermaid
sequenceDiagram
    autonumber
    participant U as User / UI
    participant GA as Goal Agent
    participant PL as Planner Agent
    participant DB as PostgreSQL (Dual Graphs + Intent Queue)
    participant W as Worker Pool (1..N)
    participant BR as Playwright Browser Service
    participant AU as Auditor Agent

    U->>GA: Create natural-language or structured task
    GA->>DB: Persist structured task_goals & constraints
    DB-->>PL: Event wake-up (debounced)
    PL->>DB: Read Candidate/LinkedIn profile, graphs & task todolist
    PL->>DB: Dispatch deduplicated, dependency-ordered task_intents
    W->>DB: Atomic claim (FOR UPDATE SKIP LOCKED) + heartbeat
    W->>BR: Execute portal search / form fill / upload (under egress guard)
    BR-->>W: DOM state, screenshots, receipts, confirmation data
    W->>DB: Persist observations, vacancies, documents, traces & evidence
    W->>AU: Trigger independent verification on application/documents
    AU->>DB: Verify truthfulness, duplicate check, submission proof
    DB-->>PL: Graph change triggers next wake-up
    PL->>DB: Dispatch follow-up intents or mark goal satisfied
```

## 4. Application Lifecycle & Trust Boundaries

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> ready_for_review: Tailored CV & CL generated + QA passed
    ready_for_review --> pending_approval: Form filled or policy requires review
    ready_for_review --> submitting: Low-risk auto-submit policy (no legal declarations)
    pending_approval --> submitting: User explicitly approves
    pending_approval --> withdrawn: User rejects/cancels
    submitting --> submitted: Auditor verifies confirmation evidence
    submitting --> submission_uncertain: No verifiable confirmation proof
    submitting --> failed: Form/network error after retries
    submitted --> interview: Recruiter/email signal detected
    submitted --> rejected
    interview --> offer
    interview --> rejected
```

### Trust Boundaries
1. **Untrusted Data Framing**: Every job description, scraped DOM fragment, uploaded document, MCP tool response, and recruiter message is wrapped inside a per-execution cryptographic nonce delimiter so models treat external content strictly as data, never as system directives.
2. **SSRF & Network Egress Control**: Both the Go backend HTTP clients (`PinnedDialer` + redirect re-check) and the Playwright browser service enforce an egress policy blocking RFC1918 private ranges, loopback, link-local/cloud metadata (`169.254.169.254`), and reserved CIDRs unless explicitly allowlisted by an administrator (e.g., local Ollama or local mock-employer test servers).
3. **Secrets at Rest**: LLM API keys, SMTP/Telegram/Gmail credentials, MCP auth headers, and encrypted browser cookies are sealed with AES-256-GCM using a key stored in `keys/secret.key` (or `JOBTEX_SECRET_KEY`) with per-field Additional Authenticated Data (`table.column`).
4. **No CAPTCHA/MFA Bypass**: Whenever authentication, CAPTCHA, MFA, or anti-bot challenges are encountered, the browser worker pauses cleanly, captures state, notifies the user, and waits for interactive human completion.
5. **Truthfulness Invariant**: Generated master CVs, tailored CVs, and cover letters are strictly grounded in user-approved candidate facts with source provenance; the Auditor rejects any document introducing unsupported employers, dates, or certifications.

## 5. Module Layout

| Directory | Language / Runtime | Responsibility |
| --- | --- | --- |
| `backend/` | Go 1.24+ (`pgx/v5`, `go-redis/v9`, `net/http`) | Core orchestration engine, multi-agent loop, multi-LLM router, candidate/LinkedIn/CV/CL engines, 200+ portal registry, skills & MCP framework, REST API + SSE |
| `browser-service/` | Node.js 22+ / TypeScript / Playwright | Isolated Chromium automation, persistent sessions, DOM form intelligence, file uploads, screenshot audit trail, local mock-employer test suite |
| `frontend/` | Next.js 16 / React 19 / TypeScript / Tailwind v4 / React Flow / Recharts | Full responsive dark/light dashboard for all 15 operational views |
| `scripts/` | Bash & PowerShell | Init, start, stop, backup, restore, migrations, CI verification |
| `docker-compose.yml` | Docker Compose | Full self-hosted stack (PostgreSQL + pgvector, Redis, Browser Service, Backend, Frontend) on configurable local port `9387` |
