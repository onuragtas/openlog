// Package sysnotice tells people about problems of openlog itself (D-168): a disk that fills, writes that fail, a backup that is too
// old. The message goes out through the alert outbox and the notification channels of one organization, once when the problem begins or
// gets worse, and once when it is over.
//
// Who gets it. The problem belongs to the installation, so it goes to one organization, not to all of them: the one chosen in the console;
// else, where anybody can sign up (or in SaaS mode), one that has an operator (OPENLOG_SUPERADMIN_EMAILS) as owner or admin, and nobody
// if there is none, because a customer has no business with the operator's disks; else the oldest organization, which is the one the
// installer created. Inside it: the chosen channels, else the routing rules (rule type "system"), else every enabled channel.
package sysnotice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/serversettings"
)

// Notice is the state of one problem. Level 0 means it is over.
type Notice struct {
	Level int
	// Critical notices may page somebody (PagerDuty, Opsgenie) when no channel was chosen; the others do not.
	Critical bool
	Title    string
	Summary  string
	Labels   map[string]string
	// Path is the page of the console that shows it.
	Path string
}

// Notifier reports problems.
type Notifier struct {
	Pool     *pgxpool.Pool
	Settings func(ctx context.Context) (serversettings.Stored, error)
	// PublicURL is the console's address (OPENLOG_PUBLIC_URL), "" = no links.
	PublicURL string
	// MultiTenant: organizations belong to different people (OPENLOG_SIGNUP_ENABLED or OPENLOG_SAAS_MODE).
	MultiTenant bool
	// Superadmins are OPENLOG_SUPERADMIN_EMAILS, in lower case.
	Superadmins []string
	Log         *slog.Logger
	Now         func() time.Time
}

func (n *Notifier) now() time.Time {
	if n.Now != nil {
		return n.Now().UTC()
	}
	return time.Now().UTC()
}

// Recipient is where a message goes.
type Recipient struct {
	OrgID   string
	OrgName string
	// Chosen: the channels were chosen in the console.
	Chosen   bool
	Channels []alert.ChannelRef
}

// Organization resolves the organization that is told. ok is false when there is none.
func (n *Notifier) Organization(ctx context.Context, s serversettings.Stored) (id, name string, ok bool, err error) {
	one := func(sql string, args ...any) (bool, error) {
		err := n.Pool.QueryRow(ctx, sql, args...).Scan(&id, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return err == nil, err
	}
	if s.NoticeOrgID != "" {
		if ok, err = one("SELECT id::text, name FROM organizations WHERE id = $1::uuid AND deleted_at IS NULL", s.NoticeOrgID); ok || err != nil {
			return id, name, ok, err
		}
	}
	if n.MultiTenant {
		ok, err = one(`SELECT o.id::text, o.name FROM organizations o JOIN memberships m ON m.org_id = o.id JOIN users u ON u.id = m.user_id
			WHERE o.deleted_at IS NULL AND m.role IN ('owner', 'admin') AND lower(u.email) = ANY($1) AND u.email_verified_at IS NOT NULL
			ORDER BY o.created_at, o.id LIMIT 1`, n.Superadmins)
		return id, name, ok, err
	}
	ok, err = one("SELECT id::text, name FROM organizations WHERE deleted_at IS NULL ORDER BY created_at, id LIMIT 1")
	return id, name, ok, err
}

func (n *Notifier) recipient(ctx context.Context, x Notice, labels map[string]string) (*Recipient, error) {
	s, err := n.Settings(ctx)
	if err != nil {
		return nil, err
	}
	id, name, ok, err := n.Organization(ctx, s)
	if err != nil || !ok {
		return nil, err
	}
	rt, err := alert.NewPGStore(n.Pool).LoadRouting(ctx, id)
	if err != nil {
		return nil, err
	}
	r := &Recipient{OrgID: id, OrgName: name}
	rows, err := n.Pool.Query(ctx, "SELECT id::text, type FROM alert_channels WHERE org_id = $1::uuid AND enabled ORDER BY name, id", id)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (alert.ChannelRef, error) {
		c := alert.ChannelRef{Enabled: true}
		return c, row.Scan(&c.ID, &c.Type)
	})
	if err != nil {
		return nil, err
	}
	if s.NoticeOrgID == id && len(s.NoticeChannelIDs) > 0 {
		chosen := map[string]bool{}
		for _, c := range s.NoticeChannelIDs {
			chosen[c] = true
		}
		for _, c := range all {
			if chosen[c.ID] {
				r.Channels = append(r.Channels, c)
			}
		}
		// Every chosen channel may have been deleted or switched off since: the organization's others are better than silence.
		if r.Chosen = len(r.Channels) > 0; r.Chosen {
			return r, nil
		}
	}
	var fallback []alert.ChannelRef
	for _, c := range all {
		if x.Critical || (c.Type != notify.TypePagerDuty && c.Type != notify.TypeOpsgenie) {
			fallback = append(fallback, c)
		}
	}
	rule := &alert.Rule{}
	rule.Type, rule.Severity = alert.TypeSystem, severity(x)
	r.Channels = alert.RouteChannels(rt, rule, labels, n.now(), fallback)
	return r, nil
}

func severity(x Notice) string {
	if x.Critical {
		return alert.SeverityCritical
	}
	return alert.SeverityWarning
}

// Set reports the state of problem key. It can be called on every check: a message goes out only when the level rises above the one that
// was reported, and when it returns to 0. A problem nobody could be told about stays unreported, so a channel that is created later
// still hears of it.
func (n *Notifier) Set(ctx context.Context, key string, x Notice) error {
	// Most checks find nothing and nothing was reported: that must not cost a transaction.
	if x.Level <= 0 {
		var open bool
		if err := n.Pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM system_notices WHERE key = $1)", key).Scan(&open); err != nil || !open {
			return err
		}
	}
	labels := map[string]string{"alert.severity": severity(x), "alert.rule_name": x.Title}
	for k, v := range x.Labels {
		labels[k] = v
	}
	to, err := n.recipient(ctx, x, labels)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, n.Pool, func(tx pgx.Tx) error {
		// Two api pods can both believe to be the leader for a moment.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('system_notices:' || $1))", key); err != nil {
			return err
		}
		var (
			episode  string
			level    int
			openedAt time.Time
		)
		err := tx.QueryRow(ctx, "SELECT episode::text, level, opened_at FROM system_notices WHERE key = $1", key).Scan(&episode, &level, &openedAt)
		open := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		now := n.now()
		switch {
		case x.Level <= 0 && !open, x.Level > 0 && open && x.Level == level:
			return nil
		case x.Level > 0 && open && x.Level < level:
			// Better, but not over: no message, and getting worse again is worth one.
			_, err := tx.Exec(ctx, "UPDATE system_notices SET level = $2 WHERE key = $1", key, x.Level)
			return err
		case x.Level <= 0:
			if _, err := tx.Exec(ctx, "DELETE FROM system_notices WHERE key = $1", key); err != nil {
				return err
			}
			n.logf("problem is over", key, x, to)
			return n.enqueue(ctx, tx, to, notify.EventSystemResolved, fmt.Sprintf("system:%s:resolved", episode), episode, openedAt, now, x, labels)
		}
		if to == nil || len(to.Channels) == 0 {
			n.Log.Debug("nobody to tell about a problem of openlog: no notification channel", "key", key, "title", x.Title)
			return nil
		}
		if !open {
			episode, openedAt = uuid.NewString(), now
		}
		if _, err := tx.Exec(ctx, `INSERT INTO system_notices (key, episode, level, opened_at) VALUES ($1, $2::uuid, $3, $4)
			ON CONFLICT (key) DO UPDATE SET level = EXCLUDED.level`, key, episode, x.Level, openedAt); err != nil {
			return err
		}
		n.logf("problem reported", key, x, to)
		return n.enqueue(ctx, tx, to, notify.EventSystem, fmt.Sprintf("system:%s:%d:%d", episode, x.Level, now.UnixNano()), episode, openedAt, now, x, labels)
	})
}

func (n *Notifier) logf(msg, key string, x Notice, to *Recipient) {
	channels := 0
	if to != nil {
		channels = len(to.Channels)
	}
	n.Log.Info(msg, "key", key, "title", x.Title, "level", x.Level, "channels", channels)
}

func (n *Notifier) enqueue(ctx context.Context, tx pgx.Tx, to *Recipient, event, key, episode string, openedAt, now time.Time, x Notice,
	labels map[string]string) error {
	if to == nil {
		return nil
	}
	ev := notify.Event{Version: "1", Event: event, Organization: notify.Org{ID: to.OrgID, Name: to.OrgName},
		Rule: notify.RuleInfo{Name: x.Title, Type: alert.TypeSystem, Severity: severity(x)},
		Incident: notify.IncidentInfo{ID: episode, State: "open", Summary: x.Summary, Labels: labels,
			OpenedAt: openedAt.UTC().Format(time.RFC3339)}}
	if n.PublicURL != "" && x.Path != "" {
		ev.Incident.URL = strings.TrimRight(n.PublicURL, "/") + x.Path
	}
	if event == notify.EventSystemResolved {
		at := now.Format(time.RFC3339)
		ev.Incident.State, ev.Incident.ResolvedAt = "resolved", &at
	}
	out := make([]alert.Notification, 0, len(to.Channels))
	for _, c := range to.Channels {
		ev.IdempotencyKey = key + ":" + c.ID
		payload, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		out = append(out, alert.Notification{ID: uuid.NewString(), OrgID: to.OrgID, ChannelID: c.ID, ChannelType: c.Type, Kind: alert.KindSystem,
			IdempotencyKey: ev.IdempotencyKey, Payload: payload, Status: alert.StatusPending})
	}
	return alert.Enqueue(ctx, tx, out)
}

// Channel is a notification channel that can be chosen.
type Channel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// Channels lists the notification channels of an organization.
func (n *Notifier) Channels(ctx context.Context, orgID string) ([]Channel, error) {
	rows, err := n.Pool.Query(ctx, "SELECT id::text, name, type, enabled FROM alert_channels WHERE org_id = $1::uuid ORDER BY name, id", orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Channel, error) {
		var c Channel
		return c, row.Scan(&c.ID, &c.Name, &c.Type, &c.Enabled)
	})
}
