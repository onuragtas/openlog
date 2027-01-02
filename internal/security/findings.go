package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Finding is a stored finding as a reader sees it.
type Finding struct {
	ID              string
	Source          string
	RuleID          string
	Kind            string
	Severity        string
	Title           string
	Description     string
	Remediation     string
	References      []string
	Subject         Subject
	Item            string
	Scope           string
	Status          string
	AssigneeID      string
	AssigneeEmail   string
	Evidence        []Evidence
	HostVerified    *bool
	FirstSeenAt     time.Time
	LastSeenAt      time.Time
	Occurrences     int64
	OpenedAt        time.Time
	ReopenCount     int
	DueAt           *time.Time // nil for info
	Overdue         bool
	AcknowledgedAt  *time.Time
	AcknowledgedBy  string
	ResolvedAt      *time.Time
	ResolvedByEmail string
	ResolveReason   string
	// Deployments are those in whose window every change this finding reports happened (deployments.go).
	Deployments []Deployment
	// Exception is the running exception of an accepted finding.
	Exception *Exception
	// Context is what was known when it opened (context.go); ContextAt is when the rest of it was looked up.
	Context   map[string]string
	ContextAt *time.Time
	Phase     string
	// AttackID is the attack it belongs to, "" = none.
	AttackID string
	History  []HistoryEntry // Get only
}

// HistoryEntry is one line of a finding's history.
type HistoryEntry struct {
	At         time.Time
	Kind       string
	ActorEmail string
	APIKeyName string
	Note       string
	Details    map[string]any
}

// statusExpr is the status of f as of now. An exception ends when its time is up, not when the engine gets round to it.
const statusExpr = `(CASE WHEN f.status = 'accepted' AND f.accepted_until <= now() THEN 'open' ELSE f.status END)`

// dueExpr is when f should be fixed; s is security_settings, which may have no row.
const dueExpr = `(f.opened_at + make_interval(days => CASE f.severity WHEN 'critical' THEN coalesce(s.fix_days_critical, 1)
	WHEN 'high' THEN coalesce(s.fix_days_high, 7) WHEN 'medium' THEN coalesce(s.fix_days_medium, 30) WHEN 'low' THEN coalesce(s.fix_days_low, 90) END))`

const overdueExpr = `(` + statusExpr + ` IN ('open', 'acknowledged') AND coalesce(` + dueExpr + ` < now(), false))`

// duringDeployExpr sorts what happened next to a deployment after what did not, among findings that are otherwise equal.
const duringDeployExpr = `(f.deployments <> '[]'::jsonb)`

// severityExpr orders by severity, most severe highest.
const severityExpr = `array_position(ARRAY['info', 'low', 'medium', 'high', 'critical'], f.severity)`

const findingColumns = `f.id::text, f.source, f.rule_id, f.kind, f.severity, f.title, f.description, f.remediation, f.refs, f.subject_type,
	f.subject_id, f.subject_name, f.item, f.scope, ` + statusExpr + `, coalesce(f.assignee_user_id::text, ''), coalesce(ua.email, ''), f.evidence,
	f.host_verified, f.first_seen_at, f.last_seen_at, f.occurrences, f.opened_at, f.reopen_count, ` + dueExpr + `, ` + overdueExpr + `,
	f.acknowledged_at, coalesce(uk.email, ''), f.resolved_at, coalesce(ur.email, ''), f.resolve_reason,
	coalesce(e.id::text, ''), coalesce(e.reason, ''), coalesce(e.owner_user_id::text, ''), coalesce(e.owner_email, ''), e.created_at, e.expires_at, f.deployments,
	f.context, f.context_at, f.phase, coalesce(att.id, '')`

const findingFrom = ` FROM security_findings f LEFT JOIN security_settings s ON s.org_id = f.org_id
	LEFT JOIN users ua ON ua.id = f.assignee_user_id LEFT JOIN users uk ON uk.id = f.acknowledged_by LEFT JOIN users ur ON ur.id = f.resolved_by
	LEFT JOIN security_exceptions e ON e.finding_id = f.id AND e.ended_at IS NULL AND e.expires_at > now()
	LEFT JOIN LATERAL (SELECT m.attack_id::text AS id FROM security_attack_findings m WHERE m.finding_id = f.id ORDER BY m.joined_at DESC, m.attack_id LIMIT 1) att ON true`

func scanFinding(row pgx.Row) (*Finding, error) {
	var (
		f                Finding
		evidence, deploy []byte
		e                Exception
		created, expires *time.Time
	)
	if err := row.Scan(&f.ID, &f.Source, &f.RuleID, &f.Kind, &f.Severity, &f.Title, &f.Description, &f.Remediation, &f.References, &f.Subject.Type,
		&f.Subject.ID, &f.Subject.Name, &f.Item, &f.Scope, &f.Status, &f.AssigneeID, &f.AssigneeEmail, &evidence, &f.HostVerified, &f.FirstSeenAt,
		&f.LastSeenAt, &f.Occurrences, &f.OpenedAt, &f.ReopenCount, &f.DueAt, &f.Overdue, &f.AcknowledgedAt, &f.AcknowledgedBy, &f.ResolvedAt,
		&f.ResolvedByEmail, &f.ResolveReason, &e.ID, &e.Reason, &e.OwnerID, &e.OwnerEmail, &created, &expires, &deploy,
		&f.Context, &f.ContextAt, &f.Phase, &f.AttackID); err != nil {
		return nil, mapErr(err)
	}
	if err := json.Unmarshal(evidence, &f.Evidence); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(deploy, &f.Deployments); err != nil {
		return nil, err
	}
	if e.ID != "" && f.Status == StatusAccepted {
		e.FindingID, e.CreatedAt, e.ExpiresAt = f.ID, *created, *expires
		f.Exception = &e
	}
	return &f, nil
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && (pe.Code == "22P02" || pe.Code == "23503") { // not a uuid, foreign key
		return ErrNotFound
	}
	return err
}

// Filter selects findings. Empty fields match everything.
type Filter struct {
	Statuses    []string
	Severities  []string
	Kind        string
	Source      string
	RuleID      string
	SubjectType string
	SubjectID   string
	AssigneeID  string
	Overdue     bool
	// DueBefore keeps the undecided findings that are due before it, overdue ones included; zero = all.
	DueBefore time.Time
	// Query is a case-insensitive substring of the title, the item, the rule or the subject.
	Query string

	Sort   string // a key of FindingSorts
	Asc    bool
	Limit  int
	Offset int
}

// FindingSorts are the columns a list can be sorted by.
var FindingSorts = map[string]string{
	"severity":   severityExpr,
	"last_seen":  "f.last_seen_at",
	"first_seen": "f.first_seen_at",
	"due":        dueExpr,
	"title":      "lower(f.title)",
	"subject":    "lower(CASE WHEN f.subject_name <> '' THEN f.subject_name ELSE f.subject_id END)",
}

func (f Filter) where(orgID string) (string, []any) {
	args := []any{orgID}
	conds := []string{"f.org_id = $1"}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if len(f.Statuses) > 0 {
		add(statusExpr+" = ANY(?)", f.Statuses)
	}
	if len(f.Severities) > 0 {
		add("f.severity = ANY(?)", f.Severities)
	}
	for _, c := range []struct{ col, v string }{{"f.kind", f.Kind}, {"f.source", f.Source}, {"f.rule_id", f.RuleID},
		{"f.subject_type", f.SubjectType}, {"f.subject_id", f.SubjectID}, {"f.assignee_user_id::text", f.AssigneeID}} {
		if c.v != "" {
			add(c.col+" = ?", c.v)
		}
	}
	if !f.DueBefore.IsZero() {
		add(statusExpr+` IN ('open', 'acknowledged') AND `+dueExpr+` < ?`, f.DueBefore)
	}
	if f.Overdue {
		conds = append(conds, overdueExpr)
	}
	if f.Query != "" {
		// Titles are stored in English; people also search for what the console shows them.
		args = append(args, rulesSaying(f.Query))
		add(fmt.Sprintf(`(f.rule_id = ANY($%d) OR strpos(lower(f.title || ' ' || f.item || ' ' || f.rule_id || ' ' || f.subject_id || ' ' || f.subject_name), lower(?)) > 0)`, len(args)), f.Query)
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// List returns one page of findings and how many match in total.
func (s *Store) List(ctx context.Context, orgID string, f Filter) ([]Finding, int, error) {
	where, args := f.where(orgID)
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_findings f LEFT JOIN security_settings s ON s.org_id = f.org_id`+where, args...).
		Scan(&total); err != nil {
		return nil, 0, err
	}
	col, ok := FindingSorts[f.Sort]
	if !ok {
		col = FindingSorts["severity"]
	}
	dir := "DESC"
	if f.Asc {
		dir = "ASC"
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+where+
		fmt.Sprintf(" ORDER BY %s %s NULLS LAST, "+duringDeployExpr+", f.last_seen_at DESC, f.id LIMIT %d OFFSET %d", col, dir, limit, max(0, f.Offset)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Finding{}
	for rows.Next() {
		x, err := scanFinding(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *x)
	}
	return out, total, rows.Err()
}

// Summary counts the findings of an organization.
type Summary struct {
	ByStatus   map[string]int
	BySeverity map[string]int // open and acknowledged
	Overdue    int
	// Sources and Rules present, for filters.
	Sources []string
}

// Summary counts every finding of the organization, whatever the filters of a list.
func (s *Store) Summary(ctx context.Context, orgID string) (*Summary, error) {
	out := &Summary{ByStatus: map[string]int{StatusOpen: 0, StatusAcknowledged: 0, StatusAccepted: 0, StatusResolved: 0}, BySeverity: map[string]int{}, Sources: []string{}}
	for _, sev := range Severities {
		out.BySeverity[sev] = 0
	}
	rows, err := s.pool.Query(ctx, `SELECT `+statusExpr+`, f.severity, f.source, count(*), count(*) FILTER (WHERE `+overdueExpr+`)
		FROM security_findings f LEFT JOIN security_settings s ON s.org_id = f.org_id WHERE f.org_id = $1 GROUP BY 1, 2, 3`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			status, severity, source string
			n, overdue               int
		)
		if err := rows.Scan(&status, &severity, &source, &n, &overdue); err != nil {
			return nil, err
		}
		out.ByStatus[status] += n
		if status == StatusOpen || status == StatusAcknowledged {
			out.BySeverity[severity] += n
		}
		out.Overdue += overdue
		if !slices.Contains(out.Sources, source) {
			out.Sources = append(out.Sources, source)
		}
	}
	slices.Sort(out.Sources)
	return out, rows.Err()
}

// Get returns a finding with its history. View is the audited form for people.
func (s *Store) Get(ctx context.Context, orgID, id string) (*Finding, error) {
	f, err := scanFinding(s.pool.QueryRow(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.id::text = $2`, orgID, id))
	if err != nil {
		return nil, err
	}
	// The beginning explains the finding and the end its present state; what lies between can be long.
	rows, err := s.pool.Query(ctx, `SELECT at, kind, actor_email, actor_api_key_name, note, details FROM security_finding_history
		WHERE org_id = $1 AND finding_id = $2 ORDER BY id DESC LIMIT 200`, orgID, f.ID)
	if err != nil {
		return nil, err
	}
	f.History, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (HistoryEntry, error) {
		var h HistoryEntry
		return h, row.Scan(&h.At, &h.Kind, &h.ActorEmail, &h.APIKeyName, &h.Note, &h.Details)
	})
	return f, err
}

// View is Get with an audit event: who looked at the details of a finding is part of the record.
func (s *Store) View(ctx context.Context, orgID, id string, a Actor) (*Finding, error) {
	f, err := s.Get(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.finding.view", "security_finding", f.ID, map[string]any{"title": f.Title})
	return f, s.pool.SendBatch(ctx, b).Close()
}

// MaxBulk is how many findings one status change may name.
const MaxBulk = 200

// SetStatus acknowledges, reopens or resolves findings, each with a history entry and an audit event. It returns the ids it changed;
// one that does not exist or whose status does not allow the change is left out. Accepting a risk is CreateException.
func (s *Store) SetStatus(ctx context.Context, orgID string, ids []string, status, note string, a Actor) ([]string, error) {
	var (
		from   []string
		action string
		kind   string
	)
	switch status {
	case StatusAcknowledged:
		from, action, kind = []string{StatusOpen}, "security.finding.acknowledge", historyAcknowledged
	case StatusOpen:
		from, action, kind = []string{StatusAcknowledged, StatusResolved}, "security.finding.reopen", historyReopened
	case StatusResolved:
		from, action, kind = []string{StatusOpen, StatusAcknowledged, StatusAccepted}, "security.finding.resolve", historyResolved
	default:
		return nil, invalid("status", "must be open, acknowledged or resolved")
	}
	if len(ids) == 0 || len(ids) > MaxBulk {
		return nil, invalid("ids", "between 1 and %d findings", MaxBulk)
	}
	valid := make([]string, 0, len(ids))
	for _, id := range ids {
		if validID(id) {
			valid = append(valid, id)
		}
	}
	now := s.clock()
	changed := []string{}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		changed = changed[:0]
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT f.id::text, `+statusExpr+`, f.title FROM security_findings f
			WHERE f.org_id = $1 AND f.id = ANY($2::uuid[]) ORDER BY f.fingerprint FOR UPDATE`, orgID, valid)
		if err != nil {
			return err
		}
		titles := map[string]string{}
		for rows.Next() {
			var id, cur, title string
			if err := rows.Scan(&id, &cur, &title); err != nil {
				rows.Close()
				return err
			}
			if slices.Contains(from, cur) {
				changed = append(changed, id)
				titles[id] = title
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil || len(changed) == 0 {
			return err
		}
		b := &pgx.Batch{}
		switch status {
		case StatusAcknowledged:
			b.Queue(`UPDATE security_findings SET status = 'acknowledged', acknowledged_at = $2, acknowledged_by = $3, accepted_until = NULL,
				digest_pending_since = NULL, updated_at = $2 WHERE id = ANY($1::uuid[])`, changed, now, nullID(a.UserID))
		case StatusOpen:
			b.Queue(`UPDATE security_findings SET opened_at = CASE WHEN status = 'resolved' THEN $2 ELSE opened_at END,
				reopen_count = reopen_count + CASE WHEN status = 'resolved' THEN 1 ELSE 0 END, status = 'open', acknowledged_at = NULL, acknowledged_by = NULL,
				resolved_at = NULL, resolved_by = NULL, resolve_reason = '', resolved_as_of = NULL, updated_at = $2 WHERE id = ANY($1::uuid[])`, changed, now)
		case StatusResolved:
			b.Queue(`UPDATE security_findings SET status = 'resolved', resolved_at = $2, resolved_by = $3, resolve_reason = 'manual', resolved_as_of = $2,
				accepted_until = NULL, digest_pending_since = NULL, updated_at = $2 WHERE id = ANY($1::uuid[])`, changed, now, nullID(a.UserID))
		}
		for _, id := range changed {
			details := map[string]any{}
			if status == StatusResolved {
				details["reason"] = "manual"
			}
			if status != StatusOpen {
				// Only an exception that a decision of today overrules ends; an expired one is closed under its own name.
				b.Queue(`UPDATE security_exceptions SET ended_at = $2, end_reason = CASE WHEN expires_at <= $2 THEN 'expired' ELSE 'revoked' END
					WHERE finding_id = $1 AND ended_at IS NULL`, id, now)
			}
			history(b, orgID, id, kind, a, note, details, now)
			audit(b, orgID, a, action, "security_finding", id, map[string]any{"title": titles[id], "note": Clean(note, 500)})
		}
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		return syncAttacks(ctx, tx, changed, now)
	})
	return changed, err
}

// Assign makes a member of the organization responsible for a finding ("" = nobody).
func (s *Store) Assign(ctx context.Context, orgID, id, userID string, a Actor) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		email := ""
		if userID != "" {
			var err error
			if email, err = memberEmail(ctx, tx, orgID, userID); err != nil {
				return err
			}
		}
		var title string
		if err := tx.QueryRow(ctx, `UPDATE security_findings SET assignee_user_id = $3, updated_at = $4 WHERE org_id = $1 AND id::text = $2 RETURNING title`,
			orgID, id, nullID(userID), now).Scan(&title); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		history(b, orgID, id, historyAssigned, a, "", map[string]any{"assignee": email}, now)
		audit(b, orgID, a, "security.finding.assign", "security_finding", id, map[string]any{"title": title, "assignee": email})
		return tx.SendBatch(ctx, b).Close()
	})
}

// AddNote adds a line to the history.
func (s *Store) AddNote(ctx context.Context, orgID, id, note string, a Actor) error {
	if note = Clean(note, 4000); note == "" {
		return invalid("note", "is required")
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var title string
		if err := tx.QueryRow(ctx, `SELECT title FROM security_findings WHERE org_id = $1 AND id::text = $2`, orgID, id).Scan(&title); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		history(b, orgID, id, historyNote, a, note, nil, s.clock())
		audit(b, orgID, a, "security.finding.note", "security_finding", id, map[string]any{"title": title})
		return tx.SendBatch(ctx, b).Close()
	})
}

// memberEmail returns the address of a member of the organization.
func memberEmail(ctx context.Context, tx pgx.Tx, orgID, userID string) (string, error) {
	var email string
	err := tx.QueryRow(ctx, `SELECT u.email FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.org_id = $1 AND m.user_id::text = $2`,
		orgID, userID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUnknownOwner
	}
	return email, err
}
