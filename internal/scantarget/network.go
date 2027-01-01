package scantarget

import (
	"fmt"
	"net/netip"
	"strings"
)

// minNetworkBits is the largest network one target may be: 1022 machines.
const minNetworkBits = 22

// Network normalizes a private IPv4 network whose machines are looked for (docs/contracts/discovery.md §3): 10.0.4.0/22. Networks of IPv6
// are too large to ask address by address; their machines are known from the neighbour tables of hosts.
func Network(s string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(s))
	if err != nil {
		return p, fmt.Errorf("%w: must be a network such as 10.0.4.0/24", ErrAddress)
	}
	p = p.Masked()
	switch {
	case !p.Addr().Is4():
		return p, fmt.Errorf("%w: only IPv4 networks can be searched", ErrAddress)
	case p.Bits() < minNetworkBits:
		return p, fmt.Errorf("%w: at most a /%d; add a larger network in parts", ErrAddress, minNetworkBits)
	}
	// The allowed ranges are all larger than a /22, so the first address decides for the whole network.
	if !in(p.Addr(), private) {
		return p, fmt.Errorf("%w: %s is not a private network", ErrAddress, p)
	}
	return p, nil
}

// NetworkAddrs lists the addresses of a network that may be connected to: not the network's own, the broadcast address or a metadata service.
func NetworkAddrs(p netip.Prefix) []netip.Addr {
	var out []netip.Addr
	for a := p.Addr(); p.Contains(a); a = a.Next() {
		if p.Bits() < 31 && (a == p.Addr() || !p.Contains(a.Next())) {
			continue
		}
		if b, err := CheckHostAddr(a); err == nil {
			out = append(out, b)
		}
	}
	return out
}
