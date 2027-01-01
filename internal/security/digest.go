package security

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// The daily digest (docs/contracts/security.md §6, security-operations.md §10): what is new, what was fixed and what people did.

const (
	// digestTitles is how many new findings a digest names, digestFixed how many that were closed, and digestPeople how many people.
	digestTitles = 10
	digestFixed  = 5
	digestPeople = 5
)

// SendDigests sends the daily digest of every organization that has one due. Without digest_daily it needs something new to say; open findings are never repeated day after day.
func (s *Store) SendDigests(ctx context.Context) error {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT o.id::text, p.since, x.digest_sent_for, coalesce(x.digest_daily, false) FROM organizations o
		LEFT JOIN security_settings x ON x.org_id = o.id
		LEFT JOIN (SELECT org_id, min(digest_pending_since) AS since FROM security_findings WHERE digest_pending_since IS NOT NULL GROUP BY org_id) p ON p.org_id = o.id
		WHERE o.deleted_at IS NULL AND (p.since IS NOT NULL OR x.digest_daily)`)
	if err != nil {
		return err
	}
	type due struct {
		org           string
		pending, sent *time.Time
		daily         bool
	}
	orgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.org, &d.pending, &d.sent, &d.daily)
	})
	if err != nil {
		return err
	}
	for _, d := range orgs {
		set, err := s.Settings(ctx, d.org)
		if err != nil {
			return err
		}
		cutoff := digestCutoff(now, set.DigestHour, set.DigestTimezone)
		if !set.DigestEnabled || !(d.pending != nil && d.pending.Before(cutoff) || d.daily && (d.sent == nil || d.sent.Before(cutoff))) {
			continue
		}
		route, err := s.loadRouting(ctx, d.org)
		if err != nil {
			return err
		}
		note := map[notify.Lang]string{}
		for _, l := range []notify.Lang{notify.LangEN, notify.LangTR} {
			if note[l], err = s.LearningNote(ctx, d.org, set.DigestTimezone, l); err != nil {
				return err
			}
		}
		if err := s.inTx(ctx, func(tx pgx.Tx) error { return s.digestTx(ctx, tx, d.org, set, route, note, cutoff, now) }); err != nil {
			return err
		}
	}
	return nil
}

// digestItem is a finding in a digest.
type digestItem struct{ severity, ruleID, title, subject string }

// digestNews is what there is to say, before it has a language.
type digestNews struct {
	fresh, fixed  []digestItem
	people        []digestPerson
	more          int // people
	open, overdue int
}

type digestPerson struct {
	who  string
	did  map[string]int // a kind of digestDeeds
	last time.Time
}

// digestDeeds are the events of the audit log that a digest counts, by what they come to.
var digestDeeds = map[string][]string{
	"acknowledged": {"security.finding.acknowledge"},
	"closed":       {"security.finding.resolve"},
	"accepted":     {"security.exception.create", "security.exception.pattern.create", "security.expected.add", "security.port.expect", "security.outbound.allow"},
	"blocked":      {"security.block.create"},
	"settings":     {"security.rule.create", "security.rule.update", "security.rule.delete", "security.rule.enable", "security.rule.disable", "security.settings.update"},
}

var digestDeedOrder = []string{"acknowledged", "closed", "accepted", "blocked", "settings"}

func deedText(l notify.Lang, kind string, n int) string {
	switch kind {
	case "acknowledged":
		return l.F("%d acknowledged", n)
	case "closed":
		return l.F("%d closed", n)
	case "accepted":
		return l.F("%d accepted or expected", n)
	case "blocked":
		return l.F("%d addresses blocked", n)
	}
	return l.F("%d changes of rules and settings", n)
}

func (s *Store) digestTx(ctx context.Context, tx pgx.Tx, orgID string, set *Settings, route *routing, note map[notify.Lang]string, cutoff, now time.Time) error {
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
	// Taking the day, clearing the marks and queueing the message are one transaction, so of two processes only one finds something to send.
	var before *time.Time
	if _, err := tx.Exec(ctx, `INSERT INTO security_settings (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT digest_sent_for FROM security_settings WHERE org_id = $1 FOR UPDATE`, orgID).Scan(&before); err != nil {
		return err
	}
	since := cutoff.Add(-24 * time.Hour)
	if before != nil {
		// After a pause it says what happened in it, as far as anybody still wants to know.
		since = later(*before, cutoff.Add(-7*24*time.Hour))
	}
	var d digestNews
	rows, err := tx.Query(ctx, `WITH due AS (SELECT id FROM security_findings WHERE org_id = $1 AND digest_pending_since < $2
			ORDER BY fingerprint FOR UPDATE)
		UPDATE security_findings f SET digest_pending_since = NULL FROM due WHERE f.id = due.id
		RETURNING f.severity, f.rule_id, f.status, f.title, f.subject_id, f.subject_name`, orgID, cutoff)
	if err != nil {
		return err
	}
	for rows.Next() {
		var sev, rule, status, title, sid, sname string
		if err := rows.Scan(&sev, &rule, &status, &title, &sid, &sname); err != nil {
			rows.Close()
			return err
		}
		if status != StatusOpen && status != StatusAcknowledged {
			continue // closed or accepted in the meantime
		}
		d.fresh = append(d.fresh, digestItem{sev, rule, title, orDefault(sname, sid)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	daily := set.DigestDaily && (before == nil || before.Before(cutoff))
	if len(d.fresh) == 0 && !daily {
		return nil
	}
	if err := s.digestRest(ctx, tx, orgID, since, cutoff, &d); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE security_settings SET digest_sent_for = $2 WHERE org_id = $1`, orgID, cutoff); err != nil {
		return err
	}
	var out []alert.Notification
	for _, c := range channels {
		l := route.lang(c.ID)
		summary := d.text(l)
		if n := note[l]; n != "" {
			summary += "\n" + n
		}
		ev := notify.Event{Version: "1", Event: notify.EventSecurityDigest, Language: string(l), Organization: notify.Org{ID: orgID, Name: route.orgName},
			Rule:     notify.RuleInfo{Name: l.T("Security digest"), Type: alert.TypeSecurityDigest, Severity: alert.SeverityInfo},
			Incident: notify.IncidentInfo{State: StatusOpen, URL: s.link("/security/findings"), Summary: summary, Labels: labels, OpenedAt: now.Format(time.RFC3339)}}
		out = append(out, newNotification(orgID, c, alert.KindSecurityDigest, fmt.Sprintf("security-digest:%s:%d:%s", orgID, cutoff.Unix(), c.ID), ev))
	}
	return alert.Enqueue(ctx, tx, out)
}

// digestRest reads what was fixed and what people did in the time of the digest, and what is open.
func (s *Store) digestRest(ctx context.Context, tx pgx.Tx, orgID string, since, until time.Time, d *digestNews) error {
	rows, err := tx.Query(ctx, `SELECT f.severity, f.rule_id, f.title, coalesce(nullif(f.subject_name, ''), f.subject_id) FROM security_findings f
		WHERE f.org_id = $1 AND f.status = 'resolved' AND f.resolved_at >= $2 AND f.resolved_at < $3 ORDER BY `+severityExpr+` DESC, f.resolved_at DESC, f.id LIMIT 1000`, orgID, since, until)
	if err != nil {
		return err
	}
	if d.fixed, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (digestItem, error) {
		var x digestItem
		return x, row.Scan(&x.severity, &x.ruleID, &x.title, &x.subject)
	}); err != nil {
		return err
	}
	var actions []string
	kinds := map[string]string{}
	for kind, list := range digestDeeds {
		for _, a := range list {
			actions, kinds[a] = append(actions, a), kind
		}
	}
	if rows, err = tx.Query(ctx, `SELECT CASE WHEN a.actor_api_key_name <> '' THEN 'API key ' || a.actor_api_key_name ELSE a.actor_email END, a.action, count(*), max(a.created_at) FROM audit_log a
		WHERE a.org_id = $1 AND a.created_at >= $2 AND a.created_at < $3 AND a.action = ANY($4) AND (a.actor_email <> '' OR a.actor_api_key_name <> '') GROUP BY 1, 2`, orgID, since, until, actions); err != nil {
		return err
	}
	byName := map[string]*digestPerson{}
	for rows.Next() {
		var (
			who, action string
			n           int
			last        time.Time
		)
		if err := rows.Scan(&who, &action, &n, &last); err != nil {
			rows.Close()
			return err
		}
		if byName[who] == nil {
			byName[who] = &digestPerson{who: who, did: map[string]int{}}
		}
		byName[who].did[kinds[action]] += n
		byName[who].last = later(byName[who].last, last)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, who := range sortedKeys(byName) {
		d.people = append(d.people, *byName[who])
	}
	slices.SortStableFunc(d.people, func(a, b digestPerson) int { return b.last.Compare(a.last) })
	if d.more = len(d.people) - digestPeople; d.more > 0 {
		d.people = d.people[:digestPeople]
	}
	err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE `+overdueExpr+`) FROM security_findings f
		LEFT JOIN security_settings s ON s.org_id = f.org_id WHERE f.org_id = $1 AND `+statusExpr+` IN ('open', 'acknowledged')`, orgID).Scan(&d.open, &d.overdue)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

func (d *digestNews) text(l notify.Lang) string {
	lines := []string{l.T("Nothing new since the last digest.")}
	list := func(items []digestItem, most int) {
		n := 0
		for _, sev := range Severities {
			for _, it := range items {
				if it.severity == sev && n < most {
					n++
					lines = append(lines, "- "+l.Severity(sev)+": "+oneLine(findingTitle(l, it.ruleID, it.title), 160)+" ["+oneLine(it.subject, 80)+"]")
				}
			}
		}
		if more := len(items) - n; more > 0 {
			lines = append(lines, "- "+l.F("and %d more", more))
		}
	}
	if len(d.fresh) > 0 {
		var parts []string
		for _, sev := range Severities {
			n := 0
			for _, it := range d.fresh {
				if it.severity == sev {
					n++
				}
			}
			if n > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", n, l.Severity(sev)))
			}
		}
		lines[0] = l.F("New since the last digest: %s.", strings.Join(parts, ", "))
		list(d.fresh, digestTitles)
	}
	if len(d.fixed) > 0 {
		lines = append(lines, l.F("Closed: %d.", len(d.fixed)))
		list(d.fixed, digestFixed)
	}
	if len(d.people) > 0 {
		lines = append(lines, l.T("What people did:"))
		for _, p := range d.people {
			var did []string
			for _, kind := range digestDeedOrder {
				if n := p.did[kind]; n > 0 {
					did = append(did, deedText(l, kind, n))
				}
			}
			lines = append(lines, "- "+oneLine(p.who, 100)+": "+strings.Join(did, ", "))
		}
		if d.more > 0 {
			lines = append(lines, "- "+l.F("and %d more", d.more))
		}
	}
	return strings.Join(append(lines, l.F("Open in total: %d, past their fix target: %d.", d.open, d.overdue)), "\n")
}
