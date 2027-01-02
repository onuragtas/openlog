# Write a rule

A rule watches for something in the logs of your hosts and opens a finding when it happens. openlog brings many rules. This page is about writing one of your own, for instance for a line your own program writes. You need no special
language for it, and you see what the rule does before you save it.

You need the admin or owner role, and hosts that send their system log:

```yaml
# /etc/openlog-infra-agent/config.yaml
logs:
  journald:
    enabled: true
```

Rules read the system log only. What containers and applications print into files of their own is not in it.

## Start

Open **Security → Rules → New rule**, in the web console or in the mobile app. Choose what to start from:

- **From a line in the log.** The easiest way. Search for a line, click it, and openlog fills in the program, the text to look for and the values in it, such as the user and the address.
- **A template**, such as "Many failures and then a success".
- **Empty rule.**

Or open a built-in rule and choose **Copy as my own rule**. Switch the built-in one off if you do not want both.

The page has three steps. You can go back and forth; nothing is lost.

## 1. What should be noticed

**Where to look** is the log of a program, such as SSH, `sudo` or your own. With the [security sensor](security-sensor.md) it can also be started programs, connections or changed files.

Conditions compare one thing with one or more values:

| Group | It matches when |
|---|---|
| All of these | every condition is true |
| At least one of these | one of them is true |
| Except when | none of them is true |

At least one condition has to be about the text of the line, with 4 letters or more. Otherwise openlog would have to read every line of every host.

Two switches make a rule quieter:

- **Only when it happens several times**, for instance at least 5 times within 10 minutes with the same address. It can also count other events that come first: failed logins before a successful one.
- **Only what is new on a host.** openlog learns for some days what is normal and says nothing. Then it reports what it has not seen before.

## 2. What the finding says

Give the rule a name and say how bad it is. Then take values out of the line: select the part that changes, for instance a customer number, and give it a name. On a keyboard, hold Shift and use the arrow keys; on a phone, select the
text. Addresses and users are offered by themselves.

Click the name of a value to put it into the title: `Payment refused: {customer}`.

**One finding for each** says what belongs together. With `{customer}` there you get one finding per customer, and further lines only count up in it. Leave it empty for one finding per host.

## 3. Try it

openlog runs the rule over the logs you have stored, each time you change something. You see

- how many findings it would have made in the last hour, 24 hours or 7 days, and when,
- a finding as it will look, and the message your channel would get,
- the lines that match, with what was found in them marked, and a few that did not match, with the reason.

Nothing matched? That can be right, since the event may not have happened yet. Paste a line of your own to see whether it matches, and if not, which condition is in the way. "This would make about 200 findings a day" means the rule is too wide: add a condition or an exception.

Mark a line with **Should match** or **Should not match** to keep it as an example. Examples are saved with the rule, and a rule whose examples come out wrong cannot be saved. If you mark none, openlog keeps two of the lines it found. They are stored as they are in the log, without passwords and tokens.

Then **Create rule**. It applies from that moment on, not to older logs.

## Later

- The number under **Open findings** in the list of rules leads to the findings of that rule.
- If a rule opens too many findings, add an exception to it here. To accept a single finding, use the finding itself.
- The id of a rule is made from its name and never changes, because findings are kept by it.

## If you know Sigma

A rule is stored as [Sigma](https://sigmahq.io) in YAML. **Advanced: YAML** shows it, and you can change it there or paste one; the form follows. A rule that the form cannot show, one with conditions inside conditions, opens as YAML and keeps everything it has. Comments stay as long as
you change the rule as YAML; a change in the form writes it anew. What is supported is in the [contract](../contracts/security.md#_4-rules).
