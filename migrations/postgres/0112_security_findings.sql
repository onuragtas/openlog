-- openlog:phase expand
-- 0112_security_findings: security findings, their exceptions and history, runs of external scanners, detection rules and the
-- state of the engine that evaluates them (docs/contracts/security.md, D-161).
--
-- Mixed versions (releases-updates.md §6): only new tables, so an older binary neither reads nor writes any of this.

CREATE TABLE IF NOT EXISTS security_findings (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id            uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- SHA-256 of source, rule, subject and item (security.Fingerprint). It is what makes two observations the same finding, so
    -- it never contains a value that changes while the problem stays the same.
    fingerprint       bytea NOT NULL CHECK (length(fingerprint) = 32),
    -- 'rules' (the log rules engine), 'openlog' (the pipeline's own findings, e.g. a failed scan) or the name of a scanner.
    source            text NOT NULL CHECK (length(source) BETWEEN 1 AND 64),
    rule_id           text NOT NULL CHECK (length(rule_id) BETWEEN 1 AND 200),
    -- event: it happened, and only a person closes it. state: it is so until a complete run no longer sees it.
    kind              text NOT NULL CHECK (kind IN ('event', 'state')),
    severity          text NOT NULL CHECK (severity IN ('critical', 'high', 'medium', 'low', 'info')),
    title             text NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
    description       text NOT NULL DEFAULT '' CHECK (length(description) <= 8000),
    remediation       text NOT NULL DEFAULT '' CHECK (length(remediation) <= 8000),
    refs              text[] NOT NULL DEFAULT '{}',
    subject_type      text NOT NULL CHECK (length(subject_type) BETWEEN 1 AND 40),
    subject_id        text NOT NULL CHECK (length(subject_id) BETWEEN 1 AND 512),
    subject_name      text NOT NULL DEFAULT '',
    item              text NOT NULL DEFAULT '' CHECK (length(item) <= 1024),
    -- The scope a complete run must cover to resolve the finding; '' for events.
    scope             text NOT NULL DEFAULT '',
    status            text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acknowledged', 'accepted', 'resolved')),
    assignee_user_id  uuid REFERENCES users (id) ON DELETE SET NULL,
    -- Bounded and masked samples: [{"at": "...", "text": "...", "attributes": {...}}].
    evidence          jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- Whether the host proved its identity when it reported this (phase 3); NULL = not checked.
    host_verified     boolean,
    first_seen_at     timestamptz NOT NULL,
    last_seen_at      timestamptz NOT NULL,
    occurrences       bigint NOT NULL DEFAULT 1,
    -- When it last became open; the fix target counts from here.
    opened_at         timestamptz NOT NULL,
    reopen_count      integer NOT NULL DEFAULT 0,
    last_run_id       uuid,
    acknowledged_at   timestamptz,
    acknowledged_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    -- Set with status 'accepted'. Past it the finding is open again even before the engine has written that down.
    accepted_until    timestamptz,
    resolved_at       timestamptz,
    resolved_by       uuid REFERENCES users (id) ON DELETE SET NULL,
    resolve_reason    text NOT NULL DEFAULT '' CHECK (resolve_reason IN ('', 'manual', 'fixed')),
    -- What the resolution is based on: an observation older than this does not reopen the finding.
    resolved_as_of    timestamptz,
    -- Set when it opened or reopened without being notified at once; the next daily digest after that clears it.
    digest_pending_since  timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'accepted') = (accepted_until IS NOT NULL)),
    CHECK ((status = 'resolved') = (resolved_at IS NOT NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS security_findings_identity ON security_findings (org_id, fingerprint);
CREATE INDEX IF NOT EXISTS security_findings_list_idx ON security_findings (org_id, status, last_seen_at DESC);
CREATE INDEX IF NOT EXISTS security_findings_scope_idx ON security_findings (org_id, source, scope) WHERE kind = 'state' AND status <> 'resolved';
CREATE INDEX IF NOT EXISTS security_findings_subject_idx ON security_findings (org_id, subject_type, subject_id);
CREATE INDEX IF NOT EXISTS security_findings_digest_idx ON security_findings (org_id, digest_pending_since) WHERE digest_pending_since IS NOT NULL;
CREATE INDEX IF NOT EXISTS security_findings_accepted_idx ON security_findings (accepted_until) WHERE status = 'accepted';

-- Events already counted, so that reading the same log again (an overlap, a restart, a late batch) changes nothing.
CREATE TABLE IF NOT EXISTS security_finding_events (
    finding_id   uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    event_key    bytea NOT NULL CHECK (length(event_key) = 16),
    occurred_at  timestamptz NOT NULL,
    PRIMARY KEY (finding_id, event_key)
);
CREATE INDEX IF NOT EXISTS security_finding_events_prune_idx ON security_finding_events (occurred_at);

CREATE TABLE IF NOT EXISTS security_finding_history (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    finding_id          uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    org_id              uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    at                  timestamptz NOT NULL DEFAULT now(),
    kind                text NOT NULL,
    actor_user_id       uuid REFERENCES users (id) ON DELETE SET NULL,
    actor_email         text NOT NULL DEFAULT '',
    actor_api_key_name  text NOT NULL DEFAULT '',
    note                text NOT NULL DEFAULT '' CHECK (length(note) <= 4000),
    details             jsonb NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX IF NOT EXISTS security_finding_history_idx ON security_finding_history (finding_id, id);
CREATE INDEX IF NOT EXISTS security_finding_history_notified_idx ON security_finding_history (org_id, at) WHERE kind = 'notified';

-- An accepted risk. There is no permanent one: the expiry is mandatory and at most 90 days away.
CREATE TABLE IF NOT EXISTS security_exceptions (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    finding_id     uuid NOT NULL REFERENCES security_findings (id) ON DELETE CASCADE,
    reason         text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 2000),
    owner_user_id  uuid REFERENCES users (id) ON DELETE SET NULL,
    owner_email    text NOT NULL CHECK (owner_email <> ''),
    created_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    expires_at     timestamptz NOT NULL,
    ended_at       timestamptz,
    end_reason     text NOT NULL DEFAULT '' CHECK (end_reason IN ('', 'expired', 'revoked', 'replaced')),
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '90 days')
);
CREATE UNIQUE INDEX IF NOT EXISTS security_exceptions_active ON security_exceptions (finding_id) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS security_exceptions_org_idx ON security_exceptions (org_id, expires_at);

CREATE TABLE IF NOT EXISTS security_settings (
    org_id             uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    fix_days_critical  integer NOT NULL DEFAULT 1 CHECK (fix_days_critical BETWEEN 1 AND 365),
    fix_days_high      integer NOT NULL DEFAULT 7 CHECK (fix_days_high BETWEEN 1 AND 365),
    fix_days_medium    integer NOT NULL DEFAULT 30 CHECK (fix_days_medium BETWEEN 1 AND 365),
    fix_days_low       integer NOT NULL DEFAULT 90 CHECK (fix_days_low BETWEEN 1 AND 365),
    -- Channels used when no alert routing rule matches, like the channels of an alert rule.
    channel_ids        uuid[] NOT NULL DEFAULT '{}',
    digest_enabled     boolean NOT NULL DEFAULT true,
    digest_hour        integer NOT NULL DEFAULT 8 CHECK (digest_hour BETWEEN 0 AND 23),
    digest_timezone    text NOT NULL DEFAULT 'UTC',
    updated_by         uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at         timestamptz NOT NULL DEFAULT now()
);

-- One execution of an external scanner. run_key is the scanner's own id, so sending a request again changes nothing.
CREATE TABLE IF NOT EXISTS security_runs (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    scanner      text NOT NULL CHECK (length(scanner) BETWEEN 1 AND 64),
    run_key      text NOT NULL CHECK (length(run_key) BETWEEN 1 AND 200),
    scopes       text[] NOT NULL CHECK (cardinality(scopes) BETWEEN 1 AND 100),
    status       text NOT NULL CHECK (status IN ('receiving', 'complete', 'partial', 'failed')),
    started_at   timestamptz NOT NULL,
    finished_at  timestamptz,
    error        text NOT NULL DEFAULT '' CHECK (length(error) <= 2000),
    findings     integer NOT NULL DEFAULT 0,
    opened       integer NOT NULL DEFAULT 0,
    resolved     integer NOT NULL DEFAULT 0,
    api_key_id   uuid REFERENCES api_keys (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS security_runs_key ON security_runs (org_id, scanner, run_key);
CREATE INDEX IF NOT EXISTS security_runs_receiving_idx ON security_runs (updated_at) WHERE status = 'receiving';
CREATE INDEX IF NOT EXISTS security_runs_prune_idx ON security_runs (created_at);

-- The latest run per scanner and scope: what serializes runs of the same scope, and what a scan that stopped coming is seen from.
CREATE TABLE IF NOT EXISTS security_scan_scopes (
    org_id                    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    scanner                   text NOT NULL,
    scope                     text NOT NULL CHECK (length(scope) BETWEEN 1 AND 512),
    last_run_id               uuid,
    last_status               text NOT NULL DEFAULT '',
    last_started_at           timestamptz,
    last_finished_at          timestamptz,
    last_complete_started_at  timestamptz,
    -- When the next run is due; NULL when the scanner does not say how often it runs.
    next_due_at               timestamptz,
    PRIMARY KEY (org_id, scanner, scope)
);
CREATE INDEX IF NOT EXISTS security_scan_scopes_due_idx ON security_scan_scopes (next_due_at) WHERE next_due_at IS NOT NULL;

-- An organization's own rules (source_yaml set) and its switches for built-in ones (source_yaml '').
CREATE TABLE IF NOT EXISTS security_rules (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id      text NOT NULL CHECK (length(rule_id) BETWEEN 1 AND 100),
    source_yaml  text NOT NULL DEFAULT '' CHECK (length(source_yaml) <= 65536),
    enabled      boolean NOT NULL DEFAULT true,
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, rule_id)
);

-- Who evaluates the rules of an organization and how far they have read. Two streams (builtin, custom), so that a noisy rule of
-- the organization cannot hold back the built-in ones.
CREATE TABLE IF NOT EXISTS security_rule_streams (
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    stream         text NOT NULL CHECK (stream IN ('builtin', 'custom')),
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz NOT NULL DEFAULT 'epoch',
    next_run_at    timestamptz NOT NULL DEFAULT now(),
    -- Every log up to here was evaluated. Later arrivals are found by comparing security_scan_buckets with ClickHouse.
    cursor_at      timestamptz,
    -- The last run stopped at its limit: the next one continues exactly at the cursor instead of reading an overlap.
    behind         boolean NOT NULL DEFAULT false,
    started_at     timestamptz NOT NULL DEFAULT now(),
    last_run_at    timestamptz,
    -- Late records are looked for often in the last hours (recent) and seldom in the last days (full).
    last_recent_sweep_at  timestamptz,
    last_full_sweep_at    timestamptz,
    last_error     text NOT NULL DEFAULT '' CHECK (length(last_error) <= 2000),
    PRIMARY KEY (org_id, stream)
);
CREATE INDEX IF NOT EXISTS security_rule_streams_due_idx ON security_rule_streams (next_run_at);

-- How many log records an hour had when it was last evaluated.
CREATE TABLE IF NOT EXISTS security_scan_buckets (
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    stream    text NOT NULL,
    bucket    timestamptz NOT NULL,
    records   bigint NOT NULL,
    PRIMARY KEY (org_id, stream, bucket)
);

-- When learning started: rule_id '' = when the host's system logs were first seen, host_id '' = when the rule was switched on.
CREATE TABLE IF NOT EXISTS security_learning (
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id   text NOT NULL,
    host_id   text NOT NULL,
    since     timestamptz NOT NULL,
    PRIMARY KEY (org_id, rule_id, host_id)
);

-- What a rule has seen on a host: learned values, and values already reported once.
CREATE TABLE IF NOT EXISTS security_baselines (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id     text NOT NULL,
    host_id     text NOT NULL,
    value       text NOT NULL CHECK (length(value) BETWEEN 1 AND 512),
    first_seen  timestamptz NOT NULL,
    last_seen   timestamptz NOT NULL,
    reported    boolean NOT NULL DEFAULT false,
    PRIMARY KEY (org_id, rule_id, host_id, value)
);
