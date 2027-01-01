package sensor

import (
	"cmp"
	"net/netip"
	"slices"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/kernel"
	"github.com/onuragtas/openlog/agents/security/internal/send"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Who connects to this host from the internet. The kernel counts, and here the counts are added up and sent every few minutes, one event for each program and port. Whether
// an address is expected, such as that of a proxy in front of the host, is openlog's to say.
const (
	inboundRead = 20 * time.Second
	inboundSend = 5 * time.Minute
	// maxInboundKept bounds what is kept between two reports.
	maxInboundKept = 50_000
)

type inboundKey struct {
	place kernel.Place
	ip    netip.Addr
}

type inbound struct {
	read, sent time.Time
	seen       map[inboundKey]uint64
}

var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

func publicAddr(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedSpace.Contains(ip)
}

func public(s string) bool {
	ip, err := netip.ParseAddr(s)
	return err == nil && publicAddr(ip.Unmap())
}

// accepted adds what the kernel counted since the last call, and reports now and then. It belongs to the goroutine that reads the kernel's events.
func (s *Sensor) accepted(src *kernel.Source, now time.Time) {
	b := &s.inbound
	if b.sent.IsZero() {
		b.sent = now
	}
	if now.Sub(b.read) < inboundRead {
		return
	}
	b.read = now
	b.add(src.Accepted())
	if now.Sub(b.sent) < inboundSend {
		return
	}
	b.sent = now
	if len(b.seen) == 0 {
		return
	}
	seen := b.seen
	b.seen = nil
	places := map[kernel.Place]bool{}
	for k := range seen {
		places[k.place] = true
	}
	events := sumInbound(seen, kernel.Listeners("/proc", places))
	s.mu.Lock()
	for i := range events {
		s.push(send.Event{Kind: sensorevent.KindInbound, At: now, Body: events[i]})
	}
	s.mu.Unlock()
}

func (b *inbound) add(list []kernel.Accepted) {
	for _, a := range list {
		if !publicAddr(a.IP) {
			continue
		}
		ip := a.IP
		if ip.Is6() { // one customer has a /64
			p, _ := ip.Prefix(64)
			ip = p.Addr()
		}
		if b.seen == nil {
			b.seen = map[inboundKey]uint64{}
		}
		k := inboundKey{kernel.Place{NetNs: a.NetNs, Port: a.Port}, ip}
		if _, ok := b.seen[k]; !ok && len(b.seen) >= maxInboundKept {
			continue
		}
		b.seen[k] += a.Count
	}
}

// sumInbound makes one report of each program and port. What happens in a network no process of this host is in belongs to another machine.
func sumInbound(seen map[inboundKey]uint64, who map[kernel.Place]kernel.Listener) []sensorevent.Inbound {
	type program struct {
		name      string
		port      uint16
		container bool
	}
	sums := map[program]map[netip.Addr]uint64{}
	for k, n := range seen {
		l, ok := who[k.place]
		if !ok {
			continue
		}
		p := program{l.Program, k.place.Port, l.Container}
		if sums[p] == nil {
			sums[p] = map[netip.Addr]uint64{}
		}
		sums[p][k.ip] += n
	}
	var out []sensorevent.Inbound
	for p, ips := range sums {
		x := sensorevent.Inbound{Program: p.name, Port: p.port, Container: p.container, Addresses: len(ips), Sources: []sensorevent.InboundSource{}}
		for ip, n := range ips {
			s := ip.String()
			if ip.Is6() {
				s += "/64"
			}
			x.Connections += n
			x.Sources = append(x.Sources, sensorevent.InboundSource{IP: s, Count: n})
		}
		slices.SortFunc(x.Sources, func(a, b sensorevent.InboundSource) int {
			return cmp.Or(cmp.Compare(a.Count, b.Count), cmp.Compare(a.IP, b.IP))
		})
		x.Sources = x.Sources[:min(len(x.Sources), sensorevent.MaxInboundSources)]
		out = append(out, x)
	}
	slices.SortFunc(out, func(a, b sensorevent.Inbound) int {
		return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.Program, b.Program))
	})
	return out
}
