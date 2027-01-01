package fleet_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/fleet"
	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	"github.com/onuragtas/openlog/internal/intsettings"
	"github.com/onuragtas/openlog/internal/intsettings/intsettingstest"
	"github.com/onuragtas/openlog/internal/tenant"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

func syncBody(revision string) string {
	return strings.Replace(agentBody, `"config_hash":"sha256:x"`, `"config_hash":"sha256:x","integrations_config_revision":"`+revision+`"`, 1)
}

// approvedHost returns a verifier that knows h1's key and that an administrator approved it.
func approvedHost(t *testing.T, mode hostidentity.Mode) (*hostidentity.Verifier, *wire.Key) {
	t.Helper()
	st := identitytest.NewMemStore(mode)
	k, err := wire.NewKey("h1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := st.Enrol(ctx, hostidentity.HostKey{HostID: "h1"}, [32]byte(k.PublicKey()), "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := st.Approve(ctx, "", "h1", k.Fingerprint(), hostidentity.Actor{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	return hostidentity.NewVerifier(st, hostidentity.Options{}), k
}

// A license key is enough to sync as any host nobody has bound, and to bind it. It must not be enough for the organization's
// integration passwords, in any mode.
func TestSyncWithholdsPasswords(t *testing.T) {
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)), "")
	if err != nil {
		t.Fatal(err)
	}
	const pw = "hunter2-redis"
	for _, mode := range []hostidentity.Mode{hostidentity.ModeOff, hostidentity.ModeObserve, hostidentity.ModeEnforce} {
		t.Run(string(mode), func(t *testing.T) {
			ids, key := approvedHost(t, mode)
			ints := intsettingstest.NewMemStore()
			e := newSyncEnv(t, fleet.SyncOptions{Keys: kr, Identity: ids})
			e.store.Integrations = ints
			org := e.store.OrgOf(tenantID)
			m := intsettings.NewManager(ints, intsettings.ManagerOptions{Keys: kr})
			ctx, pass := context.Background(), pw
			for _, in := range []intsettings.Input{
				{Integration: "redis", Endpoint: "127.0.0.1:6379", Password: &pass},
				{Integration: "nginx", Endpoint: "http://127.0.0.1/status"},
			} {
				if _, err := m.Create(ctx, org, in, intsettings.Actor{}); err != nil {
					t.Fatal(err)
				}
			}
			invented := strings.Replace(syncBody(""), `"h1"`, `"invented"`, 1)
			stranger, _ := wire.NewKey("invented")
			thief, _ := wire.NewKey("h1")
			for name, c := range map[string]struct {
				body string
				hdr  map[string]string
			}{
				"unsigned, invented host":      {invented, nil},
				"binds an invented host":       {invented, signedSync(t, stranger, invented)},
				"unsigned, names a real host":  {syncBody(""), nil},
				"another key for a real host":  {syncBody(""), signedSync(t, thief, syncBody(""))},
				"signs as h1 for another host": {invented, signedSync(t, key, invented)},
			} {
				if rec := e.post(c.body, c.hdr); strings.Contains(rec.Body.String(), pw) {
					t.Errorf("%s: got the password", name)
				} else if rec.Code == http.StatusOK {
					// Settings without a password still arrive.
					if ic := decodeSync(t, rec).IntegrationsConfig; ic == nil || len(ic.Items) != 1 || ic.Items[0].Integration != "nginx" {
						t.Errorf("%s: integrations_config = %+v", name, ic)
					}
				}
			}

			rec := e.post(syncBody(""), signedSync(t, key, syncBody("")))
			if got := strings.Contains(rec.Body.String(), pw); got != (mode != hostidentity.ModeOff) {
				t.Errorf("approved host: password sent = %v", got)
			}
			// A host that applied the full settings and is not proven now keeps them: nothing is sent.
			_, full, _ := m.ForHost(ctx, org, "h1")
			if mode != hostidentity.ModeEnforce {
				if ic := decodeSync(t, e.post(syncBody(full), nil)).IntegrationsConfig; ic != nil {
					t.Errorf("settings taken away: %+v", ic)
				}
			}
		})
	}
}

func TestSyncIntegrationsConfig(t *testing.T) {
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)), "")
	if err != nil {
		t.Fatal(err)
	}
	ids, key := approvedHost(t, hostidentity.ModeObserve)
	ints := intsettingstest.NewMemStore()
	e := newSyncEnv(t, fleet.SyncOptions{Keys: kr, Identity: ids})
	e.store.Integrations = ints
	org := e.store.OrgOf(tenantID)
	m := intsettings.NewManager(ints, intsettings.ManagerOptions{Keys: kr})
	ctx := context.Background()
	pw := "hunter2-redis"
	if _, err := m.Create(ctx, org, intsettings.Input{Integration: "redis", Endpoint: "127.0.0.1:6379", Password: &pw}, intsettings.Actor{}); err != nil {
		t.Fatal(err)
	}
	other := "other-host"
	if _, err := m.Create(ctx, org, intsettings.Input{Integration: "nginx", HostID: &other, Endpoint: "http://127.0.0.1/status"}, intsettings.Actor{}); err != nil {
		t.Fatal(err)
	}

	// No applied revision: the whole effective config for h1 (the other host's row excluded), plaintext password.
	resp := decodeSync(t, e.post(syncBody(""), signedSync(t, key, syncBody(""))))
	ic := resp.IntegrationsConfig
	if ic == nil || len(ic.Items) != 1 || ic.Items[0].Integration != "redis" || ic.Items[0].Password != pw || ic.Items[0].Match != nil {
		t.Fatalf("integrations_config = %+v", ic)
	}
	eff, rev, _ := m.ForHost(ctx, org, "h1")
	if ic.Revision != rev || len(eff) != 1 {
		t.Fatalf("revision %s, want %s", ic.Revision, rev)
	}
	e.rec.Flush(ctx)
	if h, _ := e.store.GetHost(ctx, org, "h1"); h.IntegrationsConfigRevision != "" {
		t.Fatalf("recorded revision = %q", h.IntegrationsConfigRevision)
	}

	// Applied: nothing sent, the reported revision is recorded.
	rec := e.post(syncBody(rev), signedSync(t, key, syncBody(rev)))
	if resp := decodeSync(t, rec); resp.IntegrationsConfig != nil || !strings.Contains(rec.Body.String(), `"integrations_config":null`) {
		t.Fatalf("unchanged config sent again: %s", rec.Body)
	}
	e.rec.Flush(ctx)
	if h, _ := e.store.GetHost(ctx, org, "h1"); h.IntegrationsConfigRevision != rev {
		t.Fatalf("recorded revision = %q", h.IntegrationsConfigRevision)
	}

	// "disabled" never matches: the config keeps being offered.
	if resp := decodeSync(t, e.post(syncBody(intsettings.RevisionDisabled), signedSync(t, key, syncBody(intsettings.RevisionDisabled)))); resp.IntegrationsConfig == nil {
		t.Fatal("disabled agent got no config")
	}

	// The state cache is per TTL: a fresh service sees a changed password as a new revision.
	e2 := newSyncEnv(t, fleet.SyncOptions{Keys: kr, Identity: ids})
	e2.store.Integrations = ints
	all, _ := ints.ListSettings(ctx, org)
	for _, s := range all {
		if s.Integration == "redis" {
			npw := "new-password"
			if _, err := m.Update(ctx, org, s.ID, intsettings.Input{Integration: "redis", Endpoint: s.Endpoint, Password: &npw}, intsettings.Actor{}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if ic := decodeSync(t, e2.post(syncBody(rev), signedSync(t, key, syncBody(rev)))).IntegrationsConfig; ic == nil || ic.Revision == rev || ic.Items[0].Password != "new-password" {
		t.Fatalf("after password change: %+v", ic)
	}

	// Without the key the password cannot be decrypted: the object is omitted, the password never appears.
	e3 := newSyncEnv(t, fleet.SyncOptions{Identity: ids})
	e3.store.Integrations = ints
	rec = e3.post(syncBody(""), signedSync(t, key, syncBody("")))
	if resp := decodeSync(t, rec); resp.IntegrationsConfig != nil || strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("undecryptable config sent: %s", rec.Body)
	}

	// Store down with nothing cached: no config.
	e4 := newSyncEnv(t, fleet.SyncOptions{Keys: kr, Identity: ids})
	e4.store.Integrations = ints
	e4.store.SetErr(context.DeadlineExceeded)
	if resp := decodeSync(t, e4.post(syncBody(""), signedSync(t, key, syncBody("")))); resp.IntegrationsConfig != nil {
		t.Fatalf("config without state: %+v", resp.IntegrationsConfig)
	}
}

func TestSyncIntegrationsConfigStaticMode(t *testing.T) {
	res, _ := tenant.ParseStatic(licenseKey + "=" + tenantID)
	svc := fleet.NewSyncService(res, nil, nil, nil, fleet.SyncOptions{})
	mux := http.NewServeMux()
	svc.Register(mux)
	e := &syncEnv{h: mux}
	rec := e.post(syncBody(""), nil)
	if resp := decodeSync(t, rec); resp.IntegrationsConfig != nil {
		t.Fatalf("static mode config: %s", rec.Body)
	}
}
