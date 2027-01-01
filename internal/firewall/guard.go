package firewall

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// Codes of a refusal. The consoles translate them.
const (
	RefusedInvalid   = "invalid"
	RefusedRange     = "range"
	RefusedPrivate   = "private"
	RefusedReserved  = "reserved"
	RefusedProxy     = "proxy"
	RefusedDNS       = "dns"
	RefusedOwnHost   = "own_host"
	RefusedOwnDomain = "own_domain"
	RefusedOpenlog   = "openlog"
	RefusedScanner   = "scanner"
	RefusedFirewall  = "firewall"
	RefusedYourself  = "yourself"
	RefusedProtected = "protected"
)

// Refusal says why an address is not blocked.
type Refusal struct {
	Code string
	// Detail names what it belongs to: a host, a domain, a provider, a range.
	Detail string
}

var refusalText = map[string]string{
	RefusedInvalid:   "this is not an IP address",
	RefusedRange:     "only a single address can be blocked, not a range or a list",
	RefusedPrivate:   "this is a private address; a block at the firewall is for addresses on the internet",
	RefusedReserved:  "this address is reserved for special use and is nobody's on the internet",
	RefusedProxy:     "this address belongs to a proxy that many visitors share; blocking it would shut out all of them",
	RefusedDNS:       "this is a public DNS server; blocking it breaks name resolution",
	RefusedOwnHost:   "this address belongs to one of your hosts",
	RefusedOwnDomain: "one of your domains points to this address",
	RefusedOpenlog:   "this is an address of openlog itself",
	RefusedScanner:   "this is the address of your scanner",
	RefusedFirewall:  "this is the address of the firewall itself",
	RefusedYourself:  "this is the address you are connected from; you would lock yourself out",
	RefusedProtected: "this address is in the list of protected addresses",
}

func (r *Refusal) Error() string {
	if r.Detail == "" {
		return refusalText[r.Code]
	}
	return refusalText[r.Code] + " (" + r.Detail + ")"
}

// ParseAddress accepts one address on the internet, in the form that is stored.
func ParseAddress(s string) (netip.Addr, *Refusal) {
	s = strings.TrimSpace(s)
	a, err := netip.ParseAddr(s)
	if err != nil {
		if _, perr := netip.ParsePrefix(s); perr == nil || strings.ContainsAny(s, ", ") {
			return a, &Refusal{Code: RefusedRange}
		}
		return a, &Refusal{Code: RefusedInvalid}
	}
	if a.Zone() != "" {
		return a, &Refusal{Code: RefusedPrivate}
	}
	a = a.Unmap()
	if a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() {
		return a, &Refusal{Code: RefusedPrivate}
	}
	if _, err := scantarget.CheckPublicAddr(a); err != nil {
		return a, &Refusal{Code: RefusedReserved}
	}
	return a, nil
}

type shared struct {
	code, name string
	ranges     []netip.Prefix
}

func ranges(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// sharedRanges are addresses behind which many strangers are. They are fixed here as of January 2027 and not downloaded: a list that is missing
// at the wrong moment must not let an address through, and what has been added since can go into the protected addresses.
var sharedRanges = []shared{
	{RefusedDNS, "public DNS", ranges("1.1.1.1/32", "1.0.0.1/32", "8.8.8.8/32", "8.8.4.4/32", "9.9.9.9/32", "149.112.112.112/32", "208.67.222.222/32", "208.67.220.220/32",
		"2606:4700:4700::1111/128", "2606:4700:4700::1001/128", "2001:4860:4860::8888/128", "2001:4860:4860::8844/128", "2620:fe::fe/128", "2620:fe::9/128")},
	// https://www.cloudflare.com/ips/
	{RefusedProxy, "Cloudflare", ranges("173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20",
		"188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
		"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32")},
	// https://api.fastly.com/public-ip-list
	{RefusedProxy, "Fastly", ranges("23.235.32.0/20", "43.249.72.0/22", "90.98.0.0/17", "90.98.128.0/18", "103.244.50.0/24", "103.245.222.0/23", "103.245.224.0/24",
		"104.156.80.0/20", "140.248.64.0/18", "140.248.128.0/17", "146.75.0.0/17", "151.101.0.0/16", "157.52.64.0/18", "167.82.0.0/17", "167.82.128.0/20", "167.82.160.0/20",
		"167.82.224.0/20", "172.111.64.0/18", "185.31.16.0/22", "199.27.72.0/21", "199.232.0.0/16", "2a04:4e40::/32", "2a04:4e42::/31", "2a04:4e44::/32")},
	// Google Cloud load balancers connect to their backends from these.
	{RefusedProxy, "Google Cloud Load Balancing", ranges("130.211.0.0/22", "35.191.0.0/16")},
}

// CheckShared refuses the addresses of big proxies and public DNS servers.
func CheckShared(a netip.Addr) *Refusal {
	for _, s := range sharedRanges {
		if Contains(s.ranges, a) {
			return &Refusal{Code: s.code, Detail: s.name}
		}
	}
	return nil
}

// Contains reports whether a is in one of the ranges.
func Contains(list []netip.Prefix, a netip.Addr) bool {
	for _, p := range list {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// SameNetwork reports whether two addresses are probably of the same person: the same one, or the same /64 in IPv6, where a device changes the
// other half all the time.
func SameNetwork(a, b netip.Addr) bool {
	a, b = a.Unmap().WithZone(""), b.Unmap().WithZone("")
	if a == b {
		return true
	}
	if !a.Is6() || !b.Is6() {
		return false
	}
	p, err := a.Prefix(64)
	return err == nil && p.Contains(b)
}

// MaxProtected bounds the list of protected addresses.
const MaxProtected = 200

// ParseProtected reads the addresses and ranges that are never blocked.
func ParseProtected(list []string) ([]netip.Prefix, error) {
	out := []netip.Prefix{}
	seen := map[netip.Prefix]bool{}
	for _, s := range list {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			a, aerr := netip.ParseAddr(s)
			if aerr != nil || a.Zone() != "" {
				return nil, fmt.Errorf("%.60q is neither an address nor a range", s)
			}
			a = a.Unmap()
			p = netip.PrefixFrom(a, a.BitLen())
		}
		if p.Addr().Is4In6() {
			return nil, fmt.Errorf("%.60q: write the IPv4 range", s)
		}
		if p = p.Masked(); !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) > MaxProtected {
		return nil, fmt.Errorf("at most %d protected addresses and ranges", MaxProtected)
	}
	return out, nil
}
