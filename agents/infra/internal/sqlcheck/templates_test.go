package sqlcheck

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// The templates of openlog, each with the tables and rows of its own example, as the role of a check. See TestOnARealServer for the servers.
func TestTemplatesOnARealServer(t *testing.T) {
	files, err := filepath.Glob("../../../../internal/security/check_templates/*.yml")
	if err != nil || len(files) == 0 {
		t.Skip("the templates are not here")
	}
	for _, engine := range []string{config.SQLCheckPostgreSQL, config.SQLCheckMySQL} {
		addr := os.Getenv("OPENLOG_TEST_SQLCHECK_" + strings.ToUpper(engine))
		if addr == "" {
			continue
		}
		setup(t, engine, addr)
		var exec func(string) error
		if engine == config.SQLCheckMySQL {
			db, err := sql.Open("mysql", "root:openlog@tcp("+addr+")/openlog")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			exec = func(s string) error { _, err := db.Exec(s); return err }
		} else {
			conn, err := pgx.Connect(t.Context(), "postgres://openlog:openlog@"+addr+"/openlog?sslmode=disable")
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close(t.Context())
			exec = func(s string) error { _, err := conn.Exec(t.Context(), s); return err }
		}
		for _, f := range files {
			var x struct {
				Columns []customcheck.Column `yaml:"columns"`
				SQL     map[string]string    `yaml:"sql"`
				Example struct {
					Setup    []string `yaml:"setup"`
					Postgres []string `yaml:"setup_postgresql"`
					MySQL    []string `yaml:"setup_mysql"`
					Reported []string `yaml:"reported"`
				} `yaml:"example"`
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := yaml.Unmarshal(src, &x); err != nil {
				t.Fatal(err)
			}
			stmts := append(slices.Clone(x.Example.Setup), map[string][]string{"postgresql": x.Example.Postgres, "mysql": x.Example.MySQL}[engine]...)
			for _, s := range stmts {
				if table, ok := strings.CutPrefix(s, "CREATE TABLE "); ok {
					table, _, _ = strings.Cut(table, " ")
					if err := exec("DROP TABLE IF EXISTS " + table); err != nil {
						t.Fatal(err)
					}
					defer func() { _ = exec("DROP TABLE IF EXISTS " + table) }()
				}
				if err := exec(s); err != nil {
					t.Fatalf("%s: %s: %v", filepath.Base(f), s, err)
				}
				if table, ok := strings.CutPrefix(s, "CREATE TABLE "); ok && engine == config.SQLCheckPostgreSQL {
					table, _, _ = strings.Cut(table, " ")
					if err := exec("GRANT SELECT ON " + table + " TO sqlcheck"); err != nil {
						t.Fatal(err)
					}
				}
			}
			c := config.SQLCheck{Name: "x", Engine: engine, Endpoint: addr, Database: "openlog", Username: "sqlcheck", Query: x.SQL[engine], Timeout: config.Duration(5 * time.Second)}
			rows, err := Rows(t.Context(), &c, "check", x.Columns, time.Now().Add(-time.Hour), 100)
			if err != nil {
				t.Errorf("%s on %s: %v", filepath.Base(f), engine, err)
				continue
			}
			got := []string{}
			for _, r := range rows {
				got = append(got, *r[0])
			}
			slices.Sort(got)
			if !slices.Equal(got, x.Example.Reported) {
				t.Errorf("%s on %s reports %v, want %v", filepath.Base(f), engine, got, x.Example.Reported)
			}
		}
	}
}
