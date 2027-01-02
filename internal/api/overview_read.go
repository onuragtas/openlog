package api

import (
	"bytes"
	"cmp"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/jobs"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/slo"
	"github.com/onuragtas/openlog/internal/synthetics"
)

// What the parts of the overview read (overview.go).

const (
	// overviewNamed is how many lines of a fleet chart have a name; the other hosts are a band.
	overviewNamed = 3
	// maxOverviewHosts bounds the hosts of the fleet charts.
	maxOverviewHosts = 1000
	// overviewDiskFrom is the used share from which on a disk is looked at more closely.
	overviewDiskFrom = 0.5
	// maxForecastDisks bounds the disks with a forecast, the fullest first.
	maxForecastDisks = 50
	// overviewSLOs bounds the error budgets that are computed.
	overviewSLOs = 10
	// overviewTrendDays is how far back the chart of findings goes, whatever the range: one day says nothing about them.
	overviewTrendDays = 30
	// overviewCheckBars is the length of a history bar.
	overviewCheckBars = 30
)

// ---- hosts ----

type overviewHost struct {
	ID, Name string
	LastSeen time.Time
}

// hosts are all that reported in the last days, and whether there ever was one.
func (o *overviewRun) readHosts(r *http.Request) ([]overviewHost, error) {
	rows, err := o.sc.Query(r.Context(), o.sc.From(query.Hosts).Columns("host_id", "argMax(host_name, last_seen) AS h_name", "max(last_seen) AS h_last").
		GroupBy("host_id").OrderBy("h_last DESC", "host_id").Limit(o.s.cfg.MaxRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []overviewHost{}
	for rows.Next() {
		var h overviewHost
		if err := rows.Scan(&h.ID, &h.Name, &h.LastSeen); err != nil {
			return nil, err
		}
		h.Name = cmp.Or(h.Name, h.ID)
		out = append(out, h)
	}
	return out, rows.Err()
}

// overviewFleet is what the hosts used, by metric and host.
type overviewFleet struct {
	cpu, memory, disk, network map[string][]*float64
}

// readUsage reads the charts from the 1-minute rollup, with the definitions of the hosts list (host_usage.go).
func (o *overviewRun) readUsage(r *http.Request) (overviewFleet, error) {
	out := overviewFleet{cpu: map[string][]*float64{}, memory: map[string][]*float64{}, disk: map[string][]*float64{}}
	const (
		cpu    = "metric_name = {m_cpu:String} AND attributes[{a_cpu_mode:String}] = {v_idle:String}"
		memory = "metric_name = {m_mem:String} AND attributes[{a_mem_state:String}] = {v_used:String}"
		disk   = "metric_name = {m_fs:String}"
	)
	q := o.sc.From(query.Metrics1m).Columns("host_id", "toStartOfInterval(timestamp, toIntervalSecond({step:UInt32})) AS t",
		"sumIf(value_sum, "+cpu+") AS s_idle", "toUInt64(sumIf(value_count, "+cpu+")) AS n_cpu",
		"sumIf(value_sum, "+memory+") AS s_mem", "toUInt64(sumIf(value_count, "+memory+")) AS n_mem",
		"maxIf(value_max, "+disk+") AS u_disk", "toUInt64(sumIf(value_count, "+disk+")) AS n_disk").
		Where("metric_name IN ({m_cpu:String}, {m_mem:String}, {m_fs:String})").
		Param("m_cpu", metricCPUUtil).Param("m_mem", metricMemUtil).Param("m_fs", metricFilesystemUtil).
		Param("a_cpu_mode", "cpu.mode").Param("a_mem_state", "system.memory.state").Param("v_idle", "idle").Param("v_used", "used").
		Param("step", uint32(o.step/time.Second)).GroupBy("host_id", "t").Limit(maxOverviewHosts * len(o.times))
	rows, err := o.sc.Query(r.Context(), minuteRange(q, o.from, o.to))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	set := func(m map[string][]*float64, host string, i int, v *float64) {
		if m[host] == nil {
			m[host] = o.values()
		}
		m[host][i] = v
	}
	for rows.Next() {
		var (
			host             string
			t                time.Time
			idle, mem, fs    float64
			nCPU, nMem, nDsk uint64
		)
		if err := rows.Scan(&host, &t, &idle, &nCPU, &mem, &nMem, &fs, &nDsk); err != nil {
			return out, err
		}
		i := o.index(t)
		if i < 0 {
			continue
		}
		if nCPU > 0 {
			set(out.cpu, host, i, clampShare(1-idle/float64(nCPU)))
		}
		if nMem > 0 {
			set(out.memory, host, i, clampShare(mem/float64(nMem)))
		}
		if nDsk > 0 {
			set(out.disk, host, i, clampShare(fs))
		}
	}
	return out, rows.Err()
}

// readNetwork reads received and sent bytes a second together, as the chart of a host does (metrics.go).
func (o *overviewRun) readNetwork(r *http.Request) (map[string][]*float64, error) {
	inner := minuteRange(o.sc.From(query.Metrics1m).Columns("series_id", "any(host_id) AS host", "toStartOfInterval(timestamp, toIntervalSecond({step:UInt32})) AS t",
		"argMaxMerge(value_last) AS vlast").Where("metric_name = {m_net:String}").Param("m_net", "system.network.io").
		Param("step", uint32(o.step/time.Second)).GroupBy("series_id", "t"), o.from.Add(-o.step), o.to) // one bucket more: a rate needs the one before
	rows, err := o.sc.Query(r.Context(), o.sc.FromSub(seriesIncrease(o.sc, inner, "host")).Columns("host", "t", counterRate+" AS v").
		Where(counterRateWhere).GroupBy("host", "t").Limit(maxOverviewHosts*(len(o.times)+1)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]*float64{}
	for rows.Next() {
		var host string
		var t time.Time
		var v float64
		if err := rows.Scan(&host, &t, &v); err != nil {
			return nil, err
		}
		if i := o.index(t); i >= 0 {
			if out[host] == nil {
				out[host] = o.values()
			}
			out[host][i] = num(v)
		}
	}
	return out, rows.Err()
}

// overviewDisk is one filesystem.
type overviewDisk struct {
	HostID, Mount string
	Used          float64
	FullAt        *time.Time
	// Also are the other places the same filesystem is mounted at.
	Also []string
}

// readDisks returns the filesystems of the hosts that reported lately, the fullest first, and when those that grow will be full.
func (o *overviewRun) readDisks(r *http.Request) ([]overviewDisk, error) {
	mount := "attributes[{a_mount:String}]"
	base := func(columns ...string) *query.Select {
		return o.sc.From(query.Metrics1m).Columns(columns...).Where("metric_name = {m_fs:String}").Param("m_fs", metricFilesystemUtil).
			Param("a_mount", "system.filesystem.mountpoint")
	}
	rows, err := o.sc.Query(r.Context(), minuteRange(base("host_id", mount+" AS mp", "max(value_max) AS used", "any(attributes[{a_device:String}]) AS device").Param("a_device", "system.device"), o.now.Add(-2*hostUsageWindow), o.now).
		GroupBy("host_id", "mp").Having("used >= {from_share:Float64}").Param("from_share", overviewDiskFrom).
		OrderBy("used DESC", "host_id", "length(mp)", "mp").Limit(o.s.cfg.MaxRows))
	if err != nil {
		return nil, err
	}
	out := []overviewDisk{}
	index, devices := map[[2]string]int{}, map[[2]string]int{}
	var hosts []string
	for rows.Next() {
		var d overviewDisk
		var device string
		if err := rows.Scan(&d.HostID, &d.Mount, &d.Used, &device); err != nil {
			rows.Close()
			return nil, err
		}
		if !finite(d.Used) {
			continue
		}
		// A bind mount is the same disk at another place: one line for both, with the shortest path, which is the first. Only a path names a
		// device of its own; "overlay" and "tmpfs" are many.
		if strings.HasPrefix(device, "/") {
			key := [2]string{d.HostID, device}
			if i, ok := devices[key]; ok && sameShare(out[i].Used, d.Used) {
				out[i].Also = append(out[i].Also, d.Mount)
				continue
			} else if !ok {
				devices[key] = len(out)
			}
		}
		if len(out) < maxForecastDisks && !slices.Contains(hosts, d.HostID) {
			hosts = append(hosts, d.HostID)
		}
		index[[2]string{d.HostID, d.Mount}] = len(out)
		out = append(out, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}
	// A few minutes of every hour are enough to see where a disk is going.
	rows, err = o.sc.Query(r.Context(), minuteRange(base("host_id", mount+" AS mp", "toStartOfHour(timestamp) AS t", "sum(value_sum) / sum(value_count) AS used"),
		o.now.Add(-diskHistory), o.now).Where("host_id IN ({ids:Array(String)})").Param("ids", hosts).
		Where("toMinute(timestamp) < 5").GroupBy("host_id", "mp", "t").OrderBy("t").Limit(1_000_000))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := map[int][]diskPoint{}
	for rows.Next() {
		var host, mp string
		var p diskPoint
		if err := rows.Scan(&host, &mp, &p.At, &p.Used); err != nil {
			return nil, err
		}
		if i, ok := index[[2]string{host, mp}]; ok && i < maxForecastDisks && finite(p.Used) {
			history[i] = append(history[i], p)
		}
	}
	for i, points := range history {
		out[i].FullAt = diskFullAt(points, out[i].Used, o.now)
	}
	return out, rows.Err()
}

// sameShare allows for two mounts of a filesystem being read a moment apart.
func sameShare(a, b float64) bool { return math.Abs(a-b) < 0.005 }

type overviewContainers struct{ Running, Total int }

func (o *overviewRun) readContainers(r *http.Request) (overviewContainers, error) {
	cs, err := o.s.loadContainers(r, o.sc, containerFilter{}, o.now.Add(-containerReportingWindow), o.now)
	n := overviewContainers{Total: len(cs)}
	for _, c := range cs {
		if c.State == "running" || c.State == "" {
			n.Running++
		}
	}
	return n, err
}

// ---- applications ----

// overviewTraffic is the traffic of all services together.
type overviewTraffic struct {
	requests, errorRate, p95 []*float64
	total                    redJSON
}

// readTraffic reads the range, moved back by back.
func (o *overviewRun) readTraffic(r *http.Request, back time.Duration) (overviewTraffic, error) {
	_, total, points, err := o.s.txTotalsAndSeries(r, o.sc, svcFilter{}, txFilter{}, o.from.Add(-back), o.to.Add(-back), o.step, 0)
	out := overviewTraffic{requests: o.values(), errorRate: o.values(), p95: o.values(), total: total}
	for _, p := range points {
		i := o.index(time.UnixMilli(p.T).Add(back))
		if i < 0 {
			continue
		}
		minutes := o.step.Minutes()
		if i == len(o.times)-1 { // the bucket that is not over yet
			if minutes = o.to.Sub(time.UnixMilli(o.times[i])).Minutes(); minutes < 1 {
				continue
			}
		}
		rate, v := p.Requests/minutes, p.ErrorRate
		out.requests[i] = &rate
		if p.Requests > 0 {
			out.errorRate[i], out.p95[i] = &v, p.P95Ms
		}
	}
	return out, err
}

func (o *overviewRun) readServices(r *http.Request) ([]*apmServiceJSON, error) {
	services, _, err := o.s.loadServices(r, o.sc, o.from, o.to, o.step, nil, nil, "", false)
	return services, err
}

type overviewVisits struct {
	values []*float64
	total  float64
	apps   int
}

// readVisits counts the sessions of the browser applications by when they began, as the RUM pages count them. One that was already open at the
// start of the range is in the first bucket.
func (o *overviewRun) readVisits(r *http.Request, back time.Duration) (overviewVisits, error) {
	from, to := o.from.Add(-back), o.to.Add(-back)
	out := overviewVisits{values: o.values()}
	rows, err := o.sc.Query(r.Context(), o.sc.From(query.RumSessions).Columns(
		"intDiv(greatest(toUnixTimestamp64Nano(first_seen), {t_from:Int64}) - {t_from:Int64}, {step_ns:Int64}) AS b", "toUInt64(count()) AS n", "toUInt64(uniqExact(app)) AS apps").
		Where("last_seen >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", from.UnixNano()).
		Where("first_seen < fromUnixTimestamp64Nano({t_to:Int64})").Param("t_to", to.UnixNano()).
		Param("step_ns", int64(o.step)).GroupBy("b").Limit(len(o.times)+1))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var b int64
		var n, apps uint64
		if err := rows.Scan(&b, &n, &apps); err != nil {
			return out, err
		}
		if b >= 0 && int(b) < len(o.times) {
			v := float64(n)
			out.values[b] = &v
			out.total += v
			out.apps = max(out.apps, int(apps))
		}
	}
	if out.apps > 0 { // no visits in a bucket is a number, as long as somebody counts
		for i := range out.values[:len(o.times)-1] {
			if out.values[i] == nil {
				out.values[i] = new(float64)
			}
		}
	}
	return out, rows.Err()
}

type overviewErrorJSON struct {
	GroupID     string `json:"group_id"`
	ServiceName string `json:"service_name"`
	Namespace   string `json:"service_namespace"`
	Environment string `json:"environment"`
	ErrorType   string `json:"error_type"`
	Message     string `json:"message"`
	FirstSeen   string `json:"first_seen"`
	Count       int64  `json:"count"`
}

type overviewNewErrors struct {
	total int
	list  []overviewErrorJSON
}

// readNewErrors finds the error groups first seen in the range that nobody put aside, the most frequent first.
func (o *overviewRun) readNewErrors(r *http.Request) (overviewNewErrors, error) {
	var out overviewNewErrors
	rows, err := o.sc.Query(r.Context(), o.sc.From(query.ApmErrorGroups).Columns("service_name", "service_namespace", "deployment_environment", "error_group_id",
		"min(first_seen) AS m_first", "sum(count) AS m_count", "anyLast(error_type) AS m_type", "anyLast(error_message) AS m_msg").
		GroupBy("service_name", "service_namespace", "deployment_environment", "error_group_id").
		Having("m_first >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", o.from.UnixNano()).
		OrderBy("m_count DESC", "error_group_id").Limit(200))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var ids []uint64
	var found []overviewErrorJSON
	for rows.Next() {
		var e overviewErrorJSON
		var id uint64
		var first time.Time
		var count float64
		if err := rows.Scan(&e.ServiceName, &e.Namespace, &e.Environment, &id, &first, &count, &e.ErrorType, &e.Message); err != nil {
			return out, err
		}
		e.GroupID, e.FirstSeen, e.Count, e.Message = apm.GroupIDString(id), formatTime(first), int64(count), truncate(e.Message, 300)
		ids, found = append(ids, id), append(found, e)
	}
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return out, err
	}
	aside := map[string]bool{}
	if store := o.s.errorStore(); store != nil && o.p.OrgID != "" {
		states, err := store.States(r.Context(), o.p.OrgID, apm.ErrorStateFilter{GroupIDs: ids})
		if err != nil {
			return out, err
		}
		for _, st := range states {
			aside[apm.GroupIDString(st.GroupID)] = st.EffectiveStatus() != apm.StatusUnresolved
		}
	}
	for _, e := range found {
		if aside[e.GroupID] {
			continue
		}
		if out.total++; len(out.list) < 3 {
			out.list = append(out.list, e)
		}
	}
	return out, nil
}

// ---- changes ----

// overviewDeployments are the deployments since long enough ago to explain what is open now, and where the services run.
type overviewDeployments struct {
	list  []hostdeploy.Deployment
	hosts map[string]map[string]bool // service → host ids
}

func (o *overviewRun) readDeployments(r *http.Request) (overviewDeployments, error) {
	from := o.from
	if day := o.now.Add(-24 * time.Hour); day.Before(from) {
		from = day
	}
	var out overviewDeployments
	var err error
	if out.list, err = hostdeploy.All(r.Context(), o.sc, from.Add(-deploymentExplains), o.now); err != nil || len(out.list) == 0 {
		return out, err
	}
	var names []string
	for _, d := range out.list {
		names = append(names, d.Service)
	}
	slices.Sort(names)
	rows, err := o.sc.Query(r.Context(), o.sc.From(query.ApmServiceHosts).Columns("service_name", "host_id").
		Where("service_name IN ({services:Array(String)})").Param("services", slices.Compact(names)).
		Where("last_seen >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", from.UnixNano()).GroupBy("service_name", "host_id").Limit(10000))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	out.hosts = map[string]map[string]bool{}
	for rows.Next() {
		var service, host string
		if err := rows.Scan(&service, &host); err != nil {
			return out, err
		}
		if out.hosts[service] == nil {
			out.hosts[service] = map[string]bool{}
		}
		out.hosts[service][host] = true
	}
	return out, rows.Err()
}

// overviewInventory are the categories of the inventory a change of which is worth a line. Left out is what follows from another change or
// comes and goes by itself.
var overviewInventory = []string{"package", "container", "os", "hardware", "systemd_unit", "windows_service", "launchd_service", "user", "mount", "listening_port"}

type overviewInventoryChange struct {
	Host, Category, Kind string
	Count                int
	At                   time.Time
	Names                []string
}

func (o *overviewRun) readInventory(r *http.Request) ([]overviewInventoryChange, error) {
	rows, err := o.sc.Query(r.Context(), o.sc.From(query.InventoryChanges).Final().Columns("host_id", "category AS cat", "kind AS knd", "toUInt64(count()) AS n", "max(time) AS at",
		"groupUniqArray(4)(item_key) AS names").
		Where("time >= fromUnixTimestamp64Nano({t_from:Int64}) AND time <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", o.from.UnixNano()).Param("t_to", o.to.UnixNano()).
		Where("has({cats:Array(String)}, category)").Param("cats", overviewInventory).Where("explained_by = ''").
		GroupBy("host_id", "cat", "knd").OrderBy("at DESC", "host_id", "cat", "knd").Limit(2000))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []overviewInventoryChange
	for rows.Next() {
		var c overviewInventoryChange
		var n uint64
		if err := rows.Scan(&c.Host, &c.Category, &c.Kind, &n, &c.At, &c.Names); err != nil {
			return nil, err
		}
		c.Count = int(n)
		slices.Sort(c.Names)
		if c.Category == "package" { // "dpkg:nginx": the manager only makes the key unique
			for i, name := range c.Names {
				if _, after, ok := strings.Cut(name, ":"); ok {
					c.Names[i] = after
				}
			}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// readReleases are the updates of openlog and of its agents that finished in the range.
func (o *overviewRun) readReleases(r *http.Request) ([]overviewChangeJSON, error) {
	var out []overviewChangeJSON
	in := func(t time.Time) bool { return !t.Before(o.from) && !t.After(o.now) }
	if o.s.versions != nil {
		var doc struct {
			History []struct {
				From   string    `json:"from"`
				To     string    `json:"to"`
				Result string    `json:"result"`
				At     time.Time `json:"at"`
			} `json:"history"`
		}
		if raw := o.s.versions.Info(r.Context()).Updater; len(raw) > 0 && json.Unmarshal(raw, &doc) == nil {
			for _, h := range doc.History {
				if h.Result == "succeeded" && in(h.At) {
					out = append(out, overviewChangeJSON{Kind: "openlog_update", at: h.At, Version: h.To, PreviousVersion: h.From})
				}
			}
		}
	}
	if o.s.fleet == nil || !allowed(o.p, "fleet.read") {
		return out, nil
	}
	rollouts, err := o.s.fleet.Rollouts(r.Context(), o.p.OrgID, 20)
	if err != nil {
		return out, err
	}
	for _, x := range rollouts {
		if x.State == "completed" && x.EndedAt != nil && in(*x.EndedAt) {
			out = append(out, overviewChangeJSON{Kind: "agent_update", at: *x.EndedAt, Version: x.ToVersion, PreviousVersion: x.FromVersion, Count: x.Counters.Succeeded})
		}
	}
	hosts, err := o.s.fleet.NewHosts(r.Context(), o.p.OrgID, o.from)
	if err != nil {
		return out, err
	}
	for _, h := range hosts {
		out = append(out, overviewChangeJSON{Kind: "host_new", at: h.FirstSeenAt, HostID: h.HostID, Name: cmp.Or(h.HostName, h.HostID), Count: 1})
	}
	return out, nil
}

// ---- incidents and sudden changes ----

type overviewIncidents struct{ open, ended []alert.Incident }

func (o *overviewRun) readIncidents(r *http.Request) (overviewIncidents, error) {
	var out overviewIncidents
	var err error
	if out.open, _, _, err = o.s.alerts.ListIncidents(r.Context(), o.p.OrgID, alert.IncidentFilter{States: []string{"open", "acknowledged"}, Limit: 200}); err != nil {
		return out, err
	}
	// The list is by the time of opening; what ended lately opened lately, or is one of the last hundred.
	ended, _, _, err := o.s.alerts.ListIncidents(r.Context(), o.p.OrgID, alert.IncidentFilter{States: []string{"resolved"}, Limit: 100})
	for _, i := range ended {
		if i.ResolvedAt != nil && !i.ResolvedAt.Before(o.from) {
			out.ended = append(out.ended, i)
		}
	}
	return out, err
}

// overviewAnomaly is what the page needs to know of an entry of GET /anomalies; the entry itself is passed on as it is.
type overviewAnomaly struct {
	ID      string `json:"id"`
	Subject struct {
		Type        string `json:"type"`
		ID          string `json:"id"`
		Name        string `json:"name"`
		Environment string `json:"environment"`
	} `json:"subject"`
	Signal     string              `json:"signal"`
	State      string              `json:"state"`
	Severity   string              `json:"severity"`
	StartedAt  string              `json:"started_at"`
	EndedAt    *string             `json:"ended_at"`
	IncidentID *string             `json:"incident_id"`
	Expected   bool                `json:"expected"`
	Deployment *overviewDeployJSON `json:"deployment"`
	Related    []string            `json:"related"`
	raw        json.RawMessage
	series     []overviewAnomalyPointJSON
}

type overviewAnomalies struct {
	// available is false on a server without GET /anomalies.
	available bool
	active    []overviewAnomaly
	ended     []overviewAnomaly
	total     int
	coverage  json.RawMessage
}

// overviewAnomalyCharts is how many sudden changes are drawn.
const overviewAnomalyCharts = 3

// readAnomalies asks this server's own GET /anomalies, as the caller, so that both pages say the same.
func (o *overviewRun) readAnomalies(r *http.Request) (overviewAnomalies, error) {
	var out overviewAnomalies
	list := func(state string, limit int) ([]overviewAnomaly, int, error) {
		var doc struct {
			Anomalies []json.RawMessage `json:"anomalies"`
			Total     int               `json:"total"`
			Coverage  json.RawMessage   `json:"coverage"`
		}
		found, err := o.ask(r, "/api/v1/anomalies?"+url.Values{"state": {state}, "limit": {strconv.Itoa(limit)}}.Encode(), &doc)
		if err != nil || !found {
			return nil, 0, err
		}
		out.available = true
		if len(doc.Coverage) > 0 {
			out.coverage = doc.Coverage
		}
		var xs []overviewAnomaly
		for _, raw := range doc.Anomalies {
			x := overviewAnomaly{raw: raw}
			if err := json.Unmarshal(raw, &x); err != nil {
				return nil, 0, err
			}
			xs = append(xs, x)
		}
		return xs, doc.Total, nil
	}
	var err error
	if out.active, out.total, err = list("active", 100); err != nil || !out.available {
		return out, err
	}
	out.active = slices.DeleteFunc(out.active, func(a overviewAnomaly) bool { return a.Expected })
	if len(out.active) < overviewAnomalyCharts {
		if out.ended, _, err = list("ended", 20); err != nil {
			return out, err
		}
		out.ended = slices.DeleteFunc(out.ended, func(a overviewAnomaly) bool {
			at, err := time.Parse(time.RFC3339Nano, deref(a.EndedAt))
			return err != nil || at.Before(o.from)
		})
	}
	drawn := 0
	for _, xs := range [][]overviewAnomaly{out.active, out.ended} {
		for i := range xs {
			if drawn++; drawn > overviewAnomalyCharts {
				return out, nil
			}
			var doc struct {
				Series []anomalyPointJSON `json:"series"`
			}
			if _, err := o.ask(r, "/api/v1/anomalies/"+url.PathEscape(xs[i].ID), &doc); err != nil {
				return out, err
			}
			for _, p := range doc.Series {
				at, err := time.Parse(time.RFC3339Nano, p.T)
				if err != nil {
					return out, err
				}
				xs[i].series = append(xs[i].series, overviewAnomalyPointJSON{T: at.UnixMilli(), Value: p.Value, NormalLow: p.NormalLow, NormalHigh: p.NormalHigh})
			}
		}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// answerBuffer keeps the answer of a handler.
type answerBuffer struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (b *answerBuffer) Header() http.Header { return b.header }
func (b *answerBuffer) WriteHeader(code int) {
	if b.code == 0 {
		b.code = code
	}
}
func (b *answerBuffer) Write(p []byte) (int, error) {
	b.WriteHeader(http.StatusOK)
	return b.body.Write(p)
}

// ask sends a GET to this server itself with the credentials of the caller. found is false when there is no such endpoint.
func (o *overviewRun) ask(r *http.Request, path string, out any) (found bool, err error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, path, nil)
	if err != nil {
		return false, err
	}
	req.Header, req.RemoteAddr, req.Host = r.Header.Clone(), r.RemoteAddr, r.Host
	w := &answerBuffer{header: http.Header{}}
	o.s.srv.Handler.ServeHTTP(w, req)
	switch w.code {
	case http.StatusOK:
		return true, json.Unmarshal(w.body.Bytes(), out)
	case http.StatusNotFound:
		return false, nil
	}
	return false, &apiError{w.code, "unavailable", path + " answered " + strconv.Itoa(w.code)}
}

// ---- security ----

type overviewSecurity struct {
	summary               *security.Summary
	attacks               []security.Attack
	attacksN              int
	urgent                []security.Finding // open, critical or due within a day, the first due first
	urgentN               int
	critical              int
	due                   int // open or acknowledged and due within a day, overdue ones included
	sensors, silent       int
	silentNames           []string
	silentSince           time.Time
	linuxHosts, unwatched int
	days                  []security.DayCount
}

func (o *overviewRun) readSecurity(r *http.Request) (overviewSecurity, error) {
	ctx, st, org := r.Context(), o.s.security, o.p.OrgID
	var out overviewSecurity
	var err error
	if out.summary, err = st.Summary(ctx, org); err != nil {
		return out, err
	}
	if out.attacks, out.attacksN, err = st.Attacks(ctx, org, security.AttackFilter{Statuses: []string{security.StatusOpen}, WorstFirst: true, Limit: 20}); err != nil {
		return out, err
	}
	open := []string{security.StatusOpen}
	critical, n, err := st.List(ctx, org, security.Filter{Statuses: open, Severities: []string{security.SeverityCritical}, Sort: "due", Asc: true, Limit: 20})
	if err != nil {
		return out, err
	}
	out.critical = n
	rest := slices.DeleteFunc(slices.Clone(security.Severities), func(v string) bool { return v == security.SeverityCritical })
	due, n, err := st.List(ctx, org, security.Filter{Statuses: open, Severities: rest, DueBefore: o.now.Add(24 * time.Hour), Sort: "due", Asc: true, Limit: 20})
	if err != nil {
		return out, err
	}
	out.urgent, out.urgentN = append(critical, due...), out.critical+n
	if _, out.due, err = st.List(ctx, org, security.Filter{DueBefore: o.now.Add(24 * time.Hour), Limit: 1}); err != nil {
		return out, err
	}
	sensors, total, err := st.Sensors(ctx, org, "", maxOverviewHosts, 0)
	if err != nil {
		return out, err
	}
	out.sensors = total
	for _, x := range sensors {
		// A host that is off for a week is not a gap of today; the sensors page still lists it.
		if x.State != security.SensorSilent || o.now.Sub(x.LastContactAt) > 7*24*time.Hour {
			continue
		}
		out.silent++
		out.silentNames = append(out.silentNames, cmp.Or(x.HostName, x.HostID))
		if out.silentSince.IsZero() || x.LastContactAt.Before(out.silentSince) {
			out.silentSince = x.LastContactAt
		}
	}
	linux, err := o.s.machineReader().LinuxHosts(ctx, o.p.TenantID, o.now.Add(-hostAddressWindow))
	if err != nil {
		return out, err
	}
	without, err := st.WithoutSensor(ctx, org, linux)
	if err != nil {
		return out, err
	}
	out.linuxHosts, out.unwatched = len(linux), len(without)
	out.days, err = st.FindingDays(ctx, org, overviewTrendDays)
	return out, err
}

// ---- checks ----

type overviewSynthetics struct {
	list []synthetics.Check
	sums map[string]synthetics.Summary
	step time.Duration
}

func (o *overviewRun) readSynthetics(r *http.Request) (overviewSynthetics, error) {
	var out overviewSynthetics
	var err error
	if out.list, err = o.s.synthetics.List(r.Context(), o.p.OrgID); err != nil || len(out.list) == 0 {
		return out, err
	}
	out.step = syntheticsStep(o.to.Add(-o.span), o.to, overviewCheckBars)
	out.sums, err = synthetics.Summaries(r.Context(), o.sc, "", o.to.Add(-o.span), o.to, out.step)
	return out, err
}

func (o *overviewRun) readJobs(r *http.Request) ([]jobs.Monitor, error) {
	return o.s.jobs.List(r.Context(), o.p.OrgID)
}

type overviewBudget struct {
	slo.SLO
	Used *float64 // share of the error budget, 1 = all of it
	Met  bool
}

type overviewSLOEntry struct {
	at   time.Time
	list []overviewBudget
	n    int
}

// readSLOs computes the budgets of the first objectives. Their windows are long, so the numbers are kept for some minutes.
func (o *overviewRun) readSLOs(r *http.Request) (overviewSLOEntry, error) {
	c := &o.s.overviews
	c.mu.Lock()
	e, ok := c.slos[o.p.OrgID]
	c.mu.Unlock()
	if ok && o.now.Sub(e.at) < overviewSLOFresh {
		return e, nil
	}
	list, err := o.s.slos.List(r.Context(), o.p.OrgID)
	if err != nil {
		return e, err
	}
	e = overviewSLOEntry{at: o.now, n: len(list)}
	for i := range list[:min(len(list), overviewSLOs)] {
		st, err := o.s.sloStatus(r, o.sc, &list[i], list[i].Window())
		if err != nil {
			return e, err
		}
		b := overviewBudget{SLO: list[i], Met: st.Budget.Met}
		if st.Budget.RemainingRatio != nil {
			used := 1 - *st.Budget.RemainingRatio
			b.Used = &used
		}
		e.list = append(e.list, b)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.slos == nil || len(c.slos) >= maxOverviewCached {
		c.slos = map[string]overviewSLOEntry{}
	}
	c.slos[o.p.OrgID] = e
	return e, nil
}

func (o *overviewRun) readBackup(r *http.Request) (*backup.State, error) {
	return o.s.readableBackup(r.Context(), o.p)
}
