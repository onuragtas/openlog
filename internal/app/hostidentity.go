package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/ingest"
)

// startHostIdentityIngest makes ingest check host signatures (D-160). It returns nil in static auth mode (pool == nil),
// which has no organizations to bind keys in. The returned function waits for the final write of what was observed;
// call it before closing pool.
func startHostIdentityIngest(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, svc *ingest.Service, reg prometheus.Registerer, log *slog.Logger) (*hostidentity.Verifier, func()) {
	if pool == nil {
		return nil, func() {}
	}
	v := hostidentity.NewVerifier(hostidentity.NewPGStore(pool), hostidentity.Options{
		// As long as license keys, which come from the same database: neither outlives the other in an outage.
		MaxStale: cfg.AuthCache.MaxStale, Registerer: reg, Log: log.With("job", "host-identity"),
	})
	svc.SetHostIdentity(v)
	done := make(chan struct{})
	go func() { defer close(done); v.Run(ctx) }()
	return v, func() { <-done }
}

// startHostIdentityAPI enables /api/v1/host-identity. It does nothing in static auth mode.
func startHostIdentityAPI(pool *pgxpool.Pool, srv *api.Server) {
	if pool != nil {
		srv.SetHostIdentity(hostidentity.NewManager(hostidentity.NewPGStore(pool)))
	}
}
