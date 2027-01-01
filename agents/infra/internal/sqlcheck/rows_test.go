package sqlcheck

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

func TestRowsStatementNamesOnlyTheColumns(t *testing.T) {
	c := &config.SQLCheck{Engine: config.SQLCheckPostgreSQL, Query: "SELECT * FROM users WHERE created_at > '{since}' -- new;"}
	got := rowsStatement(c, []customcheck.Column{{Name: "id"}, {Name: "order"}}, time.Date(2027, 1, 2, 3, 4, 5, 0, time.FixedZone("", 3600)), 10)
	want := "SELECT left(CAST(openlog_query.id AS text), 200), left(CAST(openlog_query.order AS text), 200) FROM (\n" +
		"SELECT * FROM users WHERE created_at > '2027-01-02 02:04:05' -- new\n) AS openlog_query LIMIT 10"
	if got != want {
		t.Errorf("%s", got)
	}
}

// See TestOnARealServer for the servers.
func TestRowsOnARealServer(t *testing.T) {
	for _, engine := range []string{config.SQLCheckPostgreSQL, config.SQLCheckMySQL} {
		t.Run(engine, func(t *testing.T) {
			addr := os.Getenv("OPENLOG_TEST_SQLCHECK_" + strings.ToUpper(engine))
			if addr == "" {
				t.Skip("no server")
			}
			user := setup(t, engine, addr)
			run := func(query string, limit int, cols ...string) ([][]string, string) {
				t.Helper()
				c := config.SQLCheck{Name: "x", Engine: engine, Endpoint: addr, Database: "openlog", Username: user, Query: query, Timeout: config.Duration(time.Second)}
				var columns []customcheck.Column
				for _, n := range cols {
					columns = append(columns, customcheck.Column{Name: n})
				}
				rows, err := Rows(t.Context(), &c, "check", columns, time.Now(), limit)
				if err != nil {
					var e *Error
					if !errors.As(err, &e) {
						t.Fatalf("%s: an error that is not reduced to a code: %v", query, err)
					}
					return nil, e.Code
				}
				out := [][]string{}
				for _, r := range rows {
					var cells []string
					for _, v := range r {
						if v == nil {
							cells = append(cells, "NULL")
						} else {
							cells = append(cells, *v)
						}
					}
					out = append(out, cells)
				}
				return out, ""
			}
			got, code := run("SELECT id, payment, note FROM sqlcheck_orders WHERE paid = 1 AND payment IS NULL ORDER BY id", 10, "id", "payment")
			if code != "" || len(got) != 2 || !slices.Equal(got[0], []string{"1", "NULL"}) {
				t.Errorf("%v %q", got, code)
			}
			if got, code := run("SELECT id AS \"order\" FROM sqlcheck_orders", 3, "order"); engine == config.SQLCheckPostgreSQL && (code != "" || len(got) != 3) {
				t.Errorf("a keyword as a name, and the row limit: %v %q", got, code)
			}
			if got, code := run("SELECT repeat('x', 5000) AS big", 3, "big"); code != "" || len(got[0][0]) != customcheck.MaxValueRunes {
				t.Errorf("a long value is cut in the database: %v %q", got, code)
			}
			if _, code := run("SELECT id FROM sqlcheck_orders", 3, "secret"); code == "" {
				t.Error("a column the query does not have")
			}
			for name, query := range map[string]string{
				"two statements":      "SELECT 1 AS id; DELETE FROM sqlcheck_orders",
				"an escape":           "SELECT 1 AS id) AS openlog_query; DELETE FROM sqlcheck_orders; SELECT id FROM (SELECT 1 AS id",
				"a write":             "DELETE FROM sqlcheck_orders",
				"a write in a CTE":    "WITH d AS (DELETE FROM sqlcheck_orders RETURNING id) SELECT id FROM d",
				"a function":          "SELECT sqlcheck_write() AS id",
				"a comment and a ;":   "SELECT 1 AS id -- \n; DELETE FROM sqlcheck_orders",
				"a transaction's end": "SELECT 1 AS id; COMMIT; DELETE FROM sqlcheck_orders",
				"a lock":              "SELECT id FROM sqlcheck_orders WHERE id = 1 FOR UPDATE",
			} {
				if got, code := run(query, 10, "id"); code == "" && (name != "a lock" || engine == config.SQLCheckPostgreSQL) {
					t.Errorf("%s ran: %v", name, got)
				}
			}
			if engine == config.SQLCheckPostgreSQL {
				if _, code := run("SELECT set_config('transaction_read_only', 'off', true) AS id, sqlcheck_write() AS w", 10, "id", "w"); code == "" {
					t.Error("the query made its transaction writable")
				}
				if got, _ := run("SELECT current_setting('TimeZone') AS zone", 1, "zone"); got[0][0] != "UTC" {
					t.Errorf("%v", got)
				}
			} else if got, _ := run("SELECT @@time_zone AS zone", 1, "zone"); got[0][0] != "+00:00" {
				t.Errorf("%v", got)
			}
			start := time.Now()
			slow := map[string]string{"postgresql": "SELECT 1 AS id FROM pg_sleep(20)", "mysql": "SELECT a.id FROM sqlcheck_orders a, sqlcheck_orders b, sqlcheck_orders c, sqlcheck_orders d, sqlcheck_orders e, sqlcheck_orders f, sqlcheck_orders g, sqlcheck_orders h, sqlcheck_orders i WHERE concat(a.note, i.note) = 'never'"}[engine]
			if _, code := run(slow, 1, "id"); code == "" || time.Since(start) > 4*time.Second {
				t.Errorf("a slow statement ran for %s: %q", time.Since(start), code)
			}
			if got, code := run("SELECT id FROM sqlcheck_orders WHERE id < 4", 10, "id"); code != "" || len(got) != 3 {
				t.Errorf("rows are missing: %v %q", got, code)
			}
		})
	}
}
