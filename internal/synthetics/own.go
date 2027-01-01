package synthetics

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// errOwnService is returned when a check's address is one of openlog's own databases or the cloud metadata service.
var errOwnService = errors.New("checks cannot reach openlog's own databases and internal ports, or link-local addresses such as the cloud metadata service")

// metadataAddrs are metadata services outside the link-local range (AWS over IPv6, Alibaba Cloud).
var metadataAddrs = []netip.Addr{netip.MustParseAddr("fd00:ec2::254"), netip.MustParseAddr("100.100.100.200")}

// OwnService is something openlog itself connects to and a check must not.
type OwnService struct {
	Host string
	// Ports are the ports to refuse when the service runs on this machine, where other things may be worth checking. On any
	// other machine every port of the host is refused.
	Ports []uint16
}

// ServiceAt returns the service at a "host:port" address; more are further ports the same service listens on by default.
func ServiceAt(address string, more ...uint16) OwnService {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return OwnService{Host: address, Ports: more}
	}
	s := OwnService{Host: host, Ports: slices.Clone(more)}
	if n, err := strconv.ParseUint(port, 10, 16); err == nil {
		s.Ports = append(s.Ports, uint16(n))
	}
	return s
}

const (
	ownRefresh = time.Minute
	ownLookup  = 2 * time.Second
)

// OwnServices tells whether an address belongs to openlog's own installation. Members choose what a check connects to, and the
// databases hold the data of every organization, so they stay out of reach also where private networks are allowed.
type OwnServices struct {
	services []OwnService
	lookup   func(ctx context.Context, host string) ([]netip.Addr, error)
	local    func() []netip.Addr
	now      func() time.Time

	mu     sync.Mutex
	until  time.Time
	byHost map[string][]netip.Addr
	locals []netip.Addr
}

// NewOwnServices creates the guard for services.
func NewOwnServices(services ...OwnService) *OwnServices {
	o := &OwnServices{lookup: func(ctx context.Context, host string) ([]netip.Addr, error) {
		return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	}, local: interfaceAddrs, now: time.Now, byHost: map[string][]netip.Addr{}}
	for _, s := range services {
		if s.Host = strings.TrimSuffix(strings.ToLower(s.Host), "."); s.Host == "" {
			s.Host = "localhost"
		}
		o.services = append(o.services, s)
	}
	return o
}

func interfaceAddrs() []netip.Addr {
	var out []netip.Addr
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok {
			if ip, ok := netip.AddrFromSlice(n.IP); ok {
				out = append(out, ip.Unmap())
			}
		}
	}
	return out
}

// refresh resolves the services again once a minute: containers change their addresses. A name that does not resolve keeps the
// addresses it had.
func (o *OwnServices) refresh() {
	if o.now().Before(o.until) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), ownLookup)
	defer cancel()
	failed := false
	for _, s := range o.services {
		if a, err := netip.ParseAddr(s.Host); err == nil {
			o.byHost[s.Host] = []netip.Addr{a.Unmap()}
			continue
		}
		as, err := o.lookup(ctx, s.Host)
		if err != nil || len(as) == 0 {
			failed = true
			continue
		}
		for i := range as {
			as[i] = as[i].Unmap()
		}
		o.byHost[s.Host] = as
	}
	o.locals = o.local()
	o.until = o.now().Add(ownRefresh)
	if failed {
		o.until = o.now().Add(ownLookup)
	}
}

// Blocks reports whether a check must not connect to a:port.
func (o *OwnServices) Blocks(a netip.Addr, port uint16) bool {
	a = a.Unmap().WithZone("")
	if a.IsLinkLocalUnicast() || slices.Contains(metadataAddrs, a) {
		return true
	}
	if o == nil {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.refresh()
	here := func(a netip.Addr) bool { return a.IsLoopback() || a.IsUnspecified() || slices.Contains(o.locals, a) }
	for _, s := range o.services {
		for _, sa := range o.byHost[s.Host] {
			switch {
			case here(sa):
				// One machine has many addresses: loopback and its own network address reach the same listener.
				if here(a) && slices.Contains(s.Ports, port) {
					return true
				}
			case sa == a:
				return true
			}
		}
	}
	return false
}
