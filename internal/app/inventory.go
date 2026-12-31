package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/inventory"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
)

// startInventoryChanges returns the leader task that compares the inventory snapshots of every host and records what
// changed (D-159). Two pods doing it would write the same rows, which replace one another, so what the leader lock saves
// is the reading and not the correctness.
func startInventoryChanges(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, conn clickhouse.Conn,
	reg prometheus.Registerer, log *slog.Logger) []leaderTask {
	if pool == nil { // static mode has no leader
		return nil
	}
	log = log.With("job", "inventory-changes")
	writers := &lazyShardedInserter{bootstrap: conn, log: log,
		opts: clickhouse.ShardedOptions{Conn: clickhouse.OptionsFromConfig(cfg.Common), Database: cfg.ClickHouseDatabase,
			Cluster: cfg.ClickHouseCluster}}
	writers.opts.Conn.MaxConns = 2
	writers.runCtx = context.WithoutCancel(ctx)
	differ := inventory.NewDiffer(conn, writers, inventory.DifferOptions{Database: cfg.ClickHouseDatabase, Log: log, Registerer: reg})
	return []leaderTask{{"inventory-changes", differ.Run}}
}
