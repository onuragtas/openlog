package security

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// Questions that people ask in the chat of a Telegram channel (docs/contracts/security-review.md §10, D-177). They are answered like a
// review is made: by the same process, with tools that only read, under the same key, consent and daily limit. The process that reads the bot
// and the one that answers are different ones; the question waits in the database and the answer goes through the outbox.

const (
	maxQuestion = 1000
	minQuestion = 3
	// maxEarlier is how many questions before this one are given as context.
	maxEarlier = 3
	refLength  = 8
)

// Errors of a question.
var (
	ErrQuestionsOff   = errors.New("questions from Telegram are switched off; an admin can switch them on in Security > Settings")
	ErrQuestionActive = errors.New("another question is being answered")
)

// ReplyTo is the Telegram message somebody waits under.
type ReplyTo struct {
	ChannelID string
	MessageID int64
	ThreadID  int64
}

// Exchange is a question with its answer.
type Exchange struct {
	Question string
	Answer   string
}

// QuestionJob is the part of a ReviewJob that only a question has.
type QuestionJob struct {
	Text string
	// Earlier are the questions this one follows, the oldest first.
	Earlier []Exchange
}

// QuestionRef names a question in a chat, so that a reply to its answer can say what it follows.
func QuestionRef(id string) string { return "Q-" + id[:refLength] }

var questionRef = regexp.MustCompile(`\bQ-([0-9a-f]{8})$`)

// ParseQuestionRef finds the name at the end of an answer; "" = there is none.
func ParseQuestionRef(text string) string {
	m := questionRef.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return ""
	}
	return m[1]
}

// QuestionsActive reports whether questions of an organization are answered.
func (x *ReviewSettings) QuestionsActive() bool { return x.Active() && x.Questions }

// AskQuestion queues a question; the answer is sent under the message it was asked in. follows is the name of the question it follows, or "". The
// caller has made sure that the actor may change findings of this organization: an answer costs the organization money. Asking again from the same
// message changes nothing.
func (s *Store) AskQuestion(ctx context.Context, orgID, text, follows string, to ReplyTo, a Actor) error {
	if text = oneLine(Mask(text), len(text)+maxQuestion); len([]rune(text)) < minQuestion {
		return invalid("question", "write the question after the command")
	}
	if len([]rune(text)) > maxQuestion {
		return invalid("question", "at most %d characters", maxQuestion)
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		set, err := s.readReviewSettings(orgID, tx.QueryRow(ctx, reviewSettingsSelect+` FOR UPDATE OF x`, orgID))
		switch {
		case err != nil:
			return err
		case !set.QuestionsActive():
			return ErrQuestionsOff
		case set.keyUnreadable():
			return ErrReviewKeyUnread
		}
		var asked, active bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_questions WHERE org_id = $1 AND reply_channel_id = $2 AND reply_message_id = $3),
			EXISTS (SELECT 1 FROM security_questions WHERE org_id = $1 AND status IN ('queued', 'running'))`, orgID, to.ChannelID, to.MessageID).Scan(&asked, &active); err != nil {
			return err
		}
		if asked {
			return nil
		}
		if active {
			return ErrQuestionActive
		}
		if err := s.reviewerReady(ctx, tx, set, now); err != nil {
			return err
		}
		used, err := reviewsUsed(ctx, tx, orgID, now)
		if err != nil {
			return err
		}
		if used >= set.DailyLimit {
			return ErrReviewLimit
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO security_questions (org_id, reply_channel_id, reply_message_id, reply_thread_id, asked_by, asked_at, question, model, language, provider, parent_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $11, (SELECT p.id FROM security_questions p WHERE $10 <> '' AND p.org_id = $1 AND p.reply_channel_id = $2 AND p.status = 'done'
				AND starts_with(p.id::text, $10) ORDER BY p.asked_at DESC LIMIT 1)) RETURNING id::text`,
			orgID, to.ChannelID, to.MessageID, to.ThreadID, nullID(a.UserID), now, text, set.jobModel(), set.Language, follows, set.Provider).Scan(&id); err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.question.ask", "security_question", id, map[string]any{"question": Clean(text, 500), "channel_id": to.ChannelID, "model": set.jobModel(), "provider": set.Provider})
		return tx.SendBatch(ctx, b).Close()
	})
}

// claimQuestion takes a question that waits; nil = none.
func (s *Store) claimQuestion(ctx context.Context, owner, provider string, now time.Time) (*ReviewJob, error) {
	j := &ReviewJob{Owner: owner, Provider: provider, StartedAt: now, Question: &QuestionJob{}}
	var parent string
	err := s.pool.QueryRow(ctx, `UPDATE security_questions r SET status = 'running', owner = $1, started_at = $2, lease_until = $3 FROM organizations o
		WHERE o.id = r.org_id AND r.id = (SELECT q.id FROM security_questions q JOIN organizations oq ON oq.id = q.org_id AND oq.deleted_at IS NULL WHERE q.status = 'queued' AND q.provider = $4
			ORDER BY q.asked_at LIMIT 1 FOR UPDATE OF q SKIP LOCKED)
		RETURNING r.id::text, r.org_id::text, o.tenant_id, r.model, r.language, r.question, coalesce(r.parent_id::text, '')`, owner, now, now.Add(reviewLease), provider).
		Scan(&j.ID, &j.OrgID, &j.TenantID, &j.Model, &j.Language, &j.Question.Text, &parent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil || parent == "" {
		return j, err
	}
	rows, err := s.pool.Query(ctx, `WITH RECURSIVE earlier AS (
			SELECT id, parent_id, question, answer, 1 AS n FROM security_questions WHERE org_id = $1 AND id = $2
			UNION ALL SELECT q.id, q.parent_id, q.question, q.answer, e.n + 1 FROM security_questions q JOIN earlier e ON q.id = e.parent_id WHERE q.org_id = $1 AND e.n < $3)
		SELECT question, coalesce(answer->>'summary', '') FROM earlier ORDER BY n DESC`, j.OrgID, parent, maxEarlier)
	if err != nil {
		return nil, err
	}
	j.Question.Earlier, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Exchange])
	return j, err
}

func (s *Store) finishQuestion(ctx context.Context, j *ReviewJob, r *ReviewResult) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		status := ReviewDone
		if r.ErrorCode != "" {
			status = ReviewFailed
		}
		var (
			channel *string
			to      ReplyTo
			org     string
		)
		err := tx.QueryRow(ctx, `UPDATE security_questions q SET status = $3, finished_at = $4, lease_until = NULL, model = CASE WHEN $5 <> '' THEN $5 ELSE q.model END, answer = $6,
			error_code = $7, error = $8, requests = $9, input_tokens = $10, cached_tokens = $11, output_tokens = $12 FROM organizations o
			WHERE q.id = $1 AND q.owner = $2 AND q.status = 'running' AND o.id = q.org_id RETURNING q.reply_channel_id::text, q.reply_message_id, q.reply_thread_id, o.name`,
			j.ID, j.Owner, status, now, r.Model, r.Answer, r.ErrorCode, Clean(Mask(r.Error), 1000), r.Usage.Requests, r.Usage.InputTokens, r.Usage.CachedTokens, r.Usage.OutputTokens).
			Scan(&channel, &to.MessageID, &to.ThreadID, &org)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLeaseLost
		}
		if err != nil || channel == nil {
			return err
		}
		to.ChannelID = *channel
		return s.reply(ctx, tx, j.OrgID, "question:"+j.ID, to, notify.Event{Event: notify.EventAnswer, Language: j.Language, Organization: notify.Org{Name: org}, Incident: notify.IncidentInfo{ID: j.ID,
			Summary: answerText(j.Language, r)}, Reply: &notify.Reply{Footer: wordsIn(j.Language).follow + " " + QuestionRef(j.ID)}})
	})
}

// replyReview sends the verdict, or why there is none, to whoever pressed the button.
func (s *Store) replyReview(ctx context.Context, tx pgx.Tx, j *ReviewJob, f *Finding, r *ReviewResult, checks int, to ReplyTo, orgName string) error {
	summary := oneLine(f.Title, 200) + "\n"
	if r.ErrorCode != "" {
		summary += failureText(j.Language, r.ErrorCode)
	} else {
		summary += reviewText(j.Language, r, checks)
	}
	return s.reply(ctx, tx, j.OrgID, "review:"+j.ID, to, notify.Event{Event: notify.EventReview, Language: j.Language, Organization: notify.Org{Name: orgName}, Rule: notify.RuleInfo{ID: f.RuleID, Name: RuleTitle(notify.Lang(j.Language), f)},
		Incident: notify.IncidentInfo{ID: f.ID, State: f.Status, URL: s.link("/security/findings/" + f.ID), Summary: summary}})
}

// reply queues an answer for a Telegram channel that is still there.
func (s *Store) reply(ctx context.Context, tx pgx.Tx, orgID, key string, to ReplyTo, ev notify.Event) error {
	c := alert.ChannelRef{ID: to.ChannelID, Type: notify.TypeTelegram, Enabled: true}
	var there bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM alert_channels WHERE org_id = $1 AND id = $2 AND enabled AND type = 'telegram')`, orgID, to.ChannelID).Scan(&there); err != nil || !there {
		return err
	}
	ev.Version, ev.Organization.ID = "1", orgID
	footer := ""
	if ev.Reply != nil {
		footer = ev.Reply.Footer
	}
	ev.Reply = &notify.Reply{MessageID: to.MessageID, ThreadID: to.ThreadID, Footer: footer}
	return alert.Enqueue(ctx, tx, []alert.Notification{newNotification(orgID, c, alert.KindFinding, "reply-"+key, ev)})
}

// answerText is what the chat reads: the answer, what is wrong with it, and what it rests on.
func answerText(language string, r *ReviewResult) string {
	if r.ErrorCode != "" {
		return failureText(language, r.ErrorCode)
	}
	w := wordsIn(language)
	lines := []string{r.Answer.Summary}
	for _, x := range r.Answer.Warnings {
		if text := w.warnings[x]; text != "" {
			lines = append(lines, "⚠️ "+text)
		}
	}
	if len(r.Answer.Sources) > 0 {
		lines = append(lines, w.sources+" "+strings.Join(r.Answer.Sources, ", "))
	}
	return strings.Join(lines, "\n\n")
}

// ---- for the consoles ----

// Question is a question with its answer.
type Question struct {
	ID       string
	Text     string
	Follows  string // the id of the question before it
	Channel  string // name; "" when it was deleted
	Email    string
	AskedAt  time.Time
	Finished *time.Time
	Status   string
	Model    string
	Language string
	Answer   ReviewAnswer
	ErrCode  string
	Error    string
	Checks   int
	Usage    ReviewUsage
	Steps    []ReviewStep // ViewQuestion only
}

const questionSelect = `SELECT q.id::text, q.question, coalesce(q.parent_id::text, ''), coalesce(c.name, ''), coalesce(u.email, ''), q.asked_at, q.finished_at, q.status, q.model, q.language, q.answer,
	q.error_code, q.error, q.checks, q.requests, q.input_tokens, q.cached_tokens, q.output_tokens
	FROM security_questions q LEFT JOIN users u ON u.id = q.asked_by LEFT JOIN alert_channels c ON c.id = q.reply_channel_id`

func scanQuestion(row pgx.CollectableRow) (Question, error) {
	var x Question
	err := row.Scan(&x.ID, &x.Text, &x.Follows, &x.Channel, &x.Email, &x.AskedAt, &x.Finished, &x.Status, &x.Model, &x.Language, &x.Answer, &x.ErrCode, &x.Error, &x.Checks,
		&x.Usage.Requests, &x.Usage.InputTokens, &x.Usage.CachedTokens, &x.Usage.OutputTokens)
	return x, err
}

// Questions lists the questions of the last 90 days, newest first, without what was sent.
func (s *Store) Questions(ctx context.Context, orgID string, limit, offset int) ([]Question, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_questions WHERE org_id = $1`, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, questionSelect+` WHERE q.org_id = $1 ORDER BY q.asked_at DESC, q.id LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanQuestion)
	if out == nil {
		out = []Question{}
	}
	return out, total, err
}

// ViewQuestion returns one question with what was sent for it. Who reads it is recorded.
func (s *Store) ViewQuestion(ctx context.Context, orgID, id string, a Actor) (*Question, error) {
	rows, err := s.pool.Query(ctx, questionSelect+` WHERE q.org_id = $1 AND q.id::text = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	x, err := pgx.CollectExactlyOneRow(rows, scanQuestion)
	if err != nil {
		return nil, mapErr(err)
	}
	if rows, err = s.pool.Query(ctx, `SELECT n, tool, input, output, failed, at FROM security_question_steps WHERE org_id = $1 AND question_id = $2 ORDER BY n`, orgID, x.ID); err != nil {
		return nil, err
	}
	if x.Steps, err = pgx.CollectRows(rows, scanStep); err != nil {
		return nil, err
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.question.view", "security_question", x.ID, nil)
	return &x, s.pool.SendBatch(ctx, b).Close()
}

func scanStep(row pgx.CollectableRow) (ReviewStep, error) {
	var st ReviewStep
	return st, row.Scan(&st.N, &st.Tool, &st.Input, &st.Output, &st.Failed, &st.At)
}
