-- openlog:phase expand
-- 0108_alert_telegram: the Telegram notification channel (docs/contracts/alerting.md §5.3, postgres.md "Alerting", D-158).
-- The bot token is in the encrypted `secrets`, the chat and topic in `config`, so no column is added.
--
-- Mixed versions (releases-updates.md §6): older binaries never create telegram channels, but an older dispatcher that
-- claims a row of one fails it ("unknown channel type") instead of leaving it to a newer pod. Create the first telegram
-- channel after every openlog-alert pod runs the new version.

ALTER TABLE alert_channels DROP CONSTRAINT IF EXISTS alert_channels_type_check;
ALTER TABLE alert_channels ADD CONSTRAINT alert_channels_type_check
    CHECK (type IN ('slack', 'email', 'webhook', 'teams', 'pagerduty', 'opsgenie', 'telegram'));
