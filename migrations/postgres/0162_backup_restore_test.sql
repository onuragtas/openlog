-- openlog:phase expand
-- 0162_backup_restore_test: the console can ask for a backup that is restored as a test at once (D-188). The settings and the results
-- need no table: they are in installation_settings and system_state.
--
-- Mixed versions (releases-updates.md §6): an older openlog-updater that claims such a request answers "unknown request action".

ALTER TABLE update_requests DROP CONSTRAINT IF EXISTS update_requests_action_check;
ALTER TABLE update_requests ADD CONSTRAINT update_requests_action_check CHECK (action IN ('check', 'apply', 'backup', 'restore_test'));
