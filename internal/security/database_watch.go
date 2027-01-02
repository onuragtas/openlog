package security

import (
	"context"
	"encoding/csv"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Database watches (docs/contracts/custom-checks.md §5): the log of a database, which the infra agent of its host already collects, is
// taken apart into events of the category database_activity, and the rules decide. What is normal comes from the watch: an event says
// whether its table is sensitive, whether it touches a decoy and whether the watch expects this account from this client.
//
// The stream works exactly like the one of the log rules: the same cursor, overlap and sweep for late logs (engine.go).

// StreamDatabase is the stream of the watches. It has a table of its own (0141).
const StreamDatabase = "database"

// Operations of a database event.
const (
	opWrite     = "write"
	opRead      = "read"
	opSchema    = "schema"
	opPrivilege = "privilege"
	opConnect   = "connect"
	opRefused   = "refused"
	opSettings  = "settings"
)

// databaseLine is a line of a database's log, taken apart. Values never get this far: everything after the name of an object is cut.
type databaseLine struct {
	operation string
	command   string // INSERT, ALTER ROLE, pgaudit.log = none
	role      string
	client    string // an address, a host name or "local"; "" = the log does not say
	database  string
	object    string // schema.table, or db.table for MariaDB
	// everywhere: it concerns the whole server, whatever database it was said in.
	everywhere bool
}

var (
	// A prefix is only accepted in the two forms below. In any other, a name or a program chosen by the client could stand before the
	// fields and look like them: "%m [%p] %q%u@%d %h " and "... user=%u,db=%d,client=%h ".
	pgPrefix = `^(?:\[[\d-]+\] )*(?:\d{4}-\d\d-\d\d \d\d:\d\d:\d\d(?:\.\d+)? [A-Za-z0-9+:_/-]+ )?(?:\[\d+\]:? )*(?:\[[\d-]+\] )*`
	pgUser   = regexp.MustCompile(pgPrefix + `(?:([^\s@]+)@([^\s@]+)(?: (\[local\]|[^\s@]+))?|user=([^\s,]*),db=([^\s,]*),client=([^\s,]*)) +(LOG|FATAL|ERROR|WARNING|NOTICE):  (?s:(.*))$`)
	pgServer = regexp.MustCompile(pgPrefix + `LOG:  (?s:(.*))$`)
	pgParam  = regexp.MustCompile(`^parameter "(pgaudit\.[a-z_]+|log_connections|log_line_prefix|log_destination|log_statement|log_min_messages|logging_collector|session_preload_libraries)" (?:changed to "([^"]*)"|(removed))`)
	pgPort   = regexp.MustCompile(`\(\d+\)$`)
	// timestamp,host,user,client,connection,query,OPERATION,database,object; without the timestamp when it goes to syslog.
	mariaLine = regexp.MustCompile(`^(?:\d{8} \d\d:\d\d:\d\d,)?[^,]*,([^,]*),([^,]*),\d+,\d+,([A-Z_]+),([^,]*),(?s:(.*))$`)
)

// mariaPrivileges are the tables of the schema mysql that a GRANT, CREATE USER or ALTER USER writes.
var mariaPrivileges = []string{"user", "db", "tables_priv", "columns_priv", "procs_priv", "proxies_priv", "roles_mapping", "global_priv"}

// parsePostgreSQL takes a line apart. ok is false for a line that is of no interest; unreadable says that the line belongs to the audit
// and does not tell who or from where.
func parsePostgreSQL(msg string) (l databaseLine, ok, unreadable bool) {
	m := pgUser.FindStringSubmatch(msg)
	if m == nil {
		if s := pgServer.FindStringSubmatch(msg); s != nil {
			if p := pgParam.FindStringSubmatch(s[1]); p != nil {
				value := p[2]
				if p[3] != "" {
					value = "default"
				}
				return databaseLine{operation: opSettings, command: p[1] + " = " + value, everywhere: true}, true, false
			}
		}
		return l, false, strings.Contains(msg, "AUDIT: ") || strings.Contains(msg, "connection authorized: ")
	}
	text := m[8]
	l = databaseLine{role: m[1] + m[4], database: m[2] + m[5], client: m[3] + m[6]}
	switch l.client = pgPort.ReplaceAllString(l.client, ""); l.client {
	case "[local]":
		l.client = "local"
	case "":
		unreadable = true
	}
	switch {
	case m[7] == "FATAL":
		l.operation, l.command, l.everywhere = opRefused, "", true
		return l, true, false
	case m[7] != "LOG":
		return l, false, false
	case strings.HasPrefix(text, "replication connection authorized: "):
		// It can copy every database of the server.
		l.operation, l.command, l.everywhere = opConnect, "replication", true
		return l, true, unreadable
	case strings.HasPrefix(text, "connection authorized: "):
		l.operation = opConnect
		return l, true, unreadable
	}
	audit, found := strings.CutPrefix(text, "AUDIT: ")
	if !found {
		return l, false, false
	}
	// OBJECT,1,1,WRITE,INSERT,TABLE,public.payout,<statement>,<parameter>
	fields := auditFields(audit)
	if len(fields) < 7 {
		return l, false, true
	}
	class := fields[3]
	l.command, l.object = fields[4], fields[6]
	switch class {
	case "WRITE":
		l.operation = opWrite
	case "READ":
		l.operation = opRead
	case "DDL":
		l.operation = opSchema
		l.everywhere = slices.Contains([]string{"ALTER SYSTEM", "CREATE DATABASE", "ALTER DATABASE", "DROP DATABASE"}, l.command)
	case "ROLE":
		l.operation = opPrivilege
		// An account belongs to the server; a GRANT on a table to one database.
		l.everywhere = strings.HasSuffix(l.command, " ROLE") || strings.HasSuffix(l.command, " USER")
	default:
		return l, false, false
	}
	return l, true, unreadable
}

// auditFields reads the first fields of an audit line, which quotes a name with a comma like CSV does. The rest can hold a statement with
// any text in it, so it is cut first.
func auditFields(s string) []string {
	quoted, commas, end := false, 0, len(s)
	for i := 0; i < len(s) && end == len(s); i++ {
		switch {
		case s[i] == '"':
			quoted = !quoted
		case s[i] == ',' && !quoted:
			if commas++; commas == 7 {
				end = i
			}
		}
	}
	r := csv.NewReader(strings.NewReader(s[:end]))
	r.LazyQuotes = true
	out, err := r.Read()
	if err != nil {
		return nil
	}
	return out
}

func parseMariaDB(msg string) (l databaseLine, ok bool) {
	m := mariaLine.FindStringSubmatch(msg)
	if m == nil {
		// The plugin's own word in the server's error log.
		if strings.Contains(msg, "server_audit: logging was stopped") {
			return databaseLine{operation: opSettings, command: "server_audit_logging = OFF", everywhere: true}, true
		}
		return l, false
	}
	l = databaseLine{role: m[1], client: m[2], database: m[4]}
	if l.client == "localhost" {
		l.client = "local" // a unix socket; 127.0.0.1 is written as such
	}
	if l.role == "boot" && l.client == "" {
		return l, false // the server creating its own tables
	}
	object, _, _ := strings.Cut(m[5], ",")
	object, _, _ = strings.Cut(object, "|") // RENAME: old|new
	switch op := m[3]; op {
	case "CONNECT":
		l.operation = opConnect
	case "FAILED_CONNECT":
		l.operation, l.everywhere = opRefused, true
	case "QUERY", "QUERY_DDL", "QUERY_DML", "QUERY_DML_NO_SELECT", "QUERY_DCL":
		// The statement itself is not kept.
		text := strings.ToLower(m[5])
		if i := strings.Index(text, "server_audit_"); i >= 0 && strings.Contains(text[:i], "set") {
			name := text[i:]
			if j := strings.IndexFunc(name, func(r rune) bool { return r != '_' && (r < 'a' || r > 'z') }); j > 0 {
				name = name[:j]
			}
			l.operation, l.command, l.everywhere = opSettings, name, true
			return l, true
		}
		return l, false
	case "READ", "WRITE", "CREATE", "ALTER", "DROP", "RENAME":
		if strings.HasPrefix(object, "#sql") {
			return l, false // a temporary name of the server's own
		}
		l.command, l.object = op, l.database+"."+object
		switch {
		case strings.EqualFold(l.database, "mysql") && op == "WRITE" && slices.Contains(mariaPrivileges, object):
			l.operation, l.command, l.object, l.everywhere = opPrivilege, "GRANT or USER", "", true
		case op == "READ":
			l.operation = opRead
		case op == "WRITE":
			l.operation = opWrite
		default:
			l.operation, l.command = opSchema, op+" TABLE"
		}
	default:
		return l, false
	}
	return l, true
}

// expects reports whether one of the pairs is this account from this client. A client that the log does not name matches any of its
// account; that such lines exist is a finding of its own.
func expects(list []string, role, client string) bool {
	for _, p := range list {
		r, c, _ := strings.Cut(p, "@")
		if r != "*" && r != role {
			continue
		}
		if c == "*" || client == "" && r != "*" || strings.EqualFold(c, client) || c == "localhost" && client == "local" {
			return true
		}
		ip, err := netip.ParseAddr(client)
		if err != nil {
			continue
		}
		ip = ip.Unmap().WithZone("")
		if net, err := netip.ParsePrefix(c); err == nil && net.Contains(ip) {
			return true
		}
		if other, err := netip.ParseAddr(c); err == nil && other.Unmap() == ip {
			return true
		}
	}
	return false
}

// sameTable compares a name of the watch with one of the log. A name without a schema means that table in any schema.
func sameTable(want, got string) bool {
	if got == "" {
		return false
	}
	if !strings.Contains(want, ".") {
		_, got, _ = strings.Cut(got, ".")
	}
	return strings.EqualFold(want, strings.ReplaceAll(got, `"`, ""))
}

// event judges a line by the watch. ok is false when it is not about the watched database or nothing the watch speaks about.
func (w *DatabaseWatch) event(id string, l *databaseLine, e *Event) (Event, bool) {
	sensitive, decoy, allowed, object := false, "", false, l.object
	decoyRole := slices.ContainsFunc(w.DecoyRoles, func(r string) bool { return strings.EqualFold(r, l.role) })
	switch {
	case decoyRole:
		decoy, object = "role", l.role
	case !l.everywhere && !strings.EqualFold(l.database, w.Database):
		return Event{}, false
	case l.operation == opRefused:
		return Event{}, false // a wrong password is not news; a decoy's is
	case l.operation == opRead || l.operation == opWrite:
		for _, t := range w.DecoyTables {
			if sameTable(t.Name, l.object) {
				decoy, allowed = "table", expects(t.Readers, l.role, l.client)
			}
		}
		sensitive = slices.ContainsFunc(w.Tables, func(t string) bool { return sameTable(t, l.object) })
		if decoy == "" {
			if l.operation == opRead || !sensitive {
				return Event{}, false
			}
			allowed = expects(w.Writers, l.role, l.client)
		}
	case l.operation == opSchema || l.operation == opPrivilege:
		if len(w.Writers) == 0 {
			return Event{}, false // nobody said who may
		}
		allowed = expects(w.Writers, l.role, l.client)
	case l.operation == opConnect:
		if len(w.Writers)+len(w.Clients) == 0 {
			return Event{}, false
		}
		allowed = expects(w.Writers, l.role, l.client) || expects(w.Clients, l.role, l.client)
	}
	client := orDefault(l.client, "unknown")
	out := Event{At: e.At, HostID: e.HostID, HostName: e.HostName, Category: CategoryDatabase, Verified: e.Verified,
		key: hashKey("database-watch", id, string(e.key[:])),
		Fields: map[string]string{"Operation": l.operation, "Command": l.command, "Role": l.role, "Client": client, "Database": l.database, "Table": l.object,
			"Object": object, "Engine": w.Engine, "Watch": id, "Sensitive": yes(sensitive), "Decoy": decoy, "Allowed": yes(allowed)}}
	return out, true
}

// text is the evidence: what the line said, without anything that could hold a value.
func (l *databaseLine) text() string {
	parts := []string{}
	if l.role != "" {
		parts = append(parts, l.role+"@"+orDefault(l.client, "unknown"))
	}
	if l.database != "" {
		parts = append(parts, "database "+l.database)
	}
	parts = append(parts, l.operation)
	for _, p := range []string{l.command, l.object} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " ")
}

// keywords are texts of which every line of interest has one; ClickHouse filters by them.
func (w *DatabaseWatch) keywords() []string {
	out := slices.Clone(w.DecoyRoles)
	if w.Engine == EnginePostgreSQL {
		return append(out, "AUDIT: ", "connection authorized: ", `parameter "pgaudit.`, `parameter "log_`, `parameter "logging_`, `parameter "session_preload`)
	}
	out = append(out, ",CONNECT,", ",WRITE,", ",CREATE,", ",ALTER,", ",DROP,", ",RENAME,", "server_audit")
	for _, t := range w.DecoyTables {
		_, name, found := strings.Cut(t.Name, ".")
		if !found {
			name = t.Name
		}
		out = append(out, ","+name+",")
	}
	return out
}

// reads reports whether a record is from the log of the watched database. Somebody who writes to the system log under the database's
// name can only add lines, and the journal has the real program beside it.
func (w *DatabaseWatch) reads(r *LogRecord, e *Event) bool {
	source := r.Attributes[attrLogSource]
	if w.Container != "" {
		return source == logSourceContainer && r.Attributes[attrContainer] == w.Container
	}
	switch source {
	case "file":
		return true
	case "journald":
		c := orDefault(r.Attributes[attrCommand], e.Program)
		return strings.HasPrefix(c, "postgres") || strings.HasPrefix(c, "mariadb") || strings.HasPrefix(c, "mysqld")
	}
	return false
}

// watchRun is what the watches of one organization need beside their rules.
type watchRun struct {
	checks []Check // enabled watches
	hosts  []string
	// What the page said about each watch, by id.
	lastLine, unreadable map[string]time.Time
	container            bool
}

func newWatchRun(checks []Check) *watchRun {
	w := &watchRun{checks: checks, lastLine: map[string]time.Time{}, unreadable: map[string]time.Time{}}
	for i := range checks {
		w.hosts = append(w.hosts, checks[i].Definition.HostID)
		w.container = w.container || checks[i].Definition.Watch.Container != ""
	}
	slices.Sort(w.hosts)
	w.hosts = slices.Compact(w.hosts)
	return w
}

func (w *watchRun) keywords() []string {
	var out []string
	for i := range w.checks {
		out = append(out, w.checks[i].Definition.Watch.keywords()...)
	}
	return out
}

// hits matches one page against the rules.
func (w *watchRun) hits(recs []LogRecord, rules []*Rule) []Observation {
	var out []Observation
	w.events(recs, func(c *Check, ev *Event, text string) {
		for _, rule := range rules {
			if fields, ok := rule.Match(ev); ok {
				o := sensorObservation(rule, ev, fields, text)
				o.Evidence[0].Attributes["watchName"] = c.Definition.Name
				out = append(out, o)
			}
		}
	})
	return out
}

// events takes a page apart into what the watches see.
func (w *watchRun) events(recs []LogRecord, each func(c *Check, ev *Event, text string)) {
	for i := range recs {
		r := &recs[i]
		e := ParseEvent(*r)
		for j := range w.checks {
			c := &w.checks[j]
			d := c.Definition.Watch
			if c.Definition.HostID != r.HostID || r.At.Before(c.ActiveSince) || !d.reads(r, &e) {
				continue
			}
			var (
				l              databaseLine
				ok, unreadable bool
			)
			if d.Engine == EnginePostgreSQL {
				l, ok, unreadable = parsePostgreSQL(e.Message)
			} else {
				l, ok = parseMariaDB(e.Message)
			}
			if unreadable {
				w.unreadable[c.ID] = later(w.unreadable[c.ID], r.At)
			}
			if !ok {
				continue
			}
			// Whatever the line says, the log arrives. Its database may be another one of the same server.
			w.lastLine[c.ID] = later(w.lastLine[c.ID], r.At)
			ev, ok := d.event(c.ID, &l, &e)
			if ok {
				each(c, &ev, l.text())
			}
		}
	}
}

// databaseRules are the switched-on rules over database events, built-in and own.
func (s *Store) databaseRules(ctx context.Context, orgID string) ([]*Rule, error) {
	all, err := s.sensorRules(ctx, orgID)
	return slices.DeleteFunc(all, func(r *Rule) bool { return r.Category != CategoryDatabase }), err
}

func (s *Store) activeWatches(ctx context.Context, orgID string) ([]Check, error) {
	list, err := s.ListChecks(ctx, orgID)
	return slices.DeleteFunc(list, func(c Check) bool { return !c.Enabled || c.Definition.Watch == nil }), err
}

// saveWatchLines remembers when the log of each watch last said something.
func (s *Store) saveWatchLines(ctx context.Context, orgID string, w *watchRun) error {
	b := &pgx.Batch{}
	ids := sortedKeys(w.lastLine)
	for _, id := range sortedKeys(w.unreadable) {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	now := s.clock()
	for _, id := range ids {
		b.Queue(`INSERT INTO security_check_state AS s (org_id, check_id, status, started_at, received_at, last_line_at, unreadable_at)
			SELECT c.org_id, c.id, 'ok', 'epoch', 'epoch', $3, $4 FROM security_checks c WHERE c.org_id = $1 AND c.id = $2
			ON CONFLICT (org_id, check_id) DO UPDATE SET last_line_at = greatest(s.last_line_at, EXCLUDED.last_line_at),
				unreadable_at = greatest(s.unreadable_at, EXCLUDED.unreadable_at)`, orgID, id, nullTime(capAt(w.lastLine[id], now)), nullTime(capAt(w.unreadable[id], now)))
	}
	if b.Len() == 0 {
		return nil
	}
	return s.pool.SendBatch(ctx, b).Close()
}

func capAt(t, limit time.Time) time.Time {
	if t.After(limit) {
		return limit
	}
	return t
}
