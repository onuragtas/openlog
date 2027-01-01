package security

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/onuragtas/openlog/internal/scantarget"
)

const scanTargetSelect = `SELECT t.id::text, t.kind, t.ref, t.name, t.address, t.options, t.enabled, t.interval_days, t.verify_token, t.verify_method, t.verified_at,
	t.verify_error, coalesce(u.email, ''), t.created_at,
	(SELECT coalesce(jsonb_agg(jsonb_build_object('Scan', c.scan, 'NextRunAt', c.next_run_at, 'Requested', c.requested, 'LastStatus', coalesce(x.last_status, ''),
		'LastFinishedAt', x.last_finished_at, 'LastCompleteAt', x.last_complete_started_at) ORDER BY c.scan), '[]')
	 FROM security_scan_checks c LEFT JOIN security_scan_scopes x ON x.org_id = c.org_id AND x.scanner = 'openlog-' || c.scan AND x.scope = t.kind || ':' || t.ref
	 WHERE c.target_id = t.id)
	FROM security_scan_targets t LEFT JOIN users u ON u.id = t.created_by`

func scanScanTarget(row pgx.CollectableRow) (ScanTarget, error) {
	var (
		t               ScanTarget
		options, checks []byte
	)
	if err := row.Scan(&t.ID, &t.Kind, &t.Ref, &t.Name, &t.Address, &options, &t.Enabled, &t.IntervalDays, &t.VerifyToken, &t.VerifyMethod, &t.VerifiedAt,
		&t.VerifyError, &t.CreatedBy, &t.CreatedAt, &checks); err != nil {
		return t, err
	}
	return t, errors.Join(json.Unmarshal(options, &t.Options), json.Unmarshal(checks, &t.Checks))
}

// scope names what a scan of the target looks at.
func (t *ScanTarget) scope() string { return t.Kind + ":" + t.Ref }

// ScanTargets lists the organization's targets.
func (s *Store) ScanTargets(ctx context.Context, orgID string) ([]ScanTarget, error) {
	rows, err := s.pool.Query(ctx, scanTargetSelect+` WHERE t.org_id = $1 ORDER BY t.kind, lower(t.name), t.ref`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanScanTarget)
}

// ScanTarget returns one target.
func (s *Store) ScanTarget(ctx context.Context, orgID, id string) (*ScanTarget, error) {
	rows, err := s.pool.Query(ctx, scanTargetSelect+` WHERE t.org_id = $1 AND t.id::text = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	t, err := pgx.CollectExactlyOneRow(rows, scanScanTarget)
	return &t, mapErr(err)
}

// AddScanTarget allows a target. in.Ref and in.Address must come from the checks of package scantarget; for a host the caller has also
// checked that the host reports that address. A domain is not scanned before SetScanVerification.
func (s *Store) AddScanTarget(ctx context.Context, orgID string, in ScanTarget, a Actor) (*ScanTarget, error) {
	scans := scantarget.Scans[in.Kind]
	if len(scans) == 0 {
		return nil, invalid("kind", "must be host, domain, image, github or network")
	}
	if in.IntervalDays < 1 || in.IntervalDays > 90 {
		return nil, invalid("interval_days", "must be between 1 and 90")
	}
	if err := in.Options.normalize(in.Kind); err != nil {
		return nil, err
	}
	in.Name = oneLine(in.Name, 300)
	token := ""
	if in.Kind == scantarget.KindDomain {
		raw := make([]byte, 20)
		if _, err := rand.Read(raw); err != nil {
			return nil, err
		}
		token = hex.EncodeToString(raw)
	}
	now := s.clock()
	var id string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// The row serializes additions, so that two of them cannot both be the last one that fits.
		if _, err := tx.Exec(ctx, `INSERT INTO security_scan_settings (org_id) VALUES ($1) ON CONFLICT (org_id) DO UPDATE SET org_id = EXCLUDED.org_id`, orgID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_scan_targets WHERE org_id = $1`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxScanTargets {
			return ErrLimit
		}
		err := tx.QueryRow(ctx, `INSERT INTO security_scan_targets (org_id, kind, ref, name, address, options, interval_days, verify_token, created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10) RETURNING id::text`, orgID, in.Kind, in.Ref, in.Name, in.Address, in.Options, in.IntervalDays, token,
			nullID(a.UserID), now).Scan(&id)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_scan_checks (target_id, org_id, scan, next_run_at) SELECT $1, $2, unnest($3::text[]), $4`, id, orgID, scans, now)
		audit(b, orgID, a, "security.scanner.target.create", "security_scan_target", id, map[string]any{"kind": in.Kind, "ref": in.Ref, "address": in.Address, "interval_days": in.IntervalDays})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.ScanTarget(ctx, orgID, id)
}

// stopScans ends what runs or is expected of a target.
func stopScans(b *pgx.Batch, orgID string, t *ScanTarget, reason string) {
	b.Queue(`UPDATE security_scan_scopes SET next_due_at = NULL WHERE org_id = $1 AND scope = $2 AND scanner LIKE 'openlog-%'`, orgID, t.scope())
	b.Queue(`UPDATE security_scan_jobs SET cancel_reason = $3 WHERE org_id = $1 AND target_id = $2 AND status = 'running' AND cancel_reason = ''`, orgID, t.ID, reason)
}

// UpdateScanTarget changes how often a target is scanned, whether, and its options. What it is cannot change: that is another target.
func (s *Store) UpdateScanTarget(ctx context.Context, orgID, id string, enabled bool, intervalDays int, opts ScanOptions, a Actor) (*ScanTarget, error) {
	t, err := s.ScanTarget(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if intervalDays < 1 || intervalDays > 90 {
		return nil, invalid("interval_days", "must be between 1 and 90")
	}
	if err := opts.normalize(t.Kind); err != nil {
		return nil, err
	}
	b := &pgx.Batch{}
	b.Queue(`UPDATE security_scan_targets SET enabled = $3, interval_days = $4, options = $5, updated_at = $6 WHERE org_id = $1 AND id = $2`, orgID, t.ID, enabled, intervalDays, opts, s.clock())
	if !enabled {
		stopScans(b, orgID, t, "the target was switched off")
	}
	audit(b, orgID, a, "security.scanner.target.update", "security_scan_target", t.ID, map[string]any{"kind": t.Kind, "ref": t.Ref, "enabled": enabled, "interval_days": intervalDays, "options": opts})
	if err := s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() }); err != nil {
		return nil, err
	}
	return s.ScanTarget(ctx, orgID, id)
}

// DeleteScanTarget stops scanning a target. Its findings stay as they are: nobody has looked whether they are fixed.
func (s *Store) DeleteScanTarget(ctx context.Context, orgID, id string, a Actor) error {
	t, err := s.ScanTarget(ctx, orgID, id)
	if err != nil {
		return err
	}
	b := &pgx.Batch{}
	stopScans(b, orgID, t, "the target was removed")
	b.Queue(`DELETE FROM security_scan_targets WHERE org_id = $1 AND id = $2`, orgID, t.ID)
	b.Queue(`DELETE FROM security_scan_fact_sets WHERE org_id = $1 AND scope = $2`, orgID, t.scope()) // whoever adds it again begins with what is there then
	audit(b, orgID, a, "security.scanner.target.delete", "security_scan_target", t.ID, map[string]any{"kind": t.Kind, "ref": t.Ref})
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// SetScanVerification records the result of looking for a domain's proof: method "" = not found, and reason says why. A proof that is
// gone takes the permission away.
func (s *Store) SetScanVerification(ctx context.Context, orgID, id, method, reason string, a Actor) error {
	now := s.clock()
	b := &pgx.Batch{}
	if method == "" {
		b.Queue(`UPDATE security_scan_targets SET verified_at = NULL, verify_method = '', verify_error = $3, updated_at = $4 WHERE org_id = $1 AND id::text = $2`, orgID, id, oneLine(reason, 500), now)
	} else {
		b.Queue(`UPDATE security_scan_targets SET verified_at = $4, verify_method = $3, verify_error = '', updated_at = $4 WHERE org_id = $1 AND id::text = $2`, orgID, id, method, now)
	}
	if a.UserID != "" && method != "" {
		audit(b, orgID, a, "security.scanner.target.verify", "security_scan_target", id, map[string]any{"method": method})
	}
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// RequestScan makes the scans of a target due now, outside the time window too.
func (s *Store) RequestScan(ctx context.Context, orgID, id string, a Actor) error {
	t, err := s.ScanTarget(ctx, orgID, id)
	if err != nil {
		return err
	}
	if !t.Enabled || (t.Kind == scantarget.KindDomain && t.VerifiedAt == nil) {
		return ErrConflict
	}
	b := &pgx.Batch{}
	b.Queue(`UPDATE security_scan_checks SET next_run_at = $3, requested = true WHERE org_id = $1 AND target_id = $2`, orgID, t.ID, s.clock())
	audit(b, orgID, a, "security.scanner.target.run", "security_scan_target", t.ID, map[string]any{"kind": t.Kind, "ref": t.Ref})
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// ScannerEngine is what a scanner says about one of its programs.
type ScannerEngine struct {
	Scan    string `json:"scan"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Feed    string `json:"feed"`
	Ready   bool   `json:"ready"`
	Error   string `json:"error"`
}

// Scanner is a process that asked for work.
type Scanner struct {
	ID         string
	Instance   string
	Version    string
	Engines    []ScannerEngine
	State      string
	LastSeenAt time.Time
	// Environment are the settings it has from its environment, which win over the console's (normalizeEnvironment).
	Environment map[string]string
	// Enrolled: it got its key for a code. Otherwise a person created the key.
	Enrolled   bool
	KeyRevoked bool
}

func (x *Scanner) normalize() error {
	if x.Instance = oneLine(x.Instance, 100); x.Instance == "" {
		return invalid("instance", "is required")
	}
	x.Version, x.State = oneLine(x.Version, 100), oneLine(x.State, 500)
	if len(x.Engines) > 10 {
		return invalid("engines", "at most 10")
	}
	x.Engines = slices.Clone(x.Engines)
	for i := range x.Engines {
		e := &x.Engines[i]
		e.Scan, e.Name, e.Version, e.Feed, e.Error = oneLine(e.Scan, 20), oneLine(e.Name, 50), oneLine(e.Version, 100), oneLine(e.Feed, 100), oneLine(e.Error, 300)
	}
	return nil
}

// SeeScanner records that the scanner with this key asked, and returns its name: an enrolled scanner has the one it got with its key,
// whatever it says now.
func (s *Store) SeeScanner(ctx context.Context, orgID, apiKeyID string, x Scanner) (string, error) {
	if err := x.normalize(); err != nil {
		return "", err
	}
	if x.Engines == nil {
		x.Engines = []ScannerEngine{}
	}
	now, name := s.clock(), ""
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockScanners(ctx, tx, orgID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT instance FROM security_scanner_enrollments WHERE org_id = $1 AND api_key_id = $2`, orgID, nullID(apiKeyID)).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			name, err = freeScannerName(ctx, tx, orgID, x.Instance, apiKeyID, now)
		}
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_scanners (org_id, instance, version, engines, state, last_seen_at, api_key_id, environment) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (org_id, instance) DO UPDATE SET version = EXCLUDED.version, engines = EXCLUDED.engines, state = EXCLUDED.state, last_seen_at = EXCLUDED.last_seen_at,
			api_key_id = EXCLUDED.api_key_id, environment = EXCLUDED.environment`,
			orgID, name, x.Version, x.Engines, x.State, now, nullID(apiKeyID), normalizeEnvironment(x.Environment))
		// A container gets a new name when it is created again; and a key must not fill the table with names. An enrolled scanner stays
		// until somebody removes it, however long it is silent: it has a key that works.
		b.Queue(`DELETE FROM security_scanners s WHERE s.org_id = $1 AND (s.last_seen_at < $2 OR s.instance IN (SELECT instance FROM security_scanners WHERE org_id = $1
			ORDER BY last_seen_at DESC, instance OFFSET 10)) AND NOT EXISTS (SELECT 1 FROM security_scanner_enrollments e JOIN api_keys k ON k.id = e.api_key_id
			WHERE e.api_key_id = s.api_key_id AND k.revoked_at IS NULL)`, orgID, now.Add(-7*24*time.Hour))
		return tx.SendBatch(ctx, b).Close()
	})
	return name, err
}

// Scanners lists the enrolled scanners and those that asked for work in the last week, newest first.
func (s *Store) Scanners(ctx context.Context, orgID string) ([]Scanner, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id::text, s.instance, s.version, s.engines, s.state, s.last_seen_at, s.environment, e.id IS NOT NULL, coalesce(k.revoked_at IS NOT NULL, false)
		FROM security_scanners s LEFT JOIN api_keys k ON k.id = s.api_key_id LEFT JOIN security_scanner_enrollments e ON e.api_key_id = s.api_key_id
		WHERE s.org_id = $1 ORDER BY s.last_seen_at DESC, s.instance`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Scanner, error) {
		var (
			x   Scanner
			raw []byte
		)
		if err := row.Scan(&x.ID, &x.Instance, &x.Version, &raw, &x.State, &x.LastSeenAt, &x.Environment, &x.Enrolled, &x.KeyRevoked); err != nil {
			return x, err
		}
		return x, json.Unmarshal(raw, &x.Engines)
	})
}
