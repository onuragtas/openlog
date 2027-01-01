package sqlcheck

import (
	"database/sql"
	"os"
	"slices"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

func codes(in []customcheck.Problem) []string {
	out := []string{}
	for _, p := range in {
		out = append(out, p.Code+":"+p.Subject)
	}
	slices.Sort(out)
	return out
}

// OPENLOG_TEST_PGAUDIT is host:port of a PostgreSQL with the settings of docs/guide/custom-checks.md (pgaudit loaded, pgaudit.role =
// openlog_audit), the database openlog and the superuser openlog, password openlog.
func TestInspectPostgreSQL(t *testing.T) {
	addr := os.Getenv("OPENLOG_TEST_PGAUDIT")
	if addr == "" {
		t.Skip("no server")
	}
	conn, err := pgx.Connect(t.Context(), "postgres://openlog:openlog@"+addr+"/openlog?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(t.Context())
	exec := func(stmts ...string) {
		t.Helper()
		for _, s := range stmts {
			if _, err := conn.Exec(t.Context(), s); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
		}
	}
	exec("DROP TABLE IF EXISTS insp_wallet, insp_decoy", "CREATE TABLE insp_wallet (id int)", "CREATE TABLE insp_decoy (id int)",
		`DO $$ BEGIN CREATE ROLE openlog_audit NOLOGIN; EXCEPTION WHEN duplicate_object THEN END $$`,
		"DROP ROLE IF EXISTS insp_check, insp_bait", "CREATE ROLE insp_check LOGIN PASSWORD 'check'", "CREATE ROLE insp_bait LOGIN PASSWORD 'bait'",
		"GRANT INSERT, UPDATE, DELETE ON insp_wallet TO openlog_audit", "GRANT SELECT, INSERT, UPDATE, DELETE ON insp_decoy TO openlog_audit")
	in := customcheck.Inspection{Tables: []string{"public.insp_wallet"}, DecoyTables: []string{"insp_decoy"}, DecoyRoles: []string{"insp_bait"}}
	want := func(what string, in customcheck.Inspection, codesWanted ...string) {
		t.Helper()
		c := config.SQLCheck{Name: "x", Engine: "postgresql", Endpoint: addr, Database: "openlog", Username: "insp_check", Timeout: config.Duration(time.Second)}
		got, err := Inspect(t.Context(), &c, "check", in)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		slices.Sort(codesWanted)
		if !slices.Equal(codes(got), codesWanted) {
			t.Errorf("%s: %v, want %v", what, codes(got), codesWanted)
		}
	}
	want("set up", in)
	exec("REVOKE DELETE ON insp_wallet FROM openlog_audit", "REVOKE SELECT ON insp_decoy FROM openlog_audit", "GRANT SELECT ON insp_wallet TO insp_bait")
	want("taken back", in, "table_not_audited:public.insp_wallet", "decoy_table_not_audited:insp_decoy", "decoy_role_privileged:insp_bait")
	exec("REVOKE ALL ON insp_wallet FROM insp_bait", "ALTER ROLE insp_bait NOLOGIN", "ALTER ROLE insp_check SET pgaudit.log = 'none'")
	// The setting of insp_check is also what its own session sees.
	want("switched off for a role", in, "table_not_audited:public.insp_wallet", "decoy_table_not_audited:insp_decoy", "decoy_role_nologin:insp_bait",
		"audit_override:insp_check", "audit_classes:")
	exec("ALTER ROLE insp_check RESET ALL")
	want("names nobody has", customcheck.Inspection{Tables: []string{"nothing_here"}, DecoyTables: []string{"nor.here"}, DecoyRoles: []string{"nobody"}},
		"table_missing:nothing_here", "decoy_table_missing:nor.here", "decoy_role_missing:nobody")
	exec("DROP TABLE insp_wallet, insp_decoy", "DROP ROLE insp_check, insp_bait")
}

// OPENLOG_TEST_SQLCHECK_POSTGRESQL may be a server without pgaudit; OPENLOG_TEST_MARIADB_AUDIT is a MariaDB with server_audit.
func TestInspectMariaDB(t *testing.T) {
	addr := os.Getenv("OPENLOG_TEST_MARIADB_AUDIT")
	if addr == "" {
		t.Skip("no server")
	}
	db, err := sql.Open("mysql", "root:openlog@tcp("+addr+")/openlog")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(stmts ...string) {
		t.Helper()
		for _, s := range stmts {
			if _, err := db.Exec(s); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
		}
	}
	exec("DROP USER IF EXISTS 'insp'@'%'", "CREATE USER 'insp'@'%' IDENTIFIED BY 'check'", "GRANT SELECT ON openlog.* TO 'insp'@'%'",
		"SET GLOBAL server_audit_events = 'CONNECT,TABLE'", "SET GLOBAL server_audit_logging = ON")
	want := func(what string, codesWanted ...string) {
		t.Helper()
		c := config.SQLCheck{Name: "x", Engine: "mysql", Endpoint: addr, Database: "openlog", Username: "insp", Timeout: config.Duration(time.Second)}
		got, err := Inspect(t.Context(), &c, "check", customcheck.Inspection{})
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if !slices.Equal(codes(got), codesWanted) {
			t.Errorf("%s: %v, want %v", what, codes(got), codesWanted)
		}
	}
	want("set up")
	exec("SET GLOBAL server_audit_events = 'CONNECT,QUERY'")
	want("other events", "audit_classes:", "values_in_log:")
	exec("SET GLOBAL server_audit_events = 'CONNECT,TABLE'", "SET GLOBAL server_audit_logging = OFF")
	want("off", "audit_off:")
	exec("SET GLOBAL server_audit_logging = ON", "DROP USER 'insp'@'%'")
}
