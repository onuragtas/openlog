package fleet

import "testing"

func TestEBPFProfilerReport(t *testing.T) {
	for _, c := range []struct {
		raw               string
		installed, behind bool
	}{
		{``, false, false},
		{`null`, false, false},
		{`[]`, false, false},
		{`{"managed":"none","status":"not_found"}`, false, false},
		{`{"managed":"package","current_version":"0.1.164","status":"held"}`, true, true},
		{`{"managed":"fleet","current_version":"0.1.175","status":"installed"}`, true, false},
		{`{"managed":"package","current_version":"0.1.176"}`, true, false},
		{`{"managed":"package","current_version":""}`, true, false}, // an infra agent up to 0.1.177
	} {
		r := ParseEBPFProfilerReport([]byte(c.raw))
		if r.Installed() != c.installed || r.Behind("0.1.175") != c.behind {
			t.Errorf("%s: installed %t, behind %t", c.raw, r.Installed(), r.Behind("0.1.175"))
		}
	}
}
