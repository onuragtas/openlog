package apps

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/vuln"
)

// Source marks the advisories of the language ecosystems in the catalog, apart from those of the distributions: each sync cleans up
// after itself and must not touch the other's.
const Source = "osv-apps"

// Advisory is one affected range of a library with what is needed of its advisory.
type Advisory struct {
	vuln.Affected
	ID       string
	CVE      string
	Aliases  []string
	Severity string
	Score    float64
	Summary  string
}

// Catalog is what the matcher needs of the stored advisories.
type Catalog interface {
	// Upsert stores advisories, replacing those with the same ids.
	Upsert(ctx context.Context, source string, vulns []vuln.Vulnerability) error
	// MarkSync records the outcome of a sync.
	MarkSync(ctx context.Context, source, ecosystem string, at time.Time, count int, err error) error
	// Synced returns the last complete sync per ecosystem.
	Synced(ctx context.Context) (map[string]time.Time, error)
	// Checked returns the libraries of an ecosystem that the last complete sync looked for.
	Checked(ctx context.Context, ecosystem string) (map[string]bool, error)
	// Finish ends a complete sync: seen are all advisories it kept, names the libraries it looked for.
	Finish(ctx context.Context, ecosystem string, seen, names []string, at time.Time) error
	// Advisories returns the ranges of the named libraries.
	Advisories(ctx context.Context, ecosystem string, names []string) ([]Advisory, error)
	// Exploitation answers for the ids what is known of their exploitation.
	Exploitation(ctx context.Context, ids []string) (map[string]vuln.Exploitation, error)
}

// Store is the PostgreSQL Catalog.
type Store struct {
	*vuln.PGStore
	pool *pgxpool.Pool
}

var _ Catalog = (*Store)(nil)

// NewStore wraps a pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{PGStore: vuln.NewPGStore(pool), pool: pool} }

// Synced implements Catalog.
func (s *Store) Synced(ctx context.Context) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, `SELECT ecosystem, succeeded_at FROM vulnerability_sync WHERE source = $1 AND succeeded_at IS NOT NULL`, Source)
	if err != nil {
		return nil, err
	}
	out := map[string]time.Time{}
	var eco string
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&eco, &at}, func() error { out[eco] = at; return nil })
	return out, err
}

// Checked implements Catalog.
func (s *Store) Checked(ctx context.Context, ecosystem string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT package FROM vulnerability_app_packages WHERE ecosystem = $1`, ecosystem)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out, err
}

// Finish implements Catalog.
func (s *Store) Finish(ctx context.Context, ecosystem string, seen, names []string, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		// What the export no longer says about this ecosystem, or says about a library that nobody uses any more.
		b.Queue(`DELETE FROM vulnerability_affected a USING vulnerabilities v WHERE v.id = a.vuln_id AND v.source = $1 AND a.ecosystem = $2
			AND NOT (a.vuln_id = ANY($3) AND a.package = ANY($4))`, Source, ecosystem, seen, names)
		b.Queue(`DELETE FROM vulnerabilities v WHERE v.source = $1 AND NOT EXISTS (SELECT 1 FROM vulnerability_affected a WHERE a.vuln_id = v.id)`, Source)
		b.Queue(`DELETE FROM vulnerability_app_packages WHERE ecosystem = $1`, ecosystem)
		b.Queue(`INSERT INTO vulnerability_app_packages (ecosystem, package, checked_at) SELECT $1, n, $3 FROM unnest($2::text[]) AS n ON CONFLICT DO NOTHING`,
			ecosystem, names, at)
		return tx.SendBatch(ctx, b).Close()
	})
}

// Advisories implements Catalog.
func (s *Store) Advisories(ctx context.Context, ecosystem string, names []string) ([]Advisory, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.package, a.introduced, a.fixed, a.last_affected, v.id, v.cve, v.aliases, v.severity, v.score, v.summary
		FROM vulnerability_affected a JOIN vulnerabilities v ON v.id = a.vuln_id
		WHERE v.source = $1 AND a.ecosystem = $2 AND a.package = ANY($3) AND NOT v.withdrawn ORDER BY v.id, a.introduced, a.fixed`, Source, ecosystem, names)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Advisory, error) {
		var a Advisory
		a.Ecosystem = ecosystem
		return a, row.Scan(&a.Package, &a.Introduced, &a.Fixed, &a.LastAffected, &a.ID, &a.CVE, &a.Aliases, &a.Severity, &a.Score, &a.Summary)
	})
}
