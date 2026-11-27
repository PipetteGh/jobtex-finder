-- 009_registration_otps_and_checkpoints.sql
-- Adds Email OTP verification for public self-registration and persistent execution checkpoints
-- for resilient crash/network/LLM-disconnect auto-resume across workers, tasks, and applications.

CREATE TABLE IF NOT EXISTS registration_otps (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL,
    full_name     TEXT NOT NULL DEFAULT '',
    code_hash     TEXT NOT NULL,
    attempts      INTEGER NOT NULL DEFAULT 0,
    expires_at    TIMESTAMPTZ NOT NULL,
    verified_at   TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_registration_otps_email ON registration_otps(LOWER(email), created_at DESC);

CREATE TABLE IF NOT EXISTS execution_checkpoints (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id        UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    scope_type     TEXT NOT NULL CHECK (scope_type IN ('task','intent','application','worker')),
    scope_id       TEXT NOT NULL,
    stage          TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused_transient','resumed','completed','failed')),
    last_error     TEXT NOT NULL DEFAULT '',
    retry_after    TIMESTAMPTZ,
    attempt_count  INTEGER NOT NULL DEFAULT 0,
    state_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(task_id, scope_type, scope_id)
);
CREATE INDEX IF NOT EXISTS idx_exec_checkpoints_resume ON execution_checkpoints(status, retry_after);
