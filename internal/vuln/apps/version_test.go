package apps

import (
	"testing"

	"github.com/onuragtas/openlog/internal/vuln"
)

func TestCompareInOrder(t *testing.T) {
	for eco, versions := range map[string][]string{
		// The order of PEP 440's own example, with an epoch and a local version.
		EcosystemPyPI: {"1.0.dev456", "1.0a1", "1.0a2.dev456", "1.0a12.dev456", "1.0a12", "1.0b1.dev456", "1.0b2", "1.0b2.post345.dev456", "1.0b2.post345",
			"1.0rc1.dev456", "1.0rc1", "1.0", "1.0+abc.5", "1.0.post456.dev34", "1.0.post456", "1.0.15", "1.1.dev1", "1!0.1"},
		EcosystemPackagist: {"1.0.0-dev", "1.0.0-alpha1", "1.0.0-beta2", "1.0.0-beta10", "v1.0.0-RC1", "1.0.0", "1.0.0-p1", "v1.0.1", "1.2", "1.10.0"},
		EcosystemNPM:       {"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.2.0", "1.10.0"},
		EcosystemGo:        {"v0.0.0-20190101000000-abcdefabcdef", "v0.0.0-20200101000000-abcdefabcdef", "v0.1.0", "1.2.3", "v1.22.0", "v2.0.0+incompatible"},
	} {
		for i := range versions {
			for j := range versions {
				want := sign(i - j)
				if got, ok := compare(eco, versions[i], versions[j]); !ok || got != want {
					t.Errorf("%s: %s against %s is %d (%v), want %d", eco, versions[i], versions[j], got, ok, want)
				}
			}
		}
	}
	for _, same := range [][3]string{{EcosystemPyPI, "1.0", "v1.0.0"}, {EcosystemPyPI, "1.0-1", "1.0.post1"}, {EcosystemPyPI, "1.0alpha1", "1.0a1"},
		{EcosystemPackagist, "v2.0", "2.0.0.0"}, {EcosystemGo, "v1.2.3", "1.2.3"}} {
		if got, ok := compare(same[0], same[1], same[2]); got != 0 || !ok {
			t.Errorf("%v: %d %v", same, got, ok)
		}
	}
}

func TestAffected(t *testing.T) {
	for _, c := range []struct {
		eco, version string
		a            vuln.Affected
		want         bool
	}{
		{EcosystemNPM, "4.17.20", vuln.Affected{Introduced: "0", Fixed: "4.17.21"}, true},
		{EcosystemNPM, "4.17.21", vuln.Affected{Introduced: "0", Fixed: "4.17.21"}, false},
		{EcosystemNPM, "1.9.9", vuln.Affected{Introduced: "2.0.0", Fixed: "2.1.0"}, false},
		{EcosystemNPM, "2.0.0", vuln.Affected{Introduced: "0", LastAffected: "2.0.0"}, true},
		{EcosystemNPM, "9.0.0", vuln.Affected{Introduced: "0"}, true},
		{EcosystemGo, "(devel)", vuln.Affected{Introduced: "0"}, false},
		{EcosystemPackagist, "dev-main", vuln.Affected{Introduced: "0", Fixed: "2.0"}, false},
		{EcosystemPackagist, "2.x-dev", vuln.Affected{Introduced: "0"}, false},
		{EcosystemPyPI, "3.2.0rc1", vuln.Affected{Introduced: "0", Fixed: "3.2"}, true},
		{EcosystemPyPI, "git-abc", vuln.Affected{Introduced: "0"}, false},
	} {
		if got := affected(c.eco, c.version, c.a); got != c.want {
			t.Errorf("%s %s %+v: %v", c.eco, c.version, c.a, got)
		}
	}
	if Name(EcosystemPyPI, "Flask_SQL.Alchemy") != "flask-sql-alchemy" || Name(EcosystemGo, "github.com/BurntSushi/toml") != "github.com/BurntSushi/toml" {
		t.Error("names")
	}
}
