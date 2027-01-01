package sqlcheck

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
)

// setup creates a table with ten orders, two of them paid without a payment, and a role that may read and write it.
func setup(t *testing.T, engine, addr string) (user string) {
	t.Helper()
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
	stmts := []string{"DROP TABLE IF EXISTS sqlcheck_orders", "CREATE TABLE sqlcheck_orders (id int, paid int, payment int, note varchar(100))",
		`INSERT INTO sqlcheck_orders VALUES (1,1,NULL,'my secret'),(2,1,NULL,'x'),(3,1,7,'x'),(4,0,NULL,'x'),(5,0,NULL,'x'),(6,0,NULL,'x'),(7,0,NULL,'x'),(8,0,NULL,'x'),(9,0,NULL,'x'),(10,0,NULL,'x')`}
	if engine == config.SQLCheckMySQL {
		stmts = append(stmts, "DROP USER IF EXISTS 'sqlcheck'@'%'", "CREATE USER 'sqlcheck'@'%' IDENTIFIED BY 'check'", "GRANT SELECT, INSERT, DELETE, EXECUTE ON openlog.* TO 'sqlcheck'@'%'",
			"DROP FUNCTION IF EXISTS sqlcheck_write", "CREATE FUNCTION sqlcheck_write() RETURNS int MODIFIES SQL DATA BEGIN DELETE FROM sqlcheck_orders; RETURN 1; END",
			"DROP USER IF EXISTS 'sqlcheckfile'@'%'", "CREATE USER 'sqlcheckfile'@'%' IDENTIFIED BY 'check'", "GRANT FILE ON *.* TO 'sqlcheckfile'@'%'", "GRANT SELECT ON openlog.* TO 'sqlcheckfile'@'%'")
	} else {
		stmts = append([]string{"DROP FUNCTION IF EXISTS sqlcheck_write()"}, stmts...)
		stmts = append(stmts, "DROP ROLE IF EXISTS sqlcheck", "CREATE ROLE sqlcheck LOGIN PASSWORD 'check'", "DROP ROLE IF EXISTS sqlcheckfile", "CREATE ROLE sqlcheckfile LOGIN PASSWORD 'check' IN ROLE pg_read_server_files", "GRANT SELECT, INSERT, DELETE ON sqlcheck_orders TO sqlcheck",
			"CREATE FUNCTION sqlcheck_write() RETURNS int LANGUAGE sql AS 'DELETE FROM sqlcheck_orders; SELECT 1'")
	}
	for _, s := range stmts {
		if err := exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	return "sqlcheck"
}
