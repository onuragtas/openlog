-- openlog:phase expand
-- 0158_security_host_watch: the settings a host's hardening was measured by, and which connections from the internet are expected
-- (docs/contracts/security-sensor.md §5 and §10, D-186).
--
-- Mixed versions: new columns with defaults. An older openlog-alert keeps writing its columns and leaves these as they are.

ALTER TABLE security_posture ADD COLUMN IF NOT EXISTS controls jsonb NOT NULL DEFAULT '[]'::jsonb;

-- Whether a connection from a public address that is not expected is a finding. One entry is "ADDRESS [PORT] [HOST]".
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS inbound_alerts boolean NOT NULL DEFAULT false;
ALTER TABLE security_settings ADD COLUMN IF NOT EXISTS inbound_expected text[] NOT NULL DEFAULT '{}';
