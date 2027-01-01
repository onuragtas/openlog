package vuln

import "testing"

// The names are those of the live exports on 2027-01-01.
func TestCanonicalRelease(t *testing.T) {
	for name, want := range map[string][2]string{
		"Debian:12":                                          {"Debian:12", ""},
		"Ubuntu:22.04:LTS":                                   {"Ubuntu:22.04", ""},
		"Ubuntu:25.10":                                       {"Ubuntu:25.10", ""},
		"Ubuntu:Pro:22.04:LTS":                               {"Ubuntu:22.04", SubscriptionUbuntuPro},
		"Ubuntu:Pro:FIPS-updates:22.04:LTS":                  {},
		"Ubuntu:Pro:Realtime:22.04:LTS":                      {},
		"Ubuntu:Nvidia-BlueField:22.04:LTS":                  {},
		"Alpine:v3.21":                                       {"Alpine:v3.21", ""},
		"Rocky Linux:9":                                      {"Rocky Linux:9", ""},
		"AlmaLinux:10":                                       {"AlmaLinux:10", ""},
		"Red Hat:enterprise_linux:9::baseos":                 {"Red Hat:9", ""},
		"Red Hat:enterprise_linux:10.2":                      {"Red Hat:10", ""},
		"Red Hat:rhel_eus:9.6::appstream":                    {},
		"Red Hat:hummingbird:1":                              {},
		"SUSE:Linux Enterprise Server 15 SP5-LTSS":           {"SUSE:15.5", SubscriptionSUSELTSS},
		"SUSE:Linux Enterprise Module for Basesystem 15 SP7": {"SUSE:15.7", ""},
		"SUSE:Linux Enterprise Server 16.0":                  {"SUSE:16.0", ""},
		"SUSE:Linux Enterprise Live Patching 15 SP5":         {},
		"openSUSE:Leap 15.6":                                 {"openSUSE:15.6", ""},
		"openSUSE:Leap 15.6 NonFree":                         {},
		"openSUSE:Tumbleweed":                                {"openSUSE:Tumbleweed", ""},
		"npm":                                                {},
	} {
		release, subscription, ok := canonicalRelease(name)
		if release != want[0] || subscription != want[1] || ok != (want[0] != "") {
			t.Errorf("%s = %q, %q, %v", name, release, subscription, ok)
		}
	}
}

// What a host says and what the feed says have to meet.
func TestReleaseFor(t *testing.T) {
	for _, c := range []struct{ id, version, release, reason string }{
		{"debian", "12", "Debian:12", ""},
		{"debian", "", "", ReasonUnsupportedOS}, // testing
		{"ubuntu", "22.04", "Ubuntu:22.04", ""},
		{"alpine", "3.19.1", "Alpine:v3.19", ""},
		{"alpine", "3.23.0_alpha20260101", "", ReasonUnsupportedOS},
		{"rocky", "9.3", "Rocky Linux:9", ""},
		{"almalinux", "9.4", "AlmaLinux:9", ""},
		{"rhel", "10.1", "Red Hat:10", ""},
		{"sles", "15.6", "SUSE:15.6", ""},
		{"sles", "16.0", "SUSE:16.0", ""},
		{"opensuse-leap", "15.6", "openSUSE:15.6", ""},
		{"opensuse-tumbleweed", "20261230", "openSUSE:Tumbleweed", ""},
		{"centos", "9", "", ReasonUnsupportedOS},
		{"linuxmint", "21", "", ReasonUnsupportedOS},
		{"macos", "15.5", "", ReasonUnsupportedOS},
		{"", "", "", ReasonUnknownOS},
	} {
		if release, reason := ReleaseFor(c.id, c.version); release != c.release || reason != c.reason {
			t.Errorf("%s %s = %q, %q", c.id, c.version, release, reason)
		}
	}
}
