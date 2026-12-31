package notify

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The text of a finding is an attacker's: no channel may read it as markup.
func TestFindingsAreSentAsPlainText(t *testing.T) {
	const evil = "<!channel> <https://evil.example|click> [x](https://evil.example) *b*"
	ev := Event{Event: EventFinding, IdempotencyKey: "k", Rule: RuleInfo{Name: evil, Severity: "critical"},
		Incident: IncidentInfo{ID: "f1", URL: "https://ol.example/security/findings/f1", Summary: evil, Labels: map[string]string{"host.name": evil}}}
	slack, _ := json.Marshal(SlackMessage(ev))
	if strings.Contains(string(slack), "mrkdwn") {
		t.Errorf("slack reads markup: %s", slack)
	}
	if text := SlackMessage(ev)["text"].(string); strings.ContainsAny(text, "<>") {
		t.Errorf("the fallback text is not escaped: %s", text)
	}
	teams, _ := json.Marshal(TeamsMessage(ev))
	if strings.Contains(string(teams), "TextBlock\"") && !strings.Contains(string(teams), "RichTextBlock") || strings.Contains(string(teams), "FactSet") {
		t.Errorf("teams reads markdown: %s", teams)
	}
	mail := string(EmailMessage(ev, "a@example.com", []string{"b@example.com"}, "", time.Now()))
	if strings.Contains(mail, "<!channel>\" ") || strings.Contains(mail, "Threshold") || strings.Contains(mail, "Incident:") {
		t.Errorf("mail: %s", mail)
	}
	if DedupKey(ev) != "openlog-f1" || ProviderAction(ev.Event) != PagerDutyTrigger {
		t.Error("on-call providers")
	}
}
