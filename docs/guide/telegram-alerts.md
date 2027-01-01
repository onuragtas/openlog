# Alerts on Telegram

Receive openlog's alerts in a Telegram chat, group, topic or channel. Any alert can go there: a Telegram channel works like the
Slack or e-mail ones, and [routing rules](/contracts/alerting#_5-6-routing-rules) decide which incidents reach it.

openlog only sends. It never reads what people write to the bot, so an incident is acknowledged in openlog, not in the chat.

## Before you start

- You need the admin or owner role in openlog, and `OPENLOG_SECRETS_KEY` on the server, which encrypts the bot token.
- The server must be able to reach `https://api.telegram.org`. If Telegram is blocked in your network, notifications fail and are
  retried for a while, so keep a second channel for critical alerts.
- Alert texts leave your server and are stored by Telegram. Bot messages are not end-to-end encrypted.

## 1. Create a bot

1. In Telegram, open a chat with [@BotFather](https://t.me/BotFather) and send `/newbot`.
2. Choose a name and a username.
3. Copy the token it answers with. It looks like `123456789:AA…`.

Whoever has the token can write as your bot. Create a bot for openlog alone, so that you can revoke its token without breaking
anything else.

## 2. Let the bot into the chat

| Where alerts go | What to do |
|---|---|
| A private chat | Open the bot and press **Start**. A bot cannot write to someone who has not started it |
| A group | Add the bot as a member |
| A channel | Add the bot as an administrator that may post messages |

## 3. Find the chat ID

**A public channel or group** needs no number: use its name, such as `@ops_alerts`.

**A private group or channel with message links:** copy the link of a message. In `https://t.me/c/1234567890/57` the chat ID is
`-1001234567890`, which is `-100` followed by the first number.

**Anything else:** send a message to the bot, or `/start@your_bot` in the group, and ask Telegram what the bot saw. This reads the
token without leaving it in your shell history:

```sh
read -rs TOKEN
printf 'url = "https://api.telegram.org/bot%s/getUpdates"\n' "$TOKEN" | curl -s --config -
```

The number is `chat.id` in the answer. Keep the minus sign: groups and channels have negative IDs. An empty answer means that the bot
has seen nothing in the last 24 hours, or that another program is already reading its updates.

**A topic of a group:** copy the link of the topic. In `https://t.me/c/1234567890/42` the topic ID is `42`. Leave the topic empty to write
to the group itself.

## 4. Add the channel

Open **Alerts → Channels → New channel** on the web, choose **Telegram**, and enter the token, the chat ID and, if you want one, the topic
ID. **Save and send a test** keeps the form open until the result is there, so that a wrong ID can be corrected. **Add a channel** in the form of an alert rule does
the same beside the rule, which then uses the channel. The mobile console shows the channel and can test it; channels are created on the web.

The token is stored encrypted and never shown again. To change it, edit the channel and enter the new one.

The channel now receives nothing until something points at it: select it in an alert rule, or add a routing rule. With
[Terraform](/operations/terraform), use `type = "telegram"`.

## What arrives

One message when an incident opens, when it is acknowledged, when it is still firing after the rule's reminder interval, and when it is
resolved. Each starts with `[openlog]`, so it stands out in a chat that other systems write to as well. It carries the summary, severity, value and labels, and a link to the incident when `OPENLOG_PUBLIC_URL` is set.

Messages are plain text, because host and log content can appear in them and must not be read as formatting. Telegram still turns
addresses and `@names` into links by itself, so treat a link inside a summary or a label with the same care as the host it came from. A text longer
than Telegram's 4096 characters is cut, and says so.

## When it fails

The error appears under the test button and in the delivery log.

| Error | Meaning |
|---|---|
| `HTTP 401`, `HTTP 404` | The token is wrong or was revoked. Get a new one from @BotFather and edit the channel |
| `HTTP 400 … chat not found` | The chat ID is wrong, often a missing minus sign, or the bot is not in the chat |
| `HTTP 400 … message thread not found` | The topic ID is wrong or the topic was deleted |
| `HTTP 400 … upgraded to a supergroup` | The group got a new ID. The error contains it: edit the channel |
| `HTTP 403` | The bot was removed or blocked, was never started, or may not post in the channel |
| `HTTP 429` | Too many messages. openlog waits as long as Telegram asks and sends again; nothing to do |

openlog does not retry the 400, 401, 403 and 404 errors, because only you can fix them.
