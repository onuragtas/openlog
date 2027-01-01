//go:build integration

package api

import (
	"context"
	"encoding/base64"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/telegrambot"
	"github.com/onuragtas/openlog/migrations"
)

// An attack, the addresses in it and the link of a Telegram account through HTTP, on a real PostgreSQL.
func TestAttacksAddressesAndTelegramOverHTTP(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := t.Context()
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 8, Application: "api-attacks-test"})
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	t.Cleanup(pool.Close)
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	must(err)
	must(postgres.Migrate(ctx, pool, ms, quietLog()))
	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	email, tenant := uuid.NewString()+"@example.com", "sec-"+uuid.NewString()
	_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Sec", OwnerEmail: email, OwnerPassword: ownerPassword})
	must(err)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
	})
	var org string
	must(pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE tenant_id = $1`, tenant).Scan(&org))
	keys, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(make([]byte, 32)), "")
	must(err)
	store := security.NewStore(pool, "")
	store.SetKeys(keys)
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	s.SetSecurityAddresses(security.NewAddressBook(store, security.AddressBookOptions{Lists: security.AddressListURLs{Tor: "https://example.com/tor"}, Log: quietLog()}))
	s.SetTelegram(telegrambot.NewStore(pool, keys))
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	admin := &client{t: t, h: e.h, bearer: createKey(t, owner, "ci", "admin")}
	viewer := &client{t: t, h: e.h, bearer: createKey(t, owner, "ro", "viewer")}
	want := func(c *client, method, path string, body any, code int) string {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != code {
			t.Fatalf("%s %s: %d, want %d: %s", method, path, rec.Code, code, rec.Body)
		}
		return rec.Body.String()
	}

	obs := func(rule string, key byte, c map[string]string) security.Observation {
		return security.Observation{Source: security.SourceRules, RuleID: rule, Kind: security.KindEvent, Severity: security.SeverityHigh, Title: rule, Subject: security.Subject{Type: "host", ID: "h1", Name: "web-1"},
			ObservedAt: time.Now(), EventKey: [16]byte{key}, Evidence: []security.Evidence{{Text: "<b>" + rule}}, Context: c, Links: []string{"ip:203.0.113.9"}, Phase: security.PhaseAccess}
	}
	_, err = store.Observe(ctx, org, []security.Observation{obs("one", 1, map[string]string{security.CtxRemoteAddress: "203.0.113.9", security.CtxCommandLine: "mysql -psecret"}), obs("two", 2, nil)})
	must(err)

	type attackPage struct {
		Total   int          `json:"total"`
		Attacks []attackJSON `json:"attacks"`
	}
	l := decode[attackPage](t, owner.do("GET", "/api/v1/security/attacks?status=open&host_id=h1", nil))
	if l.Total != 1 || l.Attacks[0].Findings != 2 || l.Attacks[0].Hosts[0] != "web-1" {
		t.Fatalf("%+v", l)
	}
	path := "/api/v1/security/attacks/" + l.Attacks[0].ID
	d := decode[attackDetailJSON](t, owner.do("GET", path, nil))
	if len(d.Members) != 2 || len(d.Timeline) != 2 || d.Members[0].AttackID != d.ID {
		t.Fatalf("%+v", d)
	}
	var one string
	for _, f := range d.Members {
		if f.RuleID == "one" {
			one = f.ID
		}
	}
	f := decode[findingDetailJSON](t, owner.do("GET", "/api/v1/security/findings/"+one, nil))
	if f.Context[security.CtxCommandLine] != "mysql -p***" || len(f.Addresses) != 1 || f.Addresses[0].Address != "203.0.113.9" || f.Addresses[0].Public {
		t.Fatalf("%+v %+v", f.Context, f.Addresses)
	}
	if body := want(owner, "POST", path+"/status", map[string]any{"status": "acknowledged"}, 200); !strings.Contains(body, `"status":"acknowledged"`) {
		t.Fatal(body)
	}
	want(owner, "POST", path+"/status", map[string]any{"status": "gone"}, 400)
	want(owner, "GET", "/api/v1/security/attacks?status=nothing", nil, 400)
	want(owner, "GET", "/api/v1/security/attacks/x", nil, 404)
	want(owner, "POST", "/api/v1/security/attacks/"+uuid.NewString()+"/status", map[string]any{"status": "resolved"}, 404)
	for _, p := range []string{"attacks", "addresses", "telegram", "exposure"} {
		want(viewer, "GET", "/api/v1/security/"+p, nil, 403)
	}

	if body := want(owner, "GET", "/api/v1/security/exposure", nil, 200); !strings.Contains(body, `"enabled":false`) || !strings.Contains(body, `"allowed":false`) || !strings.Contains(body, `"allowed_ports":[22,80,443]`) {
		t.Fatal(body) // on for everybody, and this server has no index
	}
	if body := want(owner, "PUT", "/api/v1/security/exposure", map[string]any{"enabled": true, "addresses": []string{"8.8.8.8"}, "allowed_ports": []int{443}}, 200); !strings.Contains(body, `"addresses":["8.8.8.8"],"allowed":false,"allowed_ports":[443]`) {
		t.Fatal(body)
	}
	want(owner, "PUT", "/api/v1/security/exposure", map[string]any{"enabled": true, "addresses": []string{"192.168.1.1"}}, 400)
	want(owner, "PUT", "/api/v1/security/exposure", map[string]any{}, 400)
	want(viewer, "PUT", "/api/v1/security/exposure", map[string]any{"enabled": false}, 403)

	// The key goes in and never comes out.
	key := strings.Repeat("a1", 40)
	if body := want(owner, "PUT", "/api/v1/security/addresses", map[string]any{"lookups": false, "abuseipdb_key": key}, 200); strings.Contains(body, key) || !strings.Contains(body, `"key_set":true`) ||
		!strings.Contains(body, `"lookups":false`) || !strings.Contains(body, `"list":"tor-exits"`) {
		t.Fatal(body)
	}
	want(owner, "PUT", "/api/v1/security/addresses", map[string]any{"lookups": true, "abuseipdb_key": "x"}, 400)
	want(owner, "PUT", "/api/v1/security/addresses", map[string]any{}, 400)
	if body := want(owner, "PUT", "/api/v1/security/addresses", map[string]any{"lookups": true}, 200); !strings.Contains(body, `"key_set":true`) {
		t.Fatal("a key that is not sent is kept: " + body)
	}

	// A channel without buttons cannot be linked with; a key has no Telegram account.
	channel := uuid.NewString()
	sealed, keyID, err := alert.EncryptSecrets(keys, org, channel, map[string]string{"bot_token": "1:" + strings.Repeat("x", 30)})
	must(err)
	_, err = pool.Exec(ctx, `INSERT INTO alert_channels (id, org_id, name, type, enabled, config, secrets, secrets_key_id) VALUES ($1, $2, 'ops', 'telegram', true, $3, $4, $5)`, channel, org,
		alert.ChannelConfig{Telegram: &notify.TelegramConfig{ChatID: "-5"}}, sealed, keyID)
	must(err)
	in := map[string]any{"channel_id": channel}
	want(owner, "POST", "/api/v1/security/telegram/code", in, 400)
	_, err = pool.Exec(ctx, `UPDATE alert_channels SET config = jsonb_set(config, '{telegram,buttons}', 'true') WHERE id = $1`, channel)
	must(err)
	want(admin, "POST", "/api/v1/security/telegram/code", in, http.StatusForbidden)
	if body := want(owner, "POST", "/api/v1/security/telegram/code", in, 201); !strings.Contains(body, `"command":"/link `) {
		t.Fatal(body)
	}
	if body := want(owner, "GET", "/api/v1/security/telegram", nil, 200); !strings.Contains(body, `"listening":false`) || !strings.Contains(body, `"links":[]`) {
		t.Fatal(body)
	}
	want(owner, "DELETE", "/api/v1/security/telegram/links/"+uuid.NewString(), nil, 404)
}
