-- openlog:phase expand
-- 0115_security_sensor: the hosts that run openlog-security-agent, what openlog knows of their files, and the outbound
-- allowlist (docs/contracts/security-sensor.md, D-163).
--
-- Mixed versions (releases-updates.md §6): only new tables and a column with a default; an older binary reads and writes
-- none of it. The sensor's reading position is a table of its own and not a third stream of security_rule_streams, because an
-- older openlog-alert would claim that row and evaluate log rules under its name.

-- When ingest was able to record contacts. Silence is only evidence while somebody was listening: a sensor or host counts as
-- silent when an ingest process has been running for longer than the silence lasts.
CREATE TABLE IF NOT EXISTS ingest_liveness (
    instance  text PRIMARY KEY,
    since     timestamptz NOT NULL,
    last_at   timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS security_sensors (
    org_id           uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id          text NOT NULL CHECK (octet_length(host_id) BETWEEN 1 AND 256),
    host_name        text NOT NULL DEFAULT '' CHECK (length(host_name) <= 300),
    -- Written by ingest itself, not through Kafka: a slow pipeline is not a silent sensor.
    first_contact_at timestamptz NOT NULL,
    last_contact_at  timestamptz NOT NULL,
    -- The newest status report, and when it was made (the host's clock).
    status           jsonb NOT NULL DEFAULT '{}'::jsonb,
    status_at        timestamptz,
    -- When the host's connections were first seen; learning counts from here.
    learning_since   timestamptz,
    PRIMARY KEY (org_id, host_id)
);
CREATE INDEX IF NOT EXISTS security_sensors_contact_idx ON security_sensors (last_contact_at);

-- Who reads the sensor events of an organization and how far.
CREATE TABLE IF NOT EXISTS security_sensor_streams (
    org_id       uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    owner        text NOT NULL DEFAULT '',
    lease_until  timestamptz NOT NULL DEFAULT 'epoch',
    next_run_at  timestamptz NOT NULL DEFAULT now(),
    -- Position in security_events.inserted_at.
    cursor_at    timestamptz,
    last_wide_at timestamptz,
    last_run_at  timestamptz,
    last_error   text NOT NULL DEFAULT '' CHECK (length(last_error) <= 2000)
);
CREATE INDEX IF NOT EXISTS security_sensor_streams_due_idx ON security_sensor_streams (next_run_at);

-- The last file report applied per host and category. No row = nothing is known, and the next complete report is the baseline.
CREATE TABLE IF NOT EXISTS security_file_heads (
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id   text NOT NULL,
    category  text NOT NULL CHECK (length(category) BETWEEN 1 AND 40),
    session   bigint NOT NULL,
    seq       bigint NOT NULL,
    seen_at   timestamptz NOT NULL,
    baseline_at timestamptz NOT NULL,
    PRIMARY KEY (org_id, host_id, category)
);

-- What openlog knows of a host's files. The comparison is made here and not on the host, so deleting the sensor's own state
-- hides nothing.
CREATE TABLE IF NOT EXISTS security_files (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id     text NOT NULL,
    category    text NOT NULL,
    path        text NOT NULL CHECK (octet_length(path) BETWEEN 1 AND 1024),
    data        jsonb NOT NULL,
    changed_at  timestamptz NOT NULL,
    PRIMARY KEY (org_id, host_id, category, path)
);

-- Outbound connections seen, per host. destination is an address, a network or 'internal'.
CREATE TABLE IF NOT EXISTS security_outbound_seen (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id      text NOT NULL,
    program      text NOT NULL CHECK (octet_length(program) BETWEEN 1 AND 512),
    destination  text NOT NULL CHECK (length(destination) BETWEEN 1 AND 64),
    port         integer NOT NULL CHECK (port BETWEEN 0 AND 65535),
    -- shell, interpreter or download: such a program is never proposed for the allowlist.
    tool         text NOT NULL DEFAULT '' CHECK (tool IN ('', 'shell', 'interpreter', 'download')),
    first_seen   timestamptz NOT NULL,
    last_seen    timestamptz NOT NULL,
    PRIMARY KEY (org_id, host_id, program, destination, port)
);
CREATE INDEX IF NOT EXISTS security_outbound_seen_prune_idx ON security_outbound_seen (last_seen);

-- What an administrator decided. Nothing gets in here by itself.
CREATE TABLE IF NOT EXISTS security_outbound_rules (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- '' = every host.
    host_id      text NOT NULL DEFAULT '',
    program      text NOT NULL CHECK (octet_length(program) BETWEEN 1 AND 512),
    -- An address, a network in CIDR form, 'internal' or 'any'.
    destination  text NOT NULL CHECK (length(destination) BETWEEN 1 AND 64),
    -- 0 = every port.
    port         integer NOT NULL CHECK (port BETWEEN 0 AND 65535),
    -- reject: not allowed, and no longer proposed.
    decision     text NOT NULL CHECK (decision IN ('allow', 'reject')),
    note         text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS security_outbound_rules_key ON security_outbound_rules (org_id, host_id, program, destination, port);

-- Whether a connection outside the allowlist is a finding. Off until an administrator has looked at the proposals.
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS outbound_alerts boolean NOT NULL DEFAULT false;
