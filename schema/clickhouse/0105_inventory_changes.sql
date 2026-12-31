-- openlog:phase expand
-- 0105_inventory_changes: what changed on each host (D-159, docs/contracts/api.md "Inventory changes").
--
-- inventory_items keeps every snapshot for 7 days and inventory_snapshots keeps only the newest pointer per host,
-- so neither can answer "what changed last month", and nothing remembered which snapshots a host had sent. This
-- adds both: the log of a host's snapshots, which is the work list of the task that compares them
-- (internal/inventory, api leader), and the differences it found.
--
-- Mixed versions (releases-updates.md §6): an older api does not read the log, so snapshots wait in it until the
-- pod holding the leader lock is upgraded. Snapshots written before this migration are not in the log; the first
-- one after it is where a host's history starts.

-- One row per complete-snapshot marker, filled by the view below. `state` is what the comparison did with it:
-- 0 waiting, 1 compared (it is the baseline of the next one), 2 skipped (its items never arrived, or it is older
-- than what was already compared). The highest state wins, so a marker that Kafka delivers a second time cannot
-- turn a compared snapshot back into a waiting one.
CREATE TABLE IF NOT EXISTS openlog.inventory_snapshot_log_local ON CLUSTER '{cluster}'
(
    tenant_id     LowCardinality(String),
    host_id       String,
    snapshot_time DateTime64(9, 'UTC'),
    snapshot_id   String,
    item_count    UInt32,
    state         UInt8,
    -- When the marker reached ClickHouse. The wait for late items counts from here and not from snapshot_time: an
    -- agent that was offline delivers snapshots that are hours old and still arriving.
    logged_at     DateTime('UTC')
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/inventory_snapshot_log_local', '{replica}', state)
PARTITION BY toDate(snapshot_time)
ORDER BY (tenant_id, host_id, snapshot_time, snapshot_id)
TTL toDateTime(snapshot_time) + INTERVAL 7 DAY
SETTINGS ttl_only_drop_parts = 1;

CREATE TABLE IF NOT EXISTS openlog.inventory_snapshot_log ON CLUSTER '{cluster}'
AS openlog.inventory_snapshot_log_local
ENGINE = Distributed('{cluster}', openlog, inventory_snapshot_log_local, cityHash64(tenant_id, host_id));

CREATE MATERIALIZED VIEW IF NOT EXISTS openlog.inventory_snapshot_log_mv ON CLUSTER '{cluster}'
TO openlog.inventory_snapshot_log_local
AS SELECT tenant_id, host_id, snapshot_time, snapshot_id, item_count, toUInt8(0) AS state, now() AS logged_at
FROM openlog.inventory_snapshots_local;

-- One row per change. The sorting key is the change itself and holds nothing that depends on when the comparison
-- ran, so comparing the same two snapshots again replaces the rows instead of adding to them.
CREATE TABLE IF NOT EXISTS openlog.inventory_changes_local ON CLUSTER '{cluster}'
(
    tenant_id     LowCardinality(String),
    host_id       String,
    -- The snapshot that shows the change, and the one before it: the change happened between the two.
    time          DateTime64(9, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    previous_time DateTime64(9, 'UTC') CODEC(DoubleDelta, ZSTD(1)),
    category      LowCardinality(String),
    item_key      String CODEC(ZSTD(1)),
    kind          LowCardinality(String), -- added, removed, changed
    -- Only the fields that are compared, as JSON; '' on the side where the item does not exist.
    old_data      String CODEC(ZSTD(3)),
    new_data      String CODEC(ZSTD(3)),
    -- The package item ("dpkg:nginx") whose installation, upgrade or removal explains the change; '' when none does.
    explained_by  String CODEC(ZSTD(1)),
    -- The other changes of a package upgrade, folded into the package's row: a JSON array.
    related       String CODEC(ZSTD(3)),
    -- When the comparison ran. Alert rules look at this one: a change found late must still reach them.
    recorded_at   DateTime64(3, 'UTC') CODEC(DoubleDelta, ZSTD(1))
)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/openlog/inventory_changes_local', '{replica}')
PARTITION BY toYYYYMM(time)
ORDER BY (tenant_id, host_id, time, category, item_key, kind)
TTL toDateTime(time) + INTERVAL 90 DAY
SETTINGS ttl_only_drop_parts = 1;

CREATE TABLE IF NOT EXISTS openlog.inventory_changes ON CLUSTER '{cluster}'
AS openlog.inventory_changes_local
ENGINE = Distributed('{cluster}', openlog, inventory_changes_local, cityHash64(tenant_id, host_id));
