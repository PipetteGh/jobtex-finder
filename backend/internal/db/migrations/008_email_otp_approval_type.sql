-- Migration 008: Allow 'email_otp' approval request type for serialized Greenhouse/ATS email verification codes
ALTER TABLE approval_requests DROP CONSTRAINT IF EXISTS approval_requests_request_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_request_type_check
  CHECK (request_type IN (
    'application_submission',
    'sensitive_declaration',
    'browser_challenge',
    'email_otp',
    'skill_install',
    'profile_reconciliation',
    'clarification'
  ));
