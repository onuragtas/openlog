# Watch hosts for intruders

The security sensor tells you when somebody adds an SSH key, a sudo rule, a service or a cron job, when a shell is opened to the network, and when a program connects somewhere it never did before. It also tells you what is unsafe about the host as it is: a database open to the network without a password, root login over SSH, backups that stopped. It is an optional program next to the infra agent on
Linux hosts.

## Install it

You need openlog with PostgreSQL accounts, and `openlog-infra-agent` on the host. [Host identity](../operations/host-identity.md) must be `observe` (the default) or `enforce`.

```sh
curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install.sh |
  sudo sh -s -- --license-key YOUR_LICENSE_KEY --endpoint https://apm.resoft.org --with-security-agent
```

On hosts that have the infra agent from the tarball, set this in `/etc/openlog-infra-agent/config.yaml` and restart `openlog-infra-agent`:

```yaml
security_agent:
  mode: auto
```

Check it on the host:

```sh
sudo systemctl status openlog-security-agent
sudo openlog-security-agent -self-test
```

In openlog, the host appears under **Security → Sensors** within a minute. Findings are for admins and owners.

The pages of **Security** are in five groups, in the web console and in the app. **Findings** has the attacks, the accepted risks and the blocked addresses too. **Overview** has coverage, compliance and a report that you can print or save as a PDF. **Monitoring** has the sensors, the security log, outbound connections, program origin and e-mail senders. **Rules** has the rules and scans, custom checks, the scanner and learning. **Settings** is the fifth.

The rules about logins, `sudo` and accounts read the system log of the host, so the command above also lets the infra agent send the systemd journal. Add `--no-system-log` if you do not want that. On a host you set up
earlier: `sudo openlog-infra-agent -configure -system-log on`, then `sudo systemctl restart openlog-infra-agent`. A host with the sensor that sends no system log is a finding.

You install it once. From then on the infra agent updates it together with itself, and what a new version adds works without a further step. `security_agent.mode: manual` in `config.yaml` switches that off.

**Install it on a host you trust.** The files, services and keys on the host at that moment are taken as the normal state and not reported. How the host is set up is reported from the start, and so are four things that are wrong whenever they were made: a second root account, a library in `/etc/ld.so.preload`, a program that PAM starts, and a library pushed into a running program. Programs that no package owns are listed once, in a finding of low severity: look through the list.

## What it does on the host

It runs as its own user, reads and never writes, opens no port and takes no commands. It can read every file on the host, and it sends hashes, owners, modes and key fingerprints, never contents. Passwords in command lines are masked before they leave the host, as
far as they look like one.

Its budget is 2% of one CPU and 100 MB, and it reports when it goes over. In our tests it used 1.3% and 33 MB on a host with half a million files. Those tests ran in containers on arm64; on amd64 and on older kernels it is built but not tested yet, so try it on one host first. Files are watched on every kernel; processes and connections (TCP and UDP) need kernel 5.8 or newer.

## The first week

- **Right away:** changes of SSH keys, sudo, PAM, cron, services, setuid programs, accounts and login scripts, new programs that no package owns, logs that lost content, suspicious commands, a program that attaches to another one (to take passwords out of its memory), the account of a CI such as Jenkins running commands outside its workspace, and the sensor going silent. Upgrades with `apt` and `dnf` are recognized and raise nothing; files you or your configuration management write do.
- **After 7 days:** a connection to somewhere new and a new listening port are findings, by themselves. What the host did in its first week counts as normal. UDP has 7 days of its own from when the sensor first sees it, also after an update. **This is expected** in a finding allows it for this host or for all. Under **Security → Outbound connections** you can review what was learned and reject what is not right.
- **After 14 days:** programs that somebody who logged in had never run on this host. All new ones of a person are one finding of low severity, in the daily digest. What is known stands under **Security → Learning**.

## How the host is set up

A minute after it starts, and then every hour (what has to read much: every 6 hours), the sensor checks databases without a password, SSH, `sudo`, secrets in program arguments, replaced system programs, kernel modules, code written into containers, web shells, backups, services that keep
restarting, updates that wait for a restart, services that answer everybody (the Docker API, Prometheus, Ollama…), containers that lead to the host, and accounts. An ordinary Ubuntu or Debian reports nothing.

- What is wrong is a finding on the host's **Security** tab. It closes by itself after it was fixed, at the next check.
- **Setup checks** on the same tab shows which checks ran, and why one did not. A check that did not run does not mean that all is well.
- **Hardening** on the same tab is a score: how many of about 30 settings are right, and how to put the others right. Most are advice. They become a finding, one for the host, only when somebody switched off what the distribution comes with.
- To see it on the host, without sending anything: `sudo openlog-security-agent -checks`.

openlog also reports an operating system that gets no security updates any more, and one whose updates end within 90 days. That needs only the infra agent.

## Decoy files

Put a file where somebody who broke in would look, such as `/root/old-passwords.txt`, with nothing real in it. Name it in `/etc/openlog-security-agent/openlog-security-agent.env` and restart the sensor:

```sh
echo 'OPENLOG_SECURITY_DECOYS=/root/old-passwords.txt' | sudo tee -a /etc/openlog-security-agent/openlog-security-agent.env
sudo systemctl restart openlog-security-agent
```

When somebody opens it, you get a critical finding within about a minute. Leave the file out of your backups and virus scanners, because they open it too. The list is on the host and not in the console: the sensor takes no instructions from openlog.

## Files that matter on this host

Three more settings in the same file. After a change, restart the sensor.

```sh
# Every change of these files and directories is a finding.
OPENLOG_SECURITY_WATCH=/etc/hosts,/srv/shop/config.yml
# Only these programs may open the file. "jenkins" stands for the files that open every password kept in Jenkins.
OPENLOG_SECURITY_GUARD=jenkins,/srv/shop/key.pem=shop-api|restic
# The newest backup may be this old.
OPENLOG_SECURITY_BACKUP_HOURS=26
```

- Do not watch files that change with every release.
- If a backup program reads the files of Jenkins, name it: `jenkins=restic`. Otherwise every backup is a critical finding.

## Hosts behind a proxy

A host behind a CDN or proxy should be reached by its addresses only. Under **Security → Settings → Connections from the internet** you see what connected to your hosts in the last 24 hours. Write down who is expected, one on each line, and switch the alerts on:

```text
203.0.113.0/24
any 25
any 443 mail-1
```

The first line is a network of the proxy. The second expects everybody on port 25, the third everybody on port 443 of the host `mail-1`. Any other public address that connects to a host is then a finding, one for each program and port.

## Evidence

When the sensor sees something critical, such as a shell connected to the network, it writes down at once what runs, who is connected, who signed in and which files changed in temporary and web directories. You find it on the page of the finding, under **The host at that moment**, for 30 days.

Severe findings are sent to your alert channels at once, the rest in the daily digest ([how](../contracts/security.md)). You can look at what was learned and end the learning earlier under **Security → Learning** ([how](expected-logins.md)).

## When something changes on purpose

- **You reinstalled a host:** choose "Take current files as new baseline" on the sensors page, or every file is reported as changed.
- **You removed the sensor:** remove it on the sensors page too. Otherwise it is reported as silent, which is right as long as nobody says that it was on purpose.
- **A finding is expected:** acknowledge it, or accept the risk with a reason and a date.

## When it does not work

| You see | Do |
|---|---|
| The host does not appear | `journalctl -u openlog-security-agent`. "no host key": the infra agent has not started yet, or `host.identity` is `off` in its configuration |
| "refused the identity of this host: identity_off" | Switch host identity to `observe` on the Fleet page |
| "refused the identity of this host: key_mismatch" | Compare `openlog-infra-agent -identity` with the key that is waiting on the Fleet page, and approve it when they are equal |
| Degraded, "the kernel…" | The kernel is too old or refuses eBPF. Files are still watched |
| Finding after you used `strace` or `gdb` on a running service | openlog cannot know that it was you. Close it, or accept it for this program |
| "Outgoing UDP: …" under a sensor | This kernel shows UDP only in part or not at all; the text says what is missing. Everything else works. A newer kernel solves it |
| Degraded, "to stay within its CPU…" | The host starts very many programs. Up to twice the limit only the command lines of one program are no longer told apart; above it processes and connections are not seen for 5 minutes. Raise `OPENLOG_SECURITY_CPU_PERCENT`, or switch processes off with `OPENLOG_SECURITY_PROCESSES=false` |

Everything in detail: [the contract](../contracts/security-sensor.md).
