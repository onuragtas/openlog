//go:build integration

package security

import (
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

func TestMessagesAreInTheLanguageOfTheOrganizationAndTheChannel(t *testing.T) {
	e := newEnv(t)
	first, second, hook := e.channel("telegram"), e.channel("slack"), e.channel("webhook")
	e.useChannels(first, second, hook)
	e.exec(`UPDATE organizations SET locale = 'tr' WHERE id = $1`, e.org)
	e.exec(`UPDATE alert_channels SET config = '{"language":"en"}' WHERE id = $1`, second)
	o := e.event("www-data: /usr/bin/dash from /usr/sbin/php-fpm8.2", "a", SeverityCritical)
	o.RuleID, o.Title = "openlog.sensor-web-account-shell", "Web server account www-data started /usr/bin/dash"
	o.Context = map[string]string{CtxCommandLine: "sh -c id", CtxUser: "www-data", CtxRemoteAddress: "185.220.101.7"}
	e.observe(o)
	e.exec(`INSERT INTO security_firewalls (org_id, kind, name, enabled, config) VALUES ($1, 'feed', 'edge', true, '{}')`, e.org)
	e.tell()
	text := notify.TelegramText(e.messages(first)[0])
	for _, want := range []string{"[openlog] 🔴 Kritik, web-1", "Web sunucusu hesabı www-data, /usr/bin/dash başlattı", "Komut: sh -c id", "Kullanıcı: www-data", "Organizasyon: Test", "Bulguyu aç: https://"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if en := notify.TelegramText(e.messages(second)[0]); !strings.Contains(en, "🔴 Critical on web-1") || !strings.Contains(en, "Command: sh -c id") {
		t.Errorf("the channel's own language:\n%s", en)
	}
	// Programs read webhooks and go by the words.
	if w := e.messages(hook)[0]; w.Language == notify.LangTR || w.Findings[0].Facts[0].Label != "Command" {
		t.Errorf("%+v", w.Findings[0])
	}
	// The button leads to the form where a person approves.
	var block *notify.Button
	for _, b := range e.messages(first)[0].Buttons {
		if b.Label == "Engelle…" {
			block = &b
		}
	}
	if block == nil || block.ID != "" || !strings.HasSuffix(block.URL, "?block=185.220.101.7") {
		t.Errorf("%+v", e.messages(first)[0].Buttons)
	}
}

func TestTheDigestComesEveryDayWhenWanted(t *testing.T) {
	e := newEnv(t)
	channel := e.channel("telegram")
	e.useChannels(channel)
	e.now = time.Date(e.now.Year(), e.now.Month(), e.now.Day(), 7, 0, 0, 0, time.UTC)
	digests := func() (out []string) {
		t.Helper()
		e.must(e.s.SendDigests(e.ctx))
		rows, err := e.s.pool.Query(e.ctx, `SELECT payload->'incident'->>'summary' FROM alert_notifications WHERE org_id = $1 AND kind = 'security_digest' ORDER BY seq`, e.org)
		e.must(err)
		defer rows.Close()
		for rows.Next() {
			var s string
			e.must(rows.Scan(&s))
			out = append(out, s)
		}
		return out
	}
	e.advance(2 * time.Hour)
	if got := digests(); len(got) != 0 {
		t.Fatalf("nothing is new: %q", got)
	}
	e.settings(func(s *Settings) { s.DigestDaily = true })
	if got := digests(); len(got) != 1 || !strings.HasPrefix(got[0], "Nothing new since the last digest.") || !strings.Contains(got[0], "Open in total: 0") {
		t.Fatalf("%q", got)
	}
	if got := digests(); len(got) != 1 {
		t.Fatalf("%d digests on one day", len(got))
	}
	// The next day: something new, something closed, and who did it. The audit log has the clock of the database.
	e.observe(e.event("a", "a", SeverityMedium), e.event("b", "b", SeverityLow))
	l, _, err := e.s.List(e.ctx, e.org, Filter{Query: "Test: b"})
	e.must(err)
	_, err = e.s.SetStatus(e.ctx, e.org, []string{l[0].ID}, StatusResolved, "", e.actor)
	e.must(err)
	e.advance(24 * time.Hour)
	e.exec(`UPDATE audit_log SET created_at = $2 WHERE org_id = $1`, e.org, e.clock().Add(-3*time.Hour))
	got := digests()
	if len(got) != 2 {
		t.Fatalf("%q", got)
	}
	for _, want := range []string{"New since the last digest: 1 medium.", "- medium: Test: a [web-1]", "Closed: 1.", "- low: Test: b [web-1]", "What people did:", e.actor.Email + ": 1 closed", "Open in total: 1"} {
		if !strings.Contains(got[1], want) {
			t.Errorf("no %q in\n%s", want, got[1])
		}
	}
}
