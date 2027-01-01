//go:build integration

package security

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// watch makes everything before this moment the state that changes are compared with.
func (e *env) watch() {
	e.Helper()
	e.exec(`DELETE FROM security_protection_cursor`)
	e.must(e.s.rememberChannels(e.ctx))
	e.protection()
	e.exec(`DELETE FROM security_protection_changes WHERE org_id = $1`, e.org)
}

// protection runs one round and returns the messages about the protection that there are now, by channel.
func (e *env) protection() map[string][]string {
	e.Helper()
	_, err := e.s.tellProtectionChanges(e.ctx)
	e.must(err)
	out := map[string][]string{}
	rows, err := e.s.pool.Query(e.ctx, `SELECT coalesce(channel_id::text, ''), payload->'incident'->>'summary' FROM alert_notifications WHERE org_id = $1 AND payload->>'event' = $2 ORDER BY seq`, e.org, notify.EventProtection)
	e.must(err)
	defer rows.Close()
	for rows.Next() {
		var c, text string
		e.must(rows.Scan(&c, &text))
		out[c] = append(out[c], text)
	}
	e.must(rows.Err())
	return out
}

func (e *env) changes() []ProtectionChange {
	e.Helper()
	l, _, err := e.s.ProtectionChanges(e.ctx, e.org, 50, 0)
	e.must(err)
	return l
}

func TestAWeakerProtectionIsToldAndCanBeUndone(t *testing.T) {
	e := newEnv(t)
	first, second := e.channel("telegram"), e.channel("slack")
	e.useChannels(first, second)
	e.watch()

	e.must(e.s.SetRuleEnabled(e.ctx, e.org, "openlog.sensor-reverse-shell", false, e.actor))
	got := e.protection()
	if len(got[first]) != 1 || len(got[second]) != 1 || !strings.Contains(got[first][0], "Rule switched off: openlog.sensor-reverse-shell") || !strings.Contains(got[first][0], e.actor.Email+" from 192.0.2.1") {
		t.Fatalf("%q", got)
	}
	if n := len(e.protection()[first]); n != 1 {
		t.Fatalf("told %d times", n)
	}
	l := e.changes()
	if len(l) != 1 || !l[0].CanUndo || l[0].Told != 2 {
		t.Fatalf("%+v", l)
	}
	e.advance(time.Minute)
	c, err := e.s.UndoProtectionChange(e.ctx, e.org, l[0].ID, e.actor)
	e.must(err)
	if c.CanUndo || c.UndoneEmail != e.actor.Email || e.count(`SELECT count(*) FROM security_rules WHERE org_id = $1 AND NOT enabled`, e.org) != 0 {
		t.Fatalf("not undone: %+v", c)
	}
	if _, err := e.s.UndoProtectionChange(e.ctx, e.org, l[0].ID, e.actor); !errors.Is(err, ErrConflict) {
		t.Fatalf("undone twice: %v", err)
	}
	other := newEnv(t)
	if _, err := other.s.UndoProtectionChange(other.ctx, other.org, l[0].ID, other.actor); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another organization undoes it: %v", err)
	}
	if n := len(e.protection()[first]); n != 1 {
		t.Fatalf("undoing is no weakening, and %d messages", n)
	}

	// The clicks of somebody at work become one message, later.
	e.advance(time.Minute)
	e.must(e.s.SetRuleEnabled(e.ctx, e.org, "openlog.sensor-pam", false, e.actor))
	e.protection()
	e.must(e.s.SetRuleEnabled(e.ctx, e.org, "openlog.sensor-cron", false, e.actor))
	e.must(e.s.SetRuleEnabled(e.ctx, e.org, "openlog.sensor-sudoers", false, e.actor))
	if n := len(e.protection()[first]); n != 2 {
		t.Fatalf("%d messages, want the next one to wait", n)
	}
	e.advance(protectionGap)
	got = e.protection()
	if n := len(got[first]); n != 3 || !strings.Contains(got[first][2], "sensor-cron") || !strings.Contains(got[first][2], "sensor-sudoers") {
		t.Fatalf("%q", got[first])
	}
}

func TestAChannelThatIsTakenAwayHearsItToo(t *testing.T) {
	e := newEnv(t)
	first, second := e.channel("telegram"), e.channel("slack")
	e.useChannels(first, second)
	e.watch()
	a := alert.Actor{UserID: e.user, Email: e.actor.Email}
	store := alert.NewPGStore(e.s.pool)

	// Out of the settings.
	e.useChannels(first)
	got := e.protection()
	if len(got[first]) != 1 || len(got[second]) != 1 || !strings.Contains(got[second][0], "No security messages any more to the channel slack") {
		t.Fatalf("%q", got)
	}
	_, err := e.s.UndoProtectionChange(e.ctx, e.org, e.changes()[0].ID, e.actor)
	e.must(err)
	set, err := e.s.Settings(e.ctx, e.org)
	e.must(err)
	if len(set.ChannelIDs) != 2 {
		t.Fatalf("not put back: %v", set.ChannelIDs)
	}

	// Switched off.
	e.advance(time.Minute)
	e.protection()
	_, err = store.UpdateChannel(e.ctx, e.org, second, &alert.PreparedChannel{Name: "slack", Type: "slack", Hints: map[string]string{}}, "", "", a)
	e.must(err)
	if got = e.protection(); len(got[second]) != 2 {
		t.Fatalf("the channel that was switched off was not told: %q", got)
	}
	_, err = e.s.UndoProtectionChange(e.ctx, e.org, e.changes()[0].ID, e.actor)
	e.must(err)
	if e.count(`SELECT count(*) FROM alert_channels WHERE org_id = $1 AND enabled`, e.org) != 2 {
		t.Fatal("the channel is still off")
	}

	// Deleted: only the other one is left, and nothing can be undone.
	e.advance(time.Minute)
	e.protection()
	e.must(store.DeleteChannel(e.ctx, e.org, second, a))
	got = e.protection()
	if c := e.changes()[0]; len(got[first]) != 3 || c.Kind != ProtectionChannelsLess || c.Name != "slack" || c.CanUndo {
		t.Fatalf("%q %+v", got[first], c)
	}

	// A mute of everything; its message is not muted (alert.Dispatcher).
	e.advance(time.Minute)
	m, err := store.CreateMute(e.ctx, e.org, &alert.ValidMute{Name: "evening", StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour), RuleIDs: []string{}, Matchers: []alert.MuteMatcher{}}, a)
	e.must(err)
	if got = e.protection(); len(got[first]) != 4 {
		t.Fatalf("%q", got[first])
	}
	_, err = e.s.UndoProtectionChange(e.ctx, e.org, e.changes()[0].ID, e.actor)
	e.must(err)
	if _, err := store.GetMute(e.ctx, e.org, m.ID); !errors.Is(err, alert.ErrNotFound) {
		t.Fatalf("the mute is still there: %v", err)
	}
}

func TestExceptionsByPattern(t *testing.T) {
	e := newEnv(t)
	channel := e.channel("telegram")
	e.useChannels(channel)
	e.watch()
	on := func(host, item, key string) Observation {
		o := e.event(item, key, SeverityHigh)
		o.Subject.ID, o.Subject.Name = host, host
		return o
	}
	e.observe(on("h1", "www-data: convert", "a"), on("h2", "www-data: sh", "b"))
	p := ExceptionPattern{RuleID: "openlog.test", Item: "www-data: conv*", Reason: "thumbnails", OwnerID: e.user, ExpiresAt: e.clock().Add(24 * time.Hour)}
	n, titles, err := e.s.PreviewPattern(e.ctx, e.org, p)
	e.must(err)
	if n != 1 || len(titles) != 1 {
		t.Fatalf("%d %q", n, titles)
	}
	out, accepted, err := e.s.CreatePattern(e.ctx, e.org, p, e.actor)
	e.must(err)
	if accepted != 1 || out.Findings != 1 {
		t.Fatalf("%d accepted, %+v", accepted, out)
	}
	// What it covers opens accepted, on every host, and nobody is told.
	e.observe(on("h3", "www-data: convert", "c"), on("h3", "www-data: sh", "d"))
	status := func(host, item string) (st string) {
		t.Helper()
		e.must(e.s.pool.QueryRow(e.ctx, `SELECT status FROM security_findings WHERE org_id = $1 AND subject_id = $2 AND item = $3`, e.org, host, item).Scan(&st))
		return st
	}
	if status("h3", "www-data: convert") != StatusAccepted || status("h3", "www-data: sh") != StatusOpen || status("h2", "www-data: sh") != StatusOpen {
		t.Fatal("the pattern covers the wrong findings")
	}
	if got := e.count(`SELECT count(*) FROM security_notices WHERE org_id = $1`, e.org); got != 3 { // h1 before the pattern, and the two shells
		t.Fatalf("%d findings to be told", got)
	}
	if single, total, err := e.s.ListExceptions(e.ctx, e.org, false, 10, 0); err != nil || total != 0 {
		t.Fatalf("the exceptions of a pattern are listed one by one: %+v %v", single, err)
	}
	// It ends by itself, and what it covered is open and told.
	e.advance(25 * time.Hour)
	reopened, err := e.s.ExpireExceptions(e.ctx)
	e.must(err)
	if reopened != 2 || status("h1", "www-data: convert") != StatusOpen {
		t.Fatalf("%d reopened", reopened)
	}
	if l, total, err := e.s.Patterns(e.ctx, e.org, true, 10, 0); err != nil || total != 1 || l[0].EndReason != "expired" {
		t.Fatalf("%+v %v", l, err)
	}
	// One for everything a rule finds is told like a rule that is switched off, and undoing it opens the findings again.
	e.protection()
	e.advance(time.Minute)
	p.Item, p.ExpiresAt = "*", e.clock().Add(time.Hour)
	_, accepted, err = e.s.CreatePattern(e.ctx, e.org, p, e.actor)
	e.must(err)
	if got := e.protection()[channel]; accepted != 4 || len(got) != 1 || !strings.Contains(got[0], "Exception for many findings at once: openlog.test") {
		t.Fatalf("%d accepted, %q", accepted, got)
	}
	_, err = e.s.UndoProtectionChange(e.ctx, e.org, e.changes()[0].ID, e.actor)
	e.must(err)
	if status("h2", "www-data: sh") != StatusOpen {
		t.Fatal("the pattern still counts")
	}
	for _, bad := range []ExceptionPattern{{RuleID: "*", Reason: "x", OwnerID: e.user, ExpiresAt: p.ExpiresAt}, {RuleID: "openlog.test", Reason: "x", OwnerID: e.user},
		{RuleID: "openlog.test", OwnerID: e.user, ExpiresAt: p.ExpiresAt}, {RuleID: "openlog.test", Reason: "x", OwnerID: e.user, ExpiresAt: e.clock().Add(91 * 24 * time.Hour)}} {
		if _, _, err := e.s.CreatePattern(e.ctx, e.org, bad, e.actor); err == nil {
			t.Errorf("taken: %+v", bad)
		}
	}
}
