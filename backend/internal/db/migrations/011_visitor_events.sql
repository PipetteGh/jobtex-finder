-- Migration 011: Detailed per-page and per-action visitor activity log for Super Admin analytics

CREATE TABLE IF NOT EXISTS visitor_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ip_address  TEXT NOT NULL,
    user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type  TEXT NOT NULL DEFAULT 'page_view',
    path        TEXT NOT NULL DEFAULT '/',
    action      TEXT NOT NULL DEFAULT '',
    details     JSONB NOT NULL DEFAULT '{}'::jsonb,
    user_agent  TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_visitor_events_ip_created ON visitor_events(ip_address, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_visitor_events_user_created ON visitor_events(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_visitor_events_created ON visitor_events(created_at DESC);
