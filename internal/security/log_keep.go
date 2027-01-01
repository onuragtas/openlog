package security

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
)

// The longer-lived copy of the security log (docs/contracts/security-operations.md §12, D-185): how long an organization keeps it, and reading it.

const (
	// DefaultLogKeepDays is how long the lines are kept until an organization chooses, within the limits below. The table itself drops them after MaxLogKeepDays.
	DefaultLogKeepDays = 90
	MinLogKeepDays     = 14
	MaxLogKeepDays     = 365
)

const securityLogsTable = "security_logs_local"

// keepTask removes one day, of everybody (Tenants nil) or of some.
type keepTask struct {
	partition string
	tenants   []string
}

var (
	dayPartition = regexp.MustCompile(`^\d{8}$`)
	safeTenant   = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)
	safeIdent    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// planLogKeep says what has to go today. A day is dropped as a whole when nobody keeps it any more, which costs nothing; the rows of those who keep less are taken out of the
// days that somebody else still keeps.
func planLogKeep(keep map[string]int, partitions []string, today time.Time) []keepTask {
	today = today.UTC().Truncate(24 * time.Hour)
	longest := DefaultLogKeepDays // of a tenant that is not in the list, such as one that was just made
	for _, d := range keep {
		longest = max(longest, d)
	}
	var out []keepTask
	for _, p := range slices.Sorted(slices.Values(partitions)) {
		day, err := time.Parse("20060102", p)
		if err != nil || !dayPartition.MatchString(p) {
			continue
		}
		age := int(today.Sub(day)/(24*time.Hour)) - 1 // every line of the day is older than this
		if age >= longest {
			out = append(out, keepTask{partition: p})
			continue
		}
		var tenants []string
		for t, d := range keep {
			if age >= d && safeTenant.MatchString(t) {
				tenants = append(tenants, t)
			}
		}
		if len(tenants) > 0 {
			slices.Sort(tenants)
			out = append(out, keepTask{p, tenants})
		}
	}
	return out
}

// LogKeeper enforces how long organizations keep the security log (api leader task).
type LogKeeper struct {
	Store             *Store
	Conn              clickhouse.Conn
	Database, Cluster string
	Log               *slog.Logger
}

// Run works until ctx is done.
func (k *LogKeeper) Run(ctx context.Context) {
	for {
		rctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		if err := k.RunOnce(rctx); err != nil && ctx.Err() == nil {
			k.Log.Warn("cannot remove old lines of the security log", "err", err)
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-time.After(6 * time.Hour):
		}
	}
}

// RunOnce removes what is older than its organization keeps.
func (k *LogKeeper) RunOnce(ctx context.Context) error {
	if !safeIdent.MatchString(k.Database) || !safeIdent.MatchString(k.Cluster) {
		return fmt.Errorf("invalid database %q or cluster %q", k.Database, k.Cluster)
	}
	keep := map[string]int{}
	rows, err := k.Store.pool.Query(ctx, `SELECT o.tenant_id, coalesce(s.log_keep_days, $1) FROM organizations o LEFT JOIN security_settings s ON s.org_id = o.id WHERE o.deleted_at IS NULL`, DefaultLogKeepDays)
	if err != nil {
		return err
	}
	for rows.Next() {
		var (
			tenant string
			days   int
		)
		if err := rows.Scan(&tenant, &days); err != nil {
			rows.Close()
			return err
		}
		keep[tenant] = days
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var partitions []string
	if err := k.Conn.QueryRow(ch.Context(ctx, ch.WithParameters(ch.Parameters{"db": k.Database, "t": securityLogsTable})), fmt.Sprintf(
		`SELECT groupUniqArray(partition_id) FROM clusterAllReplicas('%s', system.parts) WHERE database = {db:String} AND table = {t:String} AND active`, k.Cluster)).Scan(&partitions); err != nil {
		return err
	}
	table := fmt.Sprintf("`%s`.%s", k.Database, securityLogsTable)
	for _, t := range planLogKeep(keep, partitions, k.Store.clock()) {
		if t.tenants == nil {
			if err := k.Conn.Exec(ctx, fmt.Sprintf("ALTER TABLE %s ON CLUSTER '%s' DROP PARTITION ID '%s'", table, k.Cluster, t.partition)); err != nil {
				return err
			}
			continue
		}
		in := "'" + strings.Join(t.tenants, "','") + "'"
		// A mutation rewrites the day, so it is made only when there is something to remove.
		var n uint64
		if err := k.Conn.QueryRow(ctx, fmt.Sprintf("SELECT count() FROM cluster('%s', %s) WHERE _partition_id = '%s' AND tenant_id IN (%s)", k.Cluster, table, t.partition, in)).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		if err := k.Conn.Exec(ctx, fmt.Sprintf("ALTER TABLE %s ON CLUSTER '%s' DELETE IN PARTITION ID '%s' WHERE tenant_id IN (%s)", table, k.Cluster, t.partition, in)); err != nil {
			return err
		}
	}
	return nil
}

// SecurityLogFilter selects lines of the security log.
type SecurityLogFilter struct {
	HostID   string
	Query    string // in the text, without regard to case
	From, To time.Time
	Limit    int
	Offset   int
}

// SecurityLogLine is one line.
type SecurityLogLine struct {
	At               time.Time
	HostID, HostName string
	Program          string
	Text             string
}

// SecurityLog returns the newest lines that match.
func SecurityLog(ctx context.Context, sc *query.Scope, f SecurityLogFilter) ([]SecurityLogLine, error) {
	q := sc.From(query.SecurityLogs).Columns("toUnixTimestamp64Nano(timestamp) AS ts", "host_id AS hid", "host_name AS hname", "attributes[{attr_source:String}] AS src",
		"attributes[{attr_path:String}] AS path", "attributes[{attr_identifier:String}] AS ident", "attributes[{attr_command:String}] AS cmd", "substringUTF8(body, 1, 4096) AS b").
		Param("attr_source", attrLogSource).Param("attr_path", attrLogPath).Param("attr_identifier", attrIdentifier).Param("attr_command", attrCommand)
	whereTime(q, f.From, f.To)
	if f.HostID != "" {
		q.Where("host_id = {host:String}").Param("host", f.HostID)
	}
	if f.Query != "" {
		q.Where("positionCaseInsensitiveUTF8(body, {q:String}) > 0").Param("q", f.Query)
	}
	rows, err := sc.Query(ctx, q.OrderBy("ts DESC", "hid", "b").Limit(f.Limit).Offset(f.Offset))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SecurityLogLine{}
	for rows.Next() {
		var (
			x                        SecurityLogLine
			ts                       int64
			src, path, ident, cmd, b string
		)
		if err := rows.Scan(&ts, &x.HostID, &x.HostName, &src, &path, &ident, &cmd, &b); err != nil {
			return nil, err
		}
		x.At = time.Unix(0, ts).UTC()
		e := ParseEvent(LogRecord{At: x.At, HostID: x.HostID, HostName: x.HostName, Body: b, Attributes: map[string]string{attrLogSource: src, attrLogPath: path, attrIdentifier: ident, attrCommand: cmd}})
		x.Program, x.Text = e.Program, Mask(e.Message)
		out = append(out, x)
	}
	return out, rows.Err()
}
