-- openlog:phase expand
-- 0148_security_blocks: blocking an address at the organization's firewall, approved by a person and for a limited time (docs/contracts/blocking.md, D-178).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older api pod neither hands out a block list nor talks to a firewall; the next pod
-- of this version continues where the rows say it was.

-- What blocks: a list the firewall fetches, or an address list at a firewall or provider that openlog changes.
CREATE TABLE IF NOT EXISTS security_firewalls (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    kind             text NOT NULL CHECK (kind IN ('feed', 'pfsense', 'cloudflare')),
    name             text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    enabled          boolean NOT NULL DEFAULT true,
    -- Not secret: url, alias and ca_pem of pfSense; account_id and list of Cloudflare; fetch_minutes of a list.
    config           jsonb NOT NULL DEFAULT '{}'::jsonb,
    -- The API key, encrypted with OPENLOG_SECRETS_KEY for this row and address only; '' = none.
    secret           text NOT NULL DEFAULT '',
    secret_set_at    timestamptz,
    secret_email     text NOT NULL DEFAULT '',
    -- SHA-256 of the token in the address of a list; NULL = revoked.
    token_hash       bytea CHECK (length(token_hash) = 32),
    token_set_at     timestamptz,
    last_fetch_at    timestamptz,
    last_fetch_addr  text NOT NULL DEFAULT '',
    last_ok_at       timestamptz,
    last_error       text NOT NULL DEFAULT '' CHECK (length(last_error) <= 1000),
    failing_since    timestamptz,
    attempts         integer NOT NULL DEFAULT 0,
    -- When a pod has to look at it again; NULL = nothing to do.
    next_sync_at     timestamptz,
    owner            text NOT NULL DEFAULT '',
    lease_until      timestamptz NOT NULL DEFAULT 'epoch',
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    updated_by       uuid REFERENCES users (id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS security_firewalls_org_idx ON security_firewalls (org_id, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS security_firewalls_token ON security_firewalls (token_hash) WHERE token_hash IS NOT NULL;
CREATE INDEX IF NOT EXISTS security_firewalls_due_idx ON security_firewalls (next_sync_at) WHERE next_sync_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS security_block_settings (
    org_id      uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    -- Addresses and ranges that are never blocked, one per element.
    protected   text[] NOT NULL DEFAULT '{}',
    updated_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS security_blocks (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    address         text NOT NULL CHECK (length(address) BETWEEN 2 AND 45),
    reason          text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
    finding_id      uuid REFERENCES security_findings (id) ON DELETE SET NULL,
    finding_title   text NOT NULL DEFAULT '',
    created_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    created_email   text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL,
    expires_at      timestamptz NOT NULL,
    ended_at        timestamptz,
    end_reason      text NOT NULL DEFAULT '' CHECK (end_reason IN ('', 'expired', 'unblocked', 'renewed', 'protected')),
    ended_email     text NOT NULL DEFAULT '',
    -- There is no permanent block, whoever writes the row.
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '7 days'),
    CHECK ((ended_at IS NULL) = (end_reason = ''))
);
CREATE UNIQUE INDEX IF NOT EXISTS security_blocks_active ON security_blocks (org_id, address) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS security_blocks_list_idx ON security_blocks (org_id, created_at DESC);
CREATE INDEX IF NOT EXISTS security_blocks_expiry_idx ON security_blocks (expires_at) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS security_blocks_finding_idx ON security_blocks (finding_id) WHERE finding_id IS NOT NULL;

-- One block at one firewall. Name and kind are copies, and there is no foreign key to the firewall: the history outlives it.
CREATE TABLE IF NOT EXISTS security_block_targets (
    block_id     uuid NOT NULL REFERENCES security_blocks (id) ON DELETE CASCADE,
    firewall_id  uuid NOT NULL,
    name         text NOT NULL,
    kind         text NOT NULL,
    -- pending: not there yet. applied: there. foreign: somebody else had put it there; openlog leaves it. gone: somebody took it out at the
    -- firewall; openlog does not put it back. removing: has to go. removed: gone again. abandoned: the firewall was deleted here first.
    state        text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'applied', 'foreign', 'gone', 'removing', 'removed', 'abandoned')),
    changed_at   timestamptz NOT NULL,
    -- When people were told that this step does not work, so that they are told once.
    failure_notified_at timestamptz,
    PRIMARY KEY (block_id, firewall_id)
);
CREATE INDEX IF NOT EXISTS security_block_targets_open_idx ON security_block_targets (firewall_id, state) WHERE state NOT IN ('removed', 'abandoned');
