# Watching openlog itself

openlog tells you about your hosts and services. This page is about who tells you when openlog has a problem: a server that is down, a disk
that fills, data that cannot be stored, a backup that is too old.

The settings are in the console, **Settings → Server**. They belong to the installation, not to an organization, so the same people see them
who may use "Update now": owners and admins, and where anybody can sign up (`OPENLOG_SIGNUP_ENABLED=true`) only superadmins
(`OPENLOG_SUPERADMIN_EMAILS`). Every change is in the audit log and applies within a minute, without a restart. The mobile app shows the state
and changes nothing.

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
| `OPENLOG_BACKUP_S3_URL`, `_REGION`, `_ACCESS_KEY_ID`, `_SECRET_ACCESS_KEY` | – | used together as soon as the URL is set |

`openlog_backup_last_success_timestamp_seconds`, `openlog_backup_copy_last_success_timestamp_seconds` and `openlog_backup_size_bytes` are on
`/metrics` of the api.

### What is not in a backup

- **Logs, metrics, traces and everything else in ClickHouse.** They are on the server only, unless you use [tiered storage](tiered-storage.md).
- **`.env`.** Without `OPENLOG_SECRETS_KEY` the passwords in the backup (notification channels, integrations) cannot be read, and without
  `OPENLOG_KEY_HASH_SECRET`, if you set it, no agent's license key is valid any more. Copy the file into a password manager when you install, and
  again after you change it. Do not put it next to the backups: whoever has both has everything.
- Source maps, crash symbols and finished data exports, unless they are in S3.

The file does hold password hashes and encrypted secrets, so treat it as confidential.

Restore: [upgrading.md §5](upgrading.md#_5-backups-and-restore). Try it once on another machine before you need it. On Kubernetes, back PostgreSQL up
with its operator or your provider; `openlog-updater` makes no backups there.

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
