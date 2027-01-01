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
type reviewWords struct {
	verdict, todo   string
	verdicts        map[string]string
	sources, follow string
	warnings        map[string]string
	failed          string
	failures        map[string]string // "" = any other
}

var reviewLanguages = map[string]reviewWords{
	"en": {verdict: "Verdict: %s (confidence %d%%, checks made: %d)", todo: "To do:", verdicts: map[string]string{VerdictAttack: "attack", VerdictSuspicious: "suspicious",
		VerdictAuthorized: "likely authorized", VerdictFalsePositive: "false positive", VerdictUnclear: "unclear"},
		sources: "Checked:", follow: "To go on, answer this message with /ask and the next question.",
		warnings: map[string]string{"unsupported_reasons": "Not everything here has a check behind it.", "instructions_in_data": "The data holds text that tries to instruct the AI. That can be part of an attack, so look yourself.",
			"missing_data": "Some data could not be read, so this may be incomplete.", "limit_reached": "There was more to look at than one question may."},
		failed: "There is no answer.", failures: map[string]string{ReviewErrSwitchedOff: "It was switched off in openlog.", ReviewErrKey: "The stored Anthropic API key cannot be read. Enter it again in Security > Settings.",
			ReviewErrInterrupted: "openlog was restarted while it ran. Ask again.", "auth": "Anthropic does not accept the API key.", "billing": "The Anthropic account has no credit.",
			"model": "The Anthropic account cannot use the chosen model.", "rate_limited": "Anthropic's rate limit was reached. Try again later.", "overloaded": "Anthropic has a problem at the moment. Try again later.",
			"refused": "A safety filter of Anthropic stopped the answer. Ask in other words.", "timeout": "It took too long.", "limit": "It needed more than one question may use. Ask about a shorter time or one host.",
			ReviewErrNoReviewer: "No reviewer took it. Security > Settings says what to do.", ReviewErrReviewerGone: "The reviewer stopped while it worked. Ask again.",
			ReviewErrReviewerBusy: "The server was too busy for an hour, so the reviewer did not start.",
			"signed_out":          "The tool of the reviewer is not signed in. Security > Settings has the command.", "tool_limit": "The tool of the reviewer has reached its usage limit. Try again later.",
			"tool_failed": "The tool of the reviewer failed. Its log on the server says why.", "invalid_answer": "The answer was not in the form that openlog asks for. Ask again.",
			"": "The console says why, under Security."}},
	"tr": {verdict: "Karar: %s (güven %%%d, yapılan kontrol: %d)", todo: "Yapılacaklar:", verdicts: map[string]string{VerdictAttack: "saldırı", VerdictSuspicious: "şüpheli",
		VerdictAuthorized: "muhtemelen yetkili işlem", VerdictFalsePositive: "yanlış alarm", VerdictUnclear: "belirsiz"},
		sources: "Bakılan:", follow: "Devam etmek için bu mesajı /sor ve yeni soruyla yanıtla.",
		warnings: map[string]string{"unsupported_reasons": "Buradaki her şeyin dayandığı bir kontrol yok.", "instructions_in_data": "Veride AI'a talimat vermeye çalışan bir metin var. Bu saldırının parçası olabilir, kendin de bak.",
			"missing_data": "Bazı veriler okunamadı, cevap eksik olabilir.", "limit_reached": "Bakılacak şey, bir sorunun izin verdiğinden fazlaydı."},
		failed: "Cevap yok.", failures: map[string]string{ReviewErrSwitchedOff: "openlog'da kapatıldı.", ReviewErrKey: "Kayıtlı Anthropic API anahtarı okunamıyor. Güvenlik > Ayarlar'dan yeniden gir.",
			ReviewErrInterrupted: "Sürerken openlog yeniden başladı. Yeniden sor.", "auth": "Anthropic API anahtarını kabul etmiyor.", "billing": "Anthropic hesabında kredi yok.",
			"model": "Anthropic hesabı seçilen modeli kullanamıyor.", "rate_limited": "Anthropic'in hız sınırına ulaşıldı. Daha sonra yeniden dene.", "overloaded": "Anthropic'te şu anda sorun var. Daha sonra yeniden dene.",
			"refused": "Anthropic'in güvenlik filtresi cevabı durdurdu. Başka kelimelerle sor.", "timeout": "Çok uzun sürdü.", "limit": "Bir sorunun kullanabileceğinden fazlası gerekti. Daha kısa bir süreyi ya da tek bir host'u sor.",
			ReviewErrNoReviewer: "Hiçbir inceleyici işi almadı. Ne yapılacağı Güvenlik > Ayarlar'da yazıyor.", ReviewErrReviewerGone: "İnceleyici çalışırken durdu. Yeniden sor.",
			ReviewErrReviewerBusy: "Sunucu bir saat boyunca çok yoğundu, inceleyici başlamadı.",
			"signed_out":          "İnceleyicinin aracında oturum açılmamış. Komut Güvenlik > Ayarlar'da.", "tool_limit": "İnceleyicinin aracı kullanım sınırına ulaştı. Daha sonra yeniden dene.",
			"tool_failed": "İnceleyicinin aracı hata verdi. Nedeni sunucudaki logunda yazıyor.", "invalid_answer": "Cevap openlog'un istediği biçimde değildi. Yeniden sor.",
			"": "Nedeni konsolda, Güvenlik altında yazıyor."}},
}

func wordsIn(language string) reviewWords {
	if w, ok := reviewLanguages[language]; ok {
		return w
	}
	return reviewLanguages["en"]
}

func failureText(language, code string) string {
	w := wordsIn(language)
	why, ok := w.failures[code]
	if !ok {
		why = w.failures[""]
	}
	return w.failed + " " + why
}

const (
	maxReviewSummary = 700
	maxReviewTodo    = 3
)

// reviewText is the body of the message: the verdict, two or three sentences, what to do.
func reviewText(language string, r *ReviewResult, checks int) string {
	w := wordsIn(language)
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
		WHERE n.org_id = $1 AND n.created_at >= $3 AND n.kind = 'finding' AND n.payload->>'event' = '`+notify.EventFinding+`' AND (n.payload->'incident'->>'id' = $2
			OR n.payload->'findings' @> jsonb_build_array(jsonb_build_object('id', $2::text)))`,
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
	labels := f.labels()
	labels["security.verdict"] = r.Verdict
	ev := notify.Event{Version: "1", Event: notify.EventReview, Language: j.Language, Organization: notify.Org{ID: j.OrgID, Name: route.orgName},
		Rule: notify.RuleInfo{ID: f.RuleID, Name: RuleTitle(notify.Lang(j.Language), f), Type: alert.TypeSecurityFinding, Severity: alertSeverity(f.Severity)},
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
