package security

import (
	"testing"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// That the queries find what they should is tested on real databases: agents/infra/internal/sqlcheck/templates_test.go.
func TestCheckTemplates(t *testing.T) {
	list, err := CheckTemplates()
	if err != nil || len(list) < 6 {
		t.Fatalf("%d templates, %v", len(list), err)
	}
	for _, x := range list {
		if !ruleIDPattern.MatchString(x.ID) || x.Name.EN == "" || x.Name.TR == "" || x.Description.EN == "" || x.Description.TR == "" || x.Example.IsZero() {
			t.Errorf("%s is not complete", x.ID)
		}
		for _, engine := range []string{"postgresql", "mysql"} {
			d := CheckDefinition{Name: x.Name.EN, Severity: x.Severity, HostID: "h", Query: &customcheck.Query{Kind: x.Kind, Database: "shop", SQL: x.SQL[engine],
				Columns: x.Columns, Operator: x.Operator, Threshold: x.Threshold, IntervalSeconds: x.IntervalSeconds}}
			if err := d.normalize(); err != nil {
				t.Errorf("%s %s: %v", x.ID, engine, err)
			}
		}
	}
}
