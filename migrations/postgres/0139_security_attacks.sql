-- openlog:phase expand
-- 0139_security_attacks: findings that belong to one attack (docs/contracts/security.md §14, D-174).
--
-- Mixed versions (releases-updates.md §6): only new tables and a column with a default. A finding an older binary opens has no links and
-- joins nothing; one it closes changes the status of its group with the next change a newer binary makes.

-- What a finding can be linked by: ip:<address>, hash:<sha256>, user:<host>:<name>, process:<host>:<path>.
ALTER TABLE security_findings ADD COLUMN IF NOT EXISTS links text[] NOT NULL DEFAULT '{}';
-- access, execution or network; '' = none of them.
ALTER TABLE security_findings ADD COLUMN IF NOT EXISTS phase text NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS security_findings_links_idx ON security_findings USING gin (links) WHERE links <> '{}';

CREATE TABLE IF NOT EXISTS security_attacks (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- Follows from the findings: open while one of them is, resolved when none is open or acknowledged.
    status         text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acknowledged', 'resolved')),
    -- severity is base_severity, the highest of its findings, or one step above it for the reasons in raised_by.
    severity       text NOT NULL CHECK (severity IN ('critical', 'high', 'medium', 'low', 'info')),
    base_severity  text NOT NULL CHECK (base_severity IN ('critical', 'high', 'medium', 'low', 'info')),
    raised_by      text[] NOT NULL DEFAULT '{}',
    links          text[] NOT NULL DEFAULT '{}',
    hosts          text[] NOT NULL DEFAULT '{}',
    phases         text[] NOT NULL DEFAULT '{}',
    findings       integer NOT NULL DEFAULT 0,
    first_seen_at  timestamptz NOT NULL,
    last_seen_at   timestamptz NOT NULL,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS security_attacks_list_idx ON security_attacks (org_id, status, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS security_attack_findings (
    attack_id   uuid NOT NULL REFERENCES security_attacks (id) ON DELETE CASCADE,
    finding_id  uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    joined_at   timestamptz NOT NULL,
    PRIMARY KEY (attack_id, finding_id)
);
CREATE INDEX IF NOT EXISTS security_attack_findings_finding_idx ON security_attack_findings (finding_id, joined_at DESC);
