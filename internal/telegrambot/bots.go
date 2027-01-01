package telegrambot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/security"
)

const (
	leaseTTL = 90 * time.Second // longer than a poll with everything that can follow it
	longPoll = 25 * time.Second
	rescan   = 5 * time.Second
	// backlogAfter: a bot that nobody read for this long starts afresh. What was written or pressed in the meantime is thrown away unread.
	backlogAfter = 10 * time.Minute
	// commandTTL is how old a command may be and still be answered.
	commandTTL = 2 * time.Minute
	// conflictShown keeps the explanation on the screen: with two readers the errors come and go.
	conflictShown = 10 * time.Minute
	maxTries      = 5
)

// Options configure Bots.
type Options struct {
	Instance  string
	Store     *Store
	Findings  *security.Store
	Sender    *notify.Sender
	PublicURL string
	// Changes reads what changed on a host; nil = the answers leave it out.
	Changes    Changes
	Log        *slog.Logger
	Registerer prometheus.Registerer
	// LongPoll and Rescan are shorter in tests.
	LongPoll, Rescan time.Duration
}

// Press is a button somebody pressed who may.
type Press struct {
	OrgID string
	// Actor is the openlog user; the audit log names them.
	Actor security.Actor
	// Name is what the chat knows them by.
	Name string
	// Lang is the language of the chat.
	Lang notify.Lang
	// Target is what the button was made for, and not yet checked to belong to the organization.
	Target string
	// Message is the one with the button, for an answer that another process sends later (security.ReplyTo).
	Message security.ReplyTo
	// SentAt is when that message was sent; the last moment of it, because Telegram counts in seconds.
	SentAt time.Time
	// Reply writes a message under the one with the button. An action that takes longer than a moment returns first and replies later, on a
	// context of its own: updates are handled one after the other.
	Reply func(ctx context.Context, text string) error
}

// Done is what an action did.
type Done struct {
	// Toast is shown to the person for a moment.
	Toast string
	// Line is added to the message, for everybody in the chat; "" = the message stays as it is.
	Line string
	// Remove are the ids of buttons that have no use any more, with any target. The pressed button goes whenever there is a Line.
	Remove []string
}

// Action does what a button is for. security.ErrNotFound says that the target is not one of the organization's.
type Action func(ctx context.Context, p Press) (Done, error)

// Bots reads the bots of all channels that have buttons.
type Bots struct {
	o       Options
	actions map[string]Action
	updates *prometheus.CounterVec
}

// New creates the reader with the actions every message has.
func New(o Options) *Bots {
	if o.LongPoll <= 0 {
		o.LongPoll = longPoll
	}
	if o.Rescan <= 0 {
		o.Rescan = rescan
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	b := &Bots{o: o, actions: map[string]Action{}, updates: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_telegram_updates_total",
		Help: "Updates of Telegram bots with buttons by what became of them: done, ignored or failed."}, []string{"result"})}
	if o.Registerer != nil {
		o.Registerer.MustRegister(b.updates)
	}
	b.Handle(security.ButtonAcknowledge, b.acknowledge)
	b.Handle(security.ButtonAcknowledgeAttack, b.acknowledgeAttack)
	b.Handle(security.ButtonAcknowledgeMessage, b.acknowledgeMessage)
	return b
}

// Handle registers what the button with this id does (security.Store.AddMessageButton puts it under the messages). Call it before Run.
func (b *Bots) Handle(id string, a Action) { b.actions[id] = a }

// bot is a token and the channels that use it.
type bot struct {
	key, token string
	channels   []alert.Channel
}

func (b *Bots) load(ctx context.Context) (map[string]*bot, error) {
	list, err := b.o.Store.channels.TelegramButtonChannels(ctx, "")
	if err != nil {
		return nil, err
	}
	out := map[string]*bot{}
	for _, c := range list {
		sec, err := alert.DecryptSecrets(b.o.Store.keys, c.OrgID, c.ID, c.Secrets)
		if err != nil || sec["bot_token"] == "" || c.Config.Telegram == nil {
			continue // the settings page says so
		}
		k := botKey(sec["bot_token"])
		if out[k] == nil {
			out[k] = &bot{key: k, token: sec["bot_token"]}
		}
		out[k].channels = append(out[k].channels, c)
	}
	return out, nil
}

// Run reads until ctx is done. Any number of processes may run it: the database gives each bot to one.
func (b *Bots) Run(ctx context.Context) {
	type reader struct {
		stop context.CancelFunc
		done chan struct{}
	}
	running := map[string]reader{}
	for ctx.Err() == nil {
		want, err := b.load(ctx)
		if err != nil {
			if ctx.Err() == nil {
				b.o.Log.Warn("cannot load the Telegram channels with buttons", "err", err)
			}
		} else {
			for k, r := range running {
				select {
				case <-r.done:
					delete(running, k)
				default:
					if want[k] == nil { // switched off: the bot must not be read any longer
						r.stop()
					}
				}
			}
			for k, x := range want {
				if _, ok := running[k]; ok {
					continue
				}
				rctx, stop := context.WithCancel(ctx)
				r := reader{stop, make(chan struct{})}
				running[k] = r
				go func() { defer close(r.done); defer stop(); b.read(rctx, x.key, x.token) }()
			}
		}
		pause(ctx, b.o.Rescan)
	}
	for _, r := range running {
		r.stop()
		<-r.done
	}
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// read holds the lease of one bot and handles its updates. It returns when another process has the bot, or ctx is done.
func (b *Bots) read(ctx context.Context, key, token string) {
	s, log := b.o.Store, b.o.Log.With("bot", key[:12])
	offset, last, ok, err := s.claim(ctx, key, b.o.Instance, leaseTTL)
	if err != nil || !ok {
		if err != nil && ctx.Err() == nil {
			log.Warn("cannot claim a Telegram bot", "err", err)
		}
		return
	}
	defer func() {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.release(rctx, key, b.o.Instance); err != nil {
			log.Warn("cannot release a Telegram bot", "err", err)
		}
	}()
	api := b.o.Sender.TelegramBot(token)
	defer api.Close()

	var (
		me         string
		fresh      = last == nil || time.Since(*last) > backlogAfter
		failures   int
		conflict   string
		conflictAt time.Time
	)
	failed := func(res notify.Result) {
		failures++
		wait := min(time.Duration(failures)*5*time.Second, time.Minute)
		if res.StatusCode == http.StatusConflict {
			conflict, conflictAt, wait = res.Err.Error(), time.Now(), 30*time.Second
		}
		if ctx.Err() != nil {
			return
		}
		log.Warn("cannot read a Telegram bot", "err", res.Err)
		if err := s.polled(ctx, key, b.o.Instance, me, res.Err.Error(), false); err != nil {
			log.Warn("cannot record the state of a Telegram bot", "err", err)
		}
		pause(ctx, max(wait, min(res.RetryAfter, time.Minute)))
	}
	for ctx.Err() == nil {
		if _, _, ok, err := s.claim(ctx, key, b.o.Instance, leaseTTL); err != nil || !ok {
			return // started again by Run
		}
		if me == "" {
			u, res := api.Me(ctx)
			if !res.OK() {
				failed(res)
				continue
			}
			me = u.Username
		}
		if fresh {
			// The last update alone, which confirms all before it; then this one.
			list, res := api.Updates(ctx, -1, 0)
			if !res.OK() {
				failed(res)
				continue
			}
			offset = 0
			if len(list) > 0 {
				offset = list[len(list)-1].ID + 1
			}
			if ok, err := s.advance(ctx, key, b.o.Instance, offset, 0); err != nil || !ok {
				return
			}
			fresh = false
		}
		list, res := api.Updates(ctx, offset, b.o.LongPoll)
		if !res.OK() {
			failed(res)
			continue
		}
		failures = 0
		if time.Since(conflictAt) > conflictShown {
			conflict = ""
		}
		if err := s.polled(ctx, key, b.o.Instance, me, conflict, true); err != nil {
			return
		}
		if len(list) == 0 {
			continue
		}
		// As it is now: a channel can have lost its buttons while the poll waited.
		bots, err := b.load(ctx)
		if err != nil {
			pause(ctx, b.o.Rescan)
			continue
		}
		x := bots[key]
		if x == nil {
			return
		}
		for i := range list {
			u := &list[i]
			ignored, err := b.handleRetrying(ctx, api, me, x.channels, u, log)
			if ctx.Err() != nil {
				return // it comes again
			}
			result, n := "done", int64(0)
			if err != nil {
				result = "failed"
				log.Warn("a Telegram update was not handled", "update_id", u.ID, "err", err)
			} else if ignored {
				result, n = "ignored", 1
			}
			b.updates.WithLabelValues(result).Inc()
			offset = u.ID + 1
			if ok, err := s.advance(ctx, key, b.o.Instance, offset, n); err != nil || !ok {
				return
			}
		}
	}
}

// handleRetrying tries again while the database does not answer; handling an update twice changes nothing.
func (b *Bots) handleRetrying(ctx context.Context, api *notify.TelegramBot, me string, channels []alert.Channel, u *notify.TelegramUpdate, log *slog.Logger) (ignored bool, err error) {
	for try := range maxTries {
		if ignored, err = b.handle(ctx, api, me, channels, u); err == nil {
			return ignored, nil
		}
		log.Debug("handling a Telegram update failed", "update_id", u.ID, "try", try+1, "err", err)
		pause(ctx, time.Duration(try+1)*200*time.Millisecond)
	}
	return false, err
}

// inChat returns the channels that write to this chat.
func inChat(channels []alert.Channel, c notify.TelegramChat) []alert.Channel {
	var out []alert.Channel
	for _, x := range channels {
		id := x.Config.Telegram.ChatID
		if id == strconv.FormatInt(c.ID, 10) || (c.Username != "" && strings.EqualFold(id, "@"+c.Username)) {
			out = append(out, x)
		}
	}
	return out
}

// handle does what an update asks for. ignored: it was nobody's who may, or nothing openlog knows.
func (b *Bots) handle(ctx context.Context, api *notify.TelegramBot, me string, channels []alert.Channel, u *notify.TelegramUpdate) (ignored bool, err error) {
	if q := u.Callback; q != nil {
		if q.Message == nil || q.From.IsBot {
			return true, nil
		}
		id, target, ok := notify.ParseTelegramCallback(q.Data)
		action := b.actions[id]
		if !ok || action == nil {
			return true, nil
		}
		// Two organizations can write to one chat through one bot; the target says whose message it is.
		for _, c := range inChat(channels, q.Message.Chat) {
			actor, ok, err := b.o.Store.actor(ctx, c.OrgID, q.From.ID)
			if err != nil {
				return false, err
			}
			if !ok {
				continue
			}
			l, err := b.language(ctx, c)
			if err != nil {
				return false, err
			}
			done, err := action(ctx, Press{OrgID: c.OrgID, Lang: l, Actor: actor, Name: q.From.Name(), Target: target, SentAt: time.Unix(q.Message.Date+1, 0),
				Message: security.ReplyTo{ChannelID: c.ID, MessageID: q.Message.MessageID, ThreadID: q.Message.ThreadID}, Reply: func(ctx context.Context, text string) error {
					return api.Send(ctx, q.Message.Chat, q.Message.ThreadID, q.Message.MessageID, text).Err
				}})
			if errors.Is(err, security.ErrNotFound) {
				continue
			}
			if err != nil {
				return false, err
			}
			b.show(ctx, api, q.ID, q.Data, q.Message, done)
			return false, nil
		}
		return true, nil
	}
	m := u.Message
	if m == nil || m.From == nil || m.From.IsBot || time.Since(time.Unix(m.Date, 0)) > commandTTL {
		return true, nil
	}
	here := inChat(channels, m.Chat)
	answer := func(text string) {
		// An answer that does not arrive is asked for again by whoever waits for it.
		if res := api.Send(ctx, m.Chat, m.ThreadID, m.MessageID, text); !res.OK() {
			b.o.Log.Warn("cannot answer in Telegram", "err", res.Err)
		}
	}
	private := m.Chat.Type == "private"
	name, arg := strings.TrimSpace(m.Text), ""
	if name != "" && !strings.HasPrefix(name, "/") {
		// Alone with the bot, and in an answer to what Claude said, a question needs no command. Elsewhere people talk to each other.
		if private || follows(m, me) != "" {
			return b.ask(ctx, here, m, me, name, answer)
		}
		return true, nil
	}
	if i := strings.IndexAny(name, " \n\t"); i > 0 {
		name, arg = name[:i], strings.TrimSpace(name[i:])
	}
	name, to, addressed := strings.Cut(name, "@")
	if !strings.HasPrefix(name, "/") || (addressed && !strings.EqualFold(to, me)) {
		return true, nil
	}
	cmd := commandOf(name)
	if cmd == "" && private {
		cmd = cmdHelp // also "/start", which Telegram sends when a chat with a bot is opened
	}
	switch cmd {
	case cmdLink:
		if !private && len(here) == 0 {
			return true, nil
		}
		ids := make([]string, len(channels))
		for i := range channels {
			ids[i] = channels[i].ID
		}
		orgID, org, ok, err := b.o.Store.redeem(ctx, arg, ids, m.From.ID, m.From.Name())
		if err != nil || !ok {
			return !ok, err
		}
		l, err := b.o.Findings.MessageLanguage(ctx, orgID)
		if err != nil {
			return false, err
		}
		answer("[openlog] " + l.F("Linked. You can now use the buttons under the security findings of %s, and the commands in its chat. Send /help there to see them.", org))
		return false, nil
	case cmdAsk:
		return b.ask(ctx, here, m, me, arg, answer)
	case "":
	default:
		ignored = true
		for _, c := range here {
			if _, ok, err := b.o.Store.actor(ctx, c.OrgID, m.From.ID); err != nil {
				return false, err
			} else if !ok {
				continue
			}
			l, err := b.language(ctx, c)
			if err != nil {
				return false, err
			}
			text, err := b.answer(ctx, cmd, c.OrgID, l, arg)
			if err != nil {
				return false, err
			}
			answer(text)
			ignored = false
		}
		return ignored, nil
	}
	return true, nil
}

// language is that of the chat: the channel's own, or the organization's.
func (b *Bots) language(ctx context.Context, c alert.Channel) (notify.Lang, error) {
	if c.Config.Language != "" {
		return notify.Lang(c.Config.Language), nil
	}
	return b.o.Findings.MessageLanguage(ctx, c.OrgID)
}

// show tells the person, and the chat, what happened.
func (b *Bots) show(ctx context.Context, api *notify.TelegramBot, callbackID, data string, m *notify.TelegramIncoming, d Done) {
	if res := api.Answer(ctx, callbackID, d.Toast); !res.OK() {
		b.o.Log.Debug("cannot answer a pressed button", "err", res.Err)
	}
	if d.Line == "" {
		return
	}
	drop := []string{data}
	if m.Markup != nil {
		for _, row := range m.Markup.Rows {
			for _, k := range row {
				id, _, ok := notify.ParseTelegramCallback(k.Data)
				for _, r := range d.Remove {
					if ok && id == r {
						drop = append(drop, k.Data)
					}
				}
			}
		}
	}
	text := m.Text
	if !strings.Contains(text, d.Line) {
		text += "\n\n" + d.Line
	}
	if res := api.Edit(ctx, m, text, m.Markup.Without(drop...)); !res.OK() {
		b.o.Log.Warn("cannot update a Telegram message", "err", res.Err)
	}
}

// ---- what the buttons do ----

const fromTelegram = "from Telegram"

func (b *Bots) acknowledge(ctx context.Context, p Press) (Done, error) {
	f, err := b.o.Findings.Get(ctx, p.OrgID, p.Target)
	if err != nil {
		return Done{}, err
	}
	changed, err := b.o.Findings.SetStatus(ctx, p.OrgID, []string{f.ID}, security.StatusAcknowledged, fromTelegram, p.Actor)
	if err != nil {
		return Done{}, err
	}
	if len(changed) == 0 {
		return Done{Toast: p.Lang.F("Nothing to do: this finding is %s", statusName(p.Lang, f.Status)), Line: "✓ " + p.Lang.F("Already %s: %s", statusName(p.Lang, f.Status), clip(security.RuleTitle(p.Lang, f), 100))}, nil
	}
	return Done{Toast: p.Lang.T("Acknowledged"), Line: "✓ " + p.Lang.F("%s acknowledged: %s", p.Name, clip(security.RuleTitle(p.Lang, f), 100))}, nil
}

var acknowledgeButtons = []string{security.ButtonAcknowledge, security.ButtonAcknowledgeAttack, security.ButtonAcknowledgeMessage}

func statusName(l notify.Lang, status string) string {
	switch status {
	case security.StatusOpen:
		return l.T("open")
	case security.StatusAcknowledged:
		return l.T("acknowledged")
	case security.StatusAccepted:
		return l.T("accepted")
	case security.StatusResolved:
		return l.T("resolved")
	}
	return status
}

func acknowledged(p Press, n int, attack bool) Done {
	none, some := "No open finding is left of this message", "%s acknowledged %d findings of this message"
	if attack {
		some = "%s acknowledged %d findings of this attack"
	}
	if n == 0 {
		return Done{Toast: p.Lang.T("Nothing to do: no open finding is left"), Line: "✓ " + p.Lang.T(none), Remove: acknowledgeButtons}
	}
	return Done{Toast: p.Lang.F("%d acknowledged", n), Line: "✓ " + p.Lang.F(some, p.Name, n), Remove: acknowledgeButtons}
}

func (b *Bots) acknowledgeAttack(ctx context.Context, p Press) (Done, error) {
	changed, err := b.o.Findings.SetAttackStatus(ctx, p.OrgID, p.Target, security.StatusAcknowledged, fromTelegram, p.SentAt, p.Actor)
	return acknowledged(p, len(changed), true), err
}

func (b *Bots) acknowledgeMessage(ctx context.Context, p Press) (Done, error) {
	ids, err := b.o.Findings.NotifiedFindings(ctx, p.OrgID, p.Target)
	if err != nil {
		return Done{}, err
	}
	if len(ids) == 0 {
		return Done{}, security.ErrNotFound
	}
	changed, err := b.o.Findings.SetStatus(ctx, p.OrgID, ids, security.StatusAcknowledged, fromTelegram, p.Actor)
	return acknowledged(p, len(changed), false), err
}

// ---- commands ----

const (
	maxListed = 10
	maxSilent = 20
)

// statusText answers /status.
func (b *Bots) statusText(ctx context.Context, orgID string, l notify.Lang) (string, error) {
	sum, err := b.o.Findings.Summary(ctx, orgID)
	if err != nil {
		return "", err
	}
	parts := []string{}
	for _, sev := range security.Severities {
		if n := sum.BySeverity[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, l.Severity(sev)))
		}
	}
	lines := []string{"[openlog] " + l.F("Open and acknowledged findings: %s", first(strings.Join(parts, ", "), l.T("none")))}
	if sum.Overdue > 0 {
		lines = append(lines, l.F("Past their fix target: %d", sum.Overdue))
	}
	for _, x := range []struct{ rule, text string }{{security.RuleHostSilent, l.T("Silent hosts")}, {security.RuleSensorSilent, l.T("Silent security sensors")}} {
		silent, total, err := b.o.Findings.List(ctx, orgID, security.Filter{Statuses: []string{security.StatusOpen, security.StatusAcknowledged}, RuleID: x.rule, Sort: "subject", Asc: true, Limit: maxSilent})
		if err != nil {
			return "", err
		}
		names := make([]string, len(silent))
		for i, f := range silent {
			names[i] = clip(first(f.Subject.Name, f.Subject.ID), 80)
		}
		text := x.text + ": " + l.T("none")
		if total > 0 {
			text = fmt.Sprintf("%s: %d (%s)", x.text, total, strings.Join(names, ", "))
			if total > len(names) {
				text = strings.TrimSuffix(text, ")") + ", …)"
			}
		}
		lines = append(lines, text)
	}
	return strings.Join(lines, "\n"), nil
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
