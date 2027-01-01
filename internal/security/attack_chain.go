package security

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// From the code to the data (docs/contracts/security-operations.md §9, D-185). Somebody who takes over an account at GitHub puts code into a build, and hours later something
// writes to the database. The two findings have no address, user or program in common, so nothing would join them. Within a day of each other they are one attack, and a
// critical one: each alone may have a good reason, both together seldom do.

const chainWindow = 24 * time.Hour

// RaisedByChain: the attack goes from the code to the data.
const RaisedByChain = "code_and_data"

// The two ends of the chain.
const (
	chainCode = "code"
	chainData = "data"
)

// chainDataRules are the findings about somebody at the data itself.
var chainDataRules = []string{builtinPrefix + "database-write", builtinPrefix + "database-change", builtinPrefix + "database-client", builtinPrefix + "database-decoy"}

// chainCodeRules are states that a scan of GitHub finds and that say somebody did something; whatever else it finds counts only when it is an event. How a repository is set up
// was so for years.
var chainCodeRules = []string{"github.workflow-unreviewed"}

func chainEnd(source, ruleID, kind, severity string) string {
	switch {
	case source == SourceRules && slices.Contains(chainDataRules, ruleID):
		return chainData
	case source == ScannerName(scantarget.ScanGitHub) && (kind == KindEvent || slices.Contains(chainCodeRules, ruleID) && severityRank(severity) <= severityRank(SeverityHigh)):
		return chainCode
	}
	return ""
}

// chained reports whether any of the groups is at one of the ends.
func chained(groups []*group) bool {
	return slices.ContainsFunc(groups, func(g *group) bool {
		o := g.newest()
		return chainEnd(o.Source, o.RuleID, o.Kind, o.Severity) != ""
	})
}

const chainDataExpr = `(f.source = '` + SourceRules + `' AND f.rule_id = ANY($4))`

var chainCodeExpr = `(f.source = '` + ScannerName(scantarget.ScanGitHub) + `' AND (f.kind = 'event' OR f.rule_id = ANY($4) AND f.severity IN ('high', 'critical')))`

// joinChain puts a finding into one attack with those at the other end of the chain. It returns the attack, "" = there was nothing to join, and how severe it was.
func (s *Store) joinChain(ctx context.Context, tx pgx.Tx, orgID string, n *notifiable, now time.Time) (id, severity string, err error) {
	expr, rules := chainDataExpr, chainDataRules
	switch chainEnd(n.source, n.ruleID, n.kind, n.severity) {
	case chainData:
		expr, rules = chainCodeExpr, chainCodeRules
	case "":
		return "", "", nil
	}
	rows, err := tx.Query(ctx, `SELECT f.id::text, f.severity, coalesce((SELECT a.id::text FROM security_attack_findings m JOIN security_attacks a ON a.id = m.attack_id
			WHERE m.finding_id = f.id AND a.status <> 'resolved' ORDER BY m.joined_at DESC LIMIT 1), '')
		FROM security_findings f WHERE f.org_id = $1 AND f.status IN ('open', 'acknowledged') AND f.opened_at BETWEEN $2 AND $3 AND `+expr+` ORDER BY f.opened_at DESC, f.id LIMIT 20`,
		orgID, n.seenAt.Add(-chainWindow), later(n.seenAt, now).Add(time.Minute), rules)
	if err != nil {
		return "", "", err
	}
	type other struct{ id, severity, attack string }
	others, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (other, error) {
		var o other
		return o, row.Scan(&o.id, &o.severity, &o.attack)
	})
	if err != nil || len(others) == 0 {
		return "", "", err
	}
	// The one it is in already, else one of theirs, else a new one.
	err = tx.QueryRow(ctx, `SELECT a.id::text, a.severity FROM security_attack_findings m JOIN security_attacks a ON a.id = m.attack_id WHERE m.finding_id = $1 AND a.status <> 'resolved'
		ORDER BY m.joined_at DESC LIMIT 1`, n.id).Scan(&id, &severity)
	if err != nil && err != pgx.ErrNoRows {
		return "", "", err
	}
	for _, o := range others {
		if id == "" && o.attack != "" {
			if err := tx.QueryRow(ctx, `SELECT id::text, severity FROM security_attacks WHERE id = $1`, o.attack).Scan(&id, &severity); err != nil {
				return "", "", err
			}
		}
	}
	if id == "" {
		severity = SeverityInfo
		for _, o := range others {
			if severityRank(o.severity) < severityRank(severity) {
				severity = o.severity
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_attacks (org_id, severity, base_severity, first_seen_at, last_seen_at, created_at, updated_at) VALUES ($1, $2, $2, $3, $3, $4, $4) RETURNING id::text`,
			orgID, severity, n.seenAt, now).Scan(&id); err != nil {
			return "", "", err
		}
	}
	ids := []string{n.id}
	for _, o := range others {
		if o.attack == "" || o.attack == id { // one that is in another attack stays there
			ids = append(ids, o.id)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO security_attack_findings (attack_id, finding_id, joined_at) SELECT $1, f, $3 FROM unnest($2::uuid[]) f ON CONFLICT DO NOTHING`, id, ids, now)
	return id, severity, err
}

// isChain reports that the ends are both there.
func isChain(ends []string) bool {
	return strings.Contains(strings.Join(ends, " "), chainCode) && strings.Contains(strings.Join(ends, " "), chainData)
}
