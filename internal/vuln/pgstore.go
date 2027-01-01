package vuln

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore is the PostgreSQL Catalog (migrations/postgres/0097_vulnerabilities.sql). The catalog is
// installation-wide rather than per organization: OSV advisories are public data and every tenant's hosts
// are matched against the same rows.
type PGStore struct{ pool *pgxpool.Pool }

var _ Catalog = (*PGStore)(nil)

// NewPGStore wraps a pool.
func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

// Upsert implements Catalog. An advisory is replaced whole — its ranges are deleted and rewritten — because
// a feed that drops a range means the range no longer applies, and merging would keep it forever.
func (s *PGStore) Upsert(ctx context.Context, source string, vulns []Vulnerability) error {
	if len(vulns) == 0 {
		return nil
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		now := time.Now().UTC()
		batch := &pgx.Batch{}
		for _, v := range vulns {
			batch.Queue(`INSERT INTO vulnerabilities (id, source, cve, aliases, summary, details, severity,
				score, vector, published, modified, references_, withdrawn, synced_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
				ON CONFLICT (id) DO UPDATE SET source = EXCLUDED.source, cve = EXCLUDED.cve,
					aliases = EXCLUDED.aliases, summary = EXCLUDED.summary, details = EXCLUDED.details,
					severity = EXCLUDED.severity, score = EXCLUDED.score, vector = EXCLUDED.vector,
					published = EXCLUDED.published, modified = EXCLUDED.modified,
					references_ = EXCLUDED.references_, withdrawn = EXCLUDED.withdrawn,
					synced_at = EXCLUDED.synced_at`,
				v.ID, source, v.CVE(), nonNil(v.Aliases), v.Summary, v.Details, v.Severity, clampScore(v.Score),
				v.Vector, nullTime(v.Published), nullTime(v.Modified), nonNil(v.References), v.Withdrawn, now)
			batch.Queue(`DELETE FROM vulnerability_affected WHERE vuln_id = $1`, v.ID)
			for _, a := range v.Affected {
				batch.Queue(`INSERT INTO vulnerability_affected (vuln_id, ecosystem, package, introduced, fixed, last_affected,
						subscription, urgency, module)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT DO NOTHING`,
					v.ID, a.Ecosystem, a.Package, a.Introduced, a.Fixed, a.LastAffected, a.Subscription, truncate(a.Urgency, 64), truncate(a.Module, 128))
			}
		}
		results := tx.SendBatch(ctx, batch)
		defer results.Close()
		for range batch.Len() {
			if _, err := results.Exec(); err != nil {
				return err
			}
		}
		return nil
	})
}

// Affected implements Catalog. A withdrawn advisory is left out, which is what withdrawing one means.
func (s *PGStore) Affected(ctx context.Context, release string, packages []string) ([]AffectedRow, error) {
	if release == "" || len(packages) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT a.vuln_id, a.ecosystem, a.package, a.introduced, a.fixed,
		a.last_affected, a.subscription, a.urgency, a.module, v.cve, v.severity, v.score, v.summary, v.aliases
		FROM vulnerability_affected a
		JOIN vulnerabilities v ON v.id = a.vuln_id
		WHERE a.ecosystem = $1 AND a.package = ANY($2) AND NOT v.withdrawn
		ORDER BY a.vuln_id, a.package, a.introduced, a.fixed`, release, packages)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AffectedRow{}
	for rows.Next() {
		var r AffectedRow
		if err := rows.Scan(&r.VulnID, &r.Ecosystem, &r.Package, &r.Introduced, &r.Fixed, &r.LastAffected, &r.Subscription,
			&r.Urgency, &r.Module, &r.CVE, &r.Severity, &r.Score, &r.Summary, &r.CVEs); err != nil {
			return nil, err
		}
		r.CVEs = slices.DeleteFunc(append(r.CVEs, r.VulnID), func(id string) bool { return !strings.HasPrefix(id, "CVE-") })
		out = append(out, r)
	}
	return out, rows.Err()
}

// Releases implements Catalog.
func (s *PGStore) Releases(ctx context.Context, releases []string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT r FROM unnest($1::text[]) AS r
		WHERE EXISTS (SELECT 1 FROM vulnerability_affected a WHERE a.ecosystem = r)`, releases)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out, err
}

// FeedEntries implements Catalog.
func (s *PGStore) FeedEntries(ctx context.Context, export string) (map[string]uint32, string, error) {
	var scope string
	err := s.pool.QueryRow(ctx, `SELECT coalesce((SELECT scope FROM vulnerability_sync WHERE source = $1 AND ecosystem = $2), '')`,
		SourceOSV, export).Scan(&scope)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, crc FROM vulnerability_feed_entries WHERE ecosystem = $1`, export)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := map[string]uint32{}
	for rows.Next() {
		var id string
		var crc int64
		if err := rows.Scan(&id, &crc); err != nil {
			return nil, "", err
		}
		out[id] = uint32(crc)
	}
	return out, scope, rows.Err()
}

// Remove implements Catalog.
func (s *PGStore) Remove(ctx context.Context, source string, ids []string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM vulnerabilities WHERE source = $1 AND id = ANY($2)`, source, ids)
	return err
}

// FinishExport implements Catalog.
func (s *PGStore) FinishExport(ctx context.Context, source, export, scope string, entries map[string]uint32) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `CREATE TEMPORARY TABLE feed_now (id text PRIMARY KEY, crc bigint) ON COMMIT DROP`); err != nil {
			return err
		}
		list := make([][]any, 0, len(entries))
		for id, crc := range entries {
			list = append(list, []any{id, int64(crc)})
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"feed_now"}, []string{"id", "crc"}, pgx.CopyFromRows(list)); err != nil {
			return err
		}
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{`ANALYZE feed_now`, nil},
			{`DELETE FROM vulnerability_feed_entries e WHERE e.ecosystem = $1 AND NOT EXISTS (SELECT 1 FROM feed_now n WHERE n.id = e.id)`, []any{export}},
			{`INSERT INTO vulnerability_feed_entries (ecosystem, id, crc) SELECT $1, id, crc FROM feed_now
				ON CONFLICT (ecosystem, id) DO UPDATE SET crc = EXCLUDED.crc WHERE vulnerability_feed_entries.crc <> EXCLUDED.crc`, []any{export}},
			// What the export has no longer, and what older versions stored from the frozen exports per release.
			{`DELETE FROM vulnerability_affected a USING vulnerabilities v WHERE v.id = a.vuln_id AND v.source = $1
				AND starts_with(a.ecosystem, $2) AND NOT EXISTS (SELECT 1 FROM feed_now n WHERE n.id = a.vuln_id)`, []any{source, export + ":"}},
			{`DELETE FROM vulnerabilities v WHERE v.source = $1 AND NOT EXISTS (SELECT 1 FROM vulnerability_affected a WHERE a.vuln_id = v.id)`, []any{source}},
			{`DELETE FROM vulnerability_sync WHERE source = $1 AND starts_with(ecosystem, $2)`, []any{source, export + ":"}},
			{`INSERT INTO vulnerability_sync (source, ecosystem, scope) VALUES ($1, $2, $3)
				ON CONFLICT (source, ecosystem) DO UPDATE SET scope = EXCLUDED.scope`, []any{source, export, scope}},
		} {
			if _, err := tx.Exec(ctx, q.sql, q.args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// Stats implements Catalog.
func (s *PGStore) Stats(ctx context.Context) (CatalogStats, error) {
	var st CatalogStats
	var last *time.Time
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM vulnerabilities),
		(SELECT count(*) FROM vulnerability_affected),
		(SELECT count(DISTINCT ecosystem) FROM vulnerability_affected),
		(SELECT max(synced_at) FROM vulnerability_sync WHERE source = 'osv')`).Scan(&st.Vulnerabilities, &st.AffectedRanges, &st.Ecosystems, &last)
	st.LastSyncedAt = last
	return st, err
}

// MarkSync implements Catalog. A failed sync leaves the count and the time of the last good one, because what that one stored
// is still what hosts are matched against.
func (s *PGStore) MarkSync(ctx context.Context, source, ecosystem string, at time.Time, count int, syncErr error) error {
	msg := ""
	if syncErr != nil {
		msg = truncate(syncErr.Error(), 1024)
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO vulnerability_sync (source, ecosystem, synced_at, count, error, succeeded_at)
		VALUES ($1, $2, $3, $4, $5, CASE WHEN $5 = '' THEN $3::timestamptz END)
		ON CONFLICT (source, ecosystem) DO UPDATE SET synced_at = EXCLUDED.synced_at, error = EXCLUDED.error,
			count = CASE WHEN EXCLUDED.error = '' THEN EXCLUDED.count ELSE vulnerability_sync.count END,
			succeeded_at = coalesce(EXCLUDED.succeeded_at, vulnerability_sync.succeeded_at)`, source, ecosystem, at.UTC(), count, msg)
	return err
}

// SyncStatus implements Catalog.
func (s *PGStore) SyncStatus(ctx context.Context) ([]SyncState, error) {
	rows, err := s.pool.Query(ctx, `SELECT source, ecosystem, synced_at, succeeded_at, count, error
		FROM vulnerability_sync ORDER BY ecosystem, source`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SyncState{}
	for rows.Next() {
		var st SyncState
		if err := rows.Scan(&st.Source, &st.Ecosystem, &st.SyncedAt, &st.SucceededAt, &st.Count, &st.Error); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

var _ ExploitCatalog = (*PGStore)(nil)

// ReplaceExploited implements ExploitCatalog. An entry CISA withdrew goes with the rest of the old catalog.
func (s *PGStore) ReplaceExploited(ctx context.Context, entries []ExploitedCVE) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM vulnerability_exploited`); err != nil {
			return err
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"vulnerability_exploited"}, []string{"cve", "name", "date_added", "due_date", "ransomware"},
			pgx.CopyFromSlice(len(entries), func(i int) ([]any, error) {
				e := entries[i]
				return []any{e.CVE, e.Name, e.DateAdded, nullTime(e.DueDate), e.Ransomware}, nil
			}))
		return err
	})
}

// ReplaceEPSS implements ExploitCatalog. The file scores every CVE there is; only those a stored advisory names are kept.
func (s *PGStore) ReplaceEPSS(ctx context.Context, scores []EPSSScore, date time.Time) (int, error) {
	kept := 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `CREATE TEMPORARY TABLE epss_feed (cve text, score real, percentile real) ON COMMIT DROP`); err != nil {
			return err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"epss_feed"}, []string{"cve", "score", "percentile"},
			pgx.CopyFromSlice(len(scores), func(i int) ([]any, error) {
				return []any{scores[i].CVE, scores[i].Score, scores[i].Percentile}, nil
			})); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM vulnerability_epss`); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO vulnerability_epss (cve, score, percentile, score_date)
			SELECT f.cve, f.score, f.percentile, $1 FROM epss_feed f
			WHERE f.cve IN (SELECT cve FROM vulnerabilities UNION SELECT unnest(aliases) FROM vulnerabilities)
			ON CONFLICT (cve) DO NOTHING`, date)
		kept = int(tag.RowsAffected())
		return err
	})
	return kept, err
}

// Exploitation implements ExploitCatalog.
func (s *PGStore) Exploitation(ctx context.Context, vulnIDs []string) (map[string]Exploitation, error) {
	out := make(map[string]Exploitation, len(vulnIDs))
	if len(vulnIDs) == 0 {
		return out, nil
	}
	// "No" means "CISA does not list it", which can only be said once there is a list.
	var listed bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM vulnerability_exploited)`).Scan(&listed); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT v.id, min(k.date_added), coalesce(bool_or(k.ransomware), false), max(e.score), max(e.percentile)
		FROM vulnerabilities v
		CROSS JOIN LATERAL unnest(array_append(v.aliases, v.cve)) AS c(cve)
		LEFT JOIN vulnerability_exploited k ON k.cve = c.cve
		LEFT JOIN vulnerability_epss e ON e.cve = c.cve
		WHERE v.id = ANY($1) AND c.cve LIKE 'CVE-%' GROUP BY v.id`, vulnIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var since *time.Time
		var score, percentile *float32
		x := Exploitation{Exploited: Unknown, EPSS: -1, Percentile: -1}
		if err := rows.Scan(&id, &since, &x.Ransomware, &score, &percentile); err != nil {
			return nil, err
		}
		switch {
		case since != nil:
			x.Exploited, x.Since = Yes, *since
		case listed:
			x.Exploited = No
		}
		if score != nil && percentile != nil {
			x.EPSS, x.Percentile = float64(*score), float64(*percentile)
		}
		out[id] = x
	}
	return out, rows.Err()
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC()
}

func clampScore(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 10:
		return 10
	}
	return v
}
