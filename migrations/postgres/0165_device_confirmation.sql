-- openlog:phase expand
-- 0165_device_confirmation: a proof that is good for one request of a device session (docs/contracts/api.md "Step-up on a device",
-- postgres.md, D-198).
--
-- One row per session. The request deletes it, whatever becomes of the request.
--
-- Mixed versions (releases-updates.md §6): an older api pod does not know the table and refuses these operations to every device.

CREATE TABLE IF NOT EXISTS device_confirmations (
    session_id  uuid PRIMARY KEY REFERENCES sessions (id) ON DELETE CASCADE,
    -- NULL: the session acts in no organization, as while the one it belongs to waits for a second factor.
    org_id      uuid REFERENCES organizations (id) ON DELETE CASCADE,
    token_hash  bytea NOT NULL CHECK (length(token_hash) = 32),
    -- Method and path of the one request it is for.
    request     text NOT NULL CHECK (length(request) <= 512),
    -- As in device_elevations.
    credential  bytea NOT NULL CHECK (length(credential) = 32),
    created_at  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS device_confirmations_prune_idx ON device_confirmations (expires_at);
