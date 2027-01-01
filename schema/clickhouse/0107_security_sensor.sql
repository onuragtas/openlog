-- openlog:phase expand
-- 0107_security_sensor: whether a log record came from the host it names, and the events of the security sensor
-- (docs/contracts/security-sensor.md, docs/contracts/host-identity.md §6, D-163).
--
-- Mixed versions (releases-updates.md §6): only a new column with a default and a new table. An older processor writes
-- neither; its rows read as "not recorded".

-- Whether the request that carried the record proved the host it names: 0 not recorded (written by an older version),
-- 1 proven, 2 not proven. Written per record from the Kafka header openlog-verified-host; it is never looked up later,
-- because "this host has a key" says nothing about who sent one particular line.
ALTER TABLE openlog.logs_local ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS host_verified UInt8 DEFAULT 0 CODEC(ZSTD(1)) AFTER host_name;

ALTER TABLE openlog.logs ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS host_verified UInt8 DEFAULT 0 AFTER host_name;

-- What openlog-security-agent saw. Every row was signed by the host it names: ingest refuses the rest and the processor
-- drops what has no proof, so the table needs no column for it.
CREATE TABLE IF NOT EXISTS openlog.security_events_local ON CLUSTER '{cluster}'
(
    tenant_id    LowCardinality(String),
    host_id      String,
    host_name    LowCardinality(String),
    -- When it happened, by the host's clock.
    timestamp    DateTime64(9, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    -- When it was stored. Readers follow this column and not the host's clock: an event that waited days in the sensor's
    -- queue is as new to them as one from a second ago.
    inserted_at  DateTime64(3, 'UTC') DEFAULT now64(3) CODEC(DoubleDelta, ZSTD(1)),
    -- The sensor's own id of the event: the same after a retry.
    event_id     String CODEC(ZSTD(1)),
    -- status, files, process or connection.
    kind         LowCardinality(String),
    -- Processes and connections: the program, and who ran it.
    program      String CODEC(ZSTD(1)),
    command_line String CODEC(ZSTD(3)),
    user_name    LowCardinality(String),
    remote_ip    String CODEC(ZSTD(1)),
    remote_port  UInt16,
    -- How many equal events the sensor folded into this one.
    count        UInt32,
    -- The whole event as JSON.
    detail       String CODEC(ZSTD(3)),
    INDEX idx_inserted_at inserted_at TYPE minmax GRANULARITY 1
)
ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/openlog/security_events_local', '{replica}')
PARTITION BY toDate(inserted_at)
ORDER BY (tenant_id, host_id, kind, timestamp)
TTL toDateTime(inserted_at) + INTERVAL 30 DAY
SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1;

CREATE TABLE IF NOT EXISTS openlog.security_events ON CLUSTER '{cluster}'
AS openlog.security_events_local
ENGINE = Distributed('{cluster}', openlog, security_events_local, cityHash64(tenant_id, host_id));
