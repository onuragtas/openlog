package auth

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ParseCIDRs parses a list of CIDRs or single addresses.
func ParseCIDRs(items []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !strings.Contains(s, "/") {
			a, err := netip.ParseAddr(s)
			if err != nil {
				return nil, fmt.Errorf("invalid address %q", s)
			}
			out = append(out, netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q", s)
		}
		out = append(out, p.Masked())
	}
	return out, nil
}

// ClientIP returns the client address of r. X-Forwarded-For is honoured only
// when the direct peer is a trusted proxy; then the right-most address that
// is not a trusted proxy is used (left-most entries are client-controlled).
func ClientIP(r *http.Request, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	peer = peer.Unmap()
	if !isTrusted(peer, trusted) {
		return peer.String()
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		a, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		a = a.Unmap()
		if !isTrusted(a, trusted) {
			return a.String()
		}
	}
	return peer.String()
}

func isTrusted(a netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// ForwardingHeaders are what proxies add to say who asked them.
var forwardingHeaders = []string{"X-Forwarded-For", "X-Real-Ip", "Forwarded"}

// Forwarded reports whether r carries a proxy's word about the client, and which header does.
func Forwarded(r *http.Request) (string, bool) {
	for _, h := range forwardingHeaders {
		if r.Header.Get(h) != "" {
			return h, true
		}
	}
	return "", false
}

// peerAddr is the address r's connection comes from.
func peerAddr(r *http.Request) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a, err := netip.ParseAddr(host)
	return a.Unmap(), err == nil
}

// UntrustedProxy returns the peer of r when it forwards for others and is not in trusted. Then the address of every client is the
// proxy's.
func UntrustedProxy(r *http.Request, trusted []netip.Prefix) (peer netip.Addr, header string, ok bool) {
	h, fwd := Forwarded(r)
	if !fwd {
		return netip.Addr{}, "", false
	}
	a, valid := peerAddr(r)
	return a, h, valid && !isTrusted(a, trusted)
}

// behindUnknownProxy is UntrustedProxy for a peer on this machine or a private network. Anybody can send the header; from there
// it is almost always a proxy that OPENLOG_API_TRUSTED_PROXIES should name.
func behindUnknownProxy(r *http.Request, trusted []netip.Prefix) bool {
	a, _, ok := UntrustedProxy(r, trusted)
	return ok && (a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast())
}
