//go:build integration

package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What the sensor wrote down about a host, and who may connect to it, through HTTP.
func TestHostWatchAPI(t *testing.T) {
	x := newApmxEnv(t)
	at := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	_, err := x.store.Observe(t.Context(), x.orgID, []security.Observation{{Source: security.SourceRules, RuleID: "openlog.sensor-reverse-shell", Kind: security.KindEvent, Severity: security.SeverityCritical,
		Title: "Shell", Subject: security.Subject{Type: security.SubjectHost, ID: "h1", Name: "web-1"}, Item: "bash", ObservedAt: at, EventKey: [16]byte{1}, Evidence: []security.Evidence{{At: at, Text: "bash"}}}})
	if err != nil {
		t.Fatal(err)
	}
	list, _, err := x.store.List(t.Context(), x.orgID, security.Filter{})
	if err != nil || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	row := func(tenant, kind string, v any) []any {
		raw, _ := json.Marshal(v)
		return []any{tenant, "h1", "web-1", at.Add(2 * time.Second), at.Add(3 * time.Second), kind + tenant, kind, "", "", string(raw)}
	}
	evidence := func(line string) sensorevent.Evidence {
		return sensorevent.Evidence{Trigger: "socket", Program: "/usr/bin/bash", PID: 51, Sections: []sensorevent.EvidenceSection{{Name: "tree", Lines: []string{line}}}}
	}
	x.insert("security_events_local (tenant_id, host_id, host_name, timestamp, inserted_at, event_id, kind, program, command_line, detail)",
		row(x.tenant, sensorevent.KindEvidence, evidence("51 bash")), row("someone-else", sensorevent.KindEvidence, evidence("foreign")),
		row(x.tenant, sensorevent.KindInbound, sensorevent.Inbound{Program: "/usr/sbin/nginx", Port: 443, Addresses: 2, Connections: 5, Sources: []sensorevent.InboundSource{{IP: "203.0.113.9", Count: 4}, {IP: "198.51.100.1", Count: 1}}}))

	get := func(path string) string {
		t.Helper()
		rec := x.owner.do("GET", path, nil)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	path := "/api/v1/security/findings/" + list[0].ID + "/evidence"
	if b := get(path); !strings.Contains(b, "51 bash") || !strings.Contains(b, `"trigger":"socket"`) || strings.Contains(b, "foreign") {
		t.Fatal(b)
	}
	if rec := x.other.do("GET", path, nil); rec.Code != 404 {
		t.Fatalf("another organization: %d %s", rec.Code, rec.Body)
	}
	var n int
	if err := x.pool.QueryRow(t.Context(), `SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.finding.evidence'`, x.orgID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("%d reads in the audit log, %v", n, err)
	}

	const inbound = "/api/v1/security/inbound"
	if b := get(inbound); !strings.Contains(b, `"alerts_enabled":false`) || !strings.Contains(b, `"unexpected_count":2`) {
		t.Fatal(b)
	}
	if rec := x.owner.do("PUT", inbound, map[string]any{"alerts_enabled": true, "expected": []string{"203.0.113.0/24 443"}}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if b := get(inbound); !strings.Contains(b, `"alerts_enabled":true`) || !strings.Contains(b, `"unexpected":["198.51.100.1"]`) {
		t.Fatal(b)
	}
	for _, bad := range []map[string]any{{"alerts_enabled": true, "expected": []string{"any"}}, {"expected": []string{}}} {
		if rec := x.owner.do("PUT", inbound, bad); rec.Code != 400 {
			t.Fatalf("%v: %d %s", bad, rec.Code, rec.Body)
		}
	}
	if b := x.other.do("GET", inbound, nil).Body.String(); strings.Contains(b, "nginx") || strings.Contains(b, "203.0.113") {
		t.Fatalf("another organization: %s", b)
	}
}
