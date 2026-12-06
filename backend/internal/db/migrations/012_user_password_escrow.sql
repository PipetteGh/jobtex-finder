-- Migration 012: Vault AES-256-GCM encrypted password escrow for Super Admin recovery/view
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_enc TEXT NOT NULL DEFAULT '';
