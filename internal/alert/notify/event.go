// Package notify renders and delivers alert notifications: Slack, Microsoft Teams, generic webhooks (HMAC-signed),
// e-mail (SMTP), PagerDuty (Events API v2), Opsgenie (Alerts API) and Telegram (Bot API). See docs/contracts/alerting.md §5.3.
package notify

// Event names.
const (
	EventOpened = "incident.opened"
	// EventAcknowledged is only delivered to channels that show who is on it (PagerDuty, Opsgenie, Telegram).
	EventAcknowledged = "incident.acknowledged"
	EventResolved     = "incident.resolved"
	EventRenotify     = "incident.renotify"
	EventTest         = "test"
	// EventFinding and EventSecurityDigest are security findings (docs/contracts/security.md §6). They use the fields of an incident
	// without being one: incident.id is the finding's id and incident.url its page.
	EventFinding        = "security.finding"
	EventSecurityDigest = "security.digest"
	// EventReview is the verdict of a review with AI, after the finding it is about (docs/contracts/security-review.md §7).
	EventReview = "security.review"
	// EventBlock is about an address at the firewall (docs/contracts/blocking.md §6): blocked, unblocked, or a firewall that could not be
	// updated. incident.id is the block, or the firewall.
	EventBlock = "security.block"
	// EventProtection is a change that weakens the protection (docs/contracts/security-operations.md §5). No mute holds it back, and a channel that the change switched
	// off gets it too. incident.id is the change.
	EventProtection = "security.protection"
	// EventAnswer is the answer to a question that somebody asked in a Telegram chat (security-review.md §10). It only goes there.
	EventAnswer = "security.answer"
	// EventSystem and EventSystemResolved are about openlog itself: a filling disk, writes that fail, an old backup (D-168). incident.id
	// is the same in both, so PagerDuty and Opsgenie close what the first one opened.
	EventSystem         = "system.notice"
	EventSystemResolved = "system.resolved"
)

// plain reports an event without an incident. Its text comes from monitored hosts, scanners or error messages, so it is rendered
// without any markup, and it has no value or threshold.
func (ev Event) plain() bool {
	if ev.Change != nil {
		return ev.Event != EventTest // in words, with the normal range instead of a threshold
	}
	switch ev.Event {
	case EventFinding, EventSecurityDigest, EventReview, EventAnswer, EventBlock, EventProtection, EventSystem, EventSystemResolved:
		return true
	}
	return false
}

// openLabel is the text of the link to what the event is about.
func (ev Event) openLabel() string {
	l := ev.lang()
	if ev.Change != nil {
		return l.T("See the curve")
	}
	switch ev.Event {
	case EventFinding, EventReview:
		if len(ev.Findings) > 1 {
			return l.T("Open the first one")
		}
		return l.T("Open finding")
	case EventSecurityDigest:
		return l.T("Open findings")
	case EventBlock:
		return l.T("Open openlog")
	case EventProtection:
		return l.T("See it, or undo it")
	case EventSystem, EventSystemResolved:
		return l.T("Open openlog")
	}
	return l.T("Open incident")
}

// Event is the notification payload (the generic webhook body; other formats render the same data). It is built
// when the notification is enqueued and stored in the outbox; SentAt and NotificationID are set at delivery.
type Event struct {
	Version        string `json:"version"`
	Event          string `json:"event"`
	IdempotencyKey string `json:"idempotency_key"`
	NotificationID string `json:"notification_id"`
	SentAt         string `json:"sent_at"`
	// Language is that of the texts, "" = English.
	Language     string       `json:"language,omitempty"`
	Organization Org          `json:"organization"`
	Rule         RuleInfo     `json:"rule"`
	Incident     IncidentInfo `json:"incident"`
	// Findings, Attack and Note are set for EventFinding (finding.go). A message of several findings has the most severe one in Incident too;
	// webhooks and on-call providers get one message per finding.
	Findings []Finding `json:"findings,omitempty"`
	Attack   *Attack   `json:"attack,omitempty"`
	Note     string    `json:"note,omitempty"`
	// Change is set for a sudden change that openlog found without a rule (change.go).
	Change *Change `json:"change,omitempty"`
	// Buttons are for Telegram channels that have them switched on.
	Buttons []Button `json:"buttons,omitempty"`
	// Reply makes this the answer to a message in the chat of a Telegram channel. Somebody waits for it, so a mute does not hold it back.
	Reply *Reply `json:"reply,omitempty"`
}

// Reply is what an answer is under. Its Event is short: the summary and the links.
type Reply struct {
	MessageID int64 `json:"message_id"`
	ThreadID  int64 `json:"thread_id,omitempty"`
	// Footer stands at the end and is never cut.
	Footer string `json:"footer,omitempty"`
}

// Org identifies the organization.
type Org struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// RuleInfo describes the rule.
type RuleInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Severity   string `json:"severity"`
	RunbookURL string `json:"runbook_url"`
	URL        string `json:"url,omitempty"`
}

// IncidentInfo describes the incident.
type IncidentInfo struct {
	ID             string            `json:"id"`
	State          string            `json:"state"`
	URL            string            `json:"url,omitempty"`
	Summary        string            `json:"summary"`
	Value          *float64          `json:"value"`
	Threshold      *float64          `json:"threshold"`
	Labels         map[string]string `json:"labels"`
	OpenedAt       string            `json:"opened_at"`
	AcknowledgedAt *string           `json:"acknowledged_at"`
	ResolvedAt     *string           `json:"resolved_at"`
	ResolveReason  *string           `json:"resolve_reason"`
}
