package telegrambot

import (
	"context"
	"errors"
	"strings"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/security"
)

// Reviews in the chat (docs/contracts/security-review.md §10, D-177): a button that asks for a review of the finding, and questions. Both are only
// queued here. Another process works on them, and the answer comes back through the outbox as a reply, so nothing waits in this one.

// ButtonReview asks for a review with AI.
const ButtonReview = "review"

// OfferReviews puts the button under the findings of organizations that have reviews switched on. Call it before Run and before the engine runs.
func (b *Bots) OfferReviews() {
	b.o.Findings.AddMessageButton(security.MessageButton{ID: ButtonReview, Label: "Review with AI", On: func(ctx context.Context, orgID string) (bool, error) {
		set, err := b.o.Findings.ReviewSettings(ctx, orgID)
		return err == nil && set.Usable(), err
	}})
	b.Handle(ButtonReview, b.review)
}

func (b *Bots) review(ctx context.Context, p Press) (Done, error) {
	f, err := b.o.Findings.Get(ctx, p.OrgID, p.Target)
	if err != nil {
		return Done{}, err
	}
	if err := b.o.Findings.RequestReviewFrom(ctx, p.OrgID, f.ID, p.Actor, &p.Message); err != nil {
		if text := refusal(p.Lang, err); text != "" {
			return Done{Toast: text}, nil
		}
		return Done{}, err
	}
	return Done{Toast: p.Lang.T("The review was asked for. The verdict comes as a reply"), Line: "🔎 " + p.Lang.F("%s asked for a review with AI: %s", p.Name, clip(security.RuleTitle(p.Lang, f), 100))}, nil
}

// refusal explains why nothing was asked; "" = the error is not one of these.
func refusal(l notify.Lang, err error) string {
	var invalid *security.ValidationError
	switch {
	case errors.Is(err, security.ErrReviewsOff):
		return l.T("Reviews with AI are switched off (Security > Settings)")
	case errors.Is(err, security.ErrQuestionsOff):
		return l.T("Questions are switched off. An admin can switch them on in Security > Settings")
	case errors.Is(err, security.ErrReviewActive):
		return l.T("This finding is being reviewed already")
	case errors.Is(err, security.ErrQuestionActive):
		return l.T("Another question is being answered. Ask again when its answer is there")
	case errors.Is(err, security.ErrReviewLimit):
		return l.T("The limit of reviews and questions in 24 hours is reached")
	case errors.Is(err, security.ErrNoReviewer):
		return l.T("No reviewer is connected, so nobody could answer. Security > Settings says what to do")
	case errors.Is(err, security.ErrReviewerNotReady):
		return l.T("The reviewer cannot work yet. Security > Settings says what is missing")
	case errors.Is(err, security.ErrReviewKeyUnread):
		return l.T("The Anthropic API key cannot be read. Enter it again in Security > Settings")
	case errors.As(err, &invalid):
		return l.T("Write the question after the command, in at most 1000 characters. For example: /ask who logged in to web-1 last night?")
	}
	return ""
}

// follows is the question whose answer this message answers; "" = none.
func follows(m *notify.TelegramIncoming, me string) string {
	if r := m.ReplyTo; r != nil && r.From != nil && r.From.IsBot && strings.EqualFold(r.From.Username, me) {
		return security.ParseQuestionRef(r.Text)
	}
	return ""
}

// ask queues a question of a linked person in the chat of a channel. In a chat of two organizations it is for the first that answers questions: one
// question costs money once.
func (b *Bots) ask(ctx context.Context, here []alert.Channel, m *notify.TelegramIncoming, me, question string, answer func(string)) (ignored bool, err error) {
	said := ""
	for _, c := range here {
		l, err := b.language(ctx, c)
		if err != nil {
			return false, err
		}
		actor, ok, err := b.o.Store.actor(ctx, c.OrgID, m.From.ID)
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		err = b.o.Findings.AskQuestion(ctx, c.OrgID, question, follows(m, me), security.ReplyTo{ChannelID: c.ID, MessageID: m.MessageID, ThreadID: m.ThreadID}, actor)
		if err == nil {
			answer("[openlog] " + l.T("Claude is looking. The answer comes as a reply."))
			return false, nil
		}
		text := refusal(l, err)
		if text == "" {
			return false, err
		}
		if said == "" || !errors.Is(err, security.ErrQuestionsOff) {
			said = text
		}
		if !errors.Is(err, security.ErrQuestionsOff) {
			break
		}
	}
	if said == "" {
		return true, nil
	}
	answer("[openlog] " + said + ".")
	return false, nil
}

// helpText says what a linked person can do in this chat.
func (b *Bots) helpText(ctx context.Context, orgID string, l notify.Lang) (string, error) {
	set, err := b.o.Findings.ReviewSettings(ctx, orgID)
	if err != nil {
		return "", err
	}
	lines := []string{"[openlog] " + l.T("In this chat you can:"), l.T("/status - open findings by severity, and silent hosts"), l.T("/findings [host] - the most severe open findings"),
		l.T("/attacks - open attacks; /attack <id> - what happened in one"), l.T("/timeline <host> [hours] - what was found and what changed on a host"), l.T("/changes <host> - what changed on a host in the last 7 days"),
		l.T("/backups [host] - whether the backups run")}
	if set.QuestionsActive() {
		lines = append(lines, l.T("/ask <question> - ask Claude about your hosts and findings, for example: /ask who logged in to web-1 last night? (/sor does the same)"),
			l.T("To go on, answer the message with the answer. In a private chat with this bot a question needs no command."))
	}
	under := l.T("Under a finding: Acknowledge")
	if set.Active() {
		under += ", " + l.T("Review with AI")
	}
	lines = append(lines, under, l.T("Nothing in this chat can change anything on a host."))
	return strings.Join(lines, "\n"), nil
}
