package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"time"
)

var securityEndpoints = []struct{ method, path string }{
	{"GET", "/api/v1/security/findings"}, {"GET", "/api/v1/security/findings/x"}, {"POST", "/api/v1/security/findings/status"},
	{"PUT", "/api/v1/security/findings/x/assignee"}, {"POST", "/api/v1/security/findings/x/notes"}, {"POST", "/api/v1/security/findings/x/exception"},
	{"GET", "/api/v1/security/exceptions"}, {"DELETE", "/api/v1/security/exceptions/x"}, {"GET", "/api/v1/security/rules"},
	{"POST", "/api/v1/security/rules/form"}, {"POST", "/api/v1/security/rules/preview"}, {"GET", "/api/v1/security/rules/lines"},
	{"GET", "/api/v1/security/rules/templates"},
	{"POST", "/api/v1/security/rules"}, {"PUT", "/api/v1/security/rules/x"}, {"PUT", "/api/v1/security/rules/x/enabled"},
	{"DELETE", "/api/v1/security/rules/x"}, {"GET", "/api/v1/security/settings"}, {"PUT", "/api/v1/security/settings"}, {"GET", "/api/v1/security/scans"},
	{"POST", "/api/v1/security/results"}, {"POST", "/api/v1/security/results/sarif"},
	{"GET", "/api/v1/security/scanner"}, {"PUT", "/api/v1/security/scanner/settings"}, {"GET", "/api/v1/security/scanner/candidates"},
	{"GET", "/api/v1/security/scanner/targets"}, {"POST", "/api/v1/security/scanner/targets"}, {"PUT", "/api/v1/security/scanner/targets/x"},
	{"DELETE", "/api/v1/security/scanner/targets/x"}, {"POST", "/api/v1/security/scanner/targets/x/verify"}, {"POST", "/api/v1/security/scanner/targets/x/run"},
	{"GET", "/api/v1/security/scanner/jobs"}, {"GET", "/api/v1/security/scanner/jobs/x/suppressed"}, {"POST", "/api/v1/security/scanner/jobs/x/cancel"},
	{"POST", "/api/v1/security/scanner/claim"}, {"POST", "/api/v1/security/scanner/jobs/x/heartbeat"},
}

// Whoever may not see where an organization is weak is refused before anything is read: the store of this test has no database.
func TestSecurityEndpointsAreForAdminsAndScanners(t *testing.T) {
	e := newAccountEnv(t)
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(e.conn, "openlog", time.Second), e.svc, quietLog(), nil)
	s.SetAccounts(e.svc)
	s.SetSecurity(security.NewStore(nil, ""))
	s.SetScanner(true, scantarget.NewProver(nil))
	e.h = s.srv.Handler
	owner := e.login(t, "owner@example.com", ownerPassword)
	member := e.addMember(t, owner, "member@example.com", "member")
	viewer := e.addMember(t, owner, "viewer@example.com", "viewer")
	scanner := &client{t: t, h: e.h, bearer: createKey(t, owner, "scanner", "findings_writer")}
	reader := &client{t: t, h: e.h, bearer: createKey(t, owner, "reader", "member")}
	// The key of an AI tool reads findings (the store behind them is not there, so only writes are tried) and changes nothing.
	ai := &client{t: t, h: e.h, bearer: createKey(t, owner, "ai", "security_reader")}
	for _, ep := range securityEndpoints {
		if ep.method != http.MethodGet {
			if rec := ai.do(ep.method, ep.path, map[string]any{}); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s with a security_reader key: %d", ep.method, ep.path, rec.Code)
			}
		}
	}
	for path, want := range map[string]int{"/api/v1/orgs/current": 200, "/api/v1/members": 200, "/api/v1/audit-log": 403, "/api/v1/api-keys": 403} {
		if rec := ai.do("GET", path, nil); rec.Code != want {
			t.Errorf("GET %s with a security_reader key: %d, want %d", path, rec.Code, want)
		}
	}
	for _, ep := range securityEndpoints {
		for name, c := range map[string]*client{"member": member, "viewer": viewer, "member key": reader} {
			if rec := c.do(ep.method, ep.path, map[string]any{}); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s as %s: %d", ep.method, ep.path, name, rec.Code)
			}
		}
		want := http.StatusForbidden
		if ep.path == "/api/v1/security/results" || ep.path == "/api/v1/security/results/sarif" {
			want = http.StatusBadRequest // let in, and told what is wrong with an empty body
		}
		if rec := scanner.do(ep.method, ep.path, map[string]any{}); rec.Code != want {
			t.Errorf("%s %s with a scanner's key: %d %s", ep.method, ep.path, rec.Code, rec.Body)
		}
	}
	for _, path := range []string{"/api/v1/hosts", "/api/v1/orgs/current", "/api/v1/api-keys", "/api/v1/alerts/incidents"} {
		if rec := scanner.do("GET", path, nil); rec.Code == http.StatusOK {
			t.Errorf("a scanner's key reads %s", path)
		}
	}
	if rec := member.do(http.MethodPost, "/api/v1/api-keys", map[string]any{"name": "x", "role": "findings_writer"}); rec.Code != http.StatusForbidden {
		t.Errorf("a member created a key that writes findings: %d", rec.Code)
	}
}

// The feed's licence asks for the notice wherever a finding made from it is shown.
func TestTheFeedNotice(t *testing.T) {
	f := security.Finding{Source: "openlog-openvas"}
	if n := findingResponse(&f).Notice; !strings.Contains(n, "Greenbone") || !strings.Contains(n, "https://opendatacommons.org/licenses/odbl/1-0/") {
		t.Errorf("%q", n)
	}
	if f.Source = "rules"; findingDetailResponse(&f).Notice != "" {
		t.Error("the notice is on every finding")
	}
}
