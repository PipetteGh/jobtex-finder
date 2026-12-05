---
name: prompt-goal-refiner
description: Fine-tunes raw natural-language user prompts from Chat or Create Task into precise, unambiguous, executable job-search goals (countries, work modes, posting age, unlimited vs capped targets, role categories, and discovery sources).
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: prompt-engineering
---

# Prompt-Engineering Goal Refiner Skill

## Purpose
Users should be able to type plain, conversational requests in **Chat** or **Create Task** (without filling 15 configuration boxes) and have Jobtex-Finder understand and execute their exact intent:

1. **Intent & Scope Extraction**:
   - **Countries & Nationalities**: Map country names and demonyms (`America`/`American`/`USA` → `United States`, `Ghana`/`Ghanaian` → `Ghana`, `Dutch` → `Netherlands`, `UK`/`British` → `United Kingdom`, etc.) to canonical country lists.
   - **Work Modes**: Detect `remote`, `hybrid`, `onsite` / `on-site` explicitly (if user says `"remote jobs"`, constrain `work_modes: ["remote"]`).
   - **Freshness (`max_age_hours`)**: Parse `"not more than 72 hours"`, `"<= 96h"`, `"last 48 hours"`, `"past 3 days"`, `"24 hours"` into exact `max_age_hours`.
   - **Role Scope (`all_categories` vs specific roles)**: Phrases like `"all kinds of jobs"`, `"all remote jobs"`, `"any open role"` set `all_categories: true`; specific titles populate `job_categories`.
   - **Application Target**: Default to `unlimited_target: true` unless the user specifies an explicit numeric cap (`"apply to 15 jobs"`).
2. **Discovery Source Control**:
   - Honor user choice to **Search all database portals**, **Search the open web for job portals & direct ATS roles**, or **both** (default: both).
3. **Zero-Latency Reliability**:
   - Always run deterministic extraction first so critical constraints (`countries`, `max_age_hours`, `work_modes`, `unlimited_target`) are never lost, then optionally refine `refined_objective` and `milestones` with the connected LLM under a strict timeout.
