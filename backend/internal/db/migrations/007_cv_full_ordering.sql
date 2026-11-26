-- Migration 007: Full drag-and-drop ordering for work experience and certifications
ALTER TABLE candidate_experience
    ADD COLUMN IF NOT EXISTS display_order INT NOT NULL DEFAULT 0;

ALTER TABLE candidate_certifications
    ADD COLUMN IF NOT EXISTS display_order INT NOT NULL DEFAULT 0;
