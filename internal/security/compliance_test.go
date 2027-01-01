package security

import (
	"regexp"
	"testing"

	"github.com/onuragtas/openlog/internal/scantarget"
)

func TestComplianceCatalog(t *testing.T) {
	base, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	number := map[string]*regexp.Regexp{"cis-v8": regexp.MustCompile(`^([1-9]|1[0-8])\.[1-9]\d?$`), "iso-27001-2022": regexp.MustCompile(`^A\.[5-8]\.[1-9]\d?$`)}
	for _, f := range frameworks {
		seen := map[string]bool{}
		for _, c := range f.controls {
			if seen[c.id] || !number[f.id].MatchString(c.id) || c.title.EN == "" || c.title.TR == "" || len(c.checks) == 0 {
				t.Errorf("%s %s", f.id, c.id)
			}
			seen[c.id] = true
			for _, id := range c.checks {
				used[id] = true
				if x := checkTitles[id]; x.EN == "" || x.TR == "" {
					t.Errorf("%s has no title", id)
				}
			}
		}
	}
	for _, r := range base { // a new rule must be placed, or its findings show up nowhere
		if !used["rule:"+r.rule.ID] {
			t.Errorf("the rule %s is in no control", r.rule.ID)
		}
	}
	if len(used) != len(base)+8 || len(checkTitles) != len(used) {
		t.Errorf("%d checks used, %d titles, %d rules", len(used), len(checkTitles), len(base))
	}
}

func TestComplianceKVKK(t *testing.T) {
	controls := map[string]bool{}
	for _, f := range frameworks {
		for _, c := range f.controls {
			controls[c.id] = true
		}
	}
	for _, m := range kvkkMeasures {
		for _, id := range m.controls {
			if !controls[id] {
				t.Errorf("measure %s names %s, which does not exist", m.row, id)
			}
		}
	}
	rows := regexp.MustCompile(`^([1-9]|1[0-7])$`)
	for _, c := range kvkkControls() {
		if !rows.MatchString(c.id) || len(c.checks) == 0 || c.title.EN == "" || c.title.TR == "" {
			t.Errorf("%+v", c)
		}
		seen := map[string]bool{}
		for _, id := range c.checks {
			if seen[id] || checkTitles[id].EN == "" {
				t.Errorf("measure %s: %s", c.id, id)
			}
			seen[id] = true
		}
	}
}

func TestComplianceStatus(t *testing.T) {
	find := func(states map[string]CheckState, framework, id string) Control {
		t.Helper()
		for _, f := range Compliance(states) {
			for _, c := range f.Controls {
				if f.ID == framework && c.ID == id {
					return c
				}
			}
		}
		t.Fatalf("no %s %s", framework, id)
		return Control{}
	}
	for _, f := range Compliance(nil) {
		for _, c := range f.Controls {
			if c.Status != ControlNotMonitored || c.Checks[0].Reason != IdleNoData {
				t.Errorf("with nothing known: %s %+v", f.ID, c)
			}
		}
	}
	states := map[string]CheckState{
		CheckHostVulns:                      {Active: true, Open: 3, Accepted: 1},
		CheckAppLibraries:                   {Active: true},
		CheckScanNetwork:                    {Reason: IdleOutdated},
		"rule:openlog.ssh-password-login":   {Reason: IdleDisabled},
		"rule:openlog.suspicious-command":   {Reason: IdleFailing, Open: 2},
		"rule:openlog.ssh-login-new-source": {Active: true},
	}
	for _, c := range []struct {
		framework, id, status string
		open, accepted        int
	}{
		{"cis-v8", "7.5", ControlOpen, 3, 1},
		{"cis-v8", "16.5", ControlCovered, 0, 0},
		{"cis-v8", "6.4", ControlNotMonitored, 0, 0},
		{"cis-v8", "7.6", ControlNotMonitored, 0, 0},
		{"iso-27001-2022", "A.8.5", ControlCovered, 0, 0},
		{"iso-27001-2022", "A.8.7", ControlOpen, 2, 0}, // found before the rules stopped
		{"kvkk", "15", ControlOpen, 2, 0},
	} {
		got := find(states, c.framework, c.id)
		if got.Status != c.status || got.Open != c.open || got.Accepted != c.accepted {
			t.Errorf("%s %s: %+v", c.framework, c.id, got)
		}
	}
}

func TestScanCheck(t *testing.T) {
	for in, want := range map[[2]string]string{
		{"nuclei", "domain:example.com"}: CheckScanWeb, {"trivy", "repository:acme/shop"}: CheckScanCode, {"trivy", "x"}: CheckScanImage,
		{"openvas", "web-1"}: CheckScanNetwork, {"acme", "whatever"}: "", {"acme", "host:web-1"}: CheckScanNetwork,
	} {
		if got := scanCheck(in[0], in[1]); got != want {
			t.Errorf("%v: %q", in, got)
		}
	}
}

func TestScanCheckDoesNotClaimWhatAScannerOfOpenlogDoesNotDo(t *testing.T) {
	for _, c := range []struct{ scan, scope, want string }{
		{scantarget.ScanOpenVAS, "host:1", CheckScanNetwork},
		{scantarget.ScanNuclei, "domain:1", CheckScanWeb},
		{scantarget.ScanTrivy, "image:1", CheckScanImage},
		{scantarget.ScanDomain, "domain:1", ""},
		{scantarget.ScanGitHub, "github:1", ""},
	} {
		if got := scanCheck(ScannerName(c.scan), c.scope); got != c.want {
			t.Errorf("%s %s = %q, want %q", c.scan, c.scope, got, c.want)
		}
	}
}
