package api

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/vuln"
	"github.com/onuragtas/openlog/internal/vuln/apps"
)

// Libraries of applications (docs/contracts/apm.md §14, D-164): what the language agents reported that a service runs with, and what
// is known to be wrong with it. Reads only, like vulnerabilities.go. Names and versions are what the sender claims.

// currentList is how long after a host last sent a span of the service its library list counts (internal/vuln/apps.currentFor).
const currentList = 24 * time.Hour

var appVulnList = listSpec{
	columns: map[string]string{
		"priority":   priorityOf("expl", "used", "'unknown'", "sev", "ep"),
		"severity":   "multiIf(sev = 'critical', 0, sev = 'high', 1, sev = 'medium', 2, sev = 'low', 3, 4)",
		"score":      "sc",
		"epss":       "ep",
		"package":    "pkg",
		"service":    "svc",
		"first_seen": "first_ms",
	},
	sort:     "priority",
	asc:      map[string]bool{"priority": true, "severity": true, "package": true, "service": true},
	tiebreak: []string{"pkg", "vid", "svc", "ns", "env", "eco"},
	limit:    100,
	maxLimit: maxVulnRows,
}

type appVulnJSON struct {
	Service     string   `json:"service"`
	Namespace   string   `json:"namespace"`
	Environment string   `json:"environment"`
	Ecosystem   string   `json:"ecosystem"`
	Package     string   `json:"package"`
	Versions    []string `json:"versions"`
	FixedIn     string   `json:"fixed_in"`
	Hosts       uint32   `json:"hosts"`
	// Loaded: yes when an agent saw the library in use, unknown when it is only known to be installed.
	Loaded         string   `json:"loaded"`
	VulnID         string   `json:"vuln_id"`
	CVE            string   `json:"cve"`
	Severity       string   `json:"severity"`
	Score          float64  `json:"score"`
	Summary        string   `json:"summary"`
	FirstSeen      string   `json:"first_seen"`
	LastSeen       string   `json:"last_seen"`
	Exploited      string   `json:"exploited"`
	ExploitedSince *string  `json:"exploited_since"`
	Ransomware     bool     `json:"ransomware"`
	EPSS           *float64 `json:"epss"`
	EPSSPercentile *float64 `json:"epss_percentile"`
}

func (s *Server) appVulnRoutes(mux *http.ServeMux) {
	route := func(pattern string, h handlerFunc) { mux.Handle(pattern, s.wrap(pattern, h)) }
	route("GET /api/v1/service-vulnerabilities", s.serviceVulnerabilities)
	route("GET /api/v1/apm/services/{service}/packages", s.servicePackages)
}

// serviceVulnerabilities lists the open findings in application libraries, what to fix first at the top.
func (s *Server) serviceVulnerabilities(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	l, err := appVulnList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := sc.From(query.ServiceVulnerabilities).Final().Columns("service_name AS svc", "service_namespace AS ns", "deployment_environment AS env", "ecosystem AS eco",
		"package AS pkg", "versions AS vers", "fixed_in AS fixed", "host_count AS on_hosts", "loaded AS used", "vuln_id AS vid", "cve AS cve_id", "severity AS sev",
		"toFloat64(score) AS sc", "summary AS about", "toUnixTimestamp64Milli(first_seen) AS first_ms", "toUnixTimestamp64Milli(last_seen) AS last_ms",
		"exploited AS expl", "exploited_since AS since", "ransomware AS ransom", "toFloat64(epss) AS ep", "toFloat64(epss_percentile) AS epp").
		OrderBy(appVulnList.order(l)...).Limit(l.fetch()).Offset(l.offset)
	counts := sc.From(query.ServiceVulnerabilities).Final().Columns("severity", "count() AS n").GroupBy("severity")
	p := r.URL.Query()
	for _, x := range []*query.Select{q, counts} {
		x.Where("resolved_at = toDateTime(0)")
		for _, c := range []struct{ param, cond string }{{"service", "service_name = {service:String}"}, {"namespace", "service_namespace = {namespace:String}"},
			{"environment", "deployment_environment = {environment:String}"}, {"ecosystem", "ecosystem = {ecosystem:String}"}} {
			if p.Has(c.param) {
				x.Where(c.cond).Param(c.param, p.Get(c.param))
			}
		}
		if v := strings.TrimSpace(p.Get("q")); v != "" {
			x.Where("(positionCaseInsensitiveUTF8(package, {q:String}) > 0 OR positionCaseInsensitiveUTF8(vuln_id, {q:String}) > 0 OR positionCaseInsensitiveUTF8(cve, {q:String}) > 0)").Param("q", v)
		}
	}
	// The counts are of what the other filters leave, so that a severity can be picked from them.
	if sev := p.Get("severity"); sev != "" {
		if !knownSeverity(sev) {
			return badRequest("severity must be one of %s", strings.Join(vuln.Severities, ", "))
		}
		q.Where("severity = {severity:String}").Param("severity", sev)
	}
	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []appVulnJSON{}
	for rows.Next() {
		var f appVulnJSON
		var x vulnPriorityJSON
		var first, last int64
		if err := rows.Scan(&f.Service, &f.Namespace, &f.Environment, &f.Ecosystem, &f.Package, &f.Versions, &f.FixedIn, &f.Hosts, &f.Loaded, &f.VulnID, &f.CVE,
			&f.Severity, &f.Score, &f.Summary, &first, &last, &x.Exploited, &x.since, &x.Ransomware, &x.epssRaw, &x.pctRaw); err != nil {
			return err
		}
		x.finish()
		f.Exploited, f.ExploitedSince, f.Ransomware, f.EPSS, f.EPSSPercentile = x.Exploited, x.ExploitedSince, x.Ransomware, x.EPSS, x.EPSSPercentile
		f.FirstSeen, f.LastSeen = formatMillis(first), formatMillis(last)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	bySeverity := map[string]uint64{}
	for _, sev := range vuln.Severities {
		bySeverity[sev] = 0
	}
	crows, err := sc.Query(r.Context(), counts)
	if err != nil {
		return err
	}
	defer crows.Close()
	for crows.Next() {
		var sev string
		var n uint64
		if err := crows.Scan(&sev, &n); err != nil {
			return err
		}
		bySeverity[sev] = n
	}
	if err := crows.Err(); err != nil {
		return err
	}
	out, more := page(out, l)
	writeJSON(w, http.StatusOK, map[string]any{"findings": out, "severity_counts": bySeverity, "has_more": more})
	return nil
}

var servicePackageList = listSpec{
	columns:  map[string]string{"name": "lower(pname)", "ecosystem": "eco", "hosts": "on_hosts"},
	sort:     "name",
	asc:      map[string]bool{"name": true, "ecosystem": true},
	tiebreak: []string{"eco", "pname"},
	limit:    100,
	maxLimit: 1000,
}

type servicePackageJSON struct {
	Ecosystem string   `json:"ecosystem"`
	Name      string   `json:"name"`
	Versions  []string `json:"versions"`
	Loaded    string   `json:"loaded"`
	Hosts     uint64   `json:"hosts"`
	// Vulnerabilities counts the open findings and Severity is the worst of them, "" without one.
	Vulnerabilities int    `json:"vulnerabilities"`
	Severity        string `json:"severity"`
}

type packageReportJSON struct {
	HostID         string `json:"host_id"`
	Environment    string `json:"environment"`
	Ecosystem      string `json:"ecosystem"`
	ServiceVersion string `json:"service_version"`
	Runtime        string `json:"runtime"`
	ReportedAt     string `json:"reported_at"`
	Packages       uint64 `json:"packages"`
	Truncated      bool   `json:"truncated"`
	// Matched: openlog has advisories for this ecosystem.
	Matched bool `json:"matched"`
}

// servicePackages lists the libraries a service runs with now, over its hosts.
func (s *Server) servicePackages(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	f, err := parseSvcFilter(r)
	if err != nil {
		return err
	}
	l, err := servicePackageList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	ctx := r.Context()
	reports, hosts, err := currentReports(ctx, sc, f)
	if err != nil {
		return err
	}
	out := []servicePackageJSON{}
	if len(reports) > 0 {
		each := f.apply(sc.From(query.ServicePackages).Final().Columns("host_id AS hid", "ecosystem AS eco", "arrayJoin(arrayZip(names, versions, loaded)) AS item")).
			Where("host_id IN {host_ids:Array(String)}").Param("host_ids", hosts)
		q := sc.FromSub(each).Columns("eco", "item.1 AS pname", "arraySort(groupUniqArray(10)(item.2)) AS vers", "max(item.3) AS used", "uniqExact(hid) AS on_hosts").
			GroupBy("eco", "pname").OrderBy(servicePackageList.order(l)...).Limit(l.fetch()).Offset(l.offset)
		if v := strings.TrimSpace(r.URL.Query().Get("q")); v != "" {
			q.Where("positionCaseInsensitiveUTF8(item.1, {q:String}) > 0").Param("q", v)
		}
		rows, err := sc.Query(ctx, q)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p servicePackageJSON
			var used uint8
			if err := rows.Scan(&p.Ecosystem, &p.Name, &p.Versions, &used, &p.Hosts); err != nil {
				return err
			}
			p.Loaded = vuln.Unknown
			if used == 1 {
				p.Loaded = vuln.Yes
			}
			out = append(out, p)
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	out, more := page(out, l)
	if err := addFindingCounts(ctx, sc, f, out); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"service_name": f.name, "packages": out, "has_more": more, "reports": reports})
	return nil
}

// currentReports returns the lists that count, newest first, and their hosts. A host that stopped sending spans while the service went on
// was replaced, and what it ran with no longer matters.
func currentReports(ctx context.Context, sc *query.Scope, f svcFilter) ([]packageReportJSON, []string, error) {
	rows, err := sc.Query(ctx, f.apply(sc.From(query.ServicePackages).Final().Columns("host_id", "deployment_environment", "ecosystem", "service_version", "runtime",
		"reported_at", "length(names) AS n", "truncated")).OrderBy("reported_at DESC", "host_id", "ecosystem").Limit(1000))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	type report struct {
		packageReportJSON
		at time.Time
	}
	var all []report
	for rows.Next() {
		var x report
		if err := rows.Scan(&x.HostID, &x.Environment, &x.Ecosystem, &x.ServiceVersion, &x.Runtime, &x.at, &x.Packages, &x.Truncated); err != nil {
			return nil, nil, err
		}
		all = append(all, x)
	}
	if err := rows.Err(); err != nil || len(all) == 0 {
		return []packageReportJSON{}, nil, err
	}
	seen := map[string]time.Time{}
	var newest time.Time
	hrows, err := sc.Query(ctx, f.apply(sc.From(query.ApmServiceHosts).Columns("host_id", "max(last_seen) AS m_last")).GroupBy("host_id").Limit(100_000))
	if err != nil {
		return nil, nil, err
	}
	defer hrows.Close()
	for hrows.Next() {
		var id string
		var at time.Time
		if err := hrows.Scan(&id, &at); err != nil {
			return nil, nil, err
		}
		seen[id] = at
		if at.After(newest) {
			newest = at
		}
	}
	if err := hrows.Err(); err != nil {
		return nil, nil, err
	}
	out, hosts := []packageReportJSON{}, []string{}
	for _, x := range all {
		last := x.at
		if t := seen[x.HostID]; t.After(last) {
			last = t
		}
		if last.Before(newest.Add(-currentList)) {
			continue
		}
		x.ReportedAt, x.Matched = formatTime(x.at), slices.Contains(apps.Ecosystems, x.Ecosystem)
		out = append(out, x.packageReportJSON)
		if !slices.Contains(hosts, x.HostID) {
			hosts = append(hosts, x.HostID)
		}
	}
	return out, hosts, nil
}

func addFindingCounts(ctx context.Context, sc *query.Scope, f svcFilter, list []servicePackageJSON) error {
	if len(list) == 0 {
		return nil
	}
	names := make([]string, 0, len(list))
	for _, p := range list {
		names = append(names, apps.Name(p.Ecosystem, p.Name))
	}
	rows, err := sc.Query(ctx, f.apply(sc.From(query.ServiceVulnerabilities).Final().Columns("ecosystem", "package", "vuln_id", "any(severity) AS sev")).
		Where("resolved_at = toDateTime(0)").Where("package IN {packages:Array(String)}").Param("packages", names).GroupBy("ecosystem", "package", "vuln_id").Limit(50_000))
	if err != nil {
		return err
	}
	defer rows.Close()
	bySeverity := map[[2]string][]string{}
	for rows.Next() {
		var eco, pkg, id, sev string
		if err := rows.Scan(&eco, &pkg, &id, &sev); err != nil {
			return err
		}
		bySeverity[[2]string{eco, pkg}] = append(bySeverity[[2]string{eco, pkg}], sev)
	}
	for i := range list {
		p := &list[i]
		found := bySeverity[[2]string{p.Ecosystem, apps.Name(p.Ecosystem, p.Name)}]
		if p.Vulnerabilities = len(found); p.Vulnerabilities > 0 {
			p.Severity = slices.MinFunc(found, func(a, b string) int { return cmp.Compare(vuln.SeverityRank(a), vuln.SeverityRank(b)) })
		}
	}
	return rows.Err()
}
