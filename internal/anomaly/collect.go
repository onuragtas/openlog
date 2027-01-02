package anomaly

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
)

// Key is a subject: a service, a web site, a host or a program.
type Key struct {
	Area        string
	Name        string // the host id for a host
	Namespace   string
	Environment string
}

// SubjectType is the name of the kind of subject in the API.
func SubjectType(area string) string {
	switch area {
	case AreaWeb:
		return "site"
	case AreaHost:
		return "host"
	case AreaLog:
		return "program"
	}
	return "service"
}

// ID is the subject's id in the API.
func (k Key) ID() string {
	if k.Namespace != "" {
		return k.Namespace + "/" + k.Name
	}
	return k.Name
}

// sample is one value of one bucket.
type sample struct {
	key    Key
	signal string
	bucket int64
	Point
}

// aliveKey is the series that says whether anything at all arrived in a bucket. A count that is missing is a zero where something did.
var aliveKey = Key{}

const aliveSignal = "alive"

// collected is what one read returned.
type collected struct {
	samples []sample
	// hosts are where a program wrote its lines.
	hosts   map[Key][]string
	skipped int // programs beyond the limit
}

func (c *collected) add(k Key, signal string, b int64, v, n float64) {
	if v == 0 && signalByName[signal].Kind == kindCount || math.IsNaN(v) || math.IsInf(v, 0) {
		return // a count of zero is what is missing while other data arrives
	}
	c.samples = append(c.samples, sample{k, signal, b, Point{v, n}})
}

const (
	maxPrograms = 300       // those with the most lines of the time that is read
	maxPoints   = 1_000_000 // rows of one read, the newest first; a day of a few hundred hosts and services is half of it
)

// Collector reads the five-minute values of an organization from the rollups.
type Collector struct{ DB *query.DB }

// Collect reads the buckets [from, to) of the areas. sites are the web sites that are known already.
func (c Collector) Collect(ctx context.Context, tenant string, areas map[string]bool, sites []string, from, to int64) (*collected, error) {
	sc, err := c.DB.Scope(tenant)
	if err != nil {
		return nil, err
	}
	out := &collected{hosts: map[Key][]string{}}
	alive := map[int64]bool{}
	for _, read := range []struct {
		area string
		fn   func() error
	}{
		{AreaService, func() error { return services(ctx, sc, out, from, to) }},
		{AreaWeb, func() error { return web(ctx, sc, out, sites, from, to) }},
		{AreaHost, func() error { return hosts(ctx, sc, out, from, to) }},
		{AreaLog, func() error { return logs(ctx, sc, out, from, to) }},
	} {
		if !areas[read.area] {
			continue
		}
		if err := read.fn(); err != nil {
			return nil, fmt.Errorf("%s: %w", read.area, err)
		}
	}
	for _, s := range out.samples {
		alive[s.bucket] = true
	}
	if !areas[AreaHost] { // hosts are the best witnesses, also for who does not want to hear about them
		if err := witnesses(ctx, sc, alive, from, to); err != nil {
			return nil, err
		}
	}
	for b := range alive {
		out.samples = append(out.samples, sample{aliveKey, aliveSignal, b, Point{1, 1}})
	}
	return out, nil
}

// span limits a read to the buckets.
func span(q *query.Select, column string, from, to int64) *query.Select {
	return q.Where(column+" >= toDateTime({a_from:Int64}) AND "+column+" < toDateTime({a_to:Int64})").
		Param("a_from", from*StepSeconds).Param("a_to", to*StepSeconds)
}

func each(ctx context.Context, sc *query.Scope, q *query.Select, dest func() []any, row func()) error {
	rows, err := sc.Query(ctx, q.Limit(maxPoints))
	if err != nil {
		return err
	}
	defer rows.Close()
	d := dest()
	for rows.Next() {
		if err := rows.Scan(d...); err != nil {
			return err
		}
		row()
	}
	return rows.Err()
}

func services(ctx context.Context, sc *query.Scope, out *collected, from, to int64) error {
	var (
		name, ns, env string
		b             int64
		req, errs     float64
		samples       uint64
		hk            []int16
		hv            []float64
	)
	q := span(sc.From(query.ApmTransactions1m), "timestamp", from, to).
		Columns("toString(service_name) AS svc", "toString(service_namespace) AS ns", "toString(deployment_environment) AS env", "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b",
			"sum(requests) AS m_req", "sum(samples) AS m_samples", "sum(errors) AS m_errs",
			"tupleElement(sumMap(duration_hist), 1) AS hk", "tupleElement(sumMap(duration_hist), 2) AS hv").
		GroupBy("svc", "ns", "env", "b").OrderBy("b DESC")
	return each(ctx, sc, q, func() []any { return []any{&name, &ns, &env, &b, &req, &samples, &errs, &hk, &hv} }, func() {
		k, n := Key{AreaService, name, ns, env}, float64(samples)
		out.add(k, "requests", b, req/5, n)
		if req > 0 && n >= 1 {
			out.add(k, "error_rate", b, 100*math.Min(1, errs/req), n)
			out.add(k, "response_time", b, apm.HistQuantile(apm.NewHist(hk, hv), 0.95), n)
		}
	})
}

func web(ctx context.Context, sc *query.Scope, out *collected, sites []string, from, to int64) error {
	var (
		app, env       string
		b              int64
		views          float64
		samples, loads uint64
		hk             []int16
		hv             []float64
	)
	names := map[string]bool{}
	for _, s := range sites {
		names[s] = true
	}
	q := span(sc.From(query.RumPageViews1m), "timestamp", from, to).
		Columns("toString(app) AS a", "toString(deployment_environment) AS env", "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b",
			"sum(views) AS m_views", "sum(samples) AS m_samples", "sumIf(samples, page_view_kind = 'load') AS m_loads",
			"tupleElement(sumMapIf(tupleElement(duration_hist, 1), tupleElement(duration_hist, 2), page_view_kind = 'load'), 1) AS hk",
			"tupleElement(sumMapIf(tupleElement(duration_hist, 1), tupleElement(duration_hist, 2), page_view_kind = 'load'), 2) AS hv").
		GroupBy("a", "env", "b").OrderBy("b DESC")
	if err := each(ctx, sc, q, func() []any { return []any{&app, &env, &b, &views, &samples, &loads, &hk, &hv} }, func() {
		k := Key{AreaWeb, app, "", env}
		names[app] = true
		out.add(k, "page_views", b, views/5, float64(samples))
		if loads > 0 {
			out.add(k, "page_load", b, apm.HistQuantile(apm.NewHist(hk, hv), 0.75), float64(loads))
		}
	}); err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}
	list := make([]string, 0, len(names))
	for n := range names {
		list = append(list, n)
	}
	// Who cannot be recognised counts by session.
	var visitors uint64
	q = span(sc.From(query.AnalyticsEvents), "timestamp", from, to).
		Columns("toString(app) AS a", "toString(deployment_environment) AS env", "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b",
			"uniq(if(actor_hash != 0, toString(actor_hash), session_id)) AS m_people").
		Where("kind = 'page_view'").GroupBy("a", "env", "b").OrderBy("b DESC")
	if err := each(ctx, sc, q, func() []any { return []any{&app, &env, &b, &visitors} }, func() {
		out.add(Key{AreaWeb, app, "", env}, "visitors", b, float64(visitors), float64(visitors))
	}); err != nil {
		return err
	}
	var count float64
	q = span(sc.From(query.ApmErrors1m), "timestamp", from, to).
		Columns("toString(service_name) AS a", "toString(deployment_environment) AS env", "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b", "sum(count) AS m_count", "sum(samples) AS m_samples").
		Where("service_name IN {a_sites:Array(String)}").Param("a_sites", list).GroupBy("a", "env", "b").OrderBy("b DESC")
	return each(ctx, sc, q, func() []any { return []any{&app, &env, &b, &count, &samples} }, func() {
		out.add(Key{AreaWeb, app, "", env}, "browser_errors", b, count/5, float64(samples))
	})
}

// hosts reads the same values as the alert templates for hosts: CPU that is not idle, used memory, the fullest file system. Traffic is that of
// the busiest interface, because containers show the same bytes on several.
func hosts(ctx context.Context, sc *query.Scope, out *collected, from, to int64) error {
	series := span(sc.From(query.Metrics1m), "timestamp", from, to).
		Columns("toString(host_id) AS hid", "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b", "series_id",
			"multiIf(metric_name = {m_cpu:String}, 'cpu', metric_name = {m_mem:String}, 'memory', metric_name = {m_disk:String}, 'disk', "+
				"any(attributes['network.io.direction']) = 'receive', 'network_in', 'network_out') AS sig",
			"if(metric_name = {m_net:String}, (max(value_max) - min(value_min)) / 300, 100 * sum(value_sum) / sum(value_count)) AS v").
		Param("m_cpu", "system.cpu.utilization").Param("m_mem", "system.memory.utilization").Param("m_disk", "system.filesystem.utilization").
		Param("m_net", "system.network.io").Param("m_state", "system.memory.state").
		Where("metric_name IN ({m_cpu:String}, {m_mem:String}, {m_disk:String}, {m_net:String}) AND host_id != ''").
		Where("NOT (metric_name = {m_cpu:String} AND attributes['cpu.mode'] = 'idle') AND NOT (metric_name = {m_mem:String} AND attributes[{m_state:String}] != 'used')").
		GroupBy("hid", "metric_name", "series_id", "b")
	q := sc.FromSub(series).Columns("hid", "b", "sig", "if(sig IN ('cpu', 'memory'), sum(v), max(v)) AS value").GroupBy("hid", "b", "sig").OrderBy("b DESC")
	var (
		id, signal string
		b          int64
		v          float64
	)
	return each(ctx, sc, q, func() []any { return []any{&id, &b, &signal, &v} }, func() {
		if signalByName[signal].Unit == "percent" {
			v = math.Min(v, 100)
		}
		out.add(Key{AreaHost, id, "", ""}, signal, b, v, 1)
	})
}

func witnesses(ctx context.Context, sc *query.Scope, alive map[int64]bool, from, to int64) error {
	var b int64
	q := span(sc.From(query.Metrics1m), "timestamp", from, to).Columns("toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b").
		Where("metric_name = {m_mem:String}").Param("m_mem", "system.memory.utilization").GroupBy("b")
	return each(ctx, sc, q, func() []any { return []any{&b} }, func() { alive[b] = true })
}

// programExpr names who wrote a line: the service, the program of the journal, the log file, the container.
const programExpr = "multiIf(service_name != '', toString(service_name), attributes[{a_ident:String}] != '', attributes[{a_ident:String}], " +
	"attributes['process.command'] != '', attributes['process.command'], attributes['log.file.name'] != '', attributes['log.file.name'], " +
	"resource_attributes['container.name']) AS program"

func logs(ctx context.Context, sc *query.Scope, out *collected, from, to int64) error {
	q := sc.From(query.Logs).
		Columns(programExpr, "toInt64(intDiv(toUnixTimestamp(timestamp), 300)) AS b", "count() AS m_lines", "countIf(severity_number >= 17) AS m_errs", "groupUniqArrayIf(4)(toString(host_id), host_id != '') AS hids").
		Where("timestamp >= fromUnixTimestamp64Nano({a_from:Int64}) AND timestamp < fromUnixTimestamp64Nano({a_to:Int64})").
		Param("a_ident", "openlog.syslog.identifier").Param("a_from", from*StepSeconds*int64(time.Second)).Param("a_to", to*StepSeconds*int64(time.Second)).
		GroupBy("program", "b").OrderBy("b DESC", "m_lines DESC").LimitBy(maxPrograms, "b")
	var (
		name        string
		b           int64
		lines, errs uint64
		ids         []string
	)
	return each(ctx, sc, q, func() []any { return []any{&name, &b, &lines, &errs, &ids} }, func() {
		if name == "" || len(name) > 512 {
			return
		}
		k := Key{AreaLog, name, "", ""}
		out.add(k, "log_lines", b, float64(lines)/5, float64(lines))
		out.add(k, "log_errors", b, float64(errs)/5, float64(errs))
		out.hosts[k] = ids
	})
}

// ---- what is asked when something began ----

// hostNames returns the names of the hosts.
func hostNames(ctx context.Context, sc *query.Scope) (map[string]string, error) {
	out := map[string]string{}
	var id, name string
	err := each(ctx, sc, sc.From(query.Hosts).Columns("host_id AS hid", "argMax(host_name, last_seen) AS hname").GroupBy("hid"),
		func() []any { return []any{&id, &name} }, func() { out[id] = name })
	return out, err
}

// relations are the hosts of the services, and who calls whom.
type relations struct {
	hosts map[Key][]string
	calls map[[2]string]bool // names: caller, called
}

func loadRelations(ctx context.Context, sc *query.Scope, now time.Time) (*relations, error) {
	out := &relations{hosts: map[Key][]string{}, calls: map[[2]string]bool{}}
	var id, name, ns, env string
	err := each(ctx, sc, sc.From(query.ApmServiceHosts).
		Columns("toString(host_id) AS hid", "toString(service_name) AS svc", "toString(service_namespace) AS ns", "toString(deployment_environment) AS env", "max(last_seen) AS m_last").
		GroupBy("hid", "svc", "ns", "env").Having("m_last >= fromUnixTimestamp64Nano({a_since:Int64})").Param("a_since", now.Add(-24*time.Hour).UnixNano()),
		func() []any { return []any{&id, &name, &ns, &env, new(time.Time)} },
		func() { k := Key{AreaService, name, ns, env}; out.hosts[k] = append(out.hosts[k], id) })
	if err != nil {
		return nil, err
	}
	var from, to string
	err = each(ctx, sc, span(sc.From(query.ApmServiceLinks1m).Final(), "timestamp", now.Add(-2*time.Hour).Unix()/StepSeconds, now.Unix()/StepSeconds+1).
		Columns("toString(service_name) AS caller", "toString(target_service) AS called").GroupBy("caller", "called"),
		func() []any { return []any{&from, &to} }, func() { out.calls[[2]string{from, to}] = true })
	return out, err
}
