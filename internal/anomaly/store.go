package anomaly

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// Store is what is in PostgreSQL (migrations/postgres/0180_anomalies.sql).
type Store struct {
	pool      *pgxpool.Pool
	alerts    *alert.PGStore
	publicURL string
	now       func() time.Time
}

// NewStore wraps a pool. publicURL is the console's address for the links in messages ("" = no links).
func NewStore(pool *pgxpool.Pool, publicURL string) *Store {
	return &Store{pool: pool, alerts: alert.NewPGStore(pool), publicURL: publicURL, now: time.Now}
}

// SetClock overrides the clock (tests).
func (s *Store) SetClock(now func() time.Time) { s.now = now }

// ErrNotFound: no such anomaly in the organization.
var ErrNotFound = alert.ErrNotFound

// Settings of an organization.
type Settings struct {
	Enabled        bool
	Areas          []string
	Sensitivity    string
	Notify         string
	Muted          []Muted
	UpdatedAt      *time.Time
	UpdatedByEmail string
}

// What is notified.
const (
	NotifyAll  = "all"
	NotifyBig  = "big"
	NotifyNone = "none"
)

// Subject is what an anomaly is about, as the API names it.
type Subject struct {
	Type        string
	ID          string
	Name        string
	Environment string
}

// Muted is a subject, or one signal of it, that somebody called normal.
type Muted struct {
	Subject
	Signal         string // "" = every signal
	CreatedAt      time.Time
	CreatedByEmail string
}

func (m *Muted) matches(t, id, env, signal string) bool {
	return m.Type == t && m.ID == id && m.Environment == env && (m.Signal == "" || m.Signal == signal)
}

// DefaultSettings are those of an organization that never changed them.
func DefaultSettings() Settings {
	return Settings{Enabled: true, Areas: slices.Clone(Areas), Sensitivity: SensitivityNormal, Notify: NotifyAll, Muted: []Muted{}}
}

const maxMuted = 1000

// Validate checks settings as they come from the API.
func (s *Settings) Validate() error {
	bad := func(field, format string, args ...any) error {
		return &alert.ValidationError{Field: field, Msg: fmt.Sprintf(format, args...)}
	}
	areas := []string{}
	for _, a := range Areas { // in one order, and once
		if slices.Contains(s.Areas, a) {
			areas = append(areas, a)
		}
	}
	for _, a := range s.Areas {
		if !slices.Contains(Areas, a) {
			return bad("areas", "must be %s", strings.Join(Areas, ", "))
		}
	}
	s.Areas = areas
	if _, ok := tunings[s.Sensitivity]; !ok {
		return bad("sensitivity", "must be low, normal or high")
	}
	if !slices.Contains([]string{NotifyAll, NotifyBig, NotifyNone}, s.Notify) {
		return bad("notify", "must be all, big or none")
	}
	if len(s.Muted) > maxMuted {
		return bad("muted", "at most %d entries", maxMuted)
	}
	for i := range s.Muted {
		m, f := &s.Muted[i], fmt.Sprintf("muted[%d]", i)
		if !slices.Contains([]string{"service", "site", "host", "program"}, m.Type) {
			return bad(f+".subject.type", "must be service, site, host or program")
		}
		if m.ID == "" || len(m.ID) > 1100 || len(m.Name) > 1100 || len(m.Environment) > 512 {
			return bad(f+".subject.id", "must be 1 to 1100 bytes")
		}
		if m.Signal != "" && SignalNamed(m.Signal) == nil {
			return bad(f+".signal", "unknown signal %q", m.Signal)
		}
		if m.Name == "" {
			m.Name = m.ID
		}
	}
	return nil
}

// Settings returns the settings, the defaults when nobody changed them.
func (s *Store) Settings(ctx context.Context, orgID string) (Settings, error) {
	out := DefaultSettings()
	err := s.pool.QueryRow(ctx, `SELECT x.enabled, x.areas, x.sensitivity, x.notify, x.updated_at, coalesce(u.email, '') FROM anomaly_settings x LEFT JOIN users u ON u.id = x.updated_by
		WHERE x.org_id = $1`, orgID).Scan(&out.Enabled, &out.Areas, &out.Sensitivity, &out.Notify, &out.UpdatedAt, &out.UpdatedByEmail)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	rows, err := s.pool.Query(ctx, `SELECT m.subject_type, m.subject_id, m.subject_name, m.environment, m.signal, m.created_at, coalesce(u.email, '') FROM anomaly_muted m
		LEFT JOIN users u ON u.id = m.created_by WHERE m.org_id = $1 ORDER BY m.subject_name, m.subject_type, m.environment, m.signal`, orgID)
	if err != nil {
		return out, err
	}
	muted, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Muted, error) {
		var m Muted
		return m, r.Scan(&m.Type, &m.ID, &m.Name, &m.Environment, &m.Signal, &m.CreatedAt, &m.CreatedByEmail)
	})
	if muted != nil {
		out.Muted = muted
	}
	return out, err
}

// UpdateSettings replaces the settings. The detection takes them over within seconds.
func (s *Store) UpdateSettings(ctx context.Context, orgID string, in Settings, actor alert.Actor) (Settings, error) {
	if err := in.Validate(); err != nil {
		return Settings{}, err
	}
	old, err := s.Settings(ctx, orgID)
	if err != nil {
		return Settings{}, err
	}
	more := in.Enabled && !old.Enabled
	for _, a := range in.Areas {
		more = more || !slices.Contains(old.Areas, a)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO anomaly_settings (org_id, enabled, areas, sensitivity, notify, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5, $6, now())
			ON CONFLICT (org_id) DO UPDATE SET enabled = EXCLUDED.enabled, areas = EXCLUDED.areas, sensitivity = EXCLUDED.sensitivity, notify = EXCLUDED.notify,
			updated_by = EXCLUDED.updated_by, updated_at = now()`, orgID, in.Enabled, in.Areas, in.Sensitivity, in.Notify, nullID(actor.UserID))
		for _, m := range old.Muted {
			if !slices.ContainsFunc(in.Muted, func(x Muted) bool {
				return x.Type == m.Type && x.ID == m.ID && x.Environment == m.Environment && x.Signal == m.Signal
			}) {
				b.Queue(`DELETE FROM anomaly_muted WHERE org_id = $1 AND subject_type = $2 AND subject_id = $3 AND environment = $4 AND signal = $5`, orgID, m.Type, m.ID, m.Environment, m.Signal)
			}
		}
		for _, m := range in.Muted {
			queueMute(b, orgID, m, actor)
		}
		b.Queue(`INSERT INTO anomaly_state (org_id, next_at) VALUES ($1, 'epoch') ON CONFLICT (org_id) DO UPDATE SET next_at = 'epoch',
			back_done = anomaly_state.back_done AND NOT $2, back_from = CASE WHEN $2 THEN 0 ELSE anomaly_state.back_from END`, orgID, more)
		alert.Audit(b, orgID, actor, "anomaly.settings.update", "organization", orgID, map[string]any{"enabled": in.Enabled, "areas": in.Areas, "sensitivity": in.Sensitivity,
			"notify": in.Notify, "muted": len(in.Muted)})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return Settings{}, err
	}
	return s.Settings(ctx, orgID)
}

func queueMute(b *pgx.Batch, orgID string, m Muted, actor alert.Actor) {
	b.Queue(`INSERT INTO anomaly_muted (org_id, subject_type, subject_id, subject_name, environment, signal, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
		orgID, m.Type, m.ID, m.Name, m.Environment, m.Signal, nullID(actor.UserID))
}

func nullID(id string) any {
	if !alert.ValidUUID(id) {
		return nil
	}
	return id
}

// Anomaly is one change of one value.
type Anomaly struct {
	ID         string
	GroupID    string
	IncidentID string
	Area       string
	Subject    Subject
	Namespace  string
	Signal     string
	Direction  string
	Severity   string
	Unit       string
	Value      float64
	Peak       float64
	Mid        float64
	Low, High  float64
	StartedAt  time.Time
	DetectedAt time.Time
	LastSeenAt time.Time
	EndedAt    *time.Time
	EndReason  string
	Expected   bool
	Deployment *notify.ChangeDeployment
	Why        []string
	Related    []string // the others of the group, what began first at the front
	hosts      []string // group.go
}

const anomalyColumns = `a.id::text, a.group_id::text, coalesce(a.incident_id::text, ''), a.area, a.subject_type, a.subject_id, a.subject_name, a.namespace, a.environment, a.signal, a.direction,
	a.severity, a.unit, a.value, a.peak, a.normal_mid, a.normal_low, a.normal_high, a.started_at, a.detected_at, a.last_seen_at, a.ended_at, coalesce(a.end_reason, ''), a.expected, a.deployment, a.why,
	coalesce((SELECT array_agg(r.id::text ORDER BY r.started_at, r.detected_at, r.id) FROM anomalies r WHERE r.group_id = a.group_id AND r.id <> a.id), '{}')`

func scanAnomaly(r pgx.Row) (Anomaly, error) {
	var a Anomaly
	err := r.Scan(&a.ID, &a.GroupID, &a.IncidentID, &a.Area, &a.Subject.Type, &a.Subject.ID, &a.Subject.Name, &a.Namespace, &a.Subject.Environment, &a.Signal, &a.Direction,
		&a.Severity, &a.Unit, &a.Value, &a.Peak, &a.Mid, &a.Low, &a.High, &a.StartedAt, &a.DetectedAt, &a.LastSeenAt, &a.EndedAt, &a.EndReason, &a.Expected, &a.Deployment, &a.Why, &a.Related)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return a, err
}

func collectAnomalies(rows pgx.Rows, err error) ([]Anomaly, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Anomaly, error) { return scanAnomaly(r) })
}

// Key is the subject as the curves know it.
func (a *Anomaly) Key() Key {
	name := a.Subject.ID
	if a.Namespace != "" {
		name = strings.TrimPrefix(name, a.Namespace+"/")
	}
	return Key{Area: a.Area, Name: name, Namespace: a.Namespace, Environment: a.Subject.Environment}
}

// Ratio is the value divided by the middle of the normal range.
func (a *Anomaly) Ratio() float64 {
	if a.Mid <= 0 {
		return 0
	}
	return a.Value / a.Mid
}

// Filter selects anomalies.
type Filter struct {
	State  string // active, ended or all
	Area   string
	Limit  int
	Offset int
}

// List returns anomalies, those that are active first, then the newest.
func (s *Store) List(ctx context.Context, orgID string, f Filter) (list []Anomaly, total int, err error) {
	where := ` WHERE a.org_id = $1 AND ($2 = '' OR a.area = $2) AND ($3 = 'all' OR (a.ended_at IS NULL) = ($3 = 'active'))`
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM anomalies a`+where, orgID, f.Area, f.State).Scan(&total); err != nil {
		return nil, 0, err
	}
	list, err = collectAnomalies(s.pool.Query(ctx, `SELECT `+anomalyColumns+` FROM anomalies a`+where+` ORDER BY a.ended_at IS NULL DESC, a.started_at DESC, a.id LIMIT $4 OFFSET $5`,
		orgID, f.Area, f.State, f.Limit, f.Offset))
	return list, total, err
}

// Get returns one anomaly.
func (s *Store) Get(ctx context.Context, orgID, id string) (Anomaly, error) {
	if !alert.ValidUUID(id) {
		return Anomaly{}, ErrNotFound
	}
	return scanAnomaly(s.pool.QueryRow(ctx, `SELECT `+anomalyColumns+` FROM anomalies a WHERE a.org_id = $1 AND a.id = $2`, orgID, id))
}

// Group returns the anomalies that belong together, what began first at the front.
func (s *Store) Group(ctx context.Context, orgID, groupID string) ([]Anomaly, error) {
	return collectAnomalies(s.pool.Query(ctx, `SELECT `+anomalyColumns+` FROM anomalies a WHERE a.org_id = $1 AND a.group_id = $2 ORDER BY a.started_at, a.detected_at, a.id`, orgID, groupID))
}

// Coverage is how much is watched.
type Coverage struct {
	Watched, Learning, Skipped int
	LearningUntil              *time.Time
	State                      string
	CheckedAt                  *time.Time
}

// States of the detection.
const (
	CoverageOff      = "off"
	CoverageStarting = "starting"
	CoverageOK       = "ok"
	CoverageBehind   = "behind"
)

// behindAfter is how long ago the last look may be.
const behindAfter = 20 * time.Minute

// Coverage returns how much is watched, and whether the detection keeps up.
func (s *Store) Coverage(ctx context.Context, orgID string) (Coverage, error) {
	var (
		c       Coverage
		done    bool
		problem string
		enabled bool
	)
	err := s.pool.QueryRow(ctx, `SELECT x.watched, x.learning, x.skipped, x.learning_until, x.checked_at, x.back_done, x.last_error, coalesce(c.enabled, true) FROM anomaly_state x
		LEFT JOIN anomaly_settings c ON c.org_id = x.org_id WHERE x.org_id = $1`, orgID).Scan(&c.Watched, &c.Learning, &c.Skipped, &c.LearningUntil, &c.CheckedAt, &done, &problem, &enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return Coverage{State: CoverageStarting}, nil
	}
	switch {
	case err != nil:
	case !enabled:
		c = Coverage{State: CoverageOff, CheckedAt: c.CheckedAt}
	case problem != "":
		c.State = CoverageBehind
	case !done:
		c.State = CoverageStarting
	case c.CheckedAt == nil || s.now().Sub(*c.CheckedAt) > behindAfter:
		c.State = CoverageBehind
	default:
		c.State = CoverageOK
	}
	return c, err
}

// Scopes of "this is normal".
const (
	ScopeOnce    = "once"
	ScopeSignal  = "signal"
	ScopeSubject = "subject"
)

// MarkExpected records that somebody called an anomaly normal. It ends, and with scope signal or subject so does everything else of it.
func (s *Store) MarkExpected(ctx context.Context, orgID, id, scope string, actor alert.Actor) (Anomaly, error) {
	if !slices.Contains([]string{ScopeOnce, ScopeSignal, ScopeSubject}, scope) {
		return Anomaly{}, &alert.ValidationError{Field: "scope", Msg: "must be once, signal or subject"}
	}
	a, err := s.Get(ctx, orgID, id)
	if err != nil {
		return a, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		if scope != ScopeOnce {
			m := Muted{Subject: a.Subject, Signal: a.Signal}
			if scope == ScopeSubject {
				m.Signal = ""
			}
			queueMute(b, orgID, m, actor)
		}
		alert.Audit(b, orgID, actor, "anomaly.expected", "anomaly", id, map[string]any{"scope": scope, "subject": a.Subject.Name, "signal": a.Signal})
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		now := s.now().UTC()
		rows, _ := tx.Query(ctx, `UPDATE anomalies SET expected = true, expected_by = $7, end_reason = CASE WHEN ended_at IS NULL THEN 'expected' ELSE end_reason END,
			ended_at = coalesce(ended_at, $8) WHERE org_id = $1 AND (id = $2 OR ended_at IS NULL AND $3 <> 'once' AND subject_type = $4 AND subject_id = $5 AND environment = $6
			AND ($3 = 'subject' OR signal = $9)) RETURNING group_id::text`,
			orgID, id, scope, a.Subject.Type, a.Subject.ID, a.Subject.Environment, nullID(actor.UserID), now, a.Signal)
		groups, err := pgx.CollectRows(rows, pgx.RowTo[string]) // carries the error of the query
		if err != nil {
			return err
		}
		slices.Sort(groups)
		for _, g := range slices.Compact(groups) {
			if err := s.settle(ctx, tx, orgID, g, actor, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return a, err
	}
	return s.Get(ctx, orgID, id)
}

// settle closes the incident of a group of which nothing is active any more.
func (s *Store) settle(ctx context.Context, tx pgx.Tx, orgID, group string, actor alert.Actor, now time.Time) error {
	var (
		active    int
		incident  string
		reason    string
		last      *float64
		allByWord bool
	)
	// What began first speaks for the group, unless somebody called all of it normal.
	err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE ended_at IS NULL), coalesce(max(incident_id::text), ''), coalesce((array_agg(end_reason ORDER BY expected, started_at, detected_at, id))[1], ''),
		(array_agg(value ORDER BY started_at, detected_at, id))[1], bool_and(expected) FROM anomalies WHERE org_id = $1 AND group_id = $2`, orgID, group).
		Scan(&active, &incident, &reason, &last, &allByWord)
	if err != nil || active > 0 || incident == "" {
		return err
	}
	inc, name, err := alert.LoadChange(ctx, tx, orgID, incident)
	if errors.Is(err, alert.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	switch {
	case allByWord:
		reason = alert.ReasonExpected
	case reason == EndOff:
		reason = alert.ReasonRuleDisabled
	case reason == "":
		reason = alert.ReasonRecovered
	}
	if reason != alert.ReasonExpected {
		actor = alert.Actor{}
	}
	b := &pgx.Batch{}
	alert.ResolveChange(b, inc, name, reason, last, now, actor, s.publicURL)
	return tx.SendBatch(ctx, b).Close()
}

// ---- the detection's own state ----

// job is an organization whose turn it is.
type job struct {
	OrgID, TenantID, Name string
	Last                  int64 // last bucket that was looked at
	BackFrom              int64
	BackDone              bool
	Explained             bool
}

// claim takes up to n organizations that are due, and keeps those of owner.
func (s *Store) claim(ctx context.Context, owner string, n int, ttl time.Duration) ([]job, error) {
	if _, err := s.pool.Exec(ctx, `INSERT INTO anomaly_state (org_id) SELECT o.id FROM organizations o WHERE o.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM anomaly_state x WHERE x.org_id = o.id) ON CONFLICT DO NOTHING`); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `WITH c AS (SELECT x.org_id FROM anomaly_state x JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
			WHERE x.next_at <= $4 AND (x.owner = $1 OR x.lease_until < now()) ORDER BY x.next_at LIMIT $2 FOR UPDATE OF x SKIP LOCKED)
		UPDATE anomaly_state x SET owner = $1, lease_until = now() + make_interval(secs => $3) FROM c, organizations o WHERE x.org_id = c.org_id AND o.id = x.org_id
		RETURNING x.org_id::text, o.tenant_id, o.name, x.last_bucket, x.back_from, x.back_done, x.explained_at IS NOT NULL`, owner, n, ttl.Seconds(), s.now())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (job, error) {
		var j job
		return j, r.Scan(&j.OrgID, &j.TenantID, &j.Name, &j.Last, &j.BackFrom, &j.BackDone, &j.Explained)
	})
}

func (s *Store) release(ctx context.Context, owner string) error {
	_, err := s.pool.Exec(ctx, `UPDATE anomaly_state SET owner = '', lease_until = 'epoch' WHERE owner = $1`, owner)
	return err
}

// known returns the active anomalies and those that ended lately.
func (s *Store) known(ctx context.Context, orgID string, since time.Time) ([]Anomaly, error) {
	return collectAnomalies(s.pool.Query(ctx, `SELECT `+anomalyColumns+` FROM anomalies a WHERE a.org_id = $1 AND (a.ended_at IS NULL OR a.ended_at >= $2) ORDER BY a.started_at, a.id`, orgID, since))
}

// progress is what a turn leaves behind.
type progress struct {
	next     time.Time
	last     int64
	checked  bool
	backFrom int64
	backDone bool
	coverage *Coverage
	problem  string
}

// result is everything one turn changes, written at once.
type result struct {
	job      job
	opened   []*Anomaly // with GroupID
	updated  []*Anomaly
	closed   []*Anomaly
	progress progress
	settings Settings
	routing  *alert.Routing
}

var errLeaseLost = errors.New("another process looks after the organization")

func (s *Store) commit(ctx context.Context, owner string, r *result) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var mine bool
		if err := tx.QueryRow(ctx, `SELECT owner = $2 FROM anomaly_state WHERE org_id = $1 FOR UPDATE`, r.job.OrgID, owner).Scan(&mine); err != nil || !mine {
			if err == nil || errors.Is(err, pgx.ErrNoRows) {
				err = errLeaseLost
			}
			return err
		}
		now := s.now().UTC()
		b := &pgx.Batch{}
		touched := map[string]bool{}
		for _, a := range r.opened {
			b.Queue(`INSERT INTO anomalies (id, org_id, group_id, area, subject_type, subject_id, subject_name, namespace, environment, signal, direction, severity, unit, value, peak, normal_mid,
				normal_low, normal_high, started_at, detected_at, last_seen_at, deployment, why) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $14, $15, $16, $17, $18, $19, $19, $20, $21)
				ON CONFLICT DO NOTHING`, a.ID, r.job.OrgID, a.GroupID, a.Area, a.Subject.Type, a.Subject.ID, a.Subject.Name, a.Namespace, a.Subject.Environment, a.Signal, a.Direction, a.Severity, a.Unit,
				a.Value, a.Mid, a.Low, a.High, a.StartedAt, a.DetectedAt, a.Deployment, a.Why)
			touched[a.GroupID] = true
		}
		for _, a := range r.updated {
			b.Queue(`UPDATE anomalies SET value = $3, peak = $4, normal_mid = $5, normal_low = $6, normal_high = $7, last_seen_at = $8, severity = $9 WHERE org_id = $1 AND id = $2 AND ended_at IS NULL`,
				r.job.OrgID, a.ID, a.Value, a.Peak, a.Mid, a.Low, a.High, a.LastSeenAt, a.Severity)
			touched[a.GroupID] = true
		}
		for _, a := range r.closed {
			b.Queue(`UPDATE anomalies SET value = $3, ended_at = $4, end_reason = $5 WHERE org_id = $1 AND id = $2 AND ended_at IS NULL`, r.job.OrgID, a.ID, a.Value, a.EndedAt, a.EndReason)
			touched[a.GroupID] = true
		}
		p := r.progress
		b.Queue(`UPDATE anomaly_state SET next_at = $2, last_bucket = $3, checked_at = CASE WHEN $4 THEN $5 ELSE checked_at END, back_from = $6, back_done = $7, last_error = left($8, 500) WHERE org_id = $1`,
			r.job.OrgID, p.next, p.last, p.checked, now, p.backFrom, p.backDone, p.problem)
		if c := p.coverage; c != nil {
			b.Queue(`UPDATE anomaly_state SET watched = $2, learning = $3, learning_until = $4, skipped = $5 WHERE org_id = $1`, r.job.OrgID, c.Watched, c.Learning, c.LearningUntil, c.Skipped)
		}
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		groups := make([]string, 0, len(touched))
		for g := range touched {
			groups = append(groups, g)
		}
		slices.Sort(groups)
		for _, g := range groups {
			if err := s.tell(ctx, tx, r, g, now); err != nil {
				return err
			}
			if err := s.settle(ctx, tx, r.job.OrgID, g, alert.Actor{}, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// tell opens the incident of a group, or brings it up to date.
func (s *Store) tell(ctx context.Context, tx pgx.Tx, r *result, group string, now time.Time) error {
	members, err := collectAnomalies(tx.Query(ctx, `SELECT `+anomalyColumns+` FROM anomalies a WHERE a.org_id = $1 AND a.group_id = $2 ORDER BY a.started_at, a.detected_at, a.id`, r.job.OrgID, group))
	if err != nil || len(members) == 0 {
		return err
	}
	lead(members)
	change := &notify.Change{AnomalyID: members[0].ID, ChangeItem: item(&members[0]), Others: []notify.ChangeItem{}}
	severity, big, active, incident := SeverityWarning, false, false, ""
	for i := range members {
		m := &members[i]
		if i > 0 {
			change.Others = append(change.Others, item(m))
		}
		if change.Deployment == nil {
			change.Deployment = m.Deployment
		}
		if m.EndedAt == nil {
			active = true
			big = big || Big(m.Severity, m.Value, m.Mid)
			if m.Severity == SeverityCritical {
				severity = SeverityCritical
			}
		}
		if m.IncidentID != "" {
			incident = m.IncidentID
		}
	}
	if !active {
		return nil // settle ends it
	}
	b := &pgx.Batch{}
	if incident == "" {
		if r.settings.Notify == NotifyNone || r.settings.Notify == NotifyBig && !big {
			return nil
		}
		incident = newID()
		first := &members[0]
		labels := labelsOf(first)
		inc := &alert.Incident{ID: incident, OrgID: r.job.OrgID, Severity: severity, SeriesKey: "anomaly:" + group, Labels: labels, Change: change, OpenedAt: now}
		channels := alert.ChangeChannels(r.routing, severity, labels, now)
		if len(channels) > 0 && !r.job.Explained {
			change.Explain, r.job.Explained = true, true
			b.Queue(`UPDATE anomaly_state SET explained_at = $2 WHERE org_id = $1`, r.job.OrgID, now)
		}
		alert.OpenChange(b, inc, r.job.Name, channels, s.publicURL)
	} else {
		inc, name, err := alert.LoadChange(ctx, tx, r.job.OrgID, incident)
		if errors.Is(err, alert.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		var added []notify.ChangeItem
		for i := range members {
			if members[i].IncidentID == "" {
				added = append(added, item(&members[i]))
			}
		}
		if inc.Change != nil { // the page that was linked stays the one
			inc.Change.Others, inc.Change.ChangeItem = change.Others, change.ChangeItem
			inc.Change.AnomalyID = change.AnomalyID
			if inc.Change.Deployment == nil {
				inc.Change.Deployment = change.Deployment
			}
			worse := severity == SeverityCritical && inc.Severity != SeverityCritical
			if inc.State != alert.IncidentResolved {
				alert.UpdateChange(b, inc, name, added, worse, now, s.publicURL)
			}
		}
	}
	b.Queue(`UPDATE anomalies SET incident_id = $3 WHERE org_id = $1 AND group_id = $2 AND incident_id IS NULL`, r.job.OrgID, group, incident)
	return tx.SendBatch(ctx, b).Close()
}

func item(a *Anomaly) notify.ChangeItem {
	return notify.ChangeItem{Area: a.Area, Subject: a.Subject.Name, Environment: a.Subject.Environment, Signal: a.Signal, Direction: a.Direction, Unit: a.Unit,
		Value: a.Value, NormalLow: a.Low, NormalHigh: a.High, StartedAt: a.StartedAt.UTC().Format(time.RFC3339)}
}

// labelsOf are what routing rules and mutes match on.
func labelsOf(a *Anomaly) map[string]string {
	l := map[string]string{"anomaly.area": a.Area, "anomaly.signal": a.Signal, "anomaly.direction": a.Direction}
	k := a.Key()
	switch a.Area {
	case AreaHost:
		l["host.id"], l["host.name"] = k.Name, a.Subject.Name
	case AreaLog:
		l["log.program"] = k.Name
	default:
		l["service.name"] = k.Name
		if k.Namespace != "" {
			l["service.namespace"] = k.Namespace
		}
	}
	if k.Environment != "" {
		l["environment"] = k.Environment
	}
	return l
}

// prune removes what ended long ago.
func (s *Store) prune(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM anomalies WHERE ended_at < now() - interval '400 days'`)
	return err
}
