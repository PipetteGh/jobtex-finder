# REST & SSE API Reference

All protected endpoints accept either an `Authorization: Bearer <jwt>` header or the HttpOnly `jobtex_session` cookie.

## Health, Setup & Authentication
| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Service health (`postgres`, `pgvector`, `redis`, `browser_service`, `needs_setup`) |
| `GET` | `/api/setup/status` | Returns `{needs_setup: boolean}` |
| `POST` | `/api/setup/complete` | Consumes one-time `setup_token` and creates first `admin` |
| `POST` | `/api/auth/login` | Authenticates email/password, sets session cookie & returns JWT |
| `POST` | `/api/auth/logout` | Revokes active session in `user_sessions` |
| `GET` | `/api/auth/me` | Returns authenticated user profile |
| `GET` / `POST` | `/api/users` | Admin-only user listing & RBAC user provisioning |

## Overview & Autonomous Tasks
| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/overview` | 12 operational KPIs, Recharts match histogram, performance intelligence, recent events |
| `POST` / `GET` | `/api/tasks` | Create task (NL + structured wizard via Goal Agent) / list tasks |
| `GET` / `PUT` / `DELETE` | `/api/tasks/{id}` | Inspect task + goal + Planner todolist + intents + traces / update / delete |
| `POST` | `/api/tasks/{id}/start` | Start background Planner + N-Worker autonomous loop |
| `POST` | `/api/tasks/{id}/pause` | Pause cleanly while preserving checkpoints |
| `POST` | `/api/tasks/{id}/resume` | Resume paused task |
| `POST` | `/api/tasks/{id}/cancel` | Cancel task and pending intents |
| `POST` | `/api/tasks/{id}/archive` | Archive or restore a task (`{archived: bool}`) |
| `GET` | `/api/tasks/{id}/approaches` | Inspect Adaptive Planner strategy pivots & auto-spawned specialist workers |
| `POST` | `/api/tasks/{id}/spawn-worker` | Dynamically create & attach a live specialist worker goroutine to an active task |
| `POST` | `/api/tasks/{id}/intents/{iid}/{action}` | Per-intent intervention: `pause`, `resume`, `retry`, `cancel`, or `steer` (`{note}`) |
| `GET` / `POST` / `DELETE` | `/api/tasks/{id}/side-questions` | Ask read-only `/btw` side questions against an immutable task snapshot without halting workers |
| `GET` / `POST` / `DELETE` | `/api/task-templates`, `/api/task-templates/{id}` | List, save, and delete reusable job-search campaign templates |
| `GET` | `/api/reports/export?format=markdown\|csv\|json` | Download verifiable recruitment & application verification reports |

## Agents, Shared Traces & Live SSE
| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/agents` | Core agents + live worker pool statuses |
| `GET` | `/api/agents/{id}` | Single worker status & telemetry |
| `GET` | `/api/agents/{id}/traces` | Execution trace history for an agent/worker |
| `GET` | `/api/traces/search?task_id=&q=` | Full-text search across shared worker traces |
| `GET` | `/api/events/recent` | Recent activity events ring buffer |
| `GET` | `/api/events/stream` | Server-Sent Events (`text/event-stream`) live activity feed |

## Jobs, Matching & Applications
| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` / `GET {id}` | `/api/jobs`, `/api/jobs/{id}` | Searchable vacancy database with match, salary & visa intelligence |
| `POST` | `/api/jobs/search` | Trigger live search via portal adapter or Mode A custom URL |
| `POST` | `/api/jobs/{id}/analyze` | Compute configurable weighted suitability score |
| `GET` / `GET {id}` / `PUT {id}` | `/api/applications` | List/inspect applications with evidence & audit events / update status |
| `POST` | `/api/applications/{id}/prepare` | Generate tailored CV + cover letter and stage application |
| `POST` | `/api/applications/{id}/approve` | Authorize submission & trigger Playwright verification |
| `POST` | `/api/applications/{id}/submit` | Alias for authorized submission |
| `POST` / `GET` | `/api/applications/{id}/interview-prep` | Generate/fetch AI interview preparation brief |
| `GET` / `POST {id}/decide` | `/api/approvals` | List and approve/reject pending human-in-the-loop gates |

## Candidate, CV & LinkedIn Intelligence (§9 & §9A)
| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` / `PUT` | `/api/candidate` | Read/update candidate profile, preferences, and approval state |
| `POST` / `GET` | `/api/candidate/cv/upload`, `/api/candidate/cv` | Upload & parse PDF/DOCX/DOC/TXT CV; list versions |
| `POST` | `/api/candidate/cv/generate` | Generate Master or Vacancy-Tailored CV (PDF & DOCX) |
| `POST` / `DELETE` | `/api/candidate/linkedin/connect`, `/api/candidate/linkedin` | Validate & connect or disconnect LinkedIn profile URL |
| `POST` | `/api/candidate/linkedin/import` | Import official LinkedIn PDF or JSON export & compute CV diff |
| `POST` | `/api/candidate/linkedin/refresh` | Re-verify LinkedIn profile connection |
| `POST` | `/api/candidate/reconciliation/{id}/resolve` | Apply user approval (`approved_linkedin`, `approved_cv`, `merged`, `dismissed`) |
| `GET` / `POST` / `PUT` | `/api/documents`, `/api/documents/cover-letter`, `/api/documents/{id}` | Manage & edit cover letters + CVs |
| `GET` | `/api/documents/download?path=` | Confined secure download of generated PDF/DOCX or uploaded documents |

## Portals, Multi-LLM, Skills, MCP, Graph, Browser & Settings
- **Portals**: `GET /api/portals`, `POST /api/portals`, `PUT /api/portals/{id}`, `POST /api/portals/discover`
- **LLM Providers & Token Telemetry**: `GET/POST /api/llm/providers`, `PUT/DELETE /api/llm/providers/{id}`, `POST /api/llm/providers/{id}/test`, `GET/PUT /api/llm/roles`, `GET /api/llm/usage`, `GET /api/llm/usage/analytics?days=365`, `GET /api/llm/records`
- **Skills Library, Metering & Sandbox**: `GET /api/skills`, `GET /api/skills/stats`, `GET /api/skills/gaps`, `POST /api/skills/discover`, `POST /api/skills/create`, `POST /api/skills/upload` (`.md` / `.zip`), `GET /api/skills/{slug}/files`, `GET/PUT /api/skills/{slug}/file`, `GET/PUT /api/skills/{slug}/visibility`, `POST /api/skills/{slug}/invoke`, `DELETE /api/skills/{slug}`, `POST /api/skills/{id}/review`, `POST /api/skills/{id}/install`
- **MCP**: `GET/POST /api/mcp/servers`, `PUT/DELETE /api/mcp/servers/{id}`, `POST /api/mcp/servers/{id}/discover`, `POST /api/mcp/servers/{id}/call`, `GET /api/mcp/executions`
- **Dual Graphs**: `GET /api/memory/graph?task_id=`, `GET /api/memory/overview`
- **Browser**: `GET/POST /api/browser/sessions`, `POST /api/browser/sessions/{id}/capture`, `GET /api/browser/actions`, `GET /api/browser/screenshot?path=`
- **Agent Definitions & Multi-Chat**: `GET/POST /api/agent-definitions`, `PUT/DELETE /api/agent-definitions/{key}`, `GET/POST /api/chat/conversations`, `DELETE /api/chat/conversations/{id}`, `GET/POST /api/chat/conversations/{id}/messages`
- **Executions, Tools, Guardrails & Workspace**: `GET /api/executions`, `GET /api/tools`, `PUT /api/tools/{key}`, `GET/POST /api/guardrails`, `PUT/DELETE /api/guardrails/{id}`, `GET /api/workspace/files`
- **Egress Governor & Live Logs**: `GET/PUT /api/egress/profile` (`off | quiet | balanced | aggressive`), `GET /api/logs`, `GET /api/logs/stream` (SSE)
- **Notifications & Admin**: `GET /api/notifications`, `POST /api/notifications/{id}/read`, `GET/POST /api/notifications/channels`, `POST /api/notifications/classify-email`, `GET/PUT /api/settings`, `GET /api/audit-logs`, `POST /api/system/backup`
