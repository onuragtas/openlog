-- openlog:phase expand
-- 0126_security_scanner_enrollment: one-time codes that a scanner exchanges for its own API key (docs/contracts/scanner.md §9, D-170).
--
-- Mixed versions (releases-updates.md §6): a new table and columns with defaults. An older api pod records a scanner without its key; the
-- next request to a new pod adds it. It does not know the exchange either and answers 404, after which the scanner tries again.

CREATE TABLE IF NOT EXISTS security_scanner_enrollments (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- SHA-256 of the code. The code itself is shown once and not stored.
    code_hash      bytea NOT NULL UNIQUE CHECK (length(code_hash) = 32),
    -- A code of somebody who left is worth nothing.
    created_by     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_email  text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    used_at        timestamptz,
    -- The key that was given for the code, and the name of the scanner that got it.
    api_key_id     uuid UNIQUE REFERENCES api_keys (id) ON DELETE SET NULL,
    instance       text NOT NULL DEFAULT '' CHECK (length(instance) <= 100)
);
CREATE INDEX IF NOT EXISTS security_scanner_enrollments_org_idx ON security_scanner_enrollments (org_id, created_at DESC);

ALTER TABLE security_scanners ADD COLUMN IF NOT EXISTS id uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE security_scanners ADD COLUMN IF NOT EXISTS api_key_id uuid REFERENCES api_keys (id) ON DELETE SET NULL;
-- Which settings the scanner has from its environment, which wins over the console. Never the value of a secret.
ALTER TABLE security_scanners ADD COLUMN IF NOT EXISTS environment jsonb NOT NULL DEFAULT '{}'::jsonb;
CREATE UNIQUE INDEX IF NOT EXISTS security_scanners_id ON security_scanners (id);
