package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/vuln"
)

// Vulnerabilities (docs/contracts/api.md "Vulnerabilities", D-142). The findings are per host and therefore
// tenant data, read through the tenant-scoped query layer like every other telemetry read; the advisories
// they name come from a catalog that is shared by the whole installation, because OSV is public data.
//
// Reads only: a finding is produced by the matcher, not by a person. What a person does about it happens on
// the host.

// maxVulnRows bounds a listing.
const maxVulnRows = 1000

// priorityOf is the order in which to fix findings (D-159), smallest first: is it exploited in the wild, does the package run
// here, can the network reach it, how severe is it. Each question outweighs all after it, because severity rates what could
// happen on any machine and the first three say whether it can happen on this one. "Unknown" sorts between yes and no: above
// what is known to be harmless, below what is known not to be. The EPSS score decides between findings that are equal so far.
func priorityOf(exploited, running, exposed, severity, epss string) string {
	answer := func(col string) string { return "multiIf(" + col + " = 'yes', 0, " + col + " = 'no', 2, 1)" }
	return answer(exploited) + " * 1000 + " + answer(running) + " * 100 + " + answer(exposed) + " * 10 + " +
		"multiIf(" + severity + " = 'critical', 0, " + severity + " = 'high', 1, " + severity + " = 'medium', 2, " + severity + " = 'low', 3, 4)" +
		" + 0.9 * (1 - greatest(" + epss + ", 0))"
}

// worst is the answer for an advisory over all of its findings: yes when any says so, and no only when all do.
func worst(col string) string {
	return "multiIf(countIf(" + col + " = 'yes') > 0, 'yes', countIf(" + col + " = 'no') = count(), 'no', 'unknown')"
}

const severityOrder = "multiIf(severity = 'critical', 0, severity = 'high', 1, severity = 'medium', 2, severity = 'low', 3, 4)"

// vulnerabilitiesList starts with what to fix first, by the finding that is worst off, and then the advisory that affects the most
// hosts: the order a person works down.
var vulnerabilitiesList = listSpec{
	columns: map[string]string{
		"severity": "multiIf(sev = 'critical', 0, sev = 'high', 1, sev = 'medium', 2, sev = 'low', 3, 4)",
		"priority": "prio",
		"epss":     "ep",
		"score":    "sc",
		"hosts":    "host_count",
		"advisory": "id",
	},
	sort:     "priority",
	asc:      map[string]bool{"priority": true, "severity": true, "advisory": true},
	tiebreak: []string{"host_count DESC", "id"},
	limit:    maxVulnRows,
	maxLimit: maxVulnRows,
}

// vulnFindingsList starts with what to fix first and then goes by package, which is why its tiebreak begins there.
// The rest of the tiebreak is the table's sorting key, on which a finding is unique.
var vulnFindingsList = listSpec{
	columns: map[string]string{
		"severity":  "multiIf(sev = 'critical', 0, sev = 'high', 1, sev = 'medium', 2, sev = 'low', 3, 4)",
		"priority":  priorityOf("expl", "run", "expo", "sev", "ep"),
		"epss":      "ep",
		"score":     "sc",
		"advisory":  "vid",
		"package":   "pkg",
		"host":      "if(hname = '', hid, hname)",
		"version":   "ver",
		"ecosystem": "eco",
	},
	sort:     "priority",
	asc:      map[string]bool{"priority": true, "severity": true, "advisory": true, "package": true, "host": true, "version": true, "ecosystem": true},
	tiebreak: []string{"pkg", "vid", "hid"},
	limit:    maxVulnRows,
	maxLimit: maxVulnRows,
}

// vulnAdvisoryJSON is about the advisory and not about a row. It can't come from the first finding of the answer, since that depends on
// the sort and there is no first finding past the last page.
type vulnAdvisoryJSON struct {
	CVE        string  `json:"cve"`
	Severity   string  `json:"severity"`
	Score      float64 `json:"score"`
	Summary    string  `json:"summary"`
	Findings   uint64  `json:"findings"`
	WithoutFix uint64  `json:"without_fix"`
	// NeedsSubscription counts the findings whose fix is for subscribers only. They are not among WithoutFix.
	NeedsSubscription uint64 `json:"needs_subscription"`
	vulnPriorityJSON
}

// vulnPriorityJSON is what decides how soon to fix something. The three answers are yes, no or unknown.
type vulnPriorityJSON struct {
	Exploited string `json:"exploited"`
	// ExploitedSince is the day CISA listed it, null unless exploited.
	ExploitedSince *string `json:"exploited_since"`
	Ransomware     bool    `json:"ransomware"`
	// EPSS and its percentile are null without a score, which is not a score of 0.
	EPSS           *float64 `json:"epss"`
	EPSSPercentile *float64 `json:"epss_percentile"`
	Running        string   `json:"running"`
	Exposed        string   `json:"exposed"`

	since           time.Time
	epssRaw, pctRaw float64
}

// dest are the scan targets of priorityColumns.
func (p *vulnPriorityJSON) dest() []any {
	return []any{&p.Exploited, &p.since, &p.Ransomware, &p.epssRaw, &p.pctRaw, &p.Running, &p.Exposed}
}

func (p *vulnPriorityJSON) finish() {
	if p.Exploited == vuln.Yes && p.since.Unix() > 0 {
		day := p.since.Format(time.DateOnly)
		p.ExploitedSince = &day
	}
	if p.epssRaw >= 0 {
		p.EPSS, p.EPSSPercentile = &p.epssRaw, &p.pctRaw
	}
}

// advisoryPriorityColumns aggregate the priority of an advisory's findings.
var advisoryPriorityColumns = []string{worst("exploited") + " AS expl", "max(exploited_since) AS since", "max(ransomware) AS ransom",
	"toFloat64(max(epss)) AS ep", "toFloat64(max(epss_percentile)) AS epp", worst("running") + " AS run", worst("exposed") + " AS expo"}

// SetVulnerabilities enables /api/v1/vulnerabilities/* with the catalog behind them. Must be called before Run.
func (s *Server) SetVulnerabilities(catalog vuln.Catalog) {
	s.vulnCatalog = catalog
	s.srv.Handler = s.Handler()
}

func (s *Server) vulnRoutes(mux *http.ServeMux) {
	route := func(pattern string, h handlerFunc) { mux.Handle(pattern, s.wrap(pattern, h)) }
	route("GET /api/v1/vulnerabilities", s.listVulnerabilities)
	route("GET /api/v1/vulnerabilities/work", s.vulnerabilityWork)
	route("GET /api/v1/vulnerabilities/work/{id}", s.vulnerabilityWorkItem)
	route("GET /api/v1/vulnerabilities/{id}", s.getVulnerability)
	route("GET /api/v1/hosts/{host_id}/vulnerabilities", s.hostVulnerabilities)
	if s.vulnCatalog != nil {
		route("GET /api/v1/vulnerabilities/catalog/status", s.vulnerabilityCatalogStatus)
	}
}

type vulnGroupJSON struct {
	VulnID    string   `json:"vuln_id"`
	CVE       string   `json:"cve"`
	Severity  string   `json:"severity"`
	Score     float64  `json:"score"`
	Summary   string   `json:"summary"`
	Hosts     uint64   `json:"hosts"`
	Packages  []string `json:"packages"`
	FirstSeen string   `json:"first_seen"`
	LastSeen  string   `json:"last_seen"`
	// RunningHosts and ExposedHosts count the hosts whose answer is yes.
	RunningHosts uint64 `json:"running_hosts"`
	ExposedHosts uint64 `json:"exposed_hosts"`
	vulnPriorityJSON
}

type vulnFindingJSON struct {
	HostID    string  `json:"host_id"`
	HostName  string  `json:"host_name"`
	VulnID    string  `json:"vuln_id"`
	CVE       string  `json:"cve"`
	Severity  string  `json:"severity"`
	Score     float64 `json:"score"`
	Ecosystem string  `json:"ecosystem"`
	Package   string  `json:"package"`
	// Packages are the installed ones built from the source package.
	Packages []string `json:"packages"`
	Version  string   `json:"version"`
	FixedIn  string   `json:"fixed_in"`
	// FixState is available, subscription, wont_fix or none; '' on a row of an older matcher.
	FixState        string `json:"fix_state"`
	Subscription    string `json:"subscription"`
	SubscriptionFix string `json:"subscription_fix"`
	// Blocked is why the host cannot just install fixed_in (vuln.BlockedReasons), "" when nothing is known to be in the way, and
	// Offered the newest version its repositories have.
	Blocked   string `json:"blocked"`
	Offered   string `json:"offered"`
	Summary   string `json:"summary"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
	// Evidence is what running and exposed rest on: the executable and the address it listens on, or the kernel.
	Evidence string `json:"evidence"`
	vulnPriorityJSON
}

// coverageJSON says how much of a host could be checked. A list with nothing in it means something only next to this.
type coverageJSON struct {
	Status   string `json:"status"`
	Reason   string `json:"reason"`
	Release  string `json:"release"`
	OSName   string `json:"os_name"`
	Packages uint32 `json:"packages"`
	// CheckedAt is null when it was not checked.
	CheckedAt *string `json:"checked_at"`
	// FixedOnly: the feed of this release has no flaws without a fix, so none are listed.
	FixedOnly bool `json:"fixed_only"`
}

// hostCoverage reads it for one host. One that no match run has seen yet is not covered either.
func (s *Server) hostCoverage(r *http.Request, sc *query.Scope, hostID string) (*coverageJSON, error) {
	rows, err := sc.Query(r.Context(), sc.From(query.HostVulnerabilityCoverage).Final().
		Columns("status", "reason", "release", "os_name", "packages", "checked_at").
		Where("host_id = {host_id:String}").Param("host_id", hostID).Limit(1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return &coverageJSON{Status: vuln.NotCovered, Reason: "not_checked"}, rows.Err()
	}
	var c coverageJSON
	var at time.Time
	if err := rows.Scan(&c.Status, &c.Reason, &c.Release, &c.OSName, &c.Packages, &at); err != nil {
		return nil, err
	}
	checked := formatTime(at)
	c.CheckedAt, c.FixedOnly = &checked, vuln.FixedOnly(c.Release)
	return &c, rows.Err()
}

// coverageGroupJSON is the hosts that are not covered in full for the same reason.
type coverageGroupJSON struct {
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Release string `json:"release"`
	OSName  string `json:"os_name"`
	Hosts   uint64 `json:"hosts"`
}

type coverageSummaryJSON struct {
	Covered    uint64              `json:"covered"`
	Partial    uint64              `json:"partial"`
	NotCovered uint64              `json:"not_covered"`
	Gaps       []coverageGroupJSON `json:"gaps"`
}

// maxCoverageGaps bounds the reasons listed; the counts are of all hosts.
const maxCoverageGaps = 20

func (s *Server) coverageSummary(r *http.Request, sc *query.Scope) (coverageSummaryJSON, error) {
	out := coverageSummaryJSON{Gaps: []coverageGroupJSON{}}
	rows, err := sc.Query(r.Context(), sc.From(query.HostVulnerabilityCoverage).Final().
		Columns("status", "reason", "release", "os_name", "count() AS n").
		GroupBy("status", "reason", "release", "os_name").OrderBy("status = 'partial'", "n DESC", "os_name", "release", "reason").Limit(10000))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var g coverageGroupJSON
		if err := rows.Scan(&g.Status, &g.Reason, &g.Release, &g.OSName, &g.Hosts); err != nil {
			return out, err
		}
		switch g.Status {
		case vuln.Covered:
			out.Covered += g.Hosts
			continue
		case vuln.Partial:
			out.Partial += g.Hosts
		default:
			out.NotCovered += g.Hosts
		}
		if len(out.Gaps) < maxCoverageGaps {
			out.Gaps = append(out.Gaps, g)
		}
	}
	return out, rows.Err()
}

// listVulnerabilities groups the open findings by advisory: the question a person starts with is "what is
// wrong with my fleet", not "what is wrong with host 7".
func (s *Server) listVulnerabilities(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	l, err := vulnerabilitiesList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := sc.From(query.HostVulnerabilities).Final().Columns(
		"vuln_id AS id",
		"any(cve) AS cve_id",
		"any(severity) AS sev",
		"toFloat64(max(score)) AS sc",
		"any(summary) AS sum",
		// Not `AS hosts`: the query layer refuses any fragment containing a table name, and `hosts` is one.
		"uniqExact(host_id) AS host_count",
		"arraySlice(arraySort(groupUniqArray(package)), 1, 20) AS pkgs",
		"toInt64(toUnixTimestamp64Milli(min(first_seen))) AS first_ms",
		"toInt64(toUnixTimestamp64Milli(max(last_seen))) AS last_ms",
		"uniqExactIf(host_id, running = 'yes') AS run_hosts",
		"uniqExactIf(host_id, exposed = 'yes') AS expo_hosts",
		"min("+priorityOf("exploited", "running", "exposed", "severity", "epss")+") AS prio",
	).Columns(advisoryPriorityColumns...).Where("resolved_at = toDateTime(0)").GroupBy("vuln_id").OrderBy(vulnerabilitiesList.order(l)...).Limit(l.fetch()).Offset(l.offset)
	// The counters are of the whole list, so they are their own statement: the rows below are one page of it.
	cq := sc.From(query.HostVulnerabilities).Final().Columns("severity", "uniqExact(vuln_id) AS n").Where("resolved_at = toDateTime(0)").GroupBy("severity")
	if sev := r.URL.Query().Get("severity"); sev != "" {
		if !knownSeverity(sev) {
			return &apiError{http.StatusBadRequest, "invalid_argument", "severity must be one of " + strings.Join(vuln.Severities, ", ")}
		}
		q.Where("severity = {severity:String}").Param("severity", sev)
		cq.Where("severity = {severity:String}").Param("severity", sev)
	}
	if hostID := r.URL.Query().Get("host_id"); hostID != "" {
		q.Where("host_id = {host_id:String}").Param("host_id", hostID)
		cq.Where("host_id = {host_id:String}").Param("host_id", hostID)
	}

	if text := strings.TrimSpace(r.URL.Query().Get("q")); text != "" {
		const match = "(positionCaseInsensitiveUTF8(package, {q:String}) > 0 OR positionCaseInsensitiveUTF8(vuln_id, {q:String}) > 0 OR positionCaseInsensitiveUTF8(cve, {q:String}) > 0)"
		q.Where(match).Param("q", text)
		cq.Where(match).Param("q", text)
	}

	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []vulnGroupJSON{}
	for rows.Next() {
		var (
			g               vulnGroupJSON
			pkgs            []string
			firstMs, lastMs int64
			hosts           uint64
			prio            float64
		)
		if err := rows.Scan(append([]any{&g.VulnID, &g.CVE, &g.Severity, &g.Score, &g.Summary, &hosts, &pkgs, &firstMs, &lastMs,
			&g.RunningHosts, &g.ExposedHosts, &prio}, g.dest()...)...); err != nil {
			return err
		}
		g.finish()
		g.Hosts, g.Packages = hosts, pkgs
		if g.Packages == nil {
			g.Packages = []string{}
		}
		g.FirstSeen, g.LastSeen = formatMillis(firstMs), formatMillis(lastMs)
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	severities := map[string]uint64{}
	for _, sev := range vuln.Severities {
		severities[sev] = 0
	}
	countRows, err := sc.Query(r.Context(), cq)
	if err != nil {
		return err
	}
	defer countRows.Close()
	for countRows.Next() {
		var (
			sev string
			n   uint64
		)
		if err := countRows.Scan(&sev, &n); err != nil {
			return err
		}
		if _, known := severities[sev]; known {
			severities[sev] = n
		}
	}
	if err := countRows.Err(); err != nil {
		return err
	}
	coverage, err := s.coverageSummary(r, sc)
	if err != nil {
		return err
	}
	out, more := page(out, l)
	writeJSON(w, http.StatusOK, map[string]any{"vulnerabilities": out, "severity_counts": severities, "coverage": coverage, "has_more": more})
	return nil
}

// getVulnerability lists the hosts one advisory was found on.
func (s *Server) getVulnerability(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	id := r.PathValue("id")
	if id == "" {
		return &apiError{http.StatusBadRequest, "invalid_argument", "the advisory id is required"}
	}
	l, err := vulnFindingsList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	// Whether the advisory exists is asked of the advisory, because a page past the end is empty too, and that is not "not found".
	advisory, err := s.vulnAdvisory(r, sc, id)
	if err != nil {
		return err
	}
	if advisory == nil {
		return notFound("no open finding for this advisory")
	}
	findings, more, err := s.vulnFindings(r, sc, "vuln_id = {vuln_id:String}", "vuln_id", id, l)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"vuln_id": id, "findings": findings, "advisory": advisory, "has_more": more})
	return nil
}

// vulnAdvisory sums up one advisory over all of its open findings, or answers nil when it has none. Hosts can disagree on a severity after
// a feed update, and the worst of them is the one to show, as the first row of the default order was.
func (s *Server) vulnAdvisory(r *http.Request, sc *query.Scope, id string) (*vulnAdvisoryJSON, error) {
	q := sc.From(query.HostVulnerabilities).Final().Columns(
		"any(cve) AS cve_id",
		"argMin(severity, "+severityOrder+") AS sev",
		"toFloat64(max(score)) AS sc",
		"any(summary) AS sum",
		"count() AS n",
		"countIf(fixed_in = '' AND fix_state != 'subscription') AS unfixed",
		"countIf(fix_state = 'subscription') AS subscribers",
	).Columns(advisoryPriorityColumns...).Where("resolved_at = toDateTime(0)").Where("vuln_id = {vuln_id:String}").Param("vuln_id", id)
	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var a vulnAdvisoryJSON
	if rows.Next() {
		if err := rows.Scan(append([]any{&a.CVE, &a.Severity, &a.Score, &a.Summary, &a.Findings, &a.WithoutFix, &a.NeedsSubscription}, a.dest()...)...); err != nil {
			return nil, err
		}
		a.finish()
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// An aggregate with no GROUP BY answers one row even over nothing, so the row alone proves nothing.
	if a.Findings == 0 {
		return nil, nil
	}
	return &a, nil
}

// hostVulnerabilities lists the open findings of one host, which is what the host's own screen shows.
func (s *Server) hostVulnerabilities(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	hostID := r.PathValue("host_id")
	if err := requireHost(r, sc, hostID); err != nil {
		return err
	}
	l, err := vulnFindingsList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	findings, more, err := s.vulnFindings(r, sc, "host_id = {host_id:String}", "host_id", hostID, l)
	if err != nil {
		return err
	}
	coverage, err := s.hostCoverage(r, sc, hostID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"host_id": hostID, "findings": findings, "coverage": coverage, "has_more": more})
	return nil
}

func (s *Server) vulnFindings(r *http.Request, sc *query.Scope, where, param, value string, l listRequest) ([]vulnFindingJSON, bool, error) {
	q := sc.From(query.HostVulnerabilities).Final().Columns(
		"host_id AS hid", "host_name AS hname", "vuln_id AS vid", "cve AS cve_id", "severity AS sev",
		"toFloat64(score) AS sc", "ecosystem AS eco", "package AS pkg", "packages AS pkgs", "version AS ver",
		"fixed_in AS fixed", "fix_state AS fstate", "subscription AS subs", "subscription_fix AS subsfix", "fix_blocked AS fblocked", "offered AS offer", "summary AS sum",
		"toInt64(toUnixTimestamp64Milli(first_seen)) AS first_ms",
		"toInt64(toUnixTimestamp64Milli(last_seen)) AS last_ms", "evidence AS evid",
		"exploited AS expl", "exploited_since AS since", "ransomware AS ransom", "toFloat64(epss) AS ep", "toFloat64(epss_percentile) AS epp",
		"running AS run", "exposed AS expo",
	).Where("resolved_at = toDateTime(0)").Where(where).Param(param, value).
		OrderBy(vulnFindingsList.order(l)...).Limit(l.fetch()).Offset(l.offset)
	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := []vulnFindingJSON{}
	for rows.Next() {
		var f vulnFindingJSON
		var firstMs, lastMs int64
		var blocked map[string]string
		if err := rows.Scan(append([]any{&f.HostID, &f.HostName, &f.VulnID, &f.CVE, &f.Severity, &f.Score, &f.Ecosystem,
			&f.Package, &f.Packages, &f.Version, &f.FixedIn, &f.FixState, &f.Subscription, &f.SubscriptionFix, &blocked, &f.Offered, &f.Summary, &firstMs, &lastMs, &f.Evidence}, f.dest()...)...); err != nil {
			return nil, false, err
		}
		f.finish()
		if len(f.Packages) == 0 { // a row of an older matcher, which named the installed package itself
			f.Packages = []string{f.Package}
		}
		f.Blocked = vuln.BlockedBy(blocked, f.Packages)
		f.FirstSeen, f.LastSeen = formatMillis(firstMs), formatMillis(lastMs)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	out, more := page(out, l)
	return out, more, nil
}

// vulnerabilityCatalogStatus says how fresh the catalog is, so "no findings" can be told from "the feed
// never synced" — the difference between a clean fleet and a broken feature.
func (s *Server) vulnerabilityCatalogStatus(w http.ResponseWriter, r *http.Request, _ *query.Scope) error {
	noStore(w)
	stats, err := s.vulnCatalog.Stats(r.Context())
	if err != nil {
		return err
	}
	syncs, err := s.vulnCatalog.SyncStatus(r.Context())
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(syncs))
	feeds := []map[string]any{}
	for _, st := range syncs {
		// The priority feeds are not advisories and have no ecosystem, so they are a list of their own.
		if st.Source == vuln.SourceKEV || st.Source == vuln.SourceEPSS {
			feed := map[string]any{"source": st.Source, "synced_at": formatTime(st.SyncedAt), "succeeded_at": nil, "count": st.Count, "error": st.Error}
			if st.SucceededAt != nil {
				feed["succeeded_at"] = formatTime(*st.SucceededAt)
			}
			feeds = append(feeds, feed)
			continue
		}
		out = append(out, map[string]any{"source": st.Source, "ecosystem": st.Ecosystem,
			"synced_at": formatTime(st.SyncedAt), "count": st.Count, "error": st.Error})
	}
	body := map[string]any{"vulnerabilities": stats.Vulnerabilities, "affected_ranges": stats.AffectedRanges,
		"ecosystems": stats.Ecosystems, "last_synced_at": nil, "sources": out, "feeds": feeds}
	if stats.LastSyncedAt != nil {
		body["last_synced_at"] = formatTime(*stats.LastSyncedAt)
	}
	writeJSON(w, http.StatusOK, body)
	return nil
}

func knownSeverity(s string) bool {
	for _, v := range vuln.Severities {
		if v == s {
			return true
		}
	}
	return false
}
