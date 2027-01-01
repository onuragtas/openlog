package notify

import (
	"encoding/json"
	"strings"
	"testing"
)

// A model can repeat what an attacker wrote, so a review is sent like a finding: without markup, and under a name of its own.
func TestReviewsAreSentAsPlainText(t *testing.T) {
	ev := Event{Event: EventReview, Rule: RuleInfo{Name: "SSH login", Severity: "critical"}, Organization: Org{Name: "Acme"},
		Incident: IncidentInfo{ID: "f1", OpenedAt: "2027-01-01T22:55:03Z", Labels: map[string]string{"host.name": "web-1", "security.rule": "openlog.x"}, URL: "https://ol.example/security/findings/f1", Summary: "Verdict: suspicious\n<!channel> *b*\nTo do:\n- Ask deploy."}}
	slack, _ := json.Marshal(SlackMessage(ev))
	teams, _ := json.Marshal(TeamsMessage(ev))
	if strings.Contains(string(slack), "mrkdwn") || strings.Contains(string(teams), "FactSet") {
		t.Errorf("markup is read: %s %s", slack, teams)
	}
	text := TelegramText(ev)
	if !strings.HasPrefix(text, "🔎 [openlog] AI REVIEW: SSH login\nVerdict: suspicious\n") || !strings.Contains(text, "\n- Ask deploy.\n") || !strings.Contains(text, "Open finding: https://ol.example/") ||
		strings.Contains(text, "threshold") || !strings.Contains(text, "\nHost: web-1\n") || strings.Contains(text, "security.rule") || strings.Contains(text, "Opened") {
		t.Errorf("%s", text)
	}
}

func TestAnswersInTheChat(t *testing.T) {
	ev := Event{Event: EventAnswer, Incident: IncidentInfo{Summary: "Only deploy.\n- at\u202e 01:12\r\nx", URL: ""}, Reply: &Reply{MessageID: 5, ThreadID: 3, Footer: "Q-00000001"}}
	m := TelegramMessage(ev, &TelegramConfig{ChatID: "-100", MessageThreadID: 9, Buttons: true})
	if m["text"] != "🔎 [openlog] Only deploy.\n- at  01:12\nx\n\nQ-00000001" || m["message_thread_id"] != int64(3) || m["parse_mode"] != nil {
		t.Errorf("%q", m)
	}
	if r, _ := json.Marshal(m["reply_parameters"]); string(r) != `{"allow_sending_without_reply":true,"message_id":5}` {
		t.Errorf("%s", r)
	}
	ev.Reply.ThreadID, ev.Incident.Summary = 0, strings.Repeat("ü", 5000)
	m = TelegramMessage(ev, &TelegramConfig{ChatID: "-100", MessageThreadID: 9})
	if text := m["text"].(string); m["message_thread_id"] != nil || utf16Len(text) > telegramMaxText || !strings.HasSuffix(text, "\n\nQ-00000001") {
		t.Errorf("a long answer loses its name: %q", text[len(text)-100:])
	}
}
