-- openlog:phase expand
-- 0152_device_elevation: for a few minutes a device session may do what otherwise needs a browser (docs/contracts/api.md "Step-up on a
-- device", postgres.md, D-181).
--
-- One row per session: proving oneself for another organization ends the first elevation. The session itself is checked on every request, so
-- signing out and revoking the device end it too.
--
-- Mixed versions (releases-updates.md §6): an older api pod does not know the table and refuses these operations to every device.

CREATE TABLE IF NOT EXISTS device_elevations (
    session_id  uuid PRIMARY KEY REFERENCES sessions (id) ON DELETE CASCADE,
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- SHA-256 over the password hash and the second factor that were checked: a change of either ends the elevation.
    credential  bytea NOT NULL CHECK (length(credential) = 32),
    created_at  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS device_elevations_prune_idx ON device_elevations (expires_at);
