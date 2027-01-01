package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/version"
	"github.com/onuragtas/openlog/internal/vuln/apps"
)

// startAppVulnerabilities returns the leader task that matches the libraries of applications (OPENLOG_VULN_APPS_ENABLED, D-164). It shares
// the feed's address and the intervals with the matching of hosts.
func startAppVulnerabilities(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, conn clickhouse.Conn, reg prometheus.Registerer, log *slog.Logger) []leaderTask {
	if pool == nil || !cfg.Vuln.Enabled || !cfg.Vuln.AppsEnabled {
		return nil
	}
	log = log.With("job", "app-vulnerability-matcher")
	writers := &lazyShardedInserter{bootstrap: conn, log: log, opts: clickhouse.ShardedOptions{Conn: clickhouse.OptionsFromConfig(cfg.Common),
		Database: cfg.ClickHouseDatabase, Cluster: cfg.ClickHouseCluster}}
	writers.opts.Conn.MaxConns = 2
	writers.runCtx = context.WithoutCancel(ctx)
	var feed *apps.Feed
	if cfg.Vuln.FeedURL != "" {
		feed = apps.NewFeed(apps.FeedOptions{BaseURL: cfg.Vuln.FeedURL, Timeout: cfg.Vuln.FeedTimeout, UserAgent: "openlog/" + version.String(), Log: log})
	}
	m := apps.NewMatcher(conn, apps.NewStore(pool), writers, apps.Options{Database: cfg.ClickHouseDatabase, Interval: cfg.Vuln.MatchInterval,
		SyncInterval: cfg.Vuln.SyncInterval, Feed: feed, Log: log, Registerer: reg})
	return []leaderTask{{"app-vulnerability-matcher", m.Run}}
}
