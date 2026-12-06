-- Migration 010: Super Admin role, username login support, and visitor IP analytics (ipwho.is)

ALTER TABLE users ADD COLUMN IF NOT EXISTS username TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower
    ON users (LOWER(username))
    WHERE username IS NOT NULL AND username <> '';

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check
    CHECK (role IN ('superadmin', 'admin', 'operator', 'viewer'));

CREATE TABLE IF NOT EXISTS visitor_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ip_address      TEXT NOT NULL UNIQUE,
    country         TEXT NOT NULL DEFAULT '',
    country_code    TEXT NOT NULL DEFAULT '',
    region          TEXT NOT NULL DEFAULT '',
    city            TEXT NOT NULL DEFAULT '',
    isp             TEXT NOT NULL DEFAULT '',
    org             TEXT NOT NULL DEFAULT '',
    timezone        TEXT NOT NULL DEFAULT '',
    user_agent      TEXT NOT NULL DEFAULT '',
    last_path       TEXT NOT NULL DEFAULT '/',
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    visits          INTEGER NOT NULL DEFAULT 1,
    first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_visitor_logs_last_seen ON visitor_logs(last_seen_at DESC);
CREATE INDEX IF NOT EXISTS idx_visitor_logs_user_id ON visitor_logs(user_id);
