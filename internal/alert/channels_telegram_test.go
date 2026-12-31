package alert

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

const telegramTestToken = "123456789:AAtestTOKENtestTOKENtestTOKENtest01"

func telegramInput(token, chat string, thread int64) ChannelInput {
	return ChannelInput{Name: "ops chat", Type: notify.TypeTelegram, Secrets: map[string]string{"bot_token": token},
		Config: ChannelConfig{Telegram: &notify.TelegramConfig{ChatID: chat, MessageThreadID: thread}}}
}

func TestPrepareTelegramChannel(t *testing.T) {
	for in, want := range map[string]string{"123456789": "123456789", " -1001234567890 ": "-1001234567890", "@ops_alerts": "@ops_alerts"} {
		p, err := PrepareChannel(telegramInput(" "+telegramTestToken+"\n", in, 7), nil, nil)
		if err != nil {
			t.Fatalf("chat %q: %v", in, err)
		}
		if p.Config.Telegram.ChatID != want || p.Config.Telegram.MessageThreadID != 7 {
			t.Errorf("chat %q: %+v", in, p.Config.Telegram)
		}
		if p.Secrets["bot_token"] != telegramTestToken || p.Hints["bot_token"] != "•••••••• (set)" {
			t.Errorf("token or its hint: %v", p.Hints)
		}
	}

	wrongType := telegramInput(telegramTestToken, "1", 0)
	wrongType.Type, wrongType.Secrets = notify.TypeSlack, map[string]string{"url": "https://hooks.slack.com/x"}
	withRecipients := telegramInput(telegramTestToken, "1", 0)
	withRecipients.Config.To = []string{"a@example.com"}
	noConfig := telegramInput(telegramTestToken, "1", 0)
	noConfig.Config.Telegram = nil
	withURL := telegramInput(telegramTestToken, "1", 0)
	withURL.Secrets["url"] = "http://127.0.0.1"
	for name, in := range map[string]ChannelInput{
		"no token":          telegramInput("", "1", 0),
		"short token":       telegramInput("123:abc", "1", 0),
		"path in the token": telegramInput(telegramTestToken+"/../../x", "1", 0),
		"query in a token":  telegramInput(telegramTestToken+"?x=1", "1", 0),
		"no chat":           telegramInput(telegramTestToken, " ", 0),
		"zero chat":         telegramInput(telegramTestToken, "0", 0),
		"chat link":         telegramInput(telegramTestToken, "https://t.me/ops", 0),
		"name without @":    telegramInput(telegramTestToken, "ops_alerts", 0),
		"negative topic":    telegramInput(telegramTestToken, "1", -1),
		"huge topic":        telegramInput(telegramTestToken, "1", 1<<40),
		"no config":         noConfig,
		"recipients":        withRecipients,
		"a url":             withURL,
		"on another type":   wrongType,
	} {
		_, err := PrepareChannel(in, nil, nil)
		if err == nil {
			t.Errorf("%s: accepted", name)
		} else if strings.Contains(err.Error(), "AAtest") {
			t.Errorf("%s: the error carries the token: %v", name, err)
		}
	}

	// An update without the token keeps the stored one.
	in := telegramInput("", "2", 0)
	p, err := PrepareChannel(in, &Channel{Type: notify.TypeTelegram}, map[string]string{"bot_token": telegramTestToken})
	if err != nil || p.Secrets["bot_token"] != telegramTestToken {
		t.Errorf("update: %v", err)
	}
}

func TestAcknowledgeReachesTelegram(t *testing.T) {
	r := &Rule{ID: "r-1", OrgID: "org-1"}
	inc := &Incident{ID: "inc-1", ChannelIDs: []string{"c-tg", "c-slack"}}
	got := ackNotifications(r, inc, map[string]string{"c-tg": notify.TypeTelegram, "c-slack": notify.TypeSlack}, "", func() string { return "n" })
	if len(got) != 1 || got[0].ChannelID != "c-tg" || got[0].Kind != KindAcknowledged {
		t.Errorf("notifications %+v", got)
	}
}

// The dispatcher with the real sender against a fake Bot API: the wait Telegram asks for is kept, and a wrong token
// ends the delivery with an error a person can act on and without the token.
func TestDispatchTelegram(t *testing.T) {
	status, body := http.StatusTooManyRequests, `{"ok":false,"description":"Too Many Requests: retry after 600","parameters":{"retry_after":600}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	sender := notify.NewSender(notify.Options{Timeout: 2 * time.Second})
	sender.SetTelegramEndpoint(srv.URL)

	kr := testKeyring(t)
	s := newMemOutbox()
	stored, _, err := EncryptSecrets(kr, "org-1", "ch-tg", map[string]string{"bot_token": telegramTestToken})
	if err != nil {
		t.Fatal(err)
	}
	ch := &Channel{ID: "ch-tg", OrgID: "org-1", Name: "ops chat", Type: notify.TypeTelegram, Enabled: true, Secrets: stored,
		Config: ChannelConfig{Telegram: &notify.TelegramConfig{ChatID: "-100123"}}}
	inc := &Incident{ID: "inc-1", OrgID: "org-1", RuleID: "rule-1", State: IncidentOpen}
	payload, _ := json.Marshal(notify.Event{Event: notify.EventOpened})
	d := newTestDispatcher(s, sender, kr, "a")
	now := s.clock()
	del := &Delivery{Notification: Notification{ID: "n-1", OrgID: "org-1", IncidentID: "inc-1", ChannelType: notify.TypeTelegram,
		Kind: KindOpened, Payload: payload, Attempts: 1, CreatedAt: now}, Channel: ch, Incident: inc}

	out := d.Process(context.Background(), del)
	if out.Status != StatusPending || out.NextAttemptAt.Before(now.Add(10*time.Minute)) {
		t.Errorf("429: %+v", out)
	}
	status, body = http.StatusUnauthorized, `{"ok":false,"description":"Unauthorized"}`
	out = d.Process(context.Background(), del)
	if out.Status != StatusFailed || !strings.Contains(out.Error, "bot token is wrong or was revoked") {
		t.Errorf("401: %+v", out)
	}
	if b, _ := json.Marshal(out); strings.Contains(string(b), "AAtest") {
		t.Errorf("the outcome carries the token: %s", b)
	}
}
