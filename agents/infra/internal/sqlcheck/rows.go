package sqlcheck

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// Custom checks (docs/contracts/custom-checks.md) read a few named columns of the rows, under the same rules as a count: one statement,
// a read-only transaction, a statement timeout, a row limit, and a role that can do no more than read.

// Cell is a value as text; nil is NULL.
type Cell *string

// sinceLayout has no offset: the session's time zone is UTC, and a column without a time zone is compared as it is written.
const sinceLayout = "2006-01-02 15:04:05"

// Rows runs the query and returns the named columns of at most limit rows, every value cut to MaxValueRunes.
func Rows(ctx context.Context, c *config.SQLCheck, password string, columns []customcheck.Column, since time.Time, limit int) ([][]Cell, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout+c.EffectiveTimeout())
	defer cancel()
	stmt := rowsStatement(c, columns, since, limit)
	n := max(len(columns), 1)
	var out [][]Cell
	collect := func(next func() bool, scan func(...any) error, done func() error) error {
		for next() {
			row, dest := make([]Cell, n), make([]any, n)
			for i := range row {
				dest[i] = (*(*string))(&row[i])
			}
			if err := scan(dest...); err != nil {
				return failed("unreadable_value")
			}
			out = append(out, row)
		}
		return done()
	}
	var err error
	if c.Engine == config.SQLCheckPostgreSQL {
		err = withPostgreSQL(ctx, c, password, func(tx pgx.Tx) error {
			if err := utcPostgreSQL(ctx, tx); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, stmt)
			if err != nil {
				return err
			}
			defer rows.Close()
			return collect(rows.Next, rows.Scan, rows.Err)
		})
	} else {
		err = withMySQL(ctx, c, password, func(conn *sql.Conn) error {
			if _, err := conn.ExecContext(ctx, "SET SESSION time_zone = '+00:00'"); err != nil {
				return err
			}
			rows, err := conn.QueryContext(ctx, stmt)
			if err != nil {
				return err
			}
			defer rows.Close()
			return collect(rows.Next, rows.Scan, rows.Err)
		})
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, failed("timeout")
		}
		return nil, err
	}
	return out, nil
}

func utcPostgreSQL(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "SELECT set_config('TimeZone', 'UTC', true)")
	return err
}

// rowsStatement names the columns with their table, so that a name that is also a keyword needs no quotes and is folded to lower case
// where the database does that. A column that is not named never leaves the database.
func rowsStatement(c *config.SQLCheck, columns []customcheck.Column, since time.Time, limit int) string {
	text := "left(CAST(openlog_query.%s AS text), %d)"
	if c.Engine == config.SQLCheckMySQL {
		text = "left(CAST(openlog_query.%s AS char), %d)"
	}
	cols := make([]string, len(columns))
	for i, col := range columns {
		cols[i] = fmt.Sprintf(text, col.Name, customcheck.MaxValueRunes)
	}
	if len(cols) == 0 {
		cols = []string{"'1'"}
	}
	query := strings.ReplaceAll(c.Statement(), customcheck.SincePlaceholder, since.UTC().Format(sinceLayout))
	return fmt.Sprintf("SELECT %s FROM (\n%s\n) AS openlog_query LIMIT %d", strings.Join(cols, ", "), query, limit)
}

// Inspect reports what is wrong with the audit log of a database (docs/contracts/custom-checks.md §6). Only the names come from
// openlog, as parameters; the statements are these.
func Inspect(ctx context.Context, c *config.SQLCheck, password string, in customcheck.Inspection) ([]customcheck.Problem, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout+c.EffectiveTimeout())
	defer cancel()
	var (
		out []customcheck.Problem
		err error
	)
	if c.Engine == config.SQLCheckPostgreSQL {
		err = withPostgreSQL(ctx, c, password, func(tx pgx.Tx) error { out, err = inspectPostgreSQL(ctx, tx, in); return err })
	} else {
		err = withMySQL(ctx, c, password, func(conn *sql.Conn) error { out, err = inspectMariaDB(ctx, conn, in); return err })
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, failed("timeout")
		}
		return nil, err
	}
	return out, nil
}

type problems []customcheck.Problem

func (p *problems) add(bad bool, code, subject string) {
	if bad {
		*p = append(*p, customcheck.Problem{Code: code, Subject: subject})
	}
}

func has(list string, words ...string) bool {
	for _, w := range strings.FieldsFunc(strings.ToLower(list), func(r rune) bool { return r == ',' || r == ' ' }) {
		for _, x := range words {
			if w == x {
				return true
			}
		}
	}
	return false
}

func inspectPostgreSQL(ctx context.Context, tx pgx.Tx, in customcheck.Inspection) ([]customcheck.Problem, error) {
	var (
		p                                        problems
		classes, role, conns, prefix, statements string
		roleID                                   *uint32
		loaded                                   bool
	)
	// A setting of an extension that is not loaded does not exist, which true makes NULL instead of an error.
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('pgaudit.log', true), ''), coalesce(current_setting('pgaudit.role', true), ''),
			coalesce(current_setting('log_connections', true), ''), coalesce(current_setting('log_line_prefix', true), ''),
			coalesce(current_setting('pgaudit.log_statement', true), ''), (SELECT oid FROM pg_roles WHERE rolname = current_setting('pgaudit.role', true)),
			current_setting('pgaudit.log', true) IS NOT NULL`).Scan(&classes, &role, &conns, &prefix, &statements, &roleID, &loaded); err != nil {
		return nil, err
	}
	p.add(!loaded, customcheck.ProblemAuditMissing, "")
	if loaded {
		all := has(classes, "all") && !has(classes, "-ddl", "-role")
		p.add(!all && !(has(classes, "ddl") && has(classes, "role")), customcheck.ProblemAuditClasses, "")
		p.add(roleID == nil, customcheck.ProblemAuditRole, role)
		p.add(statements != "off", customcheck.ProblemValuesInLog, "")
	}
	p.add(conns == "" || conns == "off", customcheck.ProblemConnections, "")
	p.add(!strings.Contains(prefix, "%u") || !strings.Contains(prefix, "%d") || !strings.Contains(prefix, "%h") && !strings.Contains(prefix, "%r"),
		customcheck.ProblemLinePrefix, "")
	rows, err := tx.Query(ctx, `SELECT DISTINCT coalesce(r.rolname, d.datname, '') FROM pg_db_role_setting s CROSS JOIN unnest(s.setconfig) c(v)
		LEFT JOIN pg_roles r ON r.oid = s.setrole LEFT JOIN pg_database d ON d.oid = s.setdatabase
		WHERE s.setdatabase IN (0, (SELECT oid FROM pg_database WHERE datname = current_database())) AND split_part(c.v, '=', 1) IN
			('pgaudit.log', 'pgaudit.role', 'pgaudit.log_statement', 'log_connections', 'log_statement') ORDER BY 1 LIMIT 20`)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		p.add(true, customcheck.ProblemAuditOverride, n)
	}
	table := func(name, missing, unaudited string, privileges ...string) error {
		var oid *uint32
		if err := tx.QueryRow(ctx, `SELECT to_regclass($1)::oid`, name).Scan(&oid); err != nil {
			return err
		}
		if p.add(oid == nil, missing, name); oid == nil || roleID == nil || !loaded {
			return nil
		}
		for _, priv := range privileges {
			var ok bool
			// A privilege of PUBLIC counts for pgaudit as one of the role's own.
			if err := tx.QueryRow(ctx, `SELECT has_table_privilege($1::oid, $2::oid, $3)`, *roleID, *oid, priv).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				p.add(true, unaudited, name)
				break
			}
		}
		return nil
	}
	for _, t := range in.Tables {
		if err := table(t, customcheck.ProblemTableMissing, customcheck.ProblemTableNotAudited, "INSERT", "UPDATE", "DELETE"); err != nil {
			return nil, err
		}
	}
	for _, t := range in.DecoyTables {
		if err := table(t, customcheck.ProblemDecoyTableMissing, customcheck.ProblemDecoyNotAudited, "SELECT", "INSERT", "UPDATE", "DELETE"); err != nil {
			return nil, err
		}
	}
	for _, r := range in.DecoyRoles {
		var exists, login, privileged bool
		if err := tx.QueryRow(ctx, `SELECT count(*) > 0, coalesce(bool_or(rolcanlogin), false),
				coalesce(bool_or(rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls
					OR EXISTS (SELECT 1 FROM pg_auth_members m WHERE m.member = r.oid)
					OR EXISTS (SELECT 1 FROM pg_class c CROSS JOIN LATERAL aclexplode(c.relacl) a WHERE a.grantee = r.oid OR c.relowner = r.oid)), false)
			FROM pg_roles r WHERE rolname = $1`, r).Scan(&exists, &login, &privileged); err != nil {
			return nil, err
		}
		p.add(!exists, customcheck.ProblemDecoyRoleMissing, r)
		p.add(exists && !login, customcheck.ProblemDecoyRoleNoLogin, r)
		p.add(privileged, customcheck.ProblemDecoyRolePrivileged, r)
	}
	return p, nil
}

// inspectMariaDB looks at the plugin server_audit. What exists under a name, and what an account may do, is not visible to a role that
// may read a few tables, so tables and accounts are left out.
func inspectMariaDB(ctx context.Context, conn *sql.Conn, _ customcheck.Inspection) ([]customcheck.Problem, error) {
	rows, err := conn.QueryContext(ctx, "SHOW GLOBAL VARIABLES LIKE 'server_audit%'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	vars := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		vars[strings.ToLower(k)] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var p problems
	logging, ok := vars["server_audit_logging"]
	if !ok {
		p.add(true, customcheck.ProblemAuditMissing, "")
		return p, nil
	}
	p.add(!strings.EqualFold(logging, "ON"), customcheck.ProblemAuditOff, "")
	events := vars["server_audit_events"] // empty = all of them
	p.add(events != "" && !has(events, "connect"), customcheck.ProblemConnections, "")
	p.add(events != "" && !has(events, "table"), customcheck.ProblemAuditClasses, "")
	p.add(events == "" || has(events, "query", "query_ddl", "query_dml", "query_dml_no_select", "query_dcl"), customcheck.ProblemValuesInLog, "")
	p.add(vars["server_audit_incl_users"] != "", customcheck.ProblemAuditOverride, "server_audit_incl_users")
	return p, nil
}
