-- Migration 003: Skills Runtime Metering, Skill Gaps & Per-Agent Visibility
-- Enables live skill invocation tracking, evidence-backed capability gap reports, and per-role visibility toggles.

ALTER TABLE skills_registry ADD COLUMN IF NOT EXISTS slug TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_skills_registry_slug ON skills_registry(slug);

CREATE TABLE IF NOT EXISTS skill_usage (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    skill_slug  TEXT NOT NULL,
    agent_role  TEXT NOT NULL DEFAULT '',
    task_id     UUID REFERENCES tasks(id) ON DELETE SET NULL,
    intent_id   UUID REFERENCES task_intents(id) ON DELETE SET NULL,
    args_len    INTEGER NOT NULL DEFAULT 0,
    found       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_skill_usage_slug ON skill_usage(skill_slug, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_skill_usage_found ON skill_usage(found, created_at DESC);

CREATE TABLE IF NOT EXISTS agent_skill_visibility (
    skill_slug  TEXT NOT NULL,
    agent_role  TEXT NOT NULL,
    enabled     BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (skill_slug, agent_role)
);
