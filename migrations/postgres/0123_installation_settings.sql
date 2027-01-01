-- openlog:phase expand
-- 0123_installation_settings: settings of the installation that are changed in the console (D-168), and what openlog tells its own
-- operators about: a filling disk, writes that fail, a backup that is too old.
--
-- Mixed versions (releases-updates.md §6): older binaries read none of this. An older dispatcher that claims a 'system' row has no
-- incident for it and records it as failed. An older openlog-updater that claims a 'backup' request answers "unknown request action".

-- One document, because it is read as a whole every minute. Secrets in it are encrypted with OPENLOG_SECRETS_KEY
-- (internal/serversettings).
CREATE TABLE IF NOT EXISTS installation_settings (
    id                boolean PRIMARY KEY DEFAULT true CHECK (id),
    settings          jsonb NOT NULL DEFAULT '{}'::jsonb,
    updated_by        uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_by_email  text NOT NULL DEFAULT '',
    updated_at        timestamptz NOT NULL DEFAULT now()
);

-- A problem that has been reported and is not over. The row is written in the transaction that queues the message, so a problem is
-- reported once, whichever api pod is the leader.
CREATE TABLE IF NOT EXISTS system_notices (
    key        text PRIMARY KEY CHECK (length(key) BETWEEN 1 AND 300),
    episode    uuid NOT NULL,
    level      integer NOT NULL CHECK (level > 0),
    opened_at  timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE alert_notifications DROP CONSTRAINT IF EXISTS alert_notifications_kind_check;
ALTER TABLE alert_notifications ADD CONSTRAINT alert_notifications_kind_check
    CHECK (kind IN ('opened', 'acknowledged', 'resolved', 'renotify', 'test', 'finding', 'security_digest', 'system'));

ALTER TABLE update_requests DROP CONSTRAINT IF EXISTS update_requests_action_check;
ALTER TABLE update_requests ADD CONSTRAINT update_requests_action_check CHECK (action IN ('check', 'apply', 'backup'));
