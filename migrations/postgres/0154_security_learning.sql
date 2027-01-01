-- openlog:phase expand
-- 0154_security_learning: what the learning rules know and what an administrator expects (docs/contracts/security.md §4.1, D-183).
--
-- Mixed versions: everything is added. An older openlog-alert neither reads what is expected nor the strict mode or the ends of the learning,
-- so during a rolling update it can report an expected login, or stay silent for one more run; its own values stay valid. Counts of connections
-- and of learned entries begin with this version.

-- A person ended learning. It counts for what had begun to learn before that moment: rule_id '' = every rule, host_id '' = every host. A host
-- that appears later still learns. Every end is kept, because logs of the time before can arrive after the next one.
CREATE TABLE IF NOT EXISTS security_learning_ends (
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id   text NOT NULL CHECK (length(rule_id) <= 100),
    host_id   text NOT NULL CHECK (length(host_id) <= 256),
    ended_at  timestamptz NOT NULL,
    ended_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    PRIMARY KEY (org_id, rule_id, host_id, ended_at)
);

-- Who did what behind a learned value: the value of an SSH login is its source, an item is a user with a source.
CREATE TABLE IF NOT EXISTS security_learned_items (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id      text NOT NULL,
    host_id      text NOT NULL,
    value        text NOT NULL CHECK (length(value) BETWEEN 1 AND 512),
    item         text NOT NULL CHECK (length(item) <= 512),
    user_name    text NOT NULL DEFAULT '',
    source       text NOT NULL DEFAULT '',
    target       text NOT NULL DEFAULT '',
    first_seen   timestamptz NOT NULL,
    last_seen    timestamptz NOT NULL,
    occurrences  bigint NOT NULL DEFAULT 0,
    reported     boolean NOT NULL DEFAULT false,
    -- Removed by a person. What is seen after this moment is new; once last_seen is later, the entry is known again.
    forgotten_at timestamptz,
    PRIMARY KEY (org_id, rule_id, host_id, value, item)
);
CREATE INDEX IF NOT EXISTS security_learned_items_prune_idx ON security_learned_items (last_seen);
ALTER TABLE security_baselines ADD COLUMN IF NOT EXISTS forgotten_at timestamptz;
ALTER TABLE security_outbound_seen ADD COLUMN IF NOT EXISTS occurrences bigint NOT NULL DEFAULT 0;

-- What an administrator expects: it is not reported and teaches nothing. Empty fields mean any. One that has ended is kept for as long as a
-- learned value is, because the next occurrence after it is new.
CREATE TABLE IF NOT EXISTS security_expected (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    kind         text NOT NULL CHECK (kind IN ('ssh_login', 'sudo')),
    host_id      text NOT NULL DEFAULT '' CHECK (length(host_id) <= 256),
    user_name    text NOT NULL DEFAULT '' CHECK (length(user_name) <= 256),
    network      text NOT NULL DEFAULT '' CHECK (length(network) <= 64),
    target       text NOT NULL DEFAULT '' CHECK (length(target) <= 256),
    command      text NOT NULL DEFAULT '' CHECK (length(command) <= 1024),
    reason       text NOT NULL CHECK (reason <> ''),
    origin       text NOT NULL DEFAULT 'manual' CHECK (origin IN ('manual', 'finding', 'import')),
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz,
    ended_at     timestamptz,
    ended_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    last_used_at timestamptz,
    CHECK (user_name <> '' OR network <> '')
);
CREATE UNIQUE INDEX IF NOT EXISTS security_expected_active ON security_expected (org_id, kind, host_id, user_name, network, target, md5(command)) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS security_expected_org_idx ON security_expected (org_id, created_at);

-- Strict mode of a rule: from strict_since on, everything that is not expected is reported. strict_severity '' = the rule's own.
ALTER TABLE security_rules ADD COLUMN IF NOT EXISTS strict_since timestamptz;
ALTER TABLE security_rules ADD COLUMN IF NOT EXISTS strict_severity text NOT NULL DEFAULT '' CHECK (strict_severity IN ('', 'critical', 'high', 'medium', 'low', 'info'));

-- The mildest severity that is sent at once; what is milder waits for the daily digest.
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS notify_severity text NOT NULL DEFAULT 'high' CHECK (notify_severity IN ('critical', 'high', 'medium', 'low'));
