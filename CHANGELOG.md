# Changelog

## [1.1.0] - 2026-11-25
### Added
- **Outbound Egress & Portal Politeness Governor (`backend/internal/egress`)**: Per-host token bucket, jitter, concurrency caps, automatic HTTP `429`/`503` `Retry-After` backoff, runtime profile switching (`off`, `quiet`, `balanced`, `aggressive`), and live per-host telemetry (`GET/PUT /api/egress/profile`).
- **Per-Intent Intervention & Mid-Flight Steering**: Individual intent `pause`, `resume`, `retry`, `cancel`, and `steer` (`steer_notes`) controls (`POST /api/tasks/{id}/intents/{iid}/{action}` + Tasks UI inspector).
- **`/btw` Read-Only Side Questions**: Non-disruptive operator Q&A against immutable running task snapshots (`GET/POST/DELETE /api/tasks/{id}/side-questions` + shadcn `Message` panel in Tasks UI).
- **Wire-Level LLM Call Telemetry (`llm_records`)**: Persists every LLM call prompt/response snippet, tokens, latency, USD cost, and error (`GET /api/llm/records` + AI Providers Records tab).
- **Reusable Campaign Templates & Verification Report Exports**: Seeded + custom task templates (`GET/POST/DELETE /api/task-templates`) and downloadable Markdown, CSV, and JSON application verification reports (`GET /api/reports/export`).
- **Live Backend SSE Log Sink (`backend/internal/logsink`)**: Ring-buffered backend logs streamed live to Settings via `GET /api/logs` and `GET /api/logs/stream`.
- **12-Skill On-Disk Playbook Library, Runtime Metering & Skill-Gap Engine (`backend/internal/skills`)**: Shipped 12 clean-room `skills/*/SKILL.md` playbooks (including multi-file `playwright-browser-ops` references and `third-party-skill-audit` ported cleanly from ARTEX concepts plus all domain recruitment skills), `.md`/`.zip` upload with zip-slip & static security scanning, inline file browser/editor, per-agent role visibility (`agent_skill_visibility`), real runtime worker invocation & metering (`skill_usage`), and evidence-backed **Skill Gaps** (`/api/skills/gaps`).
- **Operator Ergonomics & Branded Docs**: Custom branded SVG logo (`frontend/public/logo.svg`), `config.example.json`, `scripts/reset-password.sh`, `scripts/update.sh`, `scripts/dev.sh`, `start.bat`, and comprehensive ARTEX-modeled `README.md`.

## [1.0.0] - 2026-11-25
### Added
- **Core Go Orchestration Engine**: Closed-loop event-driven Main Brain, Goal Agent, Planner, configurable concurrent Worker pool, independent Auditor, heartbeats, stale recovery, exponential backoff, DLQ, and restart recovery.
- **Dual-Graph Memory**: Candidate & Opportunity Graph + per-task Exploration & Execution Graph linked by persistent anchors in PostgreSQL 16 + pgvector support.
- **Multi-LLM Provider Router**: Native adapters for Ollama, Anthropic Claude, OpenAI, DeepSeek, Google Gemini, OpenAI-compatible relays, plugin registry, automatic failover, rotation, per-role routing, AES-256-GCM key encryption, and private-CV consent enforcement.
- **Candidate & LinkedIn Intelligence**: Multi-format CV upload (PDF/DOCX/DOC/TXT), LinkedIn URL validation & official PDF/JSON export ingestion, CV vs. LinkedIn conflict reconciliation UI/API, field provenance tracking, and ATS-friendly PDF & DOCX Master/Tailored CV + EN/DE Cover Letter generation.
- **210+ Global Recruitment Portal Directory**: Live adapters for Arbeitnow, Remotive, Remote OK, Greenhouse, Lever, SmartRecruiters, Mode A custom URL discovery, and weighted configurable suitability + salary + visa intelligence.
- **Playwright Browser Automation Microservice**: Persistent sessions, DOM form mapping, multi-step forms, CV & Cover Letter file uploads, CAPTCHA/MFA pause checkpoints, legal declaration approval gates, SSRF egress guard, and local Mock Employer test suite.
- **Skills Discovery & MCP Layer**: Live `skills.sh` & GitHub discovery, isolated sandbox static security & SHA-256 integrity review, admin install approval, and Streamable HTTP / SSE / Stdio MCP integration with untrusted-output framing.
- **Next.js 15 / React 19 Dashboard**: Dark/light theme, 14 operational views, SSE live activity console, React Flow Dual-Graph Explorer, Recharts analytics, browser screenshot viewer, interview preparation generator, and encrypted backups.
- **Docker Compose Deployment & Ops Scripts**: Hardened multi-container stack with PostgreSQL (`pgvector/pgvector:pg16`), Redis 7, Browser Service, Go Backend, Next.js Frontend, and backup/restore/verify scripts.
