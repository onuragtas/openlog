//go:build integration

// Integration tests against PostgreSQL and a fake of the Telegram Bot API (test/integration/run.sh shared).
package telegrambot

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/anomaly"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

var migrated = sync.OnceValues(func() (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p, err := postgres.Open(ctx, postgres.Options{DSN: os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), MaxConns: 20, Application: "telegrambot-test"})
	if err != nil {
		return nil, err
	}
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		return nil, err
	}
	return p, postgres.Migrate(ctx, p, ms, quiet())
})

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// fakeTelegram is the Bot API for one bot. It hands out updates as the real one does: those from offset on, and it forgets the others. Two
// requests for updates at once end the first with 409.
type fakeTelegram struct {
	t     *testing.T
	token string

	mu      sync.Mutex
	updates []map[string]any
	next    int64
	calls   []call
	polls   int // running
	refuse  string
	changed chan struct{}
}

type call struct {
	method string
	body   map[string]any
}

func newFake(t *testing.T) (*fakeTelegram, *httptest.Server) {
	f := &fakeTelegram{t: t, token: fmt.Sprintf("%d:AAtest%s", time.Now().UnixNano()%1e9, strings.ReplaceAll(uuid.NewString(), "-", "")), next: 1000, changed: make(chan struct{})}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeTelegram) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method, ok := strings.CutPrefix(r.URL.Path, "/bot"+f.token+"/")
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":401,"description":"Unauthorized"}`))
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	ok200 := func(result any) { _ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result}) }
	switch method {
	case "getMe":
		ok200(map[string]any{"id": 1, "is_bot": true, "username": "openlog_test_bot"})
		return
	case "getUpdates":
		f.getUpdates(w, r, body, ok200)
		return
	}
	f.mu.Lock()
	f.calls = append(f.calls, call{method, body})
	f.mu.Unlock()
	ok200(map[string]any{})
}

func (f *fakeTelegram) getUpdates(w http.ResponseWriter, r *http.Request, body map[string]any, ok200 func(any)) {
	f.mu.Lock()
	if f.refuse != "" || f.polls > 0 {
		text := f.refuse
		if text == "" {
			text = "Conflict: terminated by other getUpdates request; make sure that only one bot instance is running"
			f.t.Error("two readers at the same time")
		}
		f.mu.Unlock()
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": 409, "description": text})
		return
	}
	f.polls++
	defer func() { f.mu.Lock(); f.polls--; f.mu.Unlock() }()
	offset, wait := int64(body["offset"].(float64)), time.Duration(body["timeout"].(float64))*time.Second
	if offset < 0 {
		f.updates = f.updates[max(0, len(f.updates)+int(offset)):]
	} else {
		f.updates = slices.DeleteFunc(f.updates, func(u map[string]any) bool { return u["update_id"].(int64) < offset })
	}
	end := time.After(wait)
	for len(f.updates) == 0 && wait > 0 {
		ch := f.changed
		f.mu.Unlock()
		select {
		case <-ch:
			f.mu.Lock()
			continue
		case <-end:
		case <-r.Context().Done():
		}
		f.mu.Lock()
		break
	}
	out := slices.Clone(f.updates)
	f.mu.Unlock()
	if out == nil {
		out = []map[string]any{}
	}
	ok200(out)
}

func (f *fakeTelegram) push(u map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u["update_id"] = f.next
	f.next++
	f.updates = append(f.updates, u)
	close(f.changed)
	f.changed = make(chan struct{})
}

func (f *fakeTelegram) write(chat, from int64, text string) {
	kind := "supergroup"
	if chat == from {
		kind = "private"
	}
	f.push(map[string]any{"message": map[string]any{"message_id": 5, "date": time.Now().Unix(), "chat": map[string]any{"id": chat, "type": kind},
		"from": map[string]any{"id": from, "first_name": "Somebody"}, "text": text}})
}

// replyTo writes an answer to a message of somebody.
func (f *fakeTelegram) replyTo(chat, from, id int64, text, botName, original string) {
	f.push(map[string]any{"message": map[string]any{"message_id": id, "message_thread_id": 3, "date": time.Now().Unix(), "chat": map[string]any{"id": chat, "type": "supergroup"},
		"from": map[string]any{"id": from, "first_name": "Somebody"}, "text": text,
		"reply_to_message": map[string]any{"message_id": 77, "from": map[string]any{"id": 1, "is_bot": true, "username": botName}, "text": original}}})
}

// press presses the button with this data under a message that has all of markup.
func (f *fakeTelegram) press(chat, from int64, data string, markup any) {
	f.push(map[string]any{"callback_query": map[string]any{"id": "q", "data": data, "from": map[string]any{"id": from, "username": "alice_t"},
		"message": map[string]any{"message_id": 9, "date": time.Now().Unix(), "chat": map[string]any{"id": chat, "type": "supergroup"}, "text": "[openlog] x", "reply_markup": markup}}})
}

func (f *fakeTelegram) sent(method string) []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []map[string]any
	for _, c := range f.calls {
		if c.method == method {
			out = append(out, c.body)
		}
	}
	return out
}

func (f *fakeTelegram) left() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.updates) }

const (
	chat     = int64(-1001234567890)
	stranger = int64(666)
	alice    = int64(4242)
)

type env struct {
	*testing.T
	pool      *pgxpool.Pool
	keys      *secrets.Keyring
	store     *Store
	findings  *security.Store
	tg        *fakeTelegram
	sender    *notify.Sender
	org, user string
	channel   string
	actor     security.Actor
	now       time.Time
}

func newEnv(t *testing.T, buttons bool) *env {
	if os.Getenv("OPENLOG_TEST_POSTGRES_DSN") == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	p, err := migrated()
	if err != nil {
		t.Fatal(err)
	}
	e := &env{T: t, pool: p, now: time.Now().UTC().Truncate(time.Second)}
	e.keys, err = secrets.NewKeyring(base64.StdEncoding.EncodeToString(make([]byte, 32)), "")
	e.must(err)
	var srv *httptest.Server
	e.tg, srv = newFake(t)
	e.sender = notify.NewSender(notify.Options{})
	e.sender.SetTelegramEndpoint(srv.URL)
	e.store, e.findings = NewStore(p, e.keys), security.NewStore(p, "https://apm.example.com")
	e.findings.SetClock(func() time.Time { return e.now })
	email := uuid.NewString() + "@example.com"
	e.must(p.QueryRow(t.Context(), `INSERT INTO organizations (tenant_id, name) VALUES ($1, 'Test') RETURNING id::text`, uuid.NewString()).Scan(&e.org))
	e.must(p.QueryRow(t.Context(), `INSERT INTO users (email, name, password_hash) VALUES ($1, 'x', 'x') RETURNING id::text`, email).Scan(&e.user))
	e.exec(`INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, 'admin')`, e.org, e.user)
	t.Cleanup(func() { _, _ = p.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1`, e.org) })
	e.actor = security.Actor{UserID: e.user, Email: email}
	e.channel = uuid.NewString()
	sealed, keyID, err := alert.EncryptSecrets(e.keys, e.org, e.channel, map[string]string{"bot_token": e.tg.token})
	e.must(err)
	e.exec(`INSERT INTO alert_channels (id, org_id, name, type, enabled, config, secrets, secrets_key_id) VALUES ($1, $2, 'ops', 'telegram', true, $3, $4, $5)`, e.channel, e.org,
		alert.ChannelConfig{Telegram: &notify.TelegramConfig{ChatID: fmt.Sprint(chat), Buttons: buttons}}, sealed, keyID)
	e.exec(`INSERT INTO security_settings (org_id, channel_ids) VALUES ($1, ARRAY[$2::uuid])`, e.org, e.channel)
	return e
}

func (e *env) must(err error) {
	e.Helper()
	if err != nil {
		e.Fatal(err)
	}
}

func (e *env) exec(sql string, args ...any) {
	e.Helper()
	_, err := e.pool.Exec(e.Context(), sql, args...)
	e.must(err)
}

func (e *env) count(sql string, args ...any) int {
	e.Helper()
	var n int
	e.must(e.pool.QueryRow(e.Context(), sql, args...).Scan(&n))
	return n
}

// start runs n readers, as so many pods would.
func (e *env) start(n int) (stop func()) {
	ctx, cancel := context.WithCancel(e.Context())
	var wg sync.WaitGroup
	for i := range n {
		b := New(Options{Instance: fmt.Sprintf("pod-%d", i), Store: e.store, Findings: e.findings, Sender: e.sender, PublicURL: "https://apm.example.com", Log: quiet(), LongPoll: time.Second,
			Rescan: 50 * time.Millisecond})
		b.Handle("other", func(ctx context.Context, p Press) (Done, error) {
			return Done{Toast: "Looking"}, p.Reply(ctx, "review of "+p.Target)
		})
		b.Handle(ButtonReview, b.review)
		b.OfferChanges(anomaly.NewStore(e.pool, "https://apm.example.com"))
		wg.Add(1)
		go func() { defer wg.Done(); b.Run(ctx) }()
	}
	return func() { cancel(); wg.Wait() }
}

func (e *env) eventually(what string, ok func() bool) {
	e.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	e.Fatalf("%s did not happen", what)
}

func (e *env) finding(item, severity string) string {
	e.Helper()
	k := sha256.Sum256([]byte(item))
	res, err := e.findings.Observe(e.Context(), e.org, []security.Observation{{Source: security.SourceRules, RuleID: "openlog.test", Kind: security.KindEvent, Severity: severity, Title: "Test " + item,
		Subject: security.Subject{Type: security.SubjectHost, ID: "h1", Name: "web-1"}, Item: item, ObservedAt: e.now, EventKey: [16]byte(k[:16]), Links: []string{"user:h1:" + "mallory"},
		Evidence: []security.Evidence{{Text: item}}}})
	e.must(err)
	return res.Changes[0].ID
}

func (e *env) status(id string) string {
	e.Helper()
	f, err := e.findings.Get(e.Context(), e.org, id)
	e.must(err)
	return f.Status
}

func (e *env) link() {
	e.Helper()
	code, _, err := e.store.CreateCode(e.Context(), e.org, e.user, e.channel, e.actor)
	e.must(err)
	e.tg.write(alice, alice, "/link "+strings.ToLower(code))
	e.eventually("the link", func() bool { return e.count(`SELECT count(*) FROM telegram_links WHERE org_id = $1`, e.org) == 1 })
}

func (e *env) state() ChannelState {
	e.Helper()
	c, _, err := e.store.State(e.Context(), e.org)
	e.must(err)
	if len(c) != 1 {
		e.Fatalf("%+v", c)
	}
	return c[0]
}

func (e *env) listening() {
	e.Helper()
	e.eventually("listening", func() bool { return e.state().Listening })
}

func (e *env) ignored(n int64) {
	e.Helper()
	e.eventually(fmt.Sprintf("%d ignored updates", n), func() bool { return e.state().Ignored == n })
}

func TestABotWithoutButtonsIsNeverRead(t *testing.T) {
	e := newEnv(t, false)
	stop := e.start(1)
	defer stop()
	e.tg.write(chat, alice, "/status")
	time.Sleep(500 * time.Millisecond)
	if e.tg.left() != 1 || e.count(`SELECT count(*) FROM telegram_bots WHERE bot = $1`, botKey(e.tg.token)) != 0 {
		t.Fatal("the bot was read")
	}
	// What was written before buttons were switched on stays unread.
	e.exec(`UPDATE alert_channels SET config = jsonb_set(config, '{telegram,buttons}', 'true') WHERE id = $1`, e.channel)
	e.listening()
	e.tg.write(chat, stranger, "/status")
	e.ignored(1)
	if n := len(e.tg.sent("sendMessage")); n != 0 {
		t.Fatalf("%d answers", n)
	}
	// Switched off again, nobody reads it.
	e.exec(`UPDATE alert_channels SET config = jsonb_set(config, '{telegram,buttons}', 'false') WHERE id = $1`, e.channel)
	time.Sleep(1500 * time.Millisecond)
	e.tg.write(chat, alice, "secret")
	time.Sleep(500 * time.Millisecond)
	if e.tg.left() != 1 {
		t.Fatal("the bot is read although the buttons are off")
	}
}

func TestOnlyALinkedPersonInTheChatCanAcknowledge(t *testing.T) {
	e := newEnv(t, true)
	stop := e.start(3) // three pods, one reader: the fake fails the test when two ask at the same time
	defer stop()
	id := e.finding("a", security.SeverityCritical)
	ack := "v1:ack:" + id
	e.listening()
	e.tg.press(chat, alice, ack, nil)
	e.tg.press(chat, stranger, ack, nil)
	e.tg.write(chat, alice, "/link AAAAA-AAAAA")
	e.tg.write(chat, alice, "hello")
	e.ignored(4)
	if e.status(id) != security.StatusOpen || len(e.tg.sent("answerCallbackQuery")) != 0 {
		t.Fatal("somebody without a link did something")
	}

	e.link()
	e.tg.press(-5, alice, ack, nil) // another chat
	e.ignored(5)
	other := newEnv(t, false)
	e.tg.press(chat, alice, "v1:ack:"+other.finding("b", security.SeverityCritical), nil) // another organization's finding
	e.tg.press(chat, alice, "v1:reboot:"+id, nil)
	e.ignored(7)
	if e.status(id) != security.StatusOpen {
		t.Fatal("acknowledged from elsewhere")
	}

	kb := notify.TelegramKeyboard([]notify.Button{{ID: "ack", Label: "Acknowledge", Target: id}, {ID: "other", Label: "Review", Target: id}, {Label: "Open", URL: "https://apm.example.com/x"}})
	e.tg.press(chat, alice, ack, kb)
	e.eventually("the acknowledgement", func() bool { return e.status(id) == security.StatusAcknowledged })
	e.eventually("the edited message", func() bool { return len(e.tg.sent("editMessageText")) == 1 })
	edited, _ := json.Marshal(e.tg.sent("editMessageText")[0])
	if s := string(edited); !strings.Contains(s, "@alice_t acknowledged") || strings.Contains(s, "v1:ack") || !strings.Contains(s, "v1:other") {
		t.Errorf("%s", s)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.finding.acknowledge' AND actor_user_id = $2 AND details->>'note' = 'from Telegram'`, e.org, e.user); n != 1 {
		t.Errorf("%d audit events", n)
	}
	// A button that was added calls its function.
	e.tg.press(chat, alice, "v1:other:"+id, kb)
	e.eventually("the review", func() bool {
		return slices.ContainsFunc(e.tg.sent("sendMessage"), func(m map[string]any) bool { return m["text"] == "review of "+id })
	})

	// Who may not change findings any more has a link that does nothing.
	id = e.finding("c", security.SeverityCritical)
	e.exec(`UPDATE memberships SET role = 'member' WHERE org_id = $1`, e.org)
	e.tg.press(chat, alice, "v1:ack:"+id, nil)
	e.tg.write(chat, alice, "/status")
	e.ignored(9)
	if e.status(id) != security.StatusOpen {
		t.Fatal("a member acknowledged a finding")
	}
}

// "Never report this value" under a sudden change ends it with its incident, and the value is not watched any more.
func TestTheButtonsOfASuddenChange(t *testing.T) {
	e := newEnv(t, true)
	defer e.start(1)()
	e.listening()
	e.link()
	incident, change := uuid.NewString(), uuid.NewString()
	e.exec(`INSERT INTO alert_incidents (id, org_id, rule_name, rule_type, severity, series_key, channel_ids, opened_at, change) VALUES ($1, $2, 'Sudden change', 'sudden_change', 'warning', 'x',
		ARRAY[$3::uuid], now(), $4)`, incident, e.org, e.channel, notify.Change{AnomalyID: change, ChangeItem: notify.ChangeItem{Subject: "checkout", Signal: "requests", Direction: "down", Unit: "per_minute"}})
	e.exec(`INSERT INTO anomalies (id, org_id, group_id, incident_id, area, subject_type, subject_id, subject_name, signal, direction, severity, unit, value, peak, normal_mid, normal_low, normal_high,
		started_at, detected_at, last_seen_at) VALUES ($1, $2, $1, $3, 'service', 'service', 'checkout', 'checkout', 'requests', 'down', 'warning', 'per_minute', 1, 1, 90, 40, 200, now(), now(), now())`, change, e.org, incident)
	e.tg.press(chat, stranger, "v1:"+notify.ButtonChangeMute+":"+change, map[string]any{})
	e.ignored(1)
	e.tg.press(chat, alice, "v1:"+notify.ButtonChangeMute+":"+uuid.NewString(), map[string]any{}) // not one of the organization's
	e.ignored(2)
	e.tg.press(chat, alice, "v1:"+notify.ButtonChangeMute+":"+change, map[string]any{})
	e.eventually("the value is switched off", func() bool {
		return e.count(`SELECT count(*) FROM anomaly_muted WHERE org_id = $1 AND signal = 'requests'`, e.org) == 1
	})
	if e.count(`SELECT count(*) FROM alert_incidents WHERE id = $1 AND state = 'resolved' AND resolve_reason = 'expected' AND resolved_by = $2`, incident, e.user) != 1 {
		t.Error("the incident is still open")
	}
	if e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'anomaly.expected' AND actor_user_id = $2`, e.org, e.user) != 1 {
		t.Error("not in the audit log")
	}
	e.eventually("the chat reads who did it", func() bool {
		l := e.tg.sent("editMessageText")
		return len(l) == 1 && strings.Contains(fmt.Sprint(l[0]["text"]), "@alice_t switched this value off: checkout")
	})
}

func TestCodesWorkOnce(t *testing.T) {
	e := newEnv(t, true)
	code, until, err := e.store.CreateCode(t.Context(), e.org, e.user, e.channel, e.actor)
	e.must(err)
	if until.Before(time.Now().Add(9*time.Minute)) || e.count(`SELECT count(*) FROM telegram_link_codes WHERE encode(code_hash, 'escape') LIKE '%' || $1 || '%'`, code) != 0 {
		t.Error("the code has to be stored as a hash and live ten minutes")
	}
	redeem := func(code string, channels ...string) bool {
		_, _, ok, err := e.store.redeem(t.Context(), code, channels, alice, "@a")
		e.must(err)
		return ok
	}
	if redeem(code, uuid.NewString()) || !redeem(code, e.channel) || redeem(code, e.channel) {
		t.Error("a code is for one channel and works once")
	}
	old, _, err := e.store.CreateCode(t.Context(), e.org, e.user, e.channel, e.actor)
	e.must(err)
	code, _, err = e.store.CreateCode(t.Context(), e.org, e.user, e.channel, e.actor)
	e.must(err)
	if redeem(old, e.channel) {
		t.Error("an earlier code still works")
	}
	e.exec(`UPDATE telegram_link_codes SET expires_at = now() - interval '1 second' WHERE org_id = $1`, e.org)
	if redeem(code, e.channel) {
		t.Error("an old code works")
	}
	if _, _, err := e.store.CreateCode(t.Context(), e.org, e.user, uuid.NewString(), e.actor); err != ErrNoChannel {
		t.Errorf("%v", err)
	}
	e.must(e.store.Unlink(t.Context(), e.org, e.user, e.actor))
	if err := e.store.Unlink(t.Context(), e.org, e.user, e.actor); err != ErrNotFound {
		t.Errorf("%v", err)
	}
}

func TestAcknowledgeAllAndCommands(t *testing.T) {
	e := newEnv(t, true)
	stop := e.start(1)
	defer stop()
	e.listening()
	e.link()
	a, b := e.finding("a", security.SeverityHigh), e.finding("b", security.SeverityHigh)
	e.tg.write(chat, alice, "/findings@openlog_test_bot")
	e.tg.write(chat, alice, "/status@another_bot")
	e.tg.write(chat, alice, "/status")
	e.eventually("the answers", func() bool { return len(e.tg.sent("sendMessage")) == 3 }) // the first one is about the link
	out := e.tg.sent("sendMessage")
	if text := out[1]["text"].(string); !strings.HasPrefix(text, "[openlog] 2 open findings") || !strings.Contains(text, "high: Test a [web-1]") || !strings.Contains(text, "/security/findings/"+a) {
		t.Errorf("%s", text)
	}
	if text := out[2]["text"].(string); !strings.Contains(text, "2 high") || !strings.Contains(text, "Silent hosts: none") || out[2]["parse_mode"] != nil {
		t.Errorf("%s", text)
	}
	attacks, _, err := e.findings.Attacks(t.Context(), e.org, security.AttackFilter{})
	e.must(err)
	if len(attacks) != 1 {
		t.Fatalf("%+v", attacks)
	}
	later := e.finding("later", security.SeverityHigh)
	e.exec(`UPDATE security_attack_findings SET joined_at = now() + interval '1 minute' WHERE finding_id = $1`, later) // after the message
	e.tg.press(chat, alice, "v1:acka:"+attacks[0].ID, notify.TelegramKeyboard([]notify.Button{{ID: "ack", Label: "1", Target: a}, {ID: "acka", Label: "all", Target: attacks[0].ID, Row: 1}}))
	e.eventually("both", func() bool {
		return e.status(a) == security.StatusAcknowledged && e.status(b) == security.StatusAcknowledged
	})
	e.eventually("the edited message", func() bool { return len(e.tg.sent("editMessageText")) == 1 })
	if n := e.count(`SELECT count(*) FROM security_attack_findings WHERE attack_id::text = $1`, attacks[0].ID); n != 3 || e.status(later) != security.StatusOpen {
		t.Errorf("%d findings; the one that joined later is %s", n, e.status(later))
	}
	if kb, _ := json.Marshal(e.tg.sent("editMessageText")[0]["reply_markup"]); strings.Contains(string(kb), "v1:") {
		t.Errorf("buttons that do nothing any more are left: %s", kb)
	}
}

func TestTheReasonWhyABotCannotBeReadIsSaid(t *testing.T) {
	e := newEnv(t, true)
	e.tg.refuse = "Conflict: can't use getUpdates method while webhook is active; use deleteWebhook to delete the webhook first"
	stop := e.start(1)
	defer stop()
	e.eventually("the explanation", func() bool {
		x := e.state()
		return !x.Listening && x.Bot == "openlog_test_bot" && strings.Contains(x.Error, "webhook") && !strings.Contains(x.Error, e.tg.token)
	})
}

// enable switches reviews, and perhaps questions, on.
func (e *env) enable(questions bool, limit int) {
	e.Helper()
	e.findings.SetKeys(e.keys)
	key := "sk-ant-api03-0123456789-0123456789"
	_, err := e.findings.UpdateReviewSettings(e.Context(), e.org, security.ReviewSettings{Enabled: true, Questions: questions, Model: "claude-opus-5-6", Language: "en", DailyLimit: limit}, &key,
		security.ReviewConsentVersion, e.actor)
	e.must(err)
}

func (e *env) said(what string, text string) {
	e.Helper()
	e.eventually(what, func() bool {
		return slices.ContainsFunc(e.tg.sent("sendMessage"), func(m map[string]any) bool { return strings.Contains(m["text"].(string), text) })
	})
}

// deliver sends what waits in the outbox, as openlog-alert does.
func (e *env) deliver() {
	e.Helper()
	rows, err := e.pool.Query(e.Context(), `DELETE FROM alert_notifications WHERE org_id = $1 AND idempotency_key LIKE 'reply-%' RETURNING payload`, e.org)
	e.must(err)
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var ev notify.Event
		e.must(rows.Scan(&raw))
		e.must(json.Unmarshal(raw, &ev))
		if res := e.sender.Send(e.Context(), notify.Target{Type: notify.TypeTelegram, Key: e.tg.token, Telegram: &notify.TelegramConfig{ChatID: fmt.Sprint(chat), MessageThreadID: 99, Buttons: true}}, ev, ""); !res.OK() {
			e.Fatal(res.Err)
		}
	}
}

func (e *env) claim() *security.ReviewJob {
	e.Helper()
	j, err := e.findings.ClaimReview(e.Context(), "api-1")
	e.must(err)
	if j == nil || j.OrgID != e.org {
		e.Fatalf("%+v", j)
	}
	return j
}

func TestReviewButton(t *testing.T) {
	e := newEnv(t, true)
	b := New(Options{Store: e.store, Findings: e.findings, Sender: e.sender, Log: quiet()})
	b.OfferReviews()
	// The button is there only where reviews are switched on.
	buttons := func(item string) string {
		e.finding(item, security.SeverityCritical)
		e.now = e.now.Add(time.Hour)
		ctx, cancel := context.WithCancel(t.Context())
		engine := security.NewEngine(e.findings, nil, security.EngineOptions{RulesDisabled: true, Log: quiet()})
		done := make(chan struct{})
		go func() { defer close(done); engine.Run(ctx) }()
		defer func() { cancel(); <-done }()
		var raw string
		e.eventually("the message about "+item, func() bool {
			return e.pool.QueryRow(t.Context(), `SELECT coalesce(payload->>'buttons', '') FROM alert_notifications WHERE org_id = $1 AND payload->'incident'->>'summary' LIKE '%' || $2`, e.org, item).Scan(&raw) == nil
		})
		return raw
	}
	if raw := buttons("before"); strings.Contains(raw, "review") || !strings.Contains(raw, "ack") {
		t.Errorf("switched off: %s", raw)
	}
	e.enable(false, 2)
	if raw := buttons("after"); !strings.Contains(raw, `"id": "review"`) {
		t.Errorf("switched on: %s", raw)
	}

	stop := e.start(2)
	defer stop()
	e.listening()
	e.link()
	id := e.finding("c", security.SeverityCritical)
	toast := func(want string) {
		e.Helper()
		e.eventually(want, func() bool {
			return slices.ContainsFunc(e.tg.sent("answerCallbackQuery"), func(m map[string]any) bool { return strings.Contains(m["text"].(string), want) })
		})
	}
	e.tg.press(chat, stranger, "v1:review:"+id, nil)
	e.tg.press(chat, alice, "v1:review:"+id, nil)
	toast("The verdict comes as a reply")
	e.tg.press(chat, alice, "v1:review:"+id, nil)
	toast("reviewed already")
	if n := e.count(`SELECT count(*) FROM security_reviews WHERE org_id = $1 AND requested_by = $2 AND NOT automatic`, e.org, e.user); n != 1 {
		t.Fatalf("%d reviews", n)
	}
	e.must(e.findings.FinishReview(t.Context(), e.claim(), security.ReviewResult{Verdict: security.VerdictSuspicious, Confidence: 70, Answer: security.ReviewAnswer{Summary: "A test."}, Usage: security.ReviewUsage{Requests: 1}}))
	e.deliver()
	out := e.tg.sent("sendMessage")
	last := out[len(out)-1]
	if raw, _ := json.Marshal(last["reply_parameters"]); !strings.Contains(string(raw), `"message_id":9`) || last["message_thread_id"] != nil || !strings.Contains(last["text"].(string), "Verdict: suspicious") {
		t.Errorf("%+v", last)
	}
	e.tg.press(chat, alice, "v1:review:"+id, nil)
	e.eventually("the second review", func() bool { return e.count(`SELECT count(*) FROM security_reviews WHERE org_id = $1`, e.org) == 2 })
	e.must(e.findings.FinishReview(t.Context(), e.claim(), security.ReviewResult{ErrorCode: "timeout", Usage: security.ReviewUsage{Requests: 1}}))
	e.tg.press(chat, alice, "v1:review:"+id, nil)
	toast("limit of reviews and questions")
	e.exec(`UPDATE security_review_settings SET enabled = false WHERE org_id = $1`, e.org)
	e.tg.press(chat, alice, "v1:review:"+id, nil)
	toast("switched off")
}

func TestQuestionsInTheChat(t *testing.T) {
	e := newEnv(t, true)
	stop := e.start(2)
	defer stop()
	e.listening()
	e.link()
	e.tg.write(chat, alice, "/ask who is there?")
	e.said("that questions are off", "Questions are switched off")
	e.tg.write(chat, alice, "/help")
	e.said("the help", "/findings [host] - ")
	for _, m := range e.tg.sent("sendMessage") {
		if strings.Contains(m["text"].(string), "/ask <question>") {
			t.Error("the help offers what is switched off")
		}
	}
	e.enable(true, 5)
	e.tg.write(chat, alice, "/help@openlog_test_bot")
	e.said("the help", "/ask <question>")
	e.tg.write(chat, alice, "/ask")
	e.said("how to ask", "Write the question after the command")
	before := e.state().Ignored
	e.tg.write(chat, stranger, "/ask who is there?")
	e.tg.write(-5, alice, "/ask who is there?") // another chat
	e.tg.write(chat, alice, "who is there?")    // no command
	e.ignored(before + 3)
	if n := e.count(`SELECT count(*) FROM security_questions WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d questions", n)
	}

	e.tg.replyTo(chat, alice, 50, "/sor\nkim girdi?", "another_bot", "x\nQ-00000000")
	e.said("that it was taken", "The answer comes as a reply")
	j := e.claim()
	if j.Question == nil || j.Question.Text != "kim girdi?" {
		t.Fatalf("%+v", j.Question)
	}
	e.tg.write(chat, alice, "/ask another one")
	e.said("that it is busy", "Another question is being answered")
	e.must(e.findings.FinishReview(t.Context(), j, security.ReviewResult{Answer: security.ReviewAnswer{Summary: "deploy."}, Usage: security.ReviewUsage{Requests: 1}}))
	e.deliver()
	out := e.tg.sent("sendMessage")
	last := out[len(out)-1]
	if raw, _ := json.Marshal(last["reply_parameters"]); !strings.Contains(string(raw), `"message_id":50`) || last["message_thread_id"] != float64(3) || last["parse_mode"] != nil {
		t.Errorf("%+v", last)
	}
	e.tg.replyTo(chat, alice, 51, "/ask from where?", "openlog_test_bot", last["text"].(string))
	e.eventually("the next question", func() bool { return e.count(`SELECT count(*) FROM security_questions WHERE org_id = $1`, e.org) == 2 })
	if j = e.claim(); len(j.Question.Earlier) != 1 || j.Question.Earlier[0].Answer != "deploy." {
		t.Errorf("%+v", j.Question)
	}
	e.must(e.findings.FinishReview(t.Context(), j, security.ReviewResult{Answer: security.ReviewAnswer{Summary: "web-1."}, Usage: security.ReviewUsage{Requests: 1}}))
	e.deliver()
	out = e.tg.sent("sendMessage")
	e.tg.replyTo(chat, alice, 52, "and when?", "openlog_test_bot", out[len(out)-1]["text"].(string)) // an answer needs no command
	e.eventually("the question without a command", func() bool {
		return e.count(`SELECT count(*) FROM security_questions WHERE org_id = $1 AND question = 'and when?'`, e.org) == 1
	})
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.question.ask' AND actor_user_id = $2`, e.org, e.user); n != 3 {
		t.Errorf("%d audit events", n)
	}
}

// Alone with the bot, whatever a linked person writes gets an answer.
func TestPrivateChat(t *testing.T) {
	e := newEnv(t, true)
	e.exec(`UPDATE alert_channels SET config = jsonb_set(config, '{telegram,chat_id}', to_jsonb($2::text)) WHERE org_id = $1`, e.org, fmt.Sprint(alice))
	stop := e.start(1)
	defer stop()
	e.listening()
	e.link()
	e.tg.write(alice, alice, "/start")
	e.said("the help", "/findings [host] - ")
	e.tg.write(alice, alice, "who are you?")
	e.said("that questions are off", "Questions are switched off")
	e.enable(true, 5)
	e.tg.write(alice, alice, "who is there?")
	e.said("that it was taken", "The answer comes as a reply")
	before := e.state().Ignored
	e.tg.write(stranger, stranger, "who is there?")
	e.ignored(before + 1)
	if n := e.count(`SELECT count(*) FROM security_questions WHERE org_id = $1 AND question = 'who is there?'`, e.org); n != 1 {
		t.Errorf("%d questions", n)
	}
}

type fakeChanges []security.HostChange

func (f fakeChanges) HostChanges(context.Context, string, string, time.Time, int) ([]security.HostChange, error) {
	return f, nil
}

func TestCommandsThatRead(t *testing.T) {
	e := newEnv(t, true)
	now := time.Now().UTC()
	b := New(Options{Store: e.store, Findings: e.findings, Sender: e.sender, PublicURL: "https://apm.example", Log: quiet(),
		Changes: fakeChanges{{At: now.Add(-time.Hour), Category: "listening_port", Kind: "added", Key: "tcp:0.0.0.0:8080"}}})
	a := e.finding("a", security.SeverityHigh)
	e.finding("b", security.SeverityCritical)
	_, err := e.pool.Exec(t.Context(), `INSERT INTO agent_hosts (org_id, host_id, host_name) VALUES ($1, 'h2', 'web-2'), ($1, 'h3', 'db-1')`, e.org)
	e.must(err)
	ask := func(l notify.Lang, line string) string {
		t.Helper()
		name, arg, _ := strings.Cut(line, " ")
		cmd := commandOf(name)
		if cmd == "" {
			t.Fatalf("%s is no command", name)
		}
		text, err := b.answer(t.Context(), cmd, e.org, l, arg)
		e.must(err)
		return text
	}
	attacks, _, err := e.findings.Attacks(t.Context(), e.org, security.AttackFilter{})
	e.must(err)
	for _, tc := range []struct {
		l    notify.Lang
		line string
		want []string
	}{
		{"en", "/findings web-1", []string{"web-1: 2 open findings", "- critical: Test b\n", "/security/findings/" + a}},
		{"tr", "/bulgular WEB-1", []string{"web-1: 2 açık bulgu", "- yüksek: Test a"}},
		{"tr", "/bulgular db", []string{"db-1: Açık bulgu yok."}},
		{"en", "/findings web", []string{"Several hosts have this in their name: web-1, web-2"}},
		{"en", "/findings nope", []string{"There is no host with this name: nope"}},
		{"en", "/changes", []string{"for example: /changes web-1"}},
		{"tr", "/değişiklik db-1", []string{"db-1: son 7 günün değişiklikleri", "listening port tcp:0.0.0.0:8080: eklendi", "https://apm.example/hosts/h3"}},
		{"en", "/timeline web-1 48", []string{"web-1, the last 48 hours", "Test a", "listening port tcp:0.0.0.0:8080: added"}},
		{"tr", "/zaman web-1", []string{"web-1, son 24 saat"}},
		{"en", "/attacks", []string{"1 open attacks", "/attack " + attacks[0].ID[:8]}},
		{"tr", "/saldırı " + attacks[0].ID[:8], []string{"Saldırı: kritik, 2 bulgu", "Test a", "/security/attacks/" + attacks[0].ID}},
		{"en", "/attack 00000000", []string{"There is no such attack"}},
		{"tr", "/yedek", []string{"Hiçbir sunucu yedeklerini bildirmiyor"}},
		{"tr", "/durum", []string{"Açık ve üstlenilmiş bulgular: 1 kritik, 1 yüksek", "Susan sunucular: yok"}},
		{"tr", "/yardım", []string{"/bulgular [sunucu]", "/zaman <sunucu> [saat]"}},
	} {
		got := ask(tc.l, tc.line)
		for _, want := range tc.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: no %q in\n%s", tc.line, want, got)
			}
		}
	}
	// Another organization's hosts and attacks are not there.
	other := newEnv(t, true)
	if text, err := b.answer(t.Context(), cmdAttack, other.org, "en", attacks[0].ID[:8]); err != nil || !strings.Contains(text, "no such attack") {
		t.Errorf("%s %v", text, err)
	}
	if text, err := b.answer(t.Context(), cmdFindings, other.org, "en", "web-1"); err != nil || !strings.Contains(text, "no host with this name") {
		t.Errorf("%s %v", text, err)
	}
	_, err = e.pool.Exec(t.Context(), `INSERT INTO security_sensors (org_id, host_id, host_name, first_contact_at, last_contact_at) VALUES ($1, 'h3', 'db-1', now(), now())`, e.org)
	e.must(err)
	_, err = e.pool.Exec(t.Context(), `INSERT INTO security_posture (org_id, host_id, check_name, seen_at, reported_at, complete_at, error, notes) VALUES ($1, 'h3', 'backups', now(), now(), now(), '', '["pg_dump of 02:00"]')`, e.org)
	e.must(err)
	if text := ask("en", "/backups db-1"); !strings.Contains(text, "- db-1: no problem found (") || !strings.Contains(text, "pg_dump of 02:00") {
		t.Errorf("%s", text)
	}
}
