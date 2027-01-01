package security

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/mail/templates"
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
	links       []string
	// raisedAttack is the severity of the attack it joined, when that is severe because of it (attacks.go).
	raisedAttack string
}

// immediate reports what is worth interrupting somebody for: something happened, and it is severe. A state, however severe, was
// already so before the scan found it and can wait for the digest; one that has just begun says so (Observation.Urgent). A milder event
// counts when it made an attack severe. from is the mildest severity that is severe enough (Settings.NotifySeverity).
func (n *notifiable) immediate(from string) bool {
	least := severityRank(from)
	return n.raisedAttack != "" && severityRank(n.raisedAttack) <= least || (n.kind == KindEvent || n.urgent) && severityRank(n.severity) <= least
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
	// language is that of the organization's messages, languages those of the channels that have their own.
	language  string
	languages map[string]string
}

// lang is the language of a message to a channel. Programs read webhooks and on-call services, and go by the English words, unless the channel itself says otherwise.
func (r *routing) lang(channelID string) notify.Lang {
	if l := r.languages[channelID]; l != "" {
		return notify.Lang(l)
	}
	switch r.types[channelID] {
	case notify.TypeWebhook, notify.TypePagerDuty, notify.TypeOpsgenie:
		return notify.LangEN
	}
	return notify.Lang(r.language)
}

// loadRouting reads the organization's alert routing. It is read outside the transaction that writes findings: a rule changed at
// the same moment applies to the next finding.
func (s *Store) loadRouting(ctx context.Context, orgID string) (*routing, error) {
	if !validID(orgID) {
		return nil, ErrNotFound
	}
	r := &routing{types: map[string]string{}, languages: map[string]string{}}
	var err error
	if r.rules, err = alert.NewPGStore(s.pool).LoadRouting(ctx, orgID); err != nil {
		return nil, err
	}
	var own, locale string
	if err := s.pool.QueryRow(ctx, `SELECT o.name, coalesce(s.language, ''), coalesce(o.locale, '') FROM organizations o LEFT JOIN security_settings s ON s.org_id = o.id WHERE o.id = $1`, orgID).
		Scan(&r.orgName, &own, &locale); err != nil {
		return nil, mapErr(err)
	}
	r.language = templates.Resolve(own, locale)
	rows, err := s.pool.Query(ctx, `SELECT c.id::text, c.type, c.id = ANY(coalesce(s.channel_ids, '{}')), c.enabled, coalesce(c.config->>'language', '') FROM alert_channels c
		LEFT JOIN security_settings s ON s.org_id = c.org_id WHERE c.org_id = $1 ORDER BY c.name, c.id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c := alert.ChannelRef{Enabled: true}
		var (
			chosen, on bool
			language   string
		)
		if err := rows.Scan(&c.ID, &c.Type, &chosen, &on, &language); err != nil {
			return nil, err
		}
		r.types[c.ID], r.languages[c.ID] = c.Type, language
		if chosen && on {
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

func (f *Finding) labels() map[string]string {
	l := map[string]string{"security.severity": f.Severity, "security.kind": f.Kind, "security.source": f.Source, "security.rule": f.RuleID,
		"alert.severity": alertSeverity(f.Severity), "alert.rule_name": f.Title}
	if f.Subject.Type == SubjectHost {
		l["host.id"] = f.Subject.ID
		if f.Subject.Name != "" {
			l["host.name"] = f.Subject.Name
		}
	} else {
		l["security.subject"] = f.Subject.Type + ":" + f.Subject.ID
	}
	return l
}

// noticeHold is how long a severe finding waits for others of the same host, so that they come as one message. A critical one does not
// wait, and takes along what does.
const noticeHold = time.Minute

// announce queues the severe events for the notifier (notices.go) and leaves the rest for the daily digest.
func (s *Store) announce(ctx context.Context, tx pgx.Tx, orgID string, opened []notifiable, now time.Time) error {
	if len(opened) == 0 {
		return nil
	}
	var (
		b       = &pgx.Batch{}
		waiting []string
		from    string
	)
	if err := tx.QueryRow(ctx, `SELECT coalesce((SELECT notify_severity FROM security_settings WHERE org_id = $1), 'high')`, orgID).Scan(&from); err != nil {
		return err
	}
	for i := range opened {
		n := &opened[i]
		if !n.immediate(from) {
			waiting = append(waiting, n.id)
			continue
		}
		at := now.Add(noticeHold)
		if n.severity == SeverityCritical {
			at = now
		}
		b.Queue(`INSERT INTO security_notices (finding_id, reopen_count, org_id, bundle, reopened, queued_at, send_at) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
			n.id, n.reopenCount, orgID, n.subject.Type+":"+n.subject.ID, n.reopened, now, at)
	}
	if len(waiting) > 0 {
		b.Queue(`UPDATE security_findings SET digest_pending_since = $2 WHERE id = ANY($1::uuid[])`, waiting, now)
	}
	return tx.SendBatch(ctx, b).Close()
}

func newNotification(orgID string, c alert.ChannelRef, kind, key string, ev notify.Event) alert.Notification {
	ev.IdempotencyKey = key
	payload, _ := json.Marshal(ev)
	return alert.Notification{ID: uuid.NewString(), OrgID: orgID, ChannelID: c.ID, ChannelType: c.Type, Kind: kind, IdempotencyKey: key,
		Payload: payload, Status: alert.StatusPending}
}

// rebuild puts a changed event into a notification.
func rebuild(n alert.Notification, ev notify.Event) alert.Notification {
	ev.IdempotencyKey = n.IdempotencyKey
	n.Payload, _ = json.Marshal(ev)
	return n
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
