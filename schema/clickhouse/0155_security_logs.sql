-- openlog:phase expand
-- 0155_security_logs: a second, longer-lived copy of the log lines the security rules are about (docs/contracts/security-operations.md §12, D-185).
--
-- logs_local is dropped by the day after 14 days, and a break-in is often noticed weeks later. Keeping all logs for longer would multiply the disk for a few lines in a
-- thousand, and a TTL for some rows of a part would rewrite every part. The lines of logins, sudo, accounts and audit are few and compress well.
--
-- Mixed versions (releases-updates.md §6): a new table and a view that fills it from what the processor inserts, whatever its version. Lines from before are not in it.
CREATE TABLE IF NOT EXISTS openlog.security_logs_local ON CLUSTER '{cluster}'
(
    tenant_id     LowCardinality(String),
    timestamp     DateTime64(9, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    host_id       LowCardinality(String),
    host_name     LowCardinality(String),
    host_verified UInt8 DEFAULT 0 CODEC(ZSTD(1)),
    body          String CODEC(ZSTD(3)),
    attributes    Map(LowCardinality(String), String) CODEC(ZSTD(1))
)
ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/openlog/security_logs_local', '{replica}')
PARTITION BY toDate(timestamp)
ORDER BY (tenant_id, host_id, timestamp)
-- The longest time an organization can choose; what it chose is enforced by the api leader (internal/security/log_keep.go).
TTL toDateTime(timestamp) + INTERVAL 365 DAY
SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1;

CREATE TABLE IF NOT EXISTS openlog.security_logs ON CLUSTER '{cluster}'
AS openlog.security_logs_local
ENGINE = Distributed('{cluster}', openlog, security_logs_local, cityHash64(tenant_id, host_id));

-- The journal by the program that wrote, and the files that hold nothing else. audit.log is left out: with rules loaded it is as large as all the rest together.
CREATE MATERIALIZED VIEW IF NOT EXISTS openlog.security_logs_mv ON CLUSTER '{cluster}'
TO openlog.security_logs_local
AS SELECT tenant_id, timestamp, host_id, host_name, host_verified, body, attributes
FROM openlog.logs_local
WHERE host_id != '' AND (
    (attributes['openlog.log.source'] = 'journald' AND lower(if(attributes['openlog.syslog.identifier'] != '', attributes['openlog.syslog.identifier'], attributes['process.command'])) IN
        ('sshd', 'sshd-session', 'sshd-auth', 'sudo', 'su', 'login', 'systemd-logind', 'polkitd', 'pkexec', 'cron', 'crond', 'anacron', 'useradd', 'usermod', 'userdel', 'adduser', 'groupadd',
         'groupmod', 'groupdel', 'gpasswd', 'passwd', 'chpasswd', 'chage', 'chsh', 'chfn', 'audit', 'auditd', 'systemd-journald', 'openlog-infra-agent', 'openlog-security-agent'))
    OR (attributes['openlog.log.source'] = 'file' AND match(attributes['log.file.path'], '/(auth\\.log|secure)([-.][0-9]+)?$'))
);
