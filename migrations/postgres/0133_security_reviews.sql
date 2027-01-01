-- openlog:phase expand
-- 0133_security_reviews: a second opinion on a finding from Claude (docs/contracts/security-review.md, D-173): the settings of an
-- organization, the reviews with what was sent for them, and the notes that people wrote for them.
--
-- Mixed versions (releases-updates.md §6): only new tables. An older pod neither asks for a review nor runs one.

CREATE TABLE IF NOT EXISTS security_review_settings (
    org_id           uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    enabled          boolean NOT NULL DEFAULT false,
    -- Review severe events by themselves when they open.
    automatic        boolean NOT NULL DEFAULT false,
    model            text NOT NULL DEFAULT '' CHECK (length(model) <= 100), -- '' = the default
    language         text NOT NULL DEFAULT 'en' CHECK (language IN ('en', 'tr')),
    daily_limit      integer NOT NULL DEFAULT 20 CHECK (daily_limit BETWEEN 1 AND 500),
    -- Encrypted with OPENLOG_SECRETS_KEY, for this organization only; '' = none.
    api_key          text NOT NULL DEFAULT '',
    api_key_set_at   timestamptz,
    api_key_set_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    -- The version of the text about what is sent that somebody agreed to; 0 = nobody did.
    consent_version  integer NOT NULL DEFAULT 0,
    consent_at       timestamptz,
    consent_by       uuid REFERENCES users (id) ON DELETE SET NULL,
    tested_at        timestamptz,
    updated_by       uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT enabled OR (consent_version > 0 AND api_key <> ''))
);

CREATE TABLE IF NOT EXISTS security_reviews (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    finding_id     uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    status         text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    automatic      boolean NOT NULL DEFAULT false,
    requested_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    requested_at   timestamptz NOT NULL DEFAULT now(),
    -- An automatic review waits a little, so that what happened right after the event has arrived.
    not_before     timestamptz NOT NULL DEFAULT now(),
    started_at     timestamptz,
    finished_at    timestamptz,
    -- Who works on it. A running review whose lease ended has lost its process.
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz,
    model          text NOT NULL DEFAULT '',
    language       text NOT NULL DEFAULT 'en',
    verdict        text NOT NULL DEFAULT '' CHECK (verdict IN ('', 'attack', 'suspicious', 'likely_authorized', 'false_positive', 'unclear')),
    confidence     integer NOT NULL DEFAULT 0 CHECK (confidence BETWEEN 0 AND 100),
    -- The checked answer: summary, reasons with the checks behind them, what to do, warnings, a suggested note.
    answer         jsonb NOT NULL DEFAULT '{}'::jsonb,
    error_code     text NOT NULL DEFAULT '' CHECK (length(error_code) <= 40),
    error          text NOT NULL DEFAULT '' CHECK (length(error) <= 1000),
    requests       integer NOT NULL DEFAULT 0,
    checks         integer NOT NULL DEFAULT 0,
    input_tokens   bigint NOT NULL DEFAULT 0,
    cached_tokens  bigint NOT NULL DEFAULT 0,
    output_tokens  bigint NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS security_reviews_active ON security_reviews (finding_id) WHERE status IN ('queued', 'running');
CREATE INDEX IF NOT EXISTS security_reviews_finding_idx ON security_reviews (finding_id, requested_at DESC);
CREATE INDEX IF NOT EXISTS security_reviews_org_idx ON security_reviews (org_id, requested_at);
CREATE INDEX IF NOT EXISTS security_reviews_queue_idx ON security_reviews (not_before) WHERE status IN ('queued', 'running');

-- What was sent for a review, as it was sent: n = 0 is the finding itself, each other one the answer to a question Claude asked.
CREATE TABLE IF NOT EXISTS security_review_steps (
    review_id   uuid NOT NULL REFERENCES security_reviews (id) ON DELETE CASCADE,
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    n           integer NOT NULL,
    tool        text NOT NULL DEFAULT '',
    input       jsonb NOT NULL DEFAULT '{}'::jsonb,
    output      text NOT NULL DEFAULT '',
    failed      boolean NOT NULL DEFAULT false,
    at          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (review_id, n)
);
CREATE INDEX IF NOT EXISTS security_review_steps_prune_idx ON security_review_steps (at);

-- Facts that people wrote down for reviews ("the 03:00 rsync is the backup job").
CREATE TABLE IF NOT EXISTS security_review_notes (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    scope        text NOT NULL CHECK (scope IN ('organization', 'host', 'rule', 'address')),
    -- host.id, rule id, or an address or network; '' for the organization.
    scope_value  text NOT NULL DEFAULT '' CHECK (length(scope_value) <= 512),
    text         text NOT NULL CHECK (length(btrim(text)) BETWEEN 1 AND 1000),
    -- Claude proposed the text and a person added it.
    suggested    boolean NOT NULL DEFAULT false,
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK ((scope = 'organization') = (scope_value = ''))
);
CREATE INDEX IF NOT EXISTS security_review_notes_idx ON security_review_notes (org_id, scope, scope_value);
