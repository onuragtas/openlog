-- openlog:phase expand
-- 0109_service_vulnerabilities: known vulnerabilities in the libraries of 0108_service_packages (D-164), the counterpart of
-- host_vulnerabilities for application code. Written by the api leader (internal/vuln/apps), which replaces a finding's row with
-- every run and sets resolved_at once the library is upgraded or gone.
--
-- Per service and not per host: a library is fixed once, in the application, and then deployed.

CREATE TABLE IF NOT EXISTS openlog.service_vulnerabilities_local ON CLUSTER '{cluster}'
(
    tenant_id              LowCardinality(String),
    service_name           LowCardinality(String),
    service_namespace      LowCardinality(String),
    deployment_environment LowCardinality(String),
    ecosystem              LowCardinality(String),
    package                String CODEC(ZSTD(1)),
    vuln_id                String CODEC(ZSTD(1)),
    cve                    String CODEC(ZSTD(1)),
    severity               LowCardinality(String),
    score                  Float32 CODEC(ZSTD(1)),
    summary                String CODEC(ZSTD(1)),
    -- The vulnerable versions that are in use: two while a deployment is half done, or when two libraries bring their own.
    versions               Array(String) CODEC(ZSTD(1)),
    fixed_in               String CODEC(ZSTD(1)),
    -- On how many hosts the service reported one of them.
    host_count             UInt32,
    -- yes: an agent saw the package in use. unknown: it is only known to be installed.
    loaded                 LowCardinality(String),
    exploited              LowCardinality(String),
    exploited_since        Date DEFAULT toDate(0),
    ransomware             Bool,
    epss                   Float32 CODEC(ZSTD(1)),
    epss_percentile        Float32 CODEC(ZSTD(1)),
    first_seen             DateTime64(3, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    last_seen              DateTime64(3, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    resolved_at            DateTime('UTC') DEFAULT toDateTime(0) CODEC(DoubleDelta, ZSTD(1))
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/service_vulnerabilities_local', '{replica}', last_seen)
ORDER BY (tenant_id, service_name, service_namespace, deployment_environment, ecosystem, package, vuln_id)
TTL toDateTime(last_seen) + INTERVAL 90 DAY;

CREATE TABLE IF NOT EXISTS openlog.service_vulnerabilities ON CLUSTER '{cluster}'
AS openlog.service_vulnerabilities_local
ENGINE = Distributed('{cluster}', openlog, service_vulnerabilities_local, cityHash64(tenant_id, service_name));
