# Watch hosts for intruders

The security sensor tells you when somebody adds an SSH key, a sudo rule, a service or a cron job, when a shell is opened to the network, and when a program connects somewhere it never did before. It is an optional program next to the infra agent on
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

You install it once. From then on the infra agent updates it together with itself, and what a new version adds works without a further step. `security_agent.mode: manual` in `config.yaml` switches that off.

**Install it on a host you trust.** What is on the host at that moment is taken as the normal state and not reported.

## What it does on the host

It runs as its own user, reads and never writes, opens no port and takes no commands. It can read every file on the host, and it sends hashes, owners, modes and key fingerprints, never contents. Passwords in command lines are masked before they leave the host, as
far as they look like one.

Its budget is 2% of one CPU and 100 MB, and it reports when it goes over. In our tests it used 1.5% and 30 MB. Those tests ran in containers on arm64; on amd64 and on older kernels it is built but not tested yet, so try it on one host first. Files are watched on every kernel; processes and connections need kernel 5.8 or newer.

## The first week

- **Right away:** changes of SSH keys, sudo, PAM, cron, services and setuid programs, suspicious commands, and the sensor going silent. Upgrades with `apt` and `dnf` are recognized and raise nothing; files you or your configuration management write do.
- **After 7 days:** under **Security → Outbound connections** you find what your programs connected to. Allow what is right. Shells, interpreters and tools like `curl` are listed apart, because they connect to whatever they are told to.
- **Then** switch on "Alert on connections outside the allowlist". From then on a new destination is a finding.

Severe findings are sent to your alert channels at once, the rest in the daily digest ([how](../contracts/security.md)).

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
| Degraded, "to stay within its CPU…" | The host starts very many programs. Raise `OPENLOG_SECURITY_CPU_PERCENT`, or switch processes off with `OPENLOG_SECURITY_PROCESSES=false` |

Everything in detail: [the contract](../contracts/security-sensor.md).
