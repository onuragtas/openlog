package security

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
)

// LogReader is what the engine needs of the log store. Every call is bound to one tenant.
type LogReader interface {
	// Page returns up to limit candidate records of [from, to) after the position, in a total order.
	Page(ctx context.Context, tenantID string, q PageQuery) ([]LogRecord, Position, error)
	// Preceding returns the newest records of one host in [from, to] that contain one of keywords and all of values.
	Preceding(ctx context.Context, tenantID, hostID string, keywords, values []string, from, to time.Time, limit int) ([]LogRecord, error)
	// Counts returns how many log records every step from from has; only steps that have any.
	Counts(ctx context.Context, tenantID string, from, to time.Time, step time.Duration) (map[time.Time]int64, error)
	// FirstSeen returns when each host's system log starts, looking back to since.
	FirstSeen(ctx context.Context, tenantID string, hostIDs []string, since time.Time) (map[string]time.Time, error)
}

// PageQuery selects candidate records.
type PageQuery struct {
	Keywords []string
	// SystemFilesOnly leaves out every file but those syslog writes.
	SystemFilesOnly bool
	// HostIDs reads the logs of these hosts only; nil = of all.
	HostIDs []string
	// Containers also reads what containers print.
	Containers bool
	From, To   time.Time
	After      Position
	Limit      int
}

// Position is a place in the order of Page; the zero value is the start.
type Position struct {
	At     time.Time
	HostID string
	Hash   uint64
}

// maxNeedles is how many texts one multiSearchAny takes.
const maxNeedles = 250

// maxBodyRead bounds what is read of one record: no rule needs more of a line, and a body can have megabytes.
const maxBodyRead = 8192

// ClickHouseLogs reads the logs table through the tenant-scoped query layer.
type ClickHouseLogs struct{ DB *query.DB }

var recordAttributes = []string{attrLogSource, attrLogPath, attrIdentifier, attrUnit, attrCommand, attrPID, attrContainer}

func selectRecords(sc *query.Scope, sources []string, extra ...string) *query.Select {
	q := sc.From(query.Logs)
	cols := []string{"toUnixTimestamp64Nano(timestamp) AS ts", "host_id AS hid", "host_name AS hname", "substringUTF8(body, 1, " + strconv.Itoa(maxBodyRead) + ") AS b",
		"host_verified AS hv"}
	for i, a := range recordAttributes {
		name := "attr" + strconv.Itoa(i)
		from := "attributes"
		if a == attrContainer {
			if !slices.Contains(sources, logSourceContainer) {
				cols = append(cols, "'' AS a"+strconv.Itoa(i)) // another column to read, for nothing
				continue
			}
			from = "resource_attributes"
		}
		cols = append(cols, from+"[{"+name+":String}] AS a"+strconv.Itoa(i))
		q.Param(name, a)
	}
	q.Columns(append(cols, extra...)...)
	q.Where("host_id != ''").Where("attributes[{attr0:String}] IN {sources:Array(String)}").Param("sources", sources)
	return q
}

// SystemLogs answers 1 for a record of the kind the rules read; the caller adds the time and a limit of one, which ends the read at the
// first that is found.
func SystemLogs(sc *query.Scope) *query.Select {
	return sc.From(query.Logs).Columns("toUInt64(1)").Where("host_id != ''").
		Where("attributes[{attr0:String}] IN {sources:Array(String)}").Param("attr0", attrLogSource).Param("sources", systemLogSources)
}

func whereKeywords(q *query.Select, keywords []string) {
	var conds []string
	for i := 0; i < len(keywords); i += maxNeedles {
		name := "kw" + strconv.Itoa(i/maxNeedles)
		conds = append(conds, "multiSearchAnyCaseInsensitiveUTF8(body, {"+name+":Array(String)})")
		q.Param(name, keywords[i:min(i+maxNeedles, len(keywords))])
	}
	q.Where("(" + strings.Join(conds, " OR ") + ")")
}

func whereTime(q *query.Select, from, to time.Time) {
	q.Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64}) AND timestamp < fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", from.UnixNano()).Param("t_to", to.UnixNano())
}

// Page implements LogReader.
func (l ClickHouseLogs) Page(ctx context.Context, tenantID string, p PageQuery) ([]LogRecord, Position, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, p.After, err
	}
	// The hash orders records of one host with the same time; equal in all of it means equal for the rules too.
	sources := systemLogSources
	if p.Containers {
		sources = append(slices.Clone(sources), logSourceContainer)
	}
	q := selectRecords(sc, sources, "cityHash64(body, attributes[{attr0:String}], attributes[{attr2:String}], attributes[{attr5:String}]) AS h")
	whereTime(q, p.From, p.To)
	whereKeywords(q, p.Keywords)
	if p.SystemFilesOnly {
		q.Where("(attributes[{attr0:String}] = 'journald' OR match(attributes[{attr1:String}], {files:String}))").
			Param("files", "/"+strings.TrimPrefix(systemLogFile.String(), "^"))
	}
	if p.HostIDs != nil {
		q.Where("host_id IN {host_ids:Array(String)}").Param("host_ids", p.HostIDs)
	}
	if !p.After.At.IsZero() {
		q.Where("(toUnixTimestamp64Nano(timestamp), host_id, h) > ({after_ts:Int64}, {after_host:String}, {after_hash:UInt64})").
			Param("after_ts", p.After.At.UnixNano()).Param("after_host", p.After.HostID).Param("after_hash", p.After.Hash)
	}
	q.OrderBy("ts", "hid", "h").Limit(p.Limit)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, p.After, err
	}
	defer rows.Close()
	var out []LogRecord
	pos := p.After
	for rows.Next() {
		var h uint64
		r, err := scanRecord(rows.Scan, &h)
		if err != nil {
			return nil, p.After, err
		}
		pos = Position{At: r.At, HostID: r.HostID, Hash: h}
		out = append(out, r)
	}
	return out, pos, rows.Err()
}

func scanRecord(scan func(...any) error, extra ...any) (LogRecord, error) {
	var (
		r    LogRecord
		ts   int64
		vals = make([]string, len(recordAttributes))
	)
	var proof uint8
	dest := []any{&ts, &r.HostID, &r.HostName, &r.Body, &proof}
	for i := range vals {
		dest = append(dest, &vals[i])
	}
	if err := scan(append(dest, extra...)...); err != nil {
		return r, err
	}
	r.At, r.Verified = time.Unix(0, ts).UTC(), proven(proof)
	r.Attributes = make(map[string]string, len(vals))
	for i, a := range recordAttributes {
		if vals[i] != "" {
			r.Attributes[a] = vals[i]
		}
	}
	return r, nil
}

// proven reads logs.host_verified, which the processor wrote from what ingest checked of the request the line came in: nil for a row
// of an older version, which did not record it.
func proven(v uint8) *bool {
	switch v {
	case 1:
		return ptr(true)
	case 2:
		return ptr(false)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }

// Preceding implements LogReader.
func (l ClickHouseLogs) Preceding(ctx context.Context, tenantID, hostID string, keywords, values []string, from, to time.Time, limit int) ([]LogRecord, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	q := selectRecords(sc, systemLogSources)
	whereTime(q, from, to.Add(time.Nanosecond))
	whereKeywords(q, keywords)
	q.Where("host_id = {host:String}").Param("host", hostID)
	for i, v := range values {
		name := "val" + strconv.Itoa(i)
		q.Where("positionCaseInsensitiveUTF8(body, {"+name+":String}) > 0").Param(name, v)
	}
	q.OrderBy("ts DESC").Limit(limit)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LogRecord
	for rows.Next() {
		r, err := scanRecord(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Counts implements LogReader. It reads only columns of the sorting key.
func (l ClickHouseLogs) Counts(ctx context.Context, tenantID string, from, to time.Time, step time.Duration) (map[time.Time]int64, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	q := sc.From(query.Logs).Columns("intDiv(toUnixTimestamp64Nano(timestamp), {step:Int64}) AS bucket", "toInt64(count()) AS n").
		Param("step", int64(step)).GroupBy("bucket").Where("host_id != ''")
	whereTime(q, from, to)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[time.Time]int64{}
	for rows.Next() {
		var bucket, n int64
		if err := rows.Scan(&bucket, &n); err != nil {
			return nil, err
		}
		out[time.Unix(0, bucket*int64(step)).UTC()] = n
	}
	return out, rows.Err()
}

// FirstSeen implements LogReader.
func (l ClickHouseLogs) FirstSeen(ctx context.Context, tenantID string, hostIDs []string, since time.Time) (map[string]time.Time, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	q := sc.From(query.Logs).Columns("host_id AS hid", "toUnixTimestamp64Nano(min(timestamp)) AS first").GroupBy("hid").
		Where("host_id IN {host_ids:Array(String)}").Param("host_ids", hostIDs).
		Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", since.UnixNano()).
		Where("attributes[{attr0:String}] IN {sources:Array(String)}").Param("attr0", attrLogSource).Param("sources", systemLogSources)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var (
			id string
			ts int64
		)
		if err := rows.Scan(&id, &ts); err != nil {
			return nil, err
		}
		out[id] = time.Unix(0, ts).UTC()
	}
	return out, rows.Err()
}
