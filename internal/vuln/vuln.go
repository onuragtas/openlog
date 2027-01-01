// Package vuln matches the packages the infra agent already reports against a vulnerability feed (D-142).
//
// The inventory has known every installed package and its version since M1; what was missing was the other
// half of the sentence — which of those versions are known to be vulnerable. That half is a feed, and the
// feed is the only new thing here: the catalog is stored per installation (not per tenant, it is public
// data), the matching is a version comparison per ecosystem (version.go), and the result is written where
// every other per-host fact is written.
//
// The feed is OSV (osv.dev), because it is the one format the distributions publish into: Debian, Ubuntu,
// Alpine, Rocky and SUSE all have OSV exports, and a CVE in them carries the *distribution's* fixed version
// rather than the upstream one — which is what makes "1.2.3-4ubuntu0.3 is patched" answerable at all.
//
// Layout: vuln.go (model), version.go (per-ecosystem comparison), releases.go (what a release is called), osv.go (the feed format),
// archive.go and feed.go (the sync), match.go (inventory × catalog), blocked.go (can the host install the fix), exploit.go (the KEV and EPSS feeds), exposure.go (does the package run and can the
// network reach it), pgstore.go (the catalog), matcher.go (the leader task).
package vuln

import (
	"context"
	"strings"
	"time"
)

// Severity buckets, from the CVSS base score. The bucket is what a person filters and alerts on; the score
// is kept next to it for the ones who want the number.
const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityNone     = "none"
)

// Severities in descending order of seriousness.
var Severities = []string{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityNone}

// SeverityFor buckets a CVSS base score the way the CVSS specification does.
func SeverityFor(score float64) string {
	switch {
	case score >= 9.0:
		return SeverityCritical
	case score >= 7.0:
		return SeverityHigh
	case score >= 4.0:
		return SeverityMedium
	case score > 0:
		return SeverityLow
	}
	return SeverityNone
}

// SeverityRank orders the buckets for sorting (critical first).
func SeverityRank(s string) int {
	for i, v := range Severities {
		if v == s {
			return i
		}
	}
	return len(Severities)
}

// SchemeForEcosystem returns the comparison scheme of a release name ("Debian:12"), or of the ecosystem of a language's
// packages, which compare as SemVer.
func SchemeForEcosystem(ecosystem string) string {
	if d, ok := distributionOf(ecosystem); ok {
		return d.scheme
	}
	return SchemeSemVer
}

func majorOf(version string) string {
	major, _, _ := strings.Cut(version, ".")
	return major
}

// minorOf keeps major.minor ("3.19.1" → "3.19"), which is how Alpine names its branches.
func minorOf(version string) string {
	parts := strings.SplitN(version, ".", 3)
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return version
}

// Vulnerability is one advisory of the catalog.
type Vulnerability struct {
	// ID is the OSV id (CVE-2024-1234, DSA-5600-1, GHSA-…).
	ID string
	// Aliases are the other ids the same advisory is known by and those it derives from; the CVE ids are among them.
	Aliases []string
	Summary string
	Details string
	// Severity is the bucket of Score; Score is the CVSS v3/v4 base score (0 when the feed carries none).
	Severity string
	Score    float64
	// Vector is the CVSS vector string, kept so the score can be explained rather than just asserted.
	Vector    string
	Published time.Time
	Modified  time.Time
	// References are the advisory's own links (the distribution's advisory, the upstream fix).
	References []string
	// Affected is what this advisory says about packages.
	Affected []Affected
	// Withdrawn marks an advisory the feed retracted; it is kept but never matched.
	Withdrawn bool
}

// Affected is one package range of an advisory: a package in an ecosystem is vulnerable from Introduced
// (inclusive) until Fixed (exclusive).
type Affected struct {
	Ecosystem string
	Package   string
	// Introduced is "0" when the package was vulnerable from its first version.
	Introduced string
	// Fixed is empty when the feed knows no fixed version yet — the package is vulnerable from Introduced on.
	Fixed string
	// LastAffected is the alternative the feed uses when it names the last vulnerable version instead of the
	// first fixed one; the range is then inclusive of it.
	LastAffected string
	// Subscription is what the fixed version needs ("Ubuntu Pro"), "" when everybody gets it.
	Subscription string
	// Urgency is the distribution's own word on the flaw. Debian's "unimportant" and "end-of-life" mean no fix will come.
	Urgency string
	// Module is the stream a modular rpm's fix is for, "" when the advisory doesn't say.
	Module string
}

// CVE returns the CVE id of the advisory: its own id when it is one, else the first alias that is.
func (v Vulnerability) CVE() string {
	if strings.HasPrefix(v.ID, "CVE-") {
		return v.ID
	}
	for _, a := range v.Aliases {
		if strings.HasPrefix(a, "CVE-") {
			return a
		}
	}
	return ""
}

// Vulnerable reports whether version of a package in this range is affected.
func (a Affected) Vulnerable(scheme, version string) bool {
	if version == "" {
		return false
	}
	if a.Introduced != "" && a.Introduced != "0" && Compare(scheme, version, a.Introduced) < 0 {
		return false
	}
	switch {
	case a.Fixed != "":
		return Compare(scheme, version, a.Fixed) < 0
	case a.LastAffected != "":
		return Compare(scheme, version, a.LastAffected) <= 0
	}
	// No fixed version: everything from Introduced on is affected, which is what an advisory without a fix
	// means and is exactly the case a person most needs to see.
	return true
}

// Match is one vulnerable package on one host.
type Match struct {
	TenantID  string
	HostID    string
	HostName  string
	VulnID    string
	CVE       string
	Severity  string
	Score     float64
	Ecosystem string
	// Package is the source package, and Packages the installed ones built from it that are affected.
	Package  string
	Packages []string
	// Version is what the host has installed, of the source package where that has a version of its own.
	Version string
	// FixedIn is the version that resolves it and that this host can install ("" without one).
	FixedIn string
	// FixState says why: FixAvailable, FixSubscription, FixWontFix or FixNone.
	FixState string
	// Subscription and SubscriptionFix name a fix that this host's repositories do not offer.
	Subscription    string
	SubscriptionFix string
	// FixInstalled is the release of a newer kernel without the flaw that is installed and not running ("" without one).
	FixInstalled string
	// Blocked is why an update leaves some of Packages as they are (blocked.go), nil when nothing is known to be in the way, and
	// Offered the newest version the host's repositories have.
	Blocked map[string]string
	Offered string
	Summary string
	// DetectedAt is the moment the matcher concluded it.
	DetectedAt time.Time
	// What decides how soon to fix it (exploit.go, exposure.go).
	Exploitation Exploitation
	Exposure     Exposure
}

// States of a fix.
const (
	FixAvailable    = "available"
	FixSubscription = "subscription" // published for subscribers only
	FixWontFix      = "wont_fix"     // the distribution says it will not fix it
	FixNone         = "none"         // none published; whether one will come is not known
)

// Catalog stores the advisories of the installation (PostgreSQL: PGStore). It is not tenant-scoped: the
// feed is public data and every organization is matched against the same catalog.
type Catalog interface {
	// Upsert stores a batch of advisories, replacing what was stored under the same ids.
	Upsert(ctx context.Context, source string, vulns []Vulnerability) error
	// Affected returns the affected ranges of the named packages in one release.
	Affected(ctx context.Context, release string, packages []string) ([]AffectedRow, error)
	// Releases lists which of the releases the catalog has anything for.
	Releases(ctx context.Context, releases []string) (map[string]bool, error)
	// FeedEntries returns what was seen of an export: the checksum per advisory, and the scope that was kept.
	FeedEntries(ctx context.Context, export string) (map[string]uint32, string, error)
	// Remove deletes advisories.
	Remove(ctx context.Context, source string, ids []string) error
	// FinishExport records a complete pass over an export: its entries and the scope. Advisories of the source that
	// no export has any more are deleted.
	FinishExport(ctx context.Context, source, export, scope string, entries map[string]uint32) error
	// Stats reports what the catalog holds, for the sync status the UI shows.
	Stats(ctx context.Context) (CatalogStats, error)
	// MarkSync records the outcome of a feed sync.
	MarkSync(ctx context.Context, source, ecosystem string, at time.Time, count int, err error) error
	// SyncStatus returns the last sync per ecosystem.
	SyncStatus(ctx context.Context) ([]SyncState, error)
}

// AffectedRow is one affected range joined with the advisory's own fields, which is what matching needs.
type AffectedRow struct {
	Affected
	VulnID   string
	CVE      string
	Severity string
	Score    float64
	Summary  string
	// CVEs are all it covers.
	CVEs []string
}

// CatalogStats is what the catalog holds.
type CatalogStats struct {
	Vulnerabilities int
	AffectedRanges  int
	Ecosystems      int
	LastSyncedAt    *time.Time
}

// SyncState is the last sync of one ecosystem.
type SyncState struct {
	Source    string
	Ecosystem string
	SyncedAt  time.Time
	// SucceededAt is the last sync without an error (nil: none recorded). What is stored is from then.
	SucceededAt *time.Time
	Count       int
	Error       string
}
