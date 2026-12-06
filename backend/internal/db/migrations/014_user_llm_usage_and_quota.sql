-- Migration 014: Per-user LLM usage/records isolation & free starter token quota on platform default LLM

ALTER TABLE llm_usage ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE llm_records ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE SET NULL;

-- Backfill existing historical rows from owning task so legacy users keep their history while new users start at 0
UPDATE llm_usage u
SET user_id = t.user_id
FROM tasks t
WHERE u.task_id = t.id AND u.user_id IS NULL;

UPDATE llm_records r
SET user_id = t.user_id
FROM tasks t
WHERE r.task_id = t.id AND r.user_id IS NULL;

-- Assign remaining unattributed historical rows (no task_id) to the primary admin account so new users never see them
UPDATE llm_usage
SET user_id = (SELECT id FROM users WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1)
WHERE user_id IS NULL;

UPDATE llm_records
SET user_id = (SELECT id FROM users WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1)
WHERE user_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_llm_usage_user_created ON llm_usage(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_llm_records_user_created ON llm_records(user_id, created_at DESC);

-- Per-user platform default LLM token quota (default 50,000 free starter tokens; Super Admin can grant unlimited)
ALTER TABLE users ADD COLUMN IF NOT EXISTS platform_token_quota BIGINT NOT NULL DEFAULT 50000;
ALTER TABLE users ADD COLUMN IF NOT EXISTS unlimited_platform_tokens BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE users SET unlimited_platform_tokens = TRUE WHERE role IN ('superadmin', 'admin');
