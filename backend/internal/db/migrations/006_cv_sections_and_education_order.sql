-- Migration 006: Education drag-and-drop display ordering and optional toggleable CV sections
ALTER TABLE candidate_education
    ADD COLUMN IF NOT EXISTS display_order INT NOT NULL DEFAULT 0;

ALTER TABLE candidate_profiles
    ADD COLUMN IF NOT EXISTS custom_sections JSONB NOT NULL DEFAULT '{}'::jsonb;
