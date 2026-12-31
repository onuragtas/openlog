package fleet_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/fleet"
	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

func signedSync(t *testing.T, k *wire.Key, body string) map[string]string {
	t.Helper()
	h, err := k.Sign(wire.Request{Method: http.MethodPost, Path: fleet.SyncPath, LicenseKey: licenseKey,
		BodySHA256: wire.BodyDigest([]byte(body))}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{wire.Header: h}
}

func TestSyncHostIdentity(t *testing.T) {
	for _, mode := range []hostidentity.Mode{hostidentity.ModeOff, hostidentity.ModeObserve, hostidentity.ModeEnforce} {
		t.Run(string(mode), func(t *testing.T) {
			ids := hostidentity.NewVerifier(identitytest.NewMemStore(mode), hostidentity.Options{})
			e := newSyncEnv(t, fleet.SyncOptions{Identity: ids})
			k, _ := wire.NewKey("h1")
			thief, _ := wire.NewKey("h1")
			h2, _ := wire.NewKey("h2")
			otherHost := strings.Replace(agentBody, `"h1"`, `"h2"`, 1)

			// An agent before this feature, on a host without a key: always served.
			if rec := e.post(agentBody, nil); rec.Code != http.StatusOK {
				t.Fatalf("old agent: %d %s", rec.Code, rec.Body)
			}
			if rec := e.post(agentBody, signedSync(t, k, agentBody)); rec.Code != http.StatusOK {
				t.Fatalf("signed: %d %s", rec.Code, rec.Body)
			}
			// From here on the host is bound.
			for name, c := range map[string]struct {
				body, reason string
				hdr          map[string]string
			}{
				"unsigned":         {agentBody, wire.ReasonUnsigned, nil},
				"other key":        {agentBody, wire.ReasonKeyMismatch, signedSync(t, thief, agentBody)},
				"altered body":     {agentBody + " ", wire.ReasonBadSignature, signedSync(t, k, agentBody)},
				"names other host": {agentBody, wire.ReasonPayloadMismatch, signedSync(t, h2, agentBody)},
				"signs other host": {otherHost, wire.ReasonPayloadMismatch, signedSync(t, k, otherHost)},
				// The backend trims the id; the signature must be for the trimmed one.
				"blanks around id": {strings.Replace(agentBody, `"h1"`, `" h1 "`, 1), wire.ReasonUnsigned, nil},
			} {
				rec := e.post(c.body, c.hdr)
				if mode != hostidentity.ModeEnforce {
					if rec.Code != http.StatusOK {
						t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
					}
					continue
				}
				if rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != c.reason || !strings.Contains(rec.Body.String(), `"host_identity"`) {
					t.Errorf("%s: %d %q %s", name, rec.Code, rec.Header().Get(wire.RefusedHeader), rec.Body)
				}
			}
		})
	}
}

func TestSyncIdentityStoreDown(t *testing.T) {
	st := identitytest.NewMemStore(hostidentity.ModeEnforce)
	st.Fail(context.DeadlineExceeded)
	e := newSyncEnv(t, fleet.SyncOptions{Identity: hostidentity.NewVerifier(st, hostidentity.Options{})})
	if rec := e.post(agentBody, nil); rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status = %d", rec.Code)
	}
}
