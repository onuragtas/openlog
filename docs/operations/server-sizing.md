# Memory on a single server

A server with 4 CPUs and 8 GB runs openlog for about ten hosts. ClickHouse, Kafka, PostgreSQL and openlog share it, and by default ClickHouse may
take 90 % of the memory it sees. When memory runs out, Linux ends one of the processes, and it may be PostgreSQL.

So the installer sets limits on a **new** installation, by the memory of the server:

| Variable in `.env` | below 12 GB | 12–24 GB | from 24 GB |
|---|---|---|---|
| `OPENLOG_CLICKHOUSE_MEMORY` | `3g` | `8g` | no limit |
| `OPENLOG_CLICKHOUSE_MAX_SERVER_MEMORY` (bytes) | `2684354560` (2.5 GB) | `7516192768` (7 GB) | |
| `OPENLOG_CLICKHOUSE_MARK_CACHE` | `268435456` | `1073741824` | |
| `OPENLOG_CLICKHOUSE_INDEX_CACHE` | `134217728` | `536870912` | |
| `OPENLOG_CLICKHOUSE_OLD_PARTS_LIFETIME` (seconds) | `60` | | |
| `OPENLOG_CLICKHOUSE_CLEANUP_MAX_DELAY` (seconds) | `60` | | |
| `OPENLOG_PROCESSOR_FLUSH_INTERVAL` | `5s` | `5s` | `5s` |
| `OPENLOG_QUERY_MAX_MEMORY_USAGE` (bytes per query) | `1073741824` | | |
| `OPENLOG_KAFKA_MEMORY`, `OPENLOG_KAFKA_HEAP_OPTS` | `768m`, `-Xmx384m -Xms384m` | `1536m`, `-Xmx1G -Xms1G` | |
| `OPENLOG_MEMORY`, `OPENLOG_GOMEMLIMIT` | `1200m`, `900MiB` | `2g`, `1600MiB` | |
| `OPENLOG_POSTGRES_MEMORY` | `768m` | `1g` | |

An empty cell is the built-in default.

## On an existing installation

Nothing changes by itself: without these variables there are no limits, as before. When you re-run the installer on a server below 24 GB, it prints the
lines it would use. To apply them:

1. Add them to `/opt/openlog-server/.env`.
2. Re-run `install-server.sh`. It recreates the containers; agents keep what they cannot send in the meantime.

`openlog-updater` does not apply limits: an update changes only the image and the environment of `openlog`.

## What the values do

**ClickHouse needs 2.5 GB.** With less it refuses inserts under load. The two caches are 5 GB each by default and have to shrink with it.

**Limits alone are not enough on 8 GB.** ClickHouse keeps every part that a merge replaced for 8 minutes, in memory with the description of its columns,
and does not count that memory against its own limit. openlog writes small parts often, so thousands pile up. With only the limits set, the test below
ended with every insert refused, and it did not recover by itself. Keeping replaced parts for 60 seconds and writing every 5 seconds instead of every 2
solved it. The price: new data is visible about 7 seconds after it arrives instead of 3, and if the power fails within a minute after a merge, a
part that the disk had not written yet may be lost.

**One query may use 1 GB** instead of 2, so a few heavy queries at once do not take all of it. A query that needs more fails with a message.

## Tested

The 8 GB values, with all containers on 4 CPUs of an Apple silicon laptop, `openlog-loadgen` for 22 minutes: 30 hosts, 1500 log records and 1500 spans per
second, about ten times what ten hosts send. Four loops of heavy queries (sorting and grouping all logs, spans and metrics) ran without a pause for
5 minutes; then ClickHouse was stopped for 3 minutes and started again with the backlog waiting, and the heavy queries went on for 3 more minutes.

| | Only the limits set | The values above |
|---|---|---|
| Sent and stored | inserts refused, backlog still growing after the load ended | 1,978,500 log records and 1,980,000 spans, all stored |
| Inserts refused while ClickHouse ran | about 690, until it was restarted | none; 123 while it was stopped, all repeated |
| Backlog after the 3-minute stop | not worked off | gone when the heavy queries ended |
| Heavy queries refused for memory | about one in eight | 1 of about 6,900 |
| Highest memory | ClickHouse at its limit | ClickHouse 2.4 GB, Kafka 530 MB, openlog 340 MB, PostgreSQL 90 MB |

No container was ended or restarted for lack of memory. The values for 12–24 GB were not tested under load.

What this does not show: a real server with a slow disk, days of data, or the optional renderer and scanner next to it, which need up to 1.5 GB and
2 GB more.
