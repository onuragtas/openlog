package security

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// The life of a scan: ScanDue finds it, the caller checks the target again, StartScan hands it out, ScanHeartbeat keeps it, the results
// go through ApplyRun with the job's id as run key, and FinishScan ends it. A scanner that stops answering is found by SweepScanJobs,
// which reports the run as failed: an unfinished scan never closes a finding.
const (
	scanLease = 2 * time.Minute
	// minScanTime is what has to be left of the time window to start one more scan.
	minScanTime = 5 * time.Minute
	// scanSlack makes a scan due half a day early, so that it belongs to the same night every time instead of drifting past the window.
	scanSlack = 12 * time.Hour
	// scanOverdue is how long after its due time a scan may still wait for its turn.
	scanOverdue = 7 * 24 * time.Hour
	// scanReport is how long after its deadline a scan may still send what it found. Then it is over, whatever the scanner says.
	scanReport = 15 * time.Minute
	// maxScanFindings bounds what one scan can write.
	maxScanFindings = 20000
)

// Reasons why there is nothing to do, in words for the scanner's log and the console.
const (
	ScanIdleDisabled = "scanning is switched off"
	ScanIdleBusy     = "another scan is running"
	ScanIdleWindow   = "outside the time window"
	ScanIdleNothing  = "nothing is due"
)

// ScanJob is one scan.
type ScanJob struct {
	ID              string
	TargetID        string
	Kind, Ref, Name string
	Scan            string
	Scope           string
	Status          string
	Addresses       []string
	SourceAddresses []string
	Instance        string
	StartedAt       time.Time
	DeadlineAt      time.Time
	FinishedAt      *time.Time
	Phase           string
	Progress        int
	CancelReason    string
	Error           string
	Findings        int
	Suppressed      int
	IntervalDays    int  // of the target now; 0 = it is no longer scanned
	Light           bool // runs outside the time window (scan_facts.go)
	switchedOff     bool // this kind of scan, in the console
	apiKeyID        string
	leaseUntil      time.Time
}

const scanJobSelect = `SELECT j.id::text, coalesce(j.target_id::text, ''), j.kind, j.ref, j.name, j.scan, j.scope, j.status, j.addresses, j.source_addresses, j.instance,
	j.started_at, j.deadline_at, j.finished_at, j.phase, j.progress, j.cancel_reason, j.error, j.findings, j.suppressed, coalesce(j.api_key_id::text, ''), j.lease_until,
	CASE WHEN t.enabled AND x.enabled THEN t.interval_days ELSE 0 END, j.scan = ANY(coalesce(o.disabled_scans, '{}')), j.light FROM security_scan_jobs j
	LEFT JOIN security_scan_targets t ON t.id = j.target_id LEFT JOIN security_scan_settings x ON x.org_id = j.org_id LEFT JOIN security_scan_options o ON o.org_id = j.org_id`

func scanScanJob(row pgx.CollectableRow) (ScanJob, error) {
	var j ScanJob
	err := row.Scan(&j.ID, &j.TargetID, &j.Kind, &j.Ref, &j.Name, &j.Scan, &j.Scope, &j.Status, &j.Addresses, &j.SourceAddresses, &j.Instance, &j.StartedAt, &j.DeadlineAt,
		&j.FinishedAt, &j.Phase, &j.Progress, &j.CancelReason, &j.Error, &j.Findings, &j.Suppressed, &j.apiKeyID, &j.leaseUntil, &j.IntervalDays, &j.switchedOff, &j.Light)
	return j, err
}

// Subject is what the findings of the scan are about.
func (j *ScanJob) Subject() Subject { return Subject{Type: j.Kind, ID: j.Ref, Name: j.Name} }

// NextWithin is how soon the next run is expected.
func (j *ScanJob) NextWithin() time.Duration {
	if j.IntervalDays == 0 || j.switchedOff {
		return 0
	}
	if j.Light {
		return lightEvery[j.Scan] + lightOverdue
	}
	return time.Duration(j.IntervalDays)*24*time.Hour + scanOverdue
}

// ScanDue returns the scan that is due next among those the scanner can do, or why there is none. It changes nothing. light are those of them that do not
// wait for the time window.
func (s *Store) ScanDue(ctx context.Context, orgID string, scans, light []string) (*ScanTarget, string, string, error) {
	x, err := s.ScanSettings(ctx, orgID)
	if err != nil {
		return nil, "", "", err
	}
	if !x.active() {
		return nil, "", ScanIdleDisabled, nil
	}
	var running bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_scan_jobs WHERE org_id = $1 AND status = 'running')`, orgID).Scan(&running); err != nil {
		return nil, "", "", err
	}
	if running {
		return nil, "", ScanIdleBusy, nil
	}
	now := s.clock()
	end, open := x.windowEnd(now)
	open = open && end.Sub(now) >= minScanTime
	var (
		id, scan  string
		requested bool
	)
	// What a person asked for first, then what may run now, and of that what waits longest.
	err = s.pool.QueryRow(ctx, `SELECT c.target_id::text, c.scan, c.requested FROM security_scan_checks c JOIN security_scan_targets t ON t.id = c.target_id
		WHERE c.org_id = $1 AND c.next_run_at <= $2 AND c.scan = ANY($3) AND t.enabled AND (t.kind <> 'domain' OR t.verified_at IS NOT NULL)
		ORDER BY c.requested DESC, ($4 OR c.scan = ANY($5)) DESC, c.next_run_at, c.target_id, c.scan LIMIT 1`, orgID, now, scans, open, slices.Concat([]string{}, light)).Scan(&id, &scan, &requested)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ScanIdleNothing, nil
	}
	if err != nil {
		return nil, "", "", err
	}
	if !requested && !open && !slices.Contains(light, scan) {
		return nil, "", ScanIdleWindow, nil
	}
	t, err := s.ScanTarget(ctx, orgID, id)
	return t, scan, "", err
}

// StartScan hands out a scan whose target the caller has just checked. addresses are what the scanner may connect to. light: it does not
// wait for the time window (LightScans). ErrConflict means that things changed in between: another scan started, or the target or the settings are not what they were.
func (s *Store) StartScan(ctx context.Context, orgID string, t *ScanTarget, scan, instance, apiKeyID string, addresses []string, light bool) (*ScanJob, error) {
	return s.recordScan(ctx, orgID, t, scan, instance, apiKeyID, addresses, light, "")
}

// RefuseScan records that a target may not be scanned as it is now, which is a failed run and thus a finding: somebody expects it to be
// looked at.
func (s *Store) RefuseScan(ctx context.Context, orgID string, t *ScanTarget, scan, instance, apiKeyID, reason string, light bool) error {
	j, err := s.recordScan(ctx, orgID, t, scan, instance, apiKeyID, nil, light, orDefault(oneLine(reason, 1500), "refused"))
	if err != nil {
		return err
	}
	_, err = s.ApplyRun(ctx, orgID, Run{Scanner: ScannerName(scan), Key: j.ID, Scopes: []string{j.Scope}, Status: RunFailed, StartedAt: j.StartedAt,
		Error: "not started: " + reason, NextWithin: j.NextWithin(), APIKeyID: apiKeyID})
	return err
}

func (s *Store) recordScan(ctx context.Context, orgID string, t *ScanTarget, scan, instance, apiKeyID string, addresses []string, light bool, refused string) (*ScanJob, error) {
	if addresses == nil {
		addresses = []string{}
	}
	var id string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		now := s.clock()
		x, err := scanScanSettings(tx.QueryRow(ctx, `SELECT `+scanSettingsColumns+` FROM security_scan_settings WHERE org_id = $1 FOR UPDATE`, orgID))
		if err != nil {
			return err
		}
		if !x.active() {
			return ErrConflict
		}
		var requested bool
		err = tx.QueryRow(ctx, `SELECT c.requested FROM security_scan_checks c JOIN security_scan_targets t ON t.id = c.target_id
			WHERE c.org_id = $1 AND c.target_id = $2 AND c.scan = $3 AND c.next_run_at <= $4 AND t.enabled AND t.address = $5
			AND (t.kind <> 'domain' OR t.verified_at IS NOT NULL OR $6) FOR UPDATE OF c`, orgID, t.ID, scan, now, t.Address, refused != "").Scan(&requested)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		deadline := now.Add(time.Duration(x.MaxMinutes) * time.Minute)
		if !requested && !light {
			end, open := x.windowEnd(now)
			if !open {
				return ErrConflict
			}
			if end.Before(deadline) {
				deadline = end
			}
		}
		status, finished := "running", any(nil)
		if refused != "" {
			status, finished = RunFailed, now
		}
		err = tx.QueryRow(ctx, `INSERT INTO security_scan_jobs (org_id, target_id, kind, ref, name, scan, scope, status, addresses, source_addresses, instance, api_key_id, started_at,
			deadline_at, lease_until, finished_at, error, light) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) RETURNING id::text`,
			orgID, t.ID, t.Kind, t.Ref, t.Name, scan, t.scope(), status, addresses, x.SourceAddresses, oneLine(instance, 100), nullID(apiKeyID), now, deadline,
			now.Add(scanLease), finished, refused, light).Scan(&id)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		// Whatever happens to this run, the next one is not before the next night, or the next turn of a light one.
		pause := scanSlack
		if light {
			pause = lightEvery[scan] - lightSlack
		}
		_, err = tx.Exec(ctx, `UPDATE security_scan_checks SET next_run_at = $3, requested = false WHERE target_id = $1 AND scan = $2`, t.ID, scan, now.Add(pause))
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.ScanJob(ctx, orgID, id)
}

// ScanJob returns one scan.
func (s *Store) ScanJob(ctx context.Context, orgID, id string) (*ScanJob, error) {
	rows, err := s.pool.Query(ctx, scanJobSelect+` WHERE j.org_id = $1 AND j.id::text = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	j, err := pgx.CollectExactlyOneRow(rows, scanScanJob)
	return &j, mapErr(err)
}

// ScanJobs lists scans, newest first.
func (s *Store) ScanJobs(ctx context.Context, orgID string, limit, offset int) ([]ScanJob, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_scan_jobs WHERE org_id = $1`, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, scanJobSelect+` WHERE j.org_id = $1 ORDER BY j.started_at DESC, j.id LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, scanScanJob)
	return list, total, err
}

// HeldScan returns the running scan id if apiKeyID holds it. ErrNotFound for everything else: a key learns nothing about other scans.
func (s *Store) HeldScan(ctx context.Context, orgID, id, apiKeyID string) (*ScanJob, error) {
	j, err := s.ScanJob(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if j.apiKeyID == "" || j.apiKeyID != apiKeyID || j.Status != "running" {
		return nil, ErrNotFound
	}
	return j, nil
}

// ScanHeartbeat keeps a scan and returns why it has to stop ("" = go on).
func (s *Store) ScanHeartbeat(ctx context.Context, orgID, id, apiKeyID, phase string, progress int) (string, error) {
	now := s.clock()
	var (
		reason   string
		deadline time.Time
	)
	err := s.pool.QueryRow(ctx, `UPDATE security_scan_jobs SET lease_until = least($4, deadline_at + $7::interval), phase = $5, progress = $6 WHERE org_id = $1 AND id::text = $2 AND api_key_id::text = $3
		AND status = 'running' RETURNING cancel_reason, deadline_at`, orgID, id, apiKeyID, now.Add(scanLease), oneLine(phase, 200), min(max(progress, 0), 100), scanReport).Scan(&reason, &deadline)
	if err != nil {
		return "", mapErr(err)
	}
	if reason == "" && !now.Before(deadline) {
		reason = "the time for this scan is over"
	}
	return reason, nil
}

// CancelScan asks the scanner to stop. What was found until then is kept and the run is partial.
func (s *Store) CancelScan(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE security_scan_jobs SET cancel_reason = $3 WHERE org_id = $1 AND id::text = $2 AND status = 'running'`, orgID, id, oneLine("stopped by "+a.Email, 200))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.scanner.job.cancel", "security_scan_job", id, nil)
		return tx.SendBatch(ctx, b).Close()
	})
}

// urgentScanRules are states that somebody uses at once, and that are told at once when they are high or critical: a secret that is out, an account with a
// password only.
var urgentScanRules = []string{"github.secret-alert", "github.account-two-factor", "domain.takeover"}

// PrepareScanRun turns what a scanner sent into the run of the scan it holds. The scan decides the scanner name, the scope, the start
// and whom the findings are about, not the scanner: it reads answers of machines that may be hostile.
func (s *Store) PrepareScanRun(ctx context.Context, orgID, apiKeyID string, r Run) (Run, *ScanJob, error) {
	j, err := s.HeldScan(ctx, orgID, r.Key, apiKeyID)
	if err != nil {
		return r, nil, err
	}
	if r.Scanner != ScannerName(j.Scan) || len(r.Scopes) != 1 || r.Scopes[0] != j.Scope {
		return r, nil, invalid("run", "the scanner and scope must be those of the scan (%s, %s)", ScannerName(j.Scan), j.Scope)
	}
	var stored int
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(sum(findings), 0) FROM security_runs WHERE org_id = $1 AND scanner = $2 AND run_key = $3`, orgID, r.Scanner, j.ID).Scan(&stored); err != nil {
		return r, nil, err
	}
	if stored+len(r.Findings) > maxScanFindings {
		return r, nil, invalid("findings", "at most %d in one scan", maxScanFindings)
	}
	r.StartedAt, r.FinishedAt, r.NextWithin, r.APIKeyID = j.StartedAt, time.Time{}, j.NextWithin(), apiKeyID
	r.Findings = slices.Clone(r.Findings)
	for i := range r.Findings {
		r.Findings[i].Subject, r.Findings[i].Scope = j.Subject(), j.Scope
		r.Findings[i].Urgent = slices.Contains(urgentScanRules, r.Findings[i].RuleID)
	}
	return r, j, nil
}

// FinishScan ends a scan whose run has ended with status and makes the next one due.
func (s *Store) FinishScan(ctx context.Context, orgID string, j *ScanJob, res RunResult, at time.Time) error {
	next := j.StartedAt.Add(scanSlack)
	switch {
	case j.Light:
		next = j.StartedAt.Add(lightEvery[j.Scan] - lightSlack)
	case res.Status == RunComplete:
		next = j.StartedAt.Add(time.Duration(max(j.IntervalDays, 1))*24*time.Hour - scanSlack)
	}
	b := &pgx.Batch{}
	b.Queue(`UPDATE security_scan_jobs SET status = $3, error = $4, findings = $5, finished_at = $6, progress = CASE WHEN $3 = 'complete' THEN 100 ELSE progress END, phase = ''
		WHERE org_id = $1 AND id = $2 AND status = 'running'`, orgID, j.ID, res.Status, res.Error, res.Findings, at)
	b.Queue(`UPDATE security_scan_checks SET next_run_at = $3 WHERE target_id = $1 AND scan = $2 AND NOT requested`, nullID(j.TargetID), j.Scan, next)
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// SweepScanJobs ends the scans whose scanner stopped answering. orgID "" = of every organization.
func (s *Store) SweepScanJobs(ctx context.Context, orgID string) error {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT org_id::text, id::text FROM security_scan_jobs WHERE status = 'running' AND lease_until < $1
		AND ($2 = '' OR org_id::text = $2) ORDER BY lease_until LIMIT 100`, now, orgID)
	if err != nil {
		return err
	}
	type key struct{ org, id string }
	dead, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (key, error) {
		var k key
		return k, row.Scan(&k.org, &k.id)
	})
	if err != nil {
		return err
	}
	for _, k := range dead {
		j, err := s.ScanJob(ctx, k.org, k.id)
		if err != nil {
			return err
		}
		if j.Status != "running" || !j.leaseUntil.Before(now) {
			continue
		}
		// A run that had already ended when the scanner died keeps its result: ApplyRun answers with it.
		res, err := s.ApplyRun(ctx, k.org, Run{Scanner: ScannerName(j.Scan), Key: j.ID, Scopes: []string{j.Scope}, Status: RunFailed, StartedAt: j.StartedAt,
			Error: "the scanner stopped answering", NextWithin: j.NextWithin(), APIKeyID: j.apiKeyID})
		if errors.Is(err, ErrStaleRun) {
			res, err = RunResult{Status: RunFailed, Error: "the scanner stopped answering"}, nil
		}
		if err != nil {
			return err
		}
		// Its last sign of life, not now: until when the scanner may have been connecting also ends what is excused as its activity.
		if err := s.FinishScan(ctx, k.org, j, res, j.leaseUntil); err != nil {
			return err
		}
	}
	return nil
}
