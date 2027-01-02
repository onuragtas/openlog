package security

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Findings of the same attack (docs/contracts/security.md §14, D-174). Somebody logs in from an address, a program nobody knows starts, and it
// connects to that address: three findings and one story. Events that share a public address, a file hash, or on one host a user or a
// program, each within two hours of the next, are one entry with one timeline.
//
// A finding on its own is not an attack, and neither is what scans and inventories find: a hundred open vulnerabilities have the host in
// common and nothing else. Only observations with links take part (eventLinks).

// attackWindow is how long after the last event of an attack another one can join it. It is chained: an attack that goes on stays one.
const attackWindow = 2 * time.Hour

// maxCorrelated bounds the findings of one write that are compared with the others, and maxAttackPartners what one of them brings along.
const (
	maxCorrelated     = 200
	maxAttackPartners = 100
	maxAttackLinks    = 200
)

// Reasons why an attack is more severe than each of its findings.
const (
	RaisedByHosts  = "hosts"  // it is on several hosts
	RaisedByPhases = "phases" // it combines access, execution or network
	// RaisedByChain is in attack_chain.go; such an attack is critical.
)

// Attack is a group of findings.
type Attack struct {
	ID           string
	Status       string
	Severity     string
	BaseSeverity string
	RaisedBy     []string
	Hosts        []string // ids
	HostNames    []string
	Phases       []string
	Links        []string
	Findings     int
	OpenFindings int
	// Title is that of its most severe finding, and RuleID its rule.
	Title       string
	RuleID      string
	FirstSeenAt time.Time
	LastSeenAt  time.Time
	Members     []Finding // Attack only, oldest first
}

// lockAttacks serializes what changes the groups of an organization. It is taken first, before any finding is locked.
func lockAttacks(ctx context.Context, tx pgx.Tx, orgID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('openlog-security-attacks:' || $1::text, 0))`, orgID)
	return err
}

func linked(groups []*group) bool {
	return chained(groups) || slices.ContainsFunc(groups, func(g *group) bool { return len(g.obs[0].Links) > 0 })
}

// correlate puts the findings that just opened into their attacks. It marks those that made an attack severe which was not, because they
// have to be told about however mild they are themselves.
func (s *Store) correlate(ctx context.Context, tx pgx.Tx, orgID string, opened []notifiable, now time.Time) error {
	order := make([]*notifiable, 0, len(opened))
	for i := range opened {
		if len(opened[i].links) > 0 {
			order = append(order, &opened[i])
		}
	}
	slices.SortStableFunc(order, func(a, b *notifiable) int { return a.seenAt.Compare(b.seenAt) })
	if len(order) > maxCorrelated {
		order = order[:maxCorrelated]
	}
	before := map[string]string{} // attack -> how severe it, or the worst of what it was made from, was
	joined := map[string][]*notifiable{}
	for _, n := range order {
		from, to := n.seenAt.Add(-attackWindow), n.seenAt.Add(attackWindow)
		var id, severity string
		err := tx.QueryRow(ctx, `SELECT id::text, severity FROM security_attacks WHERE org_id = $1 AND status <> 'resolved' AND links && $2 AND last_seen_at >= $3 AND first_seen_at <= $4
			ORDER BY last_seen_at DESC, id LIMIT 1`, orgID, n.links, from, to).Scan(&id, &severity)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if err == pgx.ErrNoRows {
			if id, severity, err = s.startAttack(ctx, tx, orgID, n, from, to, now); err != nil {
				return err
			}
			if id == "" {
				continue
			}
		}
		if _, ok := before[id]; !ok {
			before[id] = severity
		}
		joined[id] = append(joined[id], n)
		if _, err := tx.Exec(ctx, `WITH m AS (INSERT INTO security_attack_findings (attack_id, finding_id, joined_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING)
			UPDATE security_attacks SET links = (SELECT array_agg(DISTINCT l) FROM unnest(links || $4::text[]) l), last_seen_at = greatest(last_seen_at, $5), updated_at = $3
			WHERE id = $1`, id, n.id, now, n.links, n.seenAt); err != nil {
			return err
		}
	}
	for i := range opened { // attack_chain.go
		n := &opened[i]
		id, severity, err := s.joinChain(ctx, tx, orgID, n, now)
		if err != nil {
			return err
		}
		if id == "" {
			continue
		}
		if _, ok := before[id]; !ok {
			before[id] = severity
		}
		if !slices.Contains(joined[id], n) {
			joined[id] = append(joined[id], n)
		}
	}
	for id, members := range joined {
		severity, err := updateAttack(ctx, tx, id, now)
		if err != nil {
			return err
		}
		if severityRank(severity) < severityRank(before[id]) && severityRank(severity) <= severityRank(SeverityHigh) {
			members[len(members)-1].raisedAttack = severity
		}
	}
	return nil
}

// startAttack makes an attack of a finding and those it is linked with; "" when there are none. The severity is that of the others.
func (s *Store) startAttack(ctx context.Context, tx pgx.Tx, orgID string, n *notifiable, from, to, now time.Time) (string, string, error) {
	// A finding that somebody closed is not brought back by this: they looked at it.
	rows, err := tx.Query(ctx, `SELECT f.id::text, f.severity, f.links FROM security_findings f WHERE f.org_id = $1 AND f.links <> '{}' AND f.links && $2 AND f.id <> $3 AND f.kind = 'event'
		AND f.status IN ('open', 'acknowledged') AND f.last_seen_at BETWEEN $4 AND $5
		AND NOT EXISTS (SELECT 1 FROM security_attack_findings m JOIN security_attacks a ON a.id = m.attack_id WHERE m.finding_id = f.id AND a.status <> 'resolved')
		ORDER BY f.last_seen_at DESC, f.id LIMIT $6`, orgID, n.links, n.id, from, to, maxAttackPartners)
	if err != nil {
		return "", "", err
	}
	var (
		ids, links []string
		severity   = SeverityInfo
	)
	for rows.Next() {
		var (
			id, sev string
			l       []string
		)
		if err := rows.Scan(&id, &sev, &l); err != nil {
			rows.Close()
			return "", "", err
		}
		ids, links = append(ids, id), append(links, l...)
		if severityRank(sev) < severityRank(severity) {
			severity = sev
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return "", "", err
	}
	slices.Sort(links)
	var id string
	err = tx.QueryRow(ctx, `INSERT INTO security_attacks (org_id, severity, base_severity, links, first_seen_at, last_seen_at, created_at, updated_at)
		VALUES ($1, $2, $2, $3, $4, $4, $5, $5) RETURNING id::text`, orgID, severity, slices.Compact(links), n.seenAt, now).Scan(&id)
	if err != nil {
		return "", "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO security_attack_findings (attack_id, finding_id, joined_at) SELECT $1, f, $3 FROM unnest($2::uuid[]) f`, id, ids, now)
	return id, severity, err
}

// updateAttack makes an attack agree with its findings and returns its severity.
func updateAttack(ctx context.Context, tx pgx.Tx, id string, now time.Time) (string, error) {
	rows, err := tx.Query(ctx, `SELECT f.severity, f.status, f.subject_type, f.subject_id, f.phase, f.links, CASE WHEN f.reopen_count > 0 THEN least(f.opened_at, f.last_seen_at) ELSE f.first_seen_at END,
		f.last_seen_at, f.source, f.rule_id, f.kind, EXISTS (SELECT 1 FROM security_attack_findings l WHERE l.finding_id = m.finding_id AND l.joined_at > m.joined_at)
		FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id WHERE m.attack_id = $1`, id)
	if err != nil {
		return "", err
	}
	var (
		base                 = SeverityInfo
		status               = StatusResolved
		hosts, phases, links []string
		ends                 []string
		first, last          time.Time
		n                    int
	)
	for rows.Next() {
		var (
			sev, st, subjectType, subject, phase string
			l                                    []string
			from, to                             time.Time
			source, rule, kind                   string
			moved                                bool
		)
		if err := rows.Scan(&sev, &st, &subjectType, &subject, &phase, &l, &from, &to, &source, &rule, &kind, &moved); err != nil {
			rows.Close()
			return "", err
		}
		n++
		if severityRank(sev) < severityRank(base) {
			base = sev
		}
		switch {
		case moved: // it came back as part of a later attack
		case st == StatusOpen:
			status = StatusOpen
		case st == StatusAcknowledged && status != StatusOpen:
			status = StatusAcknowledged
		}
		ends = append(ends, chainEnd(source, rule, kind, sev))
		if subjectType == SubjectHost {
			hosts = append(hosts, subject)
		}
		if phase != "" {
			phases = append(phases, phase)
		}
		links = append(links, l...)
		if first.IsZero() || from.Before(first) {
			first = from
		}
		last = later(last, to)
	}
	rows.Close()
	if err := rows.Err(); err != nil || n == 0 {
		return "", err
	}
	set := func(in []string) []string {
		if in == nil {
			return []string{}
		}
		slices.Sort(in)
		return slices.Compact(in)
	}
	hosts, phases, links = set(hosts), set(phases), set(links)
	severity, raised := raiseSeverity(base, len(hosts), len(phases))
	if isChain(ends) {
		severity, raised = SeverityCritical, append(raised, RaisedByChain)
	}
	_, err = tx.Exec(ctx, `UPDATE security_attacks SET status = $2, severity = $3, base_severity = $4, raised_by = $5, hosts = $6, phases = $7, links = $8, findings = $9,
		first_seen_at = $10, last_seen_at = $11, updated_at = $12 WHERE id = $1`, id, status, severity, base, raised, hosts, phases, links[:min(len(links), maxAttackLinks)], n, first, last, now)
	return severity, err
}

// raiseSeverity is one step above the worst finding when the attack is more than its parts: on several hosts, or more than one of access,
// execution and network. One step, whatever the number of reasons.
func raiseSeverity(base string, hosts, phases int) (string, []string) {
	raised := []string{}
	if hosts > 1 {
		raised = append(raised, RaisedByHosts)
	}
	if phases > 1 {
		raised = append(raised, RaisedByPhases)
	}
	if len(raised) == 0 {
		return base, raised
	}
	return Severities[max(0, severityRank(base)-1)], raised
}

// syncAttacks makes the attacks of findings whose status changed agree with them. The caller holds lockAttacks.
func syncAttacks(ctx context.Context, tx pgx.Tx, findings []string, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT DISTINCT attack_id::text FROM security_attack_findings WHERE finding_id = ANY($1::uuid[]) ORDER BY 1`, findings)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := updateAttack(ctx, tx, id, now); err != nil {
			return err
		}
	}
	return nil
}

// ---- reading ----

const attackSelect = `SELECT a.id::text, a.status, a.severity, a.base_severity, a.raised_by, a.hosts, a.phases, a.links, a.findings, a.first_seen_at, a.last_seen_at,
	coalesce((SELECT f.title FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id WHERE m.attack_id = a.id ORDER BY ` + severityExpr + ` DESC, f.first_seen_at, f.id LIMIT 1), ''),
	coalesce((SELECT f.rule_id FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id WHERE m.attack_id = a.id ORDER BY ` + severityExpr + ` DESC, f.first_seen_at, f.id LIMIT 1), ''),
	(SELECT count(*) FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id WHERE m.attack_id = a.id AND f.status IN ('open', 'acknowledged')),
	coalesce((SELECT array_agg(DISTINCT CASE WHEN f.subject_name <> '' THEN f.subject_name ELSE f.subject_id END) FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id
		WHERE m.attack_id = a.id), '{}')
	FROM security_attacks a`

func scanAttack(row pgx.CollectableRow) (Attack, error) {
	var a Attack
	return a, row.Scan(&a.ID, &a.Status, &a.Severity, &a.BaseSeverity, &a.RaisedBy, &a.Hosts, &a.Phases, &a.Links, &a.Findings, &a.FirstSeenAt, &a.LastSeenAt, &a.Title, &a.RuleID,
		&a.OpenFindings, &a.HostNames)
}

// AttackFilter selects attacks.
type AttackFilter struct {
	Statuses []string
	HostID   string
	// Since leaves out the attacks that nothing happened in after it; zero = none.
	Since         time.Time
	WorstFirst    bool
	Limit, Offset int
}

// Attacks returns one page of attacks, the newest first unless WorstFirst is set, and how many match.
func (s *Store) Attacks(ctx context.Context, orgID string, f AttackFilter) ([]Attack, int, error) {
	where, args := ` WHERE a.org_id = $1`, []any{orgID}
	if len(f.Statuses) > 0 {
		args = append(args, f.Statuses)
		where += fmt.Sprintf(` AND a.status = ANY($%d)`, len(args))
	}
	if f.HostID != "" {
		args = append(args, f.HostID)
		where += fmt.Sprintf(` AND $%d = ANY(a.hosts)`, len(args))
	}
	if !f.Since.IsZero() {
		args = append(args, f.Since)
		where += fmt.Sprintf(` AND a.last_seen_at >= $%d`, len(args))
	}
	order := ""
	if f.WorstFirst {
		order = worstAttackFirst // report.go
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_attacks a`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, attackSelect+where+` ORDER BY `+order+fmt.Sprintf(`a.last_seen_at DESC, a.id LIMIT %d OFFSET %d`, cmp.Or(max(0, f.Limit), 50), max(0, f.Offset)), args...)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanAttack)
	return out, total, err
}

// maxAttackMembers bounds the findings shown with an attack.
const maxAttackMembers = 200

// Attack returns an attack with its findings.
func (s *Store) Attack(ctx context.Context, orgID, id string) (*Attack, error) {
	rows, err := s.pool.Query(ctx, attackSelect+` WHERE a.org_id = $1 AND a.id::text = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	a, err := pgx.CollectExactlyOneRow(rows, scanAttack)
	if err != nil {
		return nil, mapErr(err)
	}
	rows, err = s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+` JOIN security_attack_findings mine ON mine.finding_id = f.id WHERE f.org_id = $1 AND mine.attack_id = $2
		ORDER BY f.last_seen_at DESC, f.id LIMIT $3`, orgID, a.ID, maxAttackMembers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		f, err := scanFinding(rows)
		if err != nil {
			return nil, err
		}
		a.Members = append(a.Members, *f)
	}
	slices.Reverse(a.Members)
	return &a, rows.Err()
}

// ViewAttack is Attack with an audit event, like View.
func (s *Store) ViewAttack(ctx context.Context, orgID, id string, a Actor) (*Attack, error) {
	x, err := s.Attack(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.attack.view", "security_attack", x.ID, map[string]any{"title": x.Title})
	return x, s.pool.SendBatch(ctx, b).Close()
}

// AttackEvent is one line of the timeline of an attack.
type AttackEvent struct {
	At        time.Time
	FindingID string
	RuleID    string
	Severity  string
	Subject   Subject
	Title     string
	// Text is the sample that was seen then; "" where only the time is known.
	Text  string
	Phase string
}

// Timeline lists what the findings of an attack saw, oldest first, from when it began. A finding keeps samples and not every event, so this is not a
// full record.
func (a *Attack) Timeline() []AttackEvent {
	var out []AttackEvent
	for i := range a.Members {
		f := &a.Members[i]
		add := func(at time.Time, text string) {
			if !at.Before(a.FirstSeenAt) {
				out = append(out, AttackEvent{At: at, FindingID: f.ID, RuleID: f.RuleID, Severity: f.Severity, Subject: f.Subject, Title: f.Title, Text: text, Phase: f.Phase})
			}
		}
		if len(f.Evidence) == 0 {
			add(f.LastSeenAt, "")
		}
		for _, e := range f.Evidence {
			add(e.At, e.Text)
		}
	}
	slices.SortStableFunc(out, func(x, y AttackEvent) int {
		return cmp.Or(x.At.Compare(y.At), strings.Compare(x.FindingID, y.FindingID))
	})
	return out
}

// SetAttackStatus acknowledges, reopens or resolves every finding of an attack that the change applies to, in the one way a finding
// changes: SetStatus. It returns the findings it changed. With seenAt it leaves out what joined the attack or opened again later: who answers a
// message decides about what was there when it was sent.
func (s *Store) SetAttackStatus(ctx context.Context, orgID, id, status, note string, seenAt time.Time, a Actor) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT m.finding_id::text, $3::timestamptz IS NULL OR greatest(m.joined_at, f.opened_at) <= $3 FROM security_attack_findings m JOIN security_attacks a ON a.id = m.attack_id JOIN security_findings f ON f.id = m.finding_id
		WHERE a.org_id = $1 AND a.id::text = $2 ORDER BY f.status = 'resolved', f.status = 'acknowledged', f.last_seen_at DESC, f.id`, orgID, id, nullTime(seenAt))
	if err != nil {
		return nil, err
	}
	var all int
	var ids []string
	var finding string
	var seen bool
	if _, err := pgx.ForEachRow(rows, []any{&finding, &seen}, func() error {
		if all++; seen {
			ids = append(ids, finding)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if all == 0 {
		return nil, ErrNotFound
	}
	changed := []string{}
	for part := range slices.Chunk(ids, MaxBulk) {
		c, err := s.SetStatus(ctx, orgID, part, status, note, a)
		if err != nil {
			return changed, err
		}
		changed = append(changed, c...)
	}
	if len(changed) == 0 {
		return changed, nil
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.attack."+map[string]string{StatusAcknowledged: "acknowledge", StatusOpen: "reopen", StatusResolved: "resolve"}[status], "security_attack", id,
		map[string]any{"findings": len(changed), "note": Clean(note, 500)})
	return changed, s.pool.SendBatch(ctx, b).Close()
}
