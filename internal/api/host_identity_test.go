package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

func TestHostIdentityAPI(t *testing.T) {
	ctx := context.Background()
	e := newFleetEnv(t)
	ids := identitytest.NewMemStore(hostidentity.ModeObserve)
	s := e.server
	s.SetHostIdentity(hostidentity.NewManager(ids))
	e.h = s.srv.Handler
	e.owner.h = e.h

	bound, _ := wire.NewKey("h1")
	other, _ := wire.NewKey("h1")
	now := time.Now()
	host := hostidentity.HostKey{OrgID: identitytest.OrgID, HostID: "h1"}
	if _, err := ids.Enrol(ctx, host, [32]byte(bound.PublicKey()), "192.0.2.1", now); err != nil {
		t.Fatal(err)
	}
	if err := ids.WriteObservations(ctx, hostidentity.Observations{
		Candidates: map[hostidentity.CandidateKey]hostidentity.Tally{{HostKey: host, PublicKey: [32]byte(other.PublicKey())}: {Count: 3, First: now, Last: now, Addr: "192.0.2.2"}},
		Failures:   map[hostidentity.FailureKey]hostidentity.Tally{{HostKey: host, Reason: wire.ReasonKeyMismatch}: {Count: 3, First: now, Last: now}},
	}); err != nil {
		t.Fatal(err)
	}

	const base = "/api/v1/host-identity"
	created := decode[map[string]any](t, e.owner.do(http.MethodPost, "/api/v1/api-keys", map[string]string{"name": "k", "role": "admin"}))
	key := &client{t: t, h: e.h, bearer: created["key"].(string)}
	if rec := key.do(http.MethodGet, base, nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pending":1`) {
		t.Fatalf("overview with an API key: %d %s", rec.Code, rec.Body)
	}
	// Deciding is for signed-in people, whatever role a key has.
	for _, c := range []struct{ method, path string }{
		{http.MethodPut, base}, {http.MethodDelete, base + "/hosts/h1"}, {http.MethodPost, base + "/hosts/h1/approve"},
		{http.MethodPost, base + "/hosts/h1/reject"}, {http.MethodPost, base + "/hosts/h1/revoke"},
	} {
		if rec := key.do(c.method, c.path, map[string]string{"mode": "off", "fingerprint": other.Fingerprint()}); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s with an API key: %d", c.method, c.path, rec.Code)
		}
	}

	if rec := e.owner.do(http.MethodPut, base, map[string]string{"mode": "strict"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown mode: %d", rec.Code)
	}
	if rec := e.owner.do(http.MethodPut, base, map[string]string{"mode": "enforce"}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"mode":"enforce"`) {
		t.Fatalf("set mode: %d %s", rec.Code, rec.Body)
	}
	if rec := e.owner.do(http.MethodGet, base+"/hosts?state=pending", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), other.Fingerprint()) {
		t.Fatalf("pending: %d %s", rec.Code, rec.Body)
	}
	if rec := e.owner.do(http.MethodGet, base+"/hosts?state=x", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown state: %d", rec.Code)
	}
	if rec := e.owner.do(http.MethodGet, base+"/hosts/unknown", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"host":null`) {
		t.Fatalf("host without a key: %d %s", rec.Code, rec.Body)
	}

	unseen, _ := wire.NewKey("h1")
	if rec := e.owner.do(http.MethodPost, base+"/hosts/h1/approve", map[string]string{"fingerprint": unseen.Fingerprint()}); rec.Code != http.StatusNotFound {
		t.Fatalf("approve a key nobody used: %d", rec.Code)
	}
	if rec := e.owner.do(http.MethodPost, base+"/hosts/h1/approve", map[string]string{"fingerprint": "abc"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("short fingerprint: %d", rec.Code)
	}
	rec := e.owner.do(http.MethodPost, base+"/hosts/h1/approve", map[string]string{"fingerprint": other.Fingerprint()})
	h := decode[hostIdentityHostJSON](t, rec)
	if rec.Code != http.StatusOK || h.Fingerprint != other.Fingerprint() || len(h.OtherKeys) != 1 || h.OtherKeys[0].Status != "replaced" || len(h.Failures) != 0 {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body)
	}
	if rec := e.owner.do(http.MethodPost, base+"/hosts/h1/revoke", map[string]string{"fingerprint": bound.Fingerprint()}); rec.Code != http.StatusConflict {
		t.Fatalf("revoke a key that is no longer bound: %d", rec.Code)
	}
	if rec := e.owner.do(http.MethodPost, base+"/hosts/h1/revoke", map[string]string{"fingerprint": other.Fingerprint()}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"revoked"`) {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body)
	}
	if rec := e.owner.do(http.MethodDelete, base+"/hosts/h1", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("forget: %d", rec.Code)
	}
	if rec := e.owner.do(http.MethodDelete, base+"/hosts/h1", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("forget twice: %d", rec.Code)
	}
	if got := strings.Join(ids.Audit, "\n"); got != "host_identity.mode enforce owner@example.com\nhost_identity.approve h1 owner@example.com\n"+
		"host_identity.revoke h1 owner@example.com\nhost_identity.forget h1 owner@example.com" {
		t.Fatalf("audit:\n%s", got)
	}
}
