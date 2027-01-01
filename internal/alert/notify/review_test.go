package notify

import (
	"encoding/json"
	"strings"
	"testing"
)

// A model can repeat what an attacker wrote, so a review is sent like a finding: without markup, and under a name of its own.
func TestReviewsAreSentAsPlainText(t *testing.T) {
	ev := Event{Event: EventReview, Rule: RuleInfo{Name: "SSH login", Severity: "critical"}, Organization: Org{Name: "Acme"},
		Incident: IncidentInfo{ID: "f1", URL: "https://ol.example/security/findings/f1", Summary: "Verdict: suspicious\n<!channel> *b*\nTo do:\n- Ask deploy."}}
	slack, _ := json.Marshal(SlackMessage(ev))
	teams, _ := json.Marshal(TeamsMessage(ev))
	if strings.Contains(string(slack), "mrkdwn") || strings.Contains(string(teams), "FactSet") {
		t.Errorf("markup is read: %s %s", slack, teams)
	}
	text := TelegramText(ev)
	if !strings.HasPrefix(text, "🔎 [openlog] AI REVIEW: SSH login\nVerdict: suspicious\n") || !strings.Contains(text, "\n- Ask deploy.\n") || !strings.Contains(text, "Open finding: https://ol.example/") ||
		strings.Contains(text, "threshold") {
		t.Errorf("%s", text)
	}
}
