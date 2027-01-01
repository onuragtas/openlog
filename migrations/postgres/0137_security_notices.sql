-- openlog:phase expand
-- 0137_security_notices: what is known about a finding when it opens, and the findings that wait to be told about
-- (docs/contracts/security.md §6 and §12, D-174).
--
-- Mixed versions (releases-updates.md §6): an older binary leaves the new columns at their defaults and puts its messages into the outbox
-- itself, as before. What a newer one has queued here is sent by a newer one; going back to an older version within that minute leaves the
-- message unsent, while the finding itself stays on the findings screen.

-- {"process": "...", "remote_address": "..."}: bounded, masked, and never part of the finding's identity.
ALTER TABLE security_findings ADD COLUMN IF NOT EXISTS context jsonb NOT NULL DEFAULT '{}'::jsonb;
-- When what else openlog knows was looked up; NULL = not yet.
ALTER TABLE security_findings ADD COLUMN IF NOT EXISTS context_at timestamptz;
CREATE INDEX IF NOT EXISTS security_findings_context_idx ON security_findings (opened_at) WHERE context_at IS NULL AND kind = 'event' AND source = 'rules';

CREATE TABLE IF NOT EXISTS security_notices (
    finding_id     uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    reopen_count   integer NOT NULL,
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- Findings with the same one go out in one message: the subject's type and id.
    bundle         text NOT NULL,
    reopened       boolean NOT NULL DEFAULT false,
    queued_at      timestamptz NOT NULL,
    -- The earliest one of a bundle sends all of it.
    send_at        timestamptz NOT NULL,
    claimed_by     text NOT NULL DEFAULT '',
    claimed_until  timestamptz NOT NULL DEFAULT 'epoch',
    PRIMARY KEY (finding_id, reopen_count)
);
CREATE INDEX IF NOT EXISTS security_notices_due_idx ON security_notices (send_at);
CREATE INDEX IF NOT EXISTS security_notices_bundle_idx ON security_notices (org_id, bundle);
