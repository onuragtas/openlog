-- openlog:phase expand
-- 0150_network_machines: machines on an organization's networks that no agent runs on (docs/contracts/discovery.md, D-179).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older alert pod does not fill them, an older api pod does not show them.

-- One row per organization: its setting, and when its networks are looked at next.
CREATE TABLE IF NOT EXISTS network_discovery (
    org_id       uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    -- Report a machine that turns up after the learning period as a finding.
    alert_new    boolean NOT NULL DEFAULT false,
    next_run_at  timestamptz NOT NULL DEFAULT now(),
    last_run_at  timestamptz,
    last_error   text NOT NULL DEFAULT '' CHECK (length(last_error) <= 2000),
    updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- Since when somebody has been looking: a host's id, or network:<cidr> for the scanner. What an observer sees in its first days is not new.
CREATE TABLE IF NOT EXISTS network_observers (
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    observer  text NOT NULL CHECK (length(observer) BETWEEN 1 AND 512),
    first_at  timestamptz NOT NULL,
    last_at   timestamptz NOT NULL,
    PRIMARY KEY (org_id, observer)
);

CREATE TABLE IF NOT EXISTS network_machines (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- What the machine is recognized by: its hardware address, or without one its address.
    mac             text NOT NULL DEFAULT '' CHECK (length(mac) <= 17),
    address         inet NOT NULL,
    addresses       jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- The address and the observer it was first seen with. They never change, so that a finding about it stays the same one.
    first_address   inet NOT NULL,
    first_observer  text NOT NULL DEFAULT '',
    name            text NOT NULL DEFAULT '' CHECK (length(name) <= 300),
    gateway         boolean NOT NULL DEFAULT false,
    ports           jsonb NOT NULL DEFAULT '[]'::jsonb,
    seen_by         jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- What the scanner read from it: ssh_banner, tls_names, http_title.
    evidence        jsonb NOT NULL DEFAULT '{}'::jsonb,
    probed_at       timestamptz,
    first_seen_at   timestamptz NOT NULL,
    last_seen_at    timestamptz NOT NULL,
    -- It turned up when its observer had been looking for long enough, and somebody wanted to know.
    announce        boolean NOT NULL DEFAULT false,
    -- What a person decided; '' = nothing yet.
    decision        text NOT NULL DEFAULT '' CHECK (decision IN ('', 'install', 'cannot_install', 'not_ours', 'ignored')),
    reason          text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    ignored_until   timestamptz,
    decided_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    decided_email   text NOT NULL DEFAULT '',
    decided_at      timestamptz,
    -- The host whose agent reports this machine now; '' = none.
    host_id         text NOT NULL DEFAULT '',
    closed_at       timestamptz,
    CHECK ((decision = 'ignored') = (ignored_until IS NOT NULL)),
    CHECK ((host_id = '') = (closed_at IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS network_machines_mac ON network_machines (org_id, mac) WHERE mac <> '';
CREATE INDEX IF NOT EXISTS network_machines_list_idx ON network_machines (org_id, last_seen_at DESC);
