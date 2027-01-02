# Watching openlog itself

openlog tells you about your hosts and services. This page is about who tells you when openlog has a problem: a server that is down, a disk
that fills, data that cannot be stored, a backup that is too old.

The settings are in the console, **Settings → Server**. They belong to the installation, not to an organization, so the same people see them
who may use "Update now": owners and admins, and where anybody can sign up (`OPENLOG_SIGNUP_ENABLED=true`) only superadmins
(`OPENLOG_SUPERADMIN_EMAILS`). Every change is in the audit log and applies within a minute, without a restart. The mobile app
has the same settings and asks for the password before a change.

Each setting also has a variable for `.env`. A variable that is set wins, and the console then shows the value as fixed; [sign-up](#closing-sign-up) is the
one exception. Database passwords,
`OPENLOG_SECRETS_KEY`, ports and memory limits are only in `.env`: openlog needs them before it can read a setting.

## Heartbeat: know when openlog is down

Alerts are evaluated inside openlog, so openlog cannot report that it stopped. Instead it requests an address of an outside service every
minute while it works. When the requests stop, that service tells you.

1. Create a check at [healthchecks.io](https://healthchecks.io) or a similar service. Set its period to 1 minute and the grace time to 5 minutes
   or more, so that an update (about 10 seconds without openlog) does not alarm you.
2. Choose there how you want to be told: e-mail, Slack, Telegram. Do not choose something that runs on the openlog server.
3. Copy the ping address, such as `https://hc-ping.com/<id>`, paste it under **Settings → Server → Heartbeat** and save.
4. Press **Test now**. The console shows whether the service answered, and the check turns green there.

The address is stored encrypted with `OPENLOG_SECRETS_KEY` and not shown again; the console, the logs and the audit log name its host only.
`OPENLOG_HEARTBEAT_URL` in `.env` sets it without the console.

A request is made only while the installation does its work:

- at least one ingest process is ready, so data is accepted;
- every processor stores what it reads. Inserts that fail for 2 minutes, or data that waits in Kafka for 5 minutes with nothing stored, stop
  the requests. An installation that receives nothing is fine;
- PostgreSQL and ClickHouse answer;
- the security rules and the events of the security sensors are evaluated, and messages are delivered ([details](../contracts/security-operations.md)).

One process per installation sends it, the leader among the api processes, however many replicas run. With separate services this needs
`OPENLOG_POSTGRES_DSN` on ingest and processor, which the Helm chart sets.

`openlog_heartbeat_last_success_timestamp_seconds` and `openlog_heartbeat_pings_total{result="ok|error|skipped"}` are on `/metrics` of the api.

## Messages about openlog's own problems

| Problem | When | Severity |
|---|---|---|
| A ClickHouse disk fills | it reaches the warning level, and again at the critical level ([disk-space.md](disk-space.md)) | warning, critical |
| Data cannot be stored | inserts fail for 2 minutes, or waiting data is not stored for 5 | critical |
| The protection stands still | security rules or sensor events were not evaluated for 10 minutes, or messages wait for 15 | critical |
| The last good backup is too old | older than 50 hours, or the copy to S3 is | warning |
| A backup could not be restored in the weekly test | at once, or when no test was possible for 15 days | warning |
| The encryption of the backups does not help | the private key lies on the server, or `.env` could not be added | warning |
| The security logs are not copied to S3 | the copy is switched on and 6 hours behind | warning |

Each goes out once when it begins and once when it is over. A disk that gets better but is not below the warning level yet sends nothing.

**Who gets them.** One organization, because the problem belongs to the server:

1. the one chosen under **Settings → Server**;
2. else, with `OPENLOG_SIGNUP_ENABLED=true` or `OPENLOG_SAAS_MODE=true`, an organization that has a superadmin as owner or admin. If there is none,
   nobody is told: your customers have no business with your disks;
3. else the oldest organization, the one the installer created.

Inside it, the channels you select there. With none selected, the routing rules decide (rule type "openlog itself"), and without a matching rule
every enabled channel gets the message; PagerDuty and Opsgenie then get the critical ones only. A mute of all rules holds them back too. An
organization without a channel gets nothing until it has one.

## What /readyz says

`/readyz` has the entry `storage_writes`: `ok`, or since when nothing is stored and why. It does **not** make `/readyz` fail. The status code is
read by load balancers, the container health check and `openlog-updater`, and none of them can empty a full disk: a 503 would take away the console
that shows the reason and the ingest that still accepts data into Kafka, and it would make every update roll back. For a check that should fail,
use `/readyz?strict=1`, which answers 503 for this too:

```sh
curl -s -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:9464/readyz?strict=1'
```

## Backups

On Docker Compose, `openlog-updater` makes a daily backup of the PostgreSQL database at 02:30 UTC and keeps it for 7 days. It needs no update to
happen and also works with `OPENLOG_UPDATER_MODE=notify` or `off`, as long as the container runs. The files are `backups/daily-<time>-<version>.dump`;
the backups made before an update (`openlog-<time>-<version>.dump`) have their own retention.

Under **Settings → Server → Backups** you change the time and the retention, see the last result, and make one now with **Back up now**. A backup that
fails is tried again after an hour. It is not started when the disk has less free space than twice the last backup plus 200 MB.

### A copy outside the server

A backup on the disk of the database does not help when the disk is gone. Turn on **Copy each backup to S3-compatible storage**:

- the address is the bucket with a prefix and ends with `/`: `https://s3.eu-central-1.amazonaws.com/my-bucket/openlog/`, or your MinIO;
- the key needs `s3:PutObject` on that prefix and nothing else. openlog never reads or deletes there, so somebody who takes over the server cannot
  delete the copies with it. Set an expiry rule on the bucket;
- without keys the AWS role of the server is used;
- the secret key is stored encrypted. When the address or the access key changes, the console asks for it again;
- a single file may be up to 5 GB.

| Variable | Default | |
|---|---|---|
| `OPENLOG_BACKUP_ENABLED` | `true` | |
| `OPENLOG_BACKUP_AT` | `02:30` | UTC |
| `OPENLOG_BACKUP_KEEP_DAYS` | `7` | 1–365; the newest one always stays |
| `OPENLOG_BACKUP_RECIPIENTS` | – | public keys the backups are encrypted for |
| `OPENLOG_BACKUP_RESTORE_TEST` | `true` | the weekly restore test |
| `OPENLOG_BACKUP_SECURITY_LOGS` | `false` | copy the security logs to S3 too |
| `OPENLOG_BACKUP_S3_URL`, `_REGION`, `_ACCESS_KEY_ID`, `_SECRET_ACCESS_KEY` | – | used together as soon as the URL is set |

`openlog_backup_last_success_timestamp_seconds`, `openlog_backup_copy_last_success_timestamp_seconds`, `openlog_backup_size_bytes` and
`openlog_backup_restore_test_last_success_timestamp_seconds` are on
`/metrics` of the api.

### Encryption

A backup holds password hashes, e-mail addresses and everything else in the database, and it lies on a disk and in a bucket. Switch encryption on under
**Settings → Server → Backups → Encryption**:

1. Press **Make a key**. The console shows a private and a public key. Put the private key into a password manager, or print it. openlog does not store
   it and cannot show it again.
2. Confirm by pasting the private key once more, and save. In the mobile app, save the key as a file and pick that file again, or enter the key. Only the public key goes to the server. It can encrypt and not decrypt.

`install-server.sh --encrypt-backups` does the same while installing, or later on an existing installation, and prints the key at the end. A key you
already have is used with `--backup-key age1…`.

- **Without the private key nobody can open the backups, you included.** You may enter up to five public keys, for example of two people; each private key
  then opens every backup.
- From the next backup on there are two files: `daily-….dump.age` with the database and `daily-….files.age` with `.env` and a list of the tables and their
  rows. Keep them together. The backups made before an update are encrypted too, as `openlog-….dump.age`.
- The unencrypted backups from before stay until their time is over, and can still be restored. Delete them by hand, in the bucket as well, if they should go at once.
- Keep the private key away from the server and the bucket. When openlog finds it in a file beside the backups or beside `.env`, it reports that.
- The files are ordinary [age](https://age-encryption.org) files with X25519 keys. Every version of the `age` program opens them, also when there is no openlog.
  If you fear that somebody stores them until quantum computers can break such keys, keep the bucket private as well.
- When the last update did not replace `openlog-updater`, the one that runs may be too old to encrypt. The console then refuses the setting and says so.

### The weekly restore test

A backup nobody has restored is a hope. Once a week, right after the daily backup, `openlog-updater` restores the new file and compares every table with the number of
rows it had when the backup was made. The result is under **Settings → Server → Backups**; **Test a restore now** makes a backup and tests it at once.

- The copy is restored into a PostgreSQL container of its own, named `openlog-restore-test`, without a network and without the volume of the running
  database. Nothing in the test can reach the live data. The container is deleted afterwards, also after a failure.
- It may use half a processor and 512 MB of memory, and asks for the lowest disk priority. It is not started unless the disk has free space for one and a half
  times the database, the dump and another 2 GB.
- Your private key is not needed. The backup that will be tested is also encrypted for a second key, which exists in the memory of the updater only and is
  forgotten after the test. The test therefore proves that the file and its content are good. That *your* key opens it you see only by trying it: once
  a year, decrypt a backup on your own computer.
- When a test fails, or none was possible for 15 days, the organization that is told about openlog's problems gets a message, and a finding
  (`openlog.installation-backup-untested`) opens in **Security**. It closes when a test succeeds.

### What is not in a backup

- **Logs, metrics, traces, profiles and everything else in ClickHouse.** When the server is lost, they are lost, unless you use [tiered storage](tiered-storage.md) with its own
  [backup](tiered-storage.md#backups-and-restore) or switch on the copy below for the part that matters after a break-in.
- **`.env`, unless the backups are encrypted.** Without `OPENLOG_SECRETS_KEY` the passwords in the backup (notification channels, integrations) cannot be read, and without
  `OPENLOG_KEY_HASH_SECRET`, if you set it, no agent's license key is valid any more. Without encryption, copy the file into a password manager when you install, and
  again after you change it. Do not put it next to the backups: whoever has both has everything.
- Other files you put on the server yourself, such as certificates or `releases/plans.json`.
- Source maps, crash symbols and finished data exports, unless they are in S3.

### A copy of the security logs

Whoever destroys the server destroys the traces of how they got in. **Also copy the security logs** sends them to the S3 target of the backups every 15 minutes, so that
at most about 20 minutes are lost:

- the lines of journald from sshd, sudo, su, logind, cron, the kernel, auditd and the account tools, and the files `auth.log`, `secure`, `cron`, `kern.log` and `audit.log`;
- the events of the security sensor;
- findings that changed, and the audit log of openlog.

There is one file per organization and quarter of an hour: `security-logs/<organization>/<year>/<month>/<day>/<hhmm>.ndjson.gz`, with `.age` at the end when the backups are
encrypted. Each line is a JSON object. They are for reading, for example with `age -d -i key.txt 1415.ndjson.gz.age | zcat | grep sshd`; openlog cannot load them back. Lines that
arrive more than 5 minutes late are not in it. Application logs, containers and metrics are not copied. After an outage up to 7 days are made up for, and a copy
that is more than 6 hours behind is reported. Set an expiry rule on the bucket; openlog deletes nothing there.

### Restore

[upgrading.md §5](upgrading.md#_5-backups-and-restore) has the commands: one for an empty server, and the steps to go back on the same one. Write down where the key and the bucket are, in
a place that does not need the server.

### Kubernetes

`openlog-updater` makes no backups, no encryption and no restore tests on Kubernetes. Back PostgreSQL up with its operator or your provider, encrypt there (for example with the server-side
encryption of the bucket), and restore it once in a while into another namespace. Keep the Secret of the chart outside the cluster too: it holds `OPENLOG_SECRETS_KEY`, without which
stored passwords cannot be read. The copy of the security logs does work, because the api makes it: set the S3 target and the switch under **Settings → Server → Backups**, and a public
key if the files should be encrypted.

## Closing sign-up

With `OPENLOG_SIGNUP_ENABLED=true`, anybody who reaches the server can create an account and an organization. A superadmin closes this under **Settings →
Server → Sign-up**, on all replicas at once and without a restart, and opens it again there after a confirmation.

- The console can close what the environment opened. It cannot open sign-up on a server that runs without `OPENLOG_SIGNUP_ENABLED=true`; set the variable
  for that.
- Closed means: the sign-up endpoint refuses, and the sign-in page no longer offers it. Invitations keep working, and so do single sign-on and SCIM, which
  add people to an organization that exists already. Somebody who signed up before can still confirm the e-mail address.
- Existing accounts and organizations are not touched.
- **Closing it here does not make the server a private one.** `OPENLOG_SIGNUP_ENABLED` also decides who may use "Update now" and these settings (superadmins
  only), whether synthetic checks and single sign-on may reach private networks, and who may use the scanner. All of that keeps following the variable,
  because the organizations that strangers created are still there. If you want that to change as well, remove those organizations, set the variable to
  `false` and recreate the containers.

## Audit log retention

Audit log entries are kept forever by default. `OPENLOG_AUDIT_RETENTION_DAYS=365` deletes older ones once a day, in every organization, and
records how many (`audit_log.pruned`). Check first how long you have to keep them.
