# Review findings with AI

Claude by Anthropic can look at a [security finding](../contracts/security.md) and tell you whether it is an attack, why, and what to do. It is off by default, uses the API key of
your organization, and never changes a finding.

## 1. Switch it on

You need an admin or owner account in openlog, an Anthropic account with credit, and `OPENLOG_SECRETS_KEY` on the server (the settings page says when it is missing).

1. Create an ordinary API key in the [Claude Console](https://platform.claude.com). Give openlog a key of its own, so that you can revoke it and see what it costs. An Admin API key is refused.
2. In openlog open **Security → Settings → Review with AI** and paste the key.
3. Tick **Allow reviews with AI**, read what is sent to Anthropic, and agree.
4. Save, then press **Test the connection**. The test sends one short sentence and nothing about your organization.

Choose the model, how many reviews 24 hours may have, and the language of the answers on the same page. An Anthropic account with zero data retention cannot use Claude Opus 5.6; choose Claude Opus 5.5.

**Review critical and high events by themselves** starts a review 90 seconds after such a finding opens. The verdict follows as one message to the channels that got the finding, except PagerDuty and Opsgenie.

## 2. Read a verdict

Open a finding and press **Review with AI**. It takes a minute or two. You get:

- a verdict: attack, suspicious, likely authorized, false positive or unclear, with a confidence;
- the reasons, each with the check it comes from. **No check behind this** means that Claude claims something it did not look up;
- what to do;
- who asked, the model, and the tokens it used.

**Show what was sent** lists everything that left your installation for this review, as it was sent. It is kept for 90 days, and reading it is written to the audit log.

The verdict is an opinion and can be wrong. Check the reasons before you close a finding because of it. An attacker can write into your logs, also to influence a reviewer; openlog points out text that looks like that.

**From Telegram:** the button *Review with AI* under a finding asks for the same, and the verdict comes as a reply. You can also [ask questions](../guide/telegram-alerts.md#ask-a-question) there when you switch on **Answer questions from Telegram**.

## 3. Tell it what you know

Under **Notes for reviews** on the same settings page you write facts that a review cannot see: "The rsync at 03:00 is the backup job", "192.0.2.0/28 is our pentest company". A note is about
everything, a host, a rule or an address. Do not write passwords into notes: they are sent to Anthropic. A review can suggest a note; it is used only after you add it.

## 4. Costs

Your Anthropic account pays per token. The daily limit bounds the number of reviews and questions, not their price: one review can read up to a few hundred thousand tokens, most of them from Anthropic's cache. Set a spending limit in
the Claude Console as well.

## 5. Problems

| What openlog says | What to do |
|---|---|
| Anthropic does not accept the API key | Enter a valid key |
| The stored key cannot be read | `OPENLOG_SECRETS_KEY` was changed without the old one in `OPENLOG_SECRETS_KEY_PREVIOUS`. Enter the key again |
| The account has no credit, or cannot use this model | Add credit, or choose another model |
| Anthropic could not be reached | The api container needs outgoing HTTPS to `api.anthropic.com` |
| A safety filter stopped the answer | It happens with text about attacks. Ask again, or choose another model |
| openlog was restarted while it ran | Ask again |

Operators: requests leave from the api pods. To send them through a gateway of your own, set `OPENLOG_ANTHROPIC_BASE_URL` ([config.md](../contracts/config.md)). How answers are checked and what the limits are is in
[contracts/security-review.md](../contracts/security-review.md).
