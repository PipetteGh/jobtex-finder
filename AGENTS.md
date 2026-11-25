# Jobtex-Finder Autonomous Agents

Jobtex-Finder is built as a genuine multi-agent architecture coordinated via PostgreSQL state, dual memory graphs, and an event-driven wake-up loop — never a sequential single-prompt chatbot.

## Agent Roster & Responsibilities

| Agent | Authority / Scope | Key Inputs | Key Outputs |
| --- | --- | --- | --- |
| **Main Brain Coordinator** | Lifecycle orchestration, budget caps (tokens, USD, duration), conflict resolution, startup restart recovery, completion decisions | `tasks`, `llm_usage`, `workers`, `candidate_profiles` | Start/pause/cancel/wrap-up transitions, notifications |
| **Goal Agent** | Translates natural-language user prompts + wizard controls into structured search & eligibility goals | User instruction, custom URLs, portal selection | `task_goals` (`job_categories`, `countries`, `salary`, `visa`, `missing_information`) |
| **Planner Agent** | **Sole intent authority**: inspects dual graphs, candidate/LinkedIn readiness, and persistent `task_todolists` to dispatch deduplicated, dependency-ordered intents | `task_goals`, `task_todolists`, `vacancies`, `applications`, `exploration_nodes` | Deduplicated rows in `task_intents` (`ON CONFLICT DO NOTHING`) |
| **Job Discovery Worker** | Searches active portal adapters (Arbeitnow, Remotive, Remote OK, Greenhouse, Lever, SmartRecruiters) and custom URLs via Playwright | `discover_portal` / `discover_custom_url` intents | Normalized, deduplicated `vacancies`, `employers`, `Observation` graph nodes |
| **Job Analysis Worker** | Scores every discovered vacancy using configurable weighted criteria (Tech 25%, Exp 20%, Resp 15%, Edu 10%, Certs 10%, Lang 10%, Loc 5%, Seniority 5%) + salary & visa intelligence | `vacancies`, approved `candidate_profiles` | `job_matches`, `Fact` graph nodes anchored to `Vacancy` |
| **LinkedIn Intelligence Worker** | Validates LinkedIn URLs, imports official LinkedIn PDF/JSON exports, compares against uploaded CV, surfaces conflicts without silent overwrites | LinkedIn URL, PDF/JSON exports | `linkedin_profiles`, `profile_reconciliation_items`, `candidate_field_provenance` |
| **CV Intelligence Worker** | Generates canonical Master CVs (from CV and/or LinkedIn) and vacancy-tailored PDF/DOCX CVs strictly grounded in verified facts | Verified `candidate_profiles`, vacancy description | `cv_versions` (`.pdf` + `.docx`) + truthfulness audit metadata |
| **Cover Letter Worker** | Writes position-specific EN/DE/multi-language cover letters connecting real achievements to vacancy requirements | Approved profile + vacancy details | `application_documents` (`.pdf` + `.docx`) |
| **Browser Automation Worker** | Drives isolated Playwright Chromium service under SSRF egress controls: inspects forms, maps verified fields, uploads CV/CL, handles multi-step forms, pauses on CAPTCHA/MFA/legal declarations | `browser_apply` / `submit_approved_application` | `browser_actions`, screenshots, staged form snapshots, confirmation receipts |
| **Quality Assurance Worker** | Audits generated CVs and cover letters for document completeness and unsupported qualification claims | `cv_versions`, `application_documents` | QA pass/review flags |
| **Application Verification & Auditor Agent** | Independently verifies that an application submission actually succeeded using confirmation page text, reference numbers, screenshots, or email proof | Playwright response, `application_evidence` | Marks `submitted` ONLY with verifiable proof; otherwise marks `submission_uncertain` |
| **Interview Preparation Worker** | Generates technical & behavioral interview questions, company brief, and gap mitigation notes when an interview is triggered | `applications`, `vacancies`, `candidate_profiles` | `interview_preps` |
| **Skills Discovery Agent** | Searches live `skills.sh` and GitHub registries, stages into isolated sandbox, performs static security/integrity analysis, and awaits admin approval | Search query | `skills_registry`, `approval_requests` |

## Shared Worker Memory & Concurrency Safety
- Workers atomically claim intents using PostgreSQL `SELECT ... FOR UPDATE SKIP LOCKED` inside transactions.
- Active workers emit 10-second heartbeats; a background stale-worker watcher automatically reclaims intents stuck >90s with exponential backoff and dead-letter queueing (`dead_letter`).
- Workers share observations through `worker_traces` (full-text searchable via PostgreSQL GIN index) and the Dual-Graph Memory (`candidate_graph_nodes` + `exploration_nodes` + `exploration_anchors`).
