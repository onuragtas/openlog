package alert

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

// A channel that is taken away from security messages hears it itself (docs/contracts/security-operations.md §5): for a moment whoever watches that chat is the only one who
// can notice. What reads the audit log tells the channels that are left (internal/security/protection.go).

// destination is what of a channel decides who reads its messages.
func destination(ch *Channel, sec map[string]string) notify.Target {
	t := TargetFor(ch, sec)
	t.HMACSecret, t.SMTP = "", nil
	if t.Telegram != nil {
		c := *t.Telegram
		c.Buttons = false
		t.Telegram = &c
	}
	return t
}

// securityChannels is what PGStore adds to ManagerStore for this.
type securityChannels interface {
	SecurityChannel(ctx context.Context, orgID, id string) (bool, error)
}

func (m *Manager) tellsSecurity(ctx context.Context, orgID, id string) bool {
	s, ok := m.store.(securityChannels)
	if !ok {
		return false
	}
	yes, err := s.SecurityChannel(ctx, orgID, id)
	return err == nil && yes
}

// SecurityChannel reports whether security messages reached the channel when that was last looked at.
func (s *PGStore) SecurityChannel(ctx context.Context, orgID, id string) (yes bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_protection_state WHERE org_id::text = $1 AND channels ? $2)`, orgID, id).Scan(&yes)
	return yes, err
}

// farewell sends a last message to where a channel sent until now, once and without waiting for it: the change is made whatever becomes of it.
func (m *Manager) farewell(ctx context.Context, old *Channel, sec map[string]string, what string, actor Actor) {
	if m.o.Sender == nil || !old.Enabled {
		return
	}
	name, err := m.store.OrgName(ctx, old.OrgID)
	if err != nil {
		return
	}
	who := actor.Email
	if actor.APIKeyName != "" {
		who = "API key " + actor.APIKeyName
	}
	if actor.IP != "" {
		who += " from " + actor.IP
	}
	now := m.o.Now().UTC()
	id := uuid.NewString()
	ev := notify.Event{Version: "1", Event: notify.EventProtection, IdempotencyKey: "farewell:" + id, NotificationID: id, SentAt: fmtTime(now), Organization: notify.Org{ID: old.OrgID, Name: name},
		Rule:     notify.RuleInfo{Name: "The protection was weakened", Severity: SeverityWarning},
		Incident: notify.IncidentInfo{ID: id, State: "open", Summary: what + ". This is the last message here.\n\nBy: " + who, Labels: map[string]string{}, OpenedAt: fmtTime(now)}}
	if m.o.PublicURL != "" {
		ev.Incident.URL = m.o.PublicURL + "/security/coverage"
	}
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	go func() {
		defer cancel()
		m.o.Sender.Send(sctx, TargetFor(old, sec), ev, "")
	}()
}
