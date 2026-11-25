# Configuration Reference

Jobtex-Finder loads configuration from `./config.json` (or `JOBTEX_CONFIG`) and overlays environment variables (`JOBTEX_*` win over file settings). All dynamic operational settings (LLM providers, role routing, portals, notification channels, candidate preferences) are persisted in PostgreSQL and edited via the dashboard.

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `JOBTEX_BIND_ADDR` | `127.0.0.1` | Bind interface (keep loopback for security; reverse-proxy for TLS) |
| `JOBTEX_PORT` | `9387` | Primary HTTP port for UI & API |
| `JOBTEX_PUBLIC_URL` | `http://localhost:9387` | External base URL |
| `JOBTEX_PG_DSN` / `DATABASE_URL` | *(assembled)* | Full PostgreSQL DSN (overrides individual `JOBTEX_PG_*` vars) |
| `JOBTEX_PG_HOST` / `PORT` / `USER` / `PASSWORD` / `DBNAME` | `127.0.0.1:5432` | Individual PostgreSQL connection components (password auto-escaped) |
| `JOBTEX_EMBEDDED_PG` | `false` | Launch embedded PostgreSQL 16 locally when no external DB is running |
| `JOBTEX_REDIS_URL` / `REDIS_URL` | *(optional)* | Redis connection string for distributed Pub/Sub & coordination |
| `JOBTEX_BROWSER_SERVICE_URL` | `http://127.0.0.1:9388` | Playwright browser automation microservice URL |
| `JOBTEX_BROWSER_SERVICE_TOKEN` | *(empty)* | Shared header secret (`X-Jobtex-Browser-Token`) between backend & browser service |
| `JOBTEX_SECRET_KEY` | *(auto-generated)* | 64-char hex AES-256-GCM master key; if unset, persisted in `./keys/secret.key` |
| `JOBTEX_KEY_DIR` | `./keys` | Directory storing `secret.key` and `jwt.key` (keep outside browsable `./data`) |
| `JOBTEX_DATA_DIR` | `./data` | Persistent storage for uploaded CVs, generated PDF/DOCX files, screenshots, backups |
| `JOBTEX_SKILL_DIR` | `./skills` | Isolated directory for admin-approved installed skills |
| `JOBTEX_ALLOW_PRIVATE_ENDPOINTS` | `127.0.0.1:11434,localhost:11434,host.docker.internal:11434` | Exact `host:port` list allowed past SSRF private-IP blocklist |
| `JOBTEX_UNTRUSTED_BOUNDARY` | `true` | Wraps untrusted external text in per-call cryptographic nonce markers |
| `JOBTEX_DEFAULT_WORKERS` | `4` | Default concurrent worker goroutines per autonomous task |
| `JOBTEX_TASK_BUDGET_TOKENS` | `2000000` | Maximum token budget per task |
| `JOBTEX_TASK_BUDGET_USD` | `25.0` | Maximum estimated API spend per task |
| `JOBTEX_MAX_UPLOAD_BYTES` | `20971520` | Upload cap (20 MiB) for CVs and LinkedIn exports |
| `JOBTEX_CLAMAV_ADDR` | *(empty)* | Optional ClamAV `clamd` TCP endpoint (`host:3310`) for upload virus scanning |
| `JOBTEX_COOKIE_SECURE` | `false` | Set `true` behind HTTPS reverse proxy |
| `JOBTEX_EGRESS_PROFILE` | `balanced` | Outbound portal politeness governor (`off`, `quiet`, `balanced`, `aggressive`) |
| `JOBTEX_TRUSTED_PROXIES` | `127.0.0.1,::1` | Trusted reverse-proxy IPs permitted to supply `X-Forwarded-For` |
| `OLLAMA_HOST` | `http://localhost:11434` | Default local Ollama URL (`http://host.docker.internal:11434` inside Docker) |

## Multi-LLM Provider Configuration
Navigate to **AI Providers** (`/providers`) to add:
- **Ollama**: Local URL (e.g. `http://host.docker.internal:11434`), keyless, automatic `/api/tags` model discovery.
- **Anthropic Claude**: API key (encrypted with AES-256-GCM), `claude-sonnet-4-5`, `claude-3-5-haiku-latest`.
- **OpenAI**: API key, `gpt-4.1`, `gpt-4.1-mini`, `o3-mini`.
- **DeepSeek**: API key, `https://api.deepseek.com/v1`, `deepseek-chat`, `deepseek-reasoner`.
- **Google Gemini**: API key, `gemini-2.5-pro`, `gemini-2.5-flash`.
- **OpenAI-Compatible**: Any self-hosted vLLM, LiteLLM, OpenRouter, or Azure gateway.

### Data Sharing Policy
Private CV data is **never silently transmitted** to a cloud LLM provider unless the provider policy is `allowed` OR the candidate explicitly enables `cloud_llm_data_consent` in **Candidate Profile**.
