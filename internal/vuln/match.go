package vuln

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Matching: the installed packages of one host against the catalog's affected ranges.
//
// Debian, Ubuntu, Alpine and SUSE name the source package in an advisory, and compare its version. Red Hat and its
// rebuilds list every package that was built from it. Either way one source package is fixed by one upgrade, so a finding is
// one advisory for one source package, with the installed packages it is about.

// Host is what the matcher knows about one host: its identity, the release its packages belong to, and the packages
// themselves.
type Host struct {
	TenantID  string
	HostID    string
	HostName  string
	OSID      string
	OSVersion string
	OSName    string
	// Release is "" when no advisories can be looked up, and Reason says why.
	Release  string
	Reason   string
	Packages []InstalledPackage
	facts    runtimeFacts
	// packageLists: the agent compared the packages with what the host's repositories offer.
	packageLists bool
}

// InstalledPackage is one package of the host's inventory.
type InstalledPackage struct {
	Manager string `json:"manager"`
	Name    string `json:"name"`
	Version string `json:"version"`
	// Source, SourceVersion and Module are "" from an agent older than them.
	Source        string `json:"source"`
	SourceVersion string `json:"source_version"`
	Module        string `json:"module"`
	// Hold, Candidate and DroppedIn say what an update would do (blocked.go). The last two are versions of the source, and "" says
	// nothing unless the host's packageLists is set.
	Hold      bool   `json:"hold"`
	Candidate string `json:"candidate"`
	DroppedIn string `json:"dropped_in"`
}

// sourceOf returns the name and version advisories know the package by.
func (p InstalledPackage) sourceOf() (name, version string) {
	name, version = p.Source, p.SourceVersion
	if name == "" {
		name = p.Name
	}
	if version == "" {
		version = p.Version
	}
	if plain := kernelSource(name); plain != name {
		// Debian signs 6.1.76-1 as 6.1.76+1. The image itself has the version of the plain source.
		if strings.Contains(version, "+") && !strings.Contains(version, "-") {
			version = p.Version
		}
		name = plain
	}
	return name, version
}

// Index is the catalog arranged for matching: the affected ranges by release and package name.
type Index struct {
	byKey map[string][]AffectedRow
}

// NewIndex builds the index from the catalog's rows.
func NewIndex(rows []AffectedRow) *Index {
	idx := &Index{byKey: make(map[string][]AffectedRow, len(rows)/2+1)}
	idx.add(rows)
	return idx
}

func (i *Index) add(rows []AffectedRow) {
	for _, r := range rows {
		key := indexKey(r.Ecosystem, r.Package)
		i.byKey[key] = append(i.byKey[key], r)
	}
}

// Size is how many ranges the index holds.
func (i *Index) Size() int {
	n := 0
	for _, rows := range i.byKey {
		n += len(rows)
	}
	return n
}

// indexKey lower-cases the package name: Debian and Alpine are case-sensitive in practice, but a feed and
// an inventory disagreeing on case would silently produce no findings at all, which is the worse failure.
func indexKey(release, pkg string) string {
	return release + "\x00" + strings.ToLower(pkg)
}

// Names lists the package names a host's advisories can be filed under.
func (h Host) Names() []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, p := range h.Packages {
		source, _ := p.sourceOf()
		add(source)
		add(p.Name)
	}
	return out
}

// Coverage says how much of the host could be checked. stored tells whether the catalog has anything for its release.
func (h Host) Coverage(stored bool) Coverage {
	c := Coverage{TenantID: h.TenantID, HostID: h.HostID, Release: h.Release, OSName: h.OSName, Packages: len(h.Packages), Status: NotCovered}
	d, _ := distributionOf(h.Release)
	switch {
	case h.Release == "":
		c.Reason = h.Reason
	case len(h.Packages) == 0:
		c.Reason = ReasonNoPackages
	case !stored:
		c.Reason = ReasonNoAdvisories
	case d.incomplete:
		c.Status, c.Reason = Partial, ReasonIncompleteFeed
	case d.bySource && !slices.ContainsFunc(h.Packages, func(p InstalledPackage) bool { return p.Source != "" }):
		c.Status, c.Reason = Partial, ReasonOldAgent
	default:
		c.Status = Covered
	}
	return c
}

// hit is one installed package that an advisory is about.
type hit struct {
	pkg     InstalledPackage
	version string
	verdict verdict
}

// Match returns the findings of one host.
func (i *Index) Match(h Host, now time.Time) []Match {
	d, ok := distributionOf(h.Release)
	if !ok || len(h.Packages) == 0 {
		return nil
	}
	subscribed := slices.ContainsFunc(h.Packages, func(p InstalledPackage) bool {
		return d.name == "Ubuntu" && strings.Contains(p.Version, "esm") // only a host attached to Ubuntu Pro gets these
	})
	type key struct{ vuln, source string }
	hits := map[key][]hit{}
	first := map[key]AffectedRow{}
	listed := map[string]bool{} // advisory + installed package that the advisory names itself
	judge := func(k key, rows []AffectedRow, p InstalledPackage, version string) {
		v := assess(d.scheme, rows, version)
		if !v.vulnerable {
			return
		}
		hits[k] = append(hits[k], hit{p, version, v})
		if _, ok := first[k]; !ok {
			first[k] = rows[0]
		}
	}
	covered := map[string]map[string]bool{} // source -> CVEs with an entry of their own

	for _, bySource := range []bool{false, true} {
		for _, p := range h.Packages {
			if p.Name == "" || p.Version == "" {
				continue
			}
			source, version := p.sourceOf()
			if isKernelSource(source) && noKernelCode.MatchString(p.Name) {
				continue
			}
			name := source
			if !bySource {
				if d.bySource {
					continue
				}
				name, version = p.Name, p.Version
			}
			rows := i.byKey[indexKey(h.Release, name)]
			if len(rows) == 0 {
				continue
			}
			if d.bySource && covered[source] == nil {
				covered[source] = perCVE(rows)
			}
			for _, group := range byAdvisory(rows) {
				k := key{group[0].VulnID, source}
				if d.scheme == SchemeRPM {
					if group = sameModule(group, p); len(group) == 0 {
						continue
					}
				}
				if !d.bySource {
					if !bySource {
						listed[k.vuln+"\x00"+p.Name] = true
					} else if listed[k.vuln+"\x00"+p.Name] || p.Source == "" {
						continue // judged above, by the package's own version
					} else {
						// Rocky's advisories often name one package for all that were built with it.
						// The source's file name has no epoch, and so there is none to compare.
						group = withoutEpoch(group)
					}
				}
				if d.scheme == SchemeRPM && d.bySource && p.SourceVersion != "" {
					group = withoutEpoch(group)
				}
				if redundant(group[0], covered[source]) {
					continue
				}
				judge(k, group, p, version)
			}
		}
	}

	out := make([]Match, 0, len(hits))
	for k, hs := range hits {
		out = append(out, h.finding(k.source, first[k], hs, subscribed, now))
	}
	sort.Slice(out, func(a, b int) bool {
		if ra, rb := SeverityRank(out[a].Severity), SeverityRank(out[b].Severity); ra != rb {
			return ra < rb
		}
		if out[a].Package != out[b].Package {
			return out[a].Package < out[b].Package
		}
		return out[a].VulnID < out[b].VulnID
	})
	return out
}

func (h Host) finding(source string, row AffectedRow, hs []hit, subscribed bool, now time.Time) Match {
	sort.Slice(hs, func(a, b int) bool {
		// The package that is called like its source stands for it, then the first by name.
		if x, y := hs[a].pkg.Name == source, hs[b].pkg.Name == source; x != y {
			return x
		}
		return hs[a].pkg.Name < hs[b].pkg.Name
	})
	m := Match{TenantID: h.TenantID, HostID: h.HostID, HostName: h.HostName, VulnID: row.VulnID, CVE: row.CVE,
		Severity: row.Severity, Score: row.Score, Ecosystem: h.Release, Package: source, Summary: row.Summary, DetectedAt: now}
	var exposures []Exposure
	for _, x := range hs {
		if !slices.Contains(m.Packages, x.pkg.Name) {
			m.Packages = append(m.Packages, x.pkg.Name)
			exposures = append(exposures, h.facts.exposure(x.pkg))
		}
	}
	slices.Sort(m.Packages)
	if isKernelSource(source) {
		// Metapackages and modules cannot say which kernel is booted. The images can, when there are any.
		if known := slices.DeleteFunc(slices.Clone(exposures), func(e Exposure) bool { return e.Running == Unknown }); len(known) > 0 {
			exposures = known
		}
	}
	m.Exposure = worstExposure(exposures)
	// One source can have several kernels installed. The one that is running is what the finding is about.
	about := hs[0]
	if m.Exposure.Running == Yes {
		if i := slices.IndexFunc(hs, func(x hit) bool { return h.facts.boots(x.pkg) }); i >= 0 {
			about = hs[i]
			m.FixInstalled = h.newerKernel(source, about, hs)
		}
	}
	m.Version = trimEpoch(about.version)
	v := about.verdict
	switch {
	case v.fixed != "":
		m.FixState, m.FixedIn = FixAvailable, v.fixed
	case v.subscriptionFix != "" && subscribed:
		m.FixState, m.FixedIn = FixAvailable, v.subscriptionFix
	case v.subscriptionFix != "":
		m.FixState, m.Subscription, m.SubscriptionFix = FixSubscription, v.subscription, v.subscriptionFix
	case wontFix(v.urgency):
		m.FixState = FixWontFix
	default:
		m.FixState = FixNone
	}
	if d, ok := distributionOf(h.Release); ok && m.FixState == FixAvailable && !isKernelSource(source) {
		m.Blocked, m.Offered = h.blocked(d, source, m.FixedIn, hs)
	}
	m.FixedIn, m.SubscriptionFix = trimEpoch(m.FixedIn), trimEpoch(m.SubscriptionFix)
	// Debian's security team looked at it and found that it does no harm in the package as Debian builds it.
	if v.urgency == "unimportant" {
		m.Severity = SeverityLow
	}
	return m
}

// newerKernel returns the release of the newest installed kernel that is newer than the running one and does not have the flaw,
// "" when there is none. With one, the way out is a reboot and not another update.
func (h Host) newerKernel(source string, running hit, hs []hit) string {
	release, version := "", running.version
	for _, p := range h.Packages {
		m := kernelImage.FindStringSubmatch(p.Name)
		if m == nil || slices.ContainsFunc(hs, func(x hit) bool { return x.pkg.Name == p.Name }) {
			continue
		}
		if s, v := p.sourceOf(); s == source && Compare(SchemeDpkg, v, version) > 0 {
			release, version = m[1], v
		}
	}
	return release
}

// trimEpoch drops an epoch of zero, which nobody sees when they look at the installed version.
func trimEpoch(version string) string { return strings.TrimPrefix(version, "0:") }

func wontFix(urgency string) bool { return urgency == "unimportant" || urgency == "end-of-life" }

// vendorBuild matches the versions of packages that a software's own repository builds under the distribution's package
// name: nginx.org (1.25.3-1~bookworm), PostgreSQL (15.5-1.pgdg120+1), Docker, NodeSource, MySQL. The inventory does not say
// which repository a package is from. What the distribution fixed is still a hint about these, since an older version lacks
// the fix wherever it was built. What it left open is not.
var vendorBuild = regexp.MustCompile(`~(debian\.[0-9]+~|ubuntu\.[0-9.]+~)?(bullseye|bookworm|trixie|forky|focal|jammy|noble|resolute)$|\.pgdg|nodesource|-[0-9]+(debian1[0-9]|ubuntu2[0-9]\.(04|10))$|\+0~[0-9]{8}`)

// verdict is what one advisory says about one version.
type verdict struct {
	vulnerable                    bool
	fixed                         string
	subscription, subscriptionFix string
	urgency                       string
}

// assess applies the ranges of one advisory for one package. Several ranges from the same start are one flaw that was fixed
// in more than one place (the ordinary repository and the one for subscribers), so having any of the fixes is enough.
func assess(scheme string, rows []AffectedRow, version string) verdict {
	var v verdict
	foreign := scheme == SchemeDpkg && vendorBuild.MatchString(version)
	starts := map[string][]AffectedRow{}
	for _, r := range rows {
		starts[r.Introduced] = append(starts[r.Introduced], r)
	}
	for _, group := range starts {
		var open []AffectedRow
		fixed := false
		for _, r := range group {
			if foreign && r.Fixed == "" {
				continue // "not fixed" is said of the distribution's own build
			}
			if r.Affected.Vulnerable(scheme, version) {
				open = append(open, r)
			} else {
				fixed = true
			}
		}
		if fixed || len(open) == 0 {
			continue
		}
		v.vulnerable = true
		for _, r := range open {
			if r.Urgency != "" {
				v.urgency = r.Urgency
			}
			switch {
			case r.Fixed == "":
			case r.Subscription == "":
				if v.fixed == "" || Compare(scheme, r.Fixed, v.fixed) < 0 {
					v.fixed = r.Fixed
				}
			case v.subscriptionFix == "" || Compare(scheme, r.Fixed, v.subscriptionFix) < 0:
				v.subscriptionFix, v.subscription = r.Fixed, r.Subscription
			}
		}
	}
	return v
}

// byAdvisory splits the rows of one package by the advisory they are from, in a fixed order.
func byAdvisory(rows []AffectedRow) [][]AffectedRow {
	at := map[string]int{}
	var out [][]AffectedRow
	for _, r := range rows {
		i, ok := at[r.VulnID]
		if !ok {
			i = len(out)
			at[r.VulnID] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], r)
	}
	return out
}

// Debian and Ubuntu publish each flaw twice: as an entry per CVE, and in the bulletin (DSA, USN) that announced the fix.
// The entry per CVE is kept up to date and the bulletin is not, so the bulletin counts only for what has no entry.

func isPerCVE(id string) bool {
	return strings.HasPrefix(id, "CVE-") || strings.HasPrefix(id, "DEBIAN-CVE-") || strings.HasPrefix(id, "UBUNTU-CVE-") || strings.HasPrefix(id, "ALPINE-CVE-")
}

func perCVE(rows []AffectedRow) map[string]bool {
	out := map[string]bool{}
	for _, r := range rows {
		if isPerCVE(r.VulnID) {
			for _, cve := range r.CVEs {
				out[cve] = true
			}
		}
	}
	return out
}

func redundant(r AffectedRow, covered map[string]bool) bool {
	if isPerCVE(r.VulnID) || len(r.CVEs) == 0 {
		return false
	}
	return !slices.ContainsFunc(r.CVEs, func(cve string) bool { return !covered[cve] })
}

// sameModule keeps the ranges that are about the module stream an rpm is from. Streams are versions kept side by side, so a
// fix of nodejs:20 is newer than any nodejs:18 without having anything to do with it.
func sameModule(rows []AffectedRow, p InstalledPackage) []AffectedRow {
	var out []AffectedRow
	for _, r := range rows {
		modular := isModular(r.Fixed)
		switch {
		case r.Fixed != "" && modular != isModular(p.Version):
		case modular && r.Module != "" && p.Module != "" && r.Module != p.Module:
		case modular && (r.Module == "" || p.Module == "") && upstreamMajor(r.Fixed) != upstreamMajor(p.Version):
			// The stream is not known on one side, and streams mostly differ in the major version.
		default:
			out = append(out, r)
		}
	}
	return out
}

func upstreamMajor(version string) string {
	_, v, _ := splitRPM(version)
	return majorOf(v)
}

func withoutEpoch(rows []AffectedRow) []AffectedRow {
	out := slices.Clone(rows)
	for i := range out {
		if _, rest, ok := strings.Cut(out[i].Fixed, ":"); ok {
			out[i].Fixed = rest
		}
	}
	return out
}
