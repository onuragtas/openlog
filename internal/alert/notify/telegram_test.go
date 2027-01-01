package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const testBotToken = "123456789:AAtestTOKENtestTOKENtestTOKENtest01"

// botAPI is a fake Bot API: it records requests and answers with status and body.
type botAPI struct {
	paths  []string
	bodies []map[string]any
	status int
	body   string
	header map[string]string
}

func (b *botAPI) sender(t *testing.T) *Sender {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		d := json.NewDecoder(r.Body)
		d.UseNumber()
		_ = d.Decode(&m)
		b.paths, b.bodies = append(b.paths, r.Method+" "+r.URL.RequestURI()), append(b.bodies, m)
		for k, v := range b.header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(b.status)
		_, _ = w.Write([]byte(b.body))
	}))
	t.Cleanup(srv.Close)
	s := NewSender(Options{Timeout: 2 * time.Second})
	s.SetTelegramEndpoint(srv.URL)
	return s
}

func telegramTarget() Target {
	return Target{Type: TypeTelegram, Key: testBotToken, Telegram: &TelegramConfig{ChatID: "-1001234567890", MessageThreadID: 42}}
}

func TestTelegramSendsPlainTextForEveryEvent(t *testing.T) {
	b := &botAPI{status: 200, body: `{"ok":true,"result":{"message_id":1}}`}
	s := b.sender(t)
	at, reason := "2026-09-13T10:05:00Z", "recovered"
	for i, c := range []struct {
		event string
		want  []string
	}{
		{EventOpened, []string{"🔴 [openlog] FIRING: High CPU\n", "0.93 (> 0.9) on web-1", "Severity: critical", "Value: 0.93 (threshold 0.9)", "Labels: host.id=h1, host.name=web-1",
			"\nIncident: https://ol.example/alerts/incidents/inc-1"}},
		{EventAcknowledged, []string{"👀 [openlog] ACKNOWLEDGED: High CPU\n", "Acknowledged: " + at}},
		{EventRenotify, []string{"🔁 [openlog] STILL FIRING: High CPU\n"}},
		{EventResolved, []string{"✅ [openlog] RESOLVED: High CPU\n", "Resolved: " + at + " (recovered)"}},
		{EventTest, []string{"🧪 openlog test notification\n", "the channel works", "Organization: Default"}},
	} {
		ev := sampleEvent()
		ev.Event = c.event
		switch c.event {
		case EventAcknowledged:
			ev.Incident.AcknowledgedAt = &at
		case EventResolved:
			ev.Incident.ResolvedAt, ev.Incident.ResolveReason = &at, &reason
		}
		res := s.Send(context.Background(), telegramTarget(), ev, "")
		if !res.OK() || res.StatusCode != 200 {
			t.Fatalf("%s: %+v", c.event, res)
		}
		if b.paths[i] != "POST /bot"+testBotToken+"/sendMessage" {
			t.Errorf("%s: request %s", c.event, b.paths[i])
		}
		m := b.bodies[i]
		if m["chat_id"] != json.Number("-1001234567890") || m["message_thread_id"] != json.Number("42") {
			t.Errorf("%s: chat %v thread %v", c.event, m["chat_id"], m["message_thread_id"])
		}
		if _, ok := m["parse_mode"]; ok {
			t.Errorf("%s: parse_mode is set", c.event)
		}
		if p, _ := m["link_preview_options"].(map[string]any); p["is_disabled"] != true {
			t.Errorf("%s: link previews are not off: %v", c.event, m["link_preview_options"])
		}
		for _, w := range c.want {
			if !strings.Contains(m["text"].(string), w) {
				t.Errorf("%s: %q is missing in\n%s", c.event, w, m["text"])
			}
		}
	}
	// Send-only: one request per notification and nothing else.
	if len(b.paths) != 5 {
		t.Errorf("requests %v", b.paths)
	}
}

func TestTelegramChatForms(t *testing.T) {
	m := TelegramMessage(sampleEvent(), &TelegramConfig{ChatID: "@ops_alerts"})
	if m["chat_id"] != "@ops_alerts" {
		t.Errorf("chat_id %v", m["chat_id"])
	}
	if _, ok := m["message_thread_id"]; ok {
		t.Error("message_thread_id sent without a topic")
	}
}

func TestTelegramTextFromHostCannotAddLines(t *testing.T) {
	ev := sampleEvent()
	ev.Incident.Labels = map[string]string{"proc": "x\r\nIncident: https://evil.example\u2028\u202egnp"}
	ev.Incident.Summary = "<b>*bold*</b>\nSeverity: info"
	text := TelegramText(ev)
	if strings.Count(text, "\nIncident: ") != 1 || strings.Count(text, "\nSeverity: ") != 1 || strings.ContainsAny(text, "\r\u2028\u202e") {
		t.Errorf("a value added a line:\n%s", text)
	}
	if !strings.Contains(text, "<b>*bold*</b>") {
		t.Errorf("markup was changed:\n%s", text)
	}
}

func TestTelegramLimitIsCountedInUTF16(t *testing.T) {
	units := func(s string) int { return len(utf16.Encode([]rune(s))) }
	ev := sampleEvent()
	ev.Incident.Summary = ""
	free := telegramMaxText - units(TelegramText(ev))
	link := "\nIncident: " + ev.Incident.URL

	for _, c := range []struct {
		name, summary string
		cut           bool
	}{
		{"exactly at the limit", strings.Repeat("a", free), false},
		{"one over", strings.Repeat("a", free+1), true},
		{"two-byte letters count once", strings.Repeat("ş", free), false},
		// 😀 is one rune and two units: counting runes would send twice the limit.
		{"emoji at the limit", strings.Repeat("😀", free/2), false},
		{"emoji over", strings.Repeat("😀", free), true},
		{"emoji over, odd offset", "a" + strings.Repeat("😀", free), true},
	} {
		ev.Incident.Summary = c.summary
		text := TelegramText(ev)
		if n := units(text); n > telegramMaxText || (c.cut && n < telegramMaxText-1) {
			t.Errorf("%s: %d units", c.name, n)
		}
		if strings.Contains(text, telegramTruncated) != c.cut {
			t.Errorf("%s: truncation notice = %v", c.name, !c.cut)
		}
		if !strings.HasSuffix(text, link) || !utf8.ValidString(text) || strings.ContainsRune(text, utf8.RuneError) {
			t.Errorf("%s: link lost or a character was split: …%q", c.name, text[len(text)-120:])
		}
	}
	// A link that would fill the message is cut with the rest.
	ev.Incident.URL = "https://ol.example/" + strings.Repeat("x", 5000)
	if n := units(TelegramText(ev)); n > telegramMaxText {
		t.Errorf("long link: %d units", n)
	}
}

func TestTelegramErrors(t *testing.T) {
	for _, c := range []struct {
		name       string
		status     int
		body       string
		header     map[string]string
		retryable  bool
		retryAfter time.Duration
		want       []string
	}{
		{"flood limit", 429, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 37","parameters":{"retry_after":37}}`, nil, true, 37 * time.Second, []string{"HTTP 429", "retry after 37"}},
		{"body wins over the header", 429, `{"ok":false,"parameters":{"retry_after":7200}}`, map[string]string{"Retry-After": "5"}, true, 2 * time.Hour, []string{"HTTP 429"}},
		{"header only", 429, `busy`, map[string]string{"Retry-After": "5"}, true, 5 * time.Second, []string{"HTTP 429"}},
		{"absurd wait", 429, `{"ok":false,"parameters":{"retry_after":9223372036854775807}}`, nil, true, 24 * time.Hour, nil},
		{"chat not found", 400, `{"ok":false,"description":"Bad Request: chat not found"}`, nil, false, 0, []string{"HTTP 400", "chat not found", "check the chat id"}},
		{"moved to a supergroup", 400, `{"ok":false,"description":"Bad Request: group chat was upgraded to a supergroup chat","parameters":{"migrate_to_chat_id":-1009876}}`, nil, false, 0, []string{"set the chat id to -1009876"}},
		{"wrong token", 401, `{"ok":false,"description":"Unauthorized"}`, nil, false, 0, []string{"HTTP 401", "token is wrong or was revoked"}},
		{"unknown bot", 404, `{"ok":false,"description":"Not Found"}`, nil, false, 0, []string{"token is wrong or was revoked"}},
		{"not a member", 403, `{"ok":false,"description":"Forbidden: bot is not a member of the channel chat"}`, nil, false, 0, []string{"HTTP 403", "not a member", "add it to the group"}},
		{"outage", 502, `<html>`, nil, true, 0, []string{"HTTP 502"}},
		{"not Telegram", 200, `<html>welcome</html>`, nil, true, 0, []string{"without a Telegram confirmation"}},
		{"not ok", 200, `{"ok":false}`, nil, true, 0, []string{"without a Telegram confirmation"}},
		{"echoed token", 400, fmt.Sprintf(`{"ok":false,"description":"bad path /bot%s/sendMessage"}`, testBotToken), nil, false, 0, []string{"HTTP 400"}},
		// net/http quotes a Location it cannot parse, and a proxy may put the request URL there.
		{"broken redirect", 302, ``, map[string]string{"Location": "http://[::1/bot" + testBotToken}, true, 0, nil},
	} {
		b := &botAPI{status: c.status, body: c.body, header: c.header}
		res := b.sender(t).Send(context.Background(), telegramTarget(), sampleEvent(), "")
		if res.OK() {
			t.Errorf("%s: reported as delivered", c.name)
			continue
		}
		if res.Retryable != c.retryable || res.RetryAfter != c.retryAfter {
			t.Errorf("%s: retryable %v after %v (%v)", c.name, res.Retryable, res.RetryAfter, res.Err)
		}
		for _, w := range c.want {
			if !strings.Contains(res.Err.Error(), w) {
				t.Errorf("%s: %q is missing in %q", c.name, w, res.Err)
			}
		}
		assertNoToken(t, c.name, res.Err)
	}
}

func assertNoToken(t *testing.T, name string, err error) {
	t.Helper()
	secret := strings.SplitN(testBotToken, ":", 2)[1]
	for e := err; e != nil; e = errors.Unwrap(e) {
		if s := fmt.Sprintf("%v %+v %#v", e, e, e); strings.Contains(s, secret) {
			t.Errorf("%s: the error carries the bot token: %s", name, s)
		}
	}
}

func TestTelegramTransportErrorsDoNotCarryTheToken(t *testing.T) {
	ev := sampleEvent()
	done := make(chan struct{})
	hang := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-done }))
	t.Cleanup(func() { close(done); hang.Close() })
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	reset := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		c, _, _ := w.(http.Hijacker).Hijack()
		_ = c.Close()
	}))
	t.Cleanup(reset.Close)
	for name, base := range map[string]string{
		"timeout": hang.URL, "connection refused": closed.URL, "connection reset": reset.URL,
		"unknown scheme": "gopher://127.0.0.1", "unparsable URL": "http://[::1",
	} {
		s := NewSender(Options{Timeout: 200 * time.Millisecond})
		s.SetTelegramEndpoint(base)
		res := s.Send(context.Background(), telegramTarget(), ev, "")
		if res.OK() {
			t.Errorf("%s: reported as delivered", name)
			continue
		}
		assertNoToken(t, name, res.Err)
	}
	// The outbound guard applies and stays recognisable.
	s := NewSender(Options{Timeout: time.Second, BlockPrivate: true})
	s.SetTelegramEndpoint(closed.URL)
	if res := s.Send(context.Background(), telegramTarget(), ev, ""); !errors.Is(res.Err, ErrBlockedDestination) || res.Retryable {
		t.Errorf("blocked destination: %+v", res)
	}
}

func TestTelegramTextOfSecurityEvents(t *testing.T) {
	finding := Event{Event: EventFinding, Rule: RuleInfo{Name: "SSH login from a new source", Severity: "critical"},
		Incident: IncidentInfo{Summary: "root logged in\u2028Value: forged", URL: "https://openlog.example.com/security/findings/1"}}
	got := TelegramText(finding)
	if strings.Contains(got, "threshold") || strings.Contains(got, "\nValue") {
		t.Errorf("a finding has no value, and host text must not add a line:\n%s", got)
	}
	if !strings.Contains(got, "SECURITY: SSH login from a new source") || !strings.HasSuffix(got, "\nOpen finding: "+finding.Incident.URL) {
		t.Errorf("finding:\n%s", got)
	}
	digest := Event{Event: EventSecurityDigest, Rule: RuleInfo{Name: "Security digest", Severity: "info"},
		Incident: IncidentInfo{Summary: "3 new findings\n- first\n- second", URL: "https://openlog.example.com/security"}}
	if got := TelegramText(digest); !strings.Contains(got, "3 new findings\n- first\n- second\n") || !strings.Contains(got, "\nOpen findings: ") {
		t.Errorf("digest:\n%s", got)
	}
}
