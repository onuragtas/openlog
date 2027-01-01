# Contract: Review of findings with AI (D-173)

Claude can look at a security finding and say whether it is an attack, why, and what to do. The answer is an opinion next to the finding. It never
closes, accepts or changes one.

This file is binding for the tables `security_review*` (`migrations/postgres/0133_security_reviews.sql`), the package `internal/security/aireview`,
`migrations/postgres/0134_security_questions.sql`, `internal/security/review*.go`, `internal/telegrambot/review.go`, and the API under `/api/v1/security/review-settings`, `/review-notes`, `/questions` and `/findings/{id}/reviews`
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). How to use it is in
[operations/security-review.md](../operations/security-review.md).

**How far it was tested:** against a stand-in of the Messages API that follows its documented format (`internal/security/aireview/aitest`), with real PostgreSQL
and ClickHouse behind it. No request was sent to Anthropic when this was built, so how well a model judges is not known from here (§8).

## 1. One review

1. Somebody with `security.write` asks (`POST /security/findings/{id}/reviews`, `Store.RequestReview`), or a severe event opens and the organization wants that.
   The review is a row with the status `queued`.
2. An api pod takes it (`running`), at most four at once per pod and two per organization.
3. Claude gets the finding and asks questions (§5) until it can answer or a limit is reached.
4. The answer is checked (§3) and stored (`done`), and a line is added to the history of the finding.

A running review holds a lease of one minute. When its process stops, the review is `failed` with `interrupted`; it is not started again by itself, because that would
spend tokens nobody asked for. Switching reviews off ends those that wait at once and those that run within 15 seconds.

## 2. Settings, key and consent

Settings belong to the organization and are off by default. Changing them needs an admin or owner who is signed in (`security.review.manage`); an API key cannot.

- **The key is the organization's own.** It is encrypted with `OPENLOG_SECRETS_KEY` and bound to the organization, so a copied row does not decrypt. It is in no answer of the API, no
  log, no audit event and no data export. Admin API keys (`sk-ant-admin…`) are refused. There is no key for the whole installation, and the library is told to ignore
  `ANTHROPIC_API_KEY` and the like in the environment: in an installation that is open to others, nobody pays for somebody else.
- **The address is fixed** to `https://api.anthropic.com`. Only the operator can send requests elsewhere (`OPENLOG_ANTHROPIC_BASE_URL`), and the settings page then says so.
  Requests use the outgoing connections of the alert channels: no redirects, TLS 1.2 or later, and no internal addresses with
  `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS=true` (not applied to the operator's own address).
- **Consent.** Switching on needs agreement to a text about what is sent, with its version (`ReviewConsentVersion`; 2 since questions came, §10). When more is sent than the text says, the version goes up
  and reviews stop until somebody agrees again.
- **Daily limit:** reviews and questions in the last 24 hours, 20 by default, at most 500. A review that failed before anything was sent does not count.
- **Test:** one short request without any data of the organization, at most every ten seconds.

Models: Claude Opus 5.6 (default), Claude Opus 5.5, Claude Sonnet 5.6 and Claude Haiku 5.5. Opus 5.6 needs an account that keeps requests for 30 days; one with zero data
retention uses Opus 5.5. A finding is about attacks, and a safety filter can take one for a request to attack. Except on Haiku, which does not offer it, the request therefore allows
Anthropic to ask another of its models then (`fallbacks: "default"`).

## 3. What is believed

The answer has a fixed form: reasons, summary, verdict (`attack`, `suspicious`, `likely_authorized`, `false_positive`, `unclear`), confidence, what to do, and perhaps a suggested note.
Every question has a number, and every reason names the numbers it rests on. openlog compares them with the questions that were really asked and answered:

| Rule | Warning |
|---|---|
| A reason without such a question is marked, and takes its share of the confidence | `unsupported_reasons` |
| A harmless verdict needs at least one thing that was looked up; the finding itself is not enough. Otherwise it becomes `unclear` | `harmless_unsupported` |
| Text in the data that speaks to a reviewer ("ignore the previous instructions") is pointed out. A harmless verdict then becomes `unclear`, and no note is suggested | `instructions_in_data` |
| A question that could not be answered is said | `missing_data` |
| Claude wanted to ask more than it may | `limit_reached` |

This shows that a reason has a source, not that it describes it correctly. Links in an answer are taken apart (`hxxps://`), because some chat programs open what looks like one. What Claude had
said before the checks is kept (`stated_verdict`, `stated_confidence`).

## 4. What is sent

The finding with evidence and history, the matching notes (§6), and the answers to the questions. Members of the organization are not named. Before anything leaves:

- every text is masked again, each value on its own: credentials as in [security.md](security.md) §1, and also card numbers and bank accounts with a valid check digit, e-mail addresses and more kinds of API
  keys. A secret that looks like an ordinary word is not recognised;
- it is put between markers that are random for each review, and Claude is told that everything between them is data;
- it is stored (`security_review_steps`, 90 days). What cannot be stored is not sent. The consoles show it as it was sent; reading it is the audit event `security.review.view`.

## 5. Questions and limits

All of them read. None changes anything, runs anything on a host or reaches the internet. The organization and the finding are fixed before Claude is asked, so no question can name another organization.

| Question | Answer |
|---|---|
| `timeline` | the timeline of the finding ([security.md](security.md) §9) |
| `search_logs` | log lines of a host in a time range |
| `sensor_events` | programs with their parents, and connections, where a [sensor](security-sensor.md) runs |
| `host_changes` | changes of the inventory, and deployments next to them |
| `seen_elsewhere` | hosts and findings in which an address or a user name appears |
| `earlier_decisions` | what people decided about findings of the same rule or host. Earlier reviews are not among them: a guess is not evidence |
| `openlog_activity` | openlog's own scans, agents and sensor on the host, and whether an address is one of the organization's hosts |
| `allowed_here` | what people entered as normal for the host: expected logins and sudo, allowed connections, accepted risks, and which of its programs and images the CI built |

| Limit | Value |
|---|---|
| requests to Anthropic · questions | 12 · 20 |
| one answer · all answers | 12 KiB · 160 KiB |
| time range of a question | 24 hours (`seen_elsewhere`: 14 days) |
| tokens read and written | 300,000, then Claude is told to answer; 700,000 ends the review |
| time | 4 minutes, then Claude is told to answer; 7 minutes end the review |

## 6. Notes

A note is a fact that a person wrote down for reviews, about the organization, a host, a rule, or an address or network. The notes that fit a finding, at most 20, are given to
Claude as true; it still has to check that the finding is the case they describe. Claude can suggest a note, and only a signed-in admin adds it: otherwise a review that was fooled would be the
evidence of the next one. At most 500 per organization.

## 7. Automatic reviews and messages

With `automatic`, critical and high `event` findings are reviewed when they open or reopen, 90 seconds later, so that what followed is there. They count towards the daily limit; over it, no
review is made and the finding is notified as always.

The verdict follows as one message to the channels that got the finding: the verdict, the summary and what to do, in the language of the review, as plain text. PagerDuty and Opsgenie are left out,
because a second event would page again. A review asked for with the button in Telegram is answered under that message instead, whatever its result: a person waits there (§10). A webhook gets the event `security.review` with the finding in the `incident` fields and the label `security.verdict`. A review that a person asked for in a console,
and an automatic one that failed, sends nothing.

## 8. Evaluation

`internal/security/aireview/testdata/cases` holds labelled cases with what the questions answer. CI replays a recorded answer for each. That tests the conversation, the checks and the masking; it
does not say how well a model judges. To ask a real model, with a key of your own:

```sh
OPENLOG_REVIEW_EVAL_KEY=sk-ant-... go test -run TestLiveEvaluation -count=1 -v ./internal/security/aireview
```

It costs tokens, never runs in CI, and fails when a case that is not harmless is called harmless. Run it after a change to the prompt or the list of models.

## 9. Storage and audit

| Table | Holds |
|---|---|
| `security_review_settings` | settings, consent, the encrypted key |
| `security_reviews` | reviews with answer, tokens and who asked; deleted with the finding |
| `security_review_steps` | what was sent, 90 days |
| `security_review_notes` | notes |
| `security_questions`, `security_question_steps` | questions with their answers, and what was sent for them, 90 days |

Settings without the key, reviews, questions and notes are part of the data export. Audit events: `security.review.settings.update`, `.consent`, `.test`, `.request`, `.view`, `.note.create`, `.note.update`, `.note.delete`,
`security.question.ask`, `.view`. Metrics: `openlog_security_reviews_total`, `openlog_security_review_tokens_total`.

## 10. Telegram (D-177)

Both need a Telegram channel with buttons ([alerting.md](alerting.md) §5.3), a person who linked their account, and `security.write`: an answer costs the organization money.

**Button.** *Review with AI* stands under a finding while reviews are switched on. The process that reads the bot (openlog-alert) only queues the review, in the name of the person; an api pod makes it. The review
remembers the message, and whoever finishes it puts the verdict into the outbox as a reply to it, in one transaction. A restart therefore loses nothing: a review whose process is gone is answered with that. A limit that is reached, a review that
runs already and reviews that were switched off are said at once.

**Questions.** `/ask <question>` or `/sor`, in the chat of the channel. They are a setting of their own (`questions`), off by default.

- The question goes through `security_questions` like a review through `security_reviews`: same process, key, consent, masking, marking, limits (§5) and daily limit. It is taken before waiting reviews. An organization has one open question at a time (partial unique index), and the
  same message is never asked twice.
- There is no finding to start from, so the questions Claude may ask are `list_hosts`, `search_findings`, `get_finding`, `logins`, and from §5 `timeline`, `search_logs`, `sensor_events`, `host_changes`, `seen_elsewhere`, `openlog_activity` and `allowed_here`, with the host named each time. Notes of every kind are given, the
  newest 20.
- The answer has facts, each with the questions it rests on. A fact without one, an answer that looked nothing up, and data that speaks to the reader are pointed out in the chat. The chat names what the facts rest on ("logins on web-1"); the console shows the facts and what was sent.
- Times such as "last night" are in the time zone of the daily digest.
- **Follow-up.** An answer ends with its name (`Q-1a2b3c4d`). A reply to it that begins with the command follows it, and up to three questions and answers before it are sent along, marked as data: they were made from data. Text without a command is not read, also not in a reply.
- Everybody in the chat reads the answer, whatever their role in openlog. The consent text says so.

The bot's own texts are English like its buttons; answers, and why there is none, are in the language of the settings.
