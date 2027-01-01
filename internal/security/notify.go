package security

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// maxImmediatePerHour bounds the findings of one organization that are sent at once. An attack that opens hundreds must not turn the
// channel into noise at the moment it matters; the rest goes into the daily digest, and the last message says so.
const maxImmediatePerHour = 30

// notifiable is a finding that has just opened or reopened.
type notifiable struct {
	id          string
	reopenCount int
	kind        string
	severity    string
	title       string
	subject     Subject
	item        string
	source      string
	ruleID      string
	seenAt      time.Time
	reopened    bool
	urgent      bool
}

// immediate reports what is worth interrupting somebody for: something happened, and it is severe. A state, however severe, was
// already so before the scan found it and can wait for the digest; one that has just begun says so (Observation.Urgent).
func (n *notifiable) immediate() bool {
	return (n.kind == KindEvent || n.urgent) && severityRank(n.severity) <= severityRank(SeverityHigh)
}

// alertSeverity maps to the three severities of alerting, which routing rules and on-call providers know. The exact one is in the
// label security.severity.
func alertSeverity(s string) string {
	switch s {
	case SeverityCritical:
		return alert.SeverityCritical
	case SeverityHigh:
		return alert.SeverityWarning
	}
	return alert.SeverityInfo
}

// routing is where the findings of one organization go.
type routing struct {
	rules    *alert.Routing
	orgName  string
	fallback []alert.ChannelRef // of the security settings
	types    map[string]string
}

// loadRouting reads the organization's alert routing. It is read outside the transaction that writes findings: a rule changed at
// the same moment applies to the next finding.
func (s *Store) loadRouting(ctx context.Context, orgID string) (*routing, error) {
	if !validID(orgID) {
		return nil, ErrNotFound
	}
	r := &routing{types: map[string]string{}}
	var err error
	if r.rules, err = alert.NewPGStore(s.pool).LoadRouting(ctx, orgID); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&r.orgName); err != nil {
		return nil, mapErr(err)
	}
	rows, err := s.pool.Query(ctx, `SELECT c.id::text, c.type, c.id = ANY(coalesce(s.channel_ids, '{}')) FROM alert_channels c
		LEFT JOIN security_settings s ON s.org_id = c.org_id WHERE c.org_id = $1 AND c.enabled ORDER BY c.name, c.id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c := alert.ChannelRef{Enabled: true}
		var chosen bool
		if err := rows.Scan(&c.ID, &c.Type, &chosen); err != nil {
			return nil, err
		}
		r.types[c.ID] = c.Type
		if chosen {
			r.fallback = append(r.fallback, c)
		}
	}
	return r, rows.Err()
}

// channels applies the routing rules exactly as an alert rule does.
func (r *routing) channels(ruleType, severity string, labels map[string]string, at time.Time) []alert.ChannelRef {
	rule := &alert.Rule{}
	rule.Type, rule.Severity = ruleType, severity
	return alert.RouteChannels(r.rules, rule, labels, at, r.fallback)
}

func (n *notifiable) labels() map[string]string {
	l := map[string]string{"security.severity": n.severity, "security.kind": n.kind, "security.source": n.source, "security.rule": n.ruleID,
		"alert.severity": alertSeverity(n.severity), "alert.rule_name": n.title}
	if n.subject.Type == SubjectHost {
		l["host.id"] = n.subject.ID
		if n.subject.Name != "" {
			l["host.name"] = n.subject.Name
		}
	} else {
		l["security.subject"] = n.subject.Type + ":" + n.subject.ID
	}
	return l
}

// announce sends the severe events now and leaves the rest for the daily digest.
func (s *Store) announce(ctx context.Context, tx pgx.Tx, orgID string, opened []notifiable, route *routing, now time.Time) error {
	if len(opened) == 0 {
		return nil
	}
	sent := 0
	for i := range opened {
		if opened[i].immediate() {
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_finding_history WHERE org_id = $1 AND kind = 'notified' AND at > $2`,
				orgID, now.Add(-time.Hour)).Scan(&sent); err != nil {
				return err
			}
			break
		}
	}
	var (
		out     []alert.Notification
		b       = &pgx.Batch{}
		waiting []string
	)
	for i := range opened {
		n := &opened[i]
		if !n.immediate() || sent >= maxImmediatePerHour {
			waiting = append(waiting, n.id)
			continue
		}
		labels := n.labels()
		channels := route.channels(alert.TypeSecurityFinding, alertSeverity(n.severity), labels, now)
		if len(channels) == 0 {
			waiting = append(waiting, n.id) // nobody to tell yet; the digest will if a channel is chosen by then
			continue
		}
		sent++
		summary := n.title
		if n.item != "" && !strings.Contains(n.title, n.item) {
			summary += " (" + n.item + ")"
		}
		if n.reopened {
			summary += "\nThis finding was closed or accepted before and is open again."
		}
		if sent == maxImmediatePerHour {
			summary += fmt.Sprintf("\nMore than %d findings were sent in an hour. Further ones wait for the daily digest; see the findings page.", maxImmediatePerHour)
		}
		ev := notify.Event{Version: "1", Event: notify.EventFinding, Organization: notify.Org{ID: orgID, Name: route.orgName},
			Rule: notify.RuleInfo{ID: n.ruleID, Name: n.title, Type: alert.TypeSecurityFinding, Severity: alertSeverity(n.severity)},
			Incident: notify.IncidentInfo{ID: n.id, State: StatusOpen, URL: s.link("/security/findings/" + n.id), Summary: summary, Labels: labels,
				OpenedAt: n.seenAt.UTC().Format(time.RFC3339)}}
		for _, c := range channels {
			key := fmt.Sprintf("finding:%s:%d:%s", n.id, n.reopenCount, c.ID)
			out = append(out, newNotification(orgID, c, alert.KindFinding, key, ev))
		}
		history(b, orgID, n.id, historyNotified, Actor{}, "", map[string]any{"channels": len(channels)}, now)
	}
	if len(waiting) > 0 {
		b.Queue(`UPDATE security_findings SET digest_pending_since = $2 WHERE id = ANY($1::uuid[])`, waiting, now)
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return err
	}
	return alert.Enqueue(ctx, tx, out)
}

func newNotification(orgID string, c alert.ChannelRef, kind, key string, ev notify.Event) alert.Notification {
	ev.IdempotencyKey = key
	payload, _ := json.Marshal(ev)
	return alert.Notification{ID: uuid.NewString(), OrgID: orgID, ChannelID: c.ID, ChannelType: c.Type, Kind: kind, IdempotencyKey: key,
		Payload: payload, Status: alert.StatusPending}
}

func (s *Store) link(path string) string {
	if s.publicURL == "" {
		return ""
	}
	return strings.TrimRight(s.publicURL, "/") + path
}

// ---- daily digest ----

// digestCutoff is the latest digest time at or before now: what became pending before it is due.
func digestCutoff(now time.Time, hour int, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	l := now.In(loc)
	at := time.Date(l.Year(), l.Month(), l.Day(), hour, 0, 0, 0, loc)
	if at.After(now) {
		at = time.Date(l.Year(), l.Month(), l.Day()-1, hour, 0, 0, 0, loc)
	}
	return at
}

// digestTitles is how many findings a digest names.
const digestTitles = 10

// SendDigests sends the daily digest of every organization that has one due. A digest needs something new to say: open findings are
// never repeated day after day.
func (s *Store) SendDigests(ctx context.Context) error {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT f.org_id::text, min(f.digest_pending_since) FROM security_findings f
		JOIN organizations o ON o.id = f.org_id AND o.deleted_at IS NULL
		WHERE f.digest_pending_since IS NOT NULL GROUP BY f.org_id`)
	if err != nil {
		return err
	}
	type pending struct {
		org   string
		since time.Time
	}
	orgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pending, error) {
		var p pending
		return p, row.Scan(&p.org, &p.since)
	})
	if err != nil {
		return err
	}
	for _, p := range orgs {
		set, err := s.Settings(ctx, p.org)
		if err != nil {
			return err
		}
		cutoff := digestCutoff(now, set.DigestHour, set.DigestTimezone)
		if !set.DigestEnabled || !p.since.Before(cutoff) {
			continue
		}
		route, err := s.loadRouting(ctx, p.org)
		if err != nil {
			return err
		}
		if err := s.inTx(ctx, func(tx pgx.Tx) error { return s.digestTx(ctx, tx, p.org, set, route, cutoff, now) }); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) digestTx(ctx context.Context, tx pgx.Tx, orgID string, set *Settings, route *routing, cutoff, now time.Time) error {
	labels := map[string]string{"alert.severity": alert.SeverityInfo, "alert.rule_name": "Security digest"}
	var channels []alert.ChannelRef
	for _, c := range route.channels(alert.TypeSecurityDigest, alert.SeverityInfo, labels, now) {
		// A summary is not a reason to page anyone.
		if t := route.types[c.ID]; t != notify.TypePagerDuty && t != notify.TypeOpsgenie {
			channels = append(channels, c)
		}
	}
	if len(channels) == 0 {
		return nil // they stay pending until there is a channel
	}
	// Clearing the mark and queueing the message are one transaction, so of two processes only one finds something to send.
	rows, err := tx.Query(ctx, `WITH due AS (SELECT id FROM security_findings WHERE org_id = $1 AND digest_pending_since < $2
			ORDER BY fingerprint FOR UPDATE)
		UPDATE security_findings f SET digest_pending_since = NULL FROM due WHERE f.id = due.id
		RETURNING f.severity, f.status, f.title, f.subject_type, f.subject_id, f.subject_name`, orgID, cutoff)
	if err != nil {
		return err
	}
	type item struct{ severity, title, subject string }
	var items []item
	count := map[string]int{}
	for rows.Next() {
		var sev, status, title, st, sid, sname string
		if err := rows.Scan(&sev, &status, &title, &st, &sid, &sname); err != nil {
			rows.Close()
			return err
		}
		if status != StatusOpen && status != StatusAcknowledged {
			continue // closed or accepted in the meantime
		}
		count[sev]++
		items = append(items, item{sev, title, orDefault(sname, sid)})
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(items) == 0 {
		return err
	}
	var open, overdue int
	if err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE `+overdueExpr+`) FROM security_findings f
		LEFT JOIN security_settings s ON s.org_id = f.org_id WHERE f.org_id = $1 AND `+statusExpr+` IN ('open', 'acknowledged')`, orgID).
		Scan(&open, &overdue); err != nil {
		return err
	}
	parts := []string{}
	lines := []string{}
	for _, sev := range Severities {
		if count[sev] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count[sev], sev))
		}
		for _, it := range items {
			if it.severity == sev && len(lines) < digestTitles {
				lines = append(lines, "- "+sev+": "+oneLine(it.title, 160)+" ["+oneLine(it.subject, 80)+"]")
			}
		}
	}
	if more := len(items) - len(lines); more > 0 {
		lines = append(lines, fmt.Sprintf("- and %d more", more))
	}
	summary := "New since the last digest: " + strings.Join(parts, ", ") + ".\n" + strings.Join(lines, "\n") +
		fmt.Sprintf("\nOpen in total: %d, past their fix target: %d.", open, overdue)
	ev := notify.Event{Version: "1", Event: notify.EventSecurityDigest, Organization: notify.Org{ID: orgID, Name: route.orgName},
		Rule:     notify.RuleInfo{Name: "Security digest", Type: alert.TypeSecurityDigest, Severity: alert.SeverityInfo},
		Incident: notify.IncidentInfo{State: StatusOpen, URL: s.link("/security/findings"), Summary: summary, Labels: labels, OpenedAt: now.Format(time.RFC3339)}}
	var out []alert.Notification
	for _, c := range channels {
		out = append(out, newNotification(orgID, c, alert.KindSecurityDigest, fmt.Sprintf("security-digest:%s:%d:%s", orgID, cutoff.Unix(), c.ID), ev))
	}
	return alert.Enqueue(ctx, tx, out)
}
