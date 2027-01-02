package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What a review may ask beyond the finding and its timeline (docs/contracts/security-review.md §5). Everything here reads, is bound to one
// organization by its Scope or its id, and is bounded.

// LogLine is a log record of a host.
type LogLine struct {
	At      time.Time `json:"at"`
	Program string    `json:"program,omitempty"`
	File    string    `json:"file,omitempty"`
	Service string    `json:"service,omitempty"`
	Text    string    `json:"text"`
}

const maxReviewLine = 600

// HostLogs returns the log lines of a host in [from, to), the oldest first, at most limit; more reports that there were more.
func HostLogs(ctx context.Context, sc *query.Scope, hostID string, from, to time.Time, contains string, limit int) (out []LogLine, more bool, err error) {
	table, service := query.Logs, "service_name AS svc"
	if from.Before(time.Now().Add(-maxLogAge)) {
		table, service = query.SecurityLogs, "'' AS svc" // the other lines of that time are gone (log_keep.go)
	}
	q := sc.From(table).Columns("toUnixTimestamp64Nano(timestamp) AS ts", "substringUTF8(body, 1, "+strconv.Itoa(maxBodyRead)+") AS b", service,
		"attributes[{a_id:String}] AS ident", "attributes[{a_unit:String}] AS unit", "attributes[{a_path:String}] AS path").
		Param("a_id", attrIdentifier).Param("a_unit", attrUnit).Param("a_path", attrLogPath).
		Where("host_id = {host_id:String}").Param("host_id", hostID)
	whereTime(q, from, to)
	if contains != "" {
		whereKeywords(q, []string{contains})
	}
	rows, err := sc.Query(ctx, q.OrderBy("ts", "b").Limit(limit+1))
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out = []LogLine{}
	for rows.Next() {
		var (
			l           LogLine
			ts          int64
			ident, unit string
		)
		if err := rows.Scan(&ts, &l.Text, &l.Service, &ident, &unit, &l.File); err != nil {
			return nil, false, err
		}
		if len(out) == limit {
			return out, true, nil
		}
		l.At, l.Program, l.Text = time.Unix(0, ts).UTC(), orDefault(ident, unit), cutMasked(l.Text, maxReviewLine)
		out = append(out, l)
	}
	return out, false, rows.Err()
}

// cutMasked masks before it cuts: half a secret no longer looks like one.
func cutMasked(s string, n int) string { return Clean(MaskOutgoing(Clean(s, len(s)+4)), n) }

// SensorActivity is a program that was started or a connection that was opened.
type SensorActivity struct {
	At          time.Time `json:"at"`
	Kind        string    `json:"kind"`
	PID         uint32    `json:"pid,omitempty"`
	ParentPID   uint32    `json:"parent_pid,omitempty"`
	Program     string    `json:"program"`
	CommandLine string    `json:"command_line,omitempty"`
	Parent      string    `json:"parent,omitempty"`
	User        string    `json:"user,omitempty"`
	LoginUser   string    `json:"login_user,omitempty"`
	Remote      string    `json:"remote,omitempty"`
	Container   bool      `json:"container,omitempty"`
	Count       uint32    `json:"count,omitempty"`
}

// SensorKinds are the kinds of events that people know as process and connection ("" = both).
func SensorKinds(kind string) []string {
	switch kind {
	case sensorevent.KindProcess:
		return []string{kind}
	case sensorevent.KindConnection:
		return []string{kind, sensorevent.KindDatagram}
	}
	return []string{sensorevent.KindProcess, sensorevent.KindConnection, sensorevent.KindDatagram}
}

// SensorActivities returns what the sensor of a host recorded in [from, to), the oldest first.
func SensorActivities(ctx context.Context, sc *query.Scope, hostID string, from, to time.Time, kind, contains string, limit int) (out []SensorActivity, more bool, err error) {
	kinds := SensorKinds(kind)
	q := sc.From(query.SecurityEvents).Columns("toUnixTimestamp64Nano(timestamp) AS ts", "event_id AS eid", "kind AS k", "detail AS d").
		Where("host_id = {host_id:String}").Param("host_id", hostID).Where("kind IN {kinds:Array(String)}").Param("kinds", kinds)
	whereTime(q, from, to)
	if contains != "" {
		q.Where("(positionCaseInsensitiveUTF8(command_line, {q:String}) > 0 OR positionCaseInsensitiveUTF8(program, {q:String}) > 0 OR user_name = {q:String} OR peer_ip = {q:String})").
			Param("q", contains)
	}
	rows, err := sc.Query(ctx, q.OrderBy("ts", "eid").Limit(limit+1))
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out = []SensorActivity{}
	for rows.Next() {
		var (
			ts          int64
			id, detail  string
			a           SensorActivity
			d           sensorevent.Process
			destination struct {
				RemoteIP   string `json:"remote_ip"`
				RemotePort int    `json:"remote_port"`
				Protocol   string `json:"protocol"`
			}
		)
		if err := rows.Scan(&ts, &id, &a.Kind, &detail); err != nil {
			return nil, false, err
		}
		if len(out) == limit {
			return out, true, nil
		}
		if json.Unmarshal([]byte(detail), &d) != nil || json.Unmarshal([]byte(detail), &destination) != nil {
			continue
		}
		if a.Kind == sensorevent.KindDatagram {
			a.Kind = sensorevent.KindConnection
		}
		a.At, a.PID, a.ParentPID, a.Program, a.Parent = time.Unix(0, ts).UTC(), d.PID, d.PPID, d.Program, d.Parent
		a.CommandLine, a.User, a.LoginUser, a.Container, a.Count = cutMasked(d.CommandLine, maxReviewLine), d.User, d.LoginUser, d.Container, d.Count
		if destination.RemoteIP != "" {
			a.Remote = netJoin(destination.RemoteIP, portText(destination.Protocol, destination.RemotePort))
		}
		out = append(out, a)
	}
	return out, false, rows.Err()
}

// Mention is a host on which a value appears.
type Mention struct {
	HostID   string    `json:"host_id"`
	HostName string    `json:"host_name,omitempty"`
	Where    string    `json:"where"`
	Count    uint64    `json:"count"`
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
	Sample   string    `json:"latest"`
}

const maxMentions = 30

// wholeWord matches value where it stands alone: 192.0.2.1 is not in 192.0.2.12 but in 192.0.2.1:22, and bob is not in bobby or bob.smith.
func wholeWord(value string) string {
	before, after := `[^0-9A-Za-z_-]`, `[^0-9A-Za-z_.-]|\.($|[^0-9A-Za-z])`
	if ip, err := netip.ParseAddr(value); err == nil {
		before, after = `[^0-9.]`, `[^0-9.]|\.($|[^0-9])`
		if ip.Is6() {
			before, after = `[^0-9A-Fa-f:]`, `[^0-9A-Fa-f:]`
		}
	}
	return `(^|` + before + `)` + regexp.QuoteMeta(value) + `($|` + after + `)`
}

// Mentions returns the hosts whose system log or sensor names a value, an address or a user name, in [from, to), the most mentions first.
func Mentions(ctx context.Context, sc *query.Scope, value string, from, to time.Time) ([]Mention, error) {
	word := wholeWord(value)
	logs := sc.From(query.Logs).Columns("host_id AS hid", "toString(any(host_name)) AS hname", "count() AS n", "min(timestamp) AS first_at", "max(timestamp) AS last_at",
		"argMax(substringUTF8(body, 1, 2000), timestamp) AS sample").Where("host_id != ''").
		Where("attributes[{a_src:String}] IN {sources:Array(String)}").Param("a_src", attrLogSource).Param("sources", systemLogSources)
	whereTime(logs, from, to)
	whereKeywords(logs, []string{value})
	logs.Where("match(body, {word:String})").Param("word", word).GroupBy("hid").OrderBy("n DESC", "hid").Limit(maxMentions)

	sensor := sc.From(query.SecurityEvents).Columns("host_id AS hid", "toString(any(host_name)) AS hname", "count() AS n", "min(timestamp) AS first_at", "max(timestamp) AS last_at",
		"argMax(substringUTF8(concat(program, ' ', command_line, ' ', peer_ip), 1, 2000), timestamp) AS sample").
		Where("(user_name = {v:String} OR peer_ip = {v:String})").Param("v", value)
	whereTime(sensor, from, to)
	sensor.GroupBy("hid").OrderBy("n DESC", "hid").Limit(maxMentions)

	out := []Mention{}
	for _, x := range []struct {
		where string
		q     *query.Select
	}{{"system log", logs}, {"security sensor", sensor}} {
		rows, err := sc.Query(ctx, x.q)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			m := Mention{Where: x.where}
			if err := rows.Scan(&m.HostID, &m.HostName, &m.Count, &m.First, &m.Last, &m.Sample); err != nil {
				rows.Close()
				return nil, err
			}
			m.Sample = cutMasked(m.Sample, 300)
			out = append(out, m)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Decision is what people decided about an earlier finding.
type Decision struct {
	Title     string    `json:"title"`
	RuleID    string    `json:"rule"`
	Subject   string    `json:"subject"`
	Item      string    `json:"item,omitempty"`
	SameRule  bool      `json:"same_rule"`
	SameHost  bool      `json:"same_subject"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	LastSeen  time.Time `json:"last_seen"`
	Decisions []string  `json:"decisions"`
}

// EarlierDecisions returns findings of the same rule or subject that a person closed, accepted or commented on, the most alike first.
func (s *Store) EarlierDecisions(ctx context.Context, orgID string, f *Finding) ([]Decision, error) {
	rows, err := s.pool.Query(ctx, `SELECT f.title, f.rule_id, CASE WHEN f.subject_name <> '' THEN f.subject_name ELSE f.subject_id END, f.item, f.rule_id = $3,
			f.subject_type = $4 AND f.subject_id = $5, f.severity, `+statusExpr+`, f.last_seen_at,
			ARRAY(SELECT to_char(h.at AT TIME ZONE 'UTC', 'YYYY-MM-DD') || ' ' || h.kind || CASE WHEN h.note <> '' THEN ': ' || left(h.note, 300) ELSE '' END
				FROM security_finding_history h WHERE h.finding_id = f.id AND h.kind IN ('acknowledged', 'accepted', 'resolved', 'note', 'exception_revoked')
				AND (h.actor_email <> '' OR h.actor_api_key_name <> '') ORDER BY h.id DESC LIMIT 5)
		FROM security_findings f WHERE f.org_id = $1 AND f.id::text <> $2 AND (f.rule_id = $3 OR (f.subject_type = $4 AND f.subject_id = $5))
		AND EXISTS (SELECT 1 FROM security_finding_history h WHERE h.finding_id = f.id AND h.kind IN ('acknowledged', 'accepted', 'resolved', 'note')
			AND (h.actor_email <> '' OR h.actor_api_key_name <> ''))
		ORDER BY (f.rule_id = $3)::int + (f.subject_type = $4 AND f.subject_id = $5)::int DESC, f.last_seen_at DESC, f.id LIMIT 20`,
		orgID, f.ID, f.RuleID, f.Subject.Type, f.Subject.ID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Decision, error) {
		var d Decision
		return d, row.Scan(&d.Title, &d.RuleID, &d.Subject, &d.Item, &d.SameRule, &d.SameHost, &d.Severity, &d.Status, &d.LastSeen, &d.Decisions)
	})
	if out == nil {
		out = []Decision{}
	}
	return out, err
}

// HostAgent is openlog's own agent on a host.
type HostAgent struct {
	Name            string     `json:"name"`
	Version         string     `json:"version"`
	FirstSeen       time.Time  `json:"first_seen"`
	LastSeen        time.Time  `json:"last_seen"`
	UpdatedTo       string     `json:"last_update_to,omitempty"`
	UpdateChangedAt *time.Time `json:"last_update_at,omitempty"`
}

// HostAgent returns the infrastructure agent of a host; nil = none is known.
func (s *Store) HostAgent(ctx context.Context, orgID, hostID string) (*HostAgent, error) {
	var a HostAgent
	err := s.pool.QueryRow(ctx, `SELECT agent_name, agent_version, first_seen_at, last_sync_at, update_to, update_changed_at FROM agent_hosts WHERE org_id = $1 AND host_id = $2`,
		orgID, hostID).Scan(&a.Name, &a.Version, &a.FirstSeen, &a.LastSeen, &a.UpdatedTo, &a.UpdateChangedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	a.Name = strings.TrimSpace(a.Name)
	return &a, err
}
