-- openlog:phase expand
-- 0144_security_dmarc: DMARC aggregate reports of an organization's proven domains (docs/contracts/dmarc.md, D-176).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older openlog-alert reads no mailbox; a newer one continues where the last one stopped.

CREATE TABLE IF NOT EXISTS security_dmarc_settings (
    org_id         uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    -- A source is reported when more e-mails than this failed in 7 days.
    min_messages   integer NOT NULL DEFAULT 10 CHECK (min_messages BETWEEN 1 AND 1000000),
    -- The mailbox the reports are sent to; host '' = none.
    host           text NOT NULL DEFAULT '' CHECK (length(host) <= 253),
    username       text NOT NULL DEFAULT '' CHECK (length(username) <= 320),
    folder         text NOT NULL DEFAULT 'INBOX' CHECK (length(folder) BETWEEN 1 AND 200),
    -- Encrypted with OPENLOG_SECRETS_KEY and bound to the organization, host and user.
    password       text NOT NULL DEFAULT '' CHECK (length(password) <= 2000),
    -- How far the folder was read. UIDs start again when the validity changes.
    uid_validity   bigint NOT NULL DEFAULT 0,
    last_uid       bigint NOT NULL DEFAULT 0,
    last_read_at   timestamptz,
    last_ok_at     timestamptz,
    last_error     text NOT NULL DEFAULT '' CHECK (length(last_error) <= 1000),
    failures       integer NOT NULL DEFAULT 0,
    -- What the last run that read something found: counts, and the domains that are not proven.
    last_result    jsonb NOT NULL DEFAULT '{}'::jsonb,
    -- Which pod works on it.
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz NOT NULL DEFAULT 'epoch',
    next_run_at    timestamptz NOT NULL DEFAULT now(),
    updated_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS security_dmarc_settings_due_idx ON security_dmarc_settings (next_run_at);

-- One row per report. The key is what makes the same report count once, however it arrives.
CREATE TABLE IF NOT EXISTS security_dmarc_reports (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    domain       text NOT NULL CHECK (length(domain) BETWEEN 1 AND 253),
    reporter     text NOT NULL CHECK (length(reporter) BETWEEN 1 AND 200),
    report_id    text NOT NULL CHECK (length(report_id) BETWEEN 1 AND 300),
    begin_at     timestamptz NOT NULL,
    end_at       timestamptz NOT NULL,
    policy       text NOT NULL DEFAULT '' CHECK (policy IN ('', 'none', 'quarantine', 'reject')),
    sub_policy   text NOT NULL DEFAULT '' CHECK (sub_policy IN ('', 'none', 'quarantine', 'reject')),
    percent      integer NOT NULL DEFAULT 100 CHECK (percent BETWEEN 0 AND 100),
    -- How many rows it has in security_dmarc_rows.
    sources      integer NOT NULL DEFAULT 0,
    received_at  timestamptz NOT NULL,
    UNIQUE (org_id, domain, reporter, report_id)
);
CREATE INDEX IF NOT EXISTS security_dmarc_reports_end_idx ON security_dmarc_reports (end_at);

CREATE TABLE IF NOT EXISTS security_dmarc_rows (
    report       uuid NOT NULL REFERENCES security_dmarc_reports (id) ON DELETE CASCADE,
    address      text NOT NULL CHECK (length(address) BETWEEN 1 AND 45),
    -- The check passed for the domain in From.
    spf          boolean NOT NULL,
    dkim         boolean NOT NULL,
    disposition  text NOT NULL DEFAULT '' CHECK (disposition IN ('', 'none', 'quarantine', 'reject')),
    messages     bigint NOT NULL CHECK (messages > 0),
    PRIMARY KEY (report, address, spf, dkim, disposition)
);

-- Sources that may fail: forwarders and mailing lists.
CREATE TABLE IF NOT EXISTS security_dmarc_allowed (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    domain      text NOT NULL CHECK (length(domain) BETWEEN 1 AND 253),
    network     cidr NOT NULL,
    note        text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    created_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, domain, network)
);
