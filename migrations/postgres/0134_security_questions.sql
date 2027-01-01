-- openlog:phase expand
-- 0134_security_questions: questions that people ask Claude from Telegram, and who waits there for a review
-- (docs/contracts/security-review.md §10, D-177).
--
-- Mixed versions (releases-updates.md §6): an older api pod that finishes a review does not know that somebody waits for it in a chat; the
-- verdict is then only on the finding. It neither takes questions nor answers them.

-- Questions are a setting of their own beside the reviews.
ALTER TABLE security_review_settings ADD COLUMN IF NOT EXISTS questions boolean NOT NULL DEFAULT false;

-- The Telegram message the verdict is an answer to; NULL = nobody waits in a chat.
ALTER TABLE security_reviews ADD COLUMN IF NOT EXISTS reply_channel_id uuid REFERENCES alert_channels (id) ON DELETE SET NULL;
ALTER TABLE security_reviews ADD COLUMN IF NOT EXISTS reply_message_id bigint;
ALTER TABLE security_reviews ADD COLUMN IF NOT EXISTS reply_thread_id bigint;

CREATE TABLE IF NOT EXISTS security_questions (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id            uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- Where it was asked. The message makes asking twice the same as asking once.
    reply_channel_id  uuid REFERENCES alert_channels (id) ON DELETE SET NULL,
    reply_message_id  bigint NOT NULL,
    reply_thread_id   bigint NOT NULL DEFAULT 0,
    -- The question whose answer this one was a reply to.
    parent_id         uuid REFERENCES security_questions (id) ON DELETE SET NULL,
    asked_by          uuid REFERENCES users (id) ON DELETE SET NULL,
    asked_at          timestamptz NOT NULL DEFAULT now(),
    question          text NOT NULL CHECK (length(btrim(question)) BETWEEN 1 AND 1000),
    status            text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    started_at        timestamptz,
    finished_at       timestamptz,
    owner             text NOT NULL DEFAULT '',
    lease_until       timestamptz,
    model             text NOT NULL DEFAULT '',
    language          text NOT NULL DEFAULT 'en',
    -- The checked answer: its text, the facts with the checks behind them, warnings.
    answer            jsonb NOT NULL DEFAULT '{}'::jsonb,
    error_code        text NOT NULL DEFAULT '' CHECK (length(error_code) <= 40),
    error             text NOT NULL DEFAULT '' CHECK (length(error) <= 1000),
    requests          integer NOT NULL DEFAULT 0,
    checks            integer NOT NULL DEFAULT 0,
    input_tokens      bigint NOT NULL DEFAULT 0,
    cached_tokens     bigint NOT NULL DEFAULT 0,
    output_tokens     bigint NOT NULL DEFAULT 0
);
-- One at a time per organization.
CREATE UNIQUE INDEX IF NOT EXISTS security_questions_active ON security_questions (org_id) WHERE status IN ('queued', 'running');
CREATE UNIQUE INDEX IF NOT EXISTS security_questions_message ON security_questions (reply_channel_id, reply_message_id);
CREATE INDEX IF NOT EXISTS security_questions_org_idx ON security_questions (org_id, asked_at DESC);
CREATE INDEX IF NOT EXISTS security_questions_prune_idx ON security_questions (asked_at);

-- What was sent for a question, as in security_review_steps.
CREATE TABLE IF NOT EXISTS security_question_steps (
    question_id  uuid NOT NULL REFERENCES security_questions (id) ON DELETE CASCADE,
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    n            integer NOT NULL,
    tool         text NOT NULL DEFAULT '',
    input        jsonb NOT NULL DEFAULT '{}'::jsonb,
    output       text NOT NULL DEFAULT '',
    failed       boolean NOT NULL DEFAULT false,
    at           timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (question_id, n)
);
