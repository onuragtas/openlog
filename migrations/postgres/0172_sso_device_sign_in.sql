-- openlog:phase expand
-- 0172_sso_device_sign_in: single sign-on from the mobile app (docs/contracts/api.md "Single sign-on on a device", postgres.md, D-202).
--
-- One row per sign-in that an app started. The app keeps a secret and sends only its SHA-256; the row goes from a ticket for the browser to
-- a code for the app, and is deleted when the code is exchanged. Nothing in it signs anybody in without the secret.
--
-- Mixed versions (releases-updates.md §6): an older api pod does not know the table or the column and answers 404 to the app.

CREATE TABLE IF NOT EXISTS sso_device_sign_ins (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    purpose         text NOT NULL CHECK (purpose IN ('login', 'test')),
    org_id          uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    connection_id   uuid NOT NULL REFERENCES sso_connections (id) ON DELETE CASCADE,
    config_version  integer NOT NULL,
    actor_user_id   uuid REFERENCES users (id) ON DELETE CASCADE,
    device_name     text NOT NULL CHECK (length(device_name) <= 100),
    -- SHA-256 of the app's secret; empty for a test, which signs nobody in.
    challenge       bytea NOT NULL CHECK (length(challenge) IN (0, 32)),
    ticket_hash     bytea UNIQUE CHECK (ticket_hash IS NULL OR length(ticket_hash) = 32),
    code_hash       bytea UNIQUE CHECK (code_hash IS NULL OR length(code_hash) = 32),
    user_id         uuid REFERENCES users (id) ON DELETE CASCADE,
    result          jsonb,
    id_token_enc    bytea,
    jit             boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL,
    expires_at      timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS sso_device_sign_ins_expires_idx ON sso_device_sign_ins (expires_at);

ALTER TABLE sso_login_states ADD COLUMN IF NOT EXISTS device_sign_in_id uuid REFERENCES sso_device_sign_ins (id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS sso_login_states_device_idx ON sso_login_states (device_sign_in_id) WHERE device_sign_in_id IS NOT NULL;
