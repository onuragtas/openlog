package vuln

import (
	"regexp"
	"strings"
)

// The names of releases. OSV publishes one export per distribution and names the releases inside it in the distribution's own
// way: "Ubuntu:22.04:LTS", "Red Hat:enterprise_linux:9::baseos", "SUSE:Linux Enterprise Module for Basesystem 15 SP6". openlog
// keeps one name per release, the one it can derive from what a host reports about itself, and translates while reading.
//
// Checked against the live bucket on 2027-01-01. It also has exports per release ("Debian:12/all.zip"). They have not
// been written since October 2024 and must not be used: they look like a feed and stay silent about everything newer.

// distribution is one that openlog has advisories for.
type distribution struct {
	// name is the first part of the release names.
	name string
	// exports are the OSV exports it is in.
	exports []string
	scheme  string
	// release turns the VERSION_ID of os-release into a release name, "" when it names none.
	release func(versionID string) string
	// bySource: advisories name source packages. The others name the installed ones.
	bySource bool
	// incomplete: the export lacks many of the advisories the distribution published.
	incomplete bool
}

var versionRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

func major(prefix string) func(string) string {
	return func(v string) string {
		if !versionRe.MatchString(v) {
			return ""
		}
		return prefix + majorOf(v)
	}
}

func exact(prefix string) func(string) string {
	return func(v string) string {
		if !versionRe.MatchString(v) {
			return ""
		}
		return prefix + v
	}
}

// distributions by the ID of os-release.
var distributions = func() map[string]distribution {
	debian := distribution{"Debian", []string{"Debian"}, SchemeDpkg, major("Debian:"), true, false}
	ubuntu := distribution{"Ubuntu", []string{"Ubuntu"}, SchemeDpkg, exact("Ubuntu:"), true, false}
	alpine := distribution{"Alpine", []string{"Alpine"}, SchemeAPK, func(v string) string {
		if !versionRe.MatchString(v) { // edge calls itself 3.23_alpha…
			return ""
		}
		return "Alpine:v" + minorOf(v)
	}, true, false}
	// Rocky's: RLSA-2024:4312, the fix of OpenSSH's CVE-2024-6387, is one of those that never got there.
	rocky := distribution{"Rocky Linux", []string{"Rocky Linux"}, SchemeRPM, major("Rocky Linux:"), false, true}
	alma := distribution{"AlmaLinux", []string{"AlmaLinux"}, SchemeRPM, major("AlmaLinux:"), false, false}
	redhat := distribution{"Red Hat", []string{"Red Hat"}, SchemeRPM, major("Red Hat:"), false, false}
	suse := distribution{"SUSE", []string{"SUSE"}, SchemeRPM, exact("SUSE:"), true, false}
	leap := distribution{"openSUSE", []string{"openSUSE"}, SchemeRPM, exact("openSUSE:"), true, false}
	tumbleweed := distribution{"openSUSE", []string{"openSUSE"}, SchemeRPM, func(string) string { return "openSUSE:Tumbleweed" }, true, false}
	mageia := distribution{"Mageia", []string{"Mageia"}, SchemeRPM, major("Mageia:"), true, false}
	return map[string]distribution{
		"debian": debian, "ubuntu": ubuntu, "alpine": alpine, "rocky": rocky, "almalinux": alma, "rhel": redhat,
		"sles": suse, "sled": suse, "opensuse-leap": leap, "opensuse-tumbleweed": tumbleweed, "mageia": mageia,
	}
}()

// ReleaseFor returns the release a host's packages are looked up under. The reason is set when there is none. A
// distribution that is not listed here is not guessed at, however much it resembles one that is: a derivative's
// versions are its own, and comparing them with somebody else's fixes invents findings and hides others.
func ReleaseFor(osID, versionID string) (release, reason string) {
	id := strings.ToLower(strings.TrimSpace(osID))
	if id == "" {
		return "", ReasonUnknownOS
	}
	d, ok := distributions[id]
	if !ok {
		return "", ReasonUnsupportedOS
	}
	if release = d.release(strings.TrimSpace(versionID)); release == "" {
		return "", ReasonUnsupportedOS // testing, sid, edge: a moving target without a name in the feed
	}
	return release, ""
}

// FixedOnly reports whether the advisories of a release tell only of what was fixed. Debian and Ubuntu also publish what is
// open; from the others a flaw without a fix is not heard of at all.
func FixedOnly(release string) bool {
	d, ok := distributionOf(release)
	return ok && d.scheme != SchemeDpkg
}

func distributionOf(release string) (distribution, bool) {
	name, _, _ := strings.Cut(release, ":")
	for _, d := range distributions {
		if d.name == name {
			return d, true
		}
	}
	return distribution{}, false
}

// Subscriptions a fix can need.
const (
	SubscriptionUbuntuPro = "Ubuntu Pro"
	SubscriptionSUSELTSS  = "SUSE LTSS"
)

var (
	ubuntuRe   = regexp.MustCompile(`^Ubuntu:(Pro:)?([0-9]+\.[0-9]+)(:LTS)?$`)
	redhatRe   = regexp.MustCompile(`^Red Hat:enterprise_linux:([0-9]+)(\.[0-9]+)?(::.*)?$`)
	suseRe     = regexp.MustCompile(`^SUSE:Linux Enterprise (?:Server|Desktop|Module for .+) ([0-9]+)(?: SP([0-9]+)|\.([0-9]+))?(-LTSS.*)?$`)
	opensuseRe = regexp.MustCompile(`^openSUSE:(?:Leap ([0-9]+\.[0-9]+)|(Tumbleweed))$`)
	plainRe    = regexp.MustCompile(`^(Debian|Alpine|Rocky Linux|AlmaLinux|Mageia):v?[0-9]+(\.[0-9]+)*$`)
)

// canonicalRelease translates the ecosystem of an advisory. ok is false for what no host of openlog's is: the FIPS and
// realtime builds of Ubuntu, the extended-support channels of Red Hat, products that are not an operating system.
func canonicalRelease(ecosystem string) (release, subscription string, ok bool) {
	if m := ubuntuRe.FindStringSubmatch(ecosystem); m != nil {
		if m[1] != "" {
			subscription = SubscriptionUbuntuPro
		}
		return "Ubuntu:" + m[2], subscription, true
	}
	if m := redhatRe.FindStringSubmatch(ecosystem); m != nil {
		return "Red Hat:" + m[1], "", true
	}
	if m := suseRe.FindStringSubmatch(ecosystem); m != nil {
		release = "SUSE:" + m[1]
		if minor := m[2] + m[3]; minor != "" {
			release += "." + minor
		}
		if m[4] != "" {
			subscription = SubscriptionSUSELTSS
		}
		return release, subscription, true
	}
	if m := opensuseRe.FindStringSubmatch(ecosystem); m != nil {
		return "openSUSE:" + m[1] + m[2], "", true
	}
	if plainRe.MatchString(ecosystem) {
		return ecosystem, "", true
	}
	return "", "", false
}

// Coverage of a host.
const (
	Covered    = "covered"
	Partial    = "partial"
	NotCovered = "not_covered"
)

// Reasons for a host that is not covered in full.
const (
	ReasonNoPackages     = "no_packages"     // no package list in its latest snapshot
	ReasonUnknownOS      = "unknown_os"      // it does not say what it runs
	ReasonUnsupportedOS  = "unsupported_os"  // no advisories for this distribution or release
	ReasonNoAdvisories   = "no_advisories"   // there would be some, and none are stored: the feed never synced, or lacks the release
	ReasonIncompleteFeed = "incomplete_feed" // the distribution's export lacks part of its advisories
	ReasonOldAgent       = "old_agent"       // its agent does not report source packages, which the advisories name
)

// Coverage is what the matcher could say about one host.
type Coverage struct {
	TenantID, HostID string
	Status, Reason   string
	Release, OSName  string
	Packages         int
}

// kernelSource strips what Debian and Ubuntu add to the source name of a signed kernel image. It is built from the plain
// source and carries the same code, and advisories name the plain one.
var signedKernel = regexp.MustCompile(`^linux(-restricted)?-signed(-amd64|-arm64|-i386)?`)

func kernelSource(source string) string { return signedKernel.ReplaceAllString(source, "linux") }

func isKernelSource(source string) bool {
	return source == "linux" || strings.HasPrefix(source, "linux-") || source == "kernel" || strings.HasPrefix(source, "kernel-")
}

// noKernelCode matches what a kernel source builds besides the kernel. Headers, tools and documentation contain none of the
// flawed code, and are often all of it that a container has.
var noKernelCode = regexp.MustCompile(`(^|-)(headers|libc-dev|tools|doc|docs|source|perf|bpftool|devel|kbuild|compiler|cpupower|libcpupower|libcpupower1|macros|syms|abi-stablelists|cloud-tools|buildinfo)(-|$)`)
