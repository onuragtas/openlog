-- openlog:phase expand
-- 0110_vuln_source_packages: findings per source package, and what the matcher could not check (D-165, 0100_host_vulns).
--
-- An advisory names a source package ("openssl") and a host has what was built from it (libssl3, openssl). `package` is
-- the source package now and `packages` the installed ones, so that one upgrade is one row. `fix_state` says whether
-- the fix can be had: available, subscription (Ubuntu Pro, SUSE LTSS: `subscription` names it and `subscription_fix` the
-- version), wont_fix or none. '' is a row written before this migration.
--
-- Mixed versions: older matchers do not write the columns, older API servers do not read them.

ALTER TABLE openlog.host_vulnerabilities_local ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS packages         Array(String) CODEC(ZSTD(1)) AFTER package,
    ADD COLUMN IF NOT EXISTS fix_state        LowCardinality(String) AFTER fixed_in,
    ADD COLUMN IF NOT EXISTS subscription     LowCardinality(String) AFTER fix_state,
    ADD COLUMN IF NOT EXISTS subscription_fix String CODEC(ZSTD(1)) AFTER subscription;

ALTER TABLE openlog.host_vulnerabilities ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS packages         Array(String) AFTER package,
    ADD COLUMN IF NOT EXISTS fix_state        LowCardinality(String) AFTER fixed_in,
    ADD COLUMN IF NOT EXISTS subscription     LowCardinality(String) AFTER fix_state,
    ADD COLUMN IF NOT EXISTS subscription_fix String AFTER subscription;

-- What the last match run could say about each host. Without it a host nobody could check looks exactly like one with
-- nothing wrong.
CREATE TABLE IF NOT EXISTS openlog.host_vulnerability_coverage_local ON CLUSTER '{cluster}'
(
    tenant_id  LowCardinality(String),
    host_id    String,
    -- covered, partial, not_covered
    status     LowCardinality(String),
    -- Why it is not covered in full: no_packages, unknown_os, unsupported_os, no_advisories, old_agent; '' when it is.
    reason     LowCardinality(String),
    -- The release the advisories were looked up for ("Ubuntu:22.04"), '' without one, and what the host calls itself.
    release    LowCardinality(String),
    os_name    LowCardinality(String),
    packages   UInt32,
    checked_at DateTime64(3, 'UTC')
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/host_vulnerability_coverage_local', '{replica}', checked_at)
ORDER BY (tenant_id, host_id)
TTL toDateTime(checked_at) + INTERVAL 7 DAY;

CREATE TABLE IF NOT EXISTS openlog.host_vulnerability_coverage ON CLUSTER '{cluster}'
AS openlog.host_vulnerability_coverage_local
ENGINE = Distributed('{cluster}', openlog, host_vulnerability_coverage_local, cityHash64(tenant_id, host_id));
