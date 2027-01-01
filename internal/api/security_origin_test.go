package api

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
)

// The store of this test has no database: whoever may not see it is refused before anything is read.
func TestDMARCAndOriginEndpointsAreForAdminsAndTheirKeys(t *testing.T) {
	e := newAccountEnv(t)
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(e.conn, "openlog", time.Second), e.svc, quietLog(), nil)
	s.SetAccounts(e.svc)
	s.SetSecurity(security.NewStore(nil, ""))
	e.h = s.srv.Handler
	owner := e.login(t, "owner@example.com", ownerPassword)
	clients := map[string]*client{"member": e.addMember(t, owner, "member@example.com", "member")}
	for _, role := range []string{"viewer", "member", "findings_writer", "scanner", "security_reader", "build_writer"} {
		clients[role+" key"] = &client{t: t, h: e.h, bearer: createKey(t, owner, role, role)}
	}
	// Who is let in; an empty body is then wrong.
	allowed := map[string][]string{"POST /api/v1/security/dmarc/reports": {"findings_writer key"}, "POST /api/v1/security/builds": {"build_writer key"}}
	for _, ep := range []struct{ method, path string }{
		{"GET", "/api/v1/security/dmarc"}, {"PUT", "/api/v1/security/dmarc/settings"}, {"POST", "/api/v1/security/dmarc/read"}, {"POST", "/api/v1/security/dmarc/reports"},
		{"GET", "/api/v1/security/dmarc/domains/example.com"}, {"POST", "/api/v1/security/dmarc/domains/example.com/allowed"}, {"DELETE", "/api/v1/security/dmarc/allowed/x"},
		{"GET", "/api/v1/security/origin"}, {"PUT", "/api/v1/security/origin/settings"}, {"GET", "/api/v1/security/origin/programs"}, {"POST", "/api/v1/security/origin/accept"},
		{"GET", "/api/v1/security/builds"}, {"POST", "/api/v1/security/builds"},
	} {
		for name, c := range clients {
			want := http.StatusForbidden
			if slices.Contains(allowed[ep.method+" "+ep.path], name) {
				want = http.StatusBadRequest
			} else if name == "security_reader key" && ep.method == "GET" {
				continue // may read, and there is nothing to read from here
			}
			if rec := c.do(ep.method, ep.path, map[string]any{}); rec.Code != want {
				t.Errorf("%s %s as %s: %d %s", ep.method, ep.path, name, rec.Code, rec.Body)
			}
		}
	}
	if rec := clients["build_writer key"].do("GET", "/api/v1/hosts", nil); rec.Code != http.StatusForbidden {
		t.Errorf("a CI's key reads telemetry: %d", rec.Code)
	}
}

func TestBuildNumberIsANumberOrAText(t *testing.T) {
	for in, want := range map[string]string{`12`: "12", `"v1.2"`: "v1.2"} {
		var n buildNumber
		if err := n.UnmarshalJSON([]byte(in)); err != nil || string(n) != want {
			t.Errorf("%s: %q %v", in, n, err)
		}
	}
	var n buildNumber
	if n.UnmarshalJSON([]byte(`{"a":1}`)) == nil {
		t.Error("an object is a number")
	}
}
