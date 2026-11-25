-- Migration 004: Adaptive Auto-Worker Creator, Strategy Pivot Loop, Custom Agents, Multi-Chat, Guardrails & Tool Policies

ALTER TABLE tasks ADD COLUMN IF NOT EXISTS archived BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'recruitment';

CREATE TABLE IF NOT EXISTS agent_definitions (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_key             TEXT NOT NULL UNIQUE,
    name                  TEXT NOT NULL,
    description           TEXT NOT NULL DEFAULT '',
    system_prompt         TEXT NOT NULL DEFAULT '',
    agent_type            TEXT NOT NULL DEFAULT 'builtin' CHECK (agent_type IN ('builtin','custom','auto_spawned')),
    strategy_tag          TEXT NOT NULL DEFAULT '',
    enabled               BOOLEAN NOT NULL DEFAULT TRUE,
    allowed_tools         JSONB NOT NULL DEFAULT '[]'::jsonb,
    preferred_provider_id UUID REFERENCES llm_providers(id) ON DELETE SET NULL,
    spawned_for_task_id   UUID REFERENCES tasks(id) ON DELETE SET NULL,
    runs_count            INTEGER NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS task_approaches (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id            UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    approach_num       INTEGER NOT NULL,
    strategy_key       TEXT NOT NULL,
    title              TEXT NOT NULL,
    rationale          TEXT NOT NULL DEFAULT '',
    spawned_worker_key TEXT NOT NULL DEFAULT '',
    status             TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','exhausted')),
    intents_dispatched INTEGER NOT NULL DEFAULT 0,
    started_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at       TIMESTAMPTZ,
    UNIQUE (task_id, strategy_key)
);
CREATE INDEX IF NOT EXISTS idx_task_approaches_task ON task_approaches(task_id, approach_num);

CREATE TABLE IF NOT EXISTS chat_conversations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    title      TEXT NOT NULL DEFAULT 'New Conversation',
    agent_key  TEXT NOT NULL DEFAULT 'main_brain',
    task_id    UUID REFERENCES tasks(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS chat_messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES chat_conversations(id) ON DELETE CASCADE,
    role            TEXT NOT NULL CHECK (role IN ('user','assistant','system')),
    agent_key       TEXT NOT NULL DEFAULT '',
    content         TEXT NOT NULL,
    model_used      TEXT NOT NULL DEFAULT '',
    tool_events     JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_chat_messages_conv ON chat_messages(conversation_id, created_at ASC);

CREATE TABLE IF NOT EXISTS guardrail_rules (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL UNIQUE,
    scope         TEXT NOT NULL DEFAULT 'application' CHECK (scope IN ('application','portal','llm','skill','browser')),
    match_pattern TEXT NOT NULL DEFAULT '*',
    action        TEXT NOT NULL DEFAULT 'require_approval' CHECK (action IN ('require_approval','block','allow','warn')),
    description   TEXT NOT NULL DEFAULT '',
    enabled       BOOLEAN NOT NULL DEFAULT TRUE,
    hit_count     INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tool_policies (
    tool_key         TEXT PRIMARY KEY,
    name             TEXT NOT NULL,
    category         TEXT NOT NULL DEFAULT 'general',
    description      TEXT NOT NULL DEFAULT '',
    enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    require_approval BOOLEAN NOT NULL DEFAULT FALSE,
    invocation_count BIGINT NOT NULL DEFAULT 0,
    last_invoked_at  TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
