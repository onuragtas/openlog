package anomaly

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/api/query"
)

// What is kept of the curves (schema 0180_anomaly_points), and what of it is in memory: for every value the last hours, and of the earlier days
// only the hours around now. That is 5 KB a value instead of the 65 KB of four weeks.

// BlockInserter inserts rows into <table>_local on the shard of keyColumns (clickhouse.ShardedWriter).
type BlockInserter interface {
	Insert(ctx context.Context, table string, keyColumns, columns []string, token string, rows [][]any) error
}

const pointsPerInsert = 20_000

// writePoints stores the samples.
func writePoints(ctx context.Context, ins BlockInserter, tenant string, samples []sample, now time.Time) error {
	for len(samples) > 0 {
		n := min(len(samples), pointsPerInsert)
		rows := make([][]any, 0, n)
		for _, s := range samples[:n] {
			rows = append(rows, []any{tenant, s.key.Area, s.signal, s.key.Name, s.key.Namespace, s.key.Environment, time.Unix(s.bucket*StepSeconds, 0).UTC(), s.V, s.N, now.UTC()})
		}
		if err := ins.Insert(ctx, "anomaly_points", []string{"tenant_id"}, []string{"tenant_id", "area", "signal", "subject", "namespace", "environment", "timestamp", "value", "samples", "written_at"},
			"anomaly:"+uuid.NewString(), rows); err != nil {
			return err
		}
		samples = samples[n:]
	}
	return nil
}

const (
	// A frame is the hour that is looked at now with what is needed around it in every earlier day.
	frameBefore = 2*hour + around
	frameAfter  = 2*hour + around
	frameSize   = frameBefore + frameAfter
	// recentSize is how much of today is kept: the recent hours before a change that is building up, and an hour more.
	recentSize = recentSpan + 2*hour
)

type cell struct{ v, n float32 }

func (c cell) ok() bool { return !math.IsNaN(float64(c.v)) }

var emptyCell = cell{float32(math.NaN()), 0}

// memory is one value of one subject in memory.
type memory struct {
	recent [recentSize]cell // ring by bucket
	// days are the frames of Lags.
	days   [][frameSize]cell
	signal *Signal
	first  int64 // first bucket with anything of the subject
	last   int64 // last bucket with data
	alive  *memory
	frame  int64 // first bucket of the hour the frames are for
	track  Track
}

func newMemory(s *Signal, alive *memory) *memory {
	m := &memory{signal: s, alive: alive, days: make([][frameSize]cell, len(Lags))}
	for i := range m.recent {
		m.recent[i] = emptyCell
	}
	m.clearDays()
	return m
}

func (m *memory) clearDays() {
	for i := range m.days {
		for j := range m.days[i] {
			m.days[i][j] = emptyCell
		}
	}
}

// raw reads a bucket as it was stored. newest is the last bucket of the ring.
func (m *memory) raw(b, newest int64) cell {
	if b > newest {
		return emptyCell
	}
	if newest-b < recentSize {
		return m.recent[b%recentSize]
	}
	for i, l := range Lags {
		if o := b - (m.frame - int64(l)*day - frameBefore); o >= 0 && o < frameSize {
			return m.days[i][o]
		}
	}
	return emptyCell
}

// view is a memory at a moment; it is the Series of the detection.
type view struct {
	m      *memory
	newest int64
}

func (v view) At(b int64) Point {
	c := v.m.raw(b, v.newest)
	if c.ok() {
		return Point{float64(c.v), float64(c.n)}
	}
	if v.m.signal.Kind == kindCount && v.m.alive != nil && b >= v.m.first {
		if a := v.m.alive.raw(b, v.newest); a.ok() {
			return Point{}
		}
	}
	return none
}

// set puts a sample where it belongs.
func (m *memory) set(b, newest int64, p Point) {
	c := cell{float32(p.V), float32(p.N)}
	if b <= newest && newest-b < recentSize {
		m.recent[b%recentSize] = c
	}
	for i, l := range Lags {
		if o := b - (m.frame - int64(l)*day - frameBefore); o >= 0 && o < frameSize {
			m.days[i][o] = c
		}
	}
	m.last = max(m.last, b)
}

// advance makes room for the buckets up to newest.
func (m *memory) advance(from, newest int64) {
	for b := max(from, newest-recentSize+1); b <= newest; b++ {
		m.recent[b%recentSize] = emptyCell
	}
}

// pointRow is a stored point.
type pointRow struct {
	key    Key
	signal string
	bucket int64
	Point
}

// readPoints reads stored points in the given spans of buckets [from, to).
func readPoints(ctx context.Context, sc *query.Scope, spans [][2]int64, only *pointRow, row func(pointRow)) error {
	q := sc.From(query.AnomalyPoints).Final().Columns("toString(area) AS a", "toString(signal) AS sig", "subject", "toString(namespace) AS ns", "toString(environment) AS env",
		"toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b", "value", "samples")
	conds := make([]string, len(spans))
	for i, s := range spans {
		conds[i] = fmt.Sprintf("(timestamp >= toDateTime({a_f%d:Int64}) AND timestamp < toDateTime({a_t%d:Int64}))", i, i)
		q.Param(fmt.Sprintf("a_f%d", i), s[0]*StepSeconds).Param(fmt.Sprintf("a_t%d", i), s[1]*StepSeconds)
	}
	q.Where(strings.Join(conds, " OR "))
	if only != nil {
		q.Where("(area = {a_area:String} AND signal = {a_sig:String} AND subject = {a_sub:String} AND namespace = {a_ns:String} AND environment = {a_env:String}) OR (area = '' AND signal = {a_alive:String})").
			Param("a_area", only.key.Area).Param("a_sig", only.signal).Param("a_sub", only.key.Name).Param("a_ns", only.key.Namespace).Param("a_env", only.key.Environment).Param("a_alive", aliveSignal)
	}
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	var r pointRow
	for rows.Next() {
		if err := rows.Scan(&r.key.Area, &r.signal, &r.key.Name, &r.key.Namespace, &r.key.Environment, &r.bucket, &r.V, &r.N); err != nil {
			return err
		}
		row(r)
	}
	return rows.Err()
}

// subjectSpan is when a subject was seen.
type subjectSpan struct{ first, last int64 }

// readSubjects returns the first and last bucket of every subject.
func readSubjects(ctx context.Context, sc *query.Scope) (map[Key]subjectSpan, error) {
	out := map[Key]subjectSpan{}
	var (
		k Key
		s subjectSpan
	)
	q := sc.From(query.AnomalyPoints).Columns("toString(area) AS a", "subject", "toString(namespace) AS ns", "toString(environment) AS env",
		"toInt64(intDiv(toUnixTimestamp(min(timestamp)), 300)) AS b0", "toInt64(intDiv(toUnixTimestamp(max(timestamp)), 300)) AS b1").GroupBy("a", "subject", "ns", "env")
	return out, each(ctx, sc, q, func() []any { return []any{&k.Area, &k.Name, &k.Namespace, &k.Environment, &s.first, &s.last} }, func() { out[k] = s })
}

// lagSpans are the parts of the earlier days that the hour starting at frame needs.
func lagSpans(frame int64) [][2]int64 {
	out := make([][2]int64, len(Lags))
	for i, l := range Lags {
		from := frame - int64(l)*day - frameBefore
		out[i] = [2]int64{from, from + frameSize}
	}
	return out
}

// history is the whole past of one value, for the curve on its page.
type history struct {
	signal *Signal
	first  int64
	points map[int64]Point
	alive  map[int64]bool
}

func (h *history) At(b int64) Point {
	if p, ok := h.points[b]; ok {
		return p
	}
	if h.signal.Kind == kindCount && b >= h.first && h.alive[b] {
		return Point{}
	}
	return none
}
