package security

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Exceptions by pattern (docs/contracts/security-operations.md §6, D-185). The same expected thing on ten hosts is one decision. A finding that a pattern covers is accepted
// in the moment it opens, with an exception like any other: it has the reason, the owner and the end of the pattern, and nobody is told. What is covered is looked at when a
// finding opens; what is open already is accepted when the pattern is made.

const maxPatternsPerOrg = 500

// ExceptionPattern is one of them.
type ExceptionPattern struct {
	ID string
	// RuleID and Item may hold "*" for any text. HostID "" is every host, and everything that is no host.
	RuleID, HostID, Item string
	HostName             string
	Reason               string
	Origin               string // manual or import
	OwnerID, OwnerEmail  string
	CreatedByEmail       string
	CreatedAt, ExpiresAt time.Time
	EndedAt              *time.Time
	EndReason            string
	LastUsedAt           *time.Time
	// Findings it covers now.
	Findings int
}

// matchPattern compares the whole of s, where "*" in the pattern is any text.
func matchPattern(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == s
	}
	first, last := parts[0], parts[len(parts)-1]
	if len(s) < len(first)+len(last) || !strings.HasPrefix(s, first) || !strings.HasSuffix(s, last) {
		return false
	}
	s = s[len(first) : len(s)-len(last)]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(s, p)
		if i < 0 {
			return false
		}
		s = s[i+len(p):]
	}
	return true
}

// likePattern is matchPattern for PostgreSQL.
func likePattern(pattern string) string {
	return strings.ReplaceAll(strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(pattern), "*", "%")
}

func (p *ExceptionPattern) covers(o *Observation) bool {
	return (p.HostID == "" || o.Subject.Type == SubjectHost && o.Subject.ID == p.HostID) && matchPattern(p.RuleID, o.RuleID) && matchPattern(p.Item, o.Item)
}

// wide reports a pattern that comes close to switching a rule off: everything a rule finds on every host, or several rules at once.
func (p *ExceptionPattern) wide() bool {
	return strings.Contains(p.RuleID, "*") || p.HostID == "" && strings.Trim(p.Item, "*") == ""
}

func (p *ExceptionPattern) normalize(now time.Time) error {
	p.RuleID, p.HostID, p.Item = strings.TrimSpace(p.RuleID), strings.TrimSpace(p.HostID), strings.TrimSpace(p.Item)
	if p.Item == "" {
		p.Item = "*"
	}
	for _, f := range []struct {
		name, v string
		max     int
	}{{"rule_id", p.RuleID, 200}, {"host_id", p.HostID, 256}, {"item", p.Item, 1000}} {
		if len(f.v) > f.max || oneLine(f.v, f.max) != f.v {
			return invalid(f.name, "must be one line of at most %d bytes", f.max)
		}
	}
	if len(strings.ReplaceAll(p.RuleID, "*", "")) < 3 {
		return invalid("rule_id", "name a rule; \"*\" stands for a part of the name and not for every rule")
	}
	if p.Reason = Clean(p.Reason, 2000); p.Reason == "" {
		return invalid("reason", "is required")
	}
	if p.ExpiresAt.IsZero() {
		return invalid("expires_at", "is required; there are no permanent exceptions")
	}
	p.ExpiresAt = p.ExpiresAt.UTC().Truncate(time.Microsecond)
	if !p.ExpiresAt.After(now) || p.ExpiresAt.After(now.Add(MaxExceptionDuration)) {
		return invalid("expires_at", "must be in the future and at most 90 days away")
	}
	return nil
}

const patternMatch = ` f.org_id = $1 AND f.rule_id LIKE $2 AND f.item LIKE $3 AND ($4 = '' OR f.subject_type = 'host' AND f.subject_id = $4)`

// PreviewPattern says how many open findings a pattern would accept, and names some.
func (s *Store) PreviewPattern(ctx context.Context, orgID string, p ExceptionPattern) (int, []string, error) {
	now := s.clock()
	if p.ExpiresAt.IsZero() {
		p.ExpiresAt = now.Add(time.Hour)
	}
	p.Reason = orDefault(p.Reason, "-")
	if err := p.normalize(now); err != nil {
		return 0, nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT count(*) OVER (), f.title || ' [' || coalesce(nullif(f.subject_name, ''), f.subject_id) || ']' FROM security_findings f WHERE`+patternMatch+`
		AND `+statusExpr+` IN ('open', 'acknowledged') ORDER BY f.last_seen_at DESC, f.id LIMIT 5`, orgID, likePattern(p.RuleID), likePattern(p.Item), p.HostID)
	if err != nil {
		return 0, nil, err
	}
	n, titles := 0, []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&n, &t); err != nil {
			rows.Close()
			return 0, nil, err
		}
		titles = append(titles, t)
	}
	rows.Close()
	return n, titles, rows.Err()
}

// CreatePattern stores a pattern and accepts the open findings it covers. One with the same rule, host and item takes the place of the one before. accepted is how many findings
// it covers.
func (s *Store) CreatePattern(ctx context.Context, orgID string, p ExceptionPattern, a Actor) (out *ExceptionPattern, accepted int, err error) {
	now := s.clock()
	if err := p.normalize(now); err != nil {
		return nil, 0, err
	}
	if p.OwnerID == "" {
		return nil, 0, invalid("owner_user_id", "is required")
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_exception_patterns WHERE org_id = $1 AND ended_at IS NULL`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= maxPatternsPerOrg {
			return invalid("rule_id", "at most %d patterns in one organization", maxPatternsPerOrg)
		}
		if p.OwnerEmail, err = memberEmail(ctx, tx, orgID, p.OwnerID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE security_exception_patterns SET ended_at = $5, end_reason = CASE WHEN expires_at <= $5 THEN 'expired' ELSE 'replaced' END
			WHERE org_id = $1 AND rule_id = $2 AND host_id = $3 AND item = $4 AND ended_at IS NULL`, orgID, p.RuleID, p.HostID, p.Item, now); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_exception_patterns (org_id, rule_id, host_id, item, reason, origin, owner_user_id, owner_email, created_by, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id::text`, orgID, p.RuleID, p.HostID, p.Item, p.Reason, orDefault(p.Origin, OriginByHand), p.OwnerID, p.OwnerEmail,
			nullID(a.UserID), now, p.ExpiresAt).Scan(&p.ID); err != nil {
			return err
		}
		// Those a person accepted one by one keep their own exception; those of an earlier pattern get the new end.
		rows, err := tx.Query(ctx, `SELECT f.id::text FROM security_findings f WHERE`+patternMatch+` AND (`+statusExpr+` IN ('open', 'acknowledged')
			OR f.status = 'accepted' AND EXISTS (SELECT 1 FROM security_exceptions e WHERE e.finding_id = f.id AND e.ended_at IS NULL AND e.pattern_id IS NOT NULL))
			ORDER BY f.fingerprint FOR UPDATE OF f`, orgID, likePattern(p.RuleID), likePattern(p.Item), p.HostID)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		accepted = len(ids)
		b := &pgx.Batch{}
		for _, id := range ids {
			s.acceptByPattern(b, orgID, id, &p, now)
			b.Queue(`UPDATE security_findings SET status = 'accepted', accepted_until = $2, digest_pending_since = NULL, updated_at = $3 WHERE id = $1`, id, p.ExpiresAt, now)
		}
		audit(b, orgID, a, "security.exception.pattern.create", "security_exception_pattern", p.ID, map[string]any{"rule": p.RuleID, "host_id": p.HostID, "item": p.Item,
			"reason": Clean(p.Reason, 500), "owner": p.OwnerEmail, "expires_at": p.ExpiresAt.Format(time.RFC3339), "findings": len(ids), "wide": p.wide()})
		if err := tx.SendBatch(ctx, b).Close(); err != nil || len(ids) == 0 {
			return err
		}
		return syncAttacks(ctx, tx, ids, now)
	})
	if err != nil {
		return nil, 0, err
	}
	out, err = s.pattern(ctx, orgID, p.ID)
	return out, accepted, err
}

// OriginByHand and OriginByImport say where a pattern is from.
const (
	OriginByHand   = "manual"
	OriginByImport = "import"
)

// acceptByPattern queues the exception of one finding; the caller sets its status.
func (s *Store) acceptByPattern(b *pgx.Batch, orgID, findingID string, p *ExceptionPattern, now time.Time) {
	b.Queue(`UPDATE security_exceptions SET ended_at = $2, end_reason = CASE WHEN expires_at <= $2 THEN 'expired' ELSE 'replaced' END WHERE finding_id = $1 AND ended_at IS NULL`, findingID, now)
	b.Queue(`INSERT INTO security_exceptions (org_id, finding_id, reason, owner_user_id, owner_email, created_at, expires_at, pattern_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		orgID, findingID, p.Reason, nullID(p.OwnerID), p.OwnerEmail, now, p.ExpiresAt, p.ID)
	b.Queue(`UPDATE security_exception_patterns SET last_used_at = $2 WHERE id = $1`, p.ID, now)
	history(b, orgID, findingID, historyAccepted, Actor{}, p.Reason, map[string]any{"owner": p.OwnerEmail, "expires_at": p.ExpiresAt.Format(time.RFC3339), "pattern": p.RuleID + " " + p.Item}, now)
}

const patternSelect = `SELECT x.id::text, x.rule_id, x.host_id, coalesce(h.host_name, ''), x.item, x.reason, x.origin, coalesce(x.owner_user_id::text, ''), x.owner_email, coalesce(u.email, ''),
	x.created_at, x.expires_at, coalesce(x.ended_at, CASE WHEN x.expires_at <= now() THEN x.expires_at END), CASE WHEN x.ended_at IS NULL AND x.expires_at <= now() THEN 'expired' ELSE x.end_reason END,
	x.last_used_at, (SELECT count(*) FROM security_exceptions e JOIN security_findings f ON f.id = e.finding_id WHERE e.pattern_id = x.id AND e.ended_at IS NULL AND f.status = 'accepted')
	FROM security_exception_patterns x LEFT JOIN users u ON u.id = x.created_by` + hostNameJoin

func scanPattern(row pgx.CollectableRow) (ExceptionPattern, error) {
	var p ExceptionPattern
	return p, row.Scan(&p.ID, &p.RuleID, &p.HostID, &p.HostName, &p.Item, &p.Reason, &p.Origin, &p.OwnerID, &p.OwnerEmail, &p.CreatedByEmail, &p.CreatedAt, &p.ExpiresAt, &p.EndedAt, &p.EndReason,
		&p.LastUsedAt, &p.Findings)
}

func (s *Store) pattern(ctx context.Context, orgID, id string) (*ExceptionPattern, error) {
	rows, err := s.pool.Query(ctx, patternSelect+` WHERE x.org_id = $1 AND x.id = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, scanPattern)
	return &p, mapErr(err)
}

// Patterns lists the patterns that count, the soonest end first, or with ended the past ones, the newest first.
func (s *Store) Patterns(ctx context.Context, orgID string, ended bool, limit, offset int) ([]ExceptionPattern, int, error) {
	cond, order := ` x.ended_at IS NULL AND x.expires_at > now()`, ` ORDER BY x.expires_at, x.id`
	if ended {
		cond, order = ` (x.ended_at IS NOT NULL OR x.expires_at <= now())`, ` ORDER BY coalesce(x.ended_at, x.expires_at) DESC, x.id`
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_exception_patterns x WHERE x.org_id = $1 AND`+cond, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, patternSelect+` WHERE x.org_id = $1 AND`+cond+order+` LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanPattern)
	if out == nil {
		out = []ExceptionPattern{}
	}
	return out, total, err
}

// activePatterns are those a finding that opens now is compared with, the longest-lasting first.
func activePatterns(ctx context.Context, tx pgx.Tx, orgID string, now time.Time) ([]ExceptionPattern, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, rule_id, host_id, item, reason, coalesce(owner_user_id::text, ''), owner_email, expires_at FROM security_exception_patterns
		WHERE org_id = $1 AND ended_at IS NULL AND expires_at > $2 ORDER BY expires_at DESC, id`, orgID, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ExceptionPattern, error) {
		var p ExceptionPattern
		return p, row.Scan(&p.ID, &p.RuleID, &p.HostID, &p.Item, &p.Reason, &p.OwnerID, &p.OwnerEmail, &p.ExpiresAt)
	})
}

// EndPattern ends a pattern; the findings it accepted are open again.
func (s *Store) EndPattern(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return err
		}
		now := s.clock()
		var rule, item string
		if err := tx.QueryRow(ctx, `UPDATE security_exception_patterns SET ended_at = $3, end_reason = 'revoked' WHERE org_id = $1 AND id::text = $2 AND ended_at IS NULL RETURNING rule_id, item`,
			orgID, id, now).Scan(&rule, &item); err != nil {
			return mapErr(err)
		}
		rows, err := tx.Query(ctx, `SELECT f.id::text FROM security_findings f WHERE f.org_id = $1 AND f.status = 'accepted'
			AND EXISTS (SELECT 1 FROM security_exceptions e WHERE e.finding_id = f.id AND e.ended_at IS NULL AND e.pattern_id = $2) ORDER BY f.fingerprint FOR UPDATE OF f`, orgID, id)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_exceptions SET ended_at = $2, end_reason = 'revoked' WHERE pattern_id = $1 AND ended_at IS NULL`, id, now)
		b.Queue(`UPDATE security_findings SET status = 'open', accepted_until = NULL, acknowledged_at = NULL, acknowledged_by = NULL, reopen_count = reopen_count + 1, updated_at = $2
			WHERE id = ANY($1::uuid[])`, ids, now)
		for _, f := range ids {
			history(b, orgID, f, historyRevoked, a, "", nil, now)
		}
		audit(b, orgID, a, "security.exception.pattern.end", "security_exception_pattern", id, map[string]any{"rule": rule, "item": item, "findings": len(ids)})
		if err := tx.SendBatch(ctx, b).Close(); err != nil || len(ids) == 0 {
			return err
		}
		return syncAttacks(ctx, tx, ids, now)
	})
}
