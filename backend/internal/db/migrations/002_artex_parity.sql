-- Migration 002: ARTEX Architectural Parity for Jobtex-Finder
-- Adds: llm_records (wire-level LLM audit telemetry), task_templates (reusable campaigns),
-- side_questions (/btw operator Q&A against task context), and intent steering metadata.

CREATE TABLE IF NOT EXISTS llm_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id     UUID REFERENCES llm_providers(id) ON DELETE SET NULL,
    provider_name   TEXT NOT NULL DEFAULT '',
    provider_type   TEXT NOT NULL DEFAULT '',
    model_id        TEXT NOT NULL DEFAULT '',
    task_id         UUID REFERENCES tasks(id) ON DELETE SET NULL,
    worker_id       TEXT NOT NULL DEFAULT '',
    agent_role      TEXT NOT NULL DEFAULT '',
    system_prompt   TEXT NOT NULL DEFAULT '',
    user_prompt     TEXT NOT NULL DEFAULT '',
    response_text   TEXT NOT NULL DEFAULT '',
    tokens_in       BIGINT NOT NULL DEFAULT 0,
    tokens_out      BIGINT NOT NULL DEFAULT 0,
    cost_usd        NUMERIC(10,6) NOT NULL DEFAULT 0,
    latency_ms      INTEGER NOT NULL DEFAULT 0,
    success         BOOLEAN NOT NULL DEFAULT TRUE,
    error_message   TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_llm_records_created ON llm_records(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_llm_records_task ON llm_records(task_id, created_at DESC);

CREATE TABLE IF NOT EXISTS task_templates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT NOT NULL UNIQUE,
    category            TEXT NOT NULL DEFAULT 'general',
    description         TEXT NOT NULL DEFAULT '',
    instruction         TEXT NOT NULL,
    job_titles          JSONB NOT NULL DEFAULT '[]'::jsonb,
    countries           JSONB NOT NULL DEFAULT '[]'::jsonb,
    selected_portals    JSONB NOT NULL DEFAULT '[]'::jsonb,
    min_match_threshold INTEGER NOT NULL DEFAULT 70,
    target_applications INTEGER NOT NULL DEFAULT 25,
    worker_concurrency  INTEGER NOT NULL DEFAULT 3,
    submission_policy   TEXT NOT NULL DEFAULT 'fill_and_approve',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS side_questions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID REFERENCES tasks(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    question        TEXT NOT NULL,
    answer          TEXT NOT NULL DEFAULT '',
    context_summary TEXT NOT NULL DEFAULT '',
    model_used      TEXT NOT NULL DEFAULT 'context-synthesizer',
    status          TEXT NOT NULL DEFAULT 'answered' CHECK (status IN ('pending','answered','cancelled','error')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    answered_at     TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_side_questions_task ON side_questions(task_id, created_at DESC);

ALTER TABLE task_intents ADD COLUMN IF NOT EXISTS steer_notes JSONB NOT NULL DEFAULT '[]'::jsonb;
ALTER TABLE task_intents ADD COLUMN IF NOT EXISTS is_paused BOOLEAN NOT NULL DEFAULT FALSE;
