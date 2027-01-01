package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// reviewWords are the few words of openlog's own around a review in a message, in the language of the review.
var reviewWords = map[string]struct {
	verdict, todo string
	verdicts      map[string]string
}{
	"en": {"Verdict: %s (confidence %d%%, checks made: %d)", "To do:", map[string]string{VerdictAttack: "attack", VerdictSuspicious: "suspicious",
		VerdictAuthorized: "likely authorized", VerdictFalsePositive: "false positive", VerdictUnclear: "unclear"}},
	"tr": {"Karar: %s (güven %%%d, yapılan kontrol: %d)", "Yapılacaklar:", map[string]string{VerdictAttack: "saldırı", VerdictSuspicious: "şüpheli",
		VerdictAuthorized: "muhtemelen yetkili işlem", VerdictFalsePositive: "yanlış alarm", VerdictUnclear: "belirsiz"}},
}

const (
	maxReviewSummary = 700
	maxReviewTodo    = 3
)

// reviewText is the body of the message: the verdict, two or three sentences, what to do.
func reviewText(language string, r *ReviewResult, checks int) string {
	w, ok := reviewWords[language]
	if !ok {
		w = reviewWords["en"]
	}
	lines := []string{fmt.Sprintf(w.verdict, w.verdicts[r.Verdict], r.Confidence, checks), oneLine(r.Answer.Summary, maxReviewSummary)}
	for i, t := range r.Answer.Todo {
		if i == 0 {
			lines = append(lines, w.todo)
		}
		if i < maxReviewTodo {
			lines = append(lines, "- "+oneLine(t, 300))
		}
	}
	return strings.Join(lines, "\n")
}

// announceReview sends the verdict of an automatic review as one message to the channels that got the finding. Who was not told about the
// finding is not told about its review either.
func (s *Store) announceReview(ctx context.Context, tx pgx.Tx, j *ReviewJob, f *Finding, r *ReviewResult, checks int, route *routing, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT DISTINCT c.id::text, c.type FROM alert_notifications n JOIN alert_channels c ON c.id = n.channel_id AND c.enabled
		WHERE n.org_id = $1 AND n.created_at >= $3 AND n.kind = 'finding' AND n.payload->>'event' = '`+notify.EventFinding+`' AND n.payload->'incident'->>'id' = $2`,
		j.OrgID, f.ID, f.OpenedAt.Add(-time.Minute))
	if err != nil {
		return err
	}
	channels, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (alert.ChannelRef, error) {
		c := alert.ChannelRef{Enabled: true}
		return c, row.Scan(&c.ID, &c.Type)
	})
	if err != nil {
		return err
	}
	n := notifiable{kind: f.Kind, severity: f.Severity, title: f.Title, subject: f.Subject, source: f.Source, ruleID: f.RuleID}
	labels := n.labels()
	labels["security.verdict"] = r.Verdict
	ev := notify.Event{Version: "1", Event: notify.EventReview, Organization: notify.Org{ID: j.OrgID, Name: route.orgName},
		Rule: notify.RuleInfo{ID: f.RuleID, Name: f.Title, Type: alert.TypeSecurityFinding, Severity: alertSeverity(f.Severity)},
		Incident: notify.IncidentInfo{ID: f.ID, State: f.Status, URL: s.link("/security/findings/" + f.ID), Summary: reviewText(j.Language, r, checks), Labels: labels,
			OpenedAt: f.OpenedAt.UTC().Format(time.RFC3339)}}
	var out []alert.Notification
	for _, c := range channels {
		if c.Type == notify.TypePagerDuty || c.Type == notify.TypeOpsgenie {
			continue // they only know "trigger", which would page somebody a second time
		}
		// The kind is the one of a finding: the outbox delivers both the same way. The event tells them apart.
		out = append(out, newNotification(j.OrgID, c, alert.KindFinding, "finding-review:"+j.ID+":"+c.ID, ev))
	}
	return alert.Enqueue(ctx, tx, out)
}
