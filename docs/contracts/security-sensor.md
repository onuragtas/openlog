# Contract: Security sensor (D-163)

`openlog-security-agent` (`agents/security`, Apache-2.0) is an optional program for Linux hosts. It reports which files that decide who can get in have changed, which
programs are started and which connections they open. openlog compares, applies rules and opens [findings](security.md). How to install it is in
[the guide](../guide/security-sensor.md).

This file is binding for the events `openlog.security.*`, the tables `security_sensors`, `security_sensor_streams`, `security_file_*`, `security_outbound_*`,
`ingest_liveness` (`0115_security_sensor.sql`), `security_posture` (`0130_security_posture.sql`, `0158_security_host_watch.sql`), `0163_security_outbound_udp.sql` and `security_events` (`0107_security_sensor.sql`), and the API below `/api/v1/security/sensors`, `/events`, `/inbound` and
`/outbound`. Agent and backend share the event types: Go package `libs/release/sensorevent`.

## 1. What it is for, and what it is not

- It **only reads**. It listens on no port, takes no commands and blocks nothing. openlog cannot make it do anything.
- It sends **no contents**: of a file the hash, owner and mode, of an SSH key the fingerprint and its options, of the host's setup what is wrong with it (§10). Command lines are masked on the host by the
  same code as the infra agent's (`libs/release/mask`), which looks for the shape of a secret and cannot find one that looks like an ordinary word.
- The lists of listening ports, accounts and packages come from the infra agent ([inventory changes](api.md)). Of accounts the sensor reports what decides who becomes root (§4).
- Linux only. It needs `openlog-infra-agent` on the same host, whose host id, key, license key and endpoint it uses.

## 2. Privileges

It has its own user (`openlog-security`) and systemd unit, and four capabilities, because the infra agent's sandbox forbids this work and is not to be opened for it (D-148):

| Capability | For |
|---|---|
| `CAP_DAC_READ_SEARCH` | reading `sudoers`, crontabs and `authorized_keys`, whoever owns them; the infra agent's key |
| `CAP_SYS_PTRACE` | which program another user's process runs, and whether its input is a network connection |
| `CAP_BPF`, `CAP_PERFMON` | loading the programs of §5 |

Everything is mounted read-only but its own state directory; the sandbox puts nothing readable in the place of `/etc/shadow` and `/etc/gshadow`, and the program does not open them (§4); binding a port is refused where systemd can (249 or newer). It is
**not** harmless to break into: who controls it can read every other file of the host. What it starts (`rpm`, `systemctl show`) gets none of its capabilities.

`PrivateTmp` is off on purpose: the host's `/tmp` and `/dev/shm` are where a setuid copy of a shell is put.

## 3. Events and delivery

Events are OTLP log records on `POST /v1/logs` with `event.name` `openlog.security.<kind>`, `openlog.security.event_id` and the event as JSON in the body.

| Kind | When |
|---|---|
| `status` | every 60 seconds and when something about the sensor changes: version, what it watches, lost events, queue, CPU and memory. It goes past the queue |
| `files` | complete reports of every category at the start and every 6 hours; changes at once |
| `process`, `connection`, `datagram` | a `datagram` is a `connection` over UDP (`protocol` is `udp`; without it TCP). The first of several equal ones at once; the others of the next 5 minutes as one event with a `count` |
| `attach` | a process attached to another one or got at its memory (§5). Folded like the line above |
| `posture` | the result of one check of §10: when it changed, and every 6 hours |
| `decoy` | a decoy file was opened (§10); at most one a minute and file |
| `notice` | something the sensor itself could judge: a guarded file was opened, a log got smaller, a kernel module from outside was loaded (§10) |
| `inbound` | who connected from the internet, summed up every 5 minutes for each program and port (§5) |
| `evidence` | what the host looked like at a critical moment (§11) |
| `programs` | which programs the host's services run, with their hashes ([program-origin.md](program-origin.md) §3): when that changes, and every hour |

**Every request is signed** with the host's key as [host-identity.md](host-identity.md) §2 describes. Ingest takes these events only from a proven host, in every mode: unsigned
ones are refused with `403` and the reason in `Openlog-Host-Identity-Refused`. With host identities switched `off` the reason is `identity_off`; the sensor then keeps its
events and tries again. The processor checks the proof once more and never turns such an event into a log line.

**Nothing is lost on the way.** Events are written to the disk (`/var/lib/openlog-security-agent/queue`, 64 MiB) and synced before they are sent, and deleted when ingest has answered `200`,
which it does after Kafka has them. Between an event and the disk lies at most about a second. When the queue is full the oldest process and connection events go first and file reports last; what was dropped is
counted, reported and is the finding `openlog.sensor-events-lost`.

## 4. Files

| Category | What is read |
|---|---|
| `sshd` | `/etc/ssh/sshd_config`, `sshd_config.d`, `sshrc` |
| `pam` | `/etc/pam.conf`, `/etc/pam.d`, the PAM modules |
| `sudoers` | `/etc/sudoers`, `sudoers.d`, `sudo.conf`, `doas.conf` |
| `cron` | `/etc/crontab`, `anacrontab`, `/etc/cron.*`, `/var/spool/cron` |
| `systemd` | units and generators in `/etc`, `/usr/lib` and `/usr/local/lib`, and units of users. Not `/run`, which is written anew at every boot |
| `preload` | `/etc/ld.so.preload`, `ld.so.conf`, `ld.so.conf.d` |
| `authorized_keys` | of every user, and wherever `AuthorizedKeysFile` points |
| `suid` | programs with the setuid or setgid bit |
| `accounts` | `/etc/passwd` and `/etc/group`: names, ids, whether there is a login shell, whether the password field is empty, and the members of groups that can become root. Of `/etc/shadow` and `/etc/gshadow` owner, mode and that they were written |
| `profile` | `/etc/profile`, `profile.d`, the start files of bash, zsh and csh in `/etc` and of root, `/etc/environment`, `rc.local`, `init.d`, `update-motd.d` |
| `watched` | the files and directories of `OPENLOG_SECURITY_WATCH` (§8) |
| `programs` | programs in `/usr/bin`, `/usr/sbin`, `/usr/local/bin`, `/usr/local/sbin` (and `/bin`, `/sbin`) that no package owns |

- **Reading everything again is the truth.** Every minute (setuid programs: 30 seconds) every file is read and hashed anew; times and sizes are not trusted. Change notifications (inotify) only start the
  next pass earlier, so one that is missed delays a change and never loses it.
- **openlog compares, not the host.** It keeps what it knows of each host's files. Deleting the sensor's memory makes it send a complete report, and everything that is different in it is reported.
- **The first complete report is a baseline** and raises nothing, however suspicious it is. Install the sensor on a host you trust.
- **Setuid programs** are looked for in the directories of programs, in `/tmp`, `/var/tmp`, `/dev/shm`, `/opt`, `/srv`, `/var/www`, `/root` and `/home` every 30 seconds (30 000 entries, in that order), and on every local
  file system in a walk that starts once an hour. That walk uses what the rest of the sensor leaves of the budget, at most 0.7% of a CPU, so it takes longer on a host with millions of files; only the first one, which the baseline needs, runs in one go with about 8%. One that is created elsewhere in between is reported when it is run (`openlog.sensor-setuid-run`). Container file systems are left out, and file systems mounted `nosuid`.
- **What a package shipped is no finding.** A file whose content is what `dpkg` or `rpm` recorded is stored silently. `rpm` also records owner and mode. `dpkg` does not: there a setuid bit counts as shipped only when it was set
  within two minutes of the installation, and never on a shell, an interpreter or a similar tool. A service that is switched on is as good as the unit it links to. While a package manager runs, a change
  it does not explain is held back for at most 3 minutes, because its database is written after the files.

- **Who changed the accounts.** The hashes of passwords never leave the host, because the sensor never reads them: of `/etc/shadow` it looks at the inode, as process 1 sees it. A change is `by hand` when none of the tools for accounts (`useradd`, `usermod`, `passwd`,
  `gpasswd`, `vipw`, `systemd-sysusers`…) was started on the host in the 10 minutes before (`vipw`: 2 hours). What changed while the sensor was starting is `unknown`, and is reported only for groups. That the password of an account is empty **in `/etc/shadow`** is therefore not known; only an empty
  field in `/etc/passwd` is.
- **Programs without a package.** What is there at the first look is one finding of low severity, `openlog.sensor-program-baseline`, with the list, to be looked at once. New ones are findings. One that only changed is none: that is what a release does in `/usr/local/bin`. Links that `update-alternatives`
  makes, and links to programs of a package, are left out. Without `dpkg` or `rpm` nothing is reported. A file is hashed again when its inode changed, and not every minute; the same goes for `watched`. Both are looked at every 30 seconds.

What this cannot see: a program of a package that is replaced, for the packages the check `packages` (§10) does not cover; a change that is made and undone between two passes without a notification; a root user who also changes the package database, so that a file of theirs looks shipped.

## 5. Processes and connections

eBPF programs on the tracepoints `sched_process_exec` and `inet_sock_set_state` report every program that is started and every outgoing TCP connection attempt; others at `udp_sendmsg` report outgoing UDP. They are assembled in Go, without clang, and read kernel structures at
offsets taken from the running kernel's type description.

**eBPF and not audit:** audit has one rule set and one reader per machine. Rules of our own would change what an `auditd` that is already there records, and an execve rule costs every system call of every process. The sensor
neither reads nor changes audit's rules, and works the same whether `auditd` runs or not.

- Needs kernel 5.8 or newer with BTF (`/sys/kernel/btf/vmlinux`) and no lockdown. Without them files are still watched, and the sensor is shown as degraded (`openlog.sensor-degraded`) with the reason.
- Of a process: program, masked command line, parent, user, who logged in at the start of the session, whether it has the setuid bit, has no file, talks to the network with its input or output, became root without a way to, runs in a container, the directory it was started in (masked like the command line, at most 512 bytes), and in a login session what started it: a person, a job of cron, or a package manager.
  The last one is what the way up through its parents comes to first: `sshd`, `login` or `tmux`, `cron` or `systemd`, `apt`, `dpkg` or `dnf`. When the way is broken it is empty.
- A process that ends within about a millisecond is reported with what the kernel said about it; its parent's path, its sockets and its directory may be missing.
- `Image` of a script is its interpreter, as the kernel sees it; the script is in the command line.
- Connections to the host itself are left out.
- **Outgoing UDP** is reported when a datagram is handed over to be sent, and never for a mere `connect()`: Go and glibc connect a UDP socket to port 53 or 9 of every address of a name, only to learn the route, and close it. Multicast and broadcast are left out.
  The kernel remembers what was reported, so each further datagram costs one look into a map there and nothing in the sensor. A destination still in use is reported again after an hour; `count` is therefore not the number of datagrams.
  - **Answers are not connections.** When a datagram arrives on a port that the program chose itself (DNS, NTP, a game server), what the same process then sends to that address and port is an answer and not reported.
  - **Kernels.** With BTF tracing (`fentry`: amd64 from 5.8 on, arm64 from about 6.4 on) as described. Elsewhere a kprobe sees what is sent and nobody sees what is received, so UDP from any port that the program chose itself is left out, and the status says so
    (`udp_reason`). Where neither works, `udp` is missing in the status with the reason; TCP goes on and the sensor does not count as degraded.
  - **Not seen:** a program that an outside address spoke to first on a port it chose, and that then sends its data there; of one process more than 60 new destinations in 5 minutes; raw sockets, and programs that write packets past the kernel. A server that was answering when the sensor
    started, or that answers from another process or port than it was asked on (TFTP), can be reported once.
- **Attaching to another process** (`PTRACE_ATTACH`, `PTRACE_SEIZE`, `process_vm_readv`, `process_vm_writev`) is seen where the kernel decides about it, at `security_ptrace_access_check`, and reported when it was allowed. The kernel itself leaves out a process that traces what was started up to four generations below it
  (`strace prog`, `gdb prog`), whoever only reads `/proc` like `ps`, and `pidfd_getfd`, which takes an open file and no memory. The same two processes are reported again after an hour. Reading `/proc` costs about 0.07 µs more per look.
  - **Kernels.** With `fexit` as described. Elsewhere a kprobe sees the question and not the answer, so attempts that were refused are reported as well, and the status says so (`attach_reason`). Where neither works, `attach` is missing in the status with the reason; the rest goes on and the sensor does not count as degraded.
  - **Not seen:** reading `/proc/PID/mem` as a file, which the kernel does not tell apart from harmless files of `/proc`; a program that is started under a tracer from the beginning; what a root user does to the kernel.
- **Connections from the internet** are counted in the kernel by address and port, when a TCP connection was accepted; no packet and no payload is looked at. Every 5 minutes they become one event for each program and port, with at most 500 addresses (of IPv6 the /64). When there are more, those that
  came least often are kept: a proxy comes all the time, and who goes around it does not. In the kernel there is room for 8192 pairs of address and port between two looks (20 seconds). Private addresses are left out. Of a container the port is the one inside it.
- **Kernel modules** that are unsigned or not part of the kernel are reported the moment they are loaded, unless a package, or DKMS from one, brought them.
- **Guarded files** (§8) are watched at `security_file_open`. This program is loaded only when files are named. Where the kernel does not allow it (arm64 before 6.0), only programs whose command line has the name of the file are noticed.
- **The name a program asked for is not reported.** The kernel sees a name only in the packets or buffers of a DNS query, which are somebody else's payload, and the resolver's own record of it (`resolvectl monitor`, systemd-resolved's cache) is open to root only, which the sensor is not.

**Budget.** Below 2% of one CPU (averaged over a minute) and 100 MB. When it goes over, it first stops telling command lines of the same program apart, and only above twice the limit, or over the memory, it switches the eBPF programs off for 5 minutes: a little over is no reason to be blind. Files are never given up. Either is
the finding `openlog.sensor-degraded`. Not more than 1200 different events a minute are sent; the rest is counted (`shed`) and is the same finding, because somebody may hide in the noise. Events that tell most (§6: no file, network input, became root, setuid) are never shed.

## 6. What openlog does with it

`openlog-alert` reads the events of an organization every 10 seconds by the time they were **stored**, so what waited in a queue for days is found like any other. Reading twice changes nothing. Metric: `openlog_security_sensor_runs_total`.

Rules are [Sigma rules](security.md#4-rules) with a `logsource.category`:

| Category | Fields |
|---|---|
| `process_creation` | `Image`, `CommandLine`, `ParentImage`, `User`, `LogonUser`, `Tool` (`shell`, `interpreter`, `download`), `Root`, `Setuid`, `SetuidKnown`, `Deleted`, `Socket`, `Gained`, `Container`, `CurrentDirectory`, `StartedBy` (`person`, `job`, `package`; empty without a login or when it is not known), `NewProgram`, `BuildAccount` (the CI whose account it is), `OutsideWorkspace` |
| `network_connection` | `Image`, `User`, `DestinationIp`, `DestinationPort`, `Protocol` (`tcp`, `udp`), `DestinationService` (`443`, `443/udp`), `DestinationScope` (`internal`, `external`), `Destination`, `Tool`, `Container`, `Allowed`, `Listed` (`c2`, `hijacked` or `tor` for an address on a public list; [security.md](security.md) §13) |
| `file_event` | `TargetFilename`, `FileCategory`, `Change` (`added`, `modified`, `removed`, `key_added`, `key_changed`, `key_removed`, `account_shell`, `account_group`, `baseline`, `many`), `Detail` (of `account_group` the group), `Package`, `Owner`, `Mode`, `User`, `Account`, `Tool` (of `accounts`: the tool that ran, `none` or `unknown`) |
| `process_access` | `SourceImage`, `TargetImage`, `SourceUser`, `TargetUser`, `LogonUser`, `CommandLine`, `SameImage`, `SameUser`, `SameSession`, `Container`, `TargetContainer`; built-in rules only |
| `inbound_connection` | `Image`, `Port`, `Container`; built-in rules only |
| `host_state` | `State`, `Reason`, `Detail`; built-in rules only |
| `posture` | `Check`, `State`, `Object`, `Reason`; built-in rules only (§10) |

Your own rules of `network_connection` see UDP only when they test `Protocol`; the others mean TCP, as before.

Yes and no are `'true'` and `'false'`. `extract`, `learn` and `correlate` are not available, a text of 4 characters is not needed, and samples are written as `event: {Image: /bin/sh, …}`.

| Built-in rule | ATT&CK | Severity |
|---|---|---|
| `openlog.sensor-ssh-key` key added, or its options changed | T1098.004 | high |
| `openlog.sensor-sudoers`, `openlog.sensor-sshd-config` | T1548.003, T1556 | high |
| `openlog.sensor-pam` | T1556.003 | critical |
| `openlog.sensor-cron`, `openlog.sensor-systemd-unit` | T1053.003, T1543.002 | high |
| `openlog.sensor-preload` | T1574.006 | critical |
| `openlog.sensor-setuid-file`, `openlog.sensor-setuid-run` | T1548.001 | critical |
| `openlog.sensor-reverse-shell` shell whose input is a network connection | T1059.004 | critical |
| `openlog.sensor-suspicious-command` | T1059.004, T1105, T1027 | critical |
| `openlog.sensor-web-account-shell` the account of a web server started a shell, a download tool or an interpreter without a login | T1505.003, T1059.004 | critical |
| `openlog.sensor-database-shell` a database server itself started a shell | T1059.004, T1190 | critical |
| `openlog.sensor-log-tampering` a program clears a system log, or stops logging or an agent, whoever runs it | T1070.002, T1562.001 | critical |
| `openlog.sensor-crypto-miner` crypto miner | T1496 | critical |
| `openlog.sensor-defences-off` firewall, SELinux or AppArmor turned off | T1562.004 | high |
| `openlog.sensor-history-cleared` shell history deleted or turned off | T1070.003 | high |
| `openlog.sensor-service-download` a service, not a person or cron, starts curl, wget or netcat on the host | T1105 | medium |
| `openlog.sensor-ptrace` a program attached to a process it did not start | T1003.007, T1055.008 | high |
| `openlog.sensor-ci-account-command` the account of a CI runs curl, wget, netcat, Python, Perl or an interactive shell outside its workspace | T1059.004, T1105, T1677 | high |
| `openlog.sensor-new-program` somebody ran a program they had never run on this host | T1078, T1059 | low |
| `openlog.sensor-fileless` program without a file | T1620 | critical |
| `openlog.sensor-privilege-gain` root without sudo, su or setuid | T1068 | critical |
| `openlog.sensor-temp-program` program in `/tmp`, `/dev/shm` | T1059, T1036.005 | medium |
| `openlog.sensor-shell-connection` a shell itself connects to the internet | T1059.004, T1095 | critical |
| `openlog.sensor-outbound` not on the allowlist and not learned | T1071, T1041 | high |
| `openlog.sensor-listed-connection` connection to a server that controls malware, or to a criminal network (for the latter not DNS over UDP: a resolver asks whom it is told to ask) | T1071 | critical |
| `openlog.sensor-account-file` accounts written by hand | T1136.001, T1098 | high |
| `openlog.sensor-account-group`, `openlog.sensor-account-shell` a member of a group that can become root, and a shell for an account that had none, neither given by a tool: those are in the log (`openlog.privileged-group`, `openlog.account-shell`) | T1098 | high |
| `openlog.sensor-profile` | T1546.004, T1037.004 | medium |
| `openlog.sensor-watched-file` | T1565.001 | high |
| `openlog.sensor-program-system`, `-program-local`, `-program-baseline` | T1036.005, T1554 | high, medium, low |
| `openlog.sensor-log-shrunk` a record of logins, a system log or root's history lost content without a rotation | T1070.002 | high |
| `openlog.sensor-module-loaded` | T1547.006 | high |
| `openlog.sensor-inbound` off until switched on | T1190 | medium |
| `openlog.sensor-silent` | T1562.001 | high, sent at once |
| `openlog.sensor-degraded`, `openlog.sensor-events-lost` | T1562.001, T1562.006 | medium |
| `openlog.host-silent`, `openlog.host-identity-mismatch`, `openlog.host-key-pending` | T1562.001, T1565.002, T1036 | medium (high and at once for a host without a sensor that is known for a week), medium, high (sent at once) |
| `openlog.host-no-system-log` the sensor reports and no system log arrives ([security-operations.md](security-operations.md) §2) | T1562.006 | high, sent at once |
| `openlog.host-new-port` a program listens where other machines can reach it ([security-operations.md](security-operations.md) §7) | T1571 | high, sent at once |
| `openlog.machine-new` a machine without an agent on a known network, off until switched on ([discovery.md](discovery.md) §5) | T1200 | medium |

More than 50 unexplained changes of one category in one report are 50 findings and one that says how many there were.

**Silence.** Ingest writes down directly in PostgreSQL when it heard from a sensor and since when it has been listening (`ingest_liveness`), so a slow pipeline is not mistaken for a silent host. A sensor is silent after 3.5 minutes, a host that signs after
15 minutes, if an ingest process was listening all that time. The finding closes by itself when it reports again. Somebody with root can stop the sensor; they cannot keep that secret.

**Outbound allowlist.** For 7 days after the sensor first reported connections, a host's destinations are only collected. Then they count as allowed and are shown for review ([security-operations.md](security-operations.md) §8); with `learned_counts: false` they are only proposed, and nothing is allowed until an administrator says so. Shells, interpreters (Python, PHP, Node.js, Java…) and download tools (curl, wget, nc,
ssh…) connect to whatever they are told to: they are listed for a decision one by one and never proposed. Internal addresses (RFC 1918, 100.64.0.0/10, link-local, ULA) are one destination, `internal`, and never a finding of this rule. A program with more than 5 addresses on one port is
proposed for any address on that port. An IPv6 address stands for its /64. `openlog.sensor-outbound` fires only for hosts that have learned. A person can end the learning earlier ([security.md](security.md) §4.1); a connection is judged by the time it was opened, so one from before the end that arrives later is not reported.

**UDP** is a destination of its own, `203.0.113.7:443/udp`, next to TCP on the same port. A host learns it for 7 days from when its sensor first saw UDP, whatever it had learned before, so an update raises nothing. In the allowlist an entry without `protocol` covers TCP and UDP, as do all
entries from before; `protocol: udp` covers UDP alone and comes first when both say something. Because peers pick their ports by chance:

- ports from 32768 on count as one, and a program that used more than 5 ports while learning may send anywhere;
- of a program's new destinations (address and port), 5 in 30 days are findings of their own; "many addresses:any/udp" stands for the rest;
- of one program on a host 200 destinations are kept. Further ones are one entry, any address on any port.

An openlog that does not know the kind `datagram` keeps these events and makes nothing of them.

**Attaching.** Not reported by `openlog.sensor-ptrace`, besides what the sensor leaves out (§5): `systemd-coredump` and other handlers of crashes, container runtimes, CRIU and openlog's own programs, each only from a directory for installed programs; a program that attaches to another process of the same program and user; and a
debugger (gdb, strace, dlv, py-spy…) used on something from the same login session, unless that holds passwords or keys, such as `sshd`, `sudo` or `ssh-agent`. An administrator who looks at a running service with strace is a finding: nothing tells them from somebody else.

**First program of a person.** A host learns for 14 days, from when its sensor first says who started a program, so an update raises nothing. After that a program that the person who logged in had never run on this host is new, also when they ran it with `sudo`.

- Everything new of one person on one host is **one finding**, of low severity, which comes with the daily digest. It is no part of an attack ([security.md](security.md) §14), because it would be one with every other finding about that person.
- A program is its path without numbers, hashes and UUIDs, so a new version is the same program. Left out are jobs of cron, what a package manager starts, containers, accounts of a CI, and programs in `/run` and in `/tmp`, `/var/tmp` and `/dev/shm`, which `openlog.sensor-temp-program` reports.
- Of one person on a host 500 programs are kept. Who runs more is remembered as running any program, and not reported any more. What was not run for 180 days is forgotten.
- What is known is on the learning page and can be removed there ([security.md](security.md) §4.1). An account that several people share is one person.

**Accounts of a CI** are known by their name: `jenkins`, `gitlab-runner`, `actions-runner`, `github-runner`, `buildkite-agent`, `teamcity` and close variants. `OutsideWorkspace` is true when no part of the directory is one in which that CI builds: `workspace` for Jenkins, `builds` for GitLab, `_work` or `actions-runner` for GitHub,
`builds` or `buildkite-agent` for Buildkite, `work` or `buildAgent` for TeamCity. The home of Jenkins is outside on purpose: what somebody runs in the script console starts there. Who gives such a directory to their own command (`cd` into a workspace first) is not seen, and neither is a program that ended before its directory could be read, or a CI that runs in a container, whose accounts the host does not know.

An older sensor does not send any of this: the three rules stay silent there and count as not watching on the coverage page. An older server keeps events of the kind `attach` and makes nothing of them.

**Inbound.** Nothing is a finding until an administrator switches the alerts on (Security → Settings) and says who is expected, such as the networks of a CDN: openlog cannot know which hosts are meant to be public. An entry is `ADDRESS [PORT] [HOST]`, with `any` for every address; at most 500. All unexpected
addresses of one program and port are one finding. The settings page shows what connected in the last 24 hours and what of it is not expected.

## 7. API

Permissions and audit are those of [findings](security.md#3-permissions). Audit log: `security.sensor.forget`, `.reset_baseline`, `security.outbound.allow`, `.reject`, `.delete`, `.alerts`, `security.inbound.update`, `security.finding.evidence`.

| Endpoint | What |
|---|---|
| `GET /security/sensors`, `GET /security/sensors/{host_id}` | sensors; one of them with its files and `checks`, the results of §10 |
| `DELETE /security/sensors/{host_id}` | forget a sensor that was uninstalled on purpose; otherwise it stays silent forever |
| `POST /security/sensors/{host_id}/baseline` | the next complete report is the new state, for a host that was reinstalled |
| `GET /security/events?host_id=` | processes and connections, kept for 30 days |
| `GET /security/outbound`, `POST …/rules`, `DELETE …/rules/{id}`, `PUT …/alerts` | allowlist |
| `GET`, `PUT /security/inbound` | who is expected to connect from the internet, whether anybody else is a finding, and what connected in the last 24 hours |
| `GET /security/findings/{id}/evidence` | the packages of §11 that were taken around the times of a finding |

## 8. Installation, updates and settings

`.deb`, `.rpm` and a tarball are built, listed in the signed release manifest (component `security-agent`) and verified like those of the eBPF profiler ([ebpf-profiler.md](ebpf-profiler.md)):

- `install.sh --with-security-agent` installs the package. Never without that flag. It also switches the systemd journal on for the infra agent, which the rules about logins and sudo read; `--no-system-log` refuses ([security-operations.md](security-operations.md) §2).
- **It updates itself.** Where a sensor is installed, by whatever means, the infra agent keeps it at its own version: it downloads the signed release, and the privileged step of its next start verifies it again, switches to it and restarts the sensor. Rules and checks of a new version are active at once.
  A package's files stay as they are; newer versions are put next to them (`versions/<v>`), and the unit of the newest one goes to `/etc/systemd/system`. A version that does not start, or does not stay up for `health_check_after` (2 minutes), is replaced by the one before it, or by the packaged one, and is not tried again.
- `security_agent.mode` in the infra agent's configuration: `update` (default) does the above and never installs a sensor by itself; `auto` also installs it where there is none; `manual` leaves it alone; `off` goes back to the packaged version, or removes what the agent installed. The fleet page does not control it yet.

| Variable (`/etc/openlog-security-agent/openlog-security-agent.env`) | Default |
|---|---|
| `OPENLOG_ENDPOINT`, `OPENLOG_LICENSE_KEY` | those of `/etc/openlog-infra-agent/config.yaml` (`OPENLOG_INFRA_CONFIG`) |
| `OPENLOG_SECURITY_PROCESSES`, `OPENLOG_SECURITY_CONNECTIONS` (TCP and UDP) | `true` |
| `OPENLOG_SECURITY_CHECKS` the checks of §10 | `true` |
| `OPENLOG_SECURITY_DECOYS` decoy files (§10), absolute paths separated by commas, at most 50 | none |
| `OPENLOG_SECURITY_WATCH` files and directories of which every change is a finding, separated by commas, at most 100 | none |
| `OPENLOG_SECURITY_GUARD` files only some programs may open, separated by commas, at most 100: `/file=program\|program`, with a name or a path for a program, or the preset `jenkins` (`master.key`, `hudson.util.Secret` and `credentials.xml`, for `java` only, where packages, the image and Docker volumes have them), `jenkins:/directory`, `jenkins=restic` | none |
| `OPENLOG_SECURITY_BACKUP_HOURS` the newest backup may be this old | none: judged by how often backups came |
| `OPENLOG_SECURITY_PROGRAMS` | `true`; `false`: do not report which programs the services run |
| `OPENLOG_SECURITY_QUEUE_MB` | `64` |
| `OPENLOG_SECURITY_CPU_PERCENT` | `2` |
| `OPENLOG_STATE_DIR`, `OPENLOG_IDENTITY_DIR`, `OPENLOG_INFRA_RUNTIME_DIR`, `OPENLOG_LOG_LEVEL` | `/var/lib/openlog-security-agent`, `/var/lib/openlog-infra-agent/identity`, `/run/openlog-infra-agent`, `info` |

`openlog-security-agent -self-test` says which key it signs with and what this kernel allows. `-checks` runs the checks of §10 once and prints what would be reported; nothing is sent.

## 9. What was tested, and what was not

`agents/security/test/run.sh` repeats all of it in throwaway containers against a real PostgreSQL, Kafka, ClickHouse and openlog. Last run on 2027-01-01 (arm64, kernel 7.3):

| Test | Debian 12 | Ubuntu 24.04 | Rocky Linux 9 |
|---|---|---|---|
| 21 harmless attacks, each a finding within 60 s | 8–54 s | 9–31 s | 9–36 s |
| an account added by hand, and by `useradd` | a finding, and none | the same | the same |
| evidence of the shell on a connection | arrived | arrived | arrived |
| sensor's memory deleted while a file was added | found | found | found |
| sensor stopped → `openlog.sensor-silent` (limit 5 min) | 205 s | 211 s | 211 s |
| ordinary upgrade, reinstallation and new packages | no finding | no finding | no finding |
| openlog not reachable, sensor killed in between | nothing lost | | |
| 280 programs a second for 5 minutes | 1.1% of a CPU, 43 MB | | |
| this sensor with an older server, which knows 13 of the attacks | each a finding within 60 s | | |
| the package under systemd, with the sandbox of §2 | runs, sees both kinds | | runs, sees both kinds |

**Budget on a full host.** 73 minutes as the packaged service, with everything switched on, on a host with Docker, 9 containers, three databases, 530 000 files, 40 programs of 41 MB without a package and 10 program starts a second: 1.25% of a CPU on average after the first 3 minutes, 1.7% in the highest
minute, 1.4% during the hourly walk, and at most 33 MB. The first 2 minutes took 9%, which is what the first walk is allowed (§4). In an earlier run the minute after the start was 2.1%, and the sensor said so; the first hashing of programs has counted as a part of the start since.

**UDP** (`run.sh udp` and `run.sh kernel` with `COST=1`, 2027-01-02, Debian 12, arm64, kernel 7.3). A new destination was a finding after 7 s, `connect()` alone was not reported, and a host that had learned TCP long ago raised nothing. Under 585 000 datagrams a second to one place, 89 000 answers a second of a
server to ever new clients and a program with 1000 new addresses a second, all for 5 minutes, the sensor used 0.1% of a CPU and 27 MB, lost and shed nothing, and sent 64 events. The sending program pays in the kernel: about 0.1 µs for a datagram and 0.45 µs for a question with its answer, where
the same took 0.75 and 2.4 µs without the sensor; with a kprobe 0.2 to 0.25 µs for a datagram. Both ways to attach were tested, also with the capabilities of §2 alone.

**Attaching, people and a CI** (`run.sh people` and `run.sh kernel`, 2027-01-02, arm64, kernel 7.3): on Debian 12 and Rocky Linux 9 a program that attached to sshd, a command of the account `jenkins` in its home and three new programs of a person were one finding each after 4 to 10 s. `strace -f` of a program, `ps`, the same command in
the workspace, a job of cron and a known program were none. In the kernel `PTRACE_ATTACH`, `PTRACE_SEIZE` and 1000 times `process_vm_readv` were one event each, and a child of its own, `pidfd_getfd` and reading `/proc` none; the same with a kprobe. The login was made by writing the login id, not by a real SSH session.
At 280 programs a second the sensor used 1.7% of a CPU where it had used 1.0%. 0.7 of it is being woken for every program inside a PID namespace of its own, as in these containers, where it used to read up to a second late; on an ordinary host it always was woken. The new fields cost less than 0.1.

**Not proven by this:** other kernels, above all 5.8 to 6.x and the distributions' own (the containers share the kernel of the machine they ran on), and amd64, for which it is built and not run; a host next to an `auditd` with rules loaded; a real boot; a large host with
millions of files; a first installation through `security_agent.mode: auto` (updates are tested under systemd by `agents/infra/test/update/component.sh`). The exploit behind `openlog.sensor-privilege-gain` was only simulated in a unit test.

### The checks of §10

`agents/security/test/checks.sh` runs them as the packaged service does (its user, capabilities and sandbox) in containers with systemd and Docker, and `run.sh posture` sends them through a real backend. Last run on 2027-01-01 (arm64, kernel 7.3):

| Test | Ubuntu 22.04 | Ubuntu 24.04 | Debian 12 |
|---|---|---|---|
| OpenSSH, sudo, cron, PostgreSQL, Redis, MariaDB and Docker from the distribution, 7 official images | nothing reported, every check ran | the same | the same |
| 38 things that are wrong | each reported | each reported | each reported |
| all of it put right | nothing left | nothing left | nothing left |

On Rocky Linux 9 the comparison with the packages was tested both ways, without systemd. **Not tested on a real installation:** kernel modules (the program that reports them is loaded in a real kernel, and no foreign module was), guarded files and connections from the internet on amd64 or on a kernel other than 7.3, kubelet, etcd, Consul, Jupyter, Kafka UI, Solr, CouchDB, Ollama, Netdata, Alertmanager, Grafana, cAdvisor and InfluxDB (Prometheus and the Docker API were asked), Elasticsearch, OpenSearch and Memcached (their answers are written into a unit test), runtimes other than Docker, a host with millions of files, and the list of an operating system's end
against real hosts of each release.

## 10. How the host is set up (D-172)

§4 and §5 report what happens. These checks report what is unsafe as it is now. What is wrong is a **state finding**: it closes by itself when a later result of the same check no longer has it, and it can be accepted
like any other.

| Check | Finding | Severity |
|---|---|---|
| `databases` every hour | `openlog.posture-database-reachable`, low: a database other machines can reach that asks for a password · `openlog.posture-database-exposed`: Redis, Valkey, MongoDB, PostgreSQL, MySQL, MariaDB, Elasticsearch, OpenSearch, ClickHouse or Memcached that other machines can reach, ports published by Docker included, and that asks for no password | critical |
| `ssh` every hour | `openlog.posture-ssh-root` PermitRootLogin yes · `-ssh-password` passwords are let in · `-ssh-partly` either of them in a `Match` block | high, medium, low |
| `sudo` every hour | `openlog.posture-sudo-nopasswd`: `NOPASSWD: ALL` as root, or `!authenticate` | high |
| `secrets` every hour | `openlog.posture-secret-arguments`: a program that has run for 10 minutes has a password or token in its arguments | high |
| `packages` every 6 hours | `openlog.posture-package-file`: a program or library of sshd, sudo, PAM, libc, coreutils, procps, systemd… is not the one its package installed · `-pam-unowned`: a PAM module no package installed | critical |
| `kernel` every hour | `openlog.posture-kernel-module`: a module from outside the kernel and no package · `-kernel-hidden`: the trace of one, and none to be seen | high; critical for the hidden one, sent at once |
| `container_code` every 6 hours | `openlog.posture-container-code`: code written into a running container after it started | high |
| `webshells` every 6 hours | `openlog.posture-webshell`: web shells in web directories, and those and reverse shells in `/tmp`, `/var/tmp`, `/dev/shm`; on the host and in containers, volumes included | critical |
| `backups` every hour | `openlog.posture-backup-failed`, `-backup-stale`, `-backup-readable` · `-backup-missing`: a database with data for more than 7 days and nothing that looks like a backup · `-backup-local`: nothing in the jobs copies the backups to another machine | high · medium |
| `services` every hour | `openlog.posture-service-restarts`: started again by systemd 10 times since the last look, or given up | medium |
| `reboot` every hour | `openlog.posture-reboot`: an installed update waits for a restart. Updates that are missing are in the list of vulnerabilities | low |
| `open_services` every hour | `openlog.posture-service-control`: the Docker API, kubelet, etcd, Consul, Jupyter, Kafka UI, Solr or CouchDB lets in whoever asks, and other machines can reach it · `-service-open`: Prometheus, Alertmanager, Grafana, Netdata, cAdvisor, InfluxDB or Ollama does | critical · high |
| `containers` every hour | `openlog.posture-container-escape`: privileged, the socket of a container runtime, a directory the host lives from that can be written, `SYS_ADMIN` and its like, a disk · `-container-wide`: network or processes of the host, `/`, `/etc`, `/root` or `/home` to read. What openlog's own images are given by its documentation (the updater the socket of Docker, the infra agent the host to read) is a note of the check | high · medium |
| `accounts` every hour, and when they change | `openlog.posture-account-root`: an account other than root with the id 0 · `-account-no-password`: an empty password field in `/etc/passwd` | critical |
| `preload` every hour, and when it changes | `openlog.posture-preload-file`: a library in `/etc/ld.so.preload` · `-pam-exec`: PAM starts a program no package installed · `-preload-env`: a running program with a library of `LD_PRELOAD` that no package installed and that is not part of its image | critical · high · high |
| `hardening` every hour | `openlog.posture-hardening`: a protection every distribution comes with was switched off; one finding for a host | medium |
| `guarded` at once | `openlog.posture-guarded-read`, an event | critical |
| `decoys` at once | `openlog.posture-decoy-read`, an event · `-decoy-missing` | critical, medium |

Three more come from the inventory and need no sensor: `openlog.host-os-unsupported` (high), a release without security updates, `openlog.host-os-extended` (medium), one that gets them only with a subscription, and `openlog.host-os-ending` (medium), one whose free updates end within 90 days. The dates are in
`internal/security/eol.go`, from endoflife.date, with the day they were read; openlog asks nobody. A release that is not in the list is not judged. Checked every hour for hosts that sent an inventory within 26 hours.

Critical ones are sent at once ([security.md](security.md#6-notifications)).

### How it stays true

- **A check that did not run closes nothing**, and neither does a silent sensor. A result has `complete` only when everything was looked at. Otherwise it has an `error`, which the host page shows as "Did not run". A single database that gives no answer keeps
  the state it had. While a package manager runs, `packages` waits.
- **Results are applied in the order they were stored.** An old one that arrives late, or is read again, changes nothing.
- **Different versions:** an older server stores the events and makes nothing of them. A newer sensor's check or state that the server does not know is ignored. A server without results from an older sensor shows that there are none.
- **No secret leaves the host.** Of a secret the program and the name of the option are sent, of a configuration file never a line.
- **Exceptions** are those of every finding. An item names the thing and holds no age, count or address that changes.

### What an ordinary installation reports

Nothing. Ubuntu 22.04, 24.04 and Debian 12, with OpenSSH, sudo, cron, PostgreSQL, Redis, MariaDB and Docker from the distribution and official images in containers, are tested to be clean (§9). The reasons, check by check:

| Check | Why it is clean |
|---|---|
| `databases` | The packages listen on `127.0.0.1`. The official images ask for a password, or their port is not published. A database only the host and its containers reach is a note and no finding |
| `ssh` | Neither sets PermitRootLogin; the default is a key only. **Passwords are let in by sshd's own default.** Nobody decided that, so it is a note; a configuration that says `yes` is a finding. Ubuntu's installer writes `yes` when password login was ticked |
| `sudo` | Members of `sudo` are asked for their password. The account cloud-init makes (`90-cloud-init-users`) has none to ask for, and is a note |
| `secrets` | No service of the distribution gets a secret that way. Files, variables and switches are told apart from values |
| `packages` | Files that are missing or diverted are no finding, and neither are configuration files |
| `kernel` | Only modules that are unsigned or not part of the kernel count; those of a package, or built by DKMS from one, are a note |
| `container_code` | What the start script of an image writes, in the 5 minutes after the container was created or started, does not count. Neither do caches, compiled templates, temporary directories and volumes |
| `webshells` | The patterns need a command that comes from the request, or code packed twice |
| `backups` | The distribution's copies of its own database (`dpkg-db-backup`) are left out. A new database has 7 days. A backup somebody made by hand has no rhythm and does not become stale |
| `services`, `reboot`, `decoys`, `guarded` | Nothing restarts, waits or is named |
| `open_services` | None of these is part of a distribution's installation, and Docker listens on a socket |
| `containers` | An image runs without any of this unless somebody says so. Only containers Docker itself started are judged, and only after 10 minutes, so that jobs of a CI are left out. Mounted files such as `/etc/localtime` do not count, and neither do directories of an application below `/etc` or `/root` |
| `accounts`, `preload` | There is one account with the id 0, no `ld.so.preload` and no `pam_exec`. Programs and libraries of a package are a note; memory allocators and the helpers of test tools are left out |
| `hardening` | Only what Debian and Ubuntu set themselves is a finding: random addresses, protected links, no source routing, the modes of the files that hold accounts, and what sshd refuses by default. The rest (firewall, automatic updates, kernel addresses, Docker's settings…) only counts towards the score |
| `databases`, reachable | The packages listen on `127.0.0.1`. Publishing the port of a container is a decision, and low |
| `backups`, local only | Without a job there is nothing to say. Jobs are searched for a tool or target that is another machine, and so are the scripts they start, one level deep. With a directory of another machine mounted (NFS, CIFS, sshfs…) nothing is said |
| `accounts`, `profile`, `programs` of §4 | Packages add accounts with the tools, change the other files as their own, and own their programs |

### What it does on the host

- It reads files, `/proc` and `/sys`, and runs `systemctl show` and, on RPM systems, `rpm -q`. No further capability is needed.
- **Redis, Valkey, Memcached, Elasticsearch, OpenSearch and ClickHouse are asked**, because their configuration does not say from outside whether they want a password: Redis overwrites its own command line, for one. The question is `PING`, `version`, `GET /` or `SELECT 1`, without
  credentials, and only on an address other machines can reach. The others are judged by their configuration.
- The containers' writable layers are found through `/proc` and Docker's own files. The Docker socket is not touched.
- All checks run one after the other on one thread, which gets between 0.1% and 0.3% of a CPU, as much as the rest of the sensor leaves. `packages` is the longest: a few minutes to half an hour.

### Hardening and its score

The check compares about 30 settings after the benchmarks of the Center for Internet Security and sends all of them (`controls`), also those that are right. The host page shows how many are right and, folded, what is missing with the line that puts it right. It is not the whole benchmark and no
certificate. A setting that cannot be read on a host does not count. A firewall is found by its configuration (ufw, firewalld, nftables, iptables-persistent, csf), because the rules in the kernel are only shown to who may change them; one in front of the host is not seen.

### Logs that got smaller

Every 30 seconds the sizes of `wtmp`, `btmp`, `lastlog`, `auth.log`, `secure`, `syslog`, `messages`, `audit.log` and root's history are compared with the look before. A rotation moves the old file away or copies it first, so there is a file next to it that has the rest. Without one it is a finding. Of the history only one that
lost nine tenths counts, because the shell shortens it itself.

### Decoy files

A decoy is a file nobody has a reason to open, where somebody who broke in would look: old passwords, a copy of a key. Opening it is a critical finding. **Name them on the host**, in `OPENLOG_SECURITY_DECOYS`, and create them yourself. There is no setting in the console, because the
sensor takes no instructions from openlog (§1), and a list on the server would be one.

- Leave decoys out of backups and virus scanners, which open every file. The sensor opens none of them.
- The kernel says that a file was opened and not by whom. The evidence names programs started in the 10 seconds before whose command line has the name of the file. With that and the processes of the host (§5) it can usually be told.
- A file below a directory the sensor reads itself, such as `/etc/sudoers.d`, cannot be a decoy; the check says so.

### What it cannot see

- A firewall: a database that listens on every address is reported, whether or not something in front of the host blocks the port.
- Accounts without a password in a MySQL or MariaDB that was not set up by the official image with an empty one; that would need an account. Ports that a runtime other than Docker publishes.
- A root user who also rewrites the package database, the sensor or its results.
- What containers wrote when their storage is not overlayfs; the check then did not run. Alpine has neither `dpkg` nor `rpm`, so `packages` does not run there.
- A backup made by another machine or by the provider, and whether a backup can be restored.
- A web shell that looks like ordinary code. The patterns are few on purpose.
- Whether an address that connected from the internet was let through by a firewall on purpose.
- Rights of containers that another runtime than Docker started (containerd, CRI-O, Podman).
- That the password of an account is empty in `/etc/shadow` (§4).

## 11. Evidence of a critical moment (D-186)

Who breaks in tidies up. So the sensor writes down what the host looks like the moment it sees one of these, without being asked: a shell or interpreter on a network connection, a program without a file, a process that became root, a web server that starts a shell or a download tool, a shell that connects to the internet, a download piped into a shell, a decoy or guarded
file that was opened, and an unexplained change of `ld.so.preload` or PAM. openlog cannot ask for it: that would be a command (§1).

- **What is in it:** the process (program, command, directory, user, parents, open files, capabilities), all processes as a tree, network connections with their programs, the last logins, names of files that changed in the last hour in `/tmp`, `/var/tmp`, `/dev/shm` and web directories, and the containers.
- **What is not:** contents of files, and values of environment variables but for a few that hold no secret (`PATH`, `LD_PRELOAD`, `SSH_CONNECTION`…). Command lines are masked on the host, and once more when they are shown.
- **Limits:** 200 KB; one package a day for the same trigger and program, and 5 in 10 minutes, so that nobody can fill the queue with them.
- It is shown with findings of the host that were seen within a minute before and 3 minutes after, kept for 30 days, and every read is audited.
- A process that ends within milliseconds has already ended when the package is made; the rest is still there.
