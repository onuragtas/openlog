package alert

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

// Incidents of the automatic detection (docs/contracts/alerting.md §8, internal/anomaly). They have no rule; everything else is that of any
// incident: routing, mutes, channels, the outbox and the timeline.

// TypeSuddenChange is the rule type of such an incident, which a routing rule can match on.
const TypeSuddenChange = "sudden_change"

// Resolve reasons of such an incident, besides those of a rule.
const (
	ReasonExpected = "expected"
	ReasonNewLevel = "new_level"
)

// EventChanged is a timeline entry: another change belongs to the incident, or it became critical.
const EventChanged = "changed"

// changeRuleName is the English name an older console shows.
const changeRuleName = "Sudden change"

func changeRule(inc *Incident, orgName string) *Rule {
	r := &Rule{OrgID: inc.OrgID, OrgName: orgName}
	r.Name, r.Type, r.Severity = inc.RuleName, inc.RuleType, inc.Severity
	return r
}

// ChangeChannels returns where a change goes: the channels of the routing rule that matches, else every enabled channel. Without a rule only
// a critical one pages somebody.
func ChangeChannels(rt *Routing, severity string, labels map[string]string, at time.Time) []ChannelRef {
	if rt == nil {
		return nil
	}
	var all []ChannelRef
	for _, c := range rt.Channels {
		if c.Enabled && (severity == SeverityCritical || c.Type != notify.TypePagerDuty && c.Type != notify.TypeOpsgenie) {
			all = append(all, c)
		}
	}
	r := &Rule{}
	r.Type, r.Severity = TypeSuddenChange, severity
	return RouteChannels(rt, r, labels, at, all)
}

// OpenChange opens the incident of a change and queues its messages. inc needs ID, OrgID, Severity, SeriesKey, Labels, Change and OpenedAt.
func OpenChange(b *pgx.Batch, inc *Incident, orgName string, channels []ChannelRef, publicURL string) {
	inc.RuleName, inc.RuleType, inc.State = changeRuleName, TypeSuddenChange, IncidentOpen
	title, text := notify.ChangeText(notify.LangEN, inc.Change)
	inc.Summary = title + ". " + text
	v := inc.Change.Value
	inc.Value, inc.LastValue = &v, &v
	if inc.Labels == nil {
		inc.Labels = map[string]string{}
	}
	inc.Labels["alert.severity"], inc.Labels["alert.rule_name"] = inc.Severity, inc.RuleName
	inc.ChannelIDs = []string{}
	for _, c := range channels {
		inc.ChannelIDs = append(inc.ChannelIDs, c.ID)
	}
	stored := *inc.Change
	stored.Explain = false // the first message says what this is, and the later ones of the same incident do not repeat it
	b.Queue(`INSERT INTO alert_incidents (id, org_id, rule_name, rule_type, severity, series_key, labels, summary, state, value, last_value, channel_ids, opened_at, change)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'open', $9, $10, $11, $12, $13)`, inc.ID, inc.OrgID, inc.RuleName, inc.RuleType, inc.Severity, inc.SeriesKey,
		inc.Labels, truncate(inc.Summary, 4000), inc.Value, inc.LastValue, inc.ChannelIDs, inc.OpenedAt, &stored)
	queueEvents(b, []IncidentEvent{{IncidentID: inc.ID, OrgID: inc.OrgID, At: inc.OpenedAt, Kind: EventOpened, Message: title, Details: map[string]any{"value": v}}})
	rule := changeRule(inc, orgName)
	for _, c := range channels {
		queueNotifications(b, []Notification{newNotification(rule, inc, c, KindOpened, "", publicURL, uuid.NewString)})
	}
}

// LoadChange locks the incident of a change; ErrNotFound when it is not one of the organization's.
func LoadChange(ctx context.Context, tx pgx.Tx, orgID, id string) (*Incident, string, error) {
	inc, err := scanIncident(tx.QueryRow(ctx, `SELECT `+incidentColumns+incidentFrom+` WHERE i.org_id = $1 AND i.id = $2 FOR UPDATE OF i`, orgID, id))
	if err != nil {
		return nil, "", err
	}
	var name string
	err = tx.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&name)
	return inc, name, err
}

// UpdateChange writes what the incident consists of now. worse: it became critical, which the channels hear once.
func UpdateChange(b *pgx.Batch, inc *Incident, orgName string, added []notify.ChangeItem, worse bool, at time.Time, publicURL string) {
	for _, a := range added {
		title, _ := notify.ChangeText(notify.LangEN, &notify.Change{ChangeItem: a})
		queueEvents(b, []IncidentEvent{{IncidentID: inc.ID, OrgID: inc.OrgID, At: at, Kind: EventChanged, Message: title, Details: map[string]any{"change": a}}})
	}
	if worse {
		inc.Severity, inc.Labels["alert.severity"] = SeverityCritical, SeverityCritical
		queueEvents(b, []IncidentEvent{{IncidentID: inc.ID, OrgID: inc.OrgID, At: at, Kind: EventChanged, Message: "critical now", Details: map[string]any{"severity": SeverityCritical}}})
	}
	v := inc.Change.Value
	inc.LastValue = &v
	b.Queue(`UPDATE alert_incidents SET change = $2, last_value = $3, severity = $4, labels = $5, updated_at = now() WHERE id = $1`, inc.ID, inc.Change, inc.LastValue, inc.Severity, inc.Labels)
	if !worse || inc.State != IncidentOpen {
		return
	}
	rule := changeRule(inc, orgName)
	for _, id := range inc.ChannelIDs {
		queueNotifications(b, []Notification{newNotification(rule, inc, ChannelRef{ID: id}, KindRenotify, SeverityCritical, publicURL, uuid.NewString)})
	}
}

// ResolveChange closes the incident and tells the channels that heard of it. actor is who said that it is normal, if somebody did.
func ResolveChange(b *pgx.Batch, inc *Incident, orgName, reason string, last *float64, at time.Time, actor Actor, publicURL string) {
	if inc.State == IncidentResolved {
		return
	}
	inc.State, inc.ResolvedAt, inc.ResolveReason, inc.ResolvedByEmail = IncidentResolved, &at, reason, actor.Email
	if last != nil {
		inc.LastValue = last
	}
	b.Queue(`UPDATE alert_incidents SET state = 'resolved', resolved_at = $2, resolved_by = $3, resolve_reason = $4, last_value = COALESCE($5, last_value), updated_at = now() WHERE id = $1`,
		inc.ID, at, nullID(actor.UserID), reason, last)
	msg := reason
	if actor.Email != "" {
		msg += " by " + actor.Email
	}
	queueEvents(b, []IncidentEvent{{IncidentID: inc.ID, OrgID: inc.OrgID, At: at, Kind: EventResolved, ActorUserID: actor.UserID, ActorEmail: actor.Email, Message: msg,
		Details: map[string]any{"reason": reason, "value": last}}})
	queueNotifications(b, resolveNotifications(changeRule(inc, orgName), inc, publicURL, uuid.NewString))
}

// ChangeLanguage is the language of the organization's messages, as for security messages.
func (s *PGStore) ChangeLanguage(ctx context.Context, orgID string) (string, error) {
	var l string
	err := s.pool.QueryRow(ctx, `SELECT coalesce(nullif(s.language, ''), o.locale, '') FROM organizations o LEFT JOIN security_settings s ON s.org_id = o.id WHERE o.id::text = $1`, orgID).Scan(&l)
	return l, err
}

// changeLanguage chooses the language of a message about a change whose channel has none of its own. Programs read webhooks and on-call
// services and go by the English words.
func (d *Dispatcher) changeLanguage(ctx context.Context, del *Delivery) string {
	switch del.Channel.Type {
	case notify.TypeWebhook, notify.TypePagerDuty, notify.TypeOpsgenie:
		return ""
	}
	s, ok := d.store.(interface {
		ChangeLanguage(ctx context.Context, orgID string) (string, error)
	})
	if !ok {
		return ""
	}
	l, err := s.ChangeLanguage(ctx, del.OrgID)
	if err != nil {
		d.o.Log.Debug("cannot read the language of an organization", "org_id", del.OrgID, "err", err)
	}
	return l
}

// ChangeRouting is LoadRouting with every channel, also when there are no routing rules.
func (s *PGStore) ChangeRouting(ctx context.Context, orgID string) (*Routing, error) {
	rt, err := s.LoadRouting(ctx, orgID)
	if err != nil || len(rt.Rules) > 0 {
		return rt, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id::text, type, enabled FROM alert_channels WHERE org_id = $1 ORDER BY name, id`, orgID)
	if err != nil {
		return nil, err
	}
	rt.Channels, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ChannelRef, error) {
		var c ChannelRef
		return c, r.Scan(&c.ID, &c.Type, &c.Enabled)
	})
	return rt, err
}

// Audit queues an audit log row, for the packages whose changes belong to alerting.
func Audit(b *pgx.Batch, orgID string, actor Actor, action, targetType, targetID string, details map[string]any) {
	audit(b, orgID, actor, action, targetType, targetID, details)
}
