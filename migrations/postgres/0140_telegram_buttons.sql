-- openlog:phase expand
-- 0140_telegram_buttons: who may press a button under a Telegram message, and who reads the bot (docs/contracts/alerting.md §5.3, D-174).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older binary sends messages without buttons and reads nothing. The setting
-- itself is in the channel's config; an older api pod that saves the channel drops it, which switches the buttons off.

CREATE TABLE IF NOT EXISTS telegram_links (
    org_id            uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    telegram_user_id  bigint NOT NULL,
    telegram_name     text NOT NULL DEFAULT '' CHECK (length(telegram_name) <= 200),
    linked_at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id),
    UNIQUE (org_id, telegram_user_id)
);

-- One code per person; only its hash is kept.
CREATE TABLE IF NOT EXISTS telegram_link_codes (
    org_id      uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    channel_id  uuid NOT NULL REFERENCES alert_channels (id) ON DELETE CASCADE,
    code_hash   bytea NOT NULL UNIQUE,
    expires_at  timestamptz NOT NULL,
    PRIMARY KEY (org_id, user_id)
);

-- A bot can be read by one program at a time. The key is a hash of its token.
CREATE TABLE IF NOT EXISTS telegram_bots (
    bot            text PRIMARY KEY CHECK (length(bot) = 64),
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz NOT NULL DEFAULT 'epoch',
    -- The next update to ask for.
    update_offset  bigint NOT NULL DEFAULT 0,
    username       text NOT NULL DEFAULT '',
    last_poll_at   timestamptz,
    last_error     text NOT NULL DEFAULT '' CHECK (length(last_error) <= 500),
    -- Updates that nobody linked sent, or that came from another chat.
    ignored        bigint NOT NULL DEFAULT 0,
    updated_at     timestamptz NOT NULL DEFAULT now()
);
