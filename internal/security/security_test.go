package security

import (
	"strings"
	"testing"
	"time"
)

func TestMask(t *testing.T) {
	for in, want := range map[string]string{
		"mysql -u root -phunter2 shop":                       "mysql -u root -p*** shop",
		"mysqldump --password=hunter2 shop":                  "mysqldump --password=*** shop",
		"tool --password hunter2 --verbose":                  "tool --password *** --verbose",
		"tool --token 'a b' x":                               "tool --token *** x",
		"DB_PASSWORD='a b' ./run":                            "DB_PASSWORD=*** ./run",
		`{"password": "hunter2", "user": "bob"}`:             `{"password": ***, "user": "bob"}`,
		"curl -u bob:hunter2 https://x":                      "curl -u bob:*** https://x",
		"curl https://bob:hunter2@x/y":                       "curl https://bob:***@x/y",
		"Authorization: Bearer abcdefgh12345678":             "Authorization: *** ***",
		"key AKIAIOSFODNN7EXAMPLE used":                      "key *** used",
		"sshpass -p hunter2 ssh x":                           "sshpass -p *** ssh x",
		"pam_unix(passwd:chauthtok): password changed for x": "pam_unix(passwd:chauthtok): password changed for x",
		"Failed password for root from 192.0.2.1 port 2":     "Failed password for root from 192.0.2.1 port 2",
		"/usr/bin/passwd alice":                              "/usr/bin/passwd alice",
	} {
		got := Mask(in)
		if got != want && !(strings.HasPrefix(in, "Authorization") && !strings.Contains(got, "abcdefgh")) {
			t.Errorf("Mask(%q) = %q, want %q", in, got, want)
		}
		if Mask(got) != got {
			t.Errorf("masking %q twice changes it: identities would move", in)
		}
	}
}

func TestClean(t *testing.T) {
	if got := Clean("a\x1b[31m\u202eb\x00\nc", 100); got != "a[31mb\nc" {
		t.Errorf("%q", got)
	}
	if got := Clean(strings.Repeat("ş", 100), 21); len(got) > 21 || !strings.HasSuffix(got, "ş…") {
		t.Errorf("%q", got)
	}
}

func TestNormalizeBoundsAndRefuses(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	ok := Observation{Source: "x", RuleID: "r", Kind: KindState, Severity: "high", Title: "t", Subject: Subject{Type: "host", ID: "h"}, Scope: "s"}
	o := ok
	o.References = []string{"javascript:alert(1)", "https://example.com/a", "file:///etc/passwd"}
	o.ObservedAt = now.Add(time.Hour)
	for range 30 {
		o.Evidence = append(o.Evidence, Evidence{Text: strings.Repeat("x", 1<<16), Attributes: map[string]string{"db_password": "hunter2"}})
	}
	if err := o.normalize(now); err != nil {
		t.Fatal(err)
	}
	if len(o.References) != 1 || !o.ObservedAt.Equal(now) || len(o.Evidence) != MaxEvidence || len(o.Evidence[0].Text) > MaxEvidenceText || o.Evidence[0].Attributes["db_password"] != maskText {
		t.Errorf("%v %v %d", o.References, o.ObservedAt, len(o.Evidence))
	}
	for name, change := range map[string]func(*Observation){
		"long id": func(o *Observation) { o.Subject.ID = strings.Repeat("x", 600) }, "severity": func(o *Observation) { o.Severity = "bad" },
		"no scope": func(o *Observation) { o.Scope = "" }, "event without key": func(o *Observation) { o.Kind = KindEvent }, "no title": func(o *Observation) { o.Title = "\x00" },
	} {
		o := ok
		change(&o)
		if o.normalize(now) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestFingerprintKeepsItsPartsApart(t *testing.T) {
	a := Fingerprint("s", "ab", Subject{Type: "t", ID: "c"}, "")
	if a == Fingerprint("s", "a", Subject{Type: "t", ID: "bc"}, "") || a != Fingerprint("s", "ab", Subject{Type: "t", ID: "c", Name: "other name"}, "") {
		t.Fatal("identity")
	}
}

func TestDigestCutoff(t *testing.T) {
	now := time.Date(2027, 1, 5, 4, 30, 0, 0, time.UTC) // 07:30 in Istanbul
	if got := digestCutoff(now, 8, "Europe/Istanbul"); !got.Equal(time.Date(2027, 1, 4, 5, 0, 0, 0, time.UTC)) {
		t.Errorf("before the hour: %s", got)
	}
	if got := digestCutoff(now.Add(time.Hour), 8, "Europe/Istanbul"); !got.Equal(time.Date(2027, 1, 5, 5, 0, 0, 0, time.UTC)) {
		t.Errorf("after the hour: %s", got)
	}
}

func sarif(results, extra string) string {
	return `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"scan","rules":[
		{"id":"R1","shortDescription":{"text":"SQL injection"},"helpUri":"https://example.com/r1","properties":{"security-severity":"9.8"}},
		{"id":"R2","defaultConfiguration":{"level":"note"}}]}}` + extra + `,"results":[` + results + `]}]}`
}

func sarifResultAt(rule, uri string, line int, extra string) string {
	return strings.NewReplacer("$R", rule, "$U", uri, "$L", string(rune('0'+line))).Replace(
		`{"ruleId":"$R","message":{"text":"m"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"$U"},"region":{"startLine":$L}}}]` + extra + `}`)
}

func TestSARIF(t *testing.T) {
	run := Run{Scanner: "scan", Key: "1", Scopes: []string{"repository:acme/shop"}, Status: RunComplete}
	parse := func(doc string) Run {
		t.Helper()
		r, err := SARIFRun([]byte(doc), run)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := parse(sarif(strings.Join([]string{
		sarifResultAt("R1", "a.go", 3, ""), sarifResultAt("R1", "a.go", 7, ""), sarifResultAt("R1", "b.go", 3, ""), sarifResultAt("R2", "a.go", 3, ""),
		sarifResultAt("R1", "c.go", 1, `,"suppressions":[{"kind":"inSource"}]`), sarifResultAt("R1", "d.go", 1, `,"kind":"pass"`),
		sarifResultAt("R1", "e.go", 1, `,"baselineState":"absent"`)}, ","), ""))
	if len(r.Findings) != 3 || r.Status != RunComplete {
		t.Fatalf("%d findings, %s", len(r.Findings), r.Status)
	}
	f := r.Findings[0]
	if f.Severity != SeverityCritical || f.Title != "SQL injection" || f.Item != "a.go" || len(f.Evidence) != 2 || f.Subject != (Subject{Type: "repository", ID: "acme/shop"}) {
		t.Errorf("%+v", f)
	}
	if r.Findings[2].Severity != SeverityLow {
		t.Errorf("the level of the rule: %s", r.Findings[2].Severity)
	}
	// The same problem on another line is the same finding.
	moved := parse(sarif(sarifResultAt("R1", "a.go", 9, ""), "")).Findings[0]
	if moved.Fingerprint() != f.Fingerprint() {
		t.Error("a line number is part of the identity")
	}
	for name, doc := range map[string]string{
		"failed tool": sarif("", `,"invocations":[{"executionSuccessful":false,"toolExecutionNotifications":[{"level":"error","message":{"text":"boom"}}]}]`),
		"no results":  `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"x"}}}]}`,
	} {
		if r := parse(doc); r.Status != RunPartial || r.Error == "" {
			t.Errorf("%s: a run that did not finish is %s, %q", name, r.Status, r.Error)
		}
	}
	for _, doc := range []string{`{"version":"2.0.0","runs":[{}]}`, `{"version":"2.1.0","runs":[]}`, `[]`} {
		if _, err := SARIFRun([]byte(doc), run); err == nil {
			t.Errorf("%s was accepted", doc)
		}
	}
}
