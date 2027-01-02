package notify

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Sudden changes that openlog found without a rule (docs/contracts/alerting.md §8). The event of their incident carries what changed as
// numbers, and the words are chosen where it is sent, because every channel can have its own language.

// Change is what changed: the one that began first, and what began with it.
type Change struct {
	AnomalyID string `json:"anomaly_id"`
	ChangeItem
	Others     []ChangeItem      `json:"others"`
	Deployment *ChangeDeployment `json:"deployment"`
	// Explain: this is the first message of its kind in the organization, and it says what it is.
	Explain bool `json:"explain,omitempty"`
}

// ChangeItem is one value of one subject.
type ChangeItem struct {
	Area        string  `json:"area"`
	Subject     string  `json:"subject"`
	Environment string  `json:"environment"`
	Signal      string  `json:"signal"`
	Direction   string  `json:"direction"`
	Unit        string  `json:"unit"`
	Value       float64 `json:"value"`
	NormalLow   float64 `json:"normal_low"`
	NormalHigh  float64 `json:"normal_high"`
	StartedAt   string  `json:"started_at"`
}

// ChangeDeployment is a deployment shortly before.
type ChangeDeployment struct {
	Service         string `json:"service"`
	Version         string `json:"version"`
	PreviousVersion string `json:"previous_version"`
	At              string `json:"at"`
}

// Buttons under a sudden change; their target is the id of the anomaly.
const (
	ButtonChangeExpected = "chg-ok"
	ButtonChangeMute     = "chg-mute"
)

// maxChangeItems bounds the list of what began together.
const maxChangeItems = 5

func (l Lang) changeSignal(s string) string {
	switch s {
	case "response_time":
		return l.T("response time")
	case "requests":
		return l.T("requests")
	case "error_rate":
		return l.T("error rate")
	case "visitors":
		return l.T("visitors")
	case "page_views":
		return l.T("page views")
	case "page_load":
		return l.T("page load time")
	case "browser_errors":
		return l.T("browser errors")
	case "cpu":
		return l.T("CPU")
	case "memory":
		return l.T("memory")
	case "disk":
		return l.T("disk use")
	case "network_in":
		return l.T("incoming traffic")
	case "network_out":
		return l.T("outgoing traffic")
	case "log_lines":
		return l.T("log lines")
	case "log_errors":
		return l.T("errors in the log")
	}
	return s
}

func (l Lang) changeValue(v float64, unit string) string {
	n := func(v float64) string {
		switch a := math.Abs(v); {
		case a >= 100:
			return fmt.Sprintf("%.0f", v)
		case a >= 10 && a == math.Trunc(a), a == 0:
			return fmt.Sprintf("%.0f", v)
		}
		return strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0")
	}
	switch unit {
	case "ms":
		if v >= 10_000 {
			return l.F("%s s", n(v/1000))
		}
		return l.F("%s ms", n(v))
	case "percent":
		return l.F("%s%%", n(v))
	case "per_minute":
		return l.F("%s a minute", n(v))
	case "bytes_per_second":
		for _, u := range []struct {
			size float64
			name string
		}{{1 << 30, "GB/s"}, {1 << 20, "MB/s"}, {1 << 10, "KB/s"}} {
			if v >= u.size {
				return n(v/u.size) + " " + u.name
			}
		}
		return n(v) + " B/s"
	}
	return n(v)
}

func (c ChangeItem) subject() string {
	if s := oneLine(c.Subject); c.Environment != "" {
		return s + " (" + oneLine(c.Environment) + ")"
	} else {
		return s
	}
}

// headline is the change in a few words, for titles.
func (c ChangeItem) headline(l Lang) string {
	if c.Direction == "down" {
		return l.F("%s: %s went down", c.subject(), l.changeSignal(c.Signal))
	}
	return l.F("%s: %s went up", c.subject(), l.changeSignal(c.Signal))
}

func (c ChangeItem) numbers(l Lang, v float64) string {
	if c.Direction == "down" {
		return l.F("Now %s, normally at least %s.", l.changeValue(v, c.Unit), l.changeValue(c.NormalLow, c.Unit))
	}
	return l.F("Now %s, normally at most %s.", l.changeValue(v, c.Unit), l.changeValue(c.NormalHigh, c.Unit))
}

func clock(s string) string {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return s
	}
	return t.UTC().Format("15:04")
}

// ChangeText is the title and the text of a change that goes on.
func ChangeText(l Lang, c *Change) (title, text string) { return c.headline(l), c.text(l, c.Value) }

func (c *Change) text(l Lang, v float64) string {
	lines := []string{c.numbers(l, v) + " " + l.F("Since %s UTC.", clock(c.StartedAt))}
	if d := c.Deployment; d != nil {
		lines = append(lines, l.F("Shortly before, at %s UTC, %s was deployed: %s, before that %s.", clock(d.At), oneLine(d.Service), oneLine(d.Version), oneLine(d.PreviousVersion)))
	}
	if len(c.Others) > 0 {
		lines = append(lines, "", l.T("This began first. Together with it:"))
		for i, o := range c.Others {
			if i == maxChangeItems {
				lines = append(lines, l.F("and %d more", len(c.Others)-i))
				break
			}
			lines = append(lines, "- "+l.F("%s, now %s", o.headline(l), l.changeValue(o.Value, o.Unit)))
		}
	}
	if c.Explain {
		lines = append(lines, "", l.T("This is the first message of its kind. openlog learns what is normal for every service, web site, host and log, and reports a sudden change without a rule. To get fewer of them, only the big ones or none: Alerts > Sudden changes > Settings."))
	}
	return strings.Join(lines, "\n")
}

// over is the text of the end.
func (c *Change) over(l Lang, reason string, v *float64) string {
	switch reason {
	case "recovered":
		if v != nil {
			return l.F("It is back to normal: %s.", l.changeValue(*v, c.Unit))
		}
		return l.T("It is back to normal.")
	case "new_level":
		return l.T("It stayed at the new level, so that is the normal one from now on.")
	case "expected":
		return l.T("Somebody said that this is normal.")
	case "no_data":
		return l.T("No data arrives any more, so openlog cannot tell whether it is over.")
	case "rule_disabled":
		return l.T("The detection of sudden changes was switched off.")
	}
	return l.T("The incident was closed by hand.")
}

// rendered puts a change into words, in the language of the event. chat: the channel shows text to people, who have read the labels already.
func (ev Event) rendered(chat bool) Event {
	c := ev.Change
	if c == nil || ev.Event == EventTest {
		return ev
	}
	l, v := ev.lang(), c.Value
	if ev.Incident.Value != nil {
		v = *ev.Incident.Value
	}
	ev.Rule.Name = c.headline(l)
	ev.Incident.Summary = c.text(l, v)
	ev.Buttons = nil
	switch ev.Event {
	case EventResolved:
		ev.Incident.Summary = c.over(l, derefString(ev.Incident.ResolveReason), ev.Incident.Value)
		if chat {
			ev.Incident.ResolveReason = nil
		}
	case EventAcknowledged:
	default:
		ev.Buttons = []Button{
			{ID: ButtonChangeExpected, Label: l.T("This is normal"), Target: c.AnomalyID},
			{ID: ButtonChangeMute, Label: l.T("Never report this value"), Target: c.AnomalyID, Row: 1},
		}
	}
	if chat {
		ev.Incident.Labels = nil
	}
	return ev
}
