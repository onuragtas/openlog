//go:build integration

package security

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

const checkHost = "host-db-1"

func rowsCheck(name string) CheckDefinition {
	return CheckDefinition{Name: name, Severity: SeverityCritical, HostID: checkHost, Remediation: "Ask the payments team.",
		Query: &customcheck.Query{Kind: customcheck.KindRows, Database: "shop", SQL: "SELECT id, amount FROM wallet", Columns: []customcheck.Column{{Name: "id"}, {Name: "amount"}}}}
}

// host plays the agent: it offers the database shop and sends results.
func (e *env) host(in customcheck.Request) *customcheck.Response {
	e.Helper()
	in.HostID, in.HostName = checkHost, "db-1"
	if in.Databases == nil {
		in.Databases = []customcheck.Database{{Name: "shop", Engine: "postgresql", RemoteSQL: true, Values: "shown"}}
	}
	out, err := e.s.ExchangeChecks(e.ctx, e.tenant, &in)
	e.must(err)
	return out
}

func (e *env) result(id string, version int, status string, change ...func(*customcheck.Result)) {
	e.Helper()
	r := customcheck.Result{Check: id, Version: version, StartedAt: e.clock(), Status: status}
	for _, f := range change {
		f(&r)
	}
	e.host(customcheck.Request{Results: []customcheck.Result{r}})
}

func withRows(rows ...[]string) func(*customcheck.Result) {
	return func(r *customcheck.Result) {
		r.RowCount = len(rows)
		for _, v := range rows {
			r.Rows = append(r.Rows, customcheck.Row{Key: "key-" + v[0] + strings.Repeat("0", 20), Values: v})
		}
	}
}

// listening makes silence count: an ingest has been running for long.
func (e *env) listening() {
	e.exec(`INSERT INTO ingest_liveness (instance, since, last_at) VALUES ('checks-test', $1, $2) ON CONFLICT (instance) DO UPDATE SET since = EXCLUDED.since, last_at = EXCLUDED.last_at`,
		e.clock().Add(-24*time.Hour), e.clock())
}

func (e *env) states(en *Engine) {
	e.Helper()
	e.listening()
	rules, err := e.s.sensorRules(e.ctx, e.org)
	e.must(err)
	run := &sensorRun{e: en, st: &sensorStream{OrgID: e.org, TenantID: e.tenant}, rules: rules, now: e.clock()}
	e.must(run.checkStates(e.ctx))
}

// checkState is the status of the findings of a rule; "" = there is none.
func (e *env) checkState(rule string) string {
	e.Helper()
	var s string
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT coalesce(min(status), '') FROM security_findings WHERE org_id = $1 AND rule_id = $2`, e.org, rule).Scan(&s))
	return s
}

func TestACustomCheckOpensAndClosesItsFinding(t *testing.T) {
	e := newEnv(t)
	c, err := e.s.CreateCheck(e.ctx, e.org, "wallet-balance", rowsCheck("Balance does not match"), e.actor)
	e.must(err)
	if c.Version != 1 || c.State != nil || !c.Enabled {
		t.Fatalf("%+v", c)
	}
	got := e.host(customcheck.Request{})
	if len(got.Checks) != 1 || got.Checks[0].SQL != "SELECT id, amount FROM wallet" || got.PollSeconds != pollRemote {
		t.Fatalf("%+v", got)
	}
	if again := e.host(customcheck.Request{Revision: got.Revision}); again.Checks != nil || again.Revision != got.Revision {
		t.Fatalf("sent again though nothing changed: %+v", again)
	}
	// A host that does not allow it sees neither the query nor its columns.
	closed := e.host(customcheck.Request{Databases: []customcheck.Database{{Name: "shop", Engine: "postgresql"}}})
	if closed.Checks[0].SQL != "SELECT 1" || closed.PollSeconds != pollHost {
		t.Fatalf("%+v", closed)
	}

	e.result("wallet-balance", 1, customcheck.StatusOK)
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, e.org); n != 0 {
		t.Fatal("a clean result opened a finding")
	}
	e.advance(time.Minute)
	e.result("wallet-balance", 1, customcheck.StatusViolated, withRows([]string{"17", "120.50"}, []string{"18", "password=hunter2"}))
	f := e.only()
	if f.Kind != KindState || f.Severity != SeverityCritical || f.Source != SourceChecks || f.RuleID != "wallet-balance" || f.Subject.ID != checkHost || f.Subject.Name != "db-1" {
		t.Fatalf("%+v", f)
	}
	if f.Evidence[0].Text != "2 rows" || f.Evidence[1].Text != "id=17, amount=120.50" || strings.Contains(f.Evidence[2].Text, "hunter2") {
		t.Fatalf("%+v", f.Evidence)
	}
	// An error and a result that comes late say nothing about the data.
	e.advance(time.Minute)
	e.result("wallet-balance", 1, customcheck.StatusError, func(r *customcheck.Result) { r.Error = "sqlstate_57014" })
	e.result("wallet-balance", 1, customcheck.StatusOK, func(r *customcheck.Result) { r.StartedAt = e.clock().Add(-10 * time.Minute) })
	if f := e.only(); f.Status != StatusOpen {
		t.Fatalf("closed by %+v", f)
	}
	// One from another host, or of another version, does nothing at all.
	other := customcheck.Request{HostID: "host-2", HostName: "x", Results: []customcheck.Result{{Check: "wallet-balance", Version: 1, StartedAt: e.clock(), Status: customcheck.StatusOK}}}
	_, err = e.s.ExchangeChecks(e.ctx, e.tenant, &other)
	e.must(err)
	e.advance(time.Minute)
	e.result("wallet-balance", 7, customcheck.StatusOK)
	if f := e.only(); f.Status != StatusOpen {
		t.Fatalf("closed by %+v", f)
	}
	e.advance(time.Minute)
	e.result("wallet-balance", 1, customcheck.StatusOK)
	if f := e.only(); f.Status != StatusResolved || f.ResolveReason != "fixed" {
		t.Fatalf("%+v", f)
	}
	e.advance(time.Minute)
	e.result("wallet-balance", 1, customcheck.StatusOK)
	_, runs, err := e.s.CheckHistory(e.ctx, e.org, "wallet-balance")
	e.must(err)
	if len(runs) != 4 || runs[0].Runs != 2 || runs[1].Error != "sqlstate_57014" || runs[2].Rows != 2 {
		t.Fatalf("%+v", runs)
	}
}

func TestEventsOfACheckAreReportedOnceEach(t *testing.T) {
	e := newEnv(t)
	d := rowsCheck("New administrator")
	d.Query.Kind, d.Query.SQL = customcheck.KindEvents, "SELECT id, amount FROM admins WHERE at > '{since}'"
	_, err := e.s.CreateCheck(e.ctx, e.org, "new-admin", d, e.actor)
	e.must(err)
	e.result("new-admin", 1, customcheck.StatusViolated, withRows([]string{"7", "a"}, []string{"***1326", "b"}))
	e.advance(5 * time.Minute)
	e.result("new-admin", 1, customcheck.StatusViolated, withRows([]string{"7", "a"}, []string{"***1326", "b"}, []string{"9", "c"}))
	e.advance(5 * time.Minute)
	e.result("new-admin", 1, customcheck.StatusOK)
	l, n, err := e.s.List(e.ctx, e.org, Filter{Limit: 10, Sort: "title", Asc: true})
	e.must(err)
	items := []string{}
	for _, f := range l {
		if f.Kind != KindEvent || f.Status != StatusOpen || f.Occurrences != 1 {
			t.Errorf("%+v", f)
		}
		items = append(items, f.Item)
	}
	slices.Sort(items)
	if n != 3 || !slices.Equal(items, []string{"id=***1326 #key-***13260", "id=7", "id=9"}) {
		t.Fatalf("%q", items)
	}
}

func TestACheckThatDoesNotRunIsAFinding(t *testing.T) {
	e := newEnv(t)
	en := NewEngine(e.s, nil, EngineOptions{Log: quiet(), Now: e.clock})
	_, err := e.s.CreateCheck(e.ctx, e.org, "balance", rowsCheck("Balance"), e.actor)
	e.must(err)
	e.states(en)
	if e.checkState("openlog.check-silent") != "" {
		t.Fatal("silent at once")
	}
	e.advance(21 * time.Minute) // two intervals and ten minutes
	e.states(en)
	if e.checkState("openlog.check-silent") != StatusOpen {
		t.Fatal("a check no host ever ran is not reported")
	}
	if c, err := e.s.GetCheck(e.ctx, e.org, "balance"); err != nil || !c.Silent || c.Findings != 1 {
		t.Fatalf("%+v %v", c, err)
	}
	e.result("balance", 1, customcheck.StatusError, func(r *customcheck.Result) { r.Error = "sqlstate_42P01" })
	e.states(en)
	if e.checkState("openlog.check-silent") != StatusResolved || e.checkState("openlog.check-failed") != "" {
		t.Fatal("the first failure is not news, and the check is no longer silent")
	}
	e.advance(5 * time.Minute)
	e.result("balance", 1, customcheck.StatusError, func(r *customcheck.Result) { r.Error = "sqlstate_42P01" })
	e.states(en)
	if e.checkState("openlog.check-failed") != StatusOpen {
		t.Fatal("two failures in a row are not reported")
	}
	e.advance(5 * time.Minute)
	e.result("balance", 1, customcheck.StatusOK)
	e.states(en)
	if e.checkState("openlog.check-failed") != StatusResolved {
		t.Fatal("it runs again")
	}
	// Switched off is not silent, and nothing is reported for a while after it is switched on.
	e.must(e.s.SetCheckEnabled(e.ctx, e.org, "balance", false, e.actor))
	e.advance(3 * time.Hour)
	e.states(en)
	e.must(e.s.SetCheckEnabled(e.ctx, e.org, "balance", true, e.actor))
	e.states(en)
	if e.checkState("openlog.check-silent") != StatusResolved {
		t.Fatal("a check that was switched off is silent")
	}
}

func TestVersionsOfACheck(t *testing.T) {
	e := newEnv(t)
	_, err := e.s.CreateCheck(e.ctx, e.org, "balance", rowsCheck("One"), e.actor)
	e.must(err)
	c, err := e.s.UpdateCheck(e.ctx, e.org, "balance", 1, rowsCheck("Two"), e.actor)
	e.must(err)
	if c.Version != 2 || c.Definition.Name != "Two" {
		t.Fatalf("%+v", c)
	}
	if _, err := e.s.UpdateCheck(e.ctx, e.org, "balance", 1, rowsCheck("Three"), e.actor); !errors.Is(err, ErrConflict) {
		t.Fatalf("somebody else's change was overwritten: %v", err)
	}
	if c, err = e.s.UpdateCheck(e.ctx, e.org, "balance", 2, rowsCheck("Two"), e.actor); err != nil || c.Version != 2 {
		t.Fatalf("nothing changed, and there is version %d %v", c.Version, err)
	}
	c, err = e.s.RestoreCheck(e.ctx, e.org, "balance", 1, e.actor)
	e.must(err)
	versions, _, err := e.s.CheckHistory(e.ctx, e.org, "balance")
	e.must(err)
	if c.Version != 3 || c.Definition.Name != "One" || len(versions) != 3 || *versions[0].RestoredFrom != 1 || versions[1].Definition.Name != "Two" {
		t.Fatalf("%+v %+v", c, versions)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND target_id = 'balance' AND action IN ('security.check.create', 'security.check.update', 'security.check.restore')
		AND actor_user_id = $2`, e.org, e.user); n != 3 {
		t.Fatalf("%d audit entries", n)
	}
	other := newEnv(t)
	if _, err := other.s.GetCheck(e.ctx, other.org, "balance"); !errors.Is(err, ErrNotFound) {
		t.Fatal("another organization reads the check")
	}
	var ve *ValidationError
	for _, id := range []string{"openlog.x", "host.x", "Bad Id"} {
		if _, err := e.s.CreateCheck(e.ctx, e.org, id, rowsCheck("x"), e.actor); !errors.As(err, &ve) {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestChecksDefinedOnTheHost(t *testing.T) {
	e := newEnv(t)
	h := customcheck.HostCheck{Name: "balance", Title: "Balance", Severity: "high", Kind: "rows", Database: "shop", Columns: []customcheck.Column{{Name: "id"}},
		IntervalSeconds: 300, TimeoutSeconds: 5}
	out := e.host(customcheck.Request{Checks: []customcheck.HostCheck{h}})
	if len(out.Checks) != 0 {
		t.Fatalf("the host was sent its own check: %+v", out.Checks)
	}
	id := hostCheckID(checkHost, "balance")
	c, err := e.s.GetCheck(e.ctx, e.org, id)
	e.must(err)
	if c.Origin != OriginHost || c.Definition.Query.SQL != "" || c.Definition.Severity != "high" {
		t.Fatalf("%+v", c)
	}
	var ve *ValidationError
	if _, err := e.s.UpdateCheck(e.ctx, e.org, id, 1, rowsCheck("x"), e.actor); !errors.As(err, &ve) {
		t.Fatalf("edited here: %v", err)
	}
	e.host(customcheck.Request{Checks: []customcheck.HostCheck{h}, Results: []customcheck.Result{{Host: "balance", StartedAt: e.clock(), Status: "violated", RowCount: 1,
		Rows: []customcheck.Row{{Key: "k", Values: []string{"5"}}}}}})
	if f := e.only(); f.RuleID != id || f.Severity != "high" {
		t.Fatalf("%+v", f)
	}
	h.Severity = "low"
	e.host(customcheck.Request{Checks: []customcheck.HostCheck{h}})
	if c, err = e.s.GetCheck(e.ctx, e.org, id); err != nil || c.Version != 2 || c.Definition.Severity != "low" {
		t.Fatalf("%+v %v", c, err)
	}
	// Taken out of the file it goes silent instead of disappearing.
	en := NewEngine(e.s, nil, EngineOptions{Log: quiet(), Now: e.clock})
	e.advance(time.Hour)
	e.host(customcheck.Request{})
	e.states(en)
	if e.checkState("openlog.check-silent") != StatusOpen {
		t.Fatal("a check that was taken out of the file is not missed")
	}
}

func TestTestNow(t *testing.T) {
	e := newEnv(t)
	q := *rowsCheck("x").Query
	var ve *ValidationError
	if _, err := e.s.TestCheck(e.ctx, e.org, checkHost, q, e.actor); !errors.As(err, &ve) {
		t.Fatalf("a host nobody knows: %v", err)
	}
	e.host(customcheck.Request{Databases: []customcheck.Database{{Name: "shop", Engine: "postgresql"}}})
	if _, err := e.s.TestCheck(e.ctx, e.org, checkHost, q, e.actor); !errors.As(err, &ve) || ve.Field != "query.database" {
		t.Fatalf("a database that does not allow it: %v", err)
	}
	e.host(customcheck.Request{})
	x, err := e.s.TestCheck(e.ctx, e.org, checkHost, q, e.actor)
	e.must(err)
	out := e.host(customcheck.Request{})
	if len(out.Tests) != 1 || out.Tests[0].ID != x.ID || out.Tests[0].SQL != q.SQL || out.PollSeconds != pollTesting {
		t.Fatalf("%+v", out.Tests)
	}
	if out = e.host(customcheck.Request{}); len(out.Tests) != 0 {
		t.Fatal("a test runs twice")
	}
	e.host(customcheck.Request{Tests: []customcheck.Result{{Check: x.ID, StartedAt: e.clock(), Status: "violated", RowCount: 1, Rows: []customcheck.Row{{Key: "k", Values: []string{"5", "1"}}}}}})
	got, err := e.s.GetCheckTest(e.ctx, e.org, x.ID, e.user)
	e.must(err)
	if got.Status != "done" || got.Result.Rows[0].Values[0] != "5" || len(got.Columns) != 2 {
		t.Fatalf("%+v", got)
	}
	if _, err := e.s.GetCheckTest(e.ctx, e.org, x.ID, newEnv(t).user); !errors.Is(err, ErrNotFound) {
		t.Fatal("somebody else reads the rows")
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, e.org); n != 0 {
		t.Fatal("a test opened a finding")
	}
	x, err = e.s.TestCheck(e.ctx, e.org, checkHost, q, e.actor)
	e.must(err)
	e.advance(checkTestExpires + time.Second)
	if out = e.host(customcheck.Request{}); len(out.Tests) != 0 {
		t.Fatal("a test runs when nobody waits for it any more")
	}
	if got, err = e.s.GetCheckTest(e.ctx, e.org, x.ID, e.user); err != nil || got.Status != "expired" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestInspectionOfAnAudit(t *testing.T) {
	e := newEnv(t)
	en := NewEngine(e.s, nil, EngineOptions{Log: quiet(), Now: e.clock})
	d := CheckDefinition{Name: "Shop", HostID: checkHost, Watch: &DatabaseWatch{Engine: EnginePostgreSQL, Database: "shop", Inspect: "shop", Tables: []string{"payout"},
		Writers: []string{"shop_app@192.0.2.10"}, DecoyTables: []DecoyTable{{Name: "old"}}}}
	_, err := e.s.CreateCheck(e.ctx, e.org, "shop-db", d, e.actor)
	e.must(err)
	out := e.host(customcheck.Request{})
	if len(out.Inspections) != 1 || !slices.Equal(out.Inspections[0].DecoyTables, []string{"old"}) {
		t.Fatalf("%+v", out)
	}
	problems := func(p ...customcheck.Problem) func(*customcheck.Result) {
		return func(r *customcheck.Result) { r.Problems = p }
	}
	e.result("shop-db", 1, customcheck.StatusViolated, problems(customcheck.Problem{Code: customcheck.ProblemTableNotAudited, Subject: "payout"}, customcheck.Problem{Code: customcheck.ProblemDecoyTableMissing, Subject: "old"}))
	e.states(en)
	if e.checkState("openlog.database-audit-off") != StatusOpen || e.checkState("openlog.database-audit-setup") != StatusOpen {
		t.Fatal("what is wrong with the audit is not reported")
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = 'openlog.database-audit-off' AND severity = 'critical'`, e.org); n != 1 {
		t.Fatal(n)
	}
	e.advance(5 * time.Minute)
	e.result("shop-db", 1, customcheck.StatusOK)
	e.states(en)
	if e.checkState("openlog.database-audit-off") != StatusResolved || e.checkState("openlog.database-audit-setup") != StatusResolved {
		t.Fatal("put right, and still open")
	}
}

func TestDatabaseWatchReadsTheLog(t *testing.T) {
	e := newEngineEnv(t)
	en := e.engine("a")
	d := CheckDefinition{Name: "Shop", HostID: checkHost, Watch: &DatabaseWatch{Engine: EnginePostgreSQL, Database: "shop", Tables: []string{"payout"},
		Writers: []string{"shop_app@192.0.2.10"}, QuietMinutes: 30}}
	_, err := e.s.CreateCheck(e.ctx, e.org, "shop-db", d, e.actor)
	e.must(err)
	c := d
	c.Watch = &DatabaseWatch{Engine: EnginePostgreSQL, Database: "pay", Container: "pg-pay", Tables: []string{"ledger"}, Writers: []string{"pay@192.0.2.20"}}
	_, err = e.s.CreateCheck(e.ctx, e.org, "pay-db", c, e.actor)
	e.must(err)
	rounds := func(d time.Duration) {
		t.Helper()
		e.advance(d)
		for i := 0; i < 200; i++ {
			_, err := en.RunOnce(e.ctx)
			e.must(err)
			if e.count(`SELECT count(*) FROM security_database_streams WHERE org_id = $1 AND next_run_at > $2`, e.org, e.clock()) == 1 {
				break
			}
		}
		if n := e.count(`SELECT count(*) FROM security_database_streams WHERE org_id = $1 AND last_error <> ''`, e.org); n != 0 {
			t.Fatal("evaluation failed")
		}
	}
	line := func(at time.Time, who, table string) LogRecord {
		return LogRecord{At: at, HostID: checkHost, HostName: "db-1", Body: at.Format("2006-01-02 15:04:05.000") + " UTC [72] " + who + " LOG:  AUDIT: OBJECT,1,1,WRITE,UPDATE,TABLE," + table + ",<not logged>,<not logged>",
			Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/var/log/postgresql/postgresql-17-main.log"}}
	}
	rounds(0)
	e.advance(time.Minute)
	elsewhere := line(e.clock(), "postgres@shop [local]", "public.payout")
	elsewhere.HostID = "host-other"
	e.logs([]LogRecord{line(e.clock(), "shop_app@shop 192.0.2.10", "public.payout"), line(e.clock(), "postgres@shop [local]", "public.payout"), elsewhere})
	e.exec(`SELECT 1`)
	b, err := e.conn.PrepareBatch(e.ctx, "INSERT INTO openlog.logs_local (tenant_id, timestamp, observed_timestamp, service_name, host_id, host_name, body, attributes, resource_attributes)")
	e.must(err)
	for _, name := range []string{"pg-pay", "something-else"} {
		r := line(e.clock(), "postgres@pay [local]", "public.ledger")
		e.must(b.Append(e.tenant, r.At, r.At, "", r.HostID, r.HostName, r.Body, map[string]string{attrLogSource: "container"}, map[string]string{attrContainer: name}))
	}
	e.must(b.Send())
	rounds(time.Minute)
	rounds(time.Minute) // the overlap is read again
	e.want("openlog.database-write", checkHost+" pay-db: postgres@local public.ledger x1", checkHost+" shop-db: postgres@local public.payout x1")
	// A line that arrives an hour late.
	late := e.clock().Add(time.Minute)
	e.advance(time.Hour)
	rounds(time.Minute)
	e.logs([]LogRecord{line(late, "root2@shop 203.0.113.5", "public.payout")})
	rounds(6 * time.Minute)
	e.want("openlog.database-write", checkHost+" pay-db: postgres@local public.ledger x1", checkHost+" shop-db: postgres@local public.payout x1", checkHost+" shop-db: root2@203.0.113.5 public.payout x1")
	// The log has said nothing since.
	e.states(en)
	if e.checkState("openlog.database-audit-silent") != StatusOpen {
		t.Fatal("the log went silent and nobody says so")
	}
	e.logs([]LogRecord{line(e.clock(), "shop_app@shop 192.0.2.10", "public.payout")})
	rounds(time.Minute)
	e.states(en)
	if e.checkState("openlog.database-audit-silent") != StatusResolved {
		t.Fatal("the log speaks again")
	}
	// Without who and from where, the lines cannot be judged, and that is a finding.
	r := line(e.clock(), "", "public.payout")
	e.logs([]LogRecord{r})
	rounds(time.Minute)
	e.states(en)
	if e.checkState("openlog.database-audit-off") != StatusOpen {
		t.Fatal("lines that name nobody are passed over")
	}
}
