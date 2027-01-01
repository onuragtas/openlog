package security

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// How a host is set up (docs/contracts/security-sensor.md §10, D-172). The sensor says what is wrong now, check by check; here each of those becomes a state finding, and
// one that is no longer in a complete result is resolved. A check that did not run, like a sensor that is silent, resolves nothing.

const postureScope = "posture:"

// postureReport applies the result of one check: findings first, then that it ran. A crash in between repeats the findings, which changes nothing.
func (s *sensorRun) postureReport(ctx context.Context, r *SensorRow) error {
	var p sensorevent.Posture
	if json.Unmarshal([]byte(r.Detail), &p) != nil || !slices.Contains(sensorevent.Checks, p.Check) {
		return nil // of a newer sensor
	}
	if fresh, err := s.e.store.postureIsNew(ctx, s.st.OrgID, r, p.Check); err != nil || !fresh {
		return err
	}
	var obs []Observation
	for i, it := range p.Items {
		if i == sensorevent.MaxPostureItems {
			p.Complete = false
			break
		}
		e := newEvent(CategoryPosture, r, map[string]string{"Check": p.Check, "State": it.State, "Object": it.Object, "Reason": it.Reason})
		for _, o := range s.match(&e, orDefault(it.Detail, it.Object)) {
			o.Kind, o.Scope = KindState, postureScope+p.Check
			// A way in that is open to everybody, or a trace of somebody who used one, does not wait for the daily digest.
			o.Urgent = o.Severity == SeverityCritical
			obs = append(obs, o)
		}
	}
	res, err := s.e.store.syncHostStates(ctx, s.st.OrgID, postureScope+p.Check, []string{r.HostID}, !p.Complete, obs)
	if err != nil {
		return err
	}
	s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
	s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	return s.e.store.savePosture(ctx, s.st.OrgID, r, &p)
}

// decoyObservations are about a decoy file that was opened. It happened, and nothing makes it undone: an event.
func (s *sensorRun) decoyObservations(r *SensorRow) []Observation {
	var d sensorevent.Decoy
	if json.Unmarshal([]byte(r.Detail), &d) != nil || d.Path == "" {
		return nil
	}
	text := d.Path + " was opened"
	if len(d.Programs) > 0 {
		text += ". Started just before, with the name of the file: " + strings.Join(d.Programs, "; ")
	}
	e := newEvent(CategoryPosture, r, map[string]string{"Check": sensorevent.CheckDecoys, "State": sensorevent.StateDecoyRead, "Object": d.Path})
	return s.match(&e, text)
}

// noticeObservations are about something that happened and that the sensor judged itself: a guarded file was read, a log got smaller, a module was loaded. States this version
// does not know match no rule.
func (s *sensorRun) noticeObservations(r *SensorRow) []Observation {
	var n sensorevent.Notice
	if json.Unmarshal([]byte(r.Detail), &n) != nil || n.State == "" {
		return nil
	}
	e := newEvent(CategoryPosture, r, map[string]string{"Check": n.Check, "State": n.State, "Object": n.Object, "Reason": n.Reason})
	return s.match(&e, Clean(Mask(orDefault(n.Detail, n.Object)), 1000))
}

func (s *Store) postureIsNew(ctx context.Context, orgID string, r *SensorRow, check string) (bool, error) {
	var stored, reported time.Time
	err := s.pool.QueryRow(ctx, `SELECT seen_at, reported_at FROM security_posture WHERE org_id = $1 AND host_id = $2 AND check_name = $3`, orgID, r.HostID, check).
		Scan(&stored, &reported)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	// By the time they were stored, like the reports about files: the host's clock can be set back. Results that waited out an outage have only that clock.
	return r.InsertedAt.After(stored) || r.InsertedAt.Equal(stored) && r.At.Truncate(time.Microsecond).After(reported), err
}

func (s *Store) savePosture(ctx context.Context, orgID string, r *SensorRow, p *sensorevent.Posture) error {
	notes := []string{}
	for _, n := range p.Notes[:min(len(p.Notes), sensorevent.MaxPostureNotes)] {
		notes = append(notes, Clean(Mask(n), 500))
	}
	raw, err := json.Marshal(notes)
	if err != nil {
		return err
	}
	controls, err := json.Marshal(cleanControls(p.Controls))
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO security_posture (org_id, host_id, check_name, seen_at, reported_at, complete_at, error, notes, controls)
		VALUES ($1, $2, $3, $4, $5, CASE WHEN $6 THEN $5::timestamptz END, $7, $8, $9)
		ON CONFLICT (org_id, host_id, check_name) DO UPDATE SET seen_at = EXCLUDED.seen_at, reported_at = EXCLUDED.reported_at,
			complete_at = coalesce(EXCLUDED.complete_at, security_posture.complete_at), error = EXCLUDED.error, notes = EXCLUDED.notes,
			controls = CASE WHEN $6 THEN EXCLUDED.controls ELSE security_posture.controls END`,
		orgID, r.HostID, p.Check, r.InsertedAt, r.At, p.Complete, Clean(Mask(p.Error), 1000), string(raw), string(controls))
	return err
}

// PostureCheck is what is known of one check on a host.
type PostureCheck struct {
	Check      string
	ReportedAt time.Time
	// CompleteAt is when it last ran to its end; nil = never.
	CompleteAt *time.Time
	Error      string // why it did not run this time
	Notes      []string
	Open       int // open and acknowledged findings
	// Controls are the settings of the check hardening, in the order they are shown (hardening.go).
	Controls []sensorevent.HardeningControl
}

// Posture returns the checks of a host, in the order they are shown.
func (s *Store) Posture(ctx context.Context, orgID, host string) ([]PostureCheck, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.check_name, p.reported_at, p.complete_at, p.error, p.notes, p.controls, (SELECT count(*) FROM security_findings f
			WHERE f.org_id = p.org_id AND f.subject_type = 'host' AND f.subject_id = p.host_id AND f.source = '`+SourceRules+`' AND f.scope = '`+postureScope+`' || p.check_name
			AND `+statusExpr+` IN ('open', 'acknowledged'))
		FROM security_posture p WHERE p.org_id = $1 AND p.host_id = $2`, orgID, host)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PostureCheck, error) {
		var (
			c   PostureCheck
			raw []byte
			set []byte
		)
		if err := row.Scan(&c.Check, &c.ReportedAt, &c.CompleteAt, &c.Error, &raw, &set, &c.Open); err != nil {
			return c, err
		}
		return c, errors.Join(json.Unmarshal(raw, &c.Notes), json.Unmarshal(set, &c.Controls))
	})
	slices.SortFunc(out, func(a, b PostureCheck) int {
		return slices.Index(sensorevent.Checks, a.Check) - slices.Index(sensorevent.Checks, b.Check)
	})
	return out, err
}
