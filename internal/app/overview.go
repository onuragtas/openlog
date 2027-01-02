package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/overview"
)

// startOverview keeps how people arrange the start page (docs/contracts/api.md "Overview", D-205; postgres auth mode only).
func startOverview(pool *pgxpool.Pool, srv *api.Server) {
	if pool != nil {
		srv.SetOverview(overview.PGStore{Pool: pool})
	}
}
