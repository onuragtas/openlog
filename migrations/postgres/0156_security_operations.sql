-- openlog:phase expand
-- 0156_security_operations: settings of the security rules and of what openlog says about itself (docs/contracts/security.md, D-185).
--
-- Mixed versions: everything is added with a default. An older process ignores the new settings; while it still evaluates, nothing is reported
-- about decoy accounts, new ports and changes that weaken the protection, and messages are in English.

-- Names of SSH accounts that exist for an intruder only (§4.3).
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS decoy_users text[] NOT NULL DEFAULT '{}';
-- The digest comes every day, also when nothing is new (§6).
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS digest_daily boolean NOT NULL DEFAULT false;
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS digest_sent_for timestamptz;
-- How long the log lines about logins, sudo and accounts are kept (§12), which is longer than other logs.
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS log_keep_days integer NOT NULL DEFAULT 90 CHECK (log_keep_days BETWEEN 14 AND 365);
-- Language of messages: '' = that of the organization.
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS language text NOT NULL DEFAULT '' CHECK (language IN ('', 'en', 'tr'));
