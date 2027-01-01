-- openlog:phase expand
-- 0130_security_posture: the last result of each check of how a host is set up (docs/contracts/security-sensor.md §10, D-172). What is wrong is a finding like
-- any other; this says which checks ran, and why one did not.
--
-- Mixed versions: a new table. An older openlog-alert does not know the events and writes nothing.

CREATE TABLE IF NOT EXISTS security_posture (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id     text NOT NULL,
    check_name  text NOT NULL CHECK (length(check_name) BETWEEN 1 AND 40),
    -- When it was stored and when the host made it; an older result never replaces a newer one.
    seen_at     timestamptz NOT NULL,
    reported_at timestamptz NOT NULL,
    -- The last result that says what is wrong completely; NULL = there was none.
    complete_at timestamptz,
    error       text NOT NULL DEFAULT '' CHECK (length(error) <= 1000),
    notes       jsonb NOT NULL DEFAULT '[]'::jsonb,
    PRIMARY KEY (org_id, host_id, check_name)
);
