# Changelog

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
