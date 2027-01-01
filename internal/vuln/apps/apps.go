// Package apps matches the libraries an application runs with against OSV (D-164, docs/contracts/apm.md §14): npm, Go, PyPI and Packagist
// packages that the language agents report when a process starts (service_packages). It is the counterpart of internal/vuln, which does
// the packages of the operating system, and shares its catalog, its feeds of exploited flaws and its severities.
//
// The differences are why it is a package of its own: a finding is about a service and not about a host, versions follow the rules of
// each language, and the exports are too large to keep (feed.go).
package apps

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unique"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/vuln"
)

// Ecosystems that are matched. Agents may report others (processor.appEcosystems); their lists are stored and shown.
var Ecosystems = []string{EcosystemNPM, EcosystemGo, EcosystemPyPI, EcosystemPackagist}

const (
	// currentFor is how long after a host last sent a span of the service its list still counts, compared with the service's own last
	// span. A deployment that replaces containers leaves lists of hosts behind that will never send another one.
	currentFor = 24 * time.Hour
	// newNamesAfter is how soon an export is read again because an application uses a library nobody used before.
	newNamesAfter = 6 * time.Hour
	maxLists      = 200_000
	maxFindings   = 2_000_000
	// maxEntries bounds the libraries of one organization over all its lists, so that nobody who can send telemetry fills the memory of
	// the api that serves everybody. 2000 processes with 1000 libraries each fit.
	maxEntries = 2_000_000
)

// Service identifies an application.
type Service struct{ Tenant, Name, Namespace, Environment string }

// List is the libraries of a service on one host.
type List struct {
	Service
	HostID    string
	Ecosystem string
	Names     []string
	Versions  []string
	Loaded    []uint8
}

// Finding is one row of service_vulnerabilities.
type Finding struct {
	Service
	Ecosystem string
	Package   string
	VulnID    string
	CVE       string
	Severity  string
	Score     float64
	Summary   string
	Versions  []string
	FixedIn   string
	Hosts     uint32
	Loaded    string // vuln.Yes or vuln.Unknown
	vuln.Exploitation
	FirstSeen, LastSeen, ResolvedAt time.Time
}

type findingKey struct {
	Service
	ecosystem, pkg, vulnID string
}

func (f *Finding) key() findingKey { return findingKey{f.Service, f.Ecosystem, f.Package, f.VulnID} }

// Inserter writes rows to the shard of their key (clickhouse.ShardedWriter).
type Inserter interface {
	Insert(ctx context.Context, table string, keyColumns, columns []string, token string, rows [][]any) error
}

// Options configure a Matcher.
type Options struct {
	Database     string
	Interval     time.Duration
	SyncInterval time.Duration
	// Feed downloads the exports; nil: what is stored is used.
	Feed       *Feed
	Log        *slog.Logger
	Registerer prometheus.Registerer
	Now        func() time.Time
}

// Matcher is the leader task.
type Matcher struct {
	conn    clickhouse.Conn
	catalog Catalog
	ins     Inserter
	o       Options
	tried   map[string]time.Time // the last attempt per ecosystem, so that a feed that is down is not asked every round

	maxEntries int // replaceable in tests

	gFindings *prometheus.GaugeVec
	cRuns     *prometheus.CounterVec
}

// NewMatcher creates a matcher; call Run.
func NewMatcher(conn clickhouse.Conn, catalog Catalog, ins Inserter, o Options) *Matcher {
	if o.Interval <= 0 {
		o.Interval = time.Hour
	}
	if o.SyncInterval <= 0 {
		o.SyncInterval = 12 * time.Hour
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	m := &Matcher{conn: conn, catalog: catalog, ins: ins, o: o, tried: map[string]time.Time{}, maxEntries: maxEntries,
		gFindings: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "openlog_app_vulnerability_findings",
			Help: "Open vulnerability findings in application libraries after the last match run, by severity."}, []string{"severity"}),
		cRuns: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_app_vulnerability_match_runs_total",
			Help: "Match runs over application libraries by outcome."}, []string{"result"})}
	for _, r := range []string{"ok", "error"} {
		m.cRuns.WithLabelValues(r)
	}
	if o.Registerer != nil {
		o.Registerer.MustRegister(m.gFindings, m.cRuns)
	}
	return m
}

// Run matches every Interval until ctx is done.
func (m *Matcher) Run(ctx context.Context) {
	t := time.NewTicker(m.o.Interval)
	defer t.Stop()
	for {
		if err := m.Once(ctx); err != nil && ctx.Err() == nil {
			m.cRuns.WithLabelValues("error").Inc()
			m.o.Log.Warn("cannot match application libraries", "err", err)
		} else if err == nil {
			m.cRuns.WithLabelValues("ok").Inc()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Once brings the catalog up to date and matches every application.
func (m *Matcher) Once(ctx context.Context) error {
	lists, cut, err := m.lists(ctx)
	if err != nil {
		return fmt.Errorf("read the libraries: %w", err)
	}
	if len(lists) == 0 {
		return nil
	}
	wanted := map[string]map[string]bool{}
	for _, l := range lists {
		if !slices.Contains(Ecosystems, l.Ecosystem) {
			continue
		}
		if wanted[l.Ecosystem] == nil {
			wanted[l.Ecosystem] = map[string]bool{}
		}
		for _, n := range l.Names {
			wanted[l.Ecosystem][Name(l.Ecosystem, n)] = true
		}
	}
	if m.o.Feed != nil {
		m.sync(ctx, wanted)
	}
	open, err := m.open(ctx)
	if err != nil {
		return fmt.Errorf("read the open findings: %w", err)
	}
	index := map[string]map[string][]Advisory{} // ecosystem, library
	for eco, names := range wanted {
		// Without the advisories of an ecosystem its findings would all look fixed, so nothing is concluded then.
		rows, err := m.catalog.Advisories(ctx, eco, sortedKeys(names))
		if err != nil {
			return fmt.Errorf("read the advisories of %s: %w", eco, err)
		}
		index[eco] = map[string][]Advisory{}
		for _, a := range rows {
			index[eco][a.Package] = append(index[eco][a.Package], a)
		}
	}
	now := m.o.Now().UTC().Truncate(time.Millisecond)
	found := match(lists, index, now)
	rows, err := m.conclude(ctx, found, open, lists, cut, now)
	if err != nil {
		return err
	}
	return m.write(ctx, rows)
}

// sync reads the exports that are due.
func (m *Matcher) sync(ctx context.Context, wanted map[string]map[string]bool) {
	synced, err := m.catalog.Synced(ctx)
	if err != nil {
		m.o.Log.Warn("cannot read when the advisories of application libraries were synced", "err", err)
		return
	}
	now := m.o.Now()
	for _, eco := range Ecosystems {
		names := wanted[eco]
		if len(names) == 0 || ctx.Err() != nil {
			continue
		}
		last := synced[eco]
		if tried := m.tried[eco]; tried.After(last) {
			last = tried
		}
		due := now.Sub(last) >= m.o.SyncInterval
		if !due && now.Sub(last) >= min(newNamesAfter, m.o.SyncInterval) {
			checked, err := m.catalog.Checked(ctx, eco)
			due = err == nil && slices.ContainsFunc(sortedKeys(names), func(n string) bool { return !checked[n] })
		}
		if !due {
			continue
		}
		m.tried[eco] = now
		start := time.Now()
		kept, total, err := m.syncOne(ctx, eco, wanted, now)
		if ctx.Err() != nil {
			return
		}
		if merr := m.catalog.MarkSync(ctx, Source, eco, now.UTC(), kept, err); merr != nil {
			m.o.Log.Warn("cannot record the sync of a vulnerability feed", "ecosystem", eco, "err", merr)
		}
		if err != nil {
			m.o.Log.Warn("cannot sync the advisories of application libraries; using what is stored", "ecosystem", eco, "err", err)
			continue
		}
		m.o.Log.Info("advisories of application libraries synced", "ecosystem", eco, "advisories", total, "kept", kept, "libraries", len(names),
			"duration", time.Since(start).Round(time.Second))
	}
}

func (m *Matcher) syncOne(ctx context.Context, eco string, wanted map[string]map[string]bool, now time.Time) (kept, total int, err error) {
	var batch []vuln.Vulnerability
	var seen []string
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := m.catalog.Upsert(ctx, Source, batch)
		batch = batch[:0]
		return err
	}
	total, err = m.o.Feed.Read(ctx, eco, func(v vuln.Vulnerability) error {
		v.Affected = slices.DeleteFunc(v.Affected, func(a vuln.Affected) bool { return !wanted[a.Ecosystem][Name(a.Ecosystem, a.Package)] })
		// A distribution's advisory can have a CVE as its id. The catalog has one row per id, and it was there first.
		if v.Withdrawn || strings.HasPrefix(v.ID, "CVE-") || !slices.ContainsFunc(v.Affected, func(a vuln.Affected) bool { return a.Ecosystem == eco }) {
			return nil
		}
		for i := range v.Affected {
			v.Affected[i].Package = Name(v.Affected[i].Ecosystem, v.Affected[i].Package)
		}
		seen = append(seen, v.ID)
		if batch = append(batch, v); len(batch) >= batchSize {
			return flush()
		}
		return nil
	})
	if err != nil {
		return 0, total, err
	}
	if err := flush(); err != nil {
		return 0, total, err
	}
	return len(seen), total, m.catalog.Finish(ctx, eco, nonNil(seen), sortedKeys(wanted[eco]), now.UTC())
}

// match finds the vulnerable libraries of every service.
func match(lists []List, index map[string]map[string][]Advisory, now time.Time) map[findingKey]*Finding {
	out := map[findingKey]*Finding{}
	hosts := map[findingKey]map[string]bool{}
	for _, l := range lists {
		for i, raw := range l.Names {
			name, version := Name(l.Ecosystem, raw), l.Versions[i]
			for _, a := range oneEach(index[l.Ecosystem][name], l.Ecosystem, version) {
				f := Finding{Service: l.Service, Ecosystem: l.Ecosystem, Package: name, VulnID: a.ID, CVE: a.CVE, Severity: a.Severity, Score: a.Score,
					Summary: a.Summary, FixedIn: a.Fixed, Loaded: vuln.Unknown, FirstSeen: now, LastSeen: now}
				k := f.key()
				g := out[k]
				if g == nil {
					g = &f
					out[k], hosts[k] = g, map[string]bool{}
				}
				if !slices.Contains(g.Versions, version) {
					g.Versions = append(g.Versions, version)
				}
				// Two versions can have two fixes, one per line of releases; the later one is what fixes both.
				if c, ok := compare(l.Ecosystem, a.Fixed, g.FixedIn); ok && c > 0 {
					g.FixedIn = a.Fixed
				}
				if l.Loaded[i] == 1 {
					g.Loaded = vuln.Yes
				}
				hosts[k][l.HostID] = true
			}
		}
	}
	for k, f := range out {
		slices.Sort(f.Versions)
		f.Hosts = uint32(len(hosts[k]))
	}
	return out
}

// oneEach returns the advisories a version is affected by, one per flaw: the same flaw has an entry by GitHub, one by the Go or Python
// project and one by whoever else publishes it, and each names the others as aliases.
func oneEach(rows []Advisory, ecosystem, version string) []Advisory {
	var hit []Advisory
	for _, a := range rows {
		if affected(ecosystem, version, a.Affected) && !slices.ContainsFunc(hit, func(h Advisory) bool { return h.ID == a.ID }) {
			hit = append(hit, a)
		}
	}
	// The best description first: it is the one that stays.
	slices.SortStableFunc(hit, func(a, b Advisory) int {
		return cmp.Or(cmp.Compare(vuln.SeverityRank(a.Severity), vuln.SeverityRank(b.Severity)), cmp.Compare(b2i(strings.HasPrefix(b.ID, "GHSA-")), b2i(strings.HasPrefix(a.ID, "GHSA-"))),
			cmp.Compare(a.ID, b.ID))
	})
	var out []Advisory
	taken := map[string]bool{}
	for _, a := range hit {
		ids := append([]string{a.ID}, a.Aliases...)
		if slices.ContainsFunc(ids, func(id string) bool { return taken[id] }) {
			for _, id := range ids {
				taken[id] = true
			}
			continue
		}
		for _, id := range ids {
			taken[id] = true
		}
		out = append(out, a)
	}
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// conclude compares what was found with what was open. A finding is closed when its service reports its libraries of that ecosystem and the
// vulnerable version is not among them. A service that went silent closes nothing, and neither does an organization whose lists were cut.
func (m *Matcher) conclude(ctx context.Context, found map[findingKey]*Finding, open map[findingKey]Finding, lists []List, cut map[string]bool, now time.Time) ([]Finding, error) {
	ids := map[string]bool{}
	for k := range found {
		ids[k.vulnID] = true
	}
	known, err := m.catalog.Exploitation(ctx, sortedKeys(ids))
	if err != nil {
		m.o.Log.Warn("cannot read the vulnerability priority feeds; keeping what the findings had", "err", err)
	}
	counts := map[string]int{}
	rows := make([]Finding, 0, len(found))
	for k, f := range found {
		prev, was := open[k]
		if was && !prev.FirstSeen.IsZero() {
			f.FirstSeen = prev.FirstSeen
		}
		x, ok := known[k.vulnID]
		if !ok && err != nil && was {
			x, ok = prev.Exploitation, true
		}
		if !ok || x.Exploited == "" {
			x = vuln.Exploitation{Exploited: vuln.Unknown, EPSS: -1, Percentile: -1}
		}
		f.Exploitation = x
		counts[f.Severity]++
		rows = append(rows, *f)
	}
	type scope struct {
		Service
		ecosystem string
	}
	reporting := map[scope]bool{}
	for _, l := range lists {
		reporting[scope{l.Service, l.Ecosystem}] = true
	}
	for k, f := range open {
		if found[k] == nil && !cut[k.Tenant] && reporting[scope{k.Service, k.ecosystem}] {
			f.LastSeen, f.ResolvedAt = now, now
			rows = append(rows, f)
		}
	}
	for _, s := range vuln.Severities {
		m.gFindings.WithLabelValues(s).Set(float64(counts[s]))
	}
	return rows, nil
}

// lists reads the current libraries of every service: one list per host, without the hosts the service has left. cut are the
// organizations of which not everything was read.
func (m *Matcher) lists(ctx context.Context) (out []List, cut map[string]bool, err error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT p.tenant_id, p.service_name, p.service_namespace, p.deployment_environment, p.host_id, p.ecosystem,
			p.names, p.versions, p.loaded
		FROM (SELECT * FROM %[1]s.service_packages FINAL) AS p
		LEFT JOIN (SELECT tenant_id, service_name, service_namespace, deployment_environment, max(last_seen) AS seen
			FROM %[1]s.apm_services GROUP BY tenant_id, service_name, service_namespace, deployment_environment) AS s
			ON s.tenant_id = p.tenant_id AND s.service_name = p.service_name AND s.service_namespace = p.service_namespace AND s.deployment_environment = p.deployment_environment
		LEFT JOIN (SELECT tenant_id, host_id, service_name, service_namespace, deployment_environment, max(last_seen) AS seen
			FROM %[1]s.apm_service_hosts GROUP BY tenant_id, host_id, service_name, service_namespace, deployment_environment) AS h
			ON h.tenant_id = p.tenant_id AND h.host_id = p.host_id AND h.service_name = p.service_name AND h.service_namespace = p.service_namespace
				AND h.deployment_environment = p.deployment_environment
		WHERE greatest(toUnixTimestamp64Milli(p.reported_at), if(p.host_id = '', toInt64(0), intDiv(toUnixTimestamp64Nano(h.seen), 1000000)))
			>= intDiv(toUnixTimestamp64Nano(s.seen), 1000000) - %[2]d
		ORDER BY p.tenant_id, p.service_name, p.service_namespace, p.deployment_environment, p.reported_at DESC
		LIMIT %[3]d`, m.o.Database, currentFor.Milliseconds(), maxLists))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	cut = map[string]bool{}
	entries := map[string]int{}
	n := 0
	for rows.Next() {
		var l List
		if err := rows.Scan(&l.Tenant, &l.Name, &l.Namespace, &l.Environment, &l.HostID, &l.Ecosystem, &l.Names, &l.Versions, &l.Loaded); err != nil {
			return nil, nil, err
		}
		if n++; n == maxLists {
			cut[l.Tenant] = true
		}
		if len(l.Names) != len(l.Versions) || len(l.Names) != len(l.Loaded) {
			continue
		}
		if entries[l.Tenant]+len(l.Names) > m.maxEntries {
			if !cut[l.Tenant] {
				m.o.Log.Warn("an organization reports more application libraries than are matched; some are left out", "tenant_id", l.Tenant, "limit", m.maxEntries)
			}
			cut[l.Tenant] = true
			continue
		}
		entries[l.Tenant] += len(l.Names)
		// The hosts of a service run with the same libraries: one copy of each name does.
		for i := range l.Names {
			l.Names[i], l.Versions[i] = unique.Make(l.Names[i]).Value(), unique.Make(l.Versions[i]).Value()
		}
		out = append(out, l)
	}
	return out, cut, rows.Err()
}

func (m *Matcher) open(ctx context.Context) (map[findingKey]Finding, error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT tenant_id, service_name, service_namespace, deployment_environment, ecosystem, package, vuln_id, cve, severity,
			score, summary, versions, fixed_in, host_count, loaded, exploited, exploited_since, ransomware, epss, epss_percentile, first_seen
		FROM %s.service_vulnerabilities FINAL WHERE resolved_at = toDateTime(0) LIMIT %d`, m.o.Database, maxFindings))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[findingKey]Finding{}
	for rows.Next() {
		var f Finding
		var score, epss, percentile float32
		if err := rows.Scan(&f.Tenant, &f.Name, &f.Namespace, &f.Environment, &f.Ecosystem, &f.Package, &f.VulnID, &f.CVE, &f.Severity, &score, &f.Summary,
			&f.Versions, &f.FixedIn, &f.Hosts, &f.Loaded, &f.Exploited, &f.Since, &f.Ransomware, &epss, &percentile, &f.FirstSeen); err != nil {
			return nil, err
		}
		f.Score, f.EPSS, f.Percentile = float64(score), float64(epss), float64(percentile)
		out[f.key()] = f
	}
	return out, rows.Err()
}

var findingColumns = []string{"tenant_id", "service_name", "service_namespace", "deployment_environment", "ecosystem", "package", "vuln_id", "cve", "severity",
	"score", "summary", "versions", "fixed_in", "host_count", "loaded", "exploited", "exploited_since", "ransomware", "epss", "epss_percentile", "first_seen",
	"last_seen", "resolved_at"}

func (m *Matcher) write(ctx context.Context, list []Finding) error {
	const batch = 10_000
	token := "app-vuln:" + uuid.NewString()
	epoch := time.Unix(0, 0).UTC()
	var errs []error
	for start := 0; start < len(list); start += batch {
		rows := make([][]any, 0, min(batch, len(list)-start))
		for _, f := range list[start:min(start+batch, len(list))] {
			since, resolved := f.Since, f.ResolvedAt
			if since.IsZero() {
				since = epoch
			}
			if resolved.IsZero() {
				resolved = epoch
			}
			rows = append(rows, []any{f.Tenant, f.Name, f.Namespace, f.Environment, f.Ecosystem, f.Package, f.VulnID, f.CVE, f.Severity, float32(f.Score), f.Summary,
				f.Versions, f.FixedIn, f.Hosts, f.Loaded, f.Exploited, since.UTC(), f.Ransomware, float32(f.EPSS), float32(f.Percentile), f.FirstSeen.UTC(),
				f.LastSeen.UTC(), resolved.UTC()})
		}
		errs = append(errs, m.ins.Insert(ctx, "service_vulnerabilities", []string{"tenant_id", "service_name"}, findingColumns, fmt.Sprintf("%s:%d", token, start), rows))
	}
	return errors.Join(errs...)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
