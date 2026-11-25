-- Migration 005: ARTEX-parity Token Usage Analytics (prompt cache hits/writes & time-series indexing)

ALTER TABLE llm_usage
    ADD COLUMN IF NOT EXISTS cache_read_tokens BIGINT NOT NULL DEFAULT 0;

ALTER TABLE llm_usage
    ADD COLUMN IF NOT EXISTS cache_write_tokens BIGINT NOT NULL DEFAULT 0;

ALTER TABLE llm_records
    ADD COLUMN IF NOT EXISTS cache_read_tokens BIGINT NOT NULL DEFAULT 0;

ALTER TABLE llm_records
    ADD COLUMN IF NOT EXISTS cache_write_tokens BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_llm_usage_provider_created
    ON llm_usage(provider_name, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_llm_usage_model_created
    ON llm_usage(model_id, created_at DESC);
