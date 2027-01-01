package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// Deployment is a deployment in whose window a change happened (internal/hostdeploy), as it is stored with a finding.
//
// It is a label. Anybody who can send spans with the organization's license key can make a deployment appear, before or after the
// change, so nothing here changes the severity, the due date, the status or the notification of a finding: it only sorts after other
// findings of the same severity, and says why.
type Deployment struct {
	Service         string    `json:"service"`
	Namespace       string    `json:"namespace"`
	Environment     string    `json:"environment"`
	Version         string    `json:"version"`
	PreviousVersion string    `json:"previous_version"`
	At              time.Time `json:"at"`
}

// DeploymentFinder returns the deployments near each of the times something changed on a host, in the order of times; an empty
// entry is a change without one.
type DeploymentFinder func(ctx context.Context, tenantID, hostID string, times []time.Time) ([][]Deployment, error)

const (
	// deploymentSettles is how long after a change its deployment is looked for: the window and the time spans take to arrive.
	deploymentSettles = 2 * time.Hour
	deploymentRecheck = 5 * time.Minute
	deploymentBatch   = 500
	maxDeployments    = 3
)

// changedFinding is a finding whose deployments have to be looked up.
type changedFinding struct {
	id, tenantID, hostID string
	lastSeen             time.Time
	occurrences          int64
	times                []time.Time
	partial              bool // more changes happened than there are samples of
}

// labelDeployments looks up the deployments of findings that report a change. Several engines may do it at once: they write the same.
func (e *Engine) labelDeployments(ctx context.Context) error {
	if e.o.Deployments == nil {
		return nil
	}
	list, err := e.store.changedFindings(ctx)
	if err != nil {
		return err
	}
	for _, f := range list {
		var named []Deployment
		if !f.partial {
			near, err := e.o.Deployments(ctx, f.tenantID, f.hostID, f.times)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				// Without an answer the finding keeps its place in the list, which is the safe side; it is asked again.
				e.o.Log.Warn("cannot look up the deployments near a finding", "finding_id", f.id, "err", err)
				continue
			}
			named = everyChange(near)
		}
		if err := e.store.saveDeployments(ctx, f, named); err != nil {
			return err
		}
	}
	return nil
}

// everyChange returns the deployments of all changes, or nothing when one of them has none: a file that also changed at another time
// is not explained by the release it changed in as well.
func everyChange(near [][]Deployment) []Deployment {
	var out []Deployment
	seen := map[Deployment]bool{}
	for _, ds := range near {
		if len(ds) == 0 {
			return nil
		}
		for _, d := range ds {
			if !seen[d] && len(out) < maxDeployments {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}

func (s *Store) changedFindings(ctx context.Context) ([]changedFinding, error) {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT f.id::text, o.tenant_id, f.subject_id, f.kind, f.opened_at, f.evidence, f.occurrences, f.last_seen_at
		FROM security_findings f JOIN organizations o ON o.id = f.org_id
		WHERE f.is_change AND f.subject_type = 'host' AND f.status <> 'resolved' AND (f.deployments_checked_at IS NULL
			OR (f.deployments_checked_at < $1 AND CASE WHEN f.kind = 'event' THEN f.last_seen_at ELSE f.opened_at END > $2))
		ORDER BY f.deployments_checked_at NULLS FIRST, f.last_seen_at DESC LIMIT $3`, now.Add(-deploymentRecheck), now.Add(-deploymentSettles), deploymentBatch)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (changedFinding, error) {
		var (
			f        changedFinding
			kind     string
			opened   time.Time
			raw      []byte
			evidence []Evidence
		)
		if err := row.Scan(&f.id, &f.tenantID, &f.hostID, &kind, &opened, &raw, &f.occurrences, &f.lastSeen); err != nil {
			return f, err
		}
		if kind == KindState { // its samples have the time of each scan, not of the change
			f.times = []time.Time{opened}
			return f, nil
		}
		if err := json.Unmarshal(raw, &evidence); err != nil {
			return f, err
		}
		for _, x := range evidence {
			f.times = append(f.times, x.At)
		}
		f.partial = len(f.times) == 0 || f.occurrences > int64(len(f.times))
		return f, nil
	})
}

// saveDeployments writes the answer unless the finding got another change while it was looked up.
func (s *Store) saveDeployments(ctx context.Context, f changedFinding, named []Deployment) error {
	if named == nil {
		named = []Deployment{}
	}
	_, err := s.pool.Exec(ctx, `UPDATE security_findings SET deployments = $2, deployments_checked_at = $3
		WHERE id = $1 AND occurrences = $4 AND last_seen_at = $5`, f.id, named, s.clock(), f.occurrences, f.lastSeen)
	return err
}
