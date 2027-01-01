// Package customcheck is what openlog and openlog-infra-agent say to each other about custom checks (docs/contracts/custom-checks.md):
// the definition of a query, what the agent asks for and what it answers. Both sides check a definition with the same code.
package customcheck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

// Path is where the agent asks for its checks and delivers results, below the ingest endpoint.
const Path = "/v1/openlog/agent/checks"

// Kinds of a query.
const (
	// KindRows: every row is something that should not exist.
	KindRows = "rows"
	// KindNumber: one row whose first column is compared with a threshold.
	KindNumber = "number"
	// KindEvents: every row is something that happened, and is reported once.
	KindEvents = "events"
)

// Masks of a column.
const (
	MaskNone    = ""
	MaskPartial = "partial" // the last four characters
	MaskHash    = "hash"    // a keyed hash: equal values look equal, and only the host could say which they are
)

// Limits. MaxRows is where reading stops; SampleRows and EventRows are how many rows may leave the host.
const (
	MaxQueryBytes   = 16 << 10
	MaxColumns      = 8
	MaxRows         = 1000
	SampleRows      = 7 // the evidence of a finding keeps the eight newest samples, and one of them says how many rows there were
	EventRows       = 100
	MaxValueRunes   = 200
	MinInterval     = time.Minute
	MaxInterval     = 24 * time.Hour
	DefaultInterval = 5 * time.Minute
	MaxTimeout      = 30 * time.Second
	DefaultTimeout  = 5 * time.Second
	MaxChecks       = 100 // per host and source
)

// SincePlaceholder stands for the time of the last successful run in a query of kind events. The agent replaces it with a UTC time it
// made itself, so nothing foreign enters the statement.
const SincePlaceholder = "{since}"

// Column is a column of the query that may leave the host. All others are not even read.
type Column struct {
	Name string `json:"name" yaml:"name"`
	Mask string `json:"mask,omitempty" yaml:"mask"`
}

// Query is what runs on the host.
type Query struct {
	Kind string `json:"kind"`
	// Database is the name of an entry of custom_checks.databases in the host's own configuration.
	Database string `json:"database"`
	SQL      string `json:"sql"`
	// Columns: the first one identifies a row (events) or holds the number (number).
	Columns []Column `json:"columns"`
	// AllowedRows is how many rows are known and accepted (rows).
	AllowedRows int `json:"allowed_rows,omitempty"`
	// Operator and Threshold say when a number is reported (number).
	Operator        string  `json:"operator,omitempty"`
	Threshold       float64 `json:"threshold,omitempty"`
	IntervalSeconds int     `json:"interval_seconds"`
	TimeoutSeconds  int     `json:"timeout_seconds"`
}

// FieldError names the field that is wrong.
type FieldError struct{ Field, Msg string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg }

func wrong(field, format string, a ...any) error {
	return &FieldError{field, fmt.Sprintf(format, a...)}
}

// Operators of a number check.
var Operators = []string{">", ">=", "<", "<=", "=", "!="}

var (
	// NamePattern is the name of a database entry and of a check that is defined on the host.
	NamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,62}$`)
	columnName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)
	// The database refuses to write in a read-only transaction; this only says so earlier.
	queryStart = regexp.MustCompile(`(?is)^(?:\s|--[^\n]*\n|/\*.*?\*/)*(?:select|with|table|values)\b`)
)

// Normalize fills in the defaults and checks the definition.
func (q *Query) Normalize() error {
	q.SQL = strings.TrimRight(strings.TrimSpace(q.SQL), "; \t\r\n")
	if q.IntervalSeconds == 0 {
		q.IntervalSeconds = int(DefaultInterval / time.Second)
	}
	if q.TimeoutSeconds == 0 {
		q.TimeoutSeconds = int(DefaultTimeout / time.Second)
	}
	if !NamePattern.MatchString(q.Database) {
		return wrong("database", "must be the name of a database in custom_checks.databases of the host")
	}
	if q.SQL == "" || len(q.SQL) > MaxQueryBytes || strings.ContainsRune(q.SQL, 0) || !queryStart.MatchString(q.SQL+" ") {
		return wrong("sql", "must be one SELECT of at most %d bytes", MaxQueryBytes)
	}
	if len(q.Columns) > MaxColumns {
		return wrong("columns", "at most %d", MaxColumns)
	}
	seen := map[string]bool{}
	for _, c := range q.Columns {
		if !columnName.MatchString(c.Name) {
			return wrong("columns", "%q is not a column name: letters, digits and _; give others a name with AS", c.Name)
		}
		if seen[strings.ToLower(c.Name)] {
			return wrong("columns", "%s is named twice", c.Name)
		}
		seen[strings.ToLower(c.Name)] = true
		if c.Mask != MaskNone && c.Mask != MaskPartial && c.Mask != MaskHash {
			return wrong("columns", "mask must be empty, %s or %s", MaskPartial, MaskHash)
		}
	}
	switch q.Kind {
	case KindRows:
		if q.AllowedRows < 0 || q.AllowedRows >= MaxRows {
			return wrong("allowed_rows", "must be between 0 and %d", MaxRows-1)
		}
		q.Operator, q.Threshold = "", 0
	case KindNumber:
		if len(q.Columns) == 0 {
			return wrong("columns", "name the column that holds the number first")
		}
		if !Compares(q.Operator) {
			return wrong("operator", "must be one of %s", strings.Join(Operators, " "))
		}
		if math.IsNaN(q.Threshold) || math.IsInf(q.Threshold, 0) {
			return wrong("threshold", "must be a number")
		}
		q.AllowedRows = 0
	case KindEvents:
		if len(q.Columns) == 0 {
			return wrong("columns", "name the column that identifies a row first")
		}
		if !strings.Contains(q.SQL, SincePlaceholder) {
			return wrong("sql", "must limit the rows to new ones, such as: created_at > '%s'", SincePlaceholder)
		}
		q.AllowedRows, q.Operator, q.Threshold = 0, "", 0
	default:
		return wrong("kind", "must be %s, %s or %s", KindRows, KindNumber, KindEvents)
	}
	if d := time.Duration(q.IntervalSeconds) * time.Second; d < MinInterval || d > MaxInterval {
		return wrong("interval_seconds", "must be between %d and %d", int(MinInterval/time.Second), int(MaxInterval/time.Second))
	}
	if d := time.Duration(q.TimeoutSeconds) * time.Second; d < time.Second || d > MaxTimeout {
		return wrong("timeout_seconds", "must be between 1 and %d", int(MaxTimeout/time.Second))
	}
	return nil
}

// Compares reports whether op is an operator.
func Compares(op string) bool {
	for _, o := range Operators {
		if o == op {
			return true
		}
	}
	return false
}

// Holds reports whether "value op threshold" is true, which is when a number is reported.
func (q *Query) Holds(value float64) bool {
	switch q.Operator {
	case ">":
		return value > q.Threshold
	case ">=":
		return value >= q.Threshold
	case "<":
		return value < q.Threshold
	case "<=":
		return value <= q.Threshold
	case "=":
		return value == q.Threshold
	case "!=":
		return value != q.Threshold
	}
	return false
}

// Check is a query the server wants the host to run.
type Check struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Query
}

// Inspection asks for the state of a database's audit log. The agent has the statements for it; only names come from the server.
type Inspection struct {
	ID          string   `json:"id"`
	Version     int      `json:"version"`
	Database    string   `json:"database"`
	Tables      []string `json:"tables"`
	DecoyTables []string `json:"decoy_tables"`
	DecoyRoles  []string `json:"decoy_roles"`
}

// Codes of a Problem: what is wrong with the audit log of a database.
const (
	ProblemAuditMissing        = "audit_missing"         // the audit extension or plugin is not loaded
	ProblemAuditOff            = "audit_off"             // it is loaded and switched off
	ProblemAuditClasses        = "audit_classes"         // schema or privilege changes, or connections, are not in it
	ProblemAuditRole           = "audit_role"            // pgaudit.role is empty or names no role
	ProblemAuditOverride       = "audit_override"        // a role or database has its own, different audit setting
	ProblemConnections         = "connections_off"       // connections are not logged
	ProblemLinePrefix          = "line_prefix"           // the log does not say who and from where
	ProblemValuesInLog         = "values_in_log"         // the log holds statements, and so values
	ProblemTableMissing        = "table_missing"         // a sensitive table does not exist
	ProblemTableNotAudited     = "table_not_audited"     // writes to it are not logged
	ProblemDecoyRoleMissing    = "decoy_role_missing"    // the decoy account does not exist
	ProblemDecoyRoleNoLogin    = "decoy_role_nologin"    // nobody can try it
	ProblemDecoyRolePrivileged = "decoy_role_privileged" // it opens something
	ProblemDecoyTableMissing   = "decoy_table_missing"
	ProblemDecoyNotAudited     = "decoy_table_not_audited"
)

// Problem is one thing an inspection found. Subject is the table or role it is about.
type Problem struct {
	Code    string `json:"code"`
	Subject string `json:"subject,omitempty"`
}

// Values of Database.Values: how much of a row may leave the host, whatever a definition asks for.
const (
	ValuesShown  = "shown"
	ValuesMasked = "masked"
	ValuesNone   = "none"
)

// Database is a database the host offers.
type Database struct {
	Name   string `json:"name"`
	Engine string `json:"engine"`
	// RemoteSQL: queries written in openlog may run on it.
	RemoteSQL bool   `json:"remote_sql"`
	Values    string `json:"values"`
}

// HostCheck is a check that is defined in a file on the host. Its SQL stays there.
type HostCheck struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Severity        string   `json:"severity"`
	Remediation     string   `json:"remediation,omitempty"`
	Kind            string   `json:"kind"`
	Database        string   `json:"database"`
	Columns         []Column `json:"columns"`
	AllowedRows     int      `json:"allowed_rows,omitempty"`
	Operator        string   `json:"operator,omitempty"`
	Threshold       float64  `json:"threshold,omitempty"`
	IntervalSeconds int      `json:"interval_seconds"`
	TimeoutSeconds  int      `json:"timeout_seconds"`
}

// Statuses of a Result.
const (
	StatusOK       = "ok"       // it ran, and nothing is to be reported
	StatusViolated = "violated" // it ran, and something is
	StatusError    = "error"    // it did not run, which says nothing about the data
)

// Row is one row of a result: the values of Query.Columns in their order, masked on the host.
type Row struct {
	// Key tells rows apart: a hash of the first column with a key that never leaves the host.
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

// Result is what a run found.
type Result struct {
	// Check is the id of a Check or Inspection, or of a test. Host is set instead for the name of a HostCheck.
	Check     string    `json:"check,omitempty"`
	Host      string    `json:"host_check,omitempty"`
	Version   int       `json:"version,omitempty"`
	StartedAt time.Time `json:"started_at"`
	Millis    int64     `json:"duration_ms"`
	Status    string    `json:"status"`
	// Error is a code: a SQLSTATE, a MySQL error number or a word of the agent's. The text of a database error can quote a value.
	Error string `json:"error,omitempty"`
	// RowCount stops at MaxRows; Truncated says that there are more, or that not all of them were sent.
	RowCount  int      `json:"row_count"`
	Truncated bool     `json:"truncated,omitempty"`
	Value     *float64 `json:"value,omitempty"`
	Rows      []Row    `json:"rows,omitempty"`
	// Problems are the result of an Inspection.
	Problems []Problem `json:"problems,omitempty"`
}

// Request is the body of a POST to Path.
type Request struct {
	HostID    string      `json:"host_id"`
	HostName  string      `json:"host_name"`
	Agent     string      `json:"agent_version"`
	Revision  string      `json:"revision"`
	Databases []Database  `json:"databases"`
	Checks    []HostCheck `json:"checks"`
	Results   []Result    `json:"results"`
	Tests     []Result    `json:"tests"`
}

// Response is the answer. Checks and Inspections are meant only when Revision differs from the one that was sent.
type Response struct {
	PollSeconds int          `json:"poll_seconds"`
	Revision    string       `json:"revision"`
	Checks      []Check      `json:"checks"`
	Inspections []Inspection `json:"inspections"`
	// Tests run once, now.
	Tests []Check `json:"tests"`
}
