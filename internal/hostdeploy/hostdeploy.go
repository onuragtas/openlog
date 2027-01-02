// Package hostdeploy finds the deployments of the services that run on a host, and says whether something that changed there happened
// inside the window of one (D-164). The inventory changes, the finding timeline and the security engine all use it, so that the three
// give the same answer.
//
// A deployment is a change of service.version in the spans a service sends (apm.md §12). It is therefore a claim of whoever holds the
// organization's license key and not a proof: a window labels and sorts, and nothing may be hidden, closed, downgraded or left unsent
// because of one.
package hostdeploy

import (
	"context"
	"sort"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/security"
)

const (
	// After is how long after a change the first request of the new version may come: files are replaced before the service restarts.
	After = 30 * time.Minute
	// Before is how long after that first request a change still belongs to the deployment: the old release is removed, workers restart.
	Before = 15 * time.Minute

	// MaxInterval is how far apart two snapshots may be for a deployment between them to say something about a change. The agent takes
	// one an hour: after a day of silence nearly every host has had a release.
	MaxInterval = 3 * time.Hour

	// maxServices bounds the services of one host that are looked at.
	maxServices = 10
	// maxAllServices bounds the services All looks at minute by minute.
	maxAllServices = 50
	// maxMinutes bounds the version rows read. Past it the newest are missing, so some deployments are not found.
	maxMinutes = 500_000
	// MaxNamed bounds the deployments named next to one change.
	MaxNamed = 3
)

// Deployment is one deployment of a service that runs on the host.
type Deployment struct {
	Service     string
	Namespace   string
	Environment string
	apm.Deployment
}

// Service identifies a service on a host.
type Service struct{ Name, Namespace, Environment string }

// Services returns the services that sent spans from the host at or after from, the most recent first.
func Services(ctx context.Context, sc *query.Scope, hostID string, from time.Time) ([]Service, error) {
	q := sc.From(query.ApmServiceHosts).Columns("service_name", "service_namespace", "deployment_environment", "max(last_seen) AS m_last").
		Where("host_id = {host_id:String}").Param("host_id", hostID).
		GroupBy("service_name", "service_namespace", "deployment_environment").
		Having("m_last >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", from.UnixNano()).
		OrderBy("m_last DESC", "service_name", "service_namespace", "deployment_environment").Limit(maxServices)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Service
	for rows.Next() {
		var s Service
		var last time.Time
		if err := rows.Scan(&s.Name, &s.Namespace, &s.Environment, &last); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Find returns the deployments of the host's services in [from, to], oldest first. The first version ever seen of a service is left
// out: that is when tracing was installed.
func Find(ctx context.Context, sc *query.Scope, hostID string, from, to time.Time) ([]Deployment, error) {
	services, err := Services(ctx, sc, hostID, from)
	if err != nil {
		return nil, err
	}
	return Of(ctx, sc, services, from, to)
}

// All returns the deployments of every service of the tenant in [from, to], oldest first. Only the services that sent more than one version
// in that time are looked at minute by minute; the others cannot have had one.
func All(ctx context.Context, sc *query.Scope, from, to time.Time) ([]Deployment, error) {
	rows, err := sc.Query(ctx, sc.From(query.ApmServiceVersions1m).
		Columns("service_name", "service_namespace", "deployment_environment", "uniqExactIf(service_version, service_version != '') AS versions").
		Where("timestamp >= toDateTime(intDiv({t_from:Int64}, 1000000000)) AND timestamp <= toDateTime(intDiv({t_to:Int64}, 1000000000))").
		Param("t_from", from.Add(-max(apm.DeploymentLookback, apm.DeploymentGap)).UnixNano()).Param("t_to", to.UnixNano()).
		GroupBy("service_name", "service_namespace", "deployment_environment").Having("versions > 1").
		OrderBy("service_name", "service_namespace", "deployment_environment").Limit(maxAllServices))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var services []Service
	for rows.Next() {
		var s Service
		var n uint64
		if err := rows.Scan(&s.Name, &s.Namespace, &s.Environment, &n); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return Of(ctx, sc, services, from, to)
}

// Of is Find for known services.
func Of(ctx context.Context, sc *query.Scope, services []Service, from, to time.Time) ([]Deployment, error) {
	if len(services) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(services))
	wanted := map[Service]bool{}
	for _, s := range services {
		names = append(names, s.Name)
		wanted[s] = true
	}
	lookback := max(apm.DeploymentLookback, apm.DeploymentGap)
	q := sc.From(query.ApmServiceVersions1m).
		Columns("service_name", "service_namespace", "deployment_environment", "timestamp", "service_version", "sum(span_count) AS m_spans").
		Where("service_name IN {services:Array(String)}").Param("services", names).
		Where("timestamp >= toDateTime(intDiv({t_from:Int64}, 1000000000)) AND timestamp <= toDateTime(intDiv({t_to:Int64}, 1000000000))").
		Param("t_from", from.Add(-lookback).UnixNano()).Param("t_to", to.UnixNano()).
		GroupBy("service_name", "service_namespace", "deployment_environment", "timestamp", "service_version").
		OrderBy("timestamp").Limit(maxMinutes)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	minutes := map[Service][]apm.VersionMinute{}
	for rows.Next() {
		var s Service
		var vm apm.VersionMinute
		if err := rows.Scan(&s.Name, &s.Namespace, &s.Environment, &vm.Minute, &vm.Version, &vm.Spans); err != nil {
			return nil, err
		}
		if wanted[s] {
			minutes[s] = append(minutes[s], vm)
		}
	}
	if err := rows.Err(); err != nil || len(minutes) == 0 {
		return nil, err
	}

	first, err := firstSeen(ctx, sc, names)
	if err != nil {
		return nil, err
	}
	var out []Deployment
	for s, vm := range minutes {
		for _, d := range apm.DetectDeployments(vm, first[s], from, apm.DeploymentGap) {
			if !d.Initial && !d.Time.After(to) {
				out = append(out, Deployment{Service: s.Name, Namespace: s.Namespace, Environment: s.Environment, Deployment: d})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := &out[i], &out[j]
		if !a.Time.Equal(b.Time) {
			return a.Time.Before(b.Time)
		}
		return a.Service+"\x00"+a.Namespace+"\x00"+a.Environment < b.Service+"\x00"+b.Namespace+"\x00"+b.Environment
	})
	return out, nil
}

func firstSeen(ctx context.Context, sc *query.Scope, names []string) (map[Service]map[string]time.Time, error) {
	rows, err := sc.Query(ctx, sc.From(query.ApmServiceVersions1m).
		Columns("service_name", "service_namespace", "deployment_environment", "service_version", "min(first_seen) AS m_first").
		Where("service_name IN {services:Array(String)}").Param("services", names).
		GroupBy("service_name", "service_namespace", "deployment_environment", "service_version").Limit(100_000))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[Service]map[string]time.Time{}
	for rows.Next() {
		var s Service
		var version string
		var t time.Time
		if err := rows.Scan(&s.Name, &s.Namespace, &s.Environment, &version, &t); err != nil {
			return nil, err
		}
		if out[s] == nil {
			out[s] = map[string]time.Time{}
		}
		out[s][version] = t
	}
	return out, rows.Err()
}

// Near returns the deployments whose window something that happened between notBefore and notAfter is in, at most MaxNamed. The two are
// equal for an event whose time is known.
func Near(deployments []Deployment, notBefore, notAfter time.Time) []Deployment {
	var out []Deployment
	for _, d := range deployments {
		if !d.Time.Before(notBefore.Add(-Before)) && !d.Time.After(notAfter.Add(After)) && len(out) < MaxNamed {
			out = append(out, d)
		}
	}
	return out
}

// expected are the inventory categories a release of an application changes. A new user, a kernel module or a network interface in the
// same minutes is named next to the deployment like any change, but it is not what a release does, so it keeps its rank.
var expected = map[string]bool{"container": true, "discovered_service": true, "listening_port": true, "package": true, "systemd_unit": true}

// ExpectedCategories lists the categories a release changes.
func ExpectedCategories() []string {
	out := make([]string, 0, len(expected))
	for c := range expected {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// ExpectedAt reports whether a change of category between two snapshots is ranked lower because of the deployments found near it.
func ExpectedAt(category string, near []Deployment, previous, at time.Time) bool {
	return len(near) > 0 && expected[category] && at.Sub(previous) <= MaxInterval
}

// Finder looks deployments up for code that has no scope of its own.
type Finder struct{ DB *query.DB }

// maxFindRange bounds one read; the version rollup is kept 30 days.
const maxFindRange = 7 * 24 * time.Hour

// SecurityDeployments implements security.DeploymentFinder. Times too far apart to be read at once have no deployment, which leaves
// the finding where it is.
func (f Finder) SecurityDeployments(ctx context.Context, tenantID, hostID string, times []time.Time) ([][]security.Deployment, error) {
	out := make([][]security.Deployment, len(times))
	if len(times) == 0 {
		return out, nil
	}
	from, to := times[0], times[0]
	for _, t := range times {
		if t.Before(from) {
			from = t
		}
		if t.After(to) {
			to = t
		}
	}
	if to.Sub(from) > maxFindRange {
		return out, nil
	}
	sc, err := f.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	found, err := Find(ctx, sc, hostID, from.Add(-Before), to.Add(After))
	if err != nil {
		return nil, err
	}
	for i, t := range times {
		for _, d := range Near(found, t, t) {
			out[i] = append(out[i], security.Deployment{Service: d.Service, Namespace: d.Namespace, Environment: d.Environment,
				Version: d.Version, PreviousVersion: d.PreviousVersion, At: d.Time.UTC()})
		}
	}
	return out, nil
}
