-- openlog:phase expand
-- 0157_security_protection: changes that weaken the protection (docs/contracts/security-operations.md §5, D-185).
--
-- Mixed versions: everything is added. An older process makes such changes and writes them into the audit log as it always did; the newer openlog-alert reads them
-- there, so they are told as well, with less to undo.

-- One row per change that was told, made from the audit log. undo says what to restore, null = it cannot be undone from here.
CREATE TABLE IF NOT EXISTS security_protection_changes (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id             uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    audit_id           bigint NOT NULL,
    at                 timestamptz NOT NULL,
    kind               text NOT NULL CHECK (length(kind) BETWEEN 1 AND 50),
    target             text NOT NULL DEFAULT '',
    name               text NOT NULL DEFAULT '',
    actor_email        text NOT NULL DEFAULT '',
    actor_api_key_name text NOT NULL DEFAULT '',
    actor_ip           text NOT NULL DEFAULT '',
    undo               jsonb,
    told               integer NOT NULL DEFAULT 0, -- channels
    undone_at          timestamptz,
    undone_by          uuid REFERENCES users (id) ON DELETE SET NULL,
    undone_email       text NOT NULL DEFAULT '',
    UNIQUE (audit_id, kind, target)
);
CREATE INDEX IF NOT EXISTS security_protection_changes_org_idx ON security_protection_changes (org_id, at DESC);

-- Which channels security messages reached when they were last looked at; one that is no longer among them was taken away.
CREATE TABLE IF NOT EXISTS security_protection_state (
    org_id     uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    channels   jsonb NOT NULL DEFAULT '{}',
    told_at    timestamptz, -- of the last message
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- How far the audit log was read: one row.
CREATE TABLE IF NOT EXISTS security_protection_cursor (
    one      boolean PRIMARY KEY DEFAULT true CHECK (one),
    audit_id bigint NOT NULL
);

-- Exceptions by pattern (§6): what the findings of a rule on one host or on all have to look like to be accepted when they open. rule_id and item may hold "*" for any text;
-- host_id '' is every host. There is no pattern without an end.
CREATE TABLE IF NOT EXISTS security_exception_patterns (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id       text NOT NULL CHECK (length(rule_id) BETWEEN 1 AND 200),
    host_id       text NOT NULL DEFAULT '' CHECK (length(host_id) <= 256),
    item          text NOT NULL DEFAULT '*' CHECK (length(item) BETWEEN 1 AND 1000),
    reason        text NOT NULL CHECK (reason <> ''),
    origin        text NOT NULL DEFAULT 'manual' CHECK (origin IN ('manual', 'import')),
    owner_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    owner_email   text NOT NULL DEFAULT '',
    created_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    ended_at      timestamptz,
    end_reason    text NOT NULL DEFAULT '',
    last_used_at  timestamptz,
    CHECK (expires_at <= created_at + interval '91 days')
);
CREATE UNIQUE INDEX IF NOT EXISTS security_exception_patterns_active ON security_exception_patterns (org_id, rule_id, host_id, md5(item)) WHERE ended_at IS NULL;
-- The pattern that made an exception; NULL = a person, for this finding.
ALTER TABLE security_exceptions ADD COLUMN IF NOT EXISTS pattern_id uuid REFERENCES security_exception_patterns (id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS security_exceptions_pattern_idx ON security_exceptions (pattern_id) WHERE pattern_id IS NOT NULL AND ended_at IS NULL;

-- Listening ports that other machines can reach (§7). host_id '' = expected on every host. program is the executable without its version numbers, or "image:<repository>" of
-- the container that publishes the port. port 0 stands for every port above 32767, which programs choose anew at each start.
CREATE TABLE IF NOT EXISTS security_ports (
    id         uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE, -- names the row towards the API
    org_id     uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id    text NOT NULL CHECK (length(host_id) <= 256),
    protocol   text NOT NULL CHECK (protocol IN ('tcp', 'udp')),
    port       integer NOT NULL CHECK (port BETWEEN 0 AND 65535),
    program    text NOT NULL CHECK (length(program) <= 600),
    state      text NOT NULL CHECK (state IN ('learned', 'reported', 'expected', 'removed')), -- removed: a person took it back, so the next time it is seen it is new,
    first_seen timestamptz NOT NULL,
    last_seen  timestamptz NOT NULL,
    decided_by uuid REFERENCES users (id) ON DELETE SET NULL,
    note       text NOT NULL DEFAULT '',
    PRIMARY KEY (org_id, host_id, protocol, port, program)
);
CREATE INDEX IF NOT EXISTS security_ports_prune_idx ON security_ports (last_seen);
-- Since when a host's ports are learned, and the snapshot that was looked at last.
CREATE TABLE IF NOT EXISTS security_port_hosts (
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id        text NOT NULL,
    learning_since timestamptz NOT NULL,
    snapshot_at    timestamptz NOT NULL,
    PRIMARY KEY (org_id, host_id)
);

-- The list of outbound connections starts by itself (§8): what a host connected to while it was learned counts as allowed. false = a person decided, with outbound_alerts as
-- it always was. Who had decided before this version keeps their decision. outbound_started_at is when this version first looked at the organization: what was seen until
-- then is known too, so that an update reports nothing old.
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS outbound_learned boolean NOT NULL DEFAULT true;
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS outbound_started_at timestamptz;
UPDATE security_settings s SET outbound_learned = false WHERE EXISTS (SELECT 1 FROM audit_log a WHERE a.org_id = s.org_id AND a.action = 'security.outbound.alerts');
