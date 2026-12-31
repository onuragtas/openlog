-- openlog:phase expand
-- 0113_security_notifications: findings go out through the alert outbox, and API keys that can only write findings
-- (docs/contracts/security.md §6 and §7, D-161).
--
-- Mixed versions (releases-updates.md §6): an older dispatcher that claims a 'finding' or 'security_digest' row has no incident for
-- it and records it as failed; the finding itself is unaffected and stays on the findings screen. An older api pod does not know
-- the 'findings_writer' role and treats such a key as a viewer, so create these keys after the update has finished, and revoke them
-- before going back to an older version.

ALTER TABLE alert_notifications DROP CONSTRAINT IF EXISTS alert_notifications_kind_check;
ALTER TABLE alert_notifications ADD CONSTRAINT alert_notifications_kind_check
    CHECK (kind IN ('opened', 'acknowledged', 'resolved', 'renotify', 'test', 'finding', 'security_digest'));

ALTER TABLE api_keys DROP CONSTRAINT IF EXISTS api_keys_role_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_role_check
    CHECK (role IN ('viewer', 'member', 'admin', 'findings_writer'));
