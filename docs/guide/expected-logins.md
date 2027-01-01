# Who logs in, and what you expect

openlog reports an SSH login from an address a host has not seen before, the first use of `sudo` by a user, and, with the [security sensor](security-sensor.md), connections outside an allowlist. To know what is new, these three first learn
what is normal. During that time, 7 days for each host, they report nothing. Everything else reports from the start: a login after repeated failures, with a password or from an address on a public list, a refused `sudo`, a new account.

This page shows how to see what was learned, how to end the learning early, and how to be told about every login you did not announce.

You need the admin or owner role, and hosts that send their system log. That is set in `/etc/openlog-infra-agent/config.yaml`:

```yaml
logs:
  journald:
    enabled: true
```

Without it nobody sees logins or `sudo` there. **Security → Learning** names the hosts that do not send one.

## See what was learned

**Security → Learning** shows for every rule whether it still learns, on how many hosts and until when. Below it is what it knows: who logged in from where to which host, who used `sudo` as whom, which programs connect where, with the first
and last time and how often.

Read that list before you rely on it. Somebody who was already inside is in it too.

- **Remove** what does not belong there. It is reported the next time it is seen, even while the host still learns.
- **Expected** makes it official, with a reason. See below.
- **End learning now** when the list is right. From then on everything new is reported. You can end it for a rule, a host or everything. A host you add later still learns for 7 days.

## Say what you expect

An expected login or use of `sudo` is never reported by these rules, whether it was learned or not. Add one under **Security → Learning → What you expect**, from a learned entry, or with **This is expected** on a finding, which also closes the finding.

| | What you can narrow |
|---|---|
| SSH login | user, address or network such as `192.0.2.0/24`, host |
| sudo | user, the user it runs as, the command, host |

Leave a field empty for "any". A command is written with its full path, and `*` stands for any text: `/usr/bin/apt-get *`. For configuration management such as Ansible, which runs a different command each time, leave the command empty and name its user and
host.

An entry can have an end, for a contractor or a migration. After it, the next login is reported.

Other rules still look at expected logins. One with a password, or from an address on a public list, is a finding as before.

### Import a list

**Import logins** takes lines of user, network and host, pasted or as a file:

```text
# user, network, host
ada, 192.0.2.0/24, web-1
deploy, 198.51.100.7, *
```

`*` is any. openlog first shows what it understood. If one line cannot be used, nothing is saved.

## Be told about everything else

**Strict mode**, on the same page, turns a rule around: it no longer learns what is normal but reports everything you did not mark as expected, from the moment you switch it on.

1. Add what you expect, by hand, from the learned entries or as a list.
2. Switch on **Strict mode** for "SSH login from a new source", "Unexpected use of sudo" or both.
3. Choose the severity. `sudo` is medium by itself and waits for the daily digest. Choose high to be told at once.

You get one finding a day for the same user, address or target user, and host. What happens again on that day is added to it. Days are counted in UTC.

## Choose what is sent at once

Under **Security → Settings → Sent at once** you choose the severity from which an event is sent within a minute: critical only, critical and high (the default), medium, or low. The rest waits for the daily digest.

While rules learn, the digest and the test message of a channel say which ones, and until when.

The mobile console shows all of this except the import and these settings, which are on the web.
