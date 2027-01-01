package notify

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// What openlog reads from a bot whose channel has buttons (docs/contracts/alerting.md §5.3, internal/telegrambot).

// callbackPrefix is the version of the data behind a button, so that a later one can tell old buttons apart.
const callbackPrefix = "v1:"

// maxCallbackData is Telegram's limit in bytes.
const maxCallbackData = 64

// TelegramCallback is what pressing a button sends back.
func (b Button) TelegramCallback() string { return callbackPrefix + b.ID + ":" + b.Target }

// ParseTelegramCallback takes it apart.
func ParseTelegramCallback(data string) (id, target string, ok bool) {
	rest, ok := strings.CutPrefix(data, callbackPrefix)
	if !ok {
		return "", "", false
	}
	id, target, ok = strings.Cut(rest, ":")
	return id, target, ok && id != "" && target != ""
}

// TelegramKeyboard is the reply_markup of a message; nil without a button that works.
func TelegramKeyboard(buttons []Button) *TelegramMarkup {
	var (
		kb  TelegramMarkup
		row = -1
	)
	for _, b := range buttons {
		k := TelegramKey{Text: truncate(oneLine(b.Label), 40)}
		if b.URL != "" {
			// Telegram refuses a message whose link it does not take for one on the internet.
			if u, err := url.Parse(b.URL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.Contains(u.Hostname(), ".") {
				continue
			}
			k.URL = b.URL
		} else if k.Data = b.TelegramCallback(); len(k.Data) > maxCallbackData {
			continue
		}
		if b.Row != row || len(kb.Rows) == 0 {
			kb.Rows, row = append(kb.Rows, nil), b.Row
		}
		last := len(kb.Rows) - 1
		kb.Rows[last] = append(kb.Rows[last], k)
	}
	if len(kb.Rows) == 0 {
		return nil
	}
	return &kb
}

// TelegramMarkup is an inline keyboard.
type TelegramMarkup struct {
	Rows [][]TelegramKey `json:"inline_keyboard"`
}

// TelegramKey is one key of it.
type TelegramKey struct {
	Text string `json:"text"`
	Data string `json:"callback_data,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Without returns the keyboard without the keys that send one of the data.
func (m *TelegramMarkup) Without(data ...string) *TelegramMarkup {
	out := &TelegramMarkup{Rows: [][]TelegramKey{}}
	if m == nil {
		return out
	}
	for _, row := range m.Rows {
		var keep []TelegramKey
		for _, k := range row {
			drop := false
			for _, d := range data {
				drop = drop || (k.Data != "" && k.Data == d)
			}
			if !drop {
				keep = append(keep, k)
			}
		}
		if len(keep) > 0 {
			out.Rows = append(out.Rows, keep)
		}
	}
	return out
}

// TelegramUser, TelegramChat, TelegramIncoming and TelegramUpdate are the parts of the Bot API's objects that openlog reads.
type TelegramUser struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Name is what to call them: a username, or else a name, which is not unique.
func (u *TelegramUser) Name() string {
	if u.Username != "" {
		return "@" + oneLine(u.Username)
	}
	return truncate(oneLine(u.FirstName+" "+u.LastName), 100)
}

type TelegramChat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Username string `json:"username"`
}

type TelegramIncoming struct {
	MessageID int64           `json:"message_id"`
	ThreadID  int64           `json:"message_thread_id"`
	Date      int64           `json:"date"`
	From      *TelegramUser   `json:"from"`
	Chat      TelegramChat    `json:"chat"`
	Text      string          `json:"text"`
	Markup    *TelegramMarkup `json:"reply_markup"`
	// ReplyTo is the message this one answers, without what that one answered.
	ReplyTo *TelegramIncoming `json:"reply_to_message"`
}

type TelegramUpdate struct {
	ID       int64             `json:"update_id"`
	Message  *TelegramIncoming `json:"message"`
	Callback *struct {
		ID      string            `json:"id"`
		From    TelegramUser      `json:"from"`
		Message *TelegramIncoming `json:"message"`
		Data    string            `json:"data"`
	} `json:"callback_query"`
}

// TelegramBot calls the Bot API for one bot, under the same egress rules as notifications.
type TelegramBot struct {
	s      *Sender
	token  string
	client *http.Client
}

// TelegramBot returns the bot of a token.
func (s *Sender) TelegramBot(token string) *TelegramBot {
	c := *s.client
	c.Timeout = 0 // the context bounds each call; a long poll takes longer than a delivery
	if tr, ok := c.Transport.(*http.Transport); ok {
		tr = tr.Clone()
		tr.ResponseHeaderTimeout = 0
		c.Transport = tr
	}
	return &TelegramBot{s: s, token: token, client: &c}
}

// Close drops idle connections.
func (b *TelegramBot) Close() { b.client.CloseIdleConnections() }

func (b *TelegramBot) call(ctx context.Context, timeout time.Duration, method string, payload, out any) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res := b.s.callTelegram(ctx, b.client, b.token, method, payload, out)
	res.Err = redact(res.Err, b.token)
	return res
}

const telegramCallTimeout = 15 * time.Second

// Me returns the bot itself.
func (b *TelegramBot) Me(ctx context.Context) (TelegramUser, Result) {
	var u TelegramUser
	return u, b.call(ctx, telegramCallTimeout, "getMe", map[string]any{}, &u)
}

// Updates waits up to wait for what people did since offset. Only messages and pressed buttons are asked for.
func (b *TelegramBot) Updates(ctx context.Context, offset int64, wait time.Duration) ([]TelegramUpdate, Result) {
	var out []TelegramUpdate
	res := b.call(ctx, wait+telegramCallTimeout, "getUpdates", map[string]any{"offset": offset, "timeout": int(wait / time.Second), "limit": 100,
		"allowed_updates": []string{"message", "callback_query"}}, &out)
	if res.StatusCode == http.StatusConflict {
		res.Err = errors.New(telegramConflict(res.Err.Error()))
	}
	return out, res
}

// telegramConflict explains why Telegram does not give openlog the updates of the bot.
func telegramConflict(text string) string {
	if strings.Contains(strings.ToLower(text), "webhook") {
		return "this bot sends its updates to a webhook, so openlog cannot read them and the buttons do nothing. Use a bot of its own for openlog, or remove the webhook (deleteWebhook)"
	}
	return "another program reads the updates of this bot, so some pressed buttons are lost. Use a bot of its own for openlog, or stop the other program"
}

// Send writes a message into a chat, as an answer to replyTo when that is not 0.
func (b *TelegramBot) Send(ctx context.Context, chat TelegramChat, thread, replyTo int64, text string) Result {
	m := map[string]any{"chat_id": chat.ID, "text": boundTelegram(text, ""), "link_preview_options": map[string]any{"is_disabled": true}}
	if thread != 0 {
		m["message_thread_id"] = thread
	}
	if replyTo != 0 {
		m["reply_parameters"] = map[string]any{"message_id": replyTo, "allow_sending_without_reply": true}
	}
	return b.call(ctx, telegramCallTimeout, "sendMessage", m, nil)
}

// Answer ends the waiting state of a pressed button and shows text for a moment.
func (b *TelegramBot) Answer(ctx context.Context, callbackID, text string) Result {
	return b.call(ctx, telegramCallTimeout, "answerCallbackQuery", map[string]any{"callback_query_id": callbackID, "text": truncate(oneLine(text), 190)}, nil)
}

// Edit replaces the text and the keyboard of a message of the bot.
func (b *TelegramBot) Edit(ctx context.Context, m *TelegramIncoming, text string, kb *TelegramMarkup) Result {
	return b.call(ctx, telegramCallTimeout, "editMessageText", map[string]any{"chat_id": m.Chat.ID, "message_id": m.MessageID, "text": boundTelegram(text, ""),
		"link_preview_options": map[string]any{"is_disabled": true}, "reply_markup": kb}, nil)
}
