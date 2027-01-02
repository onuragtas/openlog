package security

import "testing"

func TestSummarizeCompliance(t *testing.T) {
	list := Compliance(map[string]CheckState{CheckSystemLogs: {Active: true}, CheckHostVulns: {Active: true, Open: 3}})
	for i, x := range SummarizeCompliance(list) {
		if x.OpenFindings == 0 || x.NoOpenFindings == 0 || x.OpenFindings+x.NoOpenFindings+x.NotMonitored != list[i].Total || x.Total != list[i].Total {
			t.Errorf("%+v", x)
		}
	}
}
