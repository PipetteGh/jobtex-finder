---
name: memory-pattern-recognition
description: Dual-Graph episodic memory, domain/ATS pattern recognition, and Recall-Before-Act operational memory so Jobtex-Finder workers recognize returning career portals, recall proven submission strategies on attempt #1, and accumulate cross-task institutional knowledge with zero wasted LLM tokens.
version: 1.0.0
author: Jobtex-Finder Autonomous Engine
tags:
  - memory
  - recognition
  - episodic-memory
  - self-learning
  - adaptive-planning
  - dual-graph
---

# Memory & Pattern Recognition (`memory-pattern-recognition`)

## Core Principle: Recall-Before-Act & Learn-After-Outcome

Every Jobtex-Finder worker operates on a **3-tier persistent PostgreSQL memory architecture** so no agent ever repeats the same mistake twice across tasks or campaigns:

1. **Tier 1 — Semantic Candidate & Opportunity Graph (`candidate_graph_nodes`)**
   - Durable, verified candidate facts (skills, experience, education, languages, salary expectations, work authorization) and normalized employer/vacancy entities.
2. **Tier 2 — Episodic Task Exploration Graph (`exploration_nodes`, `exploration_edges`, `exploration_anchors`, `worker_traces`)**
   - Per-task reasoning trail: Goals -> Intents -> Observations -> Facts -> StrategyPivots -> Evidence receipts, full-text searchable via PostgreSQL GIN index.
3. **Tier 3 — Procedural Domain & ATS Recognition Memory (`agent_memory` + `skills/learned-*/SKILL.md`)**
   - Cross-task institutional memory keyed by normalized domain (`domain:<hostname>`) and employer (`employer:<slug>`).
   - Stores `best_strategy`, `success_count`, `failure_count`, `last_outcome`, `last_lesson`, and known blockers (CAPTCHA type, multi-step wizard hints, Camoufox stealth requirement).

## Mandatory Execution Protocol

### Phase 1: Recognize & Recall (Before Attempt #1)
1. Normalize the target vacancy or ATS hostname (`domain:<host>`).
2. Query `GraphService.RecognizeDomain(ctx, host)` against `agent_memory`.
3. If the domain is recognized with a previously verified winning strategy (`success_count > 0`, e.g., `stealth_camoufox`, `deep_hunt`, or `field_repair`), **immediately adopt that winning strategy on attempt #1** instead of wasting a generic attempt or LLM call.
4. Search `worker_traces` (`SearchWorkerTraces`) for any recent failure lessons on the same employer within the active campaign.

### Phase 2: Execute & Observe
1. Run the selected strategy through Playwright / Camoufox under SSRF egress controls.
2. Never fabricate candidate credentials and never bypass CAPTCHAs or anti-bot gates.

### Phase 3: Distill & Persist Recognition (After Outcome)
1. **On verified `submitted`**: Record `RecordDomainRecognition(..., outcome="submitted")` incrementing `success_count` and locking `best_strategy` in `agent_memory`.
2. **On failure / LLM replan diagnosis**: Persist the root-cause lesson to BOTH `worker_traces` (for same-task peers) AND `agent_memory` (`RecordDomainRecognition`) so future campaigns recognize the blocker immediately.
3. **On task completion**: Distill recurring patterns into a permanent `skills/learned-<category>-<market>/SKILL.md` playbook via `SynthesizeLearnedSkill`.
