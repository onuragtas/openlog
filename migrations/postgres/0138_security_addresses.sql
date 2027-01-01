-- openlog:phase expand
-- 0138_security_addresses: what is known about public addresses in findings (docs/contracts/security.md §13, D-174).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older binary neither fills nor reads them.

-- Public lists of bad addresses, for the whole installation: each one downloads them itself.
CREATE TABLE IF NOT EXISTS security_address_lists (
    list          text PRIMARY KEY CHECK (length(list) BETWEEN 1 AND 40),
    entries       integer NOT NULL DEFAULT 0,
    -- The download that is in use; a failed one leaves it in place.
    synced_at     timestamptz,
    attempted_at  timestamptz,
    -- Whoever moves it forward downloads the list.
    next_at       timestamptz NOT NULL DEFAULT 'epoch',
    error         text NOT NULL DEFAULT '' CHECK (length(error) <= 500)
);

CREATE TABLE IF NOT EXISTS security_address_list_entries (
    list     text NOT NULL REFERENCES security_address_lists (list) ON DELETE CASCADE,
    network  cidr NOT NULL,
    PRIMARY KEY (list, network)
);

-- Reverse DNS and the network of an address: the same answer for every organization, so it is asked for once.
CREATE TABLE IF NOT EXISTS security_address_info (
    address       inet PRIMARY KEY,
    hostname      text NOT NULL DEFAULT '' CHECK (length(hostname) <= 253),
    asn           bigint NOT NULL DEFAULT 0,
    network       text NOT NULL DEFAULT '' CHECK (length(network) <= 60),
    network_name  text NOT NULL DEFAULT '' CHECK (length(network_name) <= 200),
    country       text NOT NULL DEFAULT '' CHECK (length(country) <= 2),
    looked_up_at  timestamptz NOT NULL,
    failed        boolean NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS security_address_info_prune_idx ON security_address_info (looked_up_at);

CREATE TABLE IF NOT EXISTS security_address_settings (
    org_id                 uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    lookups                boolean NOT NULL DEFAULT true,
    -- Encrypted with OPENLOG_SECRETS_KEY.
    abuseipdb_key          text NOT NULL DEFAULT '',
    abuseipdb_key_set_at   timestamptz,
    abuseipdb_key_email    text NOT NULL DEFAULT '',
    -- Requests of the UTC day quota_day.
    quota_day              date,
    quota_used             integer NOT NULL DEFAULT 0,
    paused_until           timestamptz,
    last_error             text NOT NULL DEFAULT '' CHECK (length(last_error) <= 500),
    updated_by             uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at             timestamptz NOT NULL DEFAULT now()
);

-- What AbuseIPDB answered, for the organization whose key asked.
CREATE TABLE IF NOT EXISTS security_address_reports (
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    address        inet NOT NULL,
    score          integer NOT NULL DEFAULT 0,
    reports        integer NOT NULL DEFAULT 0,
    last_reported  timestamptz,
    usage_type     text NOT NULL DEFAULT '' CHECK (length(usage_type) <= 200),
    looked_up_at   timestamptz NOT NULL,
    failed         boolean NOT NULL DEFAULT false,
    PRIMARY KEY (org_id, address)
);
CREATE INDEX IF NOT EXISTS security_address_reports_prune_idx ON security_address_reports (looked_up_at);
