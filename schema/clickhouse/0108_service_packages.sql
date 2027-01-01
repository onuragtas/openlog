-- openlog:phase expand
-- 0108_service_packages: the libraries an application runs with, as its language agent reported them when the process started
-- (D-164, docs/contracts/apm.md §14).
--
-- One row is one whole list, so a reader never sees half of one and needs no snapshot marker. A later start of the same service
-- on the same host replaces it. Written by the processor from the log record "app.packages"; an older processor stores that
-- record as an ordinary log line, and an older api does not read the table.

CREATE TABLE IF NOT EXISTS openlog.service_packages_local ON CLUSTER '{cluster}'
(
    tenant_id              LowCardinality(String),
    service_name           LowCardinality(String),
    service_namespace      LowCardinality(String),
    deployment_environment LowCardinality(String),
    -- '' when the agent does not know its host, as in many containers: then the newest start of the service is its list.
    host_id                String,
    -- The OSV ecosystem: npm, Go, PyPI, Packagist, Maven, NuGet.
    ecosystem              LowCardinality(String),
    service_version        String CODEC(ZSTD(1)),
    runtime                String CODEC(ZSTD(1)),
    reported_at            DateTime64(3, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    -- Three arrays of one length. `loaded` is 1 when the agent saw the package in use, and 0 when it only knows that it is installed.
    names                  Array(String) CODEC(ZSTD(3)),
    versions               Array(String) CODEC(ZSTD(3)),
    loaded                 Array(UInt8) CODEC(ZSTD(3)),
    -- The list was longer than the agent or openlog takes.
    truncated              Bool
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/service_packages_local', '{replica}', reported_at)
ORDER BY (tenant_id, service_name, service_namespace, deployment_environment, host_id, ecosystem)
TTL toDateTime(reported_at) + INTERVAL 365 DAY;

CREATE TABLE IF NOT EXISTS openlog.service_packages ON CLUSTER '{cluster}'
AS openlog.service_packages_local
ENGINE = Distributed('{cluster}', openlog, service_packages_local, cityHash64(tenant_id, service_name));
