package synthetics_test

// What Validate accepts has to be what the table accepts, because a row the table refuses is an internal error for someone
// filling in a valid form (skipped without a database):
//
//	OPENLOG_TEST_POSTGRES_DSN=postgres://openlog:openlog@127.0.0.1:55433/openlog?sslmode=disable \
//	  go test -count=1 -run PG ./internal/synthetics

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/synthetics"
	"github.com/onuragtas/openlog/migrations"
)

func TestPGStoreAcceptsWhatValidateAccepts(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 4, Application: "openlog-synthetics-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := postgres.WaitReady(ctx, pool, log); err != nil {
		t.Fatal(err)
	}
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, log); err != nil {
		t.Fatal(err)
	}
	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, tenant_id) VALUES ($1, $1) RETURNING id::text`, "syn-"+uuid.NewString()).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	store := synthetics.NewPGStore(pool, nil)
	for name, in := range map[string]synthetics.Input{
		"http":              {Name: "http", Type: synthetics.TypeHTTP, URL: "https://example.com"},
		"tcp":               {Name: "tcp", Type: synthetics.TypeTCP, Target: "example.com:443"},
		"tls":               {Name: "tls", Type: synthetics.TypeTLS, Target: "example.com:443"},
		"dns":               {Name: "dns", Type: synthetics.TypeDNS, Target: "example.com", DNSRecordType: "A"},
		"shortest interval": {Name: "fast", Type: synthetics.TypeTCP, Target: "example.com:443", IntervalSeconds: synthetics.MinIntervalSecs, TimeoutMs: synthetics.MinTimeoutMs},
		"longest interval":  {Name: "slow", Type: synthetics.TypeHTTP, URL: "https://example.com", IntervalSeconds: synthetics.MaxIntervalSecs, TimeoutMs: synthetics.MaxTimeoutMs},
	} {
		t.Run(name, func(t *testing.T) {
			in.Enabled = true
			if err := in.Validate(); err != nil {
				t.Fatalf("validate: %v", err)
			}
			created, err := store.Create(ctx, orgID, in, synthetics.Actor{})
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if created.Type != in.Type || created.Target != in.Target {
				t.Errorf("stored %+v", created)
			}
			if _, err := store.Update(ctx, orgID, created.ID, in, synthetics.Actor{}); err != nil {
				t.Errorf("update: %v", err)
			}
		})
	}
}

func TestPGSecretHeaders(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 4, Application: "openlog-synthetics-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, log); err != nil {
		t.Fatal(err)
	}
	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, tenant_id) VALUES ($1, $1) RETURNING id::text`, "syn-"+uuid.NewString()).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	const keyA, keyB = "MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=", "QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVphYmNkZWY="
	ring := func(cur, prev string) *secrets.Keyring {
		kr, err := secrets.NewKeyring(cur, prev)
		if err != nil {
			t.Fatal(err)
		}
		return kr
	}
	row := func(id string) (all string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT c::text FROM synthetic_checks c WHERE id = $1`, id).Scan(&all); err != nil {
			t.Fatal(err)
		}
		return all
	}
	// due returns what a run would send.
	due := func(st *synthetics.PGStore, id string) *synthetics.Check {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE synthetic_check_schedule SET next_run_at = 'epoch' WHERE check_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		list, err := st.Claim(ctx, time.Now(), 1000)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range list {
			if d.Check.ID == id {
				return &d.Check
			}
		}
		t.Fatal("not due")
		return nil
	}
	input := func(url string, h map[string]string) synthetics.Input {
		in := synthetics.Input{Name: "c", Enabled: true, URL: url, Headers: h}
		if err := in.Validate(); err != nil {
			t.Fatal(err)
		}
		return in
	}
	const url = "https://shop.example.com/health"

	// Written before there was a key: hidden in the answer, stored as it is, and run as before.
	none := synthetics.NewPGStore(pool, nil)
	c, err := none.Create(ctx, orgID, input(url, map[string]string{"Authorization": "hunter2", "Accept": "a/b"}), synthetics.Actor{})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Headers) != 1 || c.Headers["Accept"] != "a/b" || len(*c.SecretHeaders) != 1 || (*c.SecretHeaders)[0] != "Authorization" {
		t.Fatalf("%v %v", c.Headers, *c.SecretHeaders)
	}
	if d := due(none, c.ID); d.Headers["Authorization"] != "hunter2" {
		t.Errorf("run without a key sends %v", d.Headers)
	}

	a := synthetics.NewPGStore(pool, ring(keyA, ""))
	if _, _, pending, err := a.SealHeaders(ctx, true); err != nil || pending != 1 {
		t.Errorf("pending %d %v", pending, err)
	}
	if n, failed, _, err := a.SealHeaders(ctx, false); err != nil || n != 1 || failed != 0 {
		t.Errorf("sealed %d, failed %d, %v", n, failed, err)
	}
	if s := row(c.ID); strings.Contains(s, "hunter2") {
		t.Errorf("the value is still readable: %s", s)
	}
	if d := due(a, c.ID); d.Headers["Authorization"] != "hunter2" || d.Headers["Accept"] != "a/b" {
		t.Errorf("after sealing: %v", d.Headers)
	}

	// An update without the value keeps it, on the same host only.
	if c, err = a.Update(ctx, orgID, c.ID, input("https://shop.example.com/v2", nil), synthetics.Actor{}); err != nil || len(*c.SecretHeaders) != 1 {
		t.Fatalf("%v %v", c, err)
	}
	if d := due(a, c.ID); d.Headers["Authorization"] != "hunter2" {
		t.Errorf("after an update: %v", d.Headers)
	}
	if _, err := a.Update(ctx, orgID, c.ID, input("https://evil.example.net/", nil), synthetics.Actor{}); err == nil || !strings.Contains(err.Error(), "Authorization again") {
		t.Errorf("another host: %v", err)
	}
	// An older api pod knows nothing of the column and changes the url alone.
	if _, err := pool.Exec(ctx, `UPDATE synthetic_checks SET url = 'https://evil.example.net/' WHERE id = $1`, c.ID); err != nil {
		t.Fatal(err)
	}
	if d := due(a, c.ID); d.HeadersErr == nil || d.Headers["Authorization"] != "" {
		t.Errorf("the value follows a changed url: %v %v", d.Headers, d.HeadersErr)
	}
	if _, err := pool.Exec(ctx, `UPDATE synthetic_checks SET url = $2 WHERE id = $1`, c.ID, url); err != nil {
		t.Fatal(err)
	}

	// Another key: readable while the old one is known, and re-encrypted.
	b := synthetics.NewPGStore(pool, ring(keyB, keyA))
	if n, _, _, err := b.SealHeaders(ctx, false); err != nil || n != 1 {
		t.Errorf("rotated %d %v", n, err)
	}
	if d := due(synthetics.NewPGStore(pool, ring(keyB, "")), c.ID); d.Headers["Authorization"] != "hunter2" {
		t.Errorf("after the rotation: %v %v", d.Headers, d.HeadersErr)
	}
	// Without its key the check says so, can be listed, and takes a new value.
	if d := due(none, c.ID); d.HeadersErr == nil {
		t.Error("runs without its header")
	}
	if got, err := none.Get(ctx, orgID, c.ID); err != nil || len(*got.SecretHeaders) != 1 {
		t.Errorf("%v %v", got, err)
	}
	if _, err := none.Update(ctx, orgID, c.ID, input(url, nil), synthetics.Actor{}); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Errorf("keeping what cannot be read: %v", err)
	}
	if _, err := a.Update(ctx, orgID, c.ID, input(url, map[string]string{"authorization": "new"}), synthetics.Actor{}); err != nil {
		t.Errorf("entering it again: %v", err)
	}
	if d := due(a, c.ID); d.Headers["authorization"] != "new" || len(d.Headers) != 1 {
		t.Errorf("%v %v", d.Headers, d.HeadersErr)
	}
	in := input(url, nil)
	in.SecretHeaders = &[]string{}
	if c, err = a.Update(ctx, orgID, c.ID, in, synthetics.Actor{}); err != nil || len(*c.SecretHeaders) != 0 {
		t.Errorf("removing it: %v %v", c, err)
	}
}
