package customcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/internal/sqlcheck"
	"github.com/onuragtas/openlog/libs/release/customcheck"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

func TestWhatLeavesTheHost(t *testing.T) {
	for in, want := range map[string]string{
		"order 4711":                           "order 4711",
		"ada@example.com paid":                 "***@example.com paid",
		"DE89 3704 0044 0532 0130 00":          "***0 00",
		"TR330006100519786457841326":           "***1326",
		"TR330006100519786457841327":           "TR330006100519786457841327", // not an IBAN: the check digits are wrong
		"4111 1111 1111 1111":                  "***1111",
		"4111111111111112":                     "4111111111111112",
		"1734567890123456789":                  "1734567890123456789", // a generated id
		"c0ffee00-1111-4111-8111-111111111111": "c0ffee00-1111-4111-8111-111111111111",
	} {
		if got := show(nil, &in, "", customcheck.ValuesShown); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	v := "alice-wallet-77"
	key := []byte("k")
	if got := show(key, &v, customcheck.MaskPartial, customcheck.ValuesShown); got != "***t-77" {
		t.Error(got)
	}
	if got := show(key, &v, "", customcheck.ValuesMasked); got != "***t-77" {
		t.Errorf("the host masks what the check does not: %q", got)
	}
	if got := show(key, &v, customcheck.MaskHash, customcheck.ValuesShown); len(got) != 13 || got == show([]byte("other"), &v, customcheck.MaskHash, "") {
		t.Error(got)
	}
}

type fakeServer struct {
	t      *testing.T
	got    []customcheck.Request
	answer customcheck.Response
	status int
}

func (f *fakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(hostidentity.Header) == "" || r.Header.Get("openlog-license-key") != "lic" {
		f.t.Error("the request is not signed")
	}
	var in customcheck.Request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		f.t.Error(err)
	}
	f.got = append(f.got, in)
	if f.status != 0 {
		w.WriteHeader(f.status)
		return
	}
	_ = json.NewEncoder(w).Encode(f.answer)
}

func (f *fakeServer) last() customcheck.Request { return f.got[len(f.got)-1] }

func text(s string) sqlcheck.Cell { return &s }

func testManager(t *testing.T, cfg *config.CustomChecks) (*Manager, *fakeServer, *time.Time) {
	t.Helper()
	srv := &fakeServer{t: t}
	hs := httptest.NewServer(srv)
	t.Cleanup(hs.Close)
	dir := t.TempDir()
	key, _, err := hostidentity.LoadOrCreate(filepath.Join(dir, "identity"), "host-1")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	m := New(Options{Config: cfg, Endpoint: hs.URL, LicenseKey: "lic", HostID: "host-1", StateDir: dir, Identity: key, Log: slog.New(slog.DiscardHandler),
		Now: func() time.Time { return now }})
	return m, srv, &now
}

func (m *Manager) runAll(t *testing.T) {
	t.Helper()
	for _, j := range m.jobs {
		m.runJob(t.Context(), j)
	}
}

func TestSQLFromOpenlogNeedsTheHostsPermission(t *testing.T) {
	cfg := &config.CustomChecks{Databases: []config.CustomCheckDatabase{{Name: "closed", Engine: "postgresql"}, {Name: "open", Engine: "postgresql", SQLFromOpenlog: true}}}
	m, srv, _ := testManager(t, cfg)
	var ran []string
	m.rows = func(_ context.Context, c *config.SQLCheck, _ string, _ []customcheck.Column, _ time.Time, _ int) ([][]sqlcheck.Cell, error) {
		ran = append(ran, c.Name)
		return nil, nil
	}
	q := func(db string) customcheck.Query {
		return customcheck.Query{Kind: customcheck.KindRows, Database: db, SQL: "SELECT 1"}
	}
	srv.answer = customcheck.Response{Revision: "1", Checks: []customcheck.Check{{ID: "a", Version: 1, Query: q("closed")}, {ID: "b", Version: 1, Query: q("open")},
		{ID: "c", Version: 1, Query: q("elsewhere")}, {ID: "d", Version: 1, Query: customcheck.Query{Kind: customcheck.KindRows, Database: "open", SQL: "DELETE FROM x"}}},
		Tests: []customcheck.Check{{ID: "t", Query: q("closed")}}}
	if _, err := m.exchange(t.Context()); err != nil {
		t.Fatal(err)
	}
	m.wg.Wait()
	m.runAll(t)
	if !slices.Equal(ran, []string{"open"}) {
		t.Errorf("queries ran on %v", ran)
	}
	srv.answer.Tests = nil
	if _, err := m.exchange(t.Context()); err != nil {
		t.Fatal(err)
	}
	status := map[string]string{}
	for _, r := range append(srv.last().Results, srv.last().Tests...) {
		status[r.Check] = r.Status + " " + r.Error
	}
	if status["a"] != "error not_allowed" || status["b"] != "ok " || status["c"] != "error unknown_database" || status["t"] != "error not_allowed" || len(status) != 4 {
		t.Errorf("%v", status)
	}
	if got := srv.last().Databases; got[0].RemoteSQL || !got[1].RemoteSQL {
		t.Errorf("%v", got)
	}
}

func TestResultsAreKeptUntilTheyAreTaken(t *testing.T) {
	cfg := &config.CustomChecks{Databases: []config.CustomCheckDatabase{{Name: "shop", Engine: "postgresql"}}, Checks: []config.CustomCheckFile{{Name: "admins", Title: "New administrator",
		Severity: "high", Definition: customcheck.Query{Kind: customcheck.KindEvents, Database: "shop", SQL: "SELECT secret_sql", Columns: []customcheck.Column{{Name: "id"}}, IntervalSeconds: 300, TimeoutSeconds: 5}}}}
	m, srv, now := testManager(t, cfg)
	var since []time.Time
	m.rows = func(_ context.Context, _ *config.SQLCheck, _ string, _ []customcheck.Column, s time.Time, _ int) ([][]sqlcheck.Cell, error) {
		since = append(since, s)
		return [][]sqlcheck.Cell{{text("7")}}, nil
	}
	start := *now
	m.runAll(t)
	srv.status = http.StatusServiceUnavailable
	if _, err := m.exchange(t.Context()); err == nil || len(m.pending) != 1 {
		t.Fatalf("%v, %d pending", err, len(m.pending))
	}
	// Nothing was delivered, so the next run begins where the first one did.
	*now = start.Add(5 * time.Minute)
	m.runAll(t)
	srv.status, srv.answer = 0, customcheck.Response{Revision: "1"}
	if _, err := m.exchange(t.Context()); err != nil || len(m.pending) != 0 {
		t.Fatalf("%v, %d pending", err, len(m.pending))
	}
	r := srv.last().Results[0]
	if r.Host != "admins" || r.Status != customcheck.StatusViolated || len(r.Rows) != 1 || r.Rows[0].Values[0] != "7" || len(r.Rows[0].Key) != 32 {
		t.Errorf("%+v", r)
	}
	if b, _ := json.Marshal(srv.got); bytes.Contains(b, []byte("secret_sql")) {
		t.Error("the SQL of a check defined on the host was sent")
	}
	*now = start.Add(24 * time.Hour)
	m.runAll(t)
	want := []time.Time{start.Add(-time.Hour), start.Add(5*time.Minute - time.Hour), start.Add(5*time.Minute - sinceOverlap)}
	if !slices.EqualFunc(since, want, time.Time.Equal) {
		t.Errorf("since %v, want %v", since, want)
	}
	// The position and the key survive a restart.
	again := New(m.o)
	if got := again.since(jobKey{fromHost, "admins"}); !got.Equal(want[2]) || !bytes.Equal(again.state.Key, m.state.Key) {
		t.Errorf("after a restart: %v", got)
	}
}

func TestEvaluation(t *testing.T) {
	cfg := &config.CustomChecks{Databases: []config.CustomCheckDatabase{{Name: "shop", Engine: "mysql"}, {Name: "quiet", Engine: "mysql", Values: customcheck.ValuesNone}}}
	m, _, _ := testManager(t, cfg)
	rows := func(n int) [][]sqlcheck.Cell {
		out := make([][]sqlcheck.Cell, n)
		for i := range out {
			out[i] = []sqlcheck.Cell{text(strings.Repeat("7", i+1)), nil}
		}
		return out
	}
	cols := []customcheck.Column{{Name: "id"}, {Name: "note"}}
	for name, c := range map[string]struct {
		q         customcheck.Query
		rows      [][]sqlcheck.Cell
		status    string
		code      string
		count     int
		sent      int
		truncated bool
	}{
		"clean":         {q: customcheck.Query{Kind: customcheck.KindRows}, status: "ok"},
		"accepted rows": {q: customcheck.Query{Kind: customcheck.KindRows, AllowedRows: 2}, rows: rows(2), status: "ok", count: 2},
		"one too many":  {q: customcheck.Query{Kind: customcheck.KindRows, AllowedRows: 2}, rows: rows(3), status: "violated", count: 3, sent: 3},
		"very many":     {q: customcheck.Query{Kind: customcheck.KindRows}, rows: rows(customcheck.MaxRows + 1), status: "violated", count: customcheck.MaxRows, sent: customcheck.SampleRows, truncated: true},
		"many events":   {q: customcheck.Query{Kind: customcheck.KindEvents}, rows: rows(customcheck.EventRows + 1), status: "violated", count: customcheck.EventRows, sent: customcheck.EventRows, truncated: true},
		"number":        {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">", Threshold: 50}, rows: [][]sqlcheck.Cell{{text("50.5"), nil}}, status: "violated", count: 1, sent: 1},
		"number below":  {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">", Threshold: 50}, rows: [][]sqlcheck.Cell{{text("50"), nil}}, status: "ok", count: 1},
		"no row":        {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">"}, status: "error", code: "not_one_row"},
		"two rows":      {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">"}, rows: rows(2), status: "error", code: "not_one_row"},
		"NULL":          {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">"}, rows: [][]sqlcheck.Cell{{nil, nil}}, status: "error", code: "no_value"},
		"NaN":           {q: customcheck.Query{Kind: customcheck.KindNumber, Operator: ">"}, rows: [][]sqlcheck.Cell{{text("NaN"), nil}}, status: "error", code: "not_a_number"},
	} {
		c.q.Database, c.q.Columns = "shop", cols
		m.rows = func(context.Context, *config.SQLCheck, string, []customcheck.Column, time.Time, int) ([][]sqlcheck.Cell, error) {
			return c.rows, nil
		}
		r := m.runQuery(t.Context(), &c.q, false, time.Time{})
		if r.Status != c.status || r.Error != c.code || len(r.Rows) != c.sent || r.Truncated != c.truncated || c.code == "" && r.RowCount != c.count {
			t.Errorf("%s: %+v", name, r)
		}
	}
	m.rows = func(context.Context, *config.SQLCheck, string, []customcheck.Column, time.Time, int) ([][]sqlcheck.Cell, error) {
		return [][]sqlcheck.Cell{{text("60"), text("x")}}, nil
	}
	r := m.runQuery(t.Context(), &customcheck.Query{Kind: customcheck.KindNumber, Operator: ">", Threshold: 50, Database: "quiet", Columns: cols}, false, time.Time{})
	if r.Status != "violated" || r.Value != nil || len(r.Rows[0].Values) != 0 {
		t.Errorf("a host that shows no values: %+v", r)
	}
}

func TestRemovedChecksStop(t *testing.T) {
	cfg := &config.CustomChecks{Databases: []config.CustomCheckDatabase{{Name: "shop", Engine: "postgresql", SQLFromOpenlog: true}}}
	m, srv, _ := testManager(t, cfg)
	m.rows = func(context.Context, *config.SQLCheck, string, []customcheck.Column, time.Time, int) ([][]sqlcheck.Cell, error) {
		return nil, nil
	}
	q := customcheck.Query{Kind: customcheck.KindRows, Database: "shop", SQL: "SELECT 1"}
	srv.answer = customcheck.Response{Revision: "1", PollSeconds: 1, Checks: []customcheck.Check{{ID: "a", Version: 1, Query: q}, {ID: "b", Version: 1, Query: q}},
		Inspections: []customcheck.Inspection{{ID: "w", Database: "shop"}}}
	poll, err := m.exchange(t.Context())
	if err != nil || poll != minPoll || len(m.jobs) != 3 {
		t.Fatalf("%v %v %d", err, poll, len(m.jobs))
	}
	kept := m.jobs[jobKey{fromServer, "a"}]
	replaced := m.jobs[jobKey{fromServer, "b"}]
	srv.answer = customcheck.Response{Revision: "2", Checks: []customcheck.Check{{ID: "a", Version: 1, Query: q}, {ID: "b", Version: 2, Query: q}}}
	if _, err := m.exchange(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(m.jobs) != 2 || m.jobs[kept.key] != kept || m.jobs[replaced.key] == replaced {
		t.Errorf("%v", m.jobs)
	}
	m.runJob(t.Context(), replaced) // it was running when the new version came
	if len(m.pending) != 0 {
		t.Error("a result of the old version would be delivered")
	}
	if srv.last().Revision != "1" {
		t.Errorf("revision %q", srv.last().Revision)
	}
}
