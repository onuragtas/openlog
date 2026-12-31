-- openlog:phase expand
-- 0111_host_identity: a signing key per host, and what was refused because of it (docs/contracts/host-identity.md).
--
-- A license key says which organization a request belongs to and nothing about the machine it came from. These tables
-- bind (organization, host.id) to one Ed25519 public key. Only public keys are stored: a copy of this database cannot
-- sign anything.
--
-- Mixed versions: older binaries ignore all of this and keep accepting unsigned data. The default mode is 'observe',
-- which changes nothing that is accepted.

ALTER TABLE organizations
    ADD COLUMN IF NOT EXISTS host_identity_mode text NOT NULL DEFAULT 'observe'
        CHECK (host_identity_mode IN ('off', 'observe', 'enforce'));

-- The key a host id is bound to. The primary key is what decides a race between two first enrolments.
CREATE TABLE IF NOT EXISTS host_identities (
    org_id           uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id          text NOT NULL CHECK (octet_length(host_id) BETWEEN 1 AND 256),
    public_key       bytea NOT NULL CHECK (octet_length(public_key) = 32),
    -- revoked: the host id stays bound, so nobody can enrol it again, but its key is no longer accepted.
    status           text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    enrolled_at      timestamptz NOT NULL DEFAULT now(),
    -- Address ingest saw the enrolment from: the proxy's, when one terminates the connection.
    enrolled_from    text NOT NULL DEFAULT '',
    -- Written at most once a minute per host and ingest replica.
    last_verified_at timestamptz,
    -- NULL = bound by first use, not by a person.
    approved_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    approved_at      timestamptz,
    revoked_at       timestamptz,
    PRIMARY KEY (org_id, host_id)
);

-- Other keys that signed for a bound host id: replacements waiting for an administrator, and decided ones.
CREATE TABLE IF NOT EXISTS host_identity_candidates (
    org_id        uuid NOT NULL,
    host_id       text NOT NULL,
    public_key    bytea NOT NULL CHECK (octet_length(public_key) = 32),
    -- replaced: was the bound key until another one was approved.
    status        text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'rejected', 'replaced')),
    first_seen_at timestamptz NOT NULL,
    last_seen_at  timestamptz NOT NULL,
    requests      bigint NOT NULL DEFAULT 0,
    last_addr     text NOT NULL DEFAULT '',
    decided_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    decided_at    timestamptz,
    PRIMARY KEY (org_id, host_id, public_key),
    FOREIGN KEY (org_id, host_id) REFERENCES host_identities (org_id, host_id) ON DELETE CASCADE
);

-- Requests that failed a check, per bound host and reason. In 'observe' they were accepted, in 'enforce' refused.
-- reason has no CHECK: a newer ingest may count one this version does not know.
CREATE TABLE IF NOT EXISTS host_identity_failures (
    org_id    uuid NOT NULL,
    host_id   text NOT NULL,
    reason    text NOT NULL,
    requests  bigint NOT NULL DEFAULT 0,
    first_at  timestamptz NOT NULL,
    last_at   timestamptz NOT NULL,
    last_addr text NOT NULL DEFAULT '',
    PRIMARY KEY (org_id, host_id, reason),
    FOREIGN KEY (org_id, host_id) REFERENCES host_identities (org_id, host_id) ON DELETE CASCADE
);
