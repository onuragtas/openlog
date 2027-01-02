-- openlog:phase expand
-- 0180_anomaly_points: the five-minute values that the automatic detection compares (docs/contracts/alerting.md §8.3, D-204).
--
-- Written by the detection itself (openlog-alert, allinone): one row per watched value and five minutes, from the 1-minute rollups and the logs,
-- with direct inserts into the _local table of the shard chosen by cityHash64(tenant_id). Comparing with the same hour of 28 days needs 28 days
-- of the past every hour; from metrics_1m, where a month of a series lies together, that would read all of it. A count of zero is not written.
--
-- Mixed versions (releases-updates.md §6): a new table that only the new version reads and writes.
CREATE TABLE IF NOT EXISTS openlog.anomaly_points_local ON CLUSTER '{cluster}'
(
    tenant_id   LowCardinality(String),
    area        LowCardinality(String),
    signal      LowCardinality(String),
    subject     String CODEC(ZSTD(1)),
    namespace   LowCardinality(String),
    environment LowCardinality(String),
    timestamp   DateTime('UTC') CODEC(DoubleDelta, ZSTD(1)),
    value       Float64 CODEC(ZSTD(1)),
    -- How many requests or page views the value was made of.
    samples     Float64 CODEC(ZSTD(1)),
    written_at  DateTime64(3, 'UTC') CODEC(DoubleDelta, ZSTD(1))
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/anomaly_points_local', '{replica}', written_at)
PARTITION BY toMonday(timestamp)
ORDER BY (tenant_id, area, signal, subject, namespace, environment, timestamp)
TTL timestamp + INTERVAL 35 DAY
SETTINGS ttl_only_drop_parts = 1;

CREATE TABLE IF NOT EXISTS openlog.anomaly_points ON CLUSTER '{cluster}'
AS openlog.anomaly_points_local
ENGINE = Distributed('{cluster}', openlog, anomaly_points_local, cityHash64(tenant_id));
