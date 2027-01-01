-- openlog:phase expand
-- 0155_security_own_reviewer: reviews by openlog-reviewer, which starts a tool of the person's own, instead of with an API key
-- (docs/contracts/security-review.md §11, D-184).
--
-- Mixed versions (releases-updates.md §6): `enabled` stays false for an organization that chose its own reviewer, so an older api pod sends
-- nothing to Anthropic for it. Such a pod may take one of its reviews in the minutes of an update and end it as switched off; it can be asked
-- for again.

ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS provider text NOT NULL DEFAULT 'api';
ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS own_enabled boolean NOT NULL DEFAULT false;
-- The consent to the text for an own reviewer, which says something else than the one for an API key.
ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS own_consent_version integer NOT NULL DEFAULT 0;
ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS own_consent_at timestamptz;
ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS own_consent_by uuid REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE security_review_settings DROP CONSTRAINT IF EXISTS security_review_settings_provider_check;
ALTER TABLE security_review_settings ADD CONSTRAINT security_review_settings_provider_check CHECK (provider IN ('api', 'own'));
ALTER TABLE security_review_settings DROP CONSTRAINT IF EXISTS security_review_settings_own_check;
ALTER TABLE security_review_settings ADD CONSTRAINT security_review_settings_own_check CHECK (NOT own_enabled OR own_consent_version > 0);

-- Who makes it is fixed when it is asked for. session is what the server remembers between two questions of an own reviewer.
ALTER TABLE security_reviews ADD COLUMN IF NOT EXISTS provider text NOT NULL DEFAULT 'api';
ALTER TABLE security_reviews ADD COLUMN IF NOT EXISTS session jsonb NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE security_questions ADD COLUMN IF NOT EXISTS provider text NOT NULL DEFAULT 'api';
ALTER TABLE security_questions ADD COLUMN IF NOT EXISTS session jsonb NOT NULL DEFAULT '{}'::jsonb;

-- The reviewers of the installation, as they report themselves. They belong to the operator and not to an organization.
CREATE TABLE IF NOT EXISTS security_reviewers (
    instance           text PRIMARY KEY CHECK (length(instance) BETWEEN 1 AND 100),
    version            text NOT NULL DEFAULT '',
    tool               text NOT NULL DEFAULT '',
    tool_version       text NOT NULL DEFAULT '',
    -- ready, or what is missing.
    state              text NOT NULL DEFAULT '',
    last_seen_at       timestamptz NOT NULL,
    last_job_at        timestamptz,
    -- A test that somebody asked for, and how it ended. It holds nothing of an organization.
    test_requested_at  timestamptz,
    test_finished_at   timestamptz,
    test_error         text NOT NULL DEFAULT '',
    test_model         text NOT NULL DEFAULT '',
    test_milliseconds  integer NOT NULL DEFAULT 0
);

-- The operator lets this organization use the installation's reviewer, which works with the operator's account.
ALTER TABLE org_saas_state ADD COLUMN IF NOT EXISTS reviewer_allowed boolean NOT NULL DEFAULT false;
