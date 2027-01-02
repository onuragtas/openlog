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

func severityName(l Lang, s string) string { return l.Upper(l.Severity(s)) }

// findingHead is the first line: how bad, where and how many, without the title, which follows.
func findingHead(ev Event) string {
	l, top := ev.lang(), ev.Findings[0]
	where := oneLine(top.Subject)
	on := func(s string) string {
		if where == "" {
			return s
		}
		return l.F("%s on %s", s, where)
	}
	switch a := ev.Attack; {
	case a != nil && a.Added:
		return severityMarks[a.Severity] + " " + on(l.T("Added to an attack")) + l.F(": %s, %d findings", l.Severity(a.Severity), a.Findings)
	case len(ev.Findings) > 1:
		return severityMarks[top.Severity] + " " + on(l.F("%d findings", len(ev.Findings))) + l.F(", the highest is %s", l.Severity(top.Severity))
	}
	return severityMarks[top.Severity] + " " + on(severityName(l, top.Severity))
}

// FindingText is what a chat shows of a message about findings, without the links.
func FindingText(ev Event) string { return findingHead(ev) + "\n" + findingBody(ev) }

// findingBody is the rest of the text.
func findingBody(ev Event) string {
	var lines []string
	l := ev.lang()
	several := len(ev.Findings) > 1
	for i, f := range ev.Findings {
		if i == maxMessageFindings {
			lines = append(lines, "", l.F("and %d more", len(ev.Findings)-i))
			break
		}
		title := oneLine(f.Title)
		facts := f.Facts
		if several {
			title = fmt.Sprintf("%d. %s: %s", i+1, severityName(l, f.Severity), title)
			if i > 0 {
				title = "\n" + title
			}
			facts = facts[:min(len(facts), maxBundledFacts)]
		}
		lines = append(lines, title)
		if f.Reopened {
			lines = append(lines, l.T("It was closed or accepted before and is open again."))
		}
		for _, x := range facts {
			if v := oneLine(x.Value); v != "" {
				lines = append(lines, x.Label+": "+v)
			}
		}
	}
	if a := ev.Attack; a != nil {
		text := l.F("Attack: %s, %d findings", l.Severity(a.Severity), a.Findings)
		if len(a.Hosts) > 1 {
			text = l.F("%s on %d hosts", text, len(a.Hosts))
		}
		if a.Reason != "" {
			text += l.F(". More severe than its worst finding: %s", a.Reason)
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
		out += "\n" + ev.lang().T("Open attack") + ": " + oneLine(a.URL)
	}
	if u := oneLine(ev.Incident.URL); u != "" && (ev.Attack == nil || !ev.Attack.Added) {
		out += "\n" + ev.openLabel() + ": " + u
	}
	return out
}

// findingSubject is the subject line of a mail. It names the finding, because a list of mails shows nothing else.
func findingSubject(ev Event) string {
	l, top := ev.lang(), ev.Findings[0]
	head := severityName(l, top.Severity)
	if a := ev.Attack; a != nil && a.Added {
		head = l.T("Added to an attack") + " (" + l.Severity(a.Severity) + ")"
	}
	if s := oneLine(top.Subject); s != "" {
		head = l.F("%s on %s", head, s)
	}
	head += ": " + oneLine(top.Title)
	if n := len(ev.Findings) - 1; n > 0 {
		head += " " + l.F("and %d more", n)
	}
	return head
}
