// Package security turns observations into findings: things that happened on a host (events) and things that are wrong until
// somebody fixes them (states). See docs/contracts/security.md.
//
// # Writing findings
//
// There are two ways in, and both end in the same store code, which is where the guarantees live:
//
//   - Store.Observe takes events: "this happened". An event is counted once however often it is sent (Observation.EventKey), and
//     nothing but a person closes its finding.
//   - Store.ApplyRun takes the result of a scan: "this is what is wrong now, in these scopes". Only a complete run resolves
//     findings, only state findings of the same scanner, and only inside its scopes. A partial or failed run resolves nothing and
//     is itself a finding.
//
// A source that goes silent therefore never closes anything: absence of data is not evidence.
//
// # Identity
//
// Two observations are the same finding when source, rule, subject and item are equal (Fingerprint). None of them may contain a
// value that changes while the problem stays the same: no line numbers, ages, counters or timestamps.
//
// # Text
//
// Everything that reaches this package from a host or a scanner is written by someone else. It is bounded, stripped of control
// characters and masked here (Clean, Mask), and shown as plain text by every reader.
package security

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Kinds.
const (
	KindEvent = "event"
	KindState = "state"
)

// Severities, most severe first.
const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityInfo     = "info"
)

// Severities lists the severities, most severe first.
var Severities = []string{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo}

// Statuses.
const (
	StatusOpen         = "open"
	StatusAcknowledged = "acknowledged"
	StatusAccepted     = "accepted"
	StatusResolved     = "resolved"
)

// Sources used by openlog itself; a scanner may not take these names.
const (
	SourceRules    = "rules"
	SourcePipeline = "openlog"
)

// Rules of the pipeline's own findings.
const (
	RuleScanFailed  = "openlog.scan-failed"
	RuleScanOverdue = "openlog.scan-overdue"
)

// Built-in rules that other parts of openlog ask about.
const (
	RuleHostSilent   = builtinPrefix + "host-silent"
	RuleSensorSilent = builtinPrefix + "sensor-silent"
)

// SubjectHost is the subject type of a host; Subject.ID is its host.id.
const SubjectHost = "host"

// Limits.
const (
	MaxEvidence          = 10 // samples kept per finding
	MaxEvidenceText      = 1024
	MaxEvidenceAttrs     = 20
	MaxFindingsPerWrite  = 5000
	MaxScopes            = 100
	MaxExceptionDuration = 90 * 24 * time.Hour
	// MaxBlindExceptionDuration is for findings that say openlog does not see something (exceptions.go).
	MaxBlindExceptionDuration = 7 * 24 * time.Hour
	// maxCountedEvents bounds the event keys stored per finding. Past it a finding still moves its last-seen time, but its
	// count stands still, so that one noisy finding cannot fill the database.
	maxCountedEvents = 1000
	// maxLinks bounds what one finding can be joined by.
	maxLinks = 10
)

// Errors.
var (
	ErrNotFound     = errors.New("not found")
	ErrLimit        = errors.New("limit reached")
	ErrConflict     = errors.New("conflict")
	ErrStaleRun     = errors.New("a newer complete run already covers this scope")
	ErrRunFinished  = errors.New("this run has already finished")
	ErrLeaseLost    = errors.New("lease lost")
	ErrUnknownOwner = errors.New("the owner must be a member of the organization")
)

// ValidationError is an invalid input.
type ValidationError struct {
	Field string
	Msg   string
	// Code says the same to a program, where one has something better to show than Msg (rule_form.go); "" = it has not.
	Code string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Msg
	}
	return e.Field + ": " + e.Msg
}

func invalid(field, format string, args ...any) error {
	return &ValidationError{Field: field, Msg: fmt.Sprintf(format, args...)}
}

func coded(code, field, format string, args ...any) error {
	return &ValidationError{Code: code, Field: field, Msg: fmt.Sprintf(format, args...)}
}

// Subject is what a finding is about.
type Subject struct {
	// Type is host, or what else a scanner looks at: image, repository, domain, url, account, service...
	Type string `json:"type"`
	// ID is the stable identifier; part of the identity.
	ID string `json:"id"`
	// Name is what a person calls it; not part of the identity.
	Name string `json:"name,omitempty"`
}

// Evidence is one sample of what was seen.
type Evidence struct {
	At         time.Time         `json:"at"`
	Text       string            `json:"text"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// Observation is one thing seen by a source.
type Observation struct {
	Source      string
	RuleID      string
	Kind        string
	Severity    string
	Title       string
	Description string
	Remediation string
	References  []string
	Subject     Subject
	// Item tells findings of one rule on one subject apart: a user and address, a package, a port. Part of the identity.
	Item string
	// Scope is the scope a complete run must cover to resolve a state finding.
	Scope      string
	ObservedAt time.Time
	Evidence   []Evidence
	// EventKey identifies one event, so that seeing it again changes nothing. Required for events.
	EventKey [16]byte
	// KeepResolved updates an open finding but does not reopen a resolved one: a source that was reported once and that a person
	// has looked at is known.
	KeepResolved bool
	// NoReopen opens a finding but does not reopen a resolved one: in strict mode there is one finding a day for the same thing.
	NoReopen bool
	// Change says that this reports a change on a host, such as a file that is not what it was. The deployments whose window it
	// happened in are then named next to the finding (deployments.go).
	Change bool
	// Urgent sends a severe state at once instead of with the digest: it began now, and waiting for the morning is too late.
	Urgent bool
	// HostVerified reports whether this observation came in a request that proved the host (docs/contracts/host-identity.md §6);
	// nil = not known.
	HostVerified *bool
	// Context is what is known about it (context.go). It is kept as it was when the finding opened.
	Context map[string]string
	// Links are what other findings of the same attack have in common with it, and Phase is the part of an attack it is (context.go). A
	// finding without links never joins one.
	Links []string
	Phase string
}

var (
	// sourceName is also what a scanner name must look like.
	sourceName  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	subjectType = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,39}$`)
)

// ValidSeverity reports whether s is a severity.
func ValidSeverity(s string) bool { return severityRank(s) >= 0 }

// severityRank is 0 for critical and grows as severity falls; -1 = unknown.
func severityRank(s string) int {
	for i, v := range Severities {
		if v == s {
			return i
		}
	}
	return -1
}

// Fingerprint is the identity of a finding inside its organization. Every part is length-prefixed, so no two different tuples
// hash the same text.
func Fingerprint(source, ruleID string, s Subject, item string) [32]byte {
	h := sha256.New()
	for _, p := range []string{source, ruleID, s.Type, s.ID, item} {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(p)))
		h.Write(n[:])
		h.Write([]byte(p))
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}

// Fingerprint is the identity of the observation. Call it on a normalized observation: masking changes text.
func (o *Observation) Fingerprint() [32]byte {
	return Fingerprint(o.Source, o.RuleID, o.Subject, o.Item)
}

// Clean makes foreign text safe to store and to print: valid UTF-8, no control or invisible formatting characters (which
// includes the bidirectional overrides that make a line read as something else), and at most max bytes, cut on a character.
func Clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	cut := max - len("…")
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// oneLine is Clean without line breaks, for titles and identifiers.
func oneLine(s string, max int) string {
	return Clean(strings.Join(strings.Fields(Clean(s, len(s)+4)), " "), max)
}

// normalize validates, bounds and masks the observation in place. now bounds times: a source cannot see the future.
func (o *Observation) normalize(now time.Time) error {
	if !sourceName.MatchString(o.Source) {
		return invalid("source", "must match %s", sourceName)
	}
	if o.RuleID = oneLine(o.RuleID, 200); o.RuleID == "" {
		return invalid("rule_id", "is required")
	}
	if o.Kind != KindEvent && o.Kind != KindState {
		return invalid("kind", "must be event or state")
	}
	if !ValidSeverity(o.Severity) {
		return invalid("severity", "must be one of %s", strings.Join(Severities, ", "))
	}
	if o.Title = Mask(oneLine(o.Title, 500)); o.Title == "" {
		return invalid("title", "is required")
	}
	o.Title = Clean(o.Title, 500)
	o.Description = Clean(Mask(Clean(o.Description, 8000)), 8000)
	o.Remediation = Clean(Mask(Clean(o.Remediation, 8000)), 8000)
	if !subjectType.MatchString(o.Subject.Type) {
		return invalid("subject.type", "must match %s", subjectType)
	}
	// An identifier that does not fit is refused rather than cut: two long ones could become the same finding.
	id := oneLine(o.Subject.ID, len(o.Subject.ID)+4)
	if o.Subject.ID = Mask(id); o.Subject.ID == "" || len(o.Subject.ID) > 512 {
		return invalid("subject.id", "must be 1-512 bytes")
	}
	o.Subject.Name = Mask(oneLine(o.Subject.Name, 300))
	if o.Item = Mask(oneLine(o.Item, len(o.Item)+4)); len(o.Item) > 1024 {
		return invalid("item", "at most 1024 bytes")
	}
	if o.Kind == KindState && o.Scope == "" {
		return invalid("scope", "is required for a state finding")
	}
	if o.Kind == KindEvent && o.EventKey == [16]byte{} {
		return invalid("event_key", "is required for an event")
	}
	refs := make([]string, 0, len(o.References))
	for _, r := range o.References {
		// Only web links: a reference is rendered as a link, and a scanner's text must not become a javascript: one.
		if u, err := url.Parse(strings.TrimSpace(r)); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && len(r) <= 1000 && len(refs) < 10 {
			refs = append(refs, u.String())
		}
	}
	o.References = refs
	if o.ObservedAt.IsZero() || o.ObservedAt.After(now) {
		o.ObservedAt = now
	}
	o.Context = cleanContext(o.Context)
	if o.Links == nil || o.Kind != KindEvent {
		o.Links = []string{}
	}
	o.Links = o.Links[:min(len(o.Links), maxLinks)]
	for i, l := range o.Links {
		o.Links[i] = Clean(Mask(oneLine(l, 700)), 700)
	}
	o.ObservedAt = o.ObservedAt.UTC().Truncate(time.Microsecond) // what PostgreSQL keeps
	if len(o.Evidence) > MaxEvidence {
		o.Evidence = o.Evidence[:MaxEvidence]
	}
	for i := range o.Evidence {
		o.Evidence[i] = o.Evidence[i].normalize(o.ObservedAt)
	}
	return nil
}

func (e Evidence) normalize(at time.Time) Evidence {
	out := Evidence{At: e.At.UTC(), Text: Clean(Mask(Clean(e.Text, 4*MaxEvidenceText)), MaxEvidenceText)}
	if e.At.IsZero() {
		out.At = at
	}
	for _, k := range sortedKeys(e.Attributes) {
		if len(out.Attributes) == MaxEvidenceAttrs {
			break
		}
		if name := oneLine(k, 100); name != "" {
			if out.Attributes == nil {
				out.Attributes = map[string]string{}
			}
			v := e.Attributes[k]
			if secretName.MatchString(name) {
				v = maskText
			}
			out.Attributes[name] = Clean(Mask(oneLine(v, 512)), 512)
		}
	}
	return out
}
