-- openlog:phase expand
-- 0122_sign_in_protection: limits on password guessing per account and per address, failed sign-ins as security findings, and two-factor
-- sign-in (docs/contracts/api.md "Sign-in protection", postgres.md, D-169).
--
-- Mixed versions (releases-updates.md §6): an older api pod uses none of this. It keeps counting failures in login_failures, and it signs
-- a person with a second factor in with the password alone. Two-factor sign-in can only be set up on a pod that knows it, so that is
-- limited to the minutes of an update, and to going back to an older version, which postgres.md and the guide say.

-- One row per counted subject (key_hash: an account from everywhere, an address, an account from one place), not one per attempt: an attack
-- makes rows only as fast as the limit on its own address lets it.
CREATE TABLE IF NOT EXISTS sign_in_throttle (
    key_hash       bytea PRIMARY KEY CHECK (length(key_hash) = 32),
    level          integer NOT NULL CHECK (level >= 0),
    -- Up to when forgetting (one failure per interval) has been applied to level.
    drained_at     timestamptz NOT NULL,
    blocked_until  timestamptz
);
CREATE INDEX IF NOT EXISTS sign_in_throttle_prune_idx ON sign_in_throttle (drained_at);

-- Where somebody has signed in before: a hash of the address or of the cookie of the browser. Attempts from there are not counted
-- with those from everywhere else, so that guessing from elsewhere cannot keep the owner out.
CREATE TABLE IF NOT EXISTS sign_in_origins (
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    origin_hash  bytea NOT NULL CHECK (length(origin_hash) = 32),
    last_at      timestamptz NOT NULL,
    PRIMARY KEY (user_id, origin_hash)
);

-- Failed sign-ins by account, hour and address, at most 50 addresses an hour ('' = the others). openlog-alert makes findings of them.
CREATE TABLE IF NOT EXISTS sign_in_failures (
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    hour              timestamptz NOT NULL,
    source            text NOT NULL CHECK (length(source) <= 64),
    failures          integer NOT NULL DEFAULT 0,
    -- Right password, wrong second factor.
    code_failures     integer NOT NULL DEFAULT 0,
    last_at           timestamptz NOT NULL,
    -- A sign-in from a place not seen before that followed failures, and how many there were in the hour before it.
    success_at        timestamptz,
    success_failures  integer NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, hour, source)
);
CREATE INDEX IF NOT EXISTS sign_in_failures_recent_idx ON sign_in_failures (last_at);

CREATE TABLE IF NOT EXISTS user_two_factor (
    user_id       uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    -- The TOTP secret, encrypted with OPENLOG_SECRETS_KEY for this user.
    secret        text NOT NULL CHECK (secret <> ''),
    secret_key_id text NOT NULL,
    created_at    timestamptz NOT NULL,
    -- NULL until the first code was right; only then is it asked for.
    confirmed_at  timestamptz,
    -- The time step of the last accepted code. Only later ones are accepted, so a code works once.
    last_step     bigint NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS user_recovery_codes (
    user_id    uuid NOT NULL REFERENCES user_two_factor (user_id) ON DELETE CASCADE,
    code_hash  bytea NOT NULL CHECK (length(code_hash) = 32),
    used_at    timestamptz,
    PRIMARY KEY (user_id, code_hash)
);

-- A sign-in whose password was right and that waits for the code.
CREATE TABLE IF NOT EXISTS pending_sign_ins (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash   bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind         text NOT NULL CHECK (kind IN ('browser', 'device')),
    device_name  text NOT NULL DEFAULT '' CHECK (length(device_name) <= 100),
    -- SHA-256 of the password hash that was checked: a changed password ends the sign-in.
    credential   bytea NOT NULL,
    created_at   timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL,
    attempts     integer NOT NULL DEFAULT 0,
    used_at      timestamptz
);
CREATE INDEX IF NOT EXISTS pending_sign_ins_user_idx ON pending_sign_ins (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS pending_sign_ins_prune_idx ON pending_sign_ins (expires_at);

-- Set = members who sign in with a password need a second factor. Sessions from before this moment go on until they end.
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS two_factor_required_since timestamptz;
