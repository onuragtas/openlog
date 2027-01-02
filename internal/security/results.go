package security

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Results is the body of POST /api/v1/security/results, openlog's own format for scanners of networks, web surfaces and accounts
// (docs/contracts/security.md §7). It is a contract with programs that are updated on their own: fields are only ever added, and unknown
// ones are ignored.
type Results struct {
	Run      ResultsRun       `json:"run"`
	Findings []ResultsFinding `json:"findings"`
}

// ResultsRun describes the execution.
type ResultsRun struct {
	ID                string    `json:"id"`
	Scanner           string    `json:"scanner"`
	Scope             []string  `json:"scope"`
	Status            string    `json:"status"`
	More              bool      `json:"more"`
	StartedAt         time.Time `json:"started_at"`
	FinishedAt        time.Time `json:"finished_at"`
	Error             string    `json:"error"`
	NextWithinSeconds int64     `json:"next_within_seconds"`
	// NotJudged are ids of rules this run could not look at. A complete run leaves their findings as they are.
	NotJudged []string `json:"not_judged,omitempty"`
}

// ResultsFinding is one problem that exists now.
type ResultsFinding struct {
	RuleID      string            `json:"rule_id"`
	Severity    string            `json:"severity"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Remediation string            `json:"remediation"`
	References  []string          `json:"references"`
	Subject     Subject           `json:"subject"`
	Item        string            `json:"item"`
	Scope       string            `json:"scope"`
	Evidence    []ResultsEvidence `json:"evidence"`
}

// ResultsEvidence is one sample.
type ResultsEvidence struct {
	Text       string            `json:"text"`
	Attributes map[string]string `json:"attributes"`
}

// ToRun converts the request to what the store takes.
func (r Results) ToRun() Run {
	out := Run{Scanner: r.Run.Scanner, Key: r.Run.ID, Scopes: r.Run.Scope, Status: r.Run.Status, More: r.Run.More, StartedAt: r.Run.StartedAt,
		FinishedAt: r.Run.FinishedAt, Error: r.Run.Error, NextWithin: seconds(r.Run.NextWithinSeconds), NotJudged: r.Run.NotJudged}
	for _, f := range r.Findings {
		o := Observation{RuleID: f.RuleID, Severity: strings.ToLower(f.Severity), Title: f.Title, Description: f.Description, Remediation: f.Remediation,
			References: f.References, Subject: f.Subject, Item: f.Item, Scope: f.Scope}
		for _, e := range f.Evidence {
			o.Evidence = append(o.Evidence, Evidence{Text: e.Text, Attributes: e.Attributes})
		}
		out.Findings = append(out.Findings, o)
	}
	return out
}

func seconds(n int64) time.Duration {
	if n < 0 || n > int64(math.MaxInt64/time.Second) {
		return -1 // refused by Run.normalize
	}
	return time.Duration(n) * time.Second
}

// ---- SARIF 2.1.0 ----

type sarifLog struct {
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool struct {
		Driver     sarifComponent   `json:"driver"`
		Extensions []sarifComponent `json:"extensions"`
	} `json:"tool"`
	Invocations []struct {
		ExecutionSuccessful        *bool               `json:"executionSuccessful"`
		ToolExecutionNotifications []sarifNotification `json:"toolExecutionNotifications"`
	} `json:"invocations"`
	Results *[]sarifResult `json:"results"`
}

type sarifNotification struct {
	Level   string    `json:"level"`
	Message sarifText `json:"message"`
}

type sarifComponent struct {
	Name  string      `json:"name"`
	Rules []sarifRule `json:"rules"`
}

type sarifText struct {
	Text string `json:"text"`
}

type sarifRule struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	ShortDescription     sarifText `json:"shortDescription"`
	FullDescription      sarifText `json:"fullDescription"`
	Help                 sarifText `json:"help"`
	HelpURI              string    `json:"helpUri"`
	DefaultConfiguration struct {
		Level string `json:"level"`
	} `json:"defaultConfiguration"`
	Properties struct {
		// A number in quotes, by GitHub's convention; some tools write a bare number.
		SecuritySeverity json.RawMessage `json:"security-severity"`
	} `json:"properties"`
}

type sarifResult struct {
	RuleID    string `json:"ruleId"`
	RuleIndex *int   `json:"ruleIndex"`
	Rule      *struct {
		ID            string `json:"id"`
		Index         *int   `json:"index"`
		ToolComponent *struct {
			Index *int `json:"index"`
		} `json:"toolComponent"`
	} `json:"rule"`
	Kind         string            `json:"kind"`
	Level        string            `json:"level"`
	Message      sarifText         `json:"message"`
	Fingerprints map[string]string `json:"fingerprints"`
	Partial      map[string]string `json:"partialFingerprints"`
	Locations    []struct {
		Physical struct {
			Artifact struct {
				URI string `json:"uri"`
			} `json:"artifactLocation"`
			Region struct {
				StartLine int       `json:"startLine"`
				Snippet   sarifText `json:"snippet"`
			} `json:"region"`
		} `json:"physicalLocation"`
	} `json:"locations"`
	Suppressions []struct {
		Status string `json:"status"`
	} `json:"suppressions"`
	BaselineState string `json:"baselineState"`
}

// SARIFRun converts a SARIF 2.1.0 log to a run. SARIF does not say what was scanned or whether all of it was, so the caller does: run
// carries the scanner, id, scopes, status and start. A log that says that its tool failed is never complete, whatever run says.
//
// A result's identity is its rule, its file and its partial fingerprint, never its line: a line added above a problem does not make it a
// new one. Results of one rule in one file without a fingerprint are one finding that lists its lines.
func SARIFRun(body []byte, run Run) (Run, error) {
	var log sarifLog
	if err := json.Unmarshal(body, &log); err != nil {
		return run, invalid("sarif", "%v", err)
	}
	if log.Version != "2.1.0" {
		return run, invalid("sarif.version", "must be 2.1.0")
	}
	if len(log.Runs) == 0 {
		return run, invalid("sarif.runs", "is empty")
	}
	if len(run.Scopes) != 1 {
		return run, invalid("scope", "SARIF needs exactly one scope")
	}
	found := map[string]*Observation{}
	var order []string
	for i := range log.Runs {
		r := &log.Runs[i]
		if r.Results == nil {
			// By the specification: the scan did not produce results, which is not the same as finding nothing.
			run.fail(fmt.Sprintf("SARIF run %d has no results", i+1))
		}
		for _, inv := range r.Invocations {
			if inv.ExecutionSuccessful != nil && !*inv.ExecutionSuccessful {
				msg := fmt.Sprintf("%s reports that it did not run successfully", orDefault(r.Tool.Driver.Name, "the tool"))
				for _, n := range inv.ToolExecutionNotifications {
					if n.Level == "error" && n.Message.Text != "" {
						msg += ": " + n.Message.Text
						break
					}
				}
				run.fail(msg)
			}
		}
		if r.Results == nil {
			continue
		}
		for j := range *r.Results {
			res := &(*r.Results)[j]
			if !res.reported() {
				continue
			}
			o := res.observation(r, run.Scopes[0])
			fp := fmt.Sprintf("%x", Fingerprint("", o.RuleID, o.Subject, o.Item))
			if first := found[fp]; first != nil {
				if severityRank(o.Severity) < severityRank(first.Severity) {
					first.Severity = o.Severity
				}
				if len(first.Evidence) < MaxEvidence {
					first.Evidence = append(first.Evidence, o.Evidence...)
				}
				continue
			}
			found[fp] = &o
			order = append(order, fp)
		}
	}
	if len(order) > MaxFindingsPerWrite {
		return run, invalid("sarif", "at most %d different findings in one file; split the scope", MaxFindingsPerWrite)
	}
	for _, fp := range order {
		run.Findings = append(run.Findings, *found[fp])
	}
	return run, nil
}

// fail turns a run that claims to be complete into a partial one.
func (r *Run) fail(msg string) {
	if r.Status == RunComplete {
		r.Status = RunPartial
	}
	if r.Error == "" {
		r.Error = msg
	}
}

// reported leaves out what is not a problem: passed checks, results that are gone, and those suppressed in the source.
func (r *sarifResult) reported() bool {
	if (r.Kind != "" && r.Kind != "fail" && r.Kind != "open" && r.Kind != "review") || r.BaselineState == "absent" {
		return false
	}
	for _, s := range r.Suppressions {
		if s.Status == "" || s.Status == "accepted" {
			return false
		}
	}
	return true
}

// findRule resolves the result's rule: by index into the driver or an extension, else by id.
func (r *sarifResult) findRule(run *sarifRun) (string, *sarifRule) {
	id, index, comp := r.RuleID, r.RuleIndex, &run.Tool.Driver
	if r.Rule != nil {
		if id == "" {
			id = r.Rule.ID
		}
		if index == nil {
			index = r.Rule.Index
		}
		if tc := r.Rule.ToolComponent; tc != nil && tc.Index != nil && *tc.Index >= 0 && *tc.Index < len(run.Tool.Extensions) {
			comp = &run.Tool.Extensions[*tc.Index]
		}
	}
	if index != nil && *index >= 0 && *index < len(comp.Rules) {
		rule := &comp.Rules[*index]
		return orDefault(id, rule.ID), rule
	}
	for _, c := range append([]sarifComponent{run.Tool.Driver}, run.Tool.Extensions...) {
		for i := range c.Rules {
			// A result may name a sub-rule: "CA1000/1" is described by "CA1000".
			if c.Rules[i].ID != "" && (c.Rules[i].ID == id || strings.HasPrefix(id, c.Rules[i].ID+"/")) {
				return id, &c.Rules[i]
			}
		}
	}
	return id, nil
}

func (r *sarifResult) observation(run *sarifRun, scope string) Observation {
	id, rule := r.findRule(run)
	if rule == nil {
		rule = &sarifRule{}
	}
	uri, line, snippet := "", 0, ""
	if len(r.Locations) > 0 {
		p := r.Locations[0].Physical
		uri, line, snippet = strings.TrimPrefix(p.Artifact.URI, "file://"), p.Region.StartLine, p.Region.Snippet.Text
		if u, err := url.PathUnescape(uri); err == nil {
			uri = u
		}
	}
	// govulncheck writes a warning when the code imports the vulnerable package and calls none of the vulnerable functions.
	if strings.EqualFold(run.Tool.Driver.Name, "govulncheck") && r.Level == "warning" {
		r.Level = "note"
	}
	o := Observation{RuleID: orDefault(id, "unknown"), Severity: r.severity(rule, secretTools[strings.ToLower(run.Tool.Driver.Name)]), Scope: scope,
		Title:       orDefault(rule.ShortDescription.Text, orDefault(rule.Name, orDefault(r.Message.Text, orDefault(id, "unknown")))),
		Description: orDefault(rule.FullDescription.Text, rule.ShortDescription.Text), Remediation: rule.Help.Text,
		Subject: subjectOfScope(scope), Item: uri}
	if rule.HelpURI != "" {
		o.References = []string{rule.HelpURI}
	}
	if fp := stableFingerprint(r.Fingerprints, r.Partial); fp != "" {
		o.Item += "#" + fp
	}
	attrs := map[string]string{}
	if uri != "" {
		attrs["file"] = uri
	}
	if line > 0 {
		attrs["line"] = strconv.Itoa(line)
	}
	if snippet != "" {
		attrs["snippet"] = snippet
	}
	o.Evidence = []Evidence{{Text: orDefault(r.Message.Text, o.Title), Attributes: attrs}}
	return o
}

// notFingerprints are what gitleaks writes among the fingerprints besides the commit: who made it, when and with what words, which tell no secrets apart.
var notFingerprints = []string{"author", "commitMessage", "date", "email"}

// stableFingerprint picks one fingerprint, the same in every run of the tool.
func stableFingerprint(sets ...map[string]string) string {
	for _, m := range sets {
		if v := m["primaryLocationLineHash"]; v != "" {
			return v
		}
		keys := sortedKeys(m)
		// In a fixed order, so that a fingerprint a tool adds later does not take over from the one in use.
		for _, k := range keys {
			if m[k] != "" && !slices.Contains(notFingerprints, k) {
				return m[k]
			}
		}
	}
	return ""
}

// subjectOfScope reads a scope such as "repository:acme/shop" as a subject; anything else is a "target".
func subjectOfScope(scope string) Subject {
	if t, id, ok := strings.Cut(scope, ":"); ok && id != "" && !strings.HasPrefix(id, "//") && subjectType.MatchString(t) {
		return Subject{Type: t, ID: id}
	}
	return Subject{Type: "target", ID: scope}
}

// secretTools look for secrets. Their results have no level, and a secret that is out is not a warning.
var secretTools = map[string]string{"gitleaks": "error", "trufflehog": "error"}

// severity uses the CVSS-like number of GitHub's convention where there is one, else the level; level is that of a result without one.
func (r *sarifResult) severity(rule *sarifRule, level string) string {
	if v, err := strconv.ParseFloat(strings.Trim(string(rule.Properties.SecuritySeverity), `" `), 64); err == nil && v > 0 {
		switch {
		case v >= 9:
			return SeverityCritical
		case v >= 7:
			return SeverityHigh
		case v >= 4:
			return SeverityMedium
		}
		return SeverityLow
	}
	if level == "" {
		level = "warning"
	}
	switch orDefault(r.Level, orDefault(rule.DefaultConfiguration.Level, level)) {
	case "error":
		return SeverityHigh
	case "warning":
		return SeverityMedium
	case "note":
		return SeverityLow
	}
	return SeverityInfo
}
