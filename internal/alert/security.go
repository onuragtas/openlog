package alert

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Security findings (docs/contracts/security.md §6, D-161) go out through this outbox, the organization's routing rules and its
// channels. They have no incident: incidents are visible to every member of the organization and findings are not.

// Notification kinds without an incident.
const (
	KindFinding        = "finding"
	KindSecurityDigest = "security_digest"
	// KindSystem is a message about openlog itself (internal/sysnotice).
	KindSystem = "system"
)

// Rule types a routing rule can match on that no alert rule can have.
const (
	TypeSecurityFinding = "security_finding"
	TypeSecurityDigest  = "security_digest"
	TypeSystem          = "system"
)

var routeOnlyTypes = map[string]bool{TypeSecurityFinding: true, TypeSecurityDigest: true, TypeSystem: true, TypeSuddenChange: true}

// withoutIncident reports a kind that is delivered on its own.
func withoutIncident(kind string) bool {
	return kind == KindFinding || kind == KindSecurityDigest || kind == KindSystem
}

// Enqueue writes outbox rows in the transaction that caused them. A row whose idempotency key exists is skipped.
func Enqueue(ctx context.Context, tx pgx.Tx, ns []Notification) error {
	if len(ns) == 0 {
		return nil
	}
	b := &pgx.Batch{}
	queueNotifications(b, ns)
	return tx.SendBatch(ctx, b).Close()
}
