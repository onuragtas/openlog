package security

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Exception is an accepted risk: why, who answers for it and until when.
type Exception struct {
	ID             string
	FindingID      string
	FindingTitle   string
	Severity       string
	Subject        Subject
	Reason         string
	OwnerID        string
	OwnerEmail     string
	CreatedByEmail string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	EndedAt        *time.Time
	EndReason      string
}

// blindness are the rules that say openlog no longer sees something. An accepted one would keep that quiet for months, which is what
// somebody who switched the sensor off needs; so its exception ends within MaxBlindExceptionDuration.
var blindness = map[string]bool{
	RuleSensorSilent: true, builtinPrefix + "sensor-degraded": true, builtinPrefix + "sensor-events-lost": true, builtinPrefix + "host-identity-mismatch": true,
	builtinPrefix + "log-tampering": true, builtinPrefix + "journal-reset": true, builtinPrefix + "database-audit-off": true,
	builtinPrefix + "database-audit-silent": true, builtinPrefix + "check-silent": true, builtinPrefix + "installation-backup-untested": true,
	// Of other parts of openlog that came later than this list.
	builtinPrefix + "host-no-system-log": true, builtinPrefix + "journal-lost": true, builtinPrefix + "sensor-log-tampering": true,
}

// MaxExceptionOf is how long the findings of a rule may be accepted for.
func MaxExceptionOf(ruleID string) time.Duration {
	if blindness[ruleID] {
		return MaxBlindExceptionDuration
	}
	return MaxExceptionDuration
}

// CreateException accepts the risk of a finding until expiresAt, replacing a running exception. There is no permanent exception:
// expiresAt is required and at most MaxExceptionDuration away.
func (s *Store) CreateException(ctx context.Context, orgID, findingID, reason, ownerID string, expiresAt time.Time, a Actor) (*Exception, error) {
	if reason = Clean(reason, 2000); reason == "" {
		return nil, invalid("reason", "is required")
	}
	if ownerID == "" {
		return nil, invalid("owner_user_id", "is required")
	}
	if expiresAt.IsZero() {
		return nil, invalid("expires_at", "is required")
	}
	now := s.clock()
	expiresAt = expiresAt.UTC().Truncate(time.Microsecond)
	if !expiresAt.After(now) || expiresAt.After(now.Add(MaxExceptionDuration)) {
		return nil, invalid("expires_at", "must be in the future and at most 90 days away")
	}
	var id string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return err
		}
		var status, title, rule string
		if err := tx.QueryRow(ctx, `SELECT status, title, rule_id FROM security_findings WHERE org_id = $1 AND id::text = $2 FOR UPDATE`, orgID, findingID).
			Scan(&status, &title, &rule); err != nil {
			return mapErr(err)
		}
		if limit := MaxExceptionOf(rule); expiresAt.After(now.Add(limit)) {
			return invalid("expires_at", "must be at most %d days away: the finding says that openlog does not see something", int(limit.Hours()/24))
		}
		if status == StatusResolved {
			return ErrConflict
		}
		email, err := memberEmail(ctx, tx, orgID, ownerID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE security_exceptions SET ended_at = $2, end_reason = CASE WHEN expires_at <= $2 THEN 'expired' ELSE 'replaced' END
			WHERE finding_id = $1 AND ended_at IS NULL`, findingID, now); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_exceptions (org_id, finding_id, reason, owner_user_id, owner_email, created_by, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::text`, orgID, findingID, reason, ownerID, email, nullID(a.UserID), now, expiresAt).Scan(&id); err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_findings SET status = 'accepted', accepted_until = $2, digest_pending_since = NULL, updated_at = $3 WHERE id = $1`,
			findingID, expiresAt, now)
		details := map[string]any{"owner": email, "expires_at": expiresAt.Format(time.RFC3339)}
		history(b, orgID, findingID, historyAccepted, a, reason, details, now)
		audit(b, orgID, a, "security.exception.create", "security_finding", findingID,
			map[string]any{"title": title, "reason": Clean(reason, 500), "owner": email, "expires_at": expiresAt.Format(time.RFC3339)})
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		return syncAttacks(ctx, tx, []string{findingID}, now)
	})
	if err != nil {
		return nil, err
	}
	return s.exception(ctx, orgID, id)
}

const exceptionSelect = `SELECT e.id::text, e.finding_id::text, f.title, f.severity, f.subject_type, f.subject_id, f.subject_name, e.reason,
	coalesce(e.owner_user_id::text, ''), e.owner_email, coalesce(u.email, ''), e.created_at, e.expires_at,
	coalesce(e.ended_at, CASE WHEN e.expires_at <= now() THEN e.expires_at END),
	CASE WHEN e.ended_at IS NULL AND e.expires_at <= now() THEN 'expired' ELSE e.end_reason END
	FROM security_exceptions e JOIN security_findings f ON f.id = e.finding_id LEFT JOIN users u ON u.id = e.created_by`

func scanException(row pgx.CollectableRow) (Exception, error) {
	var e Exception
	err := row.Scan(&e.ID, &e.FindingID, &e.FindingTitle, &e.Severity, &e.Subject.Type, &e.Subject.ID, &e.Subject.Name, &e.Reason, &e.OwnerID,
		&e.OwnerEmail, &e.CreatedByEmail, &e.CreatedAt, &e.ExpiresAt, &e.EndedAt, &e.EndReason)
	return e, err
}

func (s *Store) exception(ctx context.Context, orgID, id string) (*Exception, error) {
	rows, err := s.pool.Query(ctx, exceptionSelect+` WHERE e.org_id = $1 AND e.id = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	e, err := pgx.CollectExactlyOneRow(rows, scanException)
	return &e, mapErr(err)
}

// ListExceptions returns the running exceptions, soonest expiry first, or with ended the past ones, newest first.
func (s *Store) ListExceptions(ctx context.Context, orgID string, ended bool, limit, offset int) ([]Exception, int, error) {
	cond, order := ` e.pattern_id IS NULL AND e.ended_at IS NULL AND e.expires_at > now()`, ` ORDER BY e.expires_at, e.id`
	if ended {
		cond, order = ` e.pattern_id IS NULL AND (e.ended_at IS NOT NULL OR e.expires_at <= now())`, ` ORDER BY coalesce(e.ended_at, e.expires_at) DESC, e.id`
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_exceptions e WHERE e.org_id = $1 AND`+cond, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, exceptionSelect+` WHERE e.org_id = $1 AND`+cond+order+` LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanException)
	if out == nil {
		out = []Exception{}
	}
	return out, total, err
}

// RevokeException ends a running exception; its finding is open again.
func (s *Store) RevokeException(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return err
		}
		var findingID, title string
		// The finding first, as every other writer does.
		err := tx.QueryRow(ctx, `SELECT f.id::text, f.title FROM security_findings f WHERE f.org_id = $1
			AND f.id = (SELECT finding_id FROM security_exceptions WHERE org_id = $1 AND id::text = $2) FOR UPDATE`, orgID, id).Scan(&findingID, &title)
		if err != nil {
			return mapErr(err)
		}
		now := s.clock()
		tag, err := tx.Exec(ctx, `UPDATE security_exceptions SET ended_at = $2, end_reason = 'revoked' WHERE id::text = $1 AND ended_at IS NULL`, id, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrConflict
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_findings SET status = 'open', accepted_until = NULL, acknowledged_at = NULL, acknowledged_by = NULL,
			reopen_count = reopen_count + 1, updated_at = $2 WHERE id = $1 AND status = 'accepted'`, findingID, now)
		history(b, orgID, findingID, historyRevoked, a, "", nil, now)
		audit(b, orgID, a, "security.exception.revoke", "security_finding", findingID, map[string]any{"title": title})
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		return syncAttacks(ctx, tx, []string{findingID}, now)
	})
}

// ExpireExceptions reopens the findings whose exception has run out, and announces them like new ones. It is safe to call from
// several processes.
func (s *Store) ExpireExceptions(ctx context.Context) (int, error) {
	now := s.clock()
	// An exception can outlive its finding, which was fixed in the meantime; then there is nothing to reopen.
	if _, err := s.pool.Exec(ctx, `UPDATE security_exceptions e SET ended_at = $1, end_reason = 'expired' FROM security_findings f
		WHERE f.id = e.finding_id AND e.ended_at IS NULL AND e.expires_at <= $1 AND f.status = 'resolved'`, now); err != nil {
		return 0, err
	}
	if _, err := s.pool.Exec(ctx, `UPDATE security_exception_patterns SET ended_at = $1, end_reason = 'expired' WHERE ended_at IS NULL AND expires_at <= $1`, now); err != nil {
		return 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id::text, org_id::text FROM security_findings WHERE status = 'accepted' AND accepted_until <= $1
		ORDER BY accepted_until LIMIT 500`, now)
	if err != nil {
		return 0, err
	}
	type due struct{ id, org string }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.id, &d.org)
	})
	if err != nil {
		return 0, err
	}
	reopened := 0
	for _, d := range list {
		err = s.inTx(ctx, func(tx pgx.Tx) error {
			if err := lockAttacks(ctx, tx, d.org); err != nil {
				return err
			}
			n := notifiable{id: d.id, reopened: true}
			err := tx.QueryRow(ctx, `UPDATE security_findings SET status = 'open', accepted_until = NULL, acknowledged_at = NULL, acknowledged_by = NULL,
				reopen_count = reopen_count + 1, updated_at = $2 WHERE id = $1 AND status = 'accepted' AND accepted_until <= $2
				RETURNING reopen_count, kind, severity, title, subject_type, subject_id, subject_name, item, source, rule_id, last_seen_at`, d.id, now).
				Scan(&n.reopenCount, &n.kind, &n.severity, &n.title, &n.subject.Type, &n.subject.ID, &n.subject.Name, &n.item, &n.source, &n.ruleID, &n.seenAt)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil // another process was first
			}
			if err != nil {
				return err
			}
			b := &pgx.Batch{}
			s.endException(b, d.id, "expired", now)
			history(b, d.org, d.id, historyExpired, Actor{}, "", nil, now)
			if err := tx.SendBatch(ctx, b).Close(); err != nil {
				return err
			}
			if err := syncAttacks(ctx, tx, []string{d.id}, now); err != nil {
				return err
			}
			reopened++
			return s.announce(ctx, tx, d.org, []notifiable{n}, now)
		})
		if err != nil {
			return reopened, err
		}
	}
	return reopened, nil
}
