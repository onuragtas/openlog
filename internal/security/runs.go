package security

import (
	"context"
	"errors"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// Run statuses.
const (
	RunReceiving = "receiving" // more requests of this run are expected
	RunComplete  = "complete"
	RunPartial   = "partial"
	RunFailed    = "failed"
)

// receivingTimeout is how long a run may go without its last request before it counts as failed.
const receivingTimeout = 6 * time.Hour

// Run is the result of one execution of a scanner, or one part of it.
type Run struct {
	// Scanner names the tool; it is the source of the findings.
	Scanner string
	// Key is the scanner's own id of this execution. Sending the same key again returns the stored result.
	Key string
	// Scopes is what the run looked at. Only a finding inside one of them can be reported, and only those can be resolved.
	Scopes []string
	// Status is complete, partial or failed. With More set it is ignored.
	Status string
	// More says that further requests with the same key follow. The run ends with the first request without it.
	More       bool
	StartedAt  time.Time
	FinishedAt time.Time
	Error      string
	// NextWithin is how soon the next run of these scopes is expected; past it a finding says that the scan stopped. 0 = unknown.
	NextWithin time.Duration
	// NotJudged are rules this run could not look at, such as those that need a permission the scanner lacks. Their findings stay as they are, also when the
	// run is complete.
	NotJudged []string
	Findings  []Observation
	APIKeyID  string
}

// RunResult is what a run did.
type RunResult struct {
	ID        string
	Scanner   string
	Key       string
	Scopes    []string
	Status    string
	StartedAt time.Time
	Findings  int
	Opened    int // new and reopened
	Resolved  int
	Error     string
	// Duplicate: the run had already finished, and this request changed nothing.
	Duplicate bool
}

func (r *Run) normalize(now time.Time) error {
	if !sourceName.MatchString(r.Scanner) || r.Scanner == SourceRules || r.Scanner == SourcePipeline {
		return invalid("run.scanner", "must match %s and not be %s or %s", sourceName, SourceRules, SourcePipeline)
	}
	if r.Key = oneLine(r.Key, 201); r.Key == "" || len(r.Key) > 200 {
		return invalid("run.id", "must be 1-200 bytes")
	}
	for i, sc := range r.Scopes {
		if sc = oneLine(sc, 600); sc == "" || len(sc) > 512 {
			return invalid("run.scope", "each scope must be 1-512 bytes")
		}
		r.Scopes[i] = sc
	}
	sort.Strings(r.Scopes)
	r.Scopes = slices.Compact(r.Scopes)
	if len(r.Scopes) == 0 || len(r.Scopes) > MaxScopes {
		return invalid("run.scope", "between 1 and %d scopes", MaxScopes)
	}
	if !r.More && r.Status != RunComplete && r.Status != RunPartial && r.Status != RunFailed {
		return invalid("run.status", "must be complete, partial or failed")
	}
	if r.StartedAt.IsZero() {
		return invalid("run.started_at", "is required")
	}
	if r.StartedAt.After(now.Add(5 * time.Minute)) {
		return invalid("run.started_at", "is in the future")
	}
	if r.StartedAt.After(now) {
		r.StartedAt = now // a clock that is slightly ahead
	}
	r.StartedAt = r.StartedAt.UTC().Truncate(time.Microsecond)
	if r.NextWithin < 0 || r.NextWithin > 366*24*time.Hour {
		return invalid("run.next_within_seconds", "must be between 0 and 366 days")
	}
	if len(r.Findings) > MaxFindingsPerWrite {
		return invalid("findings", "at most %d per request; send the rest with the same run id and more: true", MaxFindingsPerWrite)
	}
	if len(r.NotJudged) > 200 {
		return invalid("run.not_judged", "at most 200 rules")
	}
	r.Error = Clean(Mask(oneLine(r.Error, 2000)), 2000)
	for i := range r.Findings {
		o := &r.Findings[i]
		o.Source, o.Kind, o.ObservedAt = r.Scanner, KindState, r.StartedAt
		if o.Scope = oneLine(o.Scope, 600); o.Scope == "" && len(r.Scopes) == 1 {
			o.Scope = r.Scopes[0]
		}
		if !slices.Contains(r.Scopes, o.Scope) {
			return invalid("findings", "finding %d: scope must be one of the run's scopes", i)
		}
	}
	return nil
}

// ApplyRun records the result of a scanner and, when the run is complete, resolves what it no longer sees.
//
// Resolving needs all of: the run is complete, the finding is a state of this scanner in one of the run's scopes, this run did not
// report it, and nothing newer than the start of this run did.
func (s *Store) ApplyRun(ctx context.Context, orgID string, r Run) (RunResult, error) {
	res := RunResult{}
	r.Scopes = slices.Clone(r.Scopes)
	r.Findings = slices.Clone(r.Findings)
	if err := r.normalize(s.clock()); err != nil {
		return res, err
	}
	if err := s.markExploited(ctx, r.Findings); err != nil {
		return res, err
	}
	groups, err := groupObservations(r.Findings, s.clock())
	if err != nil {
		return res, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		res, err = s.applyRunTx(ctx, tx, orgID, &r, groups)
		return err
	})
	return res, err
}

func (s *Store) applyRunTx(ctx context.Context, tx pgx.Tx, orgID string, r *Run, groups []*group) (RunResult, error) {
	now := s.clock()
	res := RunResult{Scanner: r.Scanner, Key: r.Key, Scopes: r.Scopes, StartedAt: r.StartedAt}
	// Runs of one scope go one at a time, in a fixed lock order.
	if _, err := tx.Exec(ctx, `INSERT INTO security_scan_scopes (org_id, scanner, scope) SELECT $1, $2, unnest($3::text[]) ORDER BY 3
		ON CONFLICT DO NOTHING`, orgID, r.Scanner, r.Scopes); err != nil {
		return res, err
	}
	rows, err := tx.Query(ctx, `SELECT coalesce(last_complete_started_at, 'epoch') FROM security_scan_scopes
		WHERE org_id = $1 AND scanner = $2 AND scope = ANY($3) ORDER BY scope FOR UPDATE`, orgID, r.Scanner, r.Scopes)
	if err != nil {
		return res, err
	}
	stale := false
	for rows.Next() {
		var at time.Time
		if err := rows.Scan(&at); err != nil {
			rows.Close()
			return res, err
		}
		stale = stale || at.After(r.StartedAt)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	var (
		scopes  []string
		started time.Time
	)
	err = tx.QueryRow(ctx, `SELECT id::text, status, scopes, started_at, findings, opened, resolved, error FROM security_runs
		WHERE org_id = $1 AND scanner = $2 AND run_key = $3 FOR UPDATE`, orgID, r.Scanner, r.Key).
		Scan(&res.ID, &res.Status, &scopes, &started, &res.Findings, &res.Opened, &res.Resolved, &res.Error)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if stale {
			return res, ErrStaleRun
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_runs (org_id, scanner, run_key, scopes, status, started_at, api_key_id, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'receiving', $5, $6, $7, $7) RETURNING id::text`,
			orgID, r.Scanner, r.Key, r.Scopes, r.StartedAt, nullID(r.APIKeyID), now).Scan(&res.ID); err != nil {
			return res, err
		}
	case err != nil:
		return res, err
	default:
		if !slices.Equal(scopes, r.Scopes) || !started.Equal(r.StartedAt) {
			return res, invalid("run", "a run with this id has other scopes or another started_at")
		}
		if res.Status != RunReceiving {
			if r.More {
				return res, ErrRunFinished
			}
			res.Duplicate = true
			return res, nil
		}
		if stale {
			return res, ErrStaleRun
		}
	}

	seen, err := s.observeTx(ctx, tx, orgID, groups, res.ID)
	if err != nil {
		return res, err
	}
	res.Findings += len(groups)
	res.Opened += seen.Opened + seen.Reopened
	res.Status = RunReceiving
	if !r.More {
		res.Status, res.Error = r.Status, r.Error
	}
	if res.Status == RunComplete {
		if res.Resolved, err = s.resolveUnseen(ctx, tx, orgID, r, res.ID, now); err != nil {
			return res, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE security_runs SET status = $2, findings = $3, opened = $4, resolved = $5, error = $6,
		finished_at = CASE WHEN $2 = 'receiving' THEN NULL ELSE coalesce($7, $8::timestamptz) END, updated_at = $8 WHERE id = $1`,
		res.ID, res.Status, res.Findings, res.Opened, res.Resolved, res.Error, nullTime(r.FinishedAt), now); err != nil {
		return res, err
	}
	if r.More {
		return res, nil
	}
	return res, s.finishRun(ctx, tx, orgID, r, res.ID, now)
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// resolveUnseen closes the state findings of the run's scopes that the run did not report.
func (s *Store) resolveUnseen(ctx context.Context, tx pgx.Tx, orgID string, r *Run, runID string, now time.Time) (int, error) {
	// Locked in the same order as every other writer before they are changed.
	rows, err := tx.Query(ctx, `SELECT id::text FROM security_findings
		WHERE org_id = $1 AND source = $2 AND kind = 'state' AND scope = ANY($3) AND status <> 'resolved'
		  AND last_run_id IS DISTINCT FROM $4::uuid AND last_seen_at <= $5 AND NOT (rule_id = ANY($6)) ORDER BY fingerprint FOR UPDATE`,
		orgID, r.Scanner, r.Scopes, runID, r.StartedAt, list(r.NotJudged))
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return len(ids), resolveFixed(ctx, tx, orgID, ids, runID, r.StartedAt, now)
}

// resolveFixed resolves locked findings because a run showed that they are gone.
func resolveFixed(ctx context.Context, tx pgx.Tx, orgID string, ids []string, runID string, asOf, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE security_findings SET status = 'resolved', resolved_at = $2, resolved_by = NULL, resolve_reason = 'fixed',
		resolved_as_of = $3, accepted_until = NULL, digest_pending_since = NULL, updated_at = $2 WHERE id = ANY($1::uuid[])`, ids, now, asOf); err != nil {
		return err
	}
	b := &pgx.Batch{}
	for _, id := range ids {
		history(b, orgID, id, historyResolved, Actor{}, "", map[string]any{"reason": "fixed", "run_id": runID}, now)
	}
	return tx.SendBatch(ctx, b).Close()
}

// finishRun records the outcome per scope and keeps the findings about the scan itself: one that failed or stopped is a finding,
// because every "no problems" since then is a guess.
func (s *Store) finishRun(ctx context.Context, tx pgx.Tx, orgID string, r *Run, runID string, now time.Time) error {
	var due any
	if r.NextWithin > 0 {
		due = now.Add(r.NextWithin)
	}
	if _, err := tx.Exec(ctx, `UPDATE security_scan_scopes SET last_run_id = $4, last_status = $5, last_started_at = $6, last_finished_at = $7,
		last_complete_started_at = CASE WHEN $5 = 'complete' THEN $6 ELSE last_complete_started_at END, next_due_at = $8
		WHERE org_id = $1 AND scanner = $2 AND scope = ANY($3)`, orgID, r.Scanner, r.Scopes, runID, r.Status, r.StartedAt, now, due); err != nil {
		return err
	}
	solved := []string{RuleScanOverdue}
	if r.Status == RunComplete {
		solved = append(solved, RuleScanFailed)
	} else if err := s.reportScan(ctx, tx, orgID, r.Scanner, r.Scopes, RuleScanFailed, r.Status, r.Error, runID, now); err != nil {
		return err
	}
	return resolveScan(ctx, tx, orgID, r.Scanner, r.Scopes, solved, runID, now)
}

func scanScope(scanner, scope string) string { return "scan:" + scanner + "/" + scope }

// reportScan opens the pipeline's own finding about a scanner, one per scope.
func (s *Store) reportScan(ctx context.Context, tx pgx.Tx, orgID, scanner string, scopes []string, rule, status, detail, runID string, now time.Time) error {
	obs := make([]Observation, 0, len(scopes))
	for _, scope := range scopes {
		o := Observation{Source: SourcePipeline, RuleID: rule, Kind: KindState, Severity: SeverityMedium,
			Subject: Subject{Type: "scanner", ID: scanner}, Item: scope, Scope: oneLine(scanScope(scanner, scope), 600), ObservedAt: now,
			Title:       "Scan did not finish: " + scanner + ", " + scope,
			Description: "The last run of this scanner reported that it is " + status + ". Findings of this scope are kept as they were: what it did not look at is not known to be fixed.",
			Remediation: "Look at the scanner's own log, correct the cause and run it again. A complete run closes this finding.",
			Evidence:    []Evidence{{At: now, Text: orDefault(detail, "status: "+status)}}}
		if rule == RuleScanOverdue {
			o.Title = "Scan is overdue: " + scanner + ", " + scope
			o.Description = "This scanner announced another run and it has not come. Findings of this scope are kept as they were."
			o.Remediation = "Check that the scanner still runs. Its next finished run closes this finding."
		}
		obs = append(obs, o)
	}
	groups, err := groupObservations(obs, now)
	if err != nil {
		return err
	}
	_, err = s.observeTx(ctx, tx, orgID, groups, runID)
	return err
}

func resolveScan(ctx context.Context, tx pgx.Tx, orgID, scanner string, scopes, rules []string, runID string, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT id::text FROM security_findings WHERE org_id = $1 AND source = 'openlog' AND rule_id = ANY($2)
		AND subject_type = 'scanner' AND subject_id = $3 AND item = ANY($4) AND status <> 'resolved' ORDER BY fingerprint FOR UPDATE`,
		orgID, rules, scanner, maskAll(scopes))
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(ids) == 0 {
		return err
	}
	return resolveFixed(ctx, tx, orgID, ids, runID, now, now)
}

// maskAll is what normalize makes of the scopes when they are stored as items.
func maskAll(in []string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = Mask(v)
	}
	return out
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// SweepScans reports scans that stopped: runs that never sent their last request and scopes whose next run is overdue. It is safe to
// call from several processes.
func (s *Store) SweepScans(ctx context.Context) error {
	now := s.clock()
	type late struct{ org, scanner, scope string }
	rows, err := s.pool.Query(ctx, `SELECT org_id::text, scanner, scope FROM security_scan_scopes WHERE next_due_at < $1
		ORDER BY next_due_at LIMIT 200`, now)
	if err != nil {
		return err
	}
	overdue, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (late, error) {
		var l late
		return l, row.Scan(&l.org, &l.scanner, &l.scope)
	})
	if err != nil {
		return err
	}
	for _, l := range overdue {
		if err := s.inTx(ctx, func(tx pgx.Tx) error {
			// Cleared here so that it is reported once; the next run sets it again.
			tag, err := tx.Exec(ctx, `UPDATE security_scan_scopes SET next_due_at = NULL WHERE org_id = $1 AND scanner = $2 AND scope = $3 AND next_due_at < $4`,
				l.org, l.scanner, l.scope, now)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			return s.reportScan(ctx, tx, l.org, l.scanner, []string{l.scope}, RuleScanOverdue, "", "no run since the expected time", "", now)
		}); err != nil {
			return err
		}
	}

	type dead struct {
		id, org string
		run     Run
	}
	rows, err = s.pool.Query(ctx, `SELECT id::text, org_id::text, scanner, scopes, started_at FROM security_runs
		WHERE status = 'receiving' AND updated_at < $1 ORDER BY updated_at LIMIT 200`, now.Add(-receivingTimeout))
	if err != nil {
		return err
	}
	runs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dead, error) {
		var d dead
		return d, row.Scan(&d.id, &d.org, &d.run.Scanner, &d.run.Scopes, &d.run.StartedAt)
	})
	if err != nil {
		return err
	}
	for _, d := range runs {
		if err := s.inTx(ctx, func(tx pgx.Tx) error {
			// Scopes before the run, like ApplyRun. A newer complete run makes the abandoned one irrelevant.
			var newer bool
			if err := tx.QueryRow(ctx, `SELECT coalesce(bool_or(at > $4), false) FROM (SELECT last_complete_started_at AS at FROM security_scan_scopes
				WHERE org_id = $1 AND scanner = $2 AND scope = ANY($3) ORDER BY scope FOR UPDATE) s`,
				d.org, d.run.Scanner, d.run.Scopes, d.run.StartedAt).Scan(&newer); err != nil {
				return err
			}
			const msg = "the run stopped before its last request"
			tag, err := tx.Exec(ctx, `UPDATE security_runs SET status = 'failed', error = $2, finished_at = $3, updated_at = $3
				WHERE id = $1 AND status = 'receiving' AND updated_at < $4`, d.id, msg, now, now.Add(-receivingTimeout))
			if err != nil || tag.RowsAffected() == 0 || newer {
				return err
			}
			d.run.Status, d.run.Error = RunFailed, msg
			return s.finishRun(ctx, tx, d.org, &d.run, d.id, now)
		}); err != nil {
			return err
		}
	}
	return nil
}
