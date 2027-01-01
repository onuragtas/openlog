package sqlcheck

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/onuragtas/openlog/agents/infra/internal/config"

	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
)

func value(t *testing.T, ms []*metricspb.Metric, name string) (int64, map[string]string, bool) {
	t.Helper()
	for _, m := range ms {
		if m.Name == name {
			p := m.GetGauge().DataPoints[0]
			attrs := map[string]string{}
			for _, a := range p.Attributes {
				attrs[a.Key] = a.Value.GetStringValue()
			}
			return p.GetAsInt(), attrs, true
		}
	}
	return 0, nil, false
}

func TestManagerReportsCountsAndNoZeroForAFailure(t *testing.T) {
	var logged bytes.Buffer
	m := NewManager([]config.SQLCheck{{Name: "a", Engine: "postgresql", Database: "shop"}}, slog.New(slog.NewTextHandler(&logged, nil)))
	answer := func(n int64, err error) {
		m.Count = map[string]Counter{"postgresql": func(context.Context, *config.SQLCheck, string) (int64, error) { return n, err }}
		m.CollectOnce(t.Context())
	}
	answer(3, nil)
	ms := m.Drain()
	if n, attrs, ok := value(t, ms, MetricViolations); !ok || n != 3 || attrs[AttrName] != "a" || attrs[AttrDBNamespace] != "shop" {
		t.Errorf("%d %v %v", n, attrs, ok)
	}
	if n, _, _ := value(t, ms, MetricUp); n != 1 {
		t.Errorf("up %d", n)
	}
	if got := m.Drain(); len(got) != 0 {
		t.Errorf("a result is sent once: %v", got)
	}
	answer(0, failed("sqlstate_42P01"))
	ms = m.Drain()
	if _, _, ok := value(t, ms, MetricViolations); ok {
		t.Error("a check that did not run has no violations to report, not even 0")
	}
	if n, attrs, ok := value(t, ms, MetricUp); !ok || n != 0 || attrs[AttrError] != "sqlstate_42P01" {
		t.Errorf("up %d %v", n, attrs)
	}
	// An unexpected error could quote a value of the database.
	answer(0, errors.New(`invalid input syntax for type integer: "4111111111111111"`))
	if _, attrs, _ := value(t, m.Drain(), MetricUp); attrs[AttrError] != "error" {
		t.Errorf("%v", attrs)
	}
	if strings.Contains(logged.String(), "4111") || strings.Count(logged.String(), "did not run") != 2 {
		t.Errorf("logged %s", logged.String())
	}
}

func TestPasswordThatCannotBeRead(t *testing.T) {
	m := NewManager([]config.SQLCheck{{Name: "a", Engine: "postgresql", Password: "env:OPENLOG_TEST_SURELY_UNSET"}}, slog.New(slog.DiscardHandler))
	m.Count = map[string]Counter{"postgresql": func(context.Context, *config.SQLCheck, string) (int64, error) { t.Error("connected"); return 0, nil }}
	m.CollectOnce(t.Context())
	if _, attrs, _ := value(t, m.Drain(), MetricUp); attrs[AttrError] != "password_unavailable" {
		t.Errorf("%v", attrs)
	}
}

func TestACodeTheServerMadeUp(t *testing.T) {
	if got := pgError(&pgconn.PgError{Code: "my secret"}).(*Error).Code; got != "protocol" {
		t.Error(got)
	}
	if got := pgError(&pgconn.PgError{Code: "22P02"}).(*Error).Code; got != "sqlstate_22P02" {
		t.Error(got)
	}
}

// The same rules on real servers: OPENLOG_TEST_SQLCHECK_POSTGRESQL and OPENLOG_TEST_SQLCHECK_MYSQL are host:port of a server with the
// database openlog and the superuser openlog (root for MySQL), password openlog. The guide is docs/guide/business-rules.md.
func TestOnARealServer(t *testing.T) {
	for _, engine := range []string{config.SQLCheckPostgreSQL, config.SQLCheckMySQL} {
		t.Run(engine, func(t *testing.T) {
			addr := os.Getenv("OPENLOG_TEST_SQLCHECK_" + strings.ToUpper(engine))
			if addr == "" {
				t.Skip("no server")
			}
			user := setup(t, engine, addr)
			check := func(query string, change ...func(*config.SQLCheck)) (int64, string) {
				t.Helper()
				c := config.SQLCheck{Name: "x", Engine: engine, Endpoint: addr, Database: "openlog", Username: user, Query: query, MaxRows: 5,
					Timeout: config.Duration(time.Second)}
				for _, f := range change {
					f(&c)
				}
				n, err := counters[engine](t.Context(), &c, "check")
				var e *Error
				if err != nil && !errors.As(err, &e) {
					t.Fatalf("%s: an error that is not reduced to a code: %v", query, err)
				}
				if e != nil {
					return n, e.Code
				}
				return n, ""
			}
			for query, want := range map[string]int64{
				"SELECT id FROM sqlcheck_orders WHERE paid = 1 AND payment IS NULL":                    2,
				"SELECT id FROM sqlcheck_orders WHERE paid = 7;  \n":                                   0,
				"SELECT id FROM sqlcheck_orders -- the end":                                            5, // stops at max_rows
				"WITH late AS (SELECT id FROM sqlcheck_orders WHERE id > 7) SELECT id FROM late":       3,
				"/* a rule */ SELECT note FROM sqlcheck_orders WHERE note LIKE '%secret%' ORDER BY id": 1,
			} {
				if n, code := check(query); n != want || code != "" {
					t.Errorf("%s: %d %q, want %d", query, n, code, want)
				}
			}
			start := time.Now()
			slow := map[string]string{"postgresql": "SELECT pg_sleep(20)", "mysql": "SELECT a.id FROM sqlcheck_orders a, sqlcheck_orders b, sqlcheck_orders c, sqlcheck_orders d, sqlcheck_orders e, sqlcheck_orders f, sqlcheck_orders g, sqlcheck_orders h, sqlcheck_orders i WHERE concat(a.note, i.note) = 'never'"}[engine]
			if _, code := check(slow); code == "" || time.Since(start) > 4*time.Second {
				t.Errorf("a slow statement ran for %s: %q", time.Since(start), code)
			}
			for name, query := range map[string]string{
				"two statements": "SELECT 1; DELETE FROM sqlcheck_orders",
				"an escape":      "SELECT 1) AS a; DELETE FROM sqlcheck_orders; SELECT 1 FROM (SELECT 1",
				"no such table":  "SELECT * FROM nothing_here",
			} {
				if _, code := check(query); code == "" {
					t.Errorf("%s ran", name)
				}
			}
			if engine == config.SQLCheckPostgreSQL {
				// It may write outside a read-only transaction, which the grants of the test allow.
				if _, code := check("SELECT sqlcheck_write()"); code != "sqlstate_25006" {
					t.Errorf("a function that writes: %q", code)
				}
				if _, code := check("SELECT 1 FROM sqlcheck_orders WHERE note::int = 1"); code != "sqlstate_22P02" {
					t.Errorf("an error that quotes a value: %q", code)
				}
				if _, code := check("SELECT 1", func(c *config.SQLCheck) { c.Username = "openlog" }); !strings.HasPrefix(code, "sqlstate_28") && code != "superuser_refused" {
					t.Errorf("a superuser: %q", code)
				}
			}
			if engine == config.SQLCheckMySQL {
				if _, code := check("SELECT sqlcheck_write()"); code != "mysql_1792" {
					t.Errorf("a function that writes: %q", code)
				}
			}
			want := map[string]string{"postgresql": "privileged_role_refused", "mysql": "superuser_refused"}[engine]
			if _, code := check("SELECT 1", func(c *config.SQLCheck) { c.Username = "sqlcheckfile" }); code != want {
				t.Errorf("a role that may read the server's files: %q", code)
			}
			if n, code := check("SELECT id FROM sqlcheck_orders WHERE id < 4"); n != 3 || code != "" {
				t.Errorf("rows are missing: %d %q", n, code)
			}
			if _, code := check("SELECT 1", func(c *config.SQLCheck) { c.Username = "nobody" }); code == "" {
				t.Error("an unknown role got in")
			}
			if _, code := check("SELECT 1", func(c *config.SQLCheck) { c.Endpoint = "127.0.0.1:1" }); code != "connection" {
				t.Errorf("nothing listens there: %q", code)
			}
		})
	}
}
