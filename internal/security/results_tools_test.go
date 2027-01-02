package security

import (
	"strings"
	"testing"
	"time"
)

// What gitleaks writes: no level, and the author and the date of the commit among the fingerprints.
func TestSARIFOfGitleaks(t *testing.T) {
	result := func(commit, author string) string {
		return `{"message":{"text":"generic-api-key has detected secret for file conf.py at commit ` + commit + `."},"ruleId":"generic-api-key","locations":[{"physicalLocation":{"artifactLocation":{"uri":"conf.py"},
			"region":{"startLine":1,"snippet":{"text":"REDACTED"}}}}],"partialFingerprints":{"commitSha":"` + commit + `","email":"t@example.com","author":"` + author + `","date":"2027-01-01T18:34:06Z","commitMessage":"one"}}`
	}
	run, err := SARIFRun([]byte(`{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"gitleaks","rules":[{"id":"generic-api-key","shortDescription":{"text":"Detected a Generic API Key"}}]}},"results":[`+
		result("aaa", "Ann")+`,`+result("bbb", "Ann")+`]}]}`), Run{Scanner: "gitleaks", Key: "1", Scopes: []string{"repository:acme/shop"}, Status: RunComplete, StartedAt: time.Now()})
	if err != nil || len(run.Findings) != 2 || run.Status != RunComplete {
		t.Fatalf("%+v %v", run, err)
	}
	for i, f := range run.Findings {
		if f.Severity != SeverityHigh || f.Item != "conf.py#"+[]string{"aaa", "bbb"}[i] || strings.Contains(f.Item, "Ann") || f.Subject != (Subject{Type: "repository", ID: "acme/shop"}) {
			t.Errorf("%+v", f)
		}
	}
}

// What govulncheck writes: error when the code calls a vulnerable function, warning when it only imports the package, note when it only requires the module.
func TestSARIFOfGovulncheck(t *testing.T) {
	result := func(id, level, file string) string {
		return `{"ruleId":"` + id + `","level":"` + level + `","message":{"text":"m"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"` + file + `","uriBaseId":"%SRCROOT%"},"region":{"startLine":1}}}]}`
	}
	doc := func(tool string) string {
		driver := `{"tool":{"driver":{"name":"` + tool + `"}},"results":[`
		return `{"version":"2.1.0","runs":[` + driver + result("GO-1", "error", "go.mod") + `,` + result("GO-2", "warning", "go.mod") + `,` + result("GO-3", "note", "go.mod") + `]},` +
			driver + result("GO-1", "note", "tools/go.mod") + `]}]}`
	}
	for tool, want := range map[string]string{"govulncheck": "high low low low", "another": "high medium low low"} {
		run, err := SARIFRun([]byte(doc(tool)), Run{Scanner: tool, Key: "1", Scopes: []string{"repository:acme/shop"}, Status: RunComplete, StartedAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range run.Findings {
			got = append(got, f.Severity)
		}
		if strings.Join(got, " ") != want || run.Status != RunComplete {
			t.Errorf("%s: %v", tool, got)
		}
	}
}
