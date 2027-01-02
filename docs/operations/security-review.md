# Review findings with AI

Claude by Anthropic can look at a [security finding](../contracts/security.md) and tell you whether it is an attack, why, and what to do. It is off by default and never changes a finding.

There are two ways, and **Security → Settings → Review with AI** asks which one you want:

- **openlog, with an Anthropic API key** of your organization. Sections 1 to 5 are about it. It is the right choice when other people use this openlog.
- **A reviewer on your own machine.** It comes with openlog and starts a tool that you signed in to yourself, such as Claude Code. openlog needs no key. See [section 6](#_6-use-a-reviewer-on-your-own-machine).

Everything else is the same with both: the button, automatic reviews, Telegram, notes, the daily limit and the history.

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
everything, a host, a rule or an address. Do not write passwords into notes: they are sent along with a review. A review can suggest a note; it is used only after you add it.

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

## 6. Use a reviewer on your own machine

`openlog-reviewer` is a container of every Docker Compose installation. It does nothing until you choose it: about 10 MB of memory, one small request to openlog every 20 seconds, nothing on the disk and nothing downloaded.

**Is it for you?** It is for your own use. The tool works under your own agreement with its provider, and you have to follow the provider's terms; for Claude Code that is Anthropic's page on
[authentication and terms](https://code.claude.com/docs/en/legal-and-compliance). When other people use this openlog, an API key is the right choice.

### Set it up

1. Open **Security → Settings → Review with AI** and choose **A reviewer on your own machine**. When the page says that this openlog has none, it was installed before the reviewer existed. Run the installer again on the server; it
   adds the container and keeps your data and settings:

   ```sh
   curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh
   ```

2. Tick **Allow reviews with AI**, read what the reviewer gets, agree and save.
3. Sign in to Claude Code in a terminal on the server. The page shows the command with the name of your container; this one works too:

   ```sh
   cd /opt/openlog-server
   sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer sign-in
   ```

   It installs Claude Code when it is missing and then starts Claude Code's own sign-in. Open the address it shows in a browser on any device, sign in there, and paste the code back into the terminal.
4. The page, in the browser or in the mobile app, says **Ready** a few seconds later. Press **Test the reviewer**: it sends one short sentence through the tool and nothing about your organization.

To sign in with an account of the Claude Console, which pays per token, add `--console` to the command.

### What openlog knows of your sign-in

Only whether somebody is signed in. openlog has no sign-in for Claude Code and no field for a credential. You type into Claude Code, which talks to Anthropic directly and keeps what it needs in the volume `reviewer-state` of
the container, in a file that only its own user can read. That volume is not part of openlog's backups. Whoever is root on the server can read it, as with any program there. To end it:

```sh
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer sign-out
```

### Where Claude Code comes from

It is Anthropic's software under Anthropic's terms, so no image of openlog contains it. Once you chose the reviewer, or run the sign-in, the container gets the version of Anthropic's `stable` channel from `downloads.claude.ai` (about
300 MB) and keeps it in its volume. It checks the download as [Anthropic's documentation](https://code.claude.com/docs/en/setup) describes: the release list has to be signed with Anthropic's key, and the program has to have
the SHA-256 in that list. Otherwise it is deleted. It looks for a newer version once a day. Its log says what it does, and these commands show and change it:

```sh
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer status
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer update
sudo docker compose -p openlog logs openlog-reviewer
```

When the page says that the tool does not start, the reviewer tries again every minute, for example while the server is still busy after a restart. **Test the reviewer** tries at once.

`status` says whether Claude Code is installed and signed in, without sending anything about your organization.

### What it can do on your server

It reads log lines that attackers may have written, so it is shut in:

- a container without root, without a port, with a read-only file system and only its own volume. It has no access to Docker, to openlog's databases, or to files of the server, such as `.env` and the backups;
- Claude Code runs without its tools: no shell, no files, no web. It can ask openlog the read-only questions of the one review it works on, and nothing else;
- one review at a time, at most 768 MB of memory (`OPENLOG_REVIEWER_MEMORY`), the lowest priority for processors and disks, and no start while the server is under pressure.

**What cannot be enforced.** Docker does not keep a container from addresses of your own network. On Linux 6.7 or newer the tool can connect to port 443 only; on older kernels it could reach other ports too. If that matters, block the
network `openlog_reviewer` in the server's firewall. Priority for disks works only with I/O schedulers that know it.

### Several organizations

The reviewer works with the account of whoever signed in on the server. So that nobody's findings are reviewed with another person's account by accident, an organization can choose it only when it is the only one of an installation
where nobody can sign up. Otherwise an operator allows it for each organization in the [operator console](saas.md), or in the mobile app under **Security → Settings**.

### On Kubernetes, or on another machine

In the Helm chart it is off. Switch it on, and sign in through `kubectl`:

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set reviewer.enabled=true
kubectl exec -it deploy/openlog-reviewer -- openlog-reviewer sign-in
```

To run it on a machine beside openlog, start the same image there with the address of openlog and the value of `OPENLOG_REVIEWER_TOKEN` from openlog's `.env`. Use HTTPS, because findings go over that connection:

```sh
docker run -d --name openlog-reviewer --read-only --tmpfs /tmp:mode=1777 --cap-drop ALL --security-opt no-new-privileges --memory 768m \
  -v reviewer-state:/var/lib/openlog-reviewer -e OPENLOG_REVIEWER_TOKEN -e OPENLOG_REVIEWER_API_URL=https://apm.resoft.org \
  --entrypoint /usr/local/bin/openlog-reviewer ghcr.io/onuragtas/openlog:latest
```

### Another tool than Claude Code

`OPENLOG_REVIEWER_TOOL=command` starts a program of your own for each review, for example one that asks a local model. It talks to openlog through lines of JSON ([contract](../contracts/security-review.md#_12-the-protocol-for-any-command)).
Build an image that begins `FROM ghcr.io/onuragtas/openlog` and has your program in it, or mount the program, and name it in `OPENLOG_REVIEWER_COMMAND`. Ports other than 443 go into `OPENLOG_REVIEWER_PORTS`.

### Problems with the reviewer

| What openlog says | What to do |
|---|---|
| No reviewer is connected | `docker compose -p openlog ps openlog-reviewer`: start it, or run the installer again |
| Nobody is signed in | Run the sign-in |
| Claude Code could not be installed | The container needs HTTPS to `downloads.claude.ai` and 700 MB of disk. Its log says what went wrong |
| The tool has reached its usage limit | Wait, or use an API key |
| The tool failed | Look at the log of `openlog-reviewer` |
| The server was too busy | No review starts while the server is under pressure; after an hour it is given up. See `OPENLOG_REVIEWER_MAX_*_PRESSURE` in [config.md](../contracts/config.md) |
