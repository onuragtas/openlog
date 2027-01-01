package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/netip"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// Custom checks (docs/contracts/custom-checks.md, D-175): what an organization defines about its own business and databases. A query
// runs on a host that allows it and sends its result (check_exchange.go); a watch is evaluated here, over the log of the database
// (database_watch.go). Nothing about any business is in openlog itself.

// SourceChecks is the source of the findings a query opens; the rule is the id of the check.
const SourceChecks = "openlog-checks"

// Types and origins of a check.
const (
	CheckQuery         = "query"
	CheckDatabaseWatch = "database_watch"
	OriginConsole      = "console"
	OriginHost         = "host"
)

// hostCheckPrefix is reserved for the ids of checks that are defined on a host.
const hostCheckPrefix = "host."

// Limits.
const (
	MaxChecksPerOrg    = 200
	maxCheckVersions   = 50
	maxWatchNames      = 200
	maxHostChecks      = customcheck.MaxChecks
	checkTestExpires   = 2 * time.Minute
	checkHistoryKept   = 90 * 24 * time.Hour
	checkTestsInFlight = 5
)

// CheckDefinition is what a person writes. One of Query and Watch is set.
type CheckDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Severity and Remediation are of the findings of a query; those of a watch are in its rules.
	Severity    string             `json:"severity,omitempty"`
	Remediation string             `json:"remediation,omitempty"`
	HostID      string             `json:"host_id"`
	Query       *customcheck.Query `json:"query,omitempty"`
	Watch       *DatabaseWatch     `json:"watch,omitempty"`
}

// DatabaseWatch says what is normal on a database. Everybody else is reported.
type DatabaseWatch struct {
	// Engine is postgresql (pgaudit) or mariadb (server_audit).
	Engine string `json:"engine"`
	// Database is its name as the log has it.
	Database string `json:"database"`
	// Container is the name of the container the database runs in; "" = it logs to the journal or to a file of the host.
	Container string `json:"container,omitempty"`
	// Inspect is the name of this database in custom_checks.databases of the host; with it the agent looks at the audit settings.
	Inspect string `json:"inspect,omitempty"`
	// Tables are the sensitive ones: "payout" or "public.payout".
	Tables []string `json:"tables"`
	// Writers ("role@client") may write, change the schema and connect; Clients may only connect.
	Writers []string `json:"writers"`
	Clients []string `json:"clients"`
	// DecoyRoles and DecoyTables exist only as bait.
	DecoyRoles  []string     `json:"decoy_roles"`
	DecoyTables []DecoyTable `json:"decoy_tables"`
	// QuietMinutes is how long the log may say nothing; 0 = as long as it likes.
	QuietMinutes int `json:"quiet_minutes"`
}

// DecoyTable is a table nobody should read, except for Readers ("role@client"), such as a backup.
type DecoyTable struct {
	Name    string   `json:"name"`
	Readers []string `json:"readers"`
}

// Engines of a watch.
const (
	EnginePostgreSQL = "postgresql"
	EngineMariaDB    = "mariadb"
)

// Check is a stored check with what is known of its last run.
type Check struct {
	ID             string
	Type           string
	Origin         string
	Enabled        bool
	Version        int
	Definition     CheckDefinition
	HostName       string
	CreatedByEmail string
	UpdatedByEmail string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ActiveSince    time.Time // created or switched on; a watch judges no older line
	State          *CheckRunState
	// Silent: the last result is older than it should be, or there never was one.
	Silent bool
	// Findings counts the open and acknowledged ones.
	Findings int
}

// CheckRunState is the newest result of a check.
type CheckRunState struct {
	Status        string
	Error         string
	Failures      int
	StartedAt     time.Time
	ReceivedAt    time.Time
	LastSuccessAt *time.Time
	Result        customcheck.Result
	LastLineAt    *time.Time
	UnreadableAt  *time.Time
}

var (
	databaseName = regexp.MustCompile(`^[^\s@,'"]{1,128}$`)
	roleName     = databaseName
	tableName    = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_$-]{0,127}(?:\.[\p{L}_][\p{L}\p{N}_$-]{0,127})?$`)
	clientName   = regexp.MustCompile(`^[A-Za-z0-9*][A-Za-z0-9.:*_-]{0,252}$`)
)

// normalize checks a definition and fills in its defaults.
func (d *CheckDefinition) normalize() error {
	if d.Name = Mask(oneLine(d.Name, 200)); d.Name == "" {
		return invalid("name", "is required")
	}
	d.Description = Clean(d.Description, 4000)
	if d.HostID = oneLine(d.HostID, 300); d.HostID == "" || len(d.HostID) > 256 {
		return invalid("host_id", "is required")
	}
	if (d.Query == nil) == (d.Watch == nil) {
		return invalid("definition", "needs a query or a watch, and not both")
	}
	if d.Query != nil {
		if !ValidSeverity(d.Severity) {
			return invalid("severity", "must be one of %s", strings.Join(Severities, ", "))
		}
		d.Remediation = Clean(d.Remediation, 4000)
		if d.Query.Columns == nil {
			d.Query.Columns = []customcheck.Column{}
		}
		return queryError("query.", d.Query.Normalize())
	}
	d.Severity, d.Remediation = "", ""
	return d.Watch.normalize()
}

func queryError(prefix string, err error) error {
	var fe *customcheck.FieldError
	if errors.As(err, &fe) {
		return invalid(prefix+fe.Field, "%s", fe.Msg)
	}
	return err
}

func (w *DatabaseWatch) normalize() error {
	if w.Engine != EnginePostgreSQL && w.Engine != EngineMariaDB {
		return invalid("watch.engine", "must be %s or %s", EnginePostgreSQL, EngineMariaDB)
	}
	if !databaseName.MatchString(w.Database) {
		return invalid("watch.database", "must be the name of the database as its log writes it")
	}
	if w.Container = oneLine(w.Container, 200); strings.ContainsAny(w.Container, " \t") {
		return invalid("watch.container", "must be the name of one container")
	}
	if w.Inspect != "" && !customcheck.NamePattern.MatchString(w.Inspect) {
		return invalid("watch.inspect", "must be the name of a database in custom_checks.databases of the host")
	}
	var err error
	if w.Tables, err = names("watch.tables", w.Tables, tableName); err != nil {
		return err
	}
	if w.Writers, err = pairs("watch.writers", w.Writers); err != nil {
		return err
	}
	if w.Clients, err = pairs("watch.clients", w.Clients); err != nil {
		return err
	}
	if w.DecoyRoles, err = names("watch.decoy_roles", w.DecoyRoles, roleName); err != nil {
		return err
	}
	for _, r := range w.DecoyRoles {
		if len(r) < minKeywordBytes {
			return invalid("watch.decoy_roles", "%q is too short: at least %d characters, or every log line would have to be read", r, minKeywordBytes)
		}
		for _, p := range append(append([]string{}, w.Writers...), w.Clients...) {
			if role, _, _ := strings.Cut(p, "@"); strings.EqualFold(role, r) {
				return invalid("watch.decoy_roles", "%q is also an expected account; nobody may use a decoy", r)
			}
		}
	}
	if len(w.DecoyTables) > maxWatchNames {
		return invalid("watch.decoy_tables", "at most %d", maxWatchNames)
	}
	for i := range w.DecoyTables {
		t := &w.DecoyTables[i]
		if t.Name = strings.TrimSpace(t.Name); !tableName.MatchString(t.Name) {
			return invalid("watch.decoy_tables", "%q is not a table name: table or schema.table", t.Name)
		}
		if t.Readers, err = pairs("watch.decoy_tables.readers", t.Readers); err != nil {
			return err
		}
	}
	if w.DecoyTables == nil {
		w.DecoyTables = []DecoyTable{}
	}
	if len(w.Tables)+len(w.Writers)+len(w.DecoyRoles)+len(w.DecoyTables) == 0 {
		return invalid("watch", "names nothing to watch: sensitive tables, expected accounts or a decoy")
	}
	if len(w.Tables) > 0 && len(w.Writers) == 0 {
		return invalid("watch.writers", "name the account and client the application writes with; otherwise every write is reported")
	}
	if w.QuietMinutes != 0 && (w.QuietMinutes < 10 || w.QuietMinutes > 10080) {
		return invalid("watch.quiet_minutes", "must be 0, or between 10 and 10080")
	}
	return nil
}

func names(field string, in []string, pattern *regexp.Regexp) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range in {
		if v = strings.TrimSpace(v); v == "" || seen[v] {
			continue
		}
		if !pattern.MatchString(v) {
			return nil, invalid(field, "%q is not a name", Clean(v, 200))
		}
		seen[v] = true
		out = append(out, v)
	}
	if len(out) > maxWatchNames {
		return nil, invalid(field, "at most %d", maxWatchNames)
	}
	return out, nil
}

// pairs checks a list of role@client. The client is an address, a network, a host name, local (a unix socket) or *.
func pairs(field string, in []string) ([]string, error) {
	out := []string{}
	for _, v := range in {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		role, client, ok := strings.Cut(v, "@")
		if !ok || !roleName.MatchString(role) {
			return nil, invalid(field, "%q must be role@client, such as shop_app@192.0.2.10 or backup@local", Clean(v, 200))
		}
		if strings.Contains(client, "/") {
			if _, err := netip.ParsePrefix(client); err != nil {
				return nil, invalid(field, "%q is not a network", client)
			}
		} else if !clientName.MatchString(client) || strings.Contains(client, "*") && client != "*" {
			return nil, invalid(field, "%q: the client is an address, a network, a host name, local or *", Clean(v, 200))
		}
		out = append(out, v)
	}
	if len(out) > maxWatchNames {
		return nil, invalid(field, "at most %d", maxWatchNames)
	}
	return out, nil
}

func (d *CheckDefinition) kind() string {
	if d.Watch != nil {
		return CheckDatabaseWatch
	}
	return CheckQuery
}

const checkCols = `SELECT c.id, c.type, c.origin, c.enabled, c.version, c.definition, coalesce(h.host_name, a.host_name, ''), coalesce(cu.email, ''), coalesce(uu.email, ''),
	c.created_at, c.updated_at, c.active_since, s.status, coalesce(s.error, ''), coalesce(s.failures, 0), s.started_at, s.received_at, s.last_success_at, s.result,
	s.last_line_at, s.unreadable_at,
	(SELECT count(*) FROM security_findings f WHERE f.org_id = c.org_id AND ` + statusExpr + ` IN ('open', 'acknowledged') AND (f.source = '` + SourceChecks + `' AND f.rule_id = c.id
		OR f.source = 'rules' AND (f.rule_id LIKE 'openlog.database-%' OR f.rule_id LIKE 'openlog.check-%') AND (f.item = c.id OR starts_with(f.item, c.id || ': '))))
	FROM security_checks c LEFT JOIN security_check_state s ON s.org_id = c.org_id AND s.check_id = c.id
	LEFT JOIN security_check_hosts h ON h.org_id = c.org_id AND h.host_id = c.host_id LEFT JOIN agent_hosts a ON a.org_id = c.org_id AND a.host_id = c.host_id
	LEFT JOIN users cu ON cu.id = c.created_by LEFT JOIN users uu ON uu.id = c.updated_by `

func (s *Store) scanCheck(row pgx.CollectableRow) (Check, error) {
	var (
		c        Check
		def, res []byte
		st       CheckRunState
		status   *string
		started  *time.Time
		received *time.Time
	)
	if err := row.Scan(&c.ID, &c.Type, &c.Origin, &c.Enabled, &c.Version, &def, &c.HostName, &c.CreatedByEmail, &c.UpdatedByEmail, &c.CreatedAt, &c.UpdatedAt, &c.ActiveSince,
		&status, &st.Error, &st.Failures, &started, &received, &st.LastSuccessAt, &res, &st.LastLineAt, &st.UnreadableAt, &c.Findings); err != nil {
		return c, err
	}
	if err := json.Unmarshal(def, &c.Definition); err != nil {
		return c, err
	}
	if status != nil {
		st.Status, st.StartedAt, st.ReceivedAt = *status, *started, *received
		if err := json.Unmarshal(res, &st.Result); err != nil {
			return c, err
		}
		c.State = &st
	}
	c.Silent = c.silent(s.clock())
	return c, nil
}

// interval is how often a host runs the check.
func (c *Check) interval() time.Duration {
	if q := c.Definition.Query; q != nil {
		return time.Duration(q.IntervalSeconds) * time.Second
	}
	return customcheck.DefaultInterval
}

// silentAfter is how long a check may go without a result: two intervals and a little, and never less than ingest needs to come back.
func (c *Check) silentAfter() time.Duration {
	return max(2*c.interval()+10*time.Minute, checkSilentAfter)
}

// reports says whether a host sends results for the check at all.
func (c *Check) reports() bool {
	return c.Definition.Query != nil || c.Definition.Watch != nil && c.Definition.Watch.Inspect != ""
}

func (c *Check) lastResult() time.Time {
	at := later(c.ActiveSince, c.UpdatedAt)
	if c.State != nil {
		at = later(at, c.State.ReceivedAt)
	}
	return at
}

func (c *Check) silent(now time.Time) bool {
	return c.Enabled && c.reports() && now.Sub(c.lastResult()) > c.silentAfter()
}

// quiet reports whether the log of a watched database has said nothing for longer than the watch allows, and since when.
func (c *Check) quiet(now time.Time) (time.Time, bool) {
	w := c.Definition.Watch
	if !c.Enabled || w == nil || w.QuietMinutes == 0 {
		return time.Time{}, false
	}
	at := later(c.ActiveSince, c.UpdatedAt)
	if c.State != nil && c.State.LastLineAt != nil {
		at = later(at, *c.State.LastLineAt)
	}
	return at, now.Sub(at) > time.Duration(w.QuietMinutes)*time.Minute
}

// ListChecks returns the checks of an organization.
func (s *Store) ListChecks(ctx context.Context, orgID string) ([]Check, error) {
	rows, err := s.pool.Query(ctx, checkCols+`WHERE c.org_id = $1 ORDER BY c.origin, c.definition->>'name', c.id`, orgID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, s.scanCheck)
	if out == nil {
		out = []Check{}
	}
	return out, err
}

// GetCheck returns one check.
func (s *Store) GetCheck(ctx context.Context, orgID, id string) (*Check, error) {
	rows, err := s.pool.Query(ctx, checkCols+`WHERE c.org_id = $1 AND c.id = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, s.scanCheck)
	return &c, mapErr(err)
}

// checkSummary is what the audit log keeps of a definition: enough to see what changed, without the query. The query is in the version.
func checkSummary(d *CheckDefinition, version int) map[string]any {
	out := map[string]any{"name": d.Name, "version": version, "host_id": d.HostID}
	if q := d.Query; q != nil {
		sum := sha256.Sum256([]byte(q.SQL))
		out["database"], out["severity"], out["sql_sha256"] = q.Database, d.Severity, hex.EncodeToString(sum[:])
	} else {
		out["database"], out["tables"], out["writers"], out["clients"] = d.Watch.Database, d.Watch.Tables, d.Watch.Writers, d.Watch.Clients
	}
	return out
}

// CreateCheck stores a new check, switched on.
func (s *Store) CreateCheck(ctx context.Context, orgID, id string, d CheckDefinition, a Actor) (*Check, error) {
	if !ruleIDPattern.MatchString(id) {
		return nil, invalid("id", "must match %s", ruleIDPattern)
	}
	if strings.HasPrefix(id, builtinPrefix) || strings.HasPrefix(id, hostCheckPrefix) {
		return nil, invalid("id", "ids that start with %s or %s are taken", builtinPrefix, hostCheckPrefix)
	}
	if err := d.normalize(); err != nil {
		return nil, err
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var n int
		// The organization's row serializes the count with the insert.
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_checks WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE) AND origin = 'console'`,
			orgID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxChecksPerOrg {
			return invalid("check", "the organization already has %d custom checks; delete some first", MaxChecksPerOrg)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO security_checks (org_id, id, type, host_id, definition, created_by, updated_by, created_at, updated_at, active_since)
			VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $7, $7) ON CONFLICT DO NOTHING`, orgID, id, d.kind(), d.HostID, d, nullID(a.UserID), now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return invalid("id", "a check with this id exists")
		}
		b := &pgx.Batch{}
		saveVersion(b, orgID, id, 1, &d, nil, a, now)
		audit(b, orgID, a, "security.check.create", "security_check", id, checkSummary(&d, 1))
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.GetCheck(ctx, orgID, id)
}

func saveVersion(b *pgx.Batch, orgID, id string, version int, d *CheckDefinition, restored *int, a Actor, now time.Time) {
	b.Queue(`INSERT INTO security_check_versions (org_id, check_id, version, definition, restored_from, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orgID, id, version, d, restored, nullID(a.UserID), now)
	b.Queue(`DELETE FROM security_check_versions WHERE org_id = $1 AND check_id = $2 AND version <= $3`, orgID, id, version-maxCheckVersions)
}

// errHostCheck refuses what only the owner of the host can do.
func errHostCheck() error {
	return invalid("check", "is defined in a file on its host and is changed there; here it can be switched off")
}

// UpdateCheck stores a new version. version is the one the editor saw, so that two people do not overwrite each other.
func (s *Store) UpdateCheck(ctx context.Context, orgID, id string, version int, d CheckDefinition, a Actor) (*Check, error) {
	if err := d.normalize(); err != nil {
		return nil, err
	}
	if err := s.changeCheck(ctx, orgID, id, version, &d, nil, a); err != nil {
		return nil, err
	}
	return s.GetCheck(ctx, orgID, id)
}

// RestoreCheck makes an old version the newest one.
func (s *Store) RestoreCheck(ctx context.Context, orgID, id string, from int, a Actor) (*Check, error) {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT definition FROM security_check_versions WHERE org_id = $1 AND check_id = $2 AND version = $3`, orgID, id, from).Scan(&raw); err != nil {
		return nil, mapErr(err)
	}
	var d CheckDefinition
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	if err := d.normalize(); err != nil { // the rules may have become stricter since
		return nil, err
	}
	if err := s.changeCheck(ctx, orgID, id, 0, &d, &from, a); err != nil {
		return nil, err
	}
	return s.GetCheck(ctx, orgID, id)
}

func (s *Store) changeCheck(ctx context.Context, orgID, id string, version int, d *CheckDefinition, restored *int, a Actor) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var (
			origin, kind string
			current      int
			raw          []byte
		)
		if err := tx.QueryRow(ctx, `SELECT origin, type, version, definition FROM security_checks WHERE org_id = $1 AND id = $2 FOR UPDATE`, orgID, id).
			Scan(&origin, &kind, &current, &raw); err != nil {
			return mapErr(err)
		}
		switch {
		case origin == OriginHost:
			return errHostCheck()
		case kind != d.kind():
			return invalid("definition", "a query cannot become a watch, or the other way round")
		case version != 0 && version != current:
			return ErrConflict
		}
		var old CheckDefinition
		if err := json.Unmarshal(raw, &old); err != nil {
			return err
		}
		if reflect.DeepEqual(old, *d) {
			return nil
		}
		current++
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_checks SET definition = $3, host_id = $4, version = $5, updated_by = $6, updated_at = $7 WHERE org_id = $1 AND id = $2`,
			orgID, id, d, d.HostID, current, nullID(a.UserID), now)
		// What the old version found says nothing about the new one.
		b.Queue(`DELETE FROM security_check_state WHERE org_id = $1 AND check_id = $2`, orgID, id)
		saveVersion(b, orgID, id, current, d, restored, a, now)
		action, details := "security.check.update", checkSummary(d, current)
		if restored != nil {
			action, details["restored_from"] = "security.check.restore", *restored
		}
		audit(b, orgID, a, action, "security_check", id, details)
		return tx.SendBatch(ctx, b).Close()
	})
}

// SetCheckEnabled switches a check on or off.
func (s *Store) SetCheckEnabled(ctx context.Context, orgID, id string, enabled bool, a Actor) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var (
			was  bool
			name string
		)
		if err := tx.QueryRow(ctx, `SELECT enabled, coalesce(definition->>'name', '') FROM security_checks WHERE org_id = $1 AND id = $2 FOR UPDATE`, orgID, id).Scan(&was, &name); err != nil {
			return mapErr(err)
		}
		if was == enabled {
			return nil
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_checks SET enabled = $3, updated_by = $4, updated_at = $5, active_since = $5 WHERE org_id = $1 AND id = $2`, orgID, id, enabled, nullID(a.UserID), now)
		action := "security.check.disable"
		if enabled {
			action = "security.check.enable"
		}
		audit(b, orgID, a, action, "security_check", id, map[string]any{"name": name})
		return tx.SendBatch(ctx, b).Close()
	})
}

// DeleteCheck deletes a check with its versions and history. Its findings stay. One that is defined on a host comes back as long as the
// host still has it.
func (s *Store) DeleteCheck(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, `DELETE FROM security_checks WHERE org_id = $1 AND id = $2 RETURNING coalesce(definition->>'name', '')`, orgID, id).Scan(&name); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.check.delete", "security_check", id, map[string]any{"name": name})
		return tx.SendBatch(ctx, b).Close()
	})
}

// CheckVersion is one version of a definition.
type CheckVersion struct {
	Version        int
	Definition     CheckDefinition
	RestoredFrom   *int
	CreatedByEmail string
	CreatedAt      time.Time
}

// CheckRun is a line of the history: equal results in a row are one.
type CheckRun struct {
	Version    int
	Status     string
	Error      string
	Rows       int
	Value      *float64
	Runs       int
	FirstAt    time.Time
	LastAt     time.Time
	DurationMs int64
}

// CheckHistory returns the versions and the results of a check, newest first.
func (s *Store) CheckHistory(ctx context.Context, orgID, id string) ([]CheckVersion, []CheckRun, error) {
	rows, err := s.pool.Query(ctx, `SELECT v.version, v.definition, v.restored_from, coalesce(u.email, ''), v.created_at FROM security_check_versions v
		LEFT JOIN users u ON u.id = v.created_by WHERE v.org_id = $1 AND v.check_id = $2 ORDER BY v.version DESC`, orgID, id)
	if err != nil {
		return nil, nil, err
	}
	versions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CheckVersion, error) {
		var (
			v   CheckVersion
			raw []byte
		)
		if err := row.Scan(&v.Version, &raw, &v.RestoredFrom, &v.CreatedByEmail, &v.CreatedAt); err != nil {
			return v, err
		}
		return v, json.Unmarshal(raw, &v.Definition)
	})
	if err != nil {
		return nil, nil, err
	}
	rows, err = s.pool.Query(ctx, `SELECT version, status, error, row_count, value, runs, first_at, last_at, duration_ms FROM security_check_runs
		WHERE org_id = $1 AND check_id = $2 ORDER BY id DESC LIMIT 200`, orgID, id)
	if err != nil {
		return nil, nil, err
	}
	runs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CheckRun, error) {
		var r CheckRun
		return r, row.Scan(&r.Version, &r.Status, &r.Error, &r.Rows, &r.Value, &r.Runs, &r.FirstAt, &r.LastAt, &r.DurationMs)
	})
	return versions, runs, err
}

// CheckHost is a host that offers databases to custom checks.
type CheckHost struct {
	HostID       string
	HostName     string
	AgentVersion string
	Databases    []customcheck.Database
	LastSeenAt   time.Time
	// Online: it asked within the last minutes, so a test will be answered.
	Online bool
}

// CheckHosts lists the hosts that have custom_checks in their configuration.
func (s *Store) CheckHosts(ctx context.Context, orgID string) ([]CheckHost, error) {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT host_id, host_name, agent_version, databases, last_seen_at FROM security_check_hosts WHERE org_id = $1 ORDER BY host_name, host_id LIMIT 1000`, orgID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CheckHost, error) {
		var (
			h   CheckHost
			raw []byte
		)
		if err := row.Scan(&h.HostID, &h.HostName, &h.AgentVersion, &raw, &h.LastSeenAt); err != nil {
			return h, err
		}
		h.Online = now.Sub(h.LastSeenAt) < 3*time.Minute
		return h, json.Unmarshal(raw, &h.Databases)
	})
	if out == nil {
		out = []CheckHost{}
	}
	return out, err
}

// CheckTest is a query that runs once and opens no finding.
type CheckTest struct {
	ID string
	// Status is queued, running, done or expired (the host did not answer in time).
	Status    string
	Result    *customcheck.Result
	Columns   []customcheck.Column
	CreatedAt time.Time
}

// TestCheck asks a host to run a query once. Who tests can read what the database account can read, so it is audited like a change.
func (s *Store) TestCheck(ctx context.Context, orgID, hostID string, q customcheck.Query, a Actor) (*CheckTest, error) {
	if err := queryError("query.", q.Normalize()); err != nil {
		return nil, err
	}
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT databases FROM security_check_hosts WHERE org_id = $1 AND host_id = $2`, orgID, hostID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, invalid("host_id", "this host has no custom_checks in its configuration, or its agent has not reported yet")
	} else if err != nil {
		return nil, err
	}
	var offered []customcheck.Database
	if err := json.Unmarshal(raw, &offered); err != nil {
		return nil, err
	}
	allowed := false
	for _, d := range offered {
		allowed = allowed || d.Name == q.Database && d.RemoteSQL
	}
	if !allowed {
		return nil, invalid("query.database", "the host does not let queries from openlog run on %s (sql_from_openlog)", q.Database)
	}
	now := s.clock()
	t := &CheckTest{Status: "queued", Columns: q.Columns, CreatedAt: now}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_check_tests WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE) AND status <> 'done' AND created_at > $2`,
			orgID, now.Add(-checkTestExpires)).Scan(&n); err != nil {
			return err
		}
		if n >= checkTestsInFlight {
			return invalid("query", "%d tests are running; wait for them", checkTestsInFlight)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_check_tests (org_id, host_id, query, created_by, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING id::text`,
			orgID, hostID, q, nullID(a.UserID), now).Scan(&t.ID); err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.check.test", "host", hostID, map[string]any{"database": q.Database, "sql": Clean(Mask(q.SQL), 4000), "columns": q.Columns})
		return tx.SendBatch(ctx, b).Close()
	})
	return t, err
}

// GetCheckTest returns a test. Only who asked for it can read the rows.
func (s *Store) GetCheckTest(ctx context.Context, orgID, id, userID string) (*CheckTest, error) {
	if !validID(id) || !validID(userID) {
		return nil, ErrNotFound
	}
	var (
		t          = CheckTest{ID: id}
		query, res []byte
		q          customcheck.Query
	)
	if err := s.pool.QueryRow(ctx, `SELECT status, query, result, created_at FROM security_check_tests WHERE org_id = $1 AND id = $2 AND created_by = $3`, orgID, id, userID).
		Scan(&t.Status, &query, &res, &t.CreatedAt); err != nil {
		return nil, mapErr(err)
	}
	if err := json.Unmarshal(query, &q); err != nil {
		return nil, err
	}
	t.Columns = q.Columns
	if res != nil {
		t.Result = &customcheck.Result{}
		return &t, json.Unmarshal(res, t.Result)
	}
	if s.clock().Sub(t.CreatedAt) > checkTestExpires {
		t.Status = "expired"
	}
	return &t, nil
}
