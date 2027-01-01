# Contract: Review of findings with AI (D-173)

Claude can look at a security finding and say whether it is an attack, why, and what to do. The answer is an opinion next to the finding. It never
closes, accepts or changes one.

This file is binding for the tables `security_review*` (`migrations/postgres/0133_security_reviews.sql`), the package `internal/security/aireview`,
`migrations/postgres/0134_security_questions.sql`, `0155_security_own_reviewer.sql`, `internal/security/review*.go`, `internal/reviewer`, `cmd/openlog-reviewer`, `internal/telegrambot/review.go`, and the API under `/api/v1/security/review-settings`, `/review-notes`, `/questions` and `/findings/{id}/reviews`
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). How to use it is in
[operations/security-review.md](../operations/security-review.md).

**How far it was tested:** against a stand-in of the Messages API that follows its documented format (`internal/security/aireview/aitest`), with real PostgreSQL
and ClickHouse behind it. No request was sent to Anthropic when this was built, so how well a model judges is not known from here (§8). The own reviewer (§11) was tested with a stand-in of Claude Code that speaks its documented
format (`internal/reviewer/reviewertest`, `test/reviewer/run.sh`), and the flags and the download with the unmodified Claude Code 2.1.352 in a container without a network and without an account, against a stand-in of the Messages API.

## 1. One review

1. Somebody with `security.write` asks (`POST /security/findings/{id}/reviews`, `Store.RequestReview`), or a severe event opens and the organization wants that.
   The review is a row with the status `queued`.
2. An api pod takes it (`running`), at most four at once per pod and two per organization.
3. Claude gets the finding and asks questions (§5) until it can answer or a limit is reached.
4. The answer is checked (§3) and stored (`done`), and a line is added to the history of the finding.

A running review holds a lease of one minute. When its process stops, the review is `failed` with `interrupted`; it is not started again by itself, because that would
spend tokens nobody asked for. Switching reviews off ends those that wait at once and those that run within 15 seconds.

## 2. Settings, key and consent

Settings belong to the organization and are off by default. `provider` says who makes the reviews: `api`, which this section is about, or `own` (§11). Changing them needs an admin or owner who is signed in (`security.review.manage`), on a device after a [step-up](api.md#step-up-on-a-device); an API key cannot.

- **The key is the organization's own.** It is encrypted with `OPENLOG_SECRETS_KEY` and bound to the organization, so a copied row does not decrypt. It is in no answer of the API, no
  log, no audit event and no data export. Admin API keys (`sk-ant-admin…`) are refused. There is no key for the whole installation, and the library is told to ignore
  `ANTHROPIC_API_KEY` and the like in the environment: in an installation that is open to others, nobody pays for somebody else.
- **The address is fixed** to `https://api.anthropic.com`. Only the operator can send requests elsewhere (`OPENLOG_ANTHROPIC_BASE_URL`), and the settings page then says so.
  Requests use the outgoing connections of the alert channels: no redirects, TLS 1.2 or later, and no internal addresses with
  `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS=true` (not applied to the operator's own address).
- **Consent.** Switching on needs agreement to a text about what is sent, with its version (`ReviewConsentVersion`; 2 since questions came, §10). When more is sent than the text says, the version goes up
  and reviews stop until somebody agrees again.
- **Daily limit:** reviews and questions in the last 24 hours, 20 by default, at most 500. A review that failed before anything was sent does not count. Automatic reviews stop at three quarters of it, so that a person can still ask.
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

**Questions.** `/ask <question>` or `/sor`, in the chat of the channel. Without the command too: in a private chat with the bot, and as a reply to an answer. Other text in a group is ignored. They are a setting of their own (`questions`), off by default.

- The question goes through `security_questions` like a review through `security_reviews`: same process, key, consent, masking, marking, limits (§5) and daily limit. It is taken before waiting reviews. An organization has one open question at a time (partial unique index), and the
  same message is never asked twice.
- There is no finding to start from, so the questions Claude may ask are `list_hosts`, `search_findings`, `get_finding`, `logins`, and from §5 `timeline`, `search_logs`, `sensor_events`, `host_changes`, `seen_elsewhere`, `openlog_activity` and `allowed_here`, with the host named each time. Notes of every kind are given, the
  newest 20.
- The answer has facts, each with the questions it rests on. A fact without one, an answer that looked nothing up, and data that speaks to the reader are pointed out in the chat. The chat names what the facts rest on ("logins on web-1"); the console shows the facts and what was sent.
- Times such as "last night" are in the time zone of the daily digest.
- **Follow-up.** An answer ends with its name (`Q-1a2b3c4d`). A reply to it that begins with the command follows it, and up to three questions and answers before it are sent along, marked as data: they were made from data. Text without a command is not read, also not in a reply.
- Everybody in the chat reads the answer, whatever their role in openlog. The consent text says so.

The bot's own texts are English like its buttons; answers, and why there is none, are in the language of the settings.

## 11. A reviewer of your own (D-184)

With `provider: own`, `openlog-reviewer` makes the reviews: a container of the installation that starts a tool its operator signed in to, such as Claude Code. Everything in this contract holds for it unless this section says otherwise.

**The rule that comes before the others.** openlog never sees, asks for, stores or passes on a credential of the tool, and offers no sign-in for it. Anthropic does not allow products to do that with claude.ai accounts. So: no endpoint, setting, variable or
log has a place for one; the reviewer starts Claude Code unmodified and learns from `claude auth status` only the exit code; what the tool prints stays in the container's log, with everything that looks like a key removed, and openlog gets a code such as
`signed_out`. A change that needs the credential is not a change to this feature.

**Who may use it.** The reviewer belongs to the installation and works with one person's account. An organization can choose it when the operator allowed it (`org_saas_state.reviewer_allowed`; `POST /operator/orgs/{org}/allow-reviewer`), or when it is the only
organization of an installation without sign-up; choosing it then records the permission, so that it stays when others come. Every review checks the permission again. The consent has a text and a version of its own (`OwnReviewConsentVersion`); agreeing to one provider says nothing about the other.

**Identity.** `OPENLOG_REVIEWER_TOKEN` is made by install-server.sh and given to both containers. It opens the endpoints under `/security/reviewer/` and nothing else, and no session or API key opens those. Empty = there is no reviewer, and the console says how to get one.

**One review.**

1. The reviewer asks every 5 seconds whether there is work (every 20 while no organization wants it) and says in which state it is. Only a `ready` one gets work, one review at a time.
2. It gets the texts of §3 and §4, the form of the answer and the questions of §5 with their descriptions. Step 0 is recorded before it leaves.
3. It starts the tool. Each question of the tool goes to openlog, which answers it, masks, marks and records it like one of a review with a key. What has to be remembered between two questions is in the row (`session`), because any api pod may get the next one.
4. The answer goes through the checks of §3.

A person is told at once when nobody could work: a request is refused with `409` while no reviewer is connected (not heard of for 90 seconds) or its tool is not ready, in the console and in Telegram. An automatic review waits, and ends as `no_reviewer` after 10 minutes without one. A running review
holds a lease of a minute (`reviewer_gone`); 15 minutes end it, and after 11 no further question is answered.

**How the tool is started** (`internal/reviewer/claude.go`): `claude -p` with `--tools ""`, `--permission-mode dontAsk`, `--permission-prompts none`, `--restricted`, `--strict-mcp-config`, `--disable-slash-commands`, `--no-session-persistence`, and the questions as its only MCP server,
which are the only tools in `--allowedTools`. The text goes through standard input. The environment is made from nothing; `CLAUDE_CODE_DISABLE_ATTACHMENTS` keeps an `@/path` in a log line from becoming the content of that file. The MCP server that Claude Code starts is only a bridge to a socket of the reviewer, so the token is never in reach of the tool.
Output is limited to 2 MB. The process has the lowest priority, its group ends with the review, and Landlock limits its TCP connections to port 443 where the kernel can (Linux 6.7).

**Installing Claude Code** (`install.go`). It is not in any image of openlog, because it may not be redistributed. Nothing is fetched before an organization wants the reviewer or a person runs `sign-in` or `update`. The signature of the release list is checked with the key whose fingerprint is in Anthropic's documentation and in the code, the version in the list has to be
the one that was asked for, and the program needs the SHA-256 of the list.

**What it costs the server.** Measured with Claude Code 2.1.352 and a stand-in of the API, on arm64: idle 2 to 4 MB of private memory (10 to 12 MB resident); during a review about 40 MB, and 340 MB together with the pages of the program in the cache, which the kernel takes back when it needs them: the same review ran with a limit of 256 MB. A real conversation is longer; the limit is 768 MB.

**What a stolen token can do.** Whoever has `OPENLOG_REVIEWER_TOKEN` and reaches the API can pretend to be a reviewer: get the findings that are to be reviewed in the organizations that chose it, ask the questions of those reviews (log lines, command lines, logins of any host of that organization, masked, with the limits of §5), and give false verdicts.
It cannot start a review, read anything outside one, or change a finding. Every question is recorded. To end it, set a new value in `.env` and start both containers again.

**Prompt injection.** A log line can talk a model into a wrong verdict. It cannot make the tool run, read or send anything, because it has nothing to do that with but the questions of this review; what it was told stays visible (§4), a harmless verdict from data that holds instructions becomes `unclear`, and no verdict changes a finding. What remains is a wrong opinion, and text of the
data in a request to the provider of the tool, which is where it goes anyway.

**Updates.** `openlog-updater` recreates the container with openlog's image (step `followers`); when it does not start, the old one comes back and openlog's update still counts. An image of your own is left alone.

## 12. The protocol for any command

`OPENLOG_REVIEWER_TOOL=command` starts `OPENLOG_REVIEWER_COMMAND`, a JSON list without a shell, for each review. Both sides write one JSON object per line. The reviewer begins:

```json
{"type":"review","version":1,"id":"…","kind":"finding","language":"en","system":"…","prompt":"…","answer_schema":{},"questions":[{"name":"timeline","description":"…","input_schema":{}}],"deadline_at":"2027-01-05T14:25:00Z"}
```

The command asks as often as it wants, one question or several, and gets a reply for each:

```json
{"type":"question","id":"1","name":"timeline","input":{"minutes_before":5}}
{"type":"reply","id":"1","text":"Check 1:\n…","failed":false}
```

It ends with its answer, which has the form of `answer_schema`. `model` and `usage` are optional and only shown:

```json
{"type":"answer","answer":{"reasons":[],"summary":"…","verdict":"unclear","confidence":0,"todo":[],"suggested_note":null},"model":"my-model","usage":{"requests":3,"input_tokens":41250,"cached_tokens":0,"output_tokens":2100}}
```

`system` holds the rules and `prompt` the data; a model should get them as such. Another line, more than 2 MB, or an end without an answer fails the review. Standard error goes to the log of the container. The command gets `HOME` in the volume, `PATH`, `LANG`, `TMPDIR`, a directory of its own, and no other
variable: a setting of yours belongs into a file or a script around it.
