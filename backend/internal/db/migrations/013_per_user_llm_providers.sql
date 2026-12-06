-- Migration 013: Per-user LLM providers with Super Admin / global default fallback
ALTER TABLE llm_providers ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE llm_providers DROP CONSTRAINT IF EXISTS llm_providers_name_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_llm_providers_owner_name
    ON llm_providers (COALESCE(user_id, '00000000-0000-0000-0000-000000000000'::uuid), LOWER(name));

CREATE INDEX IF NOT EXISTS idx_llm_providers_user_id ON llm_providers(user_id);
