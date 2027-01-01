package app

import (
	"context"
	"log/slog"
	"net"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/synthetics"
	"github.com/onuragtas/openlog/internal/version"
)

// ownServices are what a check must not reach: the databases hold the data of every organization, and the admin port and the
// renderer are not for members.
func ownServices(cfg config.Config, pool *pgxpool.Pool) []synthetics.OwnService {
	out := []synthetics.OwnService{synthetics.ServiceAt(cfg.AdminAddr)}
	for _, a := range cfg.ClickHouseAddr {
		out = append(out, synthetics.ServiceAt(a, 8123, 8443, 9000, 9440, 9009))
	}
	for _, a := range cfg.KafkaBrokers {
		out = append(out, synthetics.ServiceAt(a, 9092, 9093))
	}
	pg := pool.Config().ConnConfig
	out = append(out, synthetics.OwnService{Host: pg.Host, Ports: []uint16{pg.Port}})
	for _, f := range pg.Fallbacks {
		out = append(out, synthetics.OwnService{Host: f.Host, Ports: []uint16{f.Port}})
	}
	if u, err := url.Parse(cfg.Renderer.URL); err == nil && u.Host != "" {
		port := u.Port()
		if port == "" {
			port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
		}
		out = append(out, synthetics.ServiceAt(net.JoinHostPort(u.Hostname(), port)))
	}
	return out
}

// startSynthetics enables /api/v1/synthetics/* and returns the leader tasks of the scheduled outside-in
// checks (OPENLOG_SYNTHETICS_ENABLED, D-132): the scheduler that runs due checks and the writer that stores
// their results. Postgres auth mode only.
//
// Both are leader tasks, so exactly one pod schedules checks; the claim in PostgreSQL (FOR UPDATE SKIP
// LOCKED plus advancing next_run_at) is what guarantees it even while leadership moves between pods.
func startSynthetics(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, conn clickhouse.Conn, srv *api.Server,
	reg prometheus.Registerer, log *slog.Logger) []leaderTask {
	if pool == nil || !cfg.Synthetics.Enabled {
		return nil
	}
	s := cfg.Synthetics
	keys, err := alertKeyring(cfg) // a broken key has already stopped the alerting API
	if err != nil {
		log.Error("synthetic monitoring: header values are stored without encryption", "err", err)
	}
	if !keys.Configured() {
		log.Warn("OPENLOG_SECRETS_KEY is not set: secret header values of synthetic checks are hidden in the API but stored without encryption")
	}
	store := synthetics.NewPGStore(pool, keys)
	srv.SetSynthetics(store)

	allowPrivate := cfg.SyntheticsAllowPrivateNetworks()
	if allowPrivate && cfg.API.Auth.SignupEnabled {
		log.Warn("OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS=true with sign-up enabled: organization members can make the api request internal addresses")
	}

	// Results are written with direct shard inserts, like the alert evaluation history: the writer is created
	// on the first insert, so the api starts (and checks run) while ClickHouse or its topology is unavailable.
	// It outlives a single leadership term on purpose; a later term reuses the same connections.
	writers := &lazyShardedInserter{bootstrap: conn, log: log.With("job", "synthetics-results"),
		opts: clickhouse.ShardedOptions{Conn: clickhouse.OptionsFromConfig(cfg.Common), Database: cfg.ClickHouseDatabase,
			Cluster: cfg.ClickHouseCluster}}
	writers.opts.Conn.MaxConns = 2
	writers.runCtx = context.WithoutCancel(ctx)

	writer := synthetics.NewWriter(writers, synthetics.WriterOptions{Log: log.With("job", "synthetics-results"), Registerer: reg})
	// An installation whose internal endpoints carry certificates of its own CA trusts it here; without the
	// file only the system roots are trusted, and a tls check of such an endpoint reports it as untrusted.
	roots, err := synthetics.RootCAs(s.CAFile)
	if err != nil {
		log.Error("synthetic monitoring: OPENLOG_SYNTHETICS_CA_FILE could not be read; only the system roots are trusted",
			"file", s.CAFile, "error", err)
	}
	checker := synthetics.NewChecker(synthetics.CheckerOptions{
		AllowPrivateNetworks: allowPrivate, Own: synthetics.NewOwnServices(ownServices(cfg, pool)...), MaxResponseBytes: s.MaxResponseBytes, MaxRedirects: s.MaxRedirects,
		UserAgent: "openlog-synthetics/" + version.String(), RootCAs: roots,
	})
	runner := synthetics.NewRunner(store, checker, writer, synthetics.RunnerOptions{
		MaxConcurrent: s.MaxConcurrent, TenantMaxConcurrent: s.TenantMaxConcurrent,
		Log: log.With("job", "synthetics-scheduler"), Registerer: reg,
	})
	log.Info("synthetic monitoring enabled", "max_concurrent", s.MaxConcurrent,
		"tenant_max_concurrent", s.TenantMaxConcurrent, "allow_private_networks", allowPrivate)
	return []leaderTask{
		{"synthetics-scheduler", runner.Run},
		{"synthetics-results", writer.Run},
		{"synthetics-secrets", func(ctx context.Context) { sealSyntheticHeaders(ctx, store, keys, log) }},
	}
}

// sealSyntheticHeaders encrypts the secret header values that were stored before there was a key or a place for them. The first round waits an
// hour: an update that is taken back at once finds the checks as the older version knows them.
func sealSyntheticHeaders(ctx context.Context, store *synthetics.PGStore, keys *secrets.Keyring, log *slog.Logger) {
	if !keys.Configured() {
		<-ctx.Done()
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
		changed, failed, _, err := store.SealHeaders(ctx, false)
		if err != nil && ctx.Err() == nil {
			log.Warn("cannot encrypt the header values of synthetic checks", "err", err)
		}
		if changed > 0 || failed > 0 {
			log.Info("encrypted the header values of synthetic checks", "checks", changed, "unreadable", failed)
		}
	}
}
