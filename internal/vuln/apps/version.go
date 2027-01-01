package apps

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/onuragtas/openlog/internal/vuln"
)

// OSV names of the ecosystems.
const (
	EcosystemNPM       = "npm"
	EcosystemGo        = "Go"
	EcosystemPyPI      = "PyPI"
	EcosystemPackagist = "Packagist"
)

var pypiSeparators = regexp.MustCompile(`[-_.]+`)

// Name is a package's name as its ecosystem compares it, which is also how OSV writes it.
func Name(ecosystem, name string) string {
	switch ecosystem {
	case EcosystemPyPI: // PEP 503
		return strings.ToLower(pypiSeparators.ReplaceAllString(name, "-"))
	case EcosystemPackagist, "NuGet":
		return strings.ToLower(name)
	}
	return name
}

// compare orders two versions of an ecosystem. ok is false when one of them is not a version, such as a branch: that cannot be
// matched, and guessing would either hide a flaw or invent one.
func compare(ecosystem, a, b string) (c int, ok bool) {
	switch ecosystem {
	case EcosystemPyPI:
		x, okx := parsePEP440(a)
		y, oky := parsePEP440(b)
		return x.compare(y), okx && oky
	case EcosystemPackagist:
		x, okx := parseComposer(a)
		y, oky := parseComposer(b)
		return x.compare(y), okx && oky
	}
	if !dotted.MatchString(a) || !dotted.MatchString(b) {
		return 0, false
	}
	return vuln.Compare(vuln.SchemeSemVer, a, b), true
}

var dotted = regexp.MustCompile(`^[vV]?\d+(\.\d+)*([-+.].*)?$`)

// affected reports whether a version is in the range of an advisory.
func affected(ecosystem, version string, a vuln.Affected) bool {
	if a.Introduced != "" && a.Introduced != "0" {
		if c, ok := compare(ecosystem, version, a.Introduced); !ok || c < 0 {
			return false
		}
	}
	switch {
	case a.Fixed != "":
		c, ok := compare(ecosystem, version, a.Fixed)
		return ok && c < 0
	case a.LastAffected != "":
		c, ok := compare(ecosystem, version, a.LastAffected)
		return ok && c <= 0
	}
	// No fix is known. The version must still be one: every branch name would match otherwise.
	_, ok := compare(ecosystem, version, "0")
	return ok
}

// stage is a version with ordered stages: numbers, then where in the cycle of a release it is.
type stage struct {
	epoch   int
	numbers []int
	// rank and n are the stage before or after the release: see the parsers. Zero is the release itself.
	rank, n int
	// post and dev are PyPI's further suffixes; dev is set to noDev without one, which sorts after any.
	post, dev int
	local     bool // "1.0+ubuntu1": newer than 1.0, and the only thing that is known about it
}

const noDev = int(^uint(0) >> 1)

func (x stage) compare(y stage) int {
	if c := x.epoch - y.epoch; c != 0 {
		return sign(c)
	}
	for i := 0; i < len(x.numbers) || i < len(y.numbers); i++ {
		var a, b int
		if i < len(x.numbers) {
			a = x.numbers[i]
		}
		if i < len(y.numbers) {
			b = y.numbers[i]
		}
		if a != b {
			return sign(a - b)
		}
	}
	for _, p := range [][2]int{{x.rank, y.rank}, {x.n, y.n}, {x.post, y.post}, {x.dev, y.dev}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	switch {
	case x.local && !y.local:
		return 1
	case y.local && !x.local:
		return -1
	}
	return 0
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func numbers(s string) []int {
	var out []int
	for p := range strings.SplitSeq(s, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			n = noDev // more digits than any version has
		}
		out = append(out, n)
	}
	return out
}

// PEP 440: epoch, release, pre-release, post-release, development release, local version.
var pep440 = regexp.MustCompile(`^v?(?:(\d+)!)?(\d+(?:\.\d+)*)(?:[-_.]?(a|b|c|rc|alpha|beta|pre|preview)[-_.]?(\d*))?(?:-(\d+)|[-_.]?(post|rev|r)[-_.]?(\d*))?(?:[-_.]?(dev)[-_.]?(\d*))?(\+[a-z0-9]+(?:[-_.][a-z0-9]+)*)?$`)

func parsePEP440(s string) (stage, bool) {
	m := pep440.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if m == nil {
		return stage{}, false
	}
	v := stage{numbers: numbers(m[2]), dev: noDev, local: m[10] != ""}
	v.epoch, _ = strconv.Atoi(m[1])
	switch m[3] {
	case "a", "alpha":
		v.rank = -3
	case "b", "beta":
		v.rank = -2
	case "c", "rc", "pre", "preview":
		v.rank = -1
	}
	v.n, _ = strconv.Atoi(m[4])
	if m[5] != "" || m[6] != "" {
		n, _ := strconv.Atoi(m[5] + m[7])
		v.post = n + 1
	}
	if m[8] != "" {
		v.dev, _ = strconv.Atoi(m[9])
		if m[3] == "" && v.post == 0 { // 1.0.dev1 comes before 1.0a1
			v.rank = -4
		}
	}
	return v, true
}

// Composer: dev < alpha < beta < RC < release < patch. What is no version is a branch: "dev-main", "2.x-dev".
var composer = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)(?:[-._]?(stable|beta|b|rc|alpha|a|patch|pl|p)(?:[.-]?(\d+))?[.\d]*)?([.-]?dev)?(?:\+.*)?$`)

func parseComposer(s string) (stage, bool) {
	m := composer.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if m == nil {
		return stage{}, false
	}
	v := stage{numbers: numbers(m[1])}
	switch m[2] {
	case "alpha", "a":
		v.rank = -3
	case "beta", "b":
		v.rank = -2
	case "rc":
		v.rank = -1
	case "patch", "pl", "p":
		v.rank = 1
	}
	v.n, _ = strconv.Atoi(m[3])
	if m[4] != "" {
		v.rank = -4
	}
	return v, true
}
