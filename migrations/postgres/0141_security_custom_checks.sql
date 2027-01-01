-- openlog:phase expand
-- 0141_security_custom_checks: checks an organization defines itself (docs/contracts/custom-checks.md, D-175): a query that a host runs on
-- its own database, and a watch over the audit log of a database.
--
-- Mixed versions (releases-updates.md §6): only new tables; an older binary reads and writes none of them. The position of the watches in
-- the log is a table of its own and not a third stream of security_rule_streams, because an older openlog-alert would claim that row and
-- evaluate log rules under its name.

CREATE TABLE IF NOT EXISTS security_checks (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- Also the rule id of its findings, so it never changes. 'host.…' = defined in a file on that host.
    id          text NOT NULL CHECK (id ~ '^[a-z0-9][a-z0-9._-]{0,99}$'),
    type        text NOT NULL CHECK (type IN ('query', 'database_watch')),
    origin      text NOT NULL DEFAULT 'console' CHECK (origin IN ('console', 'host')),
    host_id     text NOT NULL CHECK (octet_length(host_id) BETWEEN 1 AND 256),
    enabled     boolean NOT NULL DEFAULT true,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    definition  jsonb NOT NULL,
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    -- Created or last switched on. A watch judges no older log line.
    active_since timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, id)
);
CREATE INDEX IF NOT EXISTS security_checks_host_idx ON security_checks (org_id, host_id);

-- Every version a check had, so that an edit can be undone and a query that once ran can be found again.
CREATE TABLE IF NOT EXISTS security_check_versions (
    org_id      uuid NOT NULL,
    check_id    text NOT NULL,
    version     integer NOT NULL,
    definition  jsonb NOT NULL,
    -- A version somebody restored says which one it was.
    restored_from integer,
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, check_id, version),
    FOREIGN KEY (org_id, check_id) REFERENCES security_checks (org_id, id) ON DELETE CASCADE
);

-- The newest result.
CREATE TABLE IF NOT EXISTS security_check_state (
    org_id       uuid NOT NULL,
    check_id     text NOT NULL,
    status       text NOT NULL CHECK (status IN ('ok', 'violated', 'error')),
    error        text NOT NULL DEFAULT '' CHECK (length(error) <= 100),
    -- How many runs in a row have failed.
    failures     integer NOT NULL DEFAULT 0,
    started_at   timestamptz NOT NULL,
    received_at  timestamptz NOT NULL,
    last_success_at timestamptz,
    result       jsonb NOT NULL DEFAULT '{}'::jsonb,
    -- A watch: when the last line of the database's log arrived, and the last one that could not be read.
    last_line_at    timestamptz,
    unreadable_at   timestamptz,
    PRIMARY KEY (org_id, check_id),
    FOREIGN KEY (org_id, check_id) REFERENCES security_checks (org_id, id) ON DELETE CASCADE
);

-- History: equal results in a row are one line.
CREATE TABLE IF NOT EXISTS security_check_runs (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id      uuid NOT NULL,
    check_id    text NOT NULL,
    version     integer NOT NULL,
    status      text NOT NULL,
    error       text NOT NULL DEFAULT '',
    row_count   integer NOT NULL DEFAULT 0,
    value       double precision,
    runs        integer NOT NULL DEFAULT 1,
    first_at    timestamptz NOT NULL,
    last_at     timestamptz NOT NULL,
    duration_ms bigint NOT NULL DEFAULT 0,
    FOREIGN KEY (org_id, check_id) REFERENCES security_checks (org_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS security_check_runs_idx ON security_check_runs (org_id, check_id, id DESC);
CREATE INDEX IF NOT EXISTS security_check_runs_prune_idx ON security_check_runs (last_at);

-- "Test now": a query that runs once and opens no finding.
CREATE TABLE IF NOT EXISTS security_check_tests (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id     text NOT NULL,
    query       jsonb NOT NULL,
    status      text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done')),
    result      jsonb,
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS security_check_tests_host_idx ON security_check_tests (org_id, host_id) WHERE status = 'queued';

-- What the hosts offer: the databases in their own configuration.
CREATE TABLE IF NOT EXISTS security_check_hosts (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id     text NOT NULL CHECK (octet_length(host_id) BETWEEN 1 AND 256),
    host_name   text NOT NULL DEFAULT '' CHECK (length(host_name) <= 300),
    agent_version text NOT NULL DEFAULT '' CHECK (length(agent_version) <= 128),
    databases   jsonb NOT NULL DEFAULT '[]'::jsonb,
    last_seen_at timestamptz NOT NULL,
    PRIMARY KEY (org_id, host_id)
);

-- Who reads the database logs of an organization and how far; the columns are those of security_rule_streams.
CREATE TABLE IF NOT EXISTS security_database_streams (
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    stream         text NOT NULL CHECK (stream = 'database'),
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz NOT NULL DEFAULT 'epoch',
    next_run_at    timestamptz NOT NULL DEFAULT now(),
    cursor_at      timestamptz,
    behind         boolean NOT NULL DEFAULT false,
    started_at     timestamptz NOT NULL DEFAULT now(),
    last_run_at    timestamptz,
    last_recent_sweep_at  timestamptz,
    last_full_sweep_at    timestamptz,
    last_error     text NOT NULL DEFAULT '' CHECK (length(last_error) <= 2000),
    PRIMARY KEY (org_id, stream)
);
CREATE INDEX IF NOT EXISTS security_database_streams_due_idx ON security_database_streams (next_run_at);
