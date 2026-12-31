-- openlog:phase expand
-- 0114_security_scanner: what openlog-scanner may look at, when, and what it did (docs/contracts/scanner.md, D-162).
--
-- Mixed versions (releases-updates.md §6): only new tables and one more key role. An older api pod does not know the 'scanner' role and
-- treats such a key as a viewer, so create the scanner's key after the update has finished, and revoke it before going back.

ALTER TABLE api_keys DROP CONSTRAINT IF EXISTS api_keys_role_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_role_check
    CHECK (role IN ('viewer', 'member', 'admin', 'findings_writer', 'scanner'));

CREATE TABLE IF NOT EXISTS security_scan_settings (
    org_id            uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    enabled           boolean NOT NULL DEFAULT false,
    -- Which text was agreed to, by whom and when. Scanning cannot be on without it.
    consent_version   integer NOT NULL DEFAULT 0,
    consent_by        uuid REFERENCES users (id) ON DELETE SET NULL,
    consent_email     text NOT NULL DEFAULT '',
    consent_at        timestamptz,
    -- Minutes of the day in timezone; an end at or before the start is on the next day. Days are those the window starts on, 0 = Sunday.
    window_start      integer NOT NULL DEFAULT 60 CHECK (window_start BETWEEN 0 AND 1439),
    window_end        integer NOT NULL DEFAULT 360 CHECK (window_end BETWEEN 0 AND 1439),
    window_days       integer[] NOT NULL DEFAULT '{0,1,2,3,4,5,6}' CHECK (cardinality(window_days) BETWEEN 1 AND 7),
    timezone          text NOT NULL DEFAULT 'UTC',
    max_minutes       integer NOT NULL DEFAULT 120 CHECK (max_minutes BETWEEN 5 AND 720),
    min_qod           integer NOT NULL DEFAULT 70 CHECK (min_qod BETWEEN 0 AND 100),
    -- The addresses hosts see the scanner come from. Entered by an admin, never reported by the scanner: they decide what is not reported.
    source_addresses  text[] NOT NULL DEFAULT '{}' CHECK (cardinality(source_addresses) <= 4),
    updated_by        uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT enabled OR (consent_version > 0 AND consent_at IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS security_scan_targets (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('host', 'domain', 'image', 'github')),
    -- host.id, domain name, image reference, or owner[/repository].
    ref             text NOT NULL CHECK (length(ref) BETWEEN 1 AND 400),
    name            text NOT NULL DEFAULT '' CHECK (length(name) <= 300),
    -- kind host only: one of the addresses the host reports.
    address         text NOT NULL DEFAULT '' CHECK ((kind = 'host') = (address <> '')),
    options         jsonb NOT NULL DEFAULT '{}'::jsonb,
    enabled         boolean NOT NULL DEFAULT true,
    interval_days   integer NOT NULL DEFAULT 7 CHECK (interval_days BETWEEN 1 AND 90),
    -- kind domain only: proof of control, checked again before every scan.
    verify_token    text NOT NULL DEFAULT '',
    verify_method   text NOT NULL DEFAULT '' CHECK (verify_method IN ('', 'dns', 'http')),
    verified_at     timestamptz,
    verify_error    text NOT NULL DEFAULT '' CHECK (length(verify_error) <= 500),
    created_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS security_scan_targets_ref ON security_scan_targets (org_id, kind, ref);

-- Which scans a target gets and when each is due.
CREATE TABLE IF NOT EXISTS security_scan_checks (
    target_id    uuid NOT NULL REFERENCES security_scan_targets (id) ON DELETE CASCADE,
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    scan         text NOT NULL CHECK (scan IN ('openvas', 'nuclei', 'domain', 'trivy', 'github')),
    next_run_at  timestamptz NOT NULL,
    -- Asked for by a person: runs outside the time window too.
    requested    boolean NOT NULL DEFAULT false,
    PRIMARY KEY (target_id, scan)
);
CREATE INDEX IF NOT EXISTS security_scan_checks_due_idx ON security_scan_checks (org_id, next_run_at);

-- One scan handed to a scanner. Its id is the run key of security_runs.
CREATE TABLE IF NOT EXISTS security_scan_jobs (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id            uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    target_id         uuid REFERENCES security_scan_targets (id) ON DELETE SET NULL,
    kind              text NOT NULL,
    ref               text NOT NULL,
    name              text NOT NULL DEFAULT '',
    scan              text NOT NULL,
    scope             text NOT NULL CHECK (length(scope) BETWEEN 1 AND 512),
    status            text NOT NULL CHECK (status IN ('running', 'complete', 'partial', 'failed')),
    -- What was checked and handed over. source_addresses is a copy: a later change of the settings must not excuse older events.
    addresses         text[] NOT NULL DEFAULT '{}',
    source_addresses  text[] NOT NULL DEFAULT '{}',
    instance          text NOT NULL DEFAULT '',
    api_key_id        uuid REFERENCES api_keys (id) ON DELETE SET NULL,
    started_at        timestamptz NOT NULL,
    deadline_at       timestamptz NOT NULL,
    lease_until       timestamptz NOT NULL,
    finished_at       timestamptz,
    phase             text NOT NULL DEFAULT '' CHECK (length(phase) <= 200),
    progress          integer NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    cancel_reason     text NOT NULL DEFAULT '' CHECK (length(cancel_reason) <= 200),
    error             text NOT NULL DEFAULT '' CHECK (length(error) <= 2000),
    findings          integer NOT NULL DEFAULT 0,
    suppressed        integer NOT NULL DEFAULT 0,
    CHECK ((status = 'running') = (finished_at IS NULL))
);
-- One target at a time, whoever asks.
CREATE UNIQUE INDEX IF NOT EXISTS security_scan_jobs_running ON security_scan_jobs (org_id) WHERE status = 'running';
CREATE INDEX IF NOT EXISTS security_scan_jobs_list_idx ON security_scan_jobs (org_id, started_at DESC);
CREATE INDEX IF NOT EXISTS security_scan_jobs_host_idx ON security_scan_jobs (org_id, ref, started_at DESC) WHERE kind = 'host';

-- Log events that would have been reported and were caused by a scan.
CREATE TABLE IF NOT EXISTS security_scan_suppressed (
    job_id       uuid NOT NULL REFERENCES security_scan_jobs (id) ON DELETE CASCADE,
    event_key    bytea NOT NULL CHECK (length(event_key) = 16),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    rule_id      text NOT NULL,
    host_id      text NOT NULL,
    source       text NOT NULL,
    occurred_at  timestamptz NOT NULL,
    text         text NOT NULL,
    PRIMARY KEY (job_id, event_key)
);

-- The scanners that asked for work.
CREATE TABLE IF NOT EXISTS security_scanners (
    org_id        uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    instance      text NOT NULL CHECK (length(instance) BETWEEN 1 AND 100),
    version       text NOT NULL DEFAULT '',
    engines       jsonb NOT NULL DEFAULT '[]'::jsonb,
    state         text NOT NULL DEFAULT '' CHECK (length(state) <= 500),
    last_seen_at  timestamptz NOT NULL,
    PRIMARY KEY (org_id, instance)
);
