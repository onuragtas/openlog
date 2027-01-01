package notify

import (
	"fmt"
	"strings"
)

// Security findings as people read them (docs/contracts/security.md §6, D-174): what happened, where, by whom and with which address, so that
// the message is enough to decide what to do. Everything here is plain text from monitored hosts.

// Finding is what a message says about one finding. The webhook payload carries it as it is.
type Finding struct {
	ID       string `json:"id"`
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	// Subject is the host, or what else the finding is about, by name.
	Subject string `json:"subject"`
	URL     string `json:"url,omitempty"`
	// Facts are the lines of the message, the most telling first.
	Facts       []Fact            `json:"facts"`
	Context     map[string]string `json:"context"`
	FirstSeenAt string            `json:"first_seen_at"`
	LastSeenAt  string            `json:"last_seen_at"`
	Occurrences int64             `json:"occurrences"`
	Reopened    bool              `json:"reopened"`
}

// Fact is one line.
type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Attack is the group the findings of a message belong to.
type Attack struct {
	ID       string   `json:"id"`
	Severity string   `json:"severity"`
	Findings int      `json:"findings"`
	Hosts    []string `json:"hosts"`
	URL      string   `json:"url,omitempty"`
	// Added: the attack was told about before, and this message is what is new in it.
	Added bool `json:"added"`
	// Reason says why it is more severe than its findings, "" when it is not.
	Reason string `json:"reason,omitempty"`
}

// Button is something that can be done from a Telegram message. Label is shown; pressing it sends ID and Target back (TelegramCallback). A
// button with a URL opens that instead.
type Button struct {
	ID     string `json:"id,omitempty"`
	Label  string `json:"label"`
	Target string `json:"target,omitempty"`
	URL    string `json:"url,omitempty"`
	// Row groups buttons; those of one row stand side by side.
	Row int `json:"row,omitempty"`
}

const (
	maxMessageFindings = 10
	// maxBundledFacts are the facts shown of each finding when there are several.
	maxBundledFacts = 3
)

var severityMarks = map[string]string{"critical": "🔴", "high": "🟠", "medium": "🟡", "low": "🔵", "info": "⚪"}

func severityName(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// findingHead is the first line: how bad, where and how many, without the title, which follows.
func findingHead(ev Event) string {
	top := ev.Findings[0]
	where := ""
	if s := oneLine(top.Subject); s != "" {
		where = " on " + s
	}
	switch a := ev.Attack; {
	case a != nil && a.Added:
		return fmt.Sprintf("%s Added to an attack%s: %s, %d findings", severityMarks[a.Severity], where, a.Severity, a.Findings)
	case len(ev.Findings) > 1:
		return fmt.Sprintf("%s %d findings%s, the highest is %s", severityMarks[top.Severity], len(ev.Findings), where, top.Severity)
	}
	return severityMarks[top.Severity] + " " + severityName(top.Severity) + where
}

// findingBody is the rest of the text.
func findingBody(ev Event) string {
	var lines []string
	several := len(ev.Findings) > 1
	for i, f := range ev.Findings {
		if i == maxMessageFindings {
			lines = append(lines, "", fmt.Sprintf("and %d more", len(ev.Findings)-i))
			break
		}
		title := oneLine(f.Title)
		facts := f.Facts
		if several {
			title = fmt.Sprintf("%d. %s: %s", i+1, severityName(f.Severity), title)
			if i > 0 {
				title = "\n" + title
			}
			facts = facts[:min(len(facts), maxBundledFacts)]
		}
		lines = append(lines, title)
		if f.Reopened {
			lines = append(lines, "It was closed or accepted before and is open again.")
		}
		for _, x := range facts {
			if v := oneLine(x.Value); v != "" {
				lines = append(lines, x.Label+": "+v)
			}
		}
	}
	if a := ev.Attack; a != nil {
		text := fmt.Sprintf("Attack: %s, %d findings", a.Severity, a.Findings)
		if len(a.Hosts) > 1 {
			text += fmt.Sprintf(" on %d hosts", len(a.Hosts))
		}
		if a.Reason != "" {
			text += ". One step above its worst finding: " + a.Reason
		}
		lines = append(lines, "", text)
	}
	if ev.Note != "" {
		lines = append(lines, "", oneLine(ev.Note))
	}
	return strings.Join(lines, "\n")
}

// findingLinks are the lines at the end.
func findingLinks(ev Event) string {
	out := ""
	if a := ev.Attack; a != nil && a.URL != "" {
		out += "\nOpen attack: " + oneLine(a.URL)
	}
	if u := oneLine(ev.Incident.URL); u != "" && (ev.Attack == nil || !ev.Attack.Added) {
		out += "\n" + ev.openLabel() + ": " + u
	}
	return out
}

// findingSubject is the subject line of a mail. It names the finding, because a list of mails shows nothing else.
func findingSubject(ev Event) string {
	top := ev.Findings[0]
	head := severityName(top.Severity)
	if a := ev.Attack; a != nil && a.Added {
		head = "Added to an attack (" + a.Severity + ")"
	}
	if s := oneLine(top.Subject); s != "" {
		head += " on " + s
	}
	head += ": " + oneLine(top.Title)
	if n := len(ev.Findings) - 1; n > 0 {
		head += fmt.Sprintf(" and %d more", n)
	}
	return head
}
