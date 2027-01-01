package sqlcheck

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"net"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
)

func tlsConfig(t *config.TLSConfig, host string) (*tls.Config, error) {
	if t == nil || !t.Enabled {
		return nil, nil
	}
	tc := &tls.Config{InsecureSkipVerify: t.InsecureSkipVerify, ServerName: t.ServerName}
	if tc.ServerName == "" {
		tc.ServerName = host
	}
	if t.CAFile != "" {
		pem, err := os.ReadFile(t.CAFile)
		if err != nil {
			return nil, failed("tls_ca_file")
		}
		tc.RootCAs = x509.NewCertPool()
		if !tc.RootCAs.AppendCertsFromPEM(pem) {
			return nil, failed("tls_ca_file")
		}
	}
	return tc, nil
}

var sqlState = regexp.MustCompile(`^[0-9A-Z]{5}$`)

func pgError(err error) error {
	var e *Error
	var pe *pgconn.PgError
	switch {
	case errors.As(err, &e):
		return e
	case errors.As(err, &pe):
		if !sqlState.MatchString(pe.Code) { // whatever listens there chose it
			return failed("protocol")
		}
		return failed("sqlstate_%s", pe.Code)
	}
	return failed("connection")
}

func countPostgreSQL(ctx context.Context, c *config.SQLCheck, password string) (int64, error) {
	var n int64
	err := withPostgreSQL(ctx, c, password, func(tx pgx.Tx) error { return tx.QueryRow(ctx, countStatement(c)).Scan(&n) })
	return n, err
}

// withPostgreSQL runs fn in a read-only transaction as the role of the check, after making sure that the role can do no more than read.
func withPostgreSQL(ctx context.Context, c *config.SQLCheck, password string, fn func(tx pgx.Tx) error) error {
	cfg, err := pgx.ParseConfig("sslmode=prefer connect_timeout=" + strconv.Itoa(int(connectTimeout.Seconds())))
	if err != nil {
		return failed("configuration")
	}
	if sock, ok := strings.CutPrefix(c.Endpoint, "unix:"); ok { // .../.s.PGSQL.5432
		cfg.Host = path.Dir(sock)
		if p, err := strconv.Atoi(strings.TrimPrefix(path.Base(sock), ".s.PGSQL.")); err == nil {
			cfg.Port = uint16(p)
		}
		cfg.TLSConfig, cfg.Fallbacks = nil, nil
	} else {
		host, port, _ := net.SplitHostPort(c.Endpoint)
		p, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return failed("configuration")
		}
		cfg.Host, cfg.Port = host, uint16(p)
		for _, fb := range cfg.Fallbacks {
			fb.Host, fb.Port = cfg.Host, cfg.Port
		}
		tc, err := tlsConfig(c.TLS, host)
		if err != nil {
			return err
		}
		if tc != nil {
			cfg.TLSConfig, cfg.Fallbacks = tc, nil
		}
	}
	cfg.User, cfg.Password, cfg.Database = c.Username, password, c.Database
	cfg.RuntimeParams["application_name"] = "openlog-infra-agent sql check"
	// The extended protocol takes one statement only, and nothing is left prepared on a pooler in between.
	cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return pgError(err)
	}
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = conn.Close(cctx)
	}()
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return pgError(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ms := strconv.FormatInt(c.EffectiveTimeout().Milliseconds(), 10)
	// A read-only transaction does not hold back functions that act outside of the data (pg_read_file, pg_terminate_backend...). A
	// superuser may call all of them, and the members of some predefined roles may call some. session_user is who could come back with
	// RESET ROLE.
	var super, member bool
	if err := tx.QueryRow(ctx, `SELECT coalesce(bool_or(rolsuper) FILTER (WHERE rolname IN (current_user, session_user)), false),
			coalesce(bool_or(pg_has_role(session_user, oid, 'MEMBER')) FILTER (WHERE rolname IN
				('pg_execute_server_program', 'pg_read_server_files', 'pg_write_server_files', 'pg_signal_backend')), false)
		FROM pg_roles`).Scan(&super, &member); err != nil {
		return pgError(err)
	}
	if super {
		return failed("superuser_refused")
	}
	if member {
		return failed("privileged_role_refused")
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('statement_timeout', $1, true), set_config('lock_timeout', $1, true)", ms); err != nil {
		return pgError(err)
	}
	if err := fn(tx); err != nil {
		return pgError(err)
	}
	return nil
}

func mysqlError(err error) error {
	var e *Error
	var me *driver.MySQLError
	switch {
	case errors.As(err, &e):
		return e
	case errors.As(err, &me):
		return failed("mysql_%d", me.Number)
	}
	return failed("connection")
}

func countMySQL(ctx context.Context, c *config.SQLCheck, password string) (int64, error) {
	var n int64
	err := withMySQL(ctx, c, password, func(conn *sql.Conn) error { return conn.QueryRowContext(ctx, countStatement(c)).Scan(&n) })
	return n, err
}

// withMySQL is withPostgreSQL for MySQL and MariaDB.
func withMySQL(ctx context.Context, c *config.SQLCheck, password string, fn func(conn *sql.Conn) error) error {
	cfg := driver.NewConfig()
	cfg.User, cfg.Passwd, cfg.DBName = c.Username, password, c.Database
	limit := connectTimeout + c.EffectiveTimeout()
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = connectTimeout, limit, limit
	cfg.ConnectionAttributes = "program_name:openlog-infra-agent sql check"
	cfg.MultiStatements = false
	cfg.Logger = &driver.NopLogger{}
	cfg.Net, cfg.Addr = "tcp", c.Endpoint
	if sock, ok := strings.CutPrefix(c.Endpoint, "unix:"); ok {
		cfg.Net, cfg.Addr = "unix", sock
	} else {
		host, _, _ := net.SplitHostPort(c.Endpoint)
		tc, err := tlsConfig(c.TLS, host)
		if err != nil {
			return err
		}
		if tc != nil {
			cfg.TLS = tc
		}
	}
	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return failed("configuration")
	}
	db := sql.OpenDB(connector)
	defer db.Close()
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		return mysqlError(err)
	}
	defer conn.Close()
	// MySQL counts milliseconds, MariaDB seconds under another name; one of the two has to be accepted, or a slow query would run on
	// after the agent has given up.
	ms := c.EffectiveTimeout().Milliseconds()
	if _, err := conn.ExecContext(ctx, "SET SESSION max_execution_time = "+strconv.FormatInt(ms, 10)); err != nil {
		if _, err := conn.ExecContext(ctx, "SET SESSION max_statement_time = "+strconv.FormatFloat(float64(ms)/1000, 'f', 3, 64)); err != nil {
			return mysqlError(err)
		}
	}
	// As for a PostgreSQL superuser: functions that reach files, replication or other sessions need one of these.
	var privileged int
	if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.user_privileges
		WHERE grantee = concat('\'', substring_index(current_user(), '@', greatest(1, length(current_user()) - length(replace(current_user(), '@', '')))), '\'@\'', substring_index(current_user(), '@', -1), '\'')
			AND privilege_type IN ('SUPER', 'FILE', 'SHUTDOWN', 'SYSTEM_VARIABLES_ADMIN', 'CONNECTION_ADMIN', 'GROUP_REPLICATION_ADMIN',
				'REPLICATION_SLAVE_ADMIN', 'REPLICATION SLAVE ADMIN', 'CONNECTION ADMIN')`).Scan(&privileged); err != nil {
		return mysqlError(err)
	}
	if privileged > 0 {
		return failed("superuser_refused")
	}
	if _, err := conn.ExecContext(ctx, "START TRANSACTION READ ONLY"); err != nil {
		return mysqlError(err)
	}
	defer func() { _, _ = conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK") }()
	if err := fn(conn); err != nil {
		return mysqlError(err)
	}
	return nil
}
