# Contract: Watching the watcher (D-185)

What openlog does so that its own protection does not fail or get switched off without anybody noticing, and the settings that go with the rules of
[security.md](security.md). Binding for `migrations/postgres/0156_security_operations.sql`.

## 1. Decoy SSH accounts

Name up to 20 accounts under **Security → Settings** that exist nowhere. Leave the name where only an intruder would read it: in an old
`~/.ssh/config`, in a script, in a note on the file server. A login attempt with it opens `openlog.ssh-decoy-account` (critical, sent at once), whether it failed or
not. Do not create the account on any host.

A name that scanners try anyway (`admin`, `backup`, `oracle`…) is refused, because it would report the noise of the internet.
Needs the system log of the hosts (§2).
