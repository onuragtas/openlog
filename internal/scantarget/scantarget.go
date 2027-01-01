// Package scantarget decides what openlog-scanner may be pointed at (docs/contracts/scanner.md §3, D-162). The API uses it when an
// administrator adds a target and when a scan is handed out, and the scanner uses it again on the addresses it is about to connect
// to: a name can resolve to something else by then.
//
// It is an allowlist of address ranges, not a list of bad ones. What is not recognized is refused.
package scantarget

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// Kinds of targets.
const (
	KindHost   = "host"
	KindDomain = "domain"
	KindImage  = "image"
	KindGitHub = "github"
	// KindNetwork is a private network in which machines without an agent are looked for (network.go).
	KindNetwork = "network"
)

// Scans.
const (
	ScanOpenVAS = "openvas"
	ScanNuclei  = "nuclei"
	ScanDomain  = "domain"
	ScanTrivy   = "trivy"
	ScanGitHub  = "github"
	// ScanDiscovery looks who is there and for no holes.
	ScanDiscovery = "discovery"
)

// Scans lists what may be run against each kind. Network services of a domain are not in it: its address often belongs to a CDN or a
// hosting company, and proving the name does not prove the address.
var Scans = map[string][]string{
	KindHost:    {ScanOpenVAS},
	KindDomain:  {ScanNuclei, ScanDomain},
	KindImage:   {ScanTrivy},
	KindGitHub:  {ScanGitHub},
	KindNetwork: {ScanDiscovery},
}

func prefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

func in(a netip.Addr, list []netip.Prefix) bool {
	for _, p := range list {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

var (
	private = prefixes("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7")

	// metadata are the services clouds give their machines credentials from, where they are not link-local already. A scan of one could
	// read the scanner host's own credentials into a finding.
	metadata = prefixes("169.254.169.254/32", "169.254.170.2/32", "169.254.170.23/32", "100.100.100.200/32", "168.63.129.16/32", "192.0.0.192/32",
		"fd00:ec2::254/128", "fd00:ec2::23/128", "fd20:ce::254/128", "fd00:c1::a9fe:a9fe/128")

	// notPublic are special-purpose ranges (IANA registries) that net/netip does not know about, those that carry an IPv4 address
	// inside an IPv6 one included: 64:ff9b::7f00:1 is 127.0.0.1 behind a NAT64.
	notPublic = prefixes("0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24",
		"203.0.113.0/24", "240.0.0.0/4")
	// Global unicast is 2000::/3; everything else in IPv6 is refused.
	globalV6    = netip.MustParsePrefix("2000::/3")
	notPublicV6 = prefixes("2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20")
)

// ErrAddress is wrapped by every refusal of an address.
var ErrAddress = errors.New("this address may not be scanned")

func refuse(a netip.Addr, why string) error { return fmt.Errorf("%w: %s %s", ErrAddress, a, why) }

// never refuses what no scan may reach, whatever the target is.
func never(a netip.Addr) (netip.Addr, error) {
	switch {
	case !a.IsValid():
		return a, fmt.Errorf("%w: it is not an address", ErrAddress)
	case a.Zone() != "":
		return a, refuse(a, "has a zone")
	}
	a = a.Unmap()
	switch {
	case in(a, metadata):
		return a, refuse(a, "is a cloud metadata service")
	case a.IsLoopback():
		return a, refuse(a, "is a loopback address")
	case a.IsLinkLocalUnicast(), a.IsLinkLocalMulticast(), a.IsInterfaceLocalMulticast():
		return a, refuse(a, "is a link-local address")
	case a.IsUnspecified(), a.IsMulticast(), a == netip.AddrFrom4([4]byte{255, 255, 255, 255}):
		return a, refuse(a, "is not the address of one machine")
	}
	return a, nil
}

// HostAddr accepts the address of a host of the organization: one private address. Ranges and public addresses are refused; what is
// public is scanned as a domain whose owner proved it.
func HostAddr(s string) (netip.Addr, error) {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		if _, perr := netip.ParsePrefix(strings.TrimSpace(s)); perr == nil {
			return a, fmt.Errorf("%w: a range is not a target; add each host", ErrAddress)
		}
		return a, fmt.Errorf("%w: %q is not an IP address", ErrAddress, s)
	}
	return CheckHostAddr(a)
}

// CheckHostAddr is HostAddr for a parsed address.
func CheckHostAddr(a netip.Addr) (netip.Addr, error) {
	a, err := never(a)
	if err != nil {
		return a, err
	}
	if !in(a, private) {
		return a, refuse(a, "is not a private address; add the domain instead")
	}
	return a, nil
}

// CheckPublicAddr accepts an address a proven domain, or an image registry, may resolve to: a public one. A name that points into the
// internal network is refused, because proving a name proves nothing about the machine an address belongs to.
func CheckPublicAddr(a netip.Addr) (netip.Addr, error) {
	a, err := never(a)
	if err != nil {
		return a, err
	}
	if in(a, private) {
		return a, refuse(a, "is a private address; a domain must resolve to public ones")
	}
	if in(a, notPublic) || (a.Is6() && (!globalV6.Contains(a) || in(a, notPublicV6))) {
		return a, refuse(a, "is in a range reserved for special use")
	}
	return a, nil
}

// CheckRegistryAddr accepts an address an image registry may have: a public or a private one.
func CheckRegistryAddr(a netip.Addr) (netip.Addr, error) {
	if b, err := CheckHostAddr(a); err == nil {
		return b, nil
	}
	return CheckPublicAddr(a)
}

// CheckAll applies check to every address of a name. One that is refused refuses the name: which of them a connection uses is not known
// beforehand.
func CheckAll(addrs []netip.Addr, check func(netip.Addr) (netip.Addr, error)) ([]netip.Addr, error) {
	if len(addrs) == 0 {
		return nil, fmt.Errorf("%w: the name has no address", ErrAddress)
	}
	if len(addrs) > 32 {
		return nil, fmt.Errorf("%w: the name has more than 32 addresses", ErrAddress)
	}
	out := make([]netip.Addr, 0, len(addrs))
	for _, a := range addrs {
		b, err := check(a)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// Domain normalizes a DNS name (IDNs in punycode) and refuses what nobody can own: an address, a single label, a public suffix.
func Domain(s string) (string, error) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(d) < 3 || len(d) > 253 {
		return "", errors.New("must be a domain name such as example.com")
	}
	labels := strings.Split(d, ".")
	if len(labels) < 2 {
		return "", errors.New("must have at least two labels, such as example.com")
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' || strings.Trim(l, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return "", errors.New("must be a domain name such as example.com, without scheme, port or path (international names in punycode)")
		}
	}
	if tld := labels[len(labels)-1]; strings.Trim(tld, "0123456789") == "" || strings.HasPrefix(tld, "0x") {
		return "", errors.New("must be a name, not an address")
	}
	switch labels[len(labels)-1] {
	case "localhost", "local", "internal", "localdomain", "test", "invalid", "example", "onion", "arpa", "home", "lan", "corp":
		return "", errors.New("is a name that exists only inside a network")
	}
	if suffix, _ := publicsuffix.PublicSuffix(d); suffix == d {
		return "", errors.New("is a public suffix, which nobody owns alone")
	}
	return d, nil
}

// OrganizationalDomain is the registered domain above d, where DMARC looks when d has no record of its own.
func OrganizationalDomain(d string) string {
	o, err := publicsuffix.EffectiveTLDPlusOne(d)
	if err != nil {
		return d
	}
	return o
}

var (
	imagePath   = regexp.MustCompile(`^[a-z0-9]+(?:(?:\.|_{1,2}|-+)[a-z0-9]+)*(?:/[a-z0-9]+(?:(?:\.|_{1,2}|-+)[a-z0-9]+)*)*$`)
	imageHost   = regexp.MustCompile(`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)*(?::[0-9]{1,5})?$`)
	imageTag    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)
	imageDigest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	hubPage     = regexp.MustCompile(`^(?:https?://)?(?:www\.)?hub\.docker\.com/(?:r/|_/|repository/docker/)([^?#]+?)(/(?:tags|general))?/?(:[^/:?#]+)?(?:[?#].*)?$`)
	ghOwner     = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$`)
	ghRepo      = regexp.MustCompile(`^[a-z0-9._-]{1,100}$`)
)

// Image normalizes a container image reference to registry/path[:tag][@digest] and returns the registry's host[:port] too.
func Image(s string) (ref, registry string, err error) {
	bad := errors.New("must be an image reference such as ghcr.io/acme/shop:1.4")
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 400 {
		return "", "", bad
	}
	if m := hubPage.FindStringSubmatch(s); m != nil { // the address of the page, which is no registry
		s = m[1] + m[3]
	}
	rest, digest, hasDigest := strings.Cut(s, "@")
	if hasDigest && !imageDigest.MatchString(digest) {
		return "", "", errors.New("the digest must be sha256: and 64 hexadecimal digits")
	}
	tag := ""
	if i := strings.LastIndex(rest, ":"); i > strings.LastIndex(rest, "/") {
		rest, tag = rest[:i], rest[i+1:]
		if !imageTag.MatchString(tag) {
			return "", "", bad
		}
	}
	registry = "docker.io"
	if first, path, ok := strings.Cut(rest, "/"); ok && (strings.ContainsAny(first, ".:") || first == "localhost") {
		registry, rest = strings.ToLower(first), path
	} else if !ok {
		rest = "library/" + rest
	}
	if !imageHost.MatchString(registry) || !imagePath.MatchString(rest) {
		return "", "", bad
	}
	if registry == "index.docker.io" || registry == "registry-1.docker.io" {
		registry = "docker.io"
	}
	host, _, _ := strings.Cut(registry, ":")
	if host == "hub.docker.com" {
		return "", "", errors.New("hub.docker.com is a web site and no registry; write the image as docker pull shows it, such as acme/shop:1.4")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return "", "", errors.New("the registry must not be on the scanner's own machine")
	}
	if a, perr := netip.ParseAddr(host); perr == nil {
		if _, err := CheckRegistryAddr(a); err != nil {
			return "", "", err
		}
	} else if last := host[strings.LastIndex(host, ".")+1:]; strings.Trim(last, "0123456789") == "" || strings.HasPrefix(last, "0x") {
		return "", "", errors.New("the registry must be a name or a complete IP address") // 127.1 is an address to some resolvers
	}
	if tag == "" && !hasDigest {
		tag = "latest"
	}
	ref = registry + "/" + rest
	if tag != "" {
		ref += ":" + tag
	}
	if hasDigest {
		ref += "@" + digest
	}
	return ref, registry, nil
}

// GitHub normalizes owner or owner/repository. Names on GitHub ignore case.
func GitHub(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "github.com/"), "/")
	owner, repo, hasRepo := strings.Cut(s, "/")
	if !ghOwner.MatchString(owner) || (hasRepo && (!ghRepo.MatchString(repo) || repo == "." || repo == "..")) {
		return "", errors.New("must be an account such as acme, or a repository such as acme/shop")
	}
	return s, nil
}
