package config

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

// Database engines of a SQL check.
const (
	SQLCheckPostgreSQL = "postgresql"
	SQLCheckMySQL      = "mysql"
)

// Defaults and bounds of a SQL check.
const (
	DefaultSQLCheckInterval = 5 * time.Minute
	DefaultSQLCheckTimeout  = 5 * time.Second
	DefaultSQLCheckMaxRows  = 1000
	maxSQLChecks            = 50
	maxSQLCheckTimeout      = time.Minute
	maxSQLCheckRows         = 100_000
	maxSQLCheckQuery        = 16 << 10
)

// SQLCheck is a business rule as a query that must return no rows (semantic-conventions §6.19).
//
// It is read from this host's config.yaml only. Integration settings can come from openlog; a statement cannot, or whoever
// takes over openlog could run SQL on every monitored database.
type SQLCheck struct {
	// Name identifies the check in metrics and alerts.
	Name string `yaml:"name"`
	// Engine is postgresql or mysql (also MariaDB).
	Engine string `yaml:"engine"`
	// Endpoint is host:port, or unix:/path/to.sock.
	Endpoint string     `yaml:"endpoint"`
	Database string     `yaml:"database"`
	Username string     `yaml:"username"`
	Password Secret     `yaml:"password"`
	TLS      *TLSConfig `yaml:"tls"`
	// Query is one SELECT. Each row it returns is one violation.
	Query    string   `yaml:"query"`
	Interval Duration `yaml:"interval"`
	Timeout  Duration `yaml:"timeout"`
	// MaxRows is where counting stops.
	MaxRows int `yaml:"max_rows"`
}

// EffectiveInterval returns the interval with its default.
func (c *SQLCheck) EffectiveInterval() time.Duration {
	if c.Interval == 0 {
		return DefaultSQLCheckInterval
	}
	return c.Interval.D()
}

// EffectiveTimeout returns the timeout with its default.
func (c *SQLCheck) EffectiveTimeout() time.Duration {
	if c.Timeout == 0 {
		return DefaultSQLCheckTimeout
	}
	return c.Timeout.D()
}

// EffectiveMaxRows returns the row limit with its default.
func (c *SQLCheck) EffectiveMaxRows() int {
	if c.MaxRows == 0 {
		return DefaultSQLCheckMaxRows
	}
	return c.MaxRows
}

// Statement is the query without a trailing semicolon.
func (c *SQLCheck) Statement() string {
	return strings.TrimRight(strings.TrimSpace(c.Query), "; \t\r\n")
}

var (
	sqlCheckName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,62}$`)
	// The database refuses to write in a read-only transaction; this only says so earlier.
	sqlCheckStart = regexp.MustCompile(`(?is)^(?:\s|--[^\n]*\n|/\*.*?\*/)*(?:select|with|table|values)\b`)
)

func validateSQLChecks(checks []SQLCheck) []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if len(checks) > maxSQLChecks {
		add("sql_checks: at most %d", maxSQLChecks)
	}
	seen := map[string]bool{}
	for i := range checks {
		c := &checks[i]
		p := fmt.Sprintf("sql_checks[%d].", i)
		if !sqlCheckName.MatchString(c.Name) {
			add("%sname must match %s", p, sqlCheckName)
		} else if seen[c.Name] {
			add("%sname %q is used twice", p, c.Name)
		}
		seen[c.Name] = true
		if c.Engine != SQLCheckPostgreSQL && c.Engine != SQLCheckMySQL {
			add("%sengine must be %s or %s", p, SQLCheckPostgreSQL, SQLCheckMySQL)
		}
		if sock, ok := strings.CutPrefix(c.Endpoint, "unix:"); ok {
			if !isAbsPath(sock) {
				add("%sendpoint unix:<path> needs an absolute path", p)
			}
		} else if _, _, err := net.SplitHostPort(c.Endpoint); err != nil {
			add("%sendpoint must be host:port or unix:/path", p)
		}
		if c.Database == "" {
			add("%sdatabase is required", p)
		}
		if c.Username == "" {
			add("%susername is required: a role of its own that can only read what the query needs", p)
		}
		if err := c.Password.validate(); err != nil {
			add("%spassword: %v", p, err)
		}
		if c.TLS != nil && c.TLS.CAFile != "" && !isAbsPath(c.TLS.CAFile) {
			add("%stls.ca_file must be an absolute path", p)
		}
		if q := c.Statement(); len(q) > maxSQLCheckQuery || !sqlCheckStart.MatchString(q) {
			add("%squery must be one SELECT of at most %d bytes", p, maxSQLCheckQuery)
		}
		iv, to := c.EffectiveInterval(), c.EffectiveTimeout()
		if iv < 30*time.Second {
			add("%sinterval must be at least 30s", p)
		}
		if to < 100*time.Millisecond || to > maxSQLCheckTimeout || to > iv {
			add("%stimeout must be between 100ms and %s, and not longer than the interval", p, maxSQLCheckTimeout)
		}
		if n := c.EffectiveMaxRows(); n < 1 || n > maxSQLCheckRows {
			add("%smax_rows must be between 1 and %d", p, maxSQLCheckRows)
		}
	}
	return errs
}

func sqlCheckWarnings(checks []SQLCheck) []string {
	var out []string
	for i := range checks {
		if checks[i].Password.IsLiteral() {
			out = append(out, fmt.Sprintf("sql_checks[%d].password is a literal value; prefer env:NAME or file:/path", i))
		}
	}
	return out
}
