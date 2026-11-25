-- Jobtex-Finder Initial Normalized Schema (PostgreSQL 16+)
-- Covers all core tables in Sections 9A, 10, 11, 12, 13, 18, 19, 20, 21, 22, 23, 27.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- 1. USERS, AUTHENTICATION & SESSIONS
-- ============================================================================
CREATE TABLE IF NOT EXISTS users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           TEXT NOT NULL UNIQUE,
    full_name       TEXT NOT NULL DEFAULT '',
    password_hash   TEXT NOT NULL,
    role            TEXT NOT NULL DEFAULT 'admin' CHECK (role IN ('admin', 'operator', 'viewer')),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash      TEXT NOT NULL UNIQUE,
    ip_address      TEXT NOT NULL DEFAULT '',
    user_agent      TEXT NOT NULL DEFAULT '',
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id ON user_sessions(user_id);

-- ============================================================================
-- 2. CANDIDATE PROFILE, LINKEDIN INTELLIGENCE & DOCUMENTS
-- ============================================================================
CREATE TABLE IF NOT EXISTS candidate_profiles (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    full_name            TEXT NOT NULL DEFAULT '',
    headline             TEXT NOT NULL DEFAULT '',
    email                TEXT NOT NULL DEFAULT '',
    telephone            TEXT NOT NULL DEFAULT '',
    country              TEXT NOT NULL DEFAULT '',
    city                 TEXT NOT NULL DEFAULT '',
    address              TEXT NOT NULL DEFAULT '',
    linkedin_url         TEXT NOT NULL DEFAULT '',
    portfolio_url        TEXT NOT NULL DEFAULT '',
    github_url           TEXT NOT NULL DEFAULT '',
    professional_summary TEXT NOT NULL DEFAULT '',
    current_title        TEXT NOT NULL DEFAULT '',
    years_of_experience  NUMERIC(4,1) NOT NULL DEFAULT 0,
    notice_period        TEXT NOT NULL DEFAULT '',
    work_authorization   TEXT NOT NULL DEFAULT '',
    visa_sponsorship_req BOOLEAN NOT NULL DEFAULT FALSE,
    verified             BOOLEAN NOT NULL DEFAULT FALSE,
    approved_at          TIMESTAMPTZ,
    completeness_score   INTEGER NOT NULL DEFAULT 0,
    metadata             JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS candidate_preferences (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id              UUID NOT NULL UNIQUE REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    target_titles             JSONB NOT NULL DEFAULT '[]'::jsonb,
    target_countries          JSONB NOT NULL DEFAULT '[]'::jsonb,
    target_cities             JSONB NOT NULL DEFAULT '[]'::jsonb,
    work_modes                JSONB NOT NULL DEFAULT '["remote","hybrid","onsite"]'::jsonb,
    employment_types          JSONB NOT NULL DEFAULT '["full-time"]'::jsonb,
    min_salary_eur            INTEGER NOT NULL DEFAULT 0,
    salary_currency           TEXT NOT NULL DEFAULT 'EUR',
    preferred_languages       JSONB NOT NULL DEFAULT '["English"]'::jsonb,
    require_visa_sponsorship  BOOLEAN NOT NULL DEFAULT FALSE,
    min_match_score           INTEGER NOT NULL DEFAULT 65,
    matching_weights          JSONB NOT NULL DEFAULT '{"technical_skills":25,"experience":20,"responsibilities":15,"education":10,"certifications":10,"languages":10,"location":5,"seniority":5}'::jsonb,
    default_submission_policy TEXT NOT NULL DEFAULT 'fill_and_approve' CHECK (default_submission_policy IN ('prepare_only','fill_and_approve','auto_low_risk')),
    cloud_llm_data_consent    BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS candidate_skills (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    category        TEXT NOT NULL DEFAULT 'technical' CHECK (category IN ('technical','soft','tool','domain','language')),
    proficiency     TEXT NOT NULL DEFAULT 'advanced',
    years           NUMERIC(4,1) NOT NULL DEFAULT 0,
    source_type     TEXT NOT NULL DEFAULT 'user_input',
    source_ref      TEXT NOT NULL DEFAULT '',
    verified        BOOLEAN NOT NULL DEFAULT FALSE,
    approved        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(candidate_id, name, category)
);

CREATE TABLE IF NOT EXISTS candidate_experience (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id     UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    employer         TEXT NOT NULL,
    job_title        TEXT NOT NULL,
    location         TEXT NOT NULL DEFAULT '',
    start_date       TEXT NOT NULL DEFAULT '',
    end_date         TEXT NOT NULL DEFAULT '',
    is_current       BOOLEAN NOT NULL DEFAULT FALSE,
    description      TEXT NOT NULL DEFAULT '',
    responsibilities JSONB NOT NULL DEFAULT '[]'::jsonb,
    achievements     JSONB NOT NULL DEFAULT '[]'::jsonb,
    technologies     JSONB NOT NULL DEFAULT '[]'::jsonb,
    projects         JSONB NOT NULL DEFAULT '[]'::jsonb,
    source_type      TEXT NOT NULL DEFAULT 'user_input',
    source_ref       TEXT NOT NULL DEFAULT '',
    verified         BOOLEAN NOT NULL DEFAULT FALSE,
    approved         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_candidate_experience_cid ON candidate_experience(candidate_id);

CREATE TABLE IF NOT EXISTS candidate_education (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    institution     TEXT NOT NULL,
    degree          TEXT NOT NULL DEFAULT '',
    field_of_study  TEXT NOT NULL DEFAULT '',
    start_date      TEXT NOT NULL DEFAULT '',
    end_date        TEXT NOT NULL DEFAULT '',
    grade           TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    source_type     TEXT NOT NULL DEFAULT 'user_input',
    source_ref      TEXT NOT NULL DEFAULT '',
    verified        BOOLEAN NOT NULL DEFAULT FALSE,
    approved        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS candidate_certifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    issuer          TEXT NOT NULL DEFAULT '',
    issue_date      TEXT NOT NULL DEFAULT '',
    expiry_date     TEXT NOT NULL DEFAULT '',
    credential_id   TEXT NOT NULL DEFAULT '',
    source_type     TEXT NOT NULL DEFAULT 'user_input',
    source_ref      TEXT NOT NULL DEFAULT '',
    verified        BOOLEAN NOT NULL DEFAULT FALSE,
    approved        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS candidate_languages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    language        TEXT NOT NULL,
    proficiency     TEXT NOT NULL DEFAULT 'professional',
    source_type     TEXT NOT NULL DEFAULT 'user_input',
    source_ref      TEXT NOT NULL DEFAULT '',
    verified        BOOLEAN NOT NULL DEFAULT FALSE,
    approved        BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE(candidate_id, language)
);

CREATE TABLE IF NOT EXISTS linkedin_profiles (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id       UUID NOT NULL UNIQUE REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    profile_url        TEXT NOT NULL,
    vanity_slug        TEXT NOT NULL DEFAULT '',
    connection_method  TEXT NOT NULL DEFAULT 'url_only' CHECK (connection_method IN ('url_only','pdf_export','json_export','authorized_api','authorized_browser')),
    verification_state TEXT NOT NULL DEFAULT 'unverified' CHECK (verification_state IN ('unverified','verified','restricted','error')),
    extraction_status  TEXT NOT NULL DEFAULT 'idle' CHECK (extraction_status IN ('idle','extracting','extracted','needs_manual_import','failed')),
    raw_extracted_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    content_hash       TEXT NOT NULL DEFAULT '',
    last_synced_at     TIMESTAMPTZ,
    last_error         TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS profile_reconciliation_items (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id         UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    field_category       TEXT NOT NULL,
    field_name           TEXT NOT NULL,
    existing_cv_value    JSONB,
    linkedin_value       JSONB,
    conflict_type        TEXT NOT NULL CHECK (conflict_type IN ('missing_in_cv','missing_in_linkedin','conflict','outdated','match')),
    suggested_resolution TEXT NOT NULL DEFAULT 'keep_cv',
    approval_status      TEXT NOT NULL DEFAULT 'pending' CHECK (approval_status IN ('pending','approved_linkedin','approved_cv','merged','dismissed')),
    resolved_by          UUID REFERENCES users(id),
    resolved_at          TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_cid ON profile_reconciliation_items(candidate_id, approval_status);

CREATE TABLE IF NOT EXISTS candidate_field_provenance (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id        UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    field_path          TEXT NOT NULL,
    source_type         TEXT NOT NULL CHECK (source_type IN ('uploaded_cv','linkedin_profile','linkedin_pdf','user_input','approved_profile')),
    source_reference    TEXT NOT NULL DEFAULT '',
    extracted_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    verification_status TEXT NOT NULL DEFAULT 'unverified' CHECK (verification_status IN ('unverified','verified','conflicted')),
    approval_status     TEXT NOT NULL DEFAULT 'pending' CHECK (approval_status IN ('pending','approved','rejected')),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(candidate_id, field_path)
);

CREATE TABLE IF NOT EXISTS uploaded_documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    doc_type        TEXT NOT NULL CHECK (doc_type IN ('cv','linkedin_pdf','linkedin_export','certificate','cover_letter','other')),
    original_name   TEXT NOT NULL,
    mime_type       TEXT NOT NULL,
    size_bytes      BIGINT NOT NULL,
    sha256_hash     TEXT NOT NULL,
    storage_path    TEXT NOT NULL,
    extracted_text  TEXT NOT NULL DEFAULT '',
    parsed_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    scan_status     TEXT NOT NULL DEFAULT 'clean',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_uploaded_docs_cid ON uploaded_documents(candidate_id);

CREATE TABLE IF NOT EXISTS cv_versions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id        UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    source_doc_id       UUID REFERENCES uploaded_documents(id) ON DELETE SET NULL,
    vacancy_id          UUID,
    version_name        TEXT NOT NULL,
    role_focus          TEXT NOT NULL DEFAULT 'General',
    language            TEXT NOT NULL DEFAULT 'en',
    template_name       TEXT NOT NULL DEFAULT 'executive_eu',
    is_master           BOOLEAN NOT NULL DEFAULT FALSE,
    source_content_hash TEXT NOT NULL DEFAULT '',
    structured_content  JSONB NOT NULL DEFAULT '{}'::jsonb,
    markdown_content    TEXT NOT NULL DEFAULT '',
    pdf_path            TEXT NOT NULL DEFAULT '',
    docx_path           TEXT NOT NULL DEFAULT '',
    truthfulness_audit  JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_cv_versions_cid ON cv_versions(candidate_id);

-- ============================================================================
-- 3. EMPLOYERS, JOB PORTALS & VACANCIES
-- ============================================================================
CREATE TABLE IF NOT EXISTS employers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    normalized_name TEXT NOT NULL UNIQUE,
    website_url     TEXT NOT NULL DEFAULT '',
    industry        TEXT NOT NULL DEFAULT '',
    headquarters    TEXT NOT NULL DEFAULT '',
    company_size    TEXT NOT NULL DEFAULT '',
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS job_portals (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                     TEXT NOT NULL UNIQUE,
    base_url                 TEXT NOT NULL,
    country                  TEXT NOT NULL DEFAULT 'Global',
    region                   TEXT NOT NULL DEFAULT 'Global',
    categories               JSONB NOT NULL DEFAULT '[]'::jsonb,
    auth_required            BOOLEAN NOT NULL DEFAULT FALSE,
    search_supported         BOOLEAN NOT NULL DEFAULT TRUE,
    api_available            BOOLEAN NOT NULL DEFAULT FALSE,
    browser_auto_supported   BOOLEAN NOT NULL DEFAULT FALSE,
    application_auto_support TEXT NOT NULL DEFAULT 'manual_assisted' CHECK (application_auto_support IN ('fully_supported','search_only','manual_assisted','unsupported','requires_auth','requires_integration')),
    automation_restrictions  TEXT NOT NULL DEFAULT '',
    integration_status       TEXT NOT NULL DEFAULT 'cataloged' CHECK (integration_status IN ('active','cataloged','degraded','disabled','unsupported')),
    adapter_key              TEXT NOT NULL DEFAULT 'generic_browser',
    is_enabled               BOOLEAN NOT NULL DEFAULT TRUE,
    last_verified_at         TIMESTAMPTZ,
    metadata                 JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_job_portals_country ON job_portals(country, region);

CREATE TABLE IF NOT EXISTS portal_adapters (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    portal_id       UUID REFERENCES job_portals(id) ON DELETE CASCADE,
    adapter_key     TEXT NOT NULL UNIQUE,
    adapter_type    TEXT NOT NULL CHECK (adapter_type IN ('official_api','public_json','ats_board','playwright_generic','mock_test')),
    config_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    credentials_enc TEXT NOT NULL DEFAULT '',
    rate_limit_rpm  INTEGER NOT NULL DEFAULT 30,
    is_enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS vacancies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employer_id         UUID REFERENCES employers(id) ON DELETE SET NULL,
    portal_id           UUID REFERENCES job_portals(id) ON DELETE SET NULL,
    task_id             UUID,
    external_id         TEXT NOT NULL DEFAULT '',
    dedup_fingerprint   TEXT NOT NULL UNIQUE,
    title               TEXT NOT NULL,
    employer_name       TEXT NOT NULL,
    location            TEXT NOT NULL DEFAULT '',
    country             TEXT NOT NULL DEFAULT '',
    work_mode           TEXT NOT NULL DEFAULT 'unknown' CHECK (work_mode IN ('remote','hybrid','onsite','unknown')),
    employment_type     TEXT NOT NULL DEFAULT 'full-time',
    seniority           TEXT NOT NULL DEFAULT '',
    salary_min          INTEGER,
    salary_max          INTEGER,
    salary_currency     TEXT NOT NULL DEFAULT 'EUR',
    salary_intel        JSONB NOT NULL DEFAULT '{}'::jsonb,
    description_raw     TEXT NOT NULL DEFAULT '',
    description_norm    TEXT NOT NULL DEFAULT '',
    required_skills     JSONB NOT NULL DEFAULT '[]'::jsonb,
    preferred_skills    JSONB NOT NULL DEFAULT '[]'::jsonb,
    languages_required  JSONB NOT NULL DEFAULT '[]'::jsonb,
    work_auth_req       TEXT NOT NULL DEFAULT '',
    visa_sponsorship    BOOLEAN,
    relocation_support  BOOLEAN,
    application_url     TEXT NOT NULL DEFAULT '',
    source_url          TEXT NOT NULL DEFAULT '',
    application_deadline TIMESTAMPTZ,
    status              TEXT NOT NULL DEFAULT 'discovered' CHECK (status IN ('discovered','analyzed','shortlisted','rejected','expired','applied')),
    embedding           JSONB NOT NULL DEFAULT '[]'::jsonb,
    discovered_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    analyzed_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_vacancies_status ON vacancies(status, country);
CREATE INDEX IF NOT EXISTS idx_vacancies_task ON vacancies(task_id);

CREATE TABLE IF NOT EXISTS vacancy_requirements (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vacancy_id      UUID NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    category        TEXT NOT NULL,
    requirement     TEXT NOT NULL,
    is_mandatory    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_vacancy_reqs_vid ON vacancy_requirements(vacancy_id);

CREATE TABLE IF NOT EXISTS job_matches (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id         UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    vacancy_id           UUID NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    overall_score        NUMERIC(5,2) NOT NULL,
    component_scores     JSONB NOT NULL DEFAULT '{}'::jsonb,
    strong_matches       JSONB NOT NULL DEFAULT '[]'::jsonb,
    missing_mandatory    JSONB NOT NULL DEFAULT '[]'::jsonb,
    missing_preferred    JSONB NOT NULL DEFAULT '[]'::jsonb,
    transferable_skills  JSONB NOT NULL DEFAULT '[]'::jsonb,
    concerns             JSONB NOT NULL DEFAULT '[]'::jsonb,
    recommendation       TEXT NOT NULL DEFAULT '',
    suitability_tier     TEXT NOT NULL DEFAULT 'medium' CHECK (suitability_tier IN ('strong','good','medium','low','unsuitable')),
    salary_fit_note      TEXT NOT NULL DEFAULT '',
    visa_fit_note        TEXT NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(candidate_id, vacancy_id)
);
CREATE INDEX IF NOT EXISTS idx_job_matches_score ON job_matches(candidate_id, overall_score DESC);

-- ============================================================================
-- 4. AUTONOMOUS TASKS, GOALS, INTENTS, WORKERS & TRACES
-- ============================================================================
CREATE TABLE IF NOT EXISTS tasks (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    candidate_id          UUID REFERENCES candidate_profiles(id) ON DELETE SET NULL,
    name                  TEXT NOT NULL,
    instruction           TEXT NOT NULL,
    status                TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','running','paused','completed','failed','cancelled')),
    submission_policy     TEXT NOT NULL DEFAULT 'fill_and_approve' CHECK (submission_policy IN ('prepare_only','fill_and_approve','auto_low_risk')),
    target_applications   INTEGER NOT NULL DEFAULT 20,
    unlimited_target      BOOLEAN NOT NULL DEFAULT FALSE,
    worker_concurrency    INTEGER NOT NULL DEFAULT 3,
    max_token_budget      BIGINT NOT NULL DEFAULT 2000000,
    max_spend_usd         NUMERIC(10,4) NOT NULL DEFAULT 25.0,
    max_duration_minutes  INTEGER NOT NULL DEFAULT 480,
    tokens_used           BIGINT NOT NULL DEFAULT 0,
    spend_usd             NUMERIC(10,4) NOT NULL DEFAULT 0,
    llm_profile_chain     JSONB NOT NULL DEFAULT '[]'::jsonb,
    llm_rotate            BOOLEAN NOT NULL DEFAULT FALSE,
    custom_urls           JSONB NOT NULL DEFAULT '[]'::jsonb,
    selected_portals      JSONB NOT NULL DEFAULT '[]'::jsonb,
    schedule_cron         TEXT NOT NULL DEFAULT '',
    checkpoint_state      JSONB NOT NULL DEFAULT '{}'::jsonb,
    progress_summary      JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_error            TEXT NOT NULL DEFAULT '',
    started_at            TIMESTAMPTZ,
    paused_at             TIMESTAMPTZ,
    completed_at          TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status, updated_at DESC);

CREATE TABLE IF NOT EXISTS task_goals (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id             UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    goal_type           TEXT NOT NULL DEFAULT 'job_search',
    structured_goal     JSONB NOT NULL DEFAULT '{}'::jsonb,
    missing_info        JSONB NOT NULL DEFAULT '[]'::jsonb,
    clarifications      JSONB NOT NULL DEFAULT '{}'::jsonb,
    status              TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','needs_clarification','satisfied','failed')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_task_goals_tid ON task_goals(task_id);

CREATE TABLE IF NOT EXISTS task_todolists (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id     UUID NOT NULL UNIQUE REFERENCES tasks(id) ON DELETE CASCADE,
    items       JSONB NOT NULL DEFAULT '[]'::jsonb,
    version     INTEGER NOT NULL DEFAULT 1,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS task_intents (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id          UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    goal_id          UUID REFERENCES task_goals(id) ON DELETE SET NULL,
    intent_type      TEXT NOT NULL,
    worker_role      TEXT NOT NULL,
    dedup_key        TEXT NOT NULL,
    title            TEXT NOT NULL,
    payload          JSONB NOT NULL DEFAULT '{}'::jsonb,
    depends_on       JSONB NOT NULL DEFAULT '[]'::jsonb,
    priority         INTEGER NOT NULL DEFAULT 50,
    status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','claimed','running','waiting_approval','completed','failed','dead_letter','cancelled')),
    claimed_by       TEXT NOT NULL DEFAULT '',
    claimed_at       TIMESTAMPTZ,
    heartbeat_at     TIMESTAMPTZ,
    retry_count      INTEGER NOT NULL DEFAULT 0,
    max_retries      INTEGER NOT NULL DEFAULT 3,
    next_retry_at    TIMESTAMPTZ,
    llm_provider_id  UUID,
    result           JSONB NOT NULL DEFAULT '{}'::jsonb,
    evidence         JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message    TEXT NOT NULL DEFAULT '',
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(task_id, dedup_key)
);
CREATE INDEX IF NOT EXISTS idx_task_intents_queue ON task_intents(task_id, status, priority DESC, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_task_intents_heartbeat ON task_intents(status, heartbeat_at);

CREATE TABLE IF NOT EXISTS workers (
    id              TEXT PRIMARY KEY,
    role            TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'idle' CHECK (status IN ('idle','planning','searching','analyzing','applying','waiting_approval','completed','failed')),
    current_task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    current_intent  UUID REFERENCES task_intents(id) ON DELETE SET NULL,
    llm_provider    TEXT NOT NULL DEFAULT '',
    tokens_used     BIGINT NOT NULL DEFAULT 0,
    last_heartbeat  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS worker_runs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    worker_id       TEXT NOT NULL,
    worker_role     TEXT NOT NULL,
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    intent_id       UUID REFERENCES task_intents(id) ON DELETE SET NULL,
    llm_provider    TEXT NOT NULL DEFAULT '',
    llm_model       TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'running',
    tokens_in       BIGINT NOT NULL DEFAULT 0,
    tokens_out      BIGINT NOT NULL DEFAULT 0,
    cost_usd        NUMERIC(10,6) NOT NULL DEFAULT 0,
    retry_count     INTEGER NOT NULL DEFAULT 0,
    result_summary  TEXT NOT NULL DEFAULT '',
    error_message   TEXT NOT NULL DEFAULT '',
    evidence        JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_worker_runs_task ON worker_runs(task_id, started_at DESC);

CREATE TABLE IF NOT EXISTS worker_traces (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    intent_id       UUID REFERENCES task_intents(id) ON DELETE SET NULL,
    worker_id       TEXT NOT NULL,
    agent_role      TEXT NOT NULL,
    event_type      TEXT NOT NULL,
    message         TEXT NOT NULL,
    data            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_worker_traces_task ON worker_traces(task_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_worker_traces_search ON worker_traces USING GIN (to_tsvector('english', message));

-- ============================================================================
-- 5. DUAL-GRAPH MEMORY ARCHITECTURE
-- ============================================================================
CREATE TABLE IF NOT EXISTS agent_memory (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scope           TEXT NOT NULL DEFAULT 'global',
    task_id         UUID REFERENCES tasks(id) ON DELETE CASCADE,
    memory_key      TEXT NOT NULL,
    content         TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    embedding       JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(scope, memory_key)
);

CREATE TABLE IF NOT EXISTS candidate_graph_nodes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    node_type       TEXT NOT NULL CHECK (node_type IN ('Candidate','CV','Skill','Certification','Employment','Education','Project','Language','JobPortal','Employer','Vacancy','JobRequirement','Application','Document')),
    entity_ref_id   TEXT NOT NULL DEFAULT '',
    label           TEXT NOT NULL,
    properties      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(candidate_id, node_type, entity_ref_id)
);
CREATE INDEX IF NOT EXISTS idx_cgn_cid ON candidate_graph_nodes(candidate_id, node_type);

CREATE TABLE IF NOT EXISTS candidate_graph_edges (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    source_node_id  UUID NOT NULL REFERENCES candidate_graph_nodes(id) ON DELETE CASCADE,
    target_node_id  UUID NOT NULL REFERENCES candidate_graph_nodes(id) ON DELETE CASCADE,
    relation        TEXT NOT NULL,
    properties      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(source_node_id, target_node_id, relation)
);

CREATE TABLE IF NOT EXISTS exploration_nodes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    node_type       TEXT NOT NULL CHECK (node_type IN ('Goal','Intent','Observation','Fact','Decision','Vacancy','Finding','Application','Evidence','Error','Approval')),
    entity_ref_id   TEXT NOT NULL DEFAULT '',
    label           TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'active',
    worker_id       TEXT NOT NULL DEFAULT '',
    properties      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_en_task ON exploration_nodes(task_id, node_type);

CREATE TABLE IF NOT EXISTS exploration_edges (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    source_node_id  UUID NOT NULL REFERENCES exploration_nodes(id) ON DELETE CASCADE,
    target_node_id  UUID NOT NULL REFERENCES exploration_nodes(id) ON DELETE CASCADE,
    relation        TEXT NOT NULL,
    properties      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(source_node_id, target_node_id, relation)
);

CREATE TABLE IF NOT EXISTS exploration_anchors (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id              UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    exploration_node_id  UUID NOT NULL REFERENCES exploration_nodes(id) ON DELETE CASCADE,
    candidate_node_id    UUID NOT NULL REFERENCES candidate_graph_nodes(id) ON DELETE CASCADE,
    anchor_type          TEXT NOT NULL DEFAULT 'references',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(exploration_node_id, candidate_node_id)
);

-- ============================================================================
-- 6. APPLICATIONS, DOCUMENTS, EVIDENCE & APPROVALS
-- ============================================================================
CREATE TABLE IF NOT EXISTS applications (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id          UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    vacancy_id            UUID NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    task_id               UUID REFERENCES tasks(id) ON DELETE SET NULL,
    employer_name         TEXT NOT NULL,
    position_title        TEXT NOT NULL,
    country               TEXT NOT NULL DEFAULT '',
    application_url       TEXT NOT NULL DEFAULT '',
    source_portal         TEXT NOT NULL DEFAULT '',
    match_score           NUMERIC(5,2) NOT NULL DEFAULT 0,
    cv_version_id         UUID REFERENCES cv_versions(id) ON DELETE SET NULL,
    cover_letter_doc_id   UUID,
    status                TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','ready_for_review','pending_approval','submitting','submitted','submission_uncertain','failed','rejected','interview','offer','withdrawn')),
    application_reference TEXT NOT NULL DEFAULT '',
    worker_responsible    TEXT NOT NULL DEFAULT '',
    auditor_verdict       TEXT NOT NULL DEFAULT 'pending',
    auditor_notes         TEXT NOT NULL DEFAULT '',
    form_snapshot         JSONB NOT NULL DEFAULT '{}'::jsonb,
    notes                 TEXT NOT NULL DEFAULT '',
    allow_duplicate       BOOLEAN NOT NULL DEFAULT FALSE,
    discovered_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    analyzed_at           TIMESTAMPTZ,
    prepared_at           TIMESTAMPTZ,
    submitted_at          TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Prevent duplicate non-withdrawn applications for the same candidate & vacancy unless explicitly overridden
CREATE UNIQUE INDEX IF NOT EXISTS uq_applications_candidate_vacancy
    ON applications(candidate_id, vacancy_id)
    WHERE allow_duplicate = FALSE AND status <> 'withdrawn';
CREATE INDEX IF NOT EXISTS idx_applications_status ON applications(status, updated_at DESC);

CREATE TABLE IF NOT EXISTS application_documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID REFERENCES applications(id) ON DELETE CASCADE,
    vacancy_id      UUID REFERENCES vacancies(id) ON DELETE SET NULL,
    candidate_id    UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    doc_kind        TEXT NOT NULL CHECK (doc_kind IN ('tailored_cv','cover_letter','intro_note','supporting','receipt')),
    title           TEXT NOT NULL,
    language        TEXT NOT NULL DEFAULT 'en',
    style           TEXT NOT NULL DEFAULT 'formal',
    content_text    TEXT NOT NULL DEFAULT '',
    pdf_path        TEXT NOT NULL DEFAULT '',
    docx_path       TEXT NOT NULL DEFAULT '',
    is_template     BOOLEAN NOT NULL DEFAULT FALSE,
    version_num     INTEGER NOT NULL DEFAULT 1,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_docs_app ON application_documents(application_id);

CREATE TABLE IF NOT EXISTS application_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    from_status     TEXT NOT NULL DEFAULT '',
    to_status       TEXT NOT NULL,
    actor           TEXT NOT NULL DEFAULT 'system',
    message         TEXT NOT NULL DEFAULT '',
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_events_aid ON application_events(application_id, created_at DESC);

CREATE TABLE IF NOT EXISTS application_evidence (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    evidence_type   TEXT NOT NULL CHECK (evidence_type IN ('confirmation_page','reference_number','confirmation_email','receipt_pdf','screenshot','dom_snapshot','error_capture')),
    summary         TEXT NOT NULL DEFAULT '',
    file_path       TEXT NOT NULL DEFAULT '',
    verbatim_text   TEXT NOT NULL DEFAULT '',
    verified_by     TEXT NOT NULL DEFAULT '',
    verified_at     TIMESTAMPTZ,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS approval_requests (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID REFERENCES tasks(id) ON DELETE CASCADE,
    intent_id       UUID REFERENCES task_intents(id) ON DELETE SET NULL,
    application_id  UUID REFERENCES applications(id) ON DELETE CASCADE,
    skill_id        UUID,
    request_type    TEXT NOT NULL CHECK (request_type IN ('application_submission','sensitive_declaration','browser_challenge','skill_install','profile_reconciliation','clarification')),
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    payload         JSONB NOT NULL DEFAULT '{}'::jsonb,
    status          TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','expired')),
    decided_by      UUID REFERENCES users(id),
    decision_source TEXT NOT NULL DEFAULT '',
    decision_note   TEXT NOT NULL DEFAULT '',
    decided_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_approvals_status ON approval_requests(status, created_at DESC);

-- ============================================================================
-- 7. MULTI-LLM PROVIDERS, MODELS & USAGE
-- ============================================================================
CREATE TABLE IF NOT EXISTS llm_providers (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                  TEXT NOT NULL UNIQUE,
    provider_type         TEXT NOT NULL CHECK (provider_type IN ('ollama','anthropic','openai','deepseek','gemini','openai_compatible')),
    base_url              TEXT NOT NULL DEFAULT '',
    api_key_enc           TEXT NOT NULL DEFAULT '',
    default_model         TEXT NOT NULL DEFAULT '',
    is_enabled            BOOLEAN NOT NULL DEFAULT TRUE,
    is_local              BOOLEAN NOT NULL DEFAULT FALSE,
    priority              INTEGER NOT NULL DEFAULT 100,
    context_window        INTEGER NOT NULL DEFAULT 128000,
    temperature           NUMERIC(3,2) NOT NULL DEFAULT 0.2,
    timeout_seconds       INTEGER NOT NULL DEFAULT 90,
    monthly_budget_usd    NUMERIC(10,4) NOT NULL DEFAULT 50.0,
    rate_limit_rpm        INTEGER NOT NULL DEFAULT 60,
    data_sharing_policy   TEXT NOT NULL DEFAULT 'explicit_consent',
    health_status         TEXT NOT NULL DEFAULT 'unknown' CHECK (health_status IN ('unknown','healthy','degraded','unavailable')),
    last_checked_at       TIMESTAMPTZ,
    last_error            TEXT NOT NULL DEFAULT '',
    extra_config          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS llm_models (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id        UUID NOT NULL REFERENCES llm_providers(id) ON DELETE CASCADE,
    model_id           TEXT NOT NULL,
    display_name       TEXT NOT NULL DEFAULT '',
    context_window     INTEGER NOT NULL DEFAULT 128000,
    cost_in_per_1m     NUMERIC(10,4) NOT NULL DEFAULT 0,
    cost_out_per_1m    NUMERIC(10,4) NOT NULL DEFAULT 0,
    supports_json      BOOLEAN NOT NULL DEFAULT TRUE,
    supports_streaming BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(provider_id, model_id)
);

CREATE TABLE IF NOT EXISTS llm_role_assignments (
    agent_role      TEXT PRIMARY KEY,
    provider_id     UUID REFERENCES llm_providers(id) ON DELETE SET NULL,
    model_id        TEXT NOT NULL DEFAULT '',
    fallback_ids    JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS llm_usage (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id     UUID REFERENCES llm_providers(id) ON DELETE SET NULL,
    provider_name   TEXT NOT NULL DEFAULT '',
    model_id        TEXT NOT NULL DEFAULT '',
    task_id         UUID REFERENCES tasks(id) ON DELETE SET NULL,
    worker_id       TEXT NOT NULL DEFAULT '',
    agent_role      TEXT NOT NULL DEFAULT '',
    tokens_in       BIGINT NOT NULL DEFAULT 0,
    tokens_out      BIGINT NOT NULL DEFAULT 0,
    cost_usd        NUMERIC(10,6) NOT NULL DEFAULT 0,
    latency_ms      INTEGER NOT NULL DEFAULT 0,
    success         BOOLEAN NOT NULL DEFAULT TRUE,
    error_message   TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_llm_usage_created ON llm_usage(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_llm_usage_task ON llm_usage(task_id);

-- ============================================================================
-- 8. SKILLS REGISTRY, MCP SERVERS & BROWSER SESSIONS
-- ============================================================================
CREATE TABLE IF NOT EXISTS skills_registry (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                 TEXT NOT NULL UNIQUE,
    skill_id             TEXT NOT NULL DEFAULT '',
    description          TEXT NOT NULL DEFAULT '',
    source_url           TEXT NOT NULL DEFAULT '',
    source_registry      TEXT NOT NULL DEFAULT 'skills.sh',
    version              TEXT NOT NULL DEFAULT '1.0.0',
    author               TEXT NOT NULL DEFAULT '',
    license              TEXT NOT NULL DEFAULT 'unknown',
    dependencies         JSONB NOT NULL DEFAULT '[]'::jsonb,
    capabilities         JSONB NOT NULL DEFAULT '[]'::jsonb,
    permissions_required JSONB NOT NULL DEFAULT '[]'::jsonb,
    install_status       TEXT NOT NULL DEFAULT 'discovered' CHECK (install_status IN ('discovered','sandbox_testing','pending_approval','installed','rejected','disabled')),
    verification_status  TEXT NOT NULL DEFAULT 'unverified' CHECK (verification_status IN ('unverified','verified','failed')),
    security_status      TEXT NOT NULL DEFAULT 'pending' CHECK (security_status IN ('pending','passed','warning','blocked')),
    security_report      JSONB NOT NULL DEFAULT '{}'::jsonb,
    sandbox_path         TEXT NOT NULL DEFAULT '',
    installed_path       TEXT NOT NULL DEFAULT '',
    sha256_integrity     TEXT NOT NULL DEFAULT '',
    installed_at         TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mcp_servers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL UNIQUE,
    transport       TEXT NOT NULL CHECK (transport IN ('http','sse','stdio')),
    endpoint_url    TEXT NOT NULL DEFAULT '',
    command         TEXT NOT NULL DEFAULT '',
    args            JSONB NOT NULL DEFAULT '[]'::jsonb,
    headers_enc     TEXT NOT NULL DEFAULT '',
    env_enc         TEXT NOT NULL DEFAULT '',
    allowed_tools   JSONB NOT NULL DEFAULT '[]'::jsonb,
    disabled_tools  JSONB NOT NULL DEFAULT '[]'::jsonb,
    discovered_tools JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    health_status   TEXT NOT NULL DEFAULT 'unknown',
    last_checked_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mcp_executions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    server_id       UUID NOT NULL REFERENCES mcp_servers(id) ON DELETE CASCADE,
    tool_name       TEXT NOT NULL,
    worker_id       TEXT NOT NULL DEFAULT '',
    task_id         UUID REFERENCES tasks(id) ON DELETE SET NULL,
    arguments_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    result_summary  TEXT NOT NULL DEFAULT '',
    success         BOOLEAN NOT NULL DEFAULT TRUE,
    duration_ms     INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS browser_sessions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID REFERENCES users(id) ON DELETE CASCADE,
    portal_name        TEXT NOT NULL,
    domain             TEXT NOT NULL,
    profile_dir        TEXT NOT NULL DEFAULT '',
    storage_state_enc  TEXT NOT NULL DEFAULT '',
    auth_status        TEXT NOT NULL DEFAULT 'unauthenticated' CHECK (auth_status IN ('unauthenticated','waiting_user_login','authenticated','expired','challenge_required')),
    last_url           TEXT NOT NULL DEFAULT '',
    last_screenshot    TEXT NOT NULL DEFAULT '',
    last_used_at       TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, domain)
);

CREATE TABLE IF NOT EXISTS browser_actions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID REFERENCES browser_sessions(id) ON DELETE SET NULL,
    application_id  UUID REFERENCES applications(id) ON DELETE SET NULL,
    task_id         UUID REFERENCES tasks(id) ON DELETE SET NULL,
    worker_id       TEXT NOT NULL DEFAULT '',
    website         TEXT NOT NULL DEFAULT '',
    url             TEXT NOT NULL DEFAULT '',
    action          TEXT NOT NULL,
    result          TEXT NOT NULL DEFAULT 'ok',
    screenshot_path TEXT NOT NULL DEFAULT '',
    error_details   TEXT NOT NULL DEFAULT '',
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_browser_actions_created ON browser_actions(created_at DESC);

-- ============================================================================
-- 9. NOTIFICATIONS, INTERVIEW PREP, AUDIT LOGS & SYSTEM SETTINGS
-- ============================================================================
CREATE TABLE IF NOT EXISTS notification_channels (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL UNIQUE,
    channel_type    TEXT NOT NULL CHECK (channel_type IN ('smtp','gmail','telegram','webhook','dashboard')),
    config_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    secrets_enc     TEXT NOT NULL DEFAULT '',
    events_filter   JSONB NOT NULL DEFAULT '["high_match","application_ready","approval_required","application_submitted","application_failed","interview_detected","task_completed","budget_limit"]'::jsonb,
    is_enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS notifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    event_type      TEXT NOT NULL,
    severity        TEXT NOT NULL DEFAULT 'info' CHECK (severity IN ('info','success','warning','error')),
    title           TEXT NOT NULL,
    body            TEXT NOT NULL,
    channel         TEXT NOT NULL DEFAULT 'dashboard',
    delivery_status TEXT NOT NULL DEFAULT 'delivered',
    is_read         BOOLEAN NOT NULL DEFAULT FALSE,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, is_read, created_at DESC);

CREATE TABLE IF NOT EXISTS interview_preps (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id        UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    vacancy_id            UUID REFERENCES vacancies(id) ON DELETE SET NULL,
    technical_questions   JSONB NOT NULL DEFAULT '[]'::jsonb,
    behavioral_questions  JSONB NOT NULL DEFAULT '[]'::jsonb,
    company_brief         TEXT NOT NULL DEFAULT '',
    gap_mitigation_notes  JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    actor           TEXT NOT NULL,
    action          TEXT NOT NULL,
    resource_type   TEXT NOT NULL DEFAULT '',
    resource_id     TEXT NOT NULL DEFAULT '',
    ip_address      TEXT NOT NULL DEFAULT '',
    outcome         TEXT NOT NULL DEFAULT 'success',
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(created_at DESC);

CREATE TABLE IF NOT EXISTS system_settings (
    setting_key     TEXT PRIMARY KEY,
    value_json      JSONB NOT NULL DEFAULT '{}'::jsonb,
    secret_enc      TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
