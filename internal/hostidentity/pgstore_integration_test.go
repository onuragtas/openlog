//go:build integration

// Integration tests of PGStore against a real PostgreSQL 16 (test/integration/run.sh shared).
//
//	OPENLOG_TEST_POSTGRES_DSN=postgres://… go test -tags integration -count=1 ./internal/hostidentity
package hostidentity_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/store/postgres"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/migrations"
)

func openPG(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	log := slog.New(slog.DiscardHandler)
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, Application: "openlog-identitytest"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.WaitReady(ctx, pool, log); err != nil {
		t.Fatal(err)
	}
	ms, err := postgres.LoadMigrations(migrations.Postgres, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, log); err != nil {
		t.Fatal(err)
	}
	return pool
}

type pgOrg struct {
	id, tenant string
	actor      hostidentity.Actor
}

func newPGOrg(t *testing.T, pool *pgxpool.Pool) pgOrg {
	t.Helper()
	o := pgOrg{tenant: "t" + uuid.NewString()[:8]}
	if err := pool.QueryRow(context.Background(), `INSERT INTO organizations (tenant_id, name) VALUES ($1, $1) RETURNING id::text`, o.tenant).Scan(&o.id); err != nil {
		t.Fatal(err)
	}
	o.actor = hostidentity.Actor{Email: o.tenant + "@example.com", IP: "192.0.2.1"}
	if err := pool.QueryRow(context.Background(), `INSERT INTO users (email) VALUES ($1) RETURNING id::text`, o.actor.Email).Scan(&o.actor.UserID); err != nil {
		t.Fatal(err)
	}
	return o
}

func pgRequest(t *testing.T, tenant string, k *wire.Key) hostidentity.Request {
	t.Helper()
	h, err := k.Sign(wire.Request{Method: "POST", Path: "/v1/logs", LicenseKey: "lk", BodySHA256: wire.BodyDigest(body)}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return hostidentity.Request{TenantID: tenant, LicenseKey: "lk", Method: "POST", Path: "/v1/logs",
		Header: http.Header{wire.Header: {h}}, RemoteAddr: "192.0.2.7:4711", Body: body}
}

func TestPGStoreLifecycle(t *testing.T) {
	ctx := context.Background()
	pool := openPG(t)
	st, org, stranger := hostidentity.NewPGStore(pool), newPGOrg(t, pool), newPGOrg(t, pool)
	m := hostidentity.NewManager(st)

	if o, err := m.Overview(ctx, org.id); err != nil || o.Mode != hostidentity.ModeObserve {
		t.Fatalf("default = %+v, %v", o, err)
	}
	if _, err := m.SetMode(ctx, org.id, hostidentity.ModeEnforce, org.actor); err != nil {
		t.Fatal(err)
	}
	// A verifier without a cache: every request sees the database.
	v := hostidentity.NewVerifier(st, hostidentity.Options{TTL: time.Nanosecond})
	first, second := newKey(t, "h1"), newKey(t, "h1")
	if _, ok := verify(t, v, pgRequest(t, org.tenant, first)).Verified(); !ok {
		t.Fatal("enrolment refused")
	}
	for range 3 {
		if res := verify(t, v, pgRequest(t, org.tenant, second)); res.Reason != wire.ReasonKeyMismatch {
			t.Fatalf("second key: %q", res.Reason)
		}
	}
	if refused, err := v.HostData(ctx, org.tenant, []string{"h1", "h2"}, ""); err != nil || len(refused) != 1 || !refused["h1"] {
		t.Fatalf("unsigned: %v, %v", refused, err)
	}
	// The same host id in another organization is another host.
	if _, ok := verify(t, v, pgRequest(t, stranger.tenant, second)).Verified(); !ok {
		t.Fatal("organizations share bindings")
	}
	for range 2 { // the second write adds to the first
		if err := v.Flush(ctx); err != nil {
			t.Fatal(err)
		}
		verify(t, v, pgRequest(t, org.tenant, second))
	}
	if err := v.Flush(ctx); err != nil {
		t.Fatal(err)
	}

	o, err := m.Overview(ctx, org.id)
	if err != nil || o != (hostidentity.Overview{Mode: hostidentity.ModeEnforce, Active: 1, Unapproved: 1, Pending: 1, Failing: 1}) {
		t.Fatalf("overview = %+v, %v", o, err)
	}
	for _, state := range []string{"", "pending", "failing"} {
		hosts, next, err := m.Hosts(ctx, org.id, hostidentity.HostFilter{State: state, Query: "H"})
		if err != nil || len(hosts) != 1 || next != "" {
			t.Fatalf("hosts %q = %+v, %q, %v", state, hosts, next, err)
		}
	}
	if hosts, _, err := m.Hosts(ctx, org.id, hostidentity.HostFilter{State: "revoked"}); err != nil || len(hosts) != 0 {
		t.Fatalf("revoked = %+v, %v", hosts, err)
	}
	h, err := m.Host(ctx, org.id, "h1")
	if err != nil || h.Fingerprint != first.Fingerprint() || h.EnrolledFrom != "192.0.2.7" || h.LastVerifiedAt == nil ||
		len(h.Candidates) != 1 || h.Candidates[0].Fingerprint != second.Fingerprint() || h.Candidates[0].Requests != 5 || len(h.Failures) != 2 {
		t.Fatalf("host = %+v, %v", h, err)
	}

	// Bound by first use: no passwords until somebody approves the key, and replaced or forgotten keys do not inherit it.
	if h.PasswordsAllowed || verify(t, v, pgRequest(t, org.tenant, first)).Secrets() {
		t.Fatal("passwords for a host nobody approved")
	}
	if hosts, _, err := m.Hosts(ctx, org.id, hostidentity.HostFilter{State: "unapproved"}); err != nil || len(hosts) != 1 {
		t.Fatalf("unapproved = %+v, %v", hosts, err)
	}
	if h, err = m.Approve(ctx, org.id, "h1", first.Fingerprint(), org.actor); err != nil || !h.PasswordsAllowed || h.ApprovedBy != org.actor.Email ||
		h.Fingerprint != first.Fingerprint() || len(h.Candidates) != 1 {
		t.Fatalf("approve the bound key: %+v, %v", h, err)
	}
	if !verify(t, v, pgRequest(t, org.tenant, first)).Secrets() || verify(t, v, pgRequest(t, org.tenant, second)).Secrets() {
		t.Fatal("passwords do not follow the approved key")
	}

	if _, err := m.Approve(ctx, stranger.id, "h1", first.Fingerprint(), org.actor); !errors.Is(err, hostidentity.ErrNotFound) {
		t.Fatalf("approve in another organization: %v", err)
	}
	if h, err = m.Reject(ctx, org.id, "h1", second.Fingerprint(), org.actor); err != nil || h.Candidates[0].Status != hostidentity.CandidateRejected {
		t.Fatalf("reject: %+v, %v", h, err)
	}
	if h, err = m.Approve(ctx, org.id, "h1", second.Fingerprint(), org.actor); err != nil || h.Fingerprint != second.Fingerprint() ||
		h.ApprovedBy != org.actor.Email || h.Candidates[0].Fingerprint != first.Fingerprint() || h.Candidates[0].Status != hostidentity.CandidateReplaced ||
		len(h.Failures) != 1 {
		t.Fatalf("approve: %+v, %v", h, err)
	}
	if _, ok := verify(t, v, pgRequest(t, org.tenant, second)).Verified(); !ok {
		t.Fatal("approved key refused")
	}
	if res := verify(t, v, pgRequest(t, org.tenant, first)); res.Reason != wire.ReasonKeyMismatch {
		t.Fatalf("replaced key: %q", res.Reason)
	}
	if _, err := m.Revoke(ctx, org.id, "h1", first.Fingerprint(), org.actor); !errors.Is(err, hostidentity.ErrChanged) {
		t.Fatalf("revoke a stale fingerprint: %v", err)
	}
	if h, err = m.Revoke(ctx, org.id, "h1", second.Fingerprint(), org.actor); err != nil || h.Status != hostidentity.StatusRevoked || h.RevokedAt == nil {
		t.Fatalf("revoke: %+v, %v", h, err)
	}
	if res := verify(t, v, pgRequest(t, org.tenant, second)); res.Reason != wire.ReasonRevoked {
		t.Fatalf("revoked key: %q", res.Reason)
	}
	if err := m.Forget(ctx, org.id, "h1", org.actor); err != nil {
		t.Fatal(err)
	}
	// Observations of a host that is gone are dropped, not an error.
	if err := v.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if h, err := m.Host(ctx, stranger.id, "h1"); err != nil || h.Fingerprint != second.Fingerprint() {
		t.Fatalf("the other organization's host: %+v, %v", h, err)
	}

	var actions string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ':' || target_id || ':' || actor_email, ' ' ORDER BY id) FROM audit_log WHERE org_id = $1`, org.id).Scan(&actions); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("host_identity.mode:%[1]s:%[2]s host_identity.approve:h1:%[2]s host_identity.reject:h1:%[2]s host_identity.approve:h1:%[2]s host_identity.revoke:h1:%[2]s host_identity.forget:h1:%[2]s", org.id, org.actor.Email)
	if actions != want {
		t.Fatalf("audit = %s\nwant    %s", actions, want)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, stranger.id); err != nil {
		t.Fatalf("deleting an organization: %v", err)
	}
}

func TestPGStoreEnrolmentRace(t *testing.T) {
	ctx := context.Background()
	pool := openPG(t)
	st, org := hostidentity.NewPGStore(pool), newPGOrg(t, pool)
	keys := make([][32]byte, 24)
	got := make([]hostidentity.Binding, len(keys))
	var wg sync.WaitGroup
	for i := range keys {
		keys[i] = [32]byte(newKey(t, "h1").PublicKey())
		wg.Go(func() {
			b, err := st.Enrol(ctx, hostidentity.HostKey{OrgID: org.id, HostID: "h1"}, keys[i], "", time.Now())
			if err != nil {
				t.Error(err)
			}
			got[i] = b
		})
	}
	wg.Wait()
	won := 0
	for i, b := range got {
		if b.PublicKey != got[0].PublicKey {
			t.Fatal("callers disagree about the winner")
		}
		if b.PublicKey == keys[i] {
			won++
		}
	}
	if won != 1 {
		t.Fatalf("%d winners", won)
	}
}

func TestPGStorePendingKeysAreBounded(t *testing.T) {
	ctx := context.Background()
	pool := openPG(t)
	st, org := hostidentity.NewPGStore(pool), newPGOrg(t, pool)
	host := hostidentity.HostKey{OrgID: org.id, HostID: "h1"}
	if _, err := st.Enrol(ctx, host, [32]byte(newKey(t, "h1").PublicKey()), "", time.Now()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 { // replicas writing the same host at once
		wg.Go(func() {
			o := hostidentity.Observations{Verified: map[hostidentity.HostKey]time.Time{host: time.Now().Add(time.Hour)},
				Candidates: map[hostidentity.CandidateKey]hostidentity.Tally{},
				Failures:   map[hostidentity.FailureKey]hostidentity.Tally{{HostKey: host, Reason: wire.ReasonKeyMismatch}: {Count: 30, First: time.Now(), Last: time.Now()}}}
			for i := range 30 {
				at := time.Now().Add(time.Duration(i) * time.Second)
				o.Candidates[hostidentity.CandidateKey{HostKey: host, PublicKey: [32]byte(newKey(t, "h1").PublicKey())}] = hostidentity.Tally{Count: 1, First: at, Last: at}
			}
			if err := st.WriteObservations(ctx, o); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	h, err := st.Host(ctx, org.id, "h1")
	if err != nil || len(h.Candidates) != 20 || h.Failures[0].Requests != 120 {
		t.Fatalf("%d pending keys, failures %+v, %v", len(h.Candidates), h.Failures, err)
	}
	if err := st.WriteObservations(ctx, hostidentity.Observations{Candidates: map[hostidentity.CandidateKey]hostidentity.Tally{
		{HostKey: host, PublicKey: [32]byte(newKey(t, "h1").PublicKey())}: {Count: 1, First: time.Now(), Last: time.Now().Add(time.Hour)}}}); err != nil {
		t.Fatal(err)
	}
	if h, err = st.Host(ctx, org.id, "h1"); err != nil || len(h.Candidates) != 20 {
		t.Fatalf("%d pending keys, %v", len(h.Candidates), err)
	}
}
