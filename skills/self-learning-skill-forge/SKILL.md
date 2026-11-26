---
name: self-learning-skill-forge
description: Autonomously synthesizes and evolves reusable markdown SKILL.md playbooks from live task execution traces, portal behavior, and adaptive strategy pivots.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: self-learning
---

# Autonomous Self-Learning Skill Forge

## Purpose
Enable Jobtex-Finder to continuously learn from its own task executions by creating and updating safe, auditable, markdown-only `SKILL.md` playbooks in the local `skills/` registry.

## Learning & Synthesis Rules
1. **Trigger Conditions**:
   - A task executes a new portal, ATS family, or role domain and collects verified outcomes (discovered count, match quality, submission confirmations, CAPTCHA/approval gates).
   - An adaptive strategy pivot discovers effective keyword synonyms or form-mapping patterns.
2. **Safety & Integrity Guardrails**:
   - Self-created skills MUST be pure markdown playbooks (`SKILL.md`) with YAML frontmatter — NEVER executable scripts, shell hooks, or bypass instructions.
   - Every created or updated skill is SHA-256 hashed, static-scanned, and recorded in `skills_registry` with `source_registry = 'self_learned'`.
3. **Iterative Improvement**:
   - When an existing `learned-<slug>` skill is updated with new task outcomes, append dated lessons and increment the patch version so future Planner and Worker runs automatically benefit from accumulated operational knowledge.
