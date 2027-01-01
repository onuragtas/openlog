-- openlog:phase expand
-- 0119_host_identity_secrets: which hosts may receive integration passwords (docs/contracts/host-identity.md §8).
--
-- A host id nobody has used is bound by whoever signs for it first, and a license key is enough for that. So a bound key alone
-- must not open the passwords of the organization: an administrator approves the host first.
--
-- Hosts bound before this migration keep receiving them. Mixed versions: an older binary binds new hosts with the default, and
-- keeps sending passwords to everybody until it is replaced.

ALTER TABLE host_identities ADD COLUMN IF NOT EXISTS secrets_allowed boolean;
UPDATE host_identities SET secrets_allowed = (status = 'active') WHERE secrets_allowed IS NULL;
ALTER TABLE host_identities ALTER COLUMN secrets_allowed SET DEFAULT false;
ALTER TABLE host_identities ALTER COLUMN secrets_allowed SET NOT NULL;
