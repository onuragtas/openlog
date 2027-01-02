package scanner

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// dnsServer answers on the loopback interface with what change makes of the answer of an open resolver; false = it says nothing.
func dnsServer(t *testing.T, change func(m *dnsmessage.Message) bool) (port uint16, asked *atomic.Int64, name *atomic.Value) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	asked, name = &atomic.Int64{}, &atomic.Value{}
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var q dnsmessage.Message
			if q.Unpack(buf[:n]) != nil || !q.RecursionDesired || len(q.Questions) != 1 {
				continue
			}
			asked.Add(1)
			name.Store(q.Questions[0].Name.String())
			a := dnsmessage.Message{Header: dnsmessage.Header{ID: q.ID, Response: true, RecursionAvailable: true}, Questions: q.Questions, Answers: []dnsmessage.Resource{{
				Header: dnsmessage.ResourceHeader{Name: q.Questions[0].Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}, Body: &dnsmessage.AResource{A: [4]byte{93, 184, 215, 14}}}}}
			if change == nil || change(&a) {
				b, _ := a.Pack()
				_, _ = pc.WriteTo(b, from)
			}
		}
	}()
	return uint16(pc.LocalAddr().(*net.UDPAddr).Port), asked, name //nolint:gosec // a port
}

func TestOpenResolver(t *testing.T) {
	refuse := func(code dnsmessage.RCode) func(*dnsmessage.Message) bool {
		return func(m *dnsmessage.Message) bool { m.RCode, m.Answers = code, nil; return true }
	}
	here := func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}
	for _, c := range []struct {
		name     string
		ref      string
		change   func(*dnsmessage.Message) bool
		addrs    func(context.Context, string) ([]netip.Addr, error)
		found    bool
		unjudged bool
		asked    int64
		question string
	}{
		{name: "open", found: true, asked: 1, question: "example.com."},
		{name: "open, and the domain is the one that is asked for", ref: "ns1.example.com", found: true, asked: 1, question: "iana.org."},
		{name: "refuses", change: refuse(dnsmessage.RCodeRefused), asked: 1},
		{name: "knows its own names only", change: refuse(dnsmessage.RCodeSuccess), asked: 1},
		{name: "no recursion", change: func(m *dnsmessage.Message) bool { m.RecursionAvailable = false; return true }, asked: 1},
		{name: "answers with a private address", change: func(m *dnsmessage.Message) bool {
			m.Answers[0].Body = &dnsmessage.AResource{A: [4]byte{10, 0, 0, 1}}
			return true
		}, asked: 1},
		{name: "silent", change: func(*dnsmessage.Message) bool { return false }, asked: 2},
		{name: "the name has no public address", addrs: func(context.Context, string) ([]netip.Addr, error) { return nil, errors.New("private") }, unjudged: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			port, asked, question := dnsServer(t, c.change)
			d := NewDomain(records{}, "")
			if d.dnsPort != 53 {
				t.Error("not the port of DNS")
			}
			d.dnsPort, d.addrs = port, here
			if c.addrs != nil {
				d.addrs = c.addrs
			}
			ref := c.ref
			if ref == "" {
				ref = "ns1.acme-dns.com"
			}
			s := &domainScan{d: d, name: ref}
			s.openResolver(t.Context())
			if len(s.list) > 0 != c.found || len(s.notJudged) > 0 != c.unjudged || asked.Load() != c.asked {
				t.Fatalf("%+v, not judged %v, asked %d times", s.list, s.notJudged, asked.Load())
			}
			if c.found {
				f := s.list[0]
				if f.RuleID != "domain.open-resolver" || f.Severity != "high" || f.Item != "53/udp" || !strings.Contains(f.Evidence[0].Text, "127.0.0.1") || question.Load() != c.question {
					t.Errorf("%+v, asked for %v", f, question.Load())
				}
			}
		})
	}
}

func TestOpenResolverOfAScannerThatCannotSend(t *testing.T) {
	for err, want := range map[error]bool{&net.OpError{Op: "dial", Err: syscall.ENETUNREACH}: true, &net.OpError{Op: "read", Err: syscall.ECONNREFUSED}: false, nil: false} {
		if cannotSend(err) != want {
			t.Errorf("%v", err)
		}
	}
}
