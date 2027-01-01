package vuln

import (
	"slices"
	"strings"
)

// A published fix is not always one that the host can install, and "update the package" then does nothing however often it is
// run (D-182). The infra agent compares the installed packages of a Debian or Ubuntu host with the lists of its repositories.
// Where it does not, the other packages of the same source are a hint and no more.

// Why an ordinary update leaves a package as it is.
const (
	// BlockedDropped: the distribution builds the newer source without this package, so the old one stays until it is removed.
	BlockedDropped = "dropped"
	// BlockedHeld: somebody told the package manager to keep this version.
	BlockedHeld = "held"
	// BlockedNotOffered: when the host last read the lists of its repositories, they did not have the fix.
	BlockedNotOffered = "not_offered"
	// BlockedOthersFixed: another package of the source has the fix on this host. Either this one is no longer built, or the last
	// update left it out.
	BlockedOthersFixed = "others_fixed"
)

// BlockedReasons in the order they are told. Dropped comes last: it is an answer only where nothing else can be updated.
var BlockedReasons = []string{BlockedHeld, BlockedNotOffered, BlockedOthersFixed, BlockedDropped}

// BlockedBy sums up what keeps a finding's packages from being updated, "" when at least one just can be and nothing is
// known to be in the way.
func BlockedBy(blocked map[string]string, packages []string) string {
	for _, reason := range BlockedReasons {
		n := 0
		for _, r := range blocked {
			if r == reason {
				n++
			}
		}
		if n > 0 && (reason != BlockedDropped || n >= len(packages)) {
			return reason
		}
	}
	return ""
}

// blocked returns the reason for each affected package that has one, and the newest version the repositories have.
func (h Host) blocked(d distribution, source, fixed string, hs []hit) (map[string]string, string) {
	out, offered := map[string]string{}, ""
	newer := func(v string) {
		if v != "" && (offered == "" || Compare(d.scheme, v, offered) > 0) {
			offered = v
		}
	}
	others := d.bySource && h.othersFixed(d, source, fixed, hs)
	dropped := 0
	for _, x := range hs {
		p := x.pkg
		switch {
		case p.DroppedIn != "":
			out[p.Name] = BlockedDropped
			dropped++
		case p.Hold:
			out[p.Name] = BlockedHeld
		case h.packageLists && p.Manager == "dpkg":
			if p.Candidate == "" || Compare(d.scheme, p.Candidate, fixed) < 0 {
				out[p.Name] = BlockedNotOffered
			}
		case others:
			out[p.Name] = BlockedOthersFixed
		}
	}
	for _, x := range hs {
		if dropped == len(hs) {
			newer(x.pkg.DroppedIn)
		} else {
			newer(x.pkg.Candidate)
		}
	}
	if len(out) == 0 {
		return nil, ""
	}
	return out, trimEpoch(offered)
}

// othersFixed reports whether an installed package of the source, other than the affected ones, has the fix.
func (h Host) othersFixed(d distribution, source, fixed string, hs []hit) bool {
	return slices.ContainsFunc(h.Packages, func(p InstalledPackage) bool {
		name, version := p.sourceOf()
		if name != source || version == "" || slices.ContainsFunc(hs, func(x hit) bool { return x.pkg.Name == p.Name }) {
			return false
		}
		want := fixed
		if d.scheme == SchemeRPM { // the source's file name has no epoch
			_, rest, ok := strings.Cut(want, ":")
			if ok {
				want = rest
			}
			if _, rest, ok := strings.Cut(version, ":"); ok {
				version = rest
			}
		}
		return Compare(d.scheme, version, want) >= 0
	})
}
