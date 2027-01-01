//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

const scannerBase = "/api/v1/security/scanner"

type lockedLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedLog) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

// setupEnv is an installation with two organizations, in PostgreSQL only.
type setupEnv struct {
	*testing.T
	pool       *pgxpool.Pool
	s          *Server
	log        *lockedLog
	now        time.Time
	a, b       *client // owners
	aOrg, bOrg string
	aMail      string
}

func newSetupEnv(t *testing.T) *setupEnv {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	e := &setupEnv{T: t, log: &lockedLog{}, now: time.Now().UTC().Truncate(time.Second)}
	ctx := t.Context()
	var err error
	e.pool, err = postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 8, Application: "api-scanner-setup-test"})
	e.must(err)
	t.Cleanup(e.pool.Close)
	pms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	e.must(err)
	e.must(postgres.Migrate(ctx, e.pool, pms, quietLog()))

	log := slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc := auth.NewService(postgres.NewStore(e.pool), auth.Config{CookieSecure: true}, log)
	store := security.NewStore(e.pool, "")
	store.SetClock(func() time.Time { return e.now })
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)), "")
	e.must(err)
	store.SetKeys(kr)
	e.s = New(config.API{QueryTimeout: 10 * time.Second, MaxRows: 1000}, query.New(nil, "openlog", 10*time.Second), svc, log, nil)
	e.s.SetAccounts(svc)
	e.s.SetSecurity(store)
	e.s.SetScanner(true, scantarget.NewProver(nil))
	h := &accountEnv{h: e.s.srv.Handler}
	owner := func() (*client, string, string) {
		email, tenant := uuid.NewString()+"@example.com", "setup-"+uuid.NewString()
		_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Org " + tenant[6:10], OwnerEmail: email, OwnerPassword: ownerPassword})
		e.must(err)
		var org string
		e.must(e.pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE tenant_id = $1`, tenant).Scan(&org))
		t.Cleanup(func() { _, _ = e.pool.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1`, org) })
		return h.login(t, email, ownerPassword), org, email
	}
	e.a, e.aOrg, e.aMail = owner()
	e.b, e.bOrg, _ = owner()
	return e
}

func (e *setupEnv) must(err error) {
	e.Helper()
	if err != nil {
		e.Fatal(err)
	}
}

func (e *setupEnv) ok(c *client, method, path string, body any, want int) string {
	e.Helper()
	rec := c.do(method, scannerBase+path, body)
	if rec.Code != want {
		e.Fatalf("%s %s %v: %d %s", method, path, body, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func (e *setupEnv) code(c *client) scannerCodeJSON {
	e.Helper()
	rec := c.do("POST", scannerBase+"/codes", map[string]any{})
	if rec.Code != 201 {
		e.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return decode[scannerCodeJSON](e.T, rec)
}

// anyone is somebody without a login.
func (e *setupEnv) anyone() *client { return &client{t: e.T, h: e.s.srv.Handler} }

type enrolled struct {
	APIKey       string `json:"api_key"`
	Instance     string `json:"instance"`
	Organization string `json:"organization"`
}

func (e *setupEnv) enroll(code, instance string) (*client, enrolled) {
	e.Helper()
	rec := e.anyone().do("POST", scannerBase+"/enroll", map[string]any{"code": code, "instance": instance, "version": "1"})
	if rec.Code != 201 {
		e.Fatalf("%d %s", rec.Code, rec.Body)
	}
	x := decode[enrolled](e.T, rec)
	return &client{t: e.T, h: e.s.srv.Handler, bearer: x.APIKey}, x
}

func (e *setupEnv) refused(code, want string) {
	e.Helper()
	rec := e.anyone().do("POST", scannerBase+"/enroll", map[string]any{"code": code, "instance": "x"})
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), want) || strings.Contains(rec.Body.String(), "ola_") {
		e.Fatalf("want %q: %d %s", want, rec.Code, rec.Body)
	}
}

// keys counts the scanner keys that work in an organization.
func (e *setupEnv) keys(org string) (n int) {
	e.Helper()
	e.must(e.pool.QueryRow(e.Context(), `SELECT count(*) FROM api_keys WHERE org_id = $1 AND role = 'scanner' AND revoked_at IS NULL`, org).Scan(&n))
	return n
}

// everywhere is all that openlog wrote down: audit, settings, scanners, codes, and its log.
func (e *setupEnv) everywhere() string {
	e.Helper()
	out := e.log.String()
	for _, table := range []string{"audit_log", "security_scan_options", "security_scan_settings", "security_scanners", "security_scanner_enrollments"} {
		var s string
		e.must(e.pool.QueryRow(e.Context(), `SELECT coalesce(string_agg(x::text, ' '), '') FROM `+table+` x WHERE org_id IN ($1, $2)`, e.aOrg, e.bOrg).Scan(&s))
		out += s
	}
	return out
}

var claimBody = map[string]any{"instance": "told", "version": "1", "engines": []any{map[string]any{"scan": "trivy", "name": "Trivy", "ready": true}},
	"environment": map[string]any{"nuclei_rate": "10", "github_token": "leaked-by-mistake", "other": "x"}}

func TestAScannerIsSetUpWithACode(t *testing.T) {
	e := newSetupEnv(t)
	// Who may create one: a person in a browser, not a key and nobody without a login.
	for _, c := range []*client{{t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "admin", "admin")}, {t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "s", "scanner")}} {
		e.ok(c, "POST", "/codes", map[string]any{}, 403)
		e.ok(c, "PUT", "/options", map[string]any{}, 403)
	}
	e.ok(e.anyone(), "POST", "/codes", map[string]any{}, 401)
	before := e.keys(e.aOrg)

	code := e.code(e.a)
	if body := e.ok(e.a, "GET", "", nil, 200); !strings.Contains(body, code.ID) || strings.Contains(body, code.Code) {
		t.Fatal(body)
	}
	if body := e.ok(e.b, "GET", "", nil, 200); strings.Contains(body, code.ID) {
		t.Fatal(body)
	}
	e.ok(e.b, "DELETE", "/codes/"+code.ID, nil, 404)

	s, x := e.enroll(code.Code, "web")
	if x.Instance != "web" || !strings.HasPrefix(x.APIKey, "ola_") || e.keys(e.aOrg) != before+1 || e.keys(e.bOrg) != 0 {
		t.Fatalf("%+v, %d and %d keys", x, e.keys(e.aOrg), e.keys(e.bOrg))
	}
	e.refused(code.Code, `already used by the scanner \"web\"`)
	if e.keys(e.aOrg) != before+1 {
		t.Fatal("a replayed code made a key")
	}

	// It is there before it has asked for anything, and keeps its name whatever it says.
	body := e.ok(e.a, "GET", "", nil, 200)
	if !strings.Contains(body, `"id":"`+code.ID+`"`) || !strings.Contains(body, `"pending_code":null`) || !strings.Contains(body, `"enrolled":true`) {
		t.Fatal(body)
	}
	e.ok(s, "POST", "/claim", claimBody, 200)
	body = e.ok(e.a, "GET", "", nil, 200)
	if strings.Contains(body, `"told"`) || !strings.Contains(body, `"nuclei_rate":"10"`) || !strings.Contains(body, `"github_token":""`) || strings.Contains(body, "leaked") || strings.Contains(body, `"other"`) {
		t.Fatal(body)
	}
	// Its key does what a scanner's key does.
	e.ok(s, "GET", "", nil, 403)
	e.ok(s, "POST", "/codes", map[string]any{}, 403)

	// A second machine with the same name, and a key a person made that claims the name.
	_, y := e.enroll(e.code(e.a).Code, "web")
	if y.Instance != "web-2" {
		t.Fatalf("%+v", y)
	}
	hand := &client{t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "hand", "scanner")}
	e.ok(hand, "POST", "/claim", map[string]any{"instance": "web", "version": "9"}, 200)
	if body = e.ok(e.a, "GET", "", nil, 200); !strings.Contains(body, `"web-3"`) {
		t.Fatal(body)
	}

	// Another organization neither sees nor removes it.
	e.ok(e.b, "DELETE", "/scanners/"+code.ID, nil, 404)
	e.ok(s, "POST", "/claim", claimBody, 200)
	if body := e.ok(e.a, "DELETE", "/scanners/"+code.ID, nil, 200); !strings.Contains(body, `"key_revoked":true`) {
		t.Fatal(body)
	}
	if body := e.ok(s, "POST", "/claim", claimBody, 401); !strings.Contains(body, `"unauthenticated"`) { // what the scanner looks for
		t.Fatal(body)
	}
	e.ok(s, "GET", "/config", nil, 401)
	if body := e.ok(e.a, "GET", "", nil, 200); strings.Contains(body, code.ID) {
		t.Fatal(body)
	}
	all := e.everywhere()
	for what, secret := range map[string]string{"the code": code.Code, "the key": x.APIKey, "the other key": y.APIKey} {
		if strings.Contains(all, secret) {
			t.Errorf("%s was written down", what)
		}
	}
	for _, action := range []string{"security.scanner.code.create", "security.scanner.enroll", "security.scanner.remove", "api_key.revoke"} {
		if !strings.Contains(all, action) {
			t.Errorf("no audit entry %s", action)
		}
	}
}

func TestACodeStopsWorking(t *testing.T) {
	e := newSetupEnv(t)
	old := e.code(e.a)
	code := e.code(e.a)
	e.refused(old.Code, "a newer code replaced it")
	e.refused(code.Code[:20], "copied incompletely")
	e.ok(e.a, "DELETE", "/codes/"+code.ID, nil, 204)
	e.refused(code.Code, "not known")

	code = e.code(e.a)
	e.now = e.now.Add(security.ScannerCodeTTL)
	e.refused(code.Code, "too old")

	// Of somebody who is no longer an admin.
	code = e.code(e.a)
	_, err := e.pool.Exec(t.Context(), `UPDATE memberships SET role = 'viewer' WHERE org_id = $1`, e.aOrg)
	e.must(err)
	e.refused(code.Code, "no longer an administrator")
	if e.keys(e.aOrg) != 0 {
		t.Fatal("a refused code made a key")
	}
	// Where organizations are customers there is no scanner.
	e.s.SetScanner(false, scantarget.NewProver(nil))
	e.refused(code.Code, "not switched on")
}

func TestOnlyOneOfManyExchangesWins(t *testing.T) {
	e := newSetupEnv(t)
	code := e.code(e.a).Code
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		won  int
		rest = map[int]int{}
	)
	for i := range 8 {
		wg.Go(func() {
			rec := e.anyone().do("POST", scannerBase+"/enroll", map[string]any{"code": code, "instance": fmt.Sprintf("s%d", i)})
			mu.Lock()
			defer mu.Unlock()
			if rec.Code == 201 {
				won++
			} else {
				rest[rec.Code]++
			}
		})
	}
	wg.Wait()
	if won != 1 || rest[409] != 7 || e.keys(e.aOrg) != 1 {
		t.Fatalf("%d won, %v, %d keys", won, rest, e.keys(e.aOrg))
	}
}

func TestGuessingACodeIsLimited(t *testing.T) {
	e := newSetupEnv(t)
	for range enrollRefusalsPerIP {
		guess, err := auth.NewSecret(security.ScannerCodePrefix)
		e.must(err)
		e.refused(guess, "not known")
	}
	// Even the right one has to wait now.
	rec := e.anyone().do("POST", scannerBase+"/enroll", map[string]any{"code": e.code(e.a).Code, "instance": "x"})
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestTheGitHubTokenGoesToTheOrganizationsOwnScannerOnly(t *testing.T) {
	e := newSetupEnv(t)
	const token = "github_pat_0123456789abcdefghij"
	options := map[string]any{"nuclei_rate": 50, "disabled_scans": []string{"trivy"}, "ct_url": "off", "github_api_url": "", "github_token": token}
	s, _ := e.enroll(e.code(e.a).Code, "a")
	other, _ := e.enroll(e.code(e.b).Code, "b")
	hand := &client{t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "hand", "scanner")}
	revision := func() string {
		return decode[struct {
			Revision string `json:"config_revision"`
		}](t, s.do("POST", scannerBase+"/claim", claimBody)).Revision
	}
	r1 := revision()
	if body := e.ok(e.a, "PUT", "/options", options, 200); strings.Contains(body, token) || !strings.Contains(body, `"token_set":true`) || !strings.Contains(body, e.aMail) {
		t.Fatal(body)
	}
	if r2 := revision(); r1 == "" || r1 == r2 {
		t.Fatalf("%q, then %q", r1, r2)
	}
	if body := e.ok(s, "GET", "/config", nil, 200); !strings.Contains(body, token) || !strings.Contains(body, `"nuclei_rate":50`) || !strings.Contains(body, `"ct_url":"off"`) {
		t.Fatal(body)
	}
	if body := e.ok(hand, "GET", "/config", nil, 200); strings.Contains(body, token) || !strings.Contains(body, security.TokenNotEnrolled) {
		t.Fatal(body)
	}
	if body := e.ok(other, "GET", "/config", nil, 200); strings.Contains(body, token) || strings.Contains(body, `"nuclei_rate":50`) {
		t.Fatal(body)
	}
	for _, c := range []*client{e.a, {t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "admin", "admin")}} {
		e.ok(c, "GET", "/config", nil, 403)
		if body := e.ok(c, "GET", "", nil, 200); strings.Contains(body, token) || strings.Contains(body, "ol1:") {
			t.Fatal(body)
		}
	}
	if all := e.everywhere(); strings.Contains(all, token) {
		t.Fatal("the token was written down")
	}

	// It does not follow a changed address, neither through the API nor in the table.
	delete(options, "github_token")
	options["github_api_url"] = "https://github.example.com/api/v3"
	if body := e.ok(e.a, "PUT", "/options", options, 400); !strings.Contains(body, "https://api.github.com only") {
		t.Fatal(body)
	}
	_, err := e.pool.Exec(t.Context(), `UPDATE security_scan_options SET github_api_url = 'https://github.example.com/api/v3' WHERE org_id = $1`, e.aOrg)
	e.must(err)
	if body := e.ok(s, "GET", "/config", nil, 200); strings.Contains(body, token) || !strings.Contains(body, security.TokenUnreadable) {
		t.Fatal(body)
	}
	_, err = e.pool.Exec(t.Context(), `UPDATE security_scan_options SET github_api_url = '' WHERE org_id = $1`, e.aOrg)
	e.must(err)
	options["github_api_url"] = "https://api.github.com"
	e.ok(e.a, "PUT", "/options", options, 200) // without a token in the request the stored one stays
	if body := e.ok(s, "GET", "/config", nil, 200); !strings.Contains(body, token) {
		t.Fatal(body)
	}
	for field, bad := range map[string]any{"github_api_url": "http://api.github.com", "ct_url": "https://u:p@crt.sh", "nuclei_rate": 501, "disabled_scans": []string{"nmap"}, "github_token": "short"} {
		in := map[string]any{}
		for k, v := range options {
			in[k] = v
		}
		in[field] = bad
		if body := e.ok(e.a, "PUT", "/options", in, 400); strings.Contains(body, token) {
			t.Fatal(body)
		}
	}
	options["github_token"] = ""
	if body := e.ok(e.a, "PUT", "/options", options, 200); !strings.Contains(body, `"token_set":false`) {
		t.Fatal(body)
	}
	if body := e.ok(s, "GET", "/config", nil, 200); strings.Contains(body, token) {
		t.Fatal(body)
	}
}

func TestAScanThatIsSwitchedOffIsNotHandedOut(t *testing.T) {
	e := newSetupEnv(t)
	s, _ := e.enroll(e.code(e.a).Code, "a")
	e.ok(e.a, "PUT", "/settings", map[string]any{"enabled": true, "window": map[string]any{"start": "00:00", "end": "00:00", "days": []int{0, 1, 2, 3, 4, 5, 6}, "timezone": "UTC"},
		"max_minutes": 60, "min_qod": 70, "source_addresses": []string{}, "consent_version": security.ConsentVersion}, 200)
	e.ok(e.a, "POST", "/targets", map[string]any{"kind": "image", "ref": "nginx:1.25"}, 201)
	e.ok(e.a, "PUT", "/options", map[string]any{"disabled_scans": []string{"trivy"}}, 200)
	if body := e.ok(s, "POST", "/claim", claimBody, 200); !strings.Contains(body, `"job":null`) {
		t.Fatal(body)
	}
	// Unless the scanner's own environment says which scans it does.
	own := map[string]any{"instance": "x", "engines": claimBody["engines"], "environment": map[string]any{"scans": "trivy"}}
	if body := e.ok(s, "POST", "/claim", own, 200); !strings.Contains(body, `"scan":"trivy"`) {
		t.Fatal(body)
	}
	// Removing the scanner ends what it was doing.
	var id string
	e.must(e.pool.QueryRow(t.Context(), `SELECT id::text FROM security_scanners WHERE org_id = $1`, e.aOrg).Scan(&id))
	e.ok(e.a, "DELETE", "/scanners/"+id, nil, 200)
	e.now = e.now.Add(time.Second)
	e.must(e.s.security.SweepScanJobs(t.Context(), e.aOrg))
	if body := e.ok(e.a, "GET", "/jobs", nil, 200); strings.Contains(body, `"status":"running"`) || !strings.Contains(body, "the scanner was removed") {
		t.Fatal(body)
	}
}
