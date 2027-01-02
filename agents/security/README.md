# openlog-security-agent

Optional security sensor for Linux hosts. It reports to openlog when files that decide who can get in change (SSH keys, `sshd`, PAM, sudo, cron, systemd, preloaded libraries, setuid programs, accounts, login scripts, programs without a package), which programs are started and which connections they open over TCP and UDP, when a process attaches to another one, and what is unsafe about
how the host is set up (databases and services without a password, containers that lead to the host, SSH, sudo, backups, web shells...). At a critical moment it writes down what the host looks like. It also hashes the programs that systemd services run, so that openlog can tell whether they [come from your CI](../../docs/guide/program-origin.md). openlog compares with what it knew and opens findings.

- Reads and never writes, listens on nothing, takes no commands.
- Sends hashes, owners, modes and key fingerprints, never contents. Command lines are masked on the host.
- Signs every request with the host key of `openlog-infra-agent`, which has to run on the same host.
- Keeps events on the disk until openlog has confirmed them.
- Below 2% of one CPU and 100 MB; gives up volume before it goes over, and says so.

Install it with the [installer](../../scripts/install.sh): `--with-security-agent`. [Guide](../../docs/guide/security-sensor.md), [contract](../../docs/contracts/security-sensor.md).

## Develop

```sh
go test ./...                                    # everywhere
test/run.sh kernel                               # the eBPF programs in the Docker host's kernel
test/run.sh up                                   # a throwaway backend
test/run.sh scenarios debian:bookworm-slim       # harmless attacks, and how long each took to become a finding
test/run.sh upgrade debian:bookworm-slim         # an ordinary upgrade must raise nothing
test/run.sh posture debian:bookworm-slim         # a wrong setting and a decoy become findings, and the setting closes when it is put right
test/run.sh programs debian:12                   # what services run, compared with what a CI built
test/run.sh udp debian:bookworm-slim             # outgoing UDP: learned, then a finding, and what it costs under load
test/run.sh people debian:bookworm-slim          # attaching to a process, the account of a CI, a person's first program; and what of it is ordinary
test/run.sh down
test/checks.sh debian:12                         # the checks of the setup on a real installation: nothing at first, everything that is wrong, nothing again
```

`test/run.sh` explains what a container cannot show.

Apache-2.0.
