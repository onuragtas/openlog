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
