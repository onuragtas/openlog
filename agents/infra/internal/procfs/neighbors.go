package procfs

import (
	"net/netip"
	"strconv"
	"strings"
)

// Neighbor is a complete entry of /proc/net/arp.
type Neighbor struct {
	Address   netip.Addr
	MAC       string
	Interface string
}

// arpComplete is ATF_COM: the address was resolved. ATF_PERM entries were written by a program, so they prove no machine.
const (
	arpComplete  = 0x2
	arpPermanent = 0x4
)

// ParseARP parses /proc/net/arp and leaves out entries without a hardware address.
func ParseARP(data []byte) []Neighbor {
	var out []Neighbor
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		a, err := netip.ParseAddr(f[0])
		if err != nil {
			continue // the heading
		}
		flags, err := strconv.ParseUint(strings.TrimPrefix(f[2], "0x"), 16, 32)
		if err != nil || flags&arpComplete == 0 || flags&arpPermanent != 0 || f[3] == "00:00:00:00:00:00" {
			continue
		}
		out = append(out, Neighbor{Address: a, MAC: strings.ToLower(f[3]), Interface: f[5]})
	}
	return out
}

// DefaultGateways returns the next hops of the IPv4 default routes in /proc/net/route.
func DefaultGateways(data []byte) []netip.Addr {
	var out []netip.Addr
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 8 || f[1] != "00000000" || f[7] != "00000000" {
			continue
		}
		if s, ok := decodeAddr(f[2]); ok {
			if a, err := netip.ParseAddr(s); err == nil && !a.IsUnspecified() {
				out = append(out, a)
			}
		}
	}
	return out
}

// Peer is the other end of an established TCP connection.
type Peer struct {
	Address netip.Addr
	// Port is the port this host connected to; 0 when the other side connected to us, because its port then says nothing.
	Port int
}

const tcpEstablished = "01"

// ParsePeers returns the other ends of established connections in /proc/net/tcp or tcp6. listening are the local ports that accept
// connections: a connection on one of them was opened by the other side.
func ParsePeers(data []byte, listening map[int]bool) []Peer {
	var out []Peer
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 10 || !strings.HasSuffix(f[0], ":") || f[3] != tcpEstablished {
			continue
		}
		_, localPort, ok1 := strings.Cut(f[1], ":")
		remote, remotePort, ok2 := strings.Cut(f[2], ":")
		if !ok1 || !ok2 {
			continue
		}
		s, ok := decodeAddr(remote)
		if !ok {
			continue
		}
		a, err := netip.ParseAddr(s)
		lp, err1 := strconv.ParseUint(localPort, 16, 16)
		rp, err2 := strconv.ParseUint(remotePort, 16, 16)
		if err != nil || err1 != nil || err2 != nil {
			continue
		}
		p := Peer{Address: a.Unmap(), Port: int(rp)}
		if listening[int(lp)] {
			p.Port = 0
		}
		out = append(out, p)
	}
	return out
}
