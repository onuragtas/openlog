package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

// Telegram Bot API (docs/contracts/alerting.md §5.3). A channel without buttons only sends: what people write to its bot is never read. One
// with buttons is read by internal/telegrambot. The bot token is part of the request URL, so no error of this file may carry the URL or the
// token.

// telegramEndpoint is fixed: a configurable address would let a channel reach hosts of its author's choice.
const telegramEndpoint = "https://api.telegram.org"

const (
	// telegramMaxText is the sendMessage limit, which Telegram counts in UTF-16 code units.
	telegramMaxText = 4096
	// telegramMaxTail bounds the part that is kept when the text is cut.
	telegramMaxTail = 1024
	// telegramMaxRetryAfter is the longest wait taken from a 429: the outbox gives up after a day by default.
	telegramMaxRetryAfter = 24 * time.Hour
	// telegramMaxAnswer bounds an answer; one with a hundred updates is the largest.
	telegramMaxAnswer = 8 << 20
	telegramTruncated = "… [truncated: longer than Telegram's 4096-character limit]"
)

// TelegramConfig holds the non-secret settings of a telegram channel (the bot token is a secret).
type TelegramConfig struct {
	// ChatID is a numeric chat id (negative for groups and channels) or the @username of a public channel or group.
	ChatID string `json:"chat_id"`
	// MessageThreadID selects a topic of a forum group; 0 = the chat itself.
	MessageThreadID int64 `json:"message_thread_id,omitempty"`
	// Buttons puts buttons under findings. openlog then reads the updates of the bot.
	Buttons bool `json:"buttons,omitempty"`
}

// telegramResponse is the part of a Bot API answer that openlog reads.
type telegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter      int64 `json:"retry_after"`
		MigrateToChatID int64 `json:"migrate_to_chat_id"`
	} `json:"parameters"`
	Result json.RawMessage `json:"result"`
}

// oneLine replaces line breaks, control characters and text-direction overrides with spaces. Labels and summaries may
// come from a monitored host, which could otherwise add lines that look like openlog's own.
func oneLine(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, s))
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// truncateUTF16 cuts s to at most n UTF-16 code units without splitting a character.
func truncateUTF16(s string, n int) string {
	used := 0
	for i, r := range s {
		if used += utf16.RuneLen(r); used > n {
			return s[:i]
		}
	}
	return s
}

// TelegramText renders the plain-text message. A text over the limit is cut before the incident link and says so.
func TelegramText(ev Event) string {
	if len(ev.Findings) > 0 {
		body := "[openlog] " + findingHead(ev) + "\n" + findingBody(ev)
		if org := oneLine(ev.Organization.Name); org != "" {
			body += "\n\n" + ev.lang().T("Organization") + ": " + org
		}
		return boundTelegram(body, findingLinks(ev))
	}
	if ev.Reply != nil {
		return replyText(ev)
	}
	prefix, emoji := title(ev)
	// A chat can receive the messages of several systems through one bot, so each says who wrote it, as an e-mail's subject does.
	if ev.Event != EventSystem && ev.Event != EventSystemResolved { // those name openlog already
		prefix = "[openlog] " + prefix
	}
	head := fmt.Sprintf("%s %s: %s", emoji, prefix, oneLine(ev.Rule.Name))
	if ev.Event == EventTest {
		head = emoji + " " + ev.lang().T("openlog test notification")
	}
	summary := oneLine(summaryOrTest(ev))
	if ev.plain() {
		// The digest is a list. Its line breaks are openlog's own: titles are reduced to one line when a finding is stored.
		parts := strings.Split(ev.Incident.Summary, "\n")
		for i, p := range parts {
			parts[i] = oneLine(p)
		}
		summary = strings.Join(parts, "\n")
	}
	lines := []string{head, summary, ""}
	add := func(name, value string) {
		if value = oneLine(value); value != "" {
			lines = append(lines, ev.lang().T(name)+": "+value)
		}
	}
	add("Organization", ev.Organization.Name)
	switch ev.Event {
	case EventTest:
	case EventReview: // the finding's own message has the rest
		add("Host", ev.Incident.Labels["host.name"])
	default:
		add("Severity", ev.lang().Severity(ev.Rule.Severity))
		if !ev.plain() {
			add("Value", ev.lang().F("%s (threshold %s)", fmtFloat(ev.Incident.Value), fmtFloat(ev.Incident.Threshold)))
		}
		add("Opened", ev.Incident.OpenedAt)
		add("Acknowledged", derefString(ev.Incident.AcknowledgedAt))
		resolved := derefString(ev.Incident.ResolvedAt)
		if r := derefString(ev.Incident.ResolveReason); resolved != "" && r != "" {
			resolved += " (" + r + ")"
		}
		add("Resolved", resolved)
		add("Runbook", ev.Rule.RunbookURL)
		// Last, because labels are what makes a message long.
		add("Labels", sortedLabels(ev.Incident.Labels))
	}
	body, tail := strings.Join(lines, "\n"), ""
	if u := oneLine(ev.Incident.URL); u != "" {
		tail = "\n" + ev.lang().T("Incident") + ": " + u
		if ev.plain() {
			tail = "\n" + ev.openLabel() + ": " + u
		}
	}
	return boundTelegram(body, tail)
}

// replyText is an answer in the chat: who says it, and what. The lines are openlog's own; what stands in them was reduced to one line each
// when the answer was checked.
func replyText(ev Event) string {
	_, emoji := title(ev)
	lines := strings.Split(ev.Incident.Summary, "\n")
	for i, l := range lines {
		lines[i] = oneLine(l)
	}
	tail := ""
	if u := oneLine(ev.Incident.URL); u != "" {
		tail = "\n" + ev.openLabel() + ": " + u
	}
	if f := oneLine(ev.Reply.Footer); f != "" {
		tail += "\n\n" + f
	}
	return boundTelegram(emoji+" [openlog] "+strings.Join(lines, "\n"), tail)
}

// boundTelegram cuts a text that is too long before its links, and says so.
func boundTelegram(body, tail string) string {
	if utf16Len(body)+utf16Len(tail) <= telegramMaxText {
		return body + tail
	}
	if utf16Len(tail) > telegramMaxTail {
		body, tail = body+tail, ""
	}
	return truncateUTF16(body, telegramMaxText-utf16Len(telegramTruncated)-utf16Len(tail)) + telegramTruncated + tail
}

// TelegramMessage renders the sendMessage body. There is no parse_mode on purpose: text from a monitored host must not
// be read as formatting.
func TelegramMessage(ev Event, cfg *TelegramConfig) map[string]any {
	if cfg == nil {
		cfg = &TelegramConfig{}
	}
	m := map[string]any{
		"chat_id":              cfg.ChatID,
		"text":                 TelegramText(ev),
		"link_preview_options": map[string]any{"is_disabled": true},
	}
	if id, err := strconv.ParseInt(cfg.ChatID, 10, 64); err == nil {
		m["chat_id"] = id
	}
	if cfg.MessageThreadID != 0 {
		m["message_thread_id"] = cfg.MessageThreadID
	}
	if r := ev.Reply; r != nil {
		m["reply_parameters"] = map[string]any{"message_id": r.MessageID, "allow_sending_without_reply": true}
		if delete(m, "message_thread_id"); r.ThreadID != 0 { // the topic it was asked in
			m["message_thread_id"] = r.ThreadID
		}
	}
	if kb := TelegramKeyboard(ev.Buttons); cfg.Buttons && kb != nil {
		m["reply_markup"] = kb
	}
	return m
}

func (s *Sender) sendTelegram(ctx context.Context, t Target, ev Event) Result {
	res := s.postTelegram(ctx, t, ev)
	res.Err = redact(res.Err, t.Key)
	return res
}

func (s *Sender) postTelegram(ctx context.Context, t Target, ev Event) Result {
	msg := TelegramMessage(ev, t.Telegram)
	res := s.callTelegram(ctx, s.client, t.Key, "sendMessage", msg, nil)
	if _, buttons := msg["reply_markup"]; buttons && res.StatusCode == http.StatusBadRequest && strings.Contains(strings.ToLower(res.Err.Error()), "button") {
		// Telegram refuses a link it cannot open from outside, such as one to a name of the own network. The message matters more.
		delete(msg, "reply_markup")
		res = s.callTelegram(ctx, s.client, t.Key, "sendMessage", msg, nil)
	}
	return res
}

// callTelegram calls a method of the Bot API and decodes its result into out, when that is not nil.
func (s *Sender) callTelegram(ctx context.Context, client *http.Client, token, method string, payload, out any) Result {
	base := s.telegramURL
	if base == "" {
		base = telegramEndpoint
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return Result{Err: errors.New("invalid URL")} // err quotes the URL
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", s.opts.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return networkResult(scrubURL(err))
	}
	defer resp.Body.Close()
	var answer telegramResponse
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, telegramMaxAnswer)).Decode(&answer)
	res := classifyHTTP(resp, s.now())
	if res.OK() {
		// Something between openlog and Telegram (a proxy, a captive portal) can answer 200 without delivering.
		if decodeErr != nil || !answer.OK {
			res.Err, res.Retryable = fmt.Errorf("HTTP %d without a Telegram confirmation", resp.StatusCode), true
			return res
		}
		if out != nil {
			if err := json.Unmarshal(answer.Result, out); err != nil {
				res.Err = errors.New("Telegram answered something that openlog does not understand")
			}
		}
		return res
	}
	if answer.Parameters.RetryAfter > 0 && res.Retryable {
		res.RetryAfter = time.Duration(min(answer.Parameters.RetryAfter, int64(telegramMaxRetryAfter/time.Second))) * time.Second
	}
	res.Err = telegramError(res, answer)
	return res
}

// telegramError adds Telegram's description and what to do about it to the HTTP status.
func telegramError(res Result, out telegramResponse) error {
	msg := res.Err.Error()
	if d := truncate(oneLine(out.Description), 300); d != "" {
		msg += ": " + d
	}
	switch {
	case out.Parameters.MigrateToChatID != 0:
		msg += fmt.Sprintf(" (set the chat id to %d)", out.Parameters.MigrateToChatID)
	case res.StatusCode == http.StatusUnauthorized, res.StatusCode == http.StatusNotFound:
		msg += " (the bot token is wrong or was revoked)"
	case res.StatusCode == http.StatusForbidden:
		msg += " (the bot may not write to this chat: add it to the group or channel, or send it /start in a private chat)"
	case res.StatusCode == http.StatusBadRequest && strings.Contains(out.Description, "chat not found"):
		msg += " (check the chat id, and that the bot is a member of the chat)"
	}
	return errors.New(msg)
}

// redact removes secret from the text of err. An error without it is returned as is, so errors.Is keeps working.
func redact(err error, secret string) error {
	if err == nil || secret == "" || !strings.Contains(err.Error(), secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), secret, "•••"))
}
