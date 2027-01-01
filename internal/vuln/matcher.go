package vuln

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/store/clickhouse"
)

// The matcher is the leader task that turns the catalog and the inventory into findings: it reads the
// latest inventory snapshot of every host, matches each installed package against the advisories of that
// host's ecosystem, and writes one row per finding.
//
// It reads across tenants, like the APM linker, because it is a background job of the installation rather
// than an API read; every row it writes carries the tenant it belongs to, and everything that reads them
// back goes through the tenant-scoped query layer.

// MatcherOptions configure a Matcher.
type MatcherOptions struct {
	Database string
	Cluster  string
	// Interval is how often hosts are matched again (default 1h): the inventory changes when a package is
	// installed, and the catalog when the feed syncs, so neither is a per-minute affair.
	Interval time.Duration
	// SyncInterval is how often the feed is downloaded (default 12h).
	SyncInterval time.Duration
	// HostsPerBatch is how many hosts are held in memory at once (default 50).
	HostsPerBatch int
	// Exploits is where the KEV and EPSS feeds are stored, and ExploitFeeds downloads them (nil: what is stored is used).
	Exploits     ExploitCatalog
	ExploitFeeds *ExploitFetcher
	// Images is where the images of containers are kept (images.go); nil = they are not looked at.
	Images     ImageStore
	Log        *slog.Logger
	Registerer prometheus.Registerer
	Now        func() time.Time
}

// Matcher runs the feed sync and the matching.
type Matcher struct {
	conn    clickhouse.Conn
	catalog Catalog
	fetcher *Fetcher
	writer  FindingWriter
	o       MatcherOptions

	lastSync time.Time
	// lastExploitSync is the last success per feed: they are small, so a failure is tried again with the next match.
	lastExploitSync map[string]time.Time

	cFindings *prometheus.GaugeVec
	cCoverage *prometheus.GaugeVec
	cRuns     *prometheus.CounterVec
	cDuration prometheus.Histogram
}

// FindingWriter stores the findings of one run.
type FindingWriter interface {
	WriteFindings(ctx context.Context, rows []Finding) error
	// WriteCoverage stores what the run could say about each host.
	WriteCoverage(ctx context.Context, rows []Coverage, at time.Time) error
}

// Finding is one row of host_vulnerabilities.
type Finding struct {
	Match
	FirstSeen  time.Time
	LastSeen   time.Time
	ResolvedAt time.Time
}

// NewMatcher creates a matcher; call Run.
func NewMatcher(conn clickhouse.Conn, catalog Catalog, fetcher *Fetcher, writer FindingWriter, o MatcherOptions) *Matcher {
	if o.Interval <= 0 {
		o.Interval = time.Hour
	}
	if o.SyncInterval <= 0 {
		o.SyncInterval = 12 * time.Hour
	}
	if o.HostsPerBatch <= 0 {
		o.HostsPerBatch = 50
	}
	if o.Database == "" {
		o.Database = "openlog"
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	m := &Matcher{conn: conn, catalog: catalog, fetcher: fetcher, writer: writer, o: o, lastExploitSync: map[string]time.Time{},
		cFindings: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "openlog_vulnerability_findings",
			Help: "Open vulnerability findings of the last match run, by severity."}, []string{"severity"}),
		cCoverage: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "openlog_vulnerability_hosts",
			Help: "Hosts of the last match run by how much of them could be checked."}, []string{"coverage"}),
		cRuns: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_vulnerability_match_runs_total",
			Help: "Vulnerability match runs by outcome."}, []string{"result"}),
		cDuration: prometheus.NewHistogram(prometheus.HistogramOpts{Name: "openlog_vulnerability_match_duration_seconds",
			Help: "Duration of a vulnerability match run.", Buckets: prometheus.DefBuckets}),
	}
	for _, s := range Severities {
		m.cFindings.WithLabelValues(s)
	}
	m.cRuns.WithLabelValues("ok")
	m.cRuns.WithLabelValues("error")
	if o.Registerer != nil {
		o.Registerer.MustRegister(m.cFindings, m.cCoverage, m.cRuns, m.cDuration)
	}
	return m
}

// Run matches every Interval until ctx is done.
func (m *Matcher) Run(ctx context.Context) {
	t := time.NewTicker(m.o.Interval)
	defer t.Stop()
	for {
		m.Once(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// rewriteAfter is how old the last confirmation of an unchanged finding gets before it is written again. A run confirms
// every finding, and a kernel alone can have a thousand; writing them all every hour would store the same thing over and over.
const rewriteAfter = 20 * time.Hour

// Once syncs the feed when it is due and matches every host.
func (m *Matcher) Once(ctx context.Context) {
	if err := m.once(ctx); err != nil && ctx.Err() == nil {
		m.cRuns.WithLabelValues("error").Inc()
		m.o.Log.Warn("the vulnerability match did not complete", "err", err)
	}
}

func (m *Matcher) once(ctx context.Context) error {
	start := m.o.Now()
	hosts, err := m.hosts(ctx)
	if err != nil || len(hosts) == 0 {
		return err
	}
	// Reading or matching the images may fail without taking the hosts with it.
	var (
		images    []Image
		imagesErr error
	)
	releases := slices.Clone(hosts)
	if m.o.Images != nil {
		images, imagesErr = m.images(ctx)
		for i := range images {
			releases = append(releases, Host{Release: images[i].host.Release})
		}
	}
	wanted := Wanted{Releases: HostReleases(releases)}
	if wanted.Kernels, err = m.kernelSources(ctx); err != nil {
		return err
	}
	// The feed is read for the distributions the installation actually runs; a Debian-only installation never pays for
	// Alpine's export.
	if m.fetcher != nil && start.Sub(m.lastSync) >= m.o.SyncInterval {
		m.lastSync = start
		if err := Sync(ctx, m.fetcher, m.catalog, wanted, m.o.Log); err != nil {
			m.o.Log.Warn("the vulnerability feed did not sync completely; matching against what is stored", "err", err)
		}
	}
	// After the advisories: EPSS scores are kept for the CVEs those name.
	m.syncExploits(ctx, start)
	stored, err := m.catalog.Releases(ctx, wanted.Releases)
	if err != nil {
		return err
	}

	now := m.o.Now().UTC()
	t := &tally{severities: map[string]int{}, coverage: map[string]int{}}
	index := &loadedIndex{Index: NewIndex(nil), loaded: map[string]bool{}}
	for i := 0; i < len(hosts); i += m.o.HostsPerBatch {
		if err := m.batch(ctx, hosts[i:min(i+m.o.HostsPerBatch, len(hosts))], stored, index, now, t); err != nil {
			return err
		}
	}
	if err := m.resolveGone(ctx, hosts, now); err != nil {
		return err
	}
	if m.o.Images != nil && imagesErr == nil {
		imagesErr = m.matchImages(ctx, images, stored, index, now)
	}
	if imagesErr != nil {
		return fmt.Errorf("images of containers: %w", imagesErr)
	}
	for _, s := range Severities {
		m.cFindings.WithLabelValues(s).Set(float64(t.severities[s]))
	}
	for _, c := range []string{Covered, Partial, NotCovered} {
		m.cCoverage.WithLabelValues(c).Set(float64(t.coverage[c]))
	}
	m.cRuns.WithLabelValues("ok").Inc()
	m.cDuration.Observe(time.Since(start).Seconds())
	m.o.Log.Info("vulnerability match complete", "hosts", len(hosts), "covered", t.coverage[Covered], "partial", t.coverage[Partial],
		"not_covered", t.coverage[NotCovered], "images", len(images), "findings", t.findings, "written", t.written, "resolved", t.resolved,
		"advisories", index.Size(), "duration", time.Since(start).Round(time.Millisecond))
	return nil
}

type tally struct {
	severities, coverage        map[string]int
	findings, written, resolved int
}

// loadedIndex fetches the advisories of a package when the first host has it.
type loadedIndex struct {
	*Index
	loaded map[string]bool
}

func (x *loadedIndex) load(ctx context.Context, catalog Catalog, hosts []Host) error {
	missing := map[string][]string{}
	for _, h := range hosts {
		if h.Release == "" {
			continue
		}
		for _, name := range h.Names() {
			if key := h.Release + "\x00" + name; !x.loaded[key] {
				x.loaded[key] = true
				missing[h.Release] = append(missing[h.Release], name)
			}
		}
	}
	for release, names := range missing {
		rows, err := catalog.Affected(ctx, release, names)
		if err != nil {
			return fmt.Errorf("read the vulnerability catalog: %w", err)
		}
		x.add(rows)
	}
	return nil
}

// batch matches some hosts and writes what changed.
func (m *Matcher) batch(ctx context.Context, hosts []Host, stored map[string]bool, index *loadedIndex, now time.Time, t *tally) error {
	if err := m.readInventory(ctx, hosts); err != nil {
		return fmt.Errorf("read the inventory: %w", err)
	}
	if err := index.load(ctx, m.catalog, hosts); err != nil {
		return err
	}
	open, err := m.openFindings(ctx, hosts)
	if err != nil {
		return fmt.Errorf("read the open findings: %w", err)
	}
	var found []Finding
	var coverage []Coverage
	keep := map[string]bool{} // hosts whose open findings stay as they are
	for _, h := range hosts {
		c := h.Coverage(stored[h.Release])
		coverage = append(coverage, c)
		t.coverage[c.Status]++
		if c.Reason == ReasonNoPackages || c.Reason == ReasonNoAdvisories {
			// The package list or the catalog is missing this time, and that fixes nothing.
			keep[h.TenantID+"\x00"+h.HostID] = true
			continue
		}
		for _, match := range index.Match(h, now) {
			found = append(found, Finding{Match: match, FirstSeen: now, LastSeen: now})
		}
	}
	m.addExploitation(ctx, found, open)
	var out []Finding
	seen := map[string]bool{}
	for _, f := range found {
		key := findingKey(f.TenantID, f.HostID, f.VulnID, f.Package)
		seen[key] = true
		t.findings++
		t.severities[f.Severity]++
		// A finding that was already open keeps the moment it was first seen: "since when" is the
		// question a person asks about a vulnerability they have not patched yet.
		if prev, ok := open[key]; ok && !prev.FirstSeen.IsZero() {
			f.FirstSeen = prev.FirstSeen
			if now.Sub(prev.LastSeen) < rewriteAfter && f.same(prev) {
				continue
			}
		}
		out = append(out, f)
	}
	// Findings this run did not reproduce are resolved: the package was upgraded or the advisory was withdrawn.
	for key, prev := range open {
		if !seen[key] && !keep[prev.TenantID+"\x00"+prev.HostID] {
			out = append(out, prev.resolve(now))
			t.resolved++
		}
	}
	t.written += len(out)
	if err := m.writer.WriteFindings(ctx, out); err != nil {
		return fmt.Errorf("write the findings: %w", err)
	}
	if err := m.writer.WriteCoverage(ctx, coverage, now); err != nil {
		return fmt.Errorf("write the coverage: %w", err)
	}
	return nil
}

func (f Finding) resolve(now time.Time) Finding {
	f.ResolvedAt, f.LastSeen = now, now
	return f
}

// same reports whether two rows say the same thing about a finding, whenever they were written.
func (f Finding) same(o Finding) bool {
	a, b := f.Match, o.Match
	a.DetectedAt, b.DetectedAt = time.Time{}, time.Time{}
	// Stored as Float32 and as a day.
	near := func(x, y float64) bool { return float32(x) == float32(y) }
	since := a.Exploitation.Exploited != Yes || a.Exploitation.Since.Unix() == b.Exploitation.Since.Unix()
	ok := near(a.Score, b.Score) && near(a.Exploitation.EPSS, b.Exploitation.EPSS) && near(a.Exploitation.Percentile, b.Exploitation.Percentile) && since
	a.Score, b.Score, a.Exploitation.EPSS, b.Exploitation.EPSS = 0, 0, 0, 0
	a.Exploitation.Percentile, b.Exploitation.Percentile = 0, 0
	a.Exploitation.Since, b.Exploitation.Since = time.Time{}, time.Time{}
	return ok && reflect.DeepEqual(a, b)
}

func (m *Matcher) syncExploits(ctx context.Context, now time.Time) {
	if m.o.Exploits == nil {
		return
	}
	for _, source := range []string{SourceKEV, SourceEPSS} {
		if !m.o.ExploitFeeds.Enabled(source) || now.Sub(m.lastExploitSync[source]) < m.o.SyncInterval {
			continue
		}
		if err := m.o.ExploitFeeds.Sync(ctx, source, m.o.Exploits); err != nil {
			m.o.Log.Warn("a vulnerability priority feed did not sync; using what is stored", "source", source, "err", err)
			continue
		}
		m.lastExploitSync[source] = now
	}
}

// addExploitation joins the two feeds to the findings. When they cannot be read, a finding that was already open keeps what
// it had: a database hiccup must not turn "exploited" into "unknown".
func (m *Matcher) addExploitation(ctx context.Context, findings []Finding, open map[string]Finding) {
	var known map[string]Exploitation
	var err error
	if m.o.Exploits != nil {
		seen := map[string]bool{}
		var ids []string
		for _, f := range findings {
			if !seen[f.VulnID] {
				seen[f.VulnID] = true
				ids = append(ids, f.VulnID)
			}
		}
		if known, err = m.o.Exploits.Exploitation(ctx, ids); err != nil {
			m.o.Log.Warn("cannot read the vulnerability priority feeds; keeping what the findings had", "err", err)
		}
	}
	for i := range findings {
		f := &findings[i]
		x, ok := known[f.VulnID]
		if !ok && err != nil {
			x, ok = open[findingKey(f.TenantID, f.HostID, f.VulnID, f.Package)].Exploitation, true
		}
		if !ok || x.Exploited == "" {
			x = Exploitation{Exploited: Unknown, EPSS: -1, Percentile: -1}
		}
		f.Exploitation = x
	}
}

func findingKey(tenant, host, vulnID, pkg string) string {
	return tenant + "\x00" + host + "\x00" + vulnID + "\x00" + pkg
}

// hosts lists every host with an inventory, with what it says about its operating system. Its packages are read later, a
// batch of hosts at a time.
func (m *Matcher) hosts(ctx context.Context) ([]Host, error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT s.tenant_id, s.host_id, any(i.data)
		FROM (
			SELECT tenant_id, host_id, argMax(snapshot_id, snapshot_time) AS snapshot_id
			FROM %[1]s.inventory_snapshots GROUP BY tenant_id, host_id
		) s GLOBAL LEFT JOIN (
			SELECT tenant_id, host_id, snapshot_id, data FROM %[1]s.inventory_items WHERE category = 'os'
		) i ON i.tenant_id = s.tenant_id AND i.host_id = s.host_id AND i.snapshot_id = s.snapshot_id
		GROUP BY s.tenant_id, s.host_id ORDER BY s.tenant_id, s.host_id`, m.o.Database))
	if err != nil {
		return nil, fmt.Errorf("read the hosts: %w", err)
	}
	defer rows.Close()
	names, err := m.hostNames(ctx)
	if err != nil {
		// A missing name is cosmetic; the finding is still about a host id.
		names = map[string]string{}
	}
	var out []Host
	for rows.Next() {
		var h Host
		var data string
		if err := rows.Scan(&h.TenantID, &h.HostID, &data); err != nil {
			return nil, err
		}
		h.HostName = names[h.TenantID+"\x00"+h.HostID]
		var os osItem
		_ = json.Unmarshal([]byte(data), &os)
		h.OSID, h.OSVersion, h.OSName, h.facts.kernel, h.packageLists = os.ID, os.VersionID, os.PrettyName, os.Kernel, os.PackageLists
		if h.OSName == "" {
			h.OSName = strings.TrimSpace(os.Name + " " + os.VersionID)
		}
		h.Release, h.Reason = ReleaseFor(os.ID, os.VersionID)
		out = append(out, h)
	}
	return out, rows.Err()
}

// osItem is the inventory's operating system item (agents/infra/internal/inventory).
type osItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	VersionID  string `json:"version_id"`
	PrettyName string `json:"pretty_name"`
	Kernel     string `json:"kernel_release"`
	// PackageLists is missing from an agent older than D-182, and from a host whose lists could not be read.
	PackageLists bool `json:"package_lists"`
}

// HostReleases returns the distinct releases of the hosts, which is what the catalog has to have.
func HostReleases(hosts []Host) []string {
	out := []string{}
	for _, h := range hosts {
		if h.Release != "" && !slices.Contains(out, h.Release) {
			out = append(out, h.Release)
		}
	}
	slices.Sort(out)
	return out
}

// kernelSources lists the kernel sources any host has.
func (m *Matcher) kernelSources(ctx context.Context) ([]string, error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT DISTINCT JSONExtractString(data, 'source') AS source FROM %s.inventory_items
		WHERE category = 'package' AND startsWith(item_key, 'dpkg:linux-') AND source != ''`, m.o.Database))
	if err != nil {
		return nil, fmt.Errorf("read the kernels: %w", err)
	}
	defer rows.Close()
	out := []string{"linux"}
	for rows.Next() {
		var source string
		if err := rows.Scan(&source); err != nil {
			return nil, err
		}
		if source = kernelSource(source); !slices.Contains(out, source) {
			out = append(out, source)
		}
	}
	slices.Sort(out)
	return out, rows.Err()
}

// hostParams selects a batch of hosts. The two lists select a rectangle, which can hold a host of another batch when two
// tenants use the same host id, so the reader checks the pair as well.
func hostParams(hosts []Host) (map[string]int, ch.Parameters) {
	at := make(map[string]int, len(hosts))
	var tenants, ids []string
	for i, h := range hosts {
		at[h.TenantID+"\x00"+h.HostID] = i
		if !slices.Contains(tenants, h.TenantID) {
			tenants = append(tenants, h.TenantID)
		}
		ids = append(ids, h.HostID)
	}
	return at, ch.Parameters{"tenants": stringArray(tenants), "hosts": stringArray(ids)}
}

const hostWhere = `tenant_id IN {tenants:Array(String)} AND host_id IN {hosts:Array(String)}`

// stringArray renders an Array(String) query parameter.
func stringArray(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
	}
	return "[" + strings.Join(quoted, ",") + "]"
}

// readInventory fills in the installed packages of the hosts, and what runs and listens on them.
func (m *Matcher) readInventory(ctx context.Context, hosts []Host) error {
	at, params := hostParams(hosts)
	rows, err := m.conn.Query(ch.Context(ctx, ch.WithParameters(params)), fmt.Sprintf(`SELECT i.tenant_id, i.host_id, i.category, any(i.data)
		FROM %[1]s.inventory_items i
		GLOBAL INNER JOIN (
			SELECT tenant_id, host_id, argMax(snapshot_id, snapshot_time) AS snapshot_id
			FROM %[1]s.inventory_snapshots WHERE %[2]s GROUP BY tenant_id, host_id
		) s ON s.tenant_id = i.tenant_id AND s.host_id = i.host_id AND s.snapshot_id = i.snapshot_id
		WHERE i.%[3]s AND i.category IN ('package', 'process', 'listening_port', 'discovered_service')
		GROUP BY i.tenant_id, i.host_id, i.category, i.item_key ORDER BY i.tenant_id, i.host_id, i.category, i.item_key`,
		m.o.Database, hostWhere, strings.Replace(hostWhere, "AND host_id", "AND i.host_id", 1)))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var tenantID, hostID, category, data string
		if err := rows.Scan(&tenantID, &hostID, &category, &data); err != nil {
			return err
		}
		i, ok := at[tenantID+"\x00"+hostID]
		if !ok {
			continue
		}
		if category != "package" {
			hosts[i].facts.add(category, data)
			continue
		}
		var p InstalledPackage
		if json.Unmarshal([]byte(data), &p) == nil && p.Name != "" {
			hosts[i].Packages = append(hosts[i].Packages, p)
		}
	}
	return rows.Err()
}

func (m *Matcher) hostNames(ctx context.Context) (map[string]string, error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT tenant_id, host_id, argMax(host_name, last_seen)
		FROM %s.hosts GROUP BY tenant_id, host_id LIMIT %d`, m.o.Database, maxHostRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var tenantID, hostID, name string
		if err := rows.Scan(&tenantID, &hostID, &name); err != nil {
			return nil, err
		}
		out[tenantID+"\x00"+hostID] = name
	}
	return out, rows.Err()
}

const maxHostRows = 500_000

// resolveGone closes the findings of hosts that no longer have an inventory.
func (m *Matcher) resolveGone(ctx context.Context, hosts []Host, now time.Time) error {
	present := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		present[h.TenantID+"\x00"+h.HostID] = true
	}
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT DISTINCT tenant_id, host_id FROM %s.host_vulnerabilities FINAL
		WHERE resolved_at = toDateTime(0)`, m.o.Database))
	if err != nil {
		return err
	}
	defer rows.Close()
	var gone []Host
	for rows.Next() {
		var h Host
		if err := rows.Scan(&h.TenantID, &h.HostID); err != nil {
			return err
		}
		if !present[h.TenantID+"\x00"+h.HostID] {
			gone = append(gone, h)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := 0; i < len(gone); i += m.o.HostsPerBatch {
		open, err := m.openFindings(ctx, gone[i:min(i+m.o.HostsPerBatch, len(gone))])
		if err != nil {
			return err
		}
		var out []Finding
		for _, f := range open {
			out = append(out, f.resolve(now))
		}
		if err := m.writer.WriteFindings(ctx, out); err != nil {
			return err
		}
	}
	return nil
}

// openFindings reads the findings of some hosts that are still open, so a run can keep their first-seen time and resolve
// the ones it no longer reproduces.
func (m *Matcher) openFindings(ctx context.Context, hosts []Host) (map[string]Finding, error) {
	at, params := hostParams(hosts)
	rows, err := m.conn.Query(ch.Context(ctx, ch.WithParameters(params)), fmt.Sprintf(`SELECT tenant_id, host_id, host_name, vuln_id, cve, severity,
		score, ecosystem, package, packages, version, fixed_in, fix_state, subscription, subscription_fix, fix_installed, fix_blocked, offered, summary, first_seen, last_seen,
		exploited, exploited_since, ransomware, epss, epss_percentile, running, exposed, evidence
		FROM %s.host_vulnerabilities FINAL
		WHERE resolved_at = toDateTime(0) AND %s`, m.o.Database, hostWhere))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Finding{}
	for rows.Next() {
		var f Finding
		var score, epss, percentile float32
		x, e := &f.Exploitation, &f.Exposure
		if err := rows.Scan(&f.TenantID, &f.HostID, &f.HostName, &f.VulnID, &f.CVE, &f.Severity, &score,
			&f.Ecosystem, &f.Package, &f.Packages, &f.Version, &f.FixedIn, &f.FixState, &f.Subscription, &f.SubscriptionFix, &f.FixInstalled, &f.Blocked, &f.Offered, &f.Summary,
			&f.FirstSeen, &f.LastSeen,
			&x.Exploited, &x.Since, &x.Ransomware, &epss, &percentile, &e.Running, &e.Exposed, &e.Evidence); err != nil {
			return nil, err
		}
		if len(f.Blocked) == 0 {
			f.Blocked = nil // as the matcher leaves it, or every run would write the row again
		}
		f.Score, x.EPSS, x.Percentile = float64(score), float64(epss), float64(percentile)
		if _, ok := at[f.TenantID+"\x00"+f.HostID]; !ok {
			continue
		}
		out[findingKey(f.TenantID, f.HostID, f.VulnID, f.Package)] = f
	}
	return out, rows.Err()
}
