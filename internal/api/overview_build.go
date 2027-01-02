package api

import (
	"cmp"
	"encoding/json"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/jobs"
	"github.com/onuragtas/openlog/internal/security"
)

// The sections of the overview, made of what overview_read.go read.

// ---- shapes ----

type overviewChangesJSON struct {
	State string               `json:"state"`
	Total int                  `json:"total"`
	Items []overviewChangeJSON `json:"items"`
}

type overviewChangeJSON struct {
	// Kind is deployment, openlog_update, agent_update, inventory, host_new, host_gone or incident_ended.
	Kind string `json:"kind"`
	At   string `json:"at"`
	// Name is the service, the host or what the incident was about; with HostCount > 1 Names are hosts.
	Name            string   `json:"name"`
	HostID          string   `json:"host_id"`
	HostCount       int      `json:"host_count"`
	Environment     string   `json:"environment"`
	Namespace       string   `json:"service_namespace"`
	Version         string   `json:"version"`
	PreviousVersion string   `json:"previous_version"`
	Rollback        bool     `json:"rollback"`
	Category        string   `json:"category"`
	ChangeKind      string   `json:"change_kind"`
	Count           int      `json:"count"`
	Names           []string `json:"names"`
	// DurationSeconds is how long the incident lasted.
	DurationSeconds int                `json:"duration_seconds"`
	Incident        *alertIncidentJSON `json:"incident"`

	at time.Time
}

type overviewAnomaliesJSON struct {
	State string `json:"state"`
	// Total is the number of active ones, Items those that are drawn: the active first, then the ones that ended in the range.
	Total    int                       `json:"total"`
	Items    []overviewAnomalyItemJSON `json:"items"`
	Coverage json.RawMessage           `json:"coverage"`
}

type overviewAnomalyItemJSON struct {
	Anomaly json.RawMessage `json:"anomaly"`
	// Series is that of GET /anomalies/{id}, with the times as numbers like in the other charts of the page.
	Series []overviewAnomalyPointJSON `json:"series"`
}

type overviewAnomalyPointJSON struct {
	T          int64    `json:"t"`
	Value      *float64 `json:"value"`
	NormalLow  *float64 `json:"normal_low"`
	NormalHigh *float64 `json:"normal_high"`
}

type overviewLineJSON struct {
	HostID   string     `json:"host_id"`
	HostName string     `json:"host_name"`
	Values   []*float64 `json:"values"`
}

// overviewFleetChartJSON is a chart of all hosts: the busiest as lines, the rest as the band between their lowest and highest.
type overviewFleetChartJSON struct {
	Hosts     []overviewLineJSON `json:"hosts"`
	RestCount int                `json:"rest_count"`
	RestLow   []*float64         `json:"rest_low"`
	RestHigh  []*float64         `json:"rest_high"`
}

type overviewDiskJSON struct {
	HostID     string  `json:"host_id"`
	HostName   string  `json:"host_name"`
	Mountpoint string  `json:"mountpoint"`
	Used       float64 `json:"used"`
	FullAt     *string `json:"full_at"`
}

type overviewMachinesJSON struct {
	State   string `json:"state"`
	Running int    `json:"running"`
	Silent  int    `json:"silent"`
	// Containers is null when they could not be read or there are none.
	Containers *int                    `json:"containers"`
	CPU        *overviewFleetChartJSON `json:"cpu"`
	Memory     *overviewFleetChartJSON `json:"memory"`
	Disk       *overviewFleetChartJSON `json:"disk"`
	Network    *overviewFleetChartJSON `json:"network"`
	Disks      []overviewDiskJSON      `json:"disks"`
}

// overviewComparedJSON is a number of the range next to the one before it.
type overviewComparedJSON struct {
	Value          *float64   `json:"value"`
	Previous       *float64   `json:"previous"`
	Values         []*float64 `json:"values"`
	PreviousValues []*float64 `json:"previous_values"`
}

type overviewServiceJSON struct {
	ServiceName string   `json:"service_name"`
	Namespace   string   `json:"service_namespace"`
	Environment string   `json:"environment"`
	Requests    float64  `json:"requests"`
	P95Ms       *float64 `json:"p95_ms"`
	ErrorRate   float64  `json:"error_rate"`
}

type overviewApplicationsJSON struct {
	State    string `json:"state"`
	Services int    `json:"services"`
	// Requests are per minute.
	Requests  *overviewComparedJSON `json:"requests"`
	ErrorRate *overviewComparedJSON `json:"error_rate"`
	P95Ms     *overviewComparedJSON `json:"p95_ms"`
	// Visits are sessions of browser applications that began in a bucket; null without any.
	Visits  *overviewComparedJSON `json:"visits"`
	Slowest []overviewServiceJSON `json:"slowest"`
	Failing []overviewServiceJSON `json:"failing"`
	// NewErrors were first seen in the range and nobody put them aside.
	NewErrors      int                 `json:"new_errors"`
	NewErrorGroups []overviewErrorJSON `json:"new_error_groups"`
}

type overviewSecurityJSON struct {
	State    string `json:"state"`
	Critical int    `json:"critical"`
	High     int    `json:"high"`
	Overdue  int    `json:"overdue"`
	// DueSoon are due within a day and not overdue.
	DueSoon int `json:"due_soon"`
	Attacks int `json:"attacks"`
	// Hosts are the Linux hosts, WithoutSensor those of them that have none, SilentSensors those whose sensor is silent.
	Hosts         int      `json:"hosts"`
	WithoutSensor int      `json:"without_sensor"`
	SilentSensors int      `json:"silent_sensors"`
	SilentNames   []string `json:"silent_names"`
	// Days are the last 30 days (UTC), whatever the range.
	Days   []string `json:"days"`
	Opened []int    `json:"opened"`
	Fixed  []int    `json:"fixed"`
}

type overviewCheckJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Passing is null before the first run.
	Passing *bool    `json:"passing"`
	Uptime  *float64 `json:"uptime"`
	// Bars are the share of good runs (0-1) in equal parts of the range, null = no run.
	Bars []*float64 `json:"bars"`
}

type overviewJobJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is ok, failed, late or waiting (no run yet).
	Status string  `json:"status"`
	LastAt *string `json:"last_at"`
}

type overviewSLOJSON struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Objective float64  `json:"objective"`
	Used      *float64 `json:"used"`
	Met       bool     `json:"met"`
}

type overviewBackupJSON struct {
	LastSuccessAt *string `json:"last_success_at"`
	TestedAt      *string `json:"tested_at"`
	// Problem is late, restore_test or "".
	Problem string `json:"problem"`
}

type overviewChecksJSON struct {
	State string `json:"state"`
	// The totals count what is switched on. The lists are the first of them, what is wrong before the rest.
	SyntheticsTotal   int                 `json:"synthetics_total"`
	SyntheticsFailing int                 `json:"synthetics_failing"`
	Synthetics        []overviewCheckJSON `json:"synthetics"`
	JobsTotal         int                 `json:"jobs_total"`
	JobsFailing       int                 `json:"jobs_failing"`
	Jobs              []overviewJobJSON   `json:"jobs"`
	SLOsTotal         int                 `json:"slos_total"`
	SLOs              []overviewSLOJSON   `json:"slos"`
	// Backup is that of openlog itself, for who may see the settings of the installation.
	Backup *overviewBackupJSON `json:"backup"`
}

// ---- building ----

func (s *Server) buildOverview(o *overviewRun, rng string, key overviewKey) overviewJSON {
	var (
		hosts                  overviewPart[[]overviewHost]
		usage                  overviewPart[overviewFleet]
		network                overviewPart[map[string][]*float64]
		disks                  overviewPart[[]overviewDisk]
		containers             overviewPart[overviewContainers]
		traffic, trafficBefore overviewPart[overviewTraffic]
		services               overviewPart[[]*apmServiceJSON]
		visits, visitsBefore   overviewPart[overviewVisits]
		newErrors              overviewPart[overviewNewErrors]
		deployments            overviewPart[overviewDeployments]
		inventory              overviewPart[[]overviewInventoryChange]
		releases               overviewPart[[]overviewChangeJSON]
		incidents              overviewPart[overviewIncidents]
		anomalies              overviewPart[overviewAnomalies]
		sec                    overviewPart[overviewSecurity]
		checks                 overviewPart[overviewSynthetics]
		monitors               overviewPart[[]jobs.Monitor]
		budgets                overviewPart[overviewSLOEntry]
		ownBackup              overviewPart[*backup.State]
		back                   = o.span
	)
	// The first ones decide what the page says at the top.
	overviewRead(o, "hosts", &hosts, o.readHosts)
	if s.alerts != nil {
		overviewRead(o, "incidents", &incidents, o.readIncidents)
	}
	overviewRead(o, "anomalies", &anomalies, o.readAnomalies)
	overviewRead(o, "disks", &disks, o.readDisks)
	if key.security {
		overviewRead(o, "security", &sec, o.readSecurity)
	}
	if s.synthetics != nil {
		overviewRead(o, "checks", &checks, o.readSynthetics)
	}
	if s.jobs != nil {
		overviewRead(o, "jobs", &monitors, o.readJobs)
	}
	if s.slos != nil {
		overviewRead(o, "slos", &budgets, o.readSLOs)
	}
	if key.installation {
		overviewRead(o, "backup", &ownBackup, o.readBackup)
	}
	overviewRead(o, "deployments", &deployments, o.readDeployments)
	overviewRead(o, "usage", &usage, o.readUsage)
	overviewRead(o, "network", &network, o.readNetwork)
	overviewRead(o, "containers", &containers, o.readContainers)
	overviewRead(o, "traffic", &traffic, func(r *http.Request) (overviewTraffic, error) { return o.readTraffic(r, 0) })
	overviewRead(o, "traffic_before", &trafficBefore, func(r *http.Request) (overviewTraffic, error) { return o.readTraffic(r, back) })
	overviewRead(o, "services", &services, o.readServices)
	overviewRead(o, "visits", &visits, func(r *http.Request) (overviewVisits, error) { return o.readVisits(r, 0) })
	overviewRead(o, "visits_before", &visitsBefore, func(r *http.Request) (overviewVisits, error) { return o.readVisits(r, back) })
	overviewRead(o, "errors", &newErrors, o.readNewErrors)
	overviewRead(o, "inventory", &inventory, o.readInventory)
	overviewRead(o, "releases", &releases, o.readReleases)
	o.wg.Wait()

	out := overviewJSON{Range: rng, From: formatTime(o.from), To: formatTime(o.to), GeneratedAt: formatTime(o.now), StepSeconds: int(o.step / time.Second), Times: o.times}
	out.New = hosts.read && len(hosts.v) == 0 && services.read && len(services.v) == 0 && visits.read && visits.v.apps == 0

	out.Machines = o.machines(hosts, usage, network, disks, containers)
	out.Applications = o.applications(traffic, trafficBefore, services, visits, visitsBefore, newErrors)
	var checkItems []overviewItemJSON
	out.Checks, checkItems = o.checks(checks, monitors, budgets, ownBackup)
	if key.security {
		x := o.security(sec)
		out.Security = &x
	}
	if anomalies.err != nil || anomalies.v.available {
		out.Anomalies = anomaliesSection(anomalies)
	}
	out.Changes = o.changes(hosts.v, deployments, inventory, releases, incidents)

	items := overviewItems(overviewFacts{now: o.now, incidents: incidents.v.open, anomalies: anomalies.v.active, deployments: deployments.v, hosts: hosts.v,
		disks: disks.v, security: sec.v, checks: checkItems})
	out.First = overviewFirstJSON{State: overviewOK, Total: len(items), Items: append([]overviewItemJSON{}, items[:min(len(items), maxOverviewItems)]...)}
	if len(items) == 0 {
		out.First.State = overviewEmpty
	}
	for i := range out.First.Items {
		if out.First.Items[i].Names == nil {
			out.First.Items[i].Names = []string{}
		}
	}

	gaps := []overviewUnknownJSON{}
	// Only what the sentence speaks about: a chart that is missing says so itself.
	for _, name := range []string{"hosts", "incidents", "anomalies", "disks", "security", "checks", "jobs", "slos", "backup"} {
		if slices.Contains(o.failed, name) {
			gaps = append(gaps, overviewUnknownJSON{Kind: "unread", Name: name, Count: 1})
		}
	}
	if sec.v.silent > 0 {
		since := formatTime(sec.v.silentSince)
		gaps = append(gaps, overviewUnknownJSON{Kind: "sensor_silent", Name: sec.v.silentNames[0], Count: sec.v.silent, Since: &since})
	}
	slices.Sort(o.failed)
	out.Unread = append([]string{}, o.failed...)
	out.Status = overviewStatus(items, gaps, out.New)
	return out
}

// sectionState is failed when nothing of a section could be read, empty when there is nothing of its kind.
func sectionState(failed, has bool) string {
	switch {
	case has:
		return overviewOK
	case failed:
		return overviewFailed
	}
	return overviewEmpty
}

func (o *overviewRun) machines(hosts overviewPart[[]overviewHost], usage overviewPart[overviewFleet], network overviewPart[map[string][]*float64],
	disks overviewPart[[]overviewDisk], containers overviewPart[overviewContainers]) overviewMachinesJSON {
	out := overviewMachinesJSON{Disks: []overviewDiskJSON{}}
	names := map[string]string{}
	for _, h := range hosts.v {
		names[h.ID] = h.Name
		switch quiet := o.now.Sub(h.LastSeen); {
		case quiet <= security.HostSilentAfter:
			out.Running++
		case quiet <= 24*time.Hour:
			out.Silent++
		}
	}
	out.State = sectionState(hosts.err != nil, out.Running+out.Silent > 0)
	if out.State != overviewOK {
		return out
	}
	if containers.read && containers.v.Total > 0 {
		out.Containers = &containers.v.Running
	}
	if usage.read {
		out.CPU, out.Memory, out.Disk = o.fleetChart(usage.v.cpu, names), o.fleetChart(usage.v.memory, names), o.fleetChart(usage.v.disk, names)
	}
	if network.read {
		out.Network = o.fleetChart(network.v, names)
	}
	for _, d := range disks.v {
		if len(out.Disks) == 5 && d.FullAt == nil {
			continue
		}
		out.Disks = append(out.Disks, overviewDiskJSON{HostID: d.HostID, HostName: cmp.Or(names[d.HostID], d.HostID), Mountpoint: d.Mount, Used: d.Used, FullAt: optTime(d.FullAt)})
	}
	// The ones that will be full first lead, then the fullest.
	slices.SortStableFunc(out.Disks, func(a, b overviewDiskJSON) int {
		soon := func(d overviewDiskJSON) bool {
			return d.FullAt != nil && *d.FullAt < formatTime(o.now.Add(diskFullSoon))
		}
		return cmp.Or(boolCompare(!soon(a), !soon(b)), cmp.Compare(b.Used, a.Used))
	})
	out.Disks = out.Disks[:min(len(out.Disks), 5)]
	return out
}

// fleetChart draws the busiest hosts by name and the others as a band. With one host more than that, every one has a name.
func (o *overviewRun) fleetChart(byHost map[string][]*float64, names map[string]string) *overviewFleetChartJSON {
	type line struct {
		id   string
		mean float64
	}
	lines := make([]line, 0, len(byHost))
	for id, values := range byHost {
		var sum float64
		n := 0
		for _, v := range values {
			if v != nil {
				sum += *v
				n++
			}
		}
		if n > 0 {
			lines = append(lines, line{id, sum / float64(n)})
		}
	}
	slices.SortFunc(lines, func(a, b line) int { return cmp.Or(cmp.Compare(b.mean, a.mean), cmp.Compare(a.id, b.id)) })
	named := overviewNamed
	if len(lines) <= named+1 {
		named = len(lines)
	}
	out := &overviewFleetChartJSON{Hosts: []overviewLineJSON{}, RestCount: len(lines) - named, RestLow: []*float64{}, RestHigh: []*float64{}}
	for _, l := range lines[:named] {
		out.Hosts = append(out.Hosts, overviewLineJSON{HostID: l.id, HostName: cmp.Or(names[l.id], l.id), Values: shorten(byHost[l.id])})
	}
	if out.RestCount > 0 {
		low, high := o.values(), o.values()
		for _, l := range lines[named:] {
			for i, v := range byHost[l.id] {
				if v != nil && (low[i] == nil || *v < *low[i]) {
					low[i] = v
				}
				if v != nil && (high[i] == nil || *v > *high[i]) {
					high[i] = v
				}
			}
		}
		out.RestLow, out.RestHigh = shorten(low), shorten(high)
	}
	return out
}

// shorten keeps four significant digits: a chart needs no more, and they are most of the answer.
func shorten(values []*float64) []*float64 {
	out := make([]*float64, len(values))
	for i, v := range values {
		if v == nil || !finite(*v) {
			continue
		}
		x := *v
		if x != 0 {
			scale := math.Pow(10, 3-math.Floor(math.Log10(math.Abs(x))))
			if r := math.Round(x*scale) / scale; finite(r) {
				x = r
			}
		}
		out[i] = &x
	}
	return out
}

func (o *overviewRun) applications(now, before overviewPart[overviewTraffic], services overviewPart[[]*apmServiceJSON], visits, visitsBefore overviewPart[overviewVisits],
	newErrors overviewPart[overviewNewErrors]) overviewApplicationsJSON {
	out := overviewApplicationsJSON{Services: len(services.v), Slowest: []overviewServiceJSON{}, Failing: []overviewServiceJSON{}, NewErrorGroups: []overviewErrorJSON{}}
	out.State = sectionState(services.err != nil, services.err == nil && (len(services.v) > 0 || visits.v.apps > 0))
	if out.State != overviewOK {
		return out
	}
	if now.read && len(services.v) > 0 {
		had := before.read && before.v.total.Requests > 0
		compared := func(value *float64, values []*float64, previous *float64, previousValues []*float64) *overviewComparedJSON {
			x := &overviewComparedJSON{Value: value, Values: shorten(values), PreviousValues: []*float64{}}
			if had {
				x.Previous, x.PreviousValues = previous, shorten(previousValues)
			}
			return x
		}
		a, b := now.v, before.v
		out.Requests = compared(&a.total.Throughput, a.requests, &b.total.Throughput, b.requests)
		rate, rateBefore := &a.total.ErrorRate, &b.total.ErrorRate
		if a.total.Requests <= 0 {
			rate = nil
		}
		out.ErrorRate = compared(rate, a.errorRate, rateBefore, b.errorRate)
		out.P95Ms = compared(a.total.P95Ms, a.p95, b.total.P95Ms, b.p95)
	}
	if visits.read && visits.v.apps > 0 {
		out.Visits = &overviewComparedJSON{Value: &visits.v.total, Values: visits.v.values, PreviousValues: []*float64{}}
		if visitsBefore.read && visitsBefore.v.apps > 0 {
			out.Visits.Previous, out.Visits.PreviousValues = &visitsBefore.v.total, visitsBefore.v.values
		}
	}
	top := func(less func(a, b *apmServiceJSON) int, keep func(sv *apmServiceJSON) bool) []overviewServiceJSON {
		list := slices.DeleteFunc(slices.Clone(services.v), func(sv *apmServiceJSON) bool { return !keep(sv) })
		slices.SortStableFunc(list, less)
		res := []overviewServiceJSON{}
		for _, sv := range list[:min(len(list), 3)] {
			res = append(res, overviewServiceJSON{ServiceName: sv.ServiceName, Namespace: sv.ServiceNamespace, Environment: sv.Environment, Requests: sv.Requests, P95Ms: sv.P95Ms, ErrorRate: sv.ErrorRate})
		}
		return res
	}
	// A handful of requests makes no service slow.
	const enough = 10
	out.Slowest = top(func(a, b *apmServiceJSON) int { return cmp.Compare(*b.P95Ms, *a.P95Ms) }, func(sv *apmServiceJSON) bool { return sv.P95Ms != nil && sv.Requests >= enough })
	out.Failing = top(func(a, b *apmServiceJSON) int { return cmp.Compare(b.ErrorRate, a.ErrorRate) }, func(sv *apmServiceJSON) bool { return sv.Errors > 0 && sv.Requests >= enough })
	if newErrors.read {
		out.NewErrors = newErrors.v.total
		out.NewErrorGroups = append(out.NewErrorGroups, newErrors.v.list...)
	}
	return out
}

func (o *overviewRun) security(x overviewPart[overviewSecurity]) overviewSecurityJSON {
	out := overviewSecurityJSON{SilentNames: []string{}, Days: []string{}, Opened: []int{}, Fixed: []int{}}
	if !x.read {
		out.State = overviewFailed
		return out
	}
	v := x.v
	any := v.sensors > 0
	for _, n := range v.summary.ByStatus {
		any = any || n > 0
	}
	out.State = sectionState(false, any)
	out.Critical, out.High, out.Overdue, out.DueSoon, out.Attacks = v.summary.BySeverity[security.SeverityCritical], v.summary.BySeverity[security.SeverityHigh], v.summary.Overdue, max(0, v.due-v.summary.Overdue), v.attacksN
	out.Hosts, out.WithoutSensor, out.SilentSensors = v.linuxHosts, v.unwatched, v.silent
	out.SilentNames = append(out.SilentNames, v.silentNames[:min(len(v.silentNames), 3)]...)
	for _, d := range v.days {
		out.Days, out.Opened, out.Fixed = append(out.Days, d.Day.Format(time.DateOnly)), append(out.Opened, d.Opened), append(out.Fixed, d.Fixed)
	}
	return out
}

// checks returns the section and the lines for "first these".
func (o *overviewRun) checks(checks overviewPart[overviewSynthetics], monitors overviewPart[[]jobs.Monitor], budgets overviewPart[overviewSLOEntry],
	own overviewPart[*backup.State]) (overviewChecksJSON, []overviewItemJSON) {
	out := overviewChecksJSON{Synthetics: []overviewCheckJSON{}, Jobs: []overviewJobJSON{}, SLOs: []overviewSLOJSON{}}
	var items []overviewItemJSON
	const shown = 5

	for i := range checks.v.list {
		c := &checks.v.list[i]
		if !c.Enabled {
			continue
		}
		out.SyntheticsTotal++
		x := overviewCheckJSON{ID: c.ID, Name: c.Name, Bars: make([]*float64, overviewCheckBars)}
		var failedAt time.Time
		reason := ""
		for _, st := range c.Status {
			if st.LastSuccess == nil {
				continue
			}
			ok := *st.LastSuccess && (x.Passing == nil || *x.Passing)
			x.Passing = &ok
			if !*st.LastSuccess && st.LastRunAt != nil {
				failedAt, reason = *st.LastRunAt, cmp.Or(st.LastError, st.LastErrorKind)
			}
		}
		if sum, ok := checks.v.sums[c.ID]; ok {
			if finite(sum.Uptime) {
				up := sum.Uptime / 100
				x.Uptime = &up
			}
			from := o.to.Add(-o.span)
			for _, p := range sum.Points {
				if b := int(p.T.Sub(from) / checks.v.step); b >= 0 && b < len(x.Bars) && p.Runs > 0 {
					share := float64(p.Runs-p.Failures) / float64(p.Runs)
					x.Bars[b] = &share
				}
			}
		}
		if x.Passing != nil && !*x.Passing {
			out.SyntheticsFailing++
			items = append(items, overviewItemJSON{Kind: "check", Severity: "critical", ID: c.ID, Name: c.Name, Reason: truncate(reason, 200), since: failedAt, rank: 2})
		}
		out.Synthetics = append(out.Synthetics, x)
	}
	slices.SortStableFunc(out.Synthetics, func(a, b overviewCheckJSON) int {
		bad := func(x overviewCheckJSON) bool { return x.Passing != nil && !*x.Passing }
		up := func(x overviewCheckJSON) float64 {
			if x.Uptime == nil {
				return 2
			}
			return *x.Uptime
		}
		return cmp.Or(boolCompare(!bad(a), !bad(b)), cmp.Compare(up(a), up(b)), cmp.Compare(a.Name, b.Name))
	})
	out.Synthetics = out.Synthetics[:min(len(out.Synthetics), shown)]

	for _, m := range monitors.v {
		if !m.Enabled {
			continue
		}
		out.JobsTotal++
		x := overviewJobJSON{ID: m.ID, Name: m.Name, Status: "ok", LastAt: optTime(m.State.LastFinishedAt)}
		var since time.Time
		switch {
		case m.Late(o.now):
			x.Status, since = "late", m.State.ExpectedAt
		case m.State.Status == jobs.StatusFailure || m.State.Status == jobs.StatusOverrun || m.State.Status == jobs.StatusMissed:
			x.Status = "failed"
			if m.State.Status == jobs.StatusMissed {
				x.Status = "late"
			}
			if m.State.LastFinishedAt != nil {
				since = *m.State.LastFinishedAt
			}
		case m.State.Status == "":
			x.Status = "waiting"
		}
		if x.Status == "late" || x.Status == "failed" {
			out.JobsFailing++
			items = append(items, overviewItemJSON{Kind: "job", Severity: "warning", ID: m.ID, Name: m.Name, Reason: x.Status, since: since, rank: 3})
		}
		out.Jobs = append(out.Jobs, x)
	}
	slices.SortStableFunc(out.Jobs, func(a, b overviewJobJSON) int {
		order := []string{"failed", "late", "waiting", "ok"}
		return cmp.Or(cmp.Compare(slices.Index(order, a.Status), slices.Index(order, b.Status)), cmp.Compare(a.Name, b.Name))
	})
	out.Jobs = out.Jobs[:min(len(out.Jobs), shown)]

	out.SLOsTotal = budgets.v.n
	for i := range budgets.v.list {
		b := &budgets.v.list[i]
		out.SLOs = append(out.SLOs, overviewSLOJSON{ID: b.ID, Name: b.Name, Objective: b.Objective, Used: b.Used, Met: b.Met})
		if b.Used != nil && *b.Used >= sloUsedUp {
			sev := "warning"
			if *b.Used >= 1 {
				sev = "critical"
			}
			items = append(items, overviewItemJSON{Kind: "slo", Severity: sev, ID: b.ID, Name: b.Name, Value: b.Used, rank: 5})
		}
	}
	slices.SortStableFunc(out.SLOs, func(a, b overviewSLOJSON) int {
		used := func(x overviewSLOJSON) float64 {
			if x.Used == nil {
				return -1
			}
			return *x.Used
		}
		return cmp.Compare(used(b), used(a))
	})
	out.SLOs = out.SLOs[:min(len(out.SLOs), shown)]

	if st := own.v; own.read && st != nil {
		out.Backup = &overviewBackupJSON{LastSuccessAt: optTime(st.LastSuccessAt), TestedAt: optTime(st.TestLastSuccessAt)}
		switch {
		case st.Stale(o.now) != "":
			out.Backup.Problem = "late"
		case st.RestoreProblem(o.now) != "":
			out.Backup.Problem = "restore_test"
		}
		if out.Backup.Problem != "" {
			x := overviewItemJSON{Kind: "backup", Severity: "warning", Reason: out.Backup.Problem, rank: 3}
			if at := st.LastSuccessAt; at != nil && out.Backup.Problem == "late" {
				x.since = *at
			}
			items = append(items, x)
		}
	}
	out.State = sectionState(checks.err != nil || monitors.err != nil || budgets.err != nil, out.SyntheticsTotal+out.JobsTotal+out.SLOsTotal > 0 || out.Backup != nil)
	return out, items
}

func anomaliesSection(x overviewPart[overviewAnomalies]) *overviewAnomaliesJSON {
	out := &overviewAnomaliesJSON{State: overviewOK, Total: max(x.v.total, len(x.v.active)), Items: []overviewAnomalyItemJSON{}, Coverage: x.v.coverage}
	if x.err != nil {
		out.State = overviewFailed
	}
	for _, xs := range [][]overviewAnomaly{x.v.active, x.v.ended} {
		for _, a := range xs {
			if len(out.Items) < overviewAnomalyCharts {
				out.Items = append(out.Items, overviewAnomalyItemJSON{Anomaly: a.raw, Series: a.series})
			}
		}
	}
	return out
}

// changes puts what changed in order of time. Where more than three hosts had the same kind of change, they are one line.
func (o *overviewRun) changes(hosts []overviewHost, deployments overviewPart[overviewDeployments], inventory overviewPart[[]overviewInventoryChange],
	releases overviewPart[[]overviewChangeJSON], incidents overviewPart[overviewIncidents]) overviewChangesJSON {
	names := map[string]string{}
	all := slices.Clone(releases.v)
	for _, h := range hosts {
		names[h.ID] = h.Name
		if gone := h.LastSeen.Add(24 * time.Hour); !gone.Before(o.from) && gone.Before(o.now) && h.LastSeen.After(o.from) {
			all = append(all, overviewChangeJSON{Kind: "host_gone", at: h.LastSeen, HostID: h.ID, Name: h.Name, Count: 1})
		}
	}
	for _, d := range deployments.v.list {
		if !d.Time.Before(o.from) {
			all = append(all, overviewChangeJSON{Kind: "deployment", at: d.Time, Name: d.Service, Namespace: d.Namespace, Environment: d.Environment, Version: d.Version, PreviousVersion: d.PreviousVersion, Rollback: d.Rollback, Count: 1})
		}
	}
	type sort struct{ category, kind string }
	same := map[sort][]overviewInventoryChange{}
	var order []sort
	for _, c := range inventory.v {
		k := sort{c.Category, c.Kind}
		if same[k] == nil {
			order = append(order, k)
		}
		same[k] = append(same[k], c)
	}
	for _, k := range order {
		list := same[k]
		if len(list) <= 3 {
			for _, c := range list {
				all = append(all, overviewChangeJSON{Kind: "inventory", at: c.At, HostID: c.Host, HostCount: 1, Name: cmp.Or(names[c.Host], c.Host), Category: c.Category, ChangeKind: c.Kind, Count: c.Count, Names: c.Names})
			}
			continue
		}
		x := overviewChangeJSON{Kind: "inventory", at: list[0].At, HostCount: len(list), Category: k.category, ChangeKind: k.kind}
		for _, c := range list {
			x.Count += c.Count
			if len(x.Names) < 4 {
				x.Names = append(x.Names, cmp.Or(names[c.Host], c.Host))
			}
		}
		all = append(all, x)
	}
	for i := range incidents.v.ended {
		inc := &incidents.v.ended[i]
		res := alertIncidentResponse(inc)
		all = append(all, overviewChangeJSON{Kind: "incident_ended", at: *inc.ResolvedAt, Name: res.Subject, Count: 1, DurationSeconds: int(inc.ResolvedAt.Sub(inc.OpenedAt) / time.Second), Incident: &res})
	}
	slices.SortStableFunc(all, func(a, b overviewChangeJSON) int { return b.at.Compare(a.at) })
	out := overviewChangesJSON{Total: len(all), Items: append([]overviewChangeJSON{}, all[:min(len(all), maxOverviewItems)]...)}
	for i := range out.Items {
		x := &out.Items[i]
		x.At = formatTime(x.at)
		if x.Names == nil {
			x.Names = []string{}
		}
	}
	out.State = sectionState(deployments.err != nil && inventory.err != nil, len(all) > 0)
	return out
}
