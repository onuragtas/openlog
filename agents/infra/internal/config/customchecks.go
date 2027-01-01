package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

const maxCustomCheckDatabases = 20

// CustomChecks are the databases that custom checks may read (docs/contracts/custom-checks.md). Without one, nothing runs.
//
// The owner of the host decides here, and openlog cannot change it: which databases, with which account, whether a query that was
// written in openlog may run at all, and how much of a row may leave the host.
type CustomChecks struct {
	Databases []CustomCheckDatabase `yaml:"databases"`
	// Definitions is a file with checks that are defined on this host; their SQL is not sent to openlog.
	Definitions string `yaml:"definitions"`

	// Checks are the contents of Definitions, read by Validate.
	Checks []CustomCheckFile `yaml:"-"`
}

// CustomCheckDatabase is a database with an account of its own.
type CustomCheckDatabase struct {
	Name     string     `yaml:"name"`
	Engine   string     `yaml:"engine"`
	Endpoint string     `yaml:"endpoint"`
	Database string     `yaml:"database"`
	Username string     `yaml:"username"`
	Password Secret     `yaml:"password"`
	TLS      *TLSConfig `yaml:"tls"`
	// SQLFromOpenlog lets queries that were written in openlog run here. Off by default: whoever takes over openlog could then read
	// everything this account may read.
	SQLFromOpenlog bool `yaml:"sql_from_openlog"`
	// Values is how much of a row may leave the host: shown (default: what the check names), masked or none.
	Values string `yaml:"values"`
	// MaxTimeout bounds the statement timeout of a check.
	MaxTimeout Duration `yaml:"max_timeout"`
}

// EffectiveValues returns Values with its default.
func (d *CustomCheckDatabase) EffectiveValues() string {
	if d.Values == "" {
		return customcheck.ValuesShown
	}
	return d.Values
}

// Connection is how to reach the database, with the query and timeout of one check.
func (d *CustomCheckDatabase) Connection(query string, timeout time.Duration) *SQLCheck {
	limit := customcheck.MaxTimeout
	if d.MaxTimeout > 0 {
		limit = d.MaxTimeout.D()
	}
	return &SQLCheck{Name: d.Name, Engine: d.Engine, Endpoint: d.Endpoint, Database: d.Database, Username: d.Username, Password: d.Password, TLS: d.TLS,
		Query: query, Timeout: Duration(min(timeout, limit))}
}

// CustomCheckFile is a check of the definitions file.
type CustomCheckFile struct {
	Name        string               `yaml:"name"`
	Title       string               `yaml:"title"`
	Severity    string               `yaml:"severity"`
	Remediation string               `yaml:"remediation"`
	Kind        string               `yaml:"kind"`
	Database    string               `yaml:"database"`
	Query       string               `yaml:"query"`
	Columns     []customcheck.Column `yaml:"columns"`
	AllowedRows int                  `yaml:"allowed_rows"`
	Operator    string               `yaml:"operator"`
	Threshold   float64              `yaml:"threshold"`
	Interval    Duration             `yaml:"interval"`
	Timeout     Duration             `yaml:"timeout"`

	// Definition is the same as the agent runs it.
	Definition customcheck.Query `yaml:"-"`
}

var customCheckSeverities = []string{"critical", "high", "medium", "low", "info"}

func (c *CustomChecks) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if len(c.Databases) > maxCustomCheckDatabases {
		add("custom_checks.databases: at most %d", maxCustomCheckDatabases)
	}
	names := map[string]bool{}
	for i := range c.Databases {
		d := &c.Databases[i]
		p := fmt.Sprintf("custom_checks.databases[%d].", i)
		if !customcheck.NamePattern.MatchString(d.Name) {
			add("%sname must match %s", p, customcheck.NamePattern)
		} else if names[d.Name] {
			add("%sname %q is used twice", p, d.Name)
		}
		names[d.Name] = true
		if d.Engine != SQLCheckPostgreSQL && d.Engine != SQLCheckMySQL {
			add("%sengine must be %s or %s", p, SQLCheckPostgreSQL, SQLCheckMySQL)
		}
		if sock, ok := strings.CutPrefix(d.Endpoint, "unix:"); ok {
			if !isAbsPath(sock) {
				add("%sendpoint unix:<path> needs an absolute path", p)
			}
		} else if _, _, err := net.SplitHostPort(d.Endpoint); err != nil {
			add("%sendpoint must be host:port or unix:/path", p)
		}
		if d.Database == "" {
			add("%sdatabase is required", p)
		}
		if d.Username == "" {
			add("%susername is required: a role of its own that can only read what the checks need", p)
		}
		if err := d.Password.validate(); err != nil {
			add("%spassword: %v", p, err)
		}
		if d.TLS != nil && d.TLS.CAFile != "" && !isAbsPath(d.TLS.CAFile) {
			add("%stls.ca_file must be an absolute path", p)
		}
		if v := d.EffectiveValues(); v != customcheck.ValuesShown && v != customcheck.ValuesMasked && v != customcheck.ValuesNone {
			add("%svalues must be %s, %s or %s", p, customcheck.ValuesShown, customcheck.ValuesMasked, customcheck.ValuesNone)
		}
		if t := d.MaxTimeout.D(); t != 0 && (t < time.Second || t > customcheck.MaxTimeout) {
			add("%smax_timeout must be between 1s and %s", p, customcheck.MaxTimeout)
		}
	}
	c.Checks = nil
	if c.Definitions == "" {
		return errs
	}
	if !isAbsPath(c.Definitions) {
		add("custom_checks.definitions must be an absolute path")
		return errs
	}
	checks, err := readCustomChecks(c.Definitions)
	if err != nil {
		add("custom_checks.definitions: %v", err)
		return errs
	}
	seen := map[string]bool{}
	for i := range checks {
		x := &checks[i]
		p := fmt.Sprintf("%s: checks[%d]", c.Definitions, i)
		if !customcheck.NamePattern.MatchString(x.Name) || seen[x.Name] {
			add("%s.name must match %s and be used once", p, customcheck.NamePattern)
		}
		seen[x.Name] = true
		if !names[x.Database] {
			add("%s.database: %q is not in custom_checks.databases", p, x.Database)
		}
		known := false
		for _, s := range customCheckSeverities {
			known = known || s == x.Severity
		}
		if !known {
			add("%s.severity must be one of %s", p, strings.Join(customCheckSeverities, ", "))
		}
		if x.Title == "" {
			x.Title = x.Name
		}
		if x.Kind == "" {
			x.Kind = customcheck.KindRows
		}
		if x.Interval%Duration(time.Second) != 0 || x.Timeout%Duration(time.Second) != 0 {
			add("%s: interval and timeout are in whole seconds", p)
		}
		x.Definition = customcheck.Query{Kind: x.Kind, Database: x.Database, SQL: x.Query, Columns: x.Columns, AllowedRows: x.AllowedRows, Operator: x.Operator,
			Threshold: x.Threshold, IntervalSeconds: int(x.Interval.D() / time.Second), TimeoutSeconds: int(x.Timeout.D() / time.Second)}
		if err := x.Definition.Normalize(); err != nil {
			add("%s.%v", p, err)
		}
	}
	c.Checks = checks
	return errs
}

func readCustomChecks(path string) ([]CustomCheckFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Checks []CustomCheckFile `yaml:"checks"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(doc.Checks) > customcheck.MaxChecks {
		return nil, fmt.Errorf("at most %d checks", customcheck.MaxChecks)
	}
	return doc.Checks, nil
}

func (c *CustomChecks) warnings() []string {
	var out []string
	for i := range c.Databases {
		d := &c.Databases[i]
		if d.Password.IsLiteral() {
			out = append(out, fmt.Sprintf("custom_checks.databases[%d].password is a literal value; prefer env:NAME or file:/path", i))
		}
		if d.SQLFromOpenlog {
			out = append(out, fmt.Sprintf("custom_checks.databases[%d] (%s): openlog administrators can read everything that the account %q may read", i, d.Name, d.Username))
		}
	}
	return out
}
