---
name: ai-self-improving-skills
description: Autonomous AI-generated skill synthesis and continuous self-improvement loop. Captures real DOM fixes, error-to-strategy recoveries, and verified submission patterns into reusable skills so every subsequent application succeeds faster with fewer failures.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: self-improvement
---

# AI-Generated Skills & Self-Improvement

## Objective
Continuously turn live execution experience into durable, reusable skills without human intervention:

1. **Mid-Task Recovery Distillation**:
   - Whenever the ARTEX per-application replanner recovers a failed or unconfirmed application (via `dom_guided`, `field_repair`, `stealth_camoufox`, or `ats_web_search_fallback`), immediately record the winning selector sequence, field mapping, and root-cause lesson in `learned_form_mappings.json`, `worker_traces`, and `skills/learned-ats-form-mappings/SKILL.md`.
2. **End-of-Task Skill Synthesis**:
   - At task wrap-up, `synthesizeTaskLearnings` distills real yield metrics, portal blockers, and verified submission patterns into `skills/universal-job-application-learner/SKILL.md`, registers SHA-256-verified skill records in `skills_registry`, and appends a bounded Loopy debrief receipt to `LOOPS.md`.
3. **Closed-Loop Reuse**:
   - Every new worker invocation loads the distilled domain rules and global error-fix rules (`*`) before attempt #1 so previously solved problems succeed deterministically on the first pass.
