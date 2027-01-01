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
		if text := refusal(err); text != "" {
			return Done{Toast: text}, nil
		}
		return Done{}, err
	}
	return Done{Toast: "The review was asked for. The verdict comes as a reply", Line: "🔎 " + p.Name + " asked for a review with AI: " + clip(f.Title, 100)}, nil
}

// refusal explains why nothing was asked; "" = the error is not one of these.
func refusal(err error) string {
	var invalid *security.ValidationError
	switch {
	case errors.Is(err, security.ErrReviewsOff):
		return "Reviews with AI are switched off (Security > Settings)"
	case errors.Is(err, security.ErrQuestionsOff):
		return "Questions are switched off. An admin can switch them on in Security > Settings"
	case errors.Is(err, security.ErrReviewActive):
		return "This finding is being reviewed already"
	case errors.Is(err, security.ErrQuestionActive):
		return "Another question is being answered. Ask again when its answer is there"
	case errors.Is(err, security.ErrReviewLimit):
		return "The limit of reviews and questions in 24 hours is reached"
	case errors.Is(err, security.ErrNoReviewer):
		return "No reviewer is connected, so nobody could answer. Security > Settings says what to do"
	case errors.Is(err, security.ErrReviewerNotReady):
		return "The reviewer cannot work yet. Security > Settings says what is missing"
	case errors.Is(err, security.ErrReviewKeyUnread):
		return "The Anthropic API key cannot be read. Enter it again in Security > Settings"
	case errors.As(err, &invalid):
		return "Write the question after the command, in at most 1000 characters. For example: /ask who logged in to web-1 last night?"
	}
	return ""
}

// ask queues a question of a linked person in the chat of a channel. In a chat of two organizations it is for the first that answers questions: one
// question costs money once.
func (b *Bots) ask(ctx context.Context, here []alert.Channel, m *notify.TelegramIncoming, me, question string, answer func(string)) (ignored bool, err error) {
	follows := ""
	if r := m.ReplyTo; r != nil && r.From != nil && r.From.IsBot && strings.EqualFold(r.From.Username, me) {
		follows = security.ParseQuestionRef(r.Text)
	}
	said := ""
	for _, c := range here {
		actor, ok, err := b.o.Store.actor(ctx, c.OrgID, m.From.ID)
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		err = b.o.Findings.AskQuestion(ctx, c.OrgID, question, follows, security.ReplyTo{ChannelID: c.ID, MessageID: m.MessageID, ThreadID: m.ThreadID}, actor)
		if err == nil {
			answer("[openlog] The question was passed on. The answer comes as a reply.")
			return false, nil
		}
		text := refusal(err)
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
func (b *Bots) helpText(ctx context.Context, orgID string) (string, error) {
	set, err := b.o.Findings.ReviewSettings(ctx, orgID)
	if err != nil {
		return "", err
	}
	lines := []string{"[openlog] In this chat you can:", "/status - open findings by severity, and silent hosts", "/findings - the most severe open findings"}
	if set.QuestionsActive() {
		lines = append(lines, "/ask <question> - ask the AI about your hosts and findings, for example: /ask who logged in to web-1 last night? (/sor does the same)",
			"To go on, answer the message with the answer and begin with /ask again.")
	}
	lines = append(lines, "Under a finding: Acknowledge")
	if set.Active() {
		lines[len(lines)-1] += ", Review with AI"
	}
	lines = append(lines, "Nothing in this chat can change anything on a host.")
	return strings.Join(lines, "\n"), nil
}
