package scanner

import "testing"

// Scores published by NVD for the vectors of well-known vulnerabilities, and the edges of the equations.
func TestScore(t *testing.T) {
	for vector, want := range map[string]float64{
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H":          10,  // Log4Shell
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H":          9.8, // Ghostcat
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:N":          7.5, // Heartbleed
		"CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H":          7.8, // PwnKit
		"CVSS:3.1/AV:N/AC:H/PR:N/UI:R/S:U/C:L/I:N/A:N":          3.1,
		"CVSS:3.1/AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N":          5.4,
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:R/S:C/C:L/I:L/A:N":          6.1,
		"CVSS:3.0/AV:N/AC:L/PR:N/UI:R/S:C/C:L/I:L/A:N":          6.1,
		"CVSS:3.1/AV:N/AC:L/PR:H/UI:N/S:C/C:H/I:H/A:H":          9.1,
		"CVSS:3.1/AV:P/AC:H/PR:H/UI:R/S:U/C:N/I:N/A:N":          0,
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H/E:P/RL:O": 9.8, // temporal metrics are not the base score
		"AV:N/AC:L/Au:N/C:C/I:C/A:C":                            10,
		"AV:N/AC:L/Au:N/C:P/I:P/A:P":                            7.5,
		"AV:N/AC:M/Au:N/C:P/I:N/A:N":                            4.3,
		"AV:N/AC:H/Au:N/C:P/I:N/A:N":                            2.6,
		"AV:L/AC:L/Au:N/C:C/I:C/A:C":                            7.2,
		"AV:N/AC:L/Au:N/C:N/I:N/A:N":                            0,
	} {
		if got, ok := Score(vector); !ok || got != want {
			t.Errorf("%s: %v %v, want %v", vector, got, ok, want)
		}
	}
	for _, vector := range []string{"", "x", "CVSS:3.1/AV:N/AC:L", "CVSS:3.1/AV:X/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", "AV:N/AC:L/Au:N/C:P/I:P", "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N",
		"AV:N/AV:L/AC:L/Au:N/C:P/I:P/A:P"} {
		if got, ok := Score(vector); ok {
			t.Errorf("%q has a score: %v", vector, got)
		}
	}
	for score, want := range map[float64]string{10: "critical", 9: "critical", 8.9: "high", 7: "high", 6.9: "medium", 4: "medium", 3.9: "low", 0.1: "low", 0: "info"} {
		if got := Severity(score); got != want {
			t.Errorf("%v: %s", score, got)
		}
	}
}
