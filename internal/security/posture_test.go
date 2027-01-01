package security

import (
	"testing"
	"time"
)

func TestOperatingSystemSupport(t *testing.T) {
	day := func(s string) time.Time {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return d.Add(12 * time.Hour)
	}
	for _, tc := range []struct{ id, version, on, want, release string }{
		{"ubuntu", "22.04", "2027-01-01", "", ""}, {"ubuntu", "24.04", "2027-01-01", "", ""}, {"debian", "12", "2027-01-01", "", ""}, {"debian", "13", "2027-01-01", "", ""},
		{"ubuntu", "22.04", "2027-03-02", "", ""}, {"ubuntu", "22.04", "2027-03-03", StateOSEnding, "ubuntu 22.04"}, // 90 days before
		{"ubuntu", "22.04", "2027-06-01", StateOSEnding, "ubuntu 22.04"}, // the last day counts
		{"ubuntu", "22.04", "2027-06-02", StateOSExtended, "ubuntu 22.04"},
		{"ubuntu", "20.04", "2027-01-01", StateOSExtended, "ubuntu 20.04"}, {"ubuntu", "16.04", "2027-01-01", StateOSUnsupported, "ubuntu 16.04"},
		{"ubuntu", "25.10", "2027-01-01", StateOSUnsupported, "ubuntu 25.10"}, {"debian", "10", "2027-01-01", StateOSExtended, "debian 10"},
		{"centos", "7", "2027-01-01", StateOSUnsupported, "centos 7"}, {"rhel", "9.4", "2027-01-01", "", ""}, {"rhel", "7.9", "2027-01-01", StateOSExtended, "rhel 7"},
		{"alpine", "3.19.1", "2027-01-01", StateOSUnsupported, "alpine 3.19"}, {"alpine", "3.22.0", "2027-01-01", "", ""}, {"amzn", "2", "2027-01-01", StateOSUnsupported, "amzn 2"},
		{"arch", "", "2027-01-01", "", ""}, {"macos", "15.1", "2027-01-01", "", ""}, {"debian", "99", "2027-01-01", "", ""}, {"", "", "2027-01-01", "", ""},
	} {
		state, release, text := osState(tc.id, tc.version, "", day(tc.on))
		if state != tc.want || release != tc.release || (text == "") != (state == "") {
			t.Errorf("%s %s on %s: %q %q %q", tc.id, tc.version, tc.on, state, release, text)
		}
	}
	for name, s := range osReleases {
		for _, d := range []string{s.free, s.paid} {
			if _, err := time.Parse(time.DateOnly, d); err != nil && d != "" {
				t.Errorf("%s: %v", name, err)
			}
		}
		if s.paid != "" && s.paid <= s.free {
			t.Errorf("%s: paid updates end before the free ones", name)
		}
	}
}
