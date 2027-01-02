package kernel

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// ownAddress is an address of this machine that is not the loopback one.
func ownAddress(t *testing.T, six bool) netip.Addr {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok || n.IP.IsLoopback() || n.IP.IsLinkLocalUnicast() || (n.IP.To4() == nil) != six {
			continue
		}
		ip, _ := netip.AddrFromSlice(n.IP)
		return ip.Unmap()
	}
	t.Skipf("no address to test with (IPv6: %t); test/run.sh kernel gives the container one", six)
	return netip.Addr{}
}

// sentTo collects where this process, or another one, is said to have sent datagrams.
func sentTo(s *Source, pid int) map[netip.AddrPort]int {
	out := map[netip.AddrPort]int{}
	for quiet := 0; quiet < 2; {
		v, err := s.Read(200 * time.Millisecond)
		if err != nil {
			quiet++
			continue
		}
		if c, ok := v.(*Connect); ok && c.UDP && int(c.PID) == pid {
			out[netip.AddrPortFrom(netip.AddrFrom16(c.Addr).Unmap(), c.Port)]++
		}
	}
	return out
}

func sockaddr(a netip.AddrPort, mapped bool) unix.Sockaddr {
	if a.Addr().Is4() && !mapped {
		return &unix.SockaddrInet4{Port: int(a.Port()), Addr: a.Addr().As4()}
	}
	return &unix.SockaddrInet6{Port: int(a.Port()), Addr: a.Addr().As16()}
}

// Only what is sent is reported, once, and no answers. In both ways the programs can be attached.
func TestDatagramsInTheKernel(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL") == "" {
		t.Skip("OPENLOG_TEST_KERNEL is not set")
	}
	for _, probe := range []bool{false, true} {
		t.Run(fmt.Sprintf("probe=%t", probe), func(t *testing.T) { testDatagrams(t, probe) })
	}
}

func testDatagrams(t *testing.T, probe bool) {
	s, err := Open(Options{Connections: true, Probe: probe})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !s.UDP || s.Missing[UDP] != nil || (s.UDPNote != "") != probe {
		t.Fatalf("UDP %t, note %q, missing %v", s.UDP, s.UDPNote, s.Missing)
	}
	own4, own6 := ownAddress(t, false), ownAddress(t, true)
	want := map[netip.AddrPort]int{}
	at := func(ip string, port uint16) netip.AddrPort { return netip.AddrPortFrom(netip.MustParseAddr(ip), port) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func(six bool) int {
		family := unix.AF_INET
		if six {
			family = unix.AF_INET6
		}
		fd, err := unix.Socket(family, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
		must(err)
		if six {
			must(unix.SetsockoptInt(fd, unix.IPPROTO_IPV6, unix.IPV6_V6ONLY, 0))
		}
		return fd
	}

	// What resolvers do to find out the route: connect and close. Each address here is found nowhere else, so an event about it is a mistake.
	for _, a := range []struct {
		to     netip.AddrPort
		mapped bool
	}{{at("203.0.113.1", 53), false}, {at("203.0.113.1", 9), false}, {at("2001:db8::1", 53), false}, {at("2001:db8::1", 9), false}, {at("203.0.113.1", 54), true}} {
		fd := open(a.to.Addr().Is6() || a.mapped)
		must(unix.Connect(fd, sockaddr(a.to, a.mapped)))
		must(unix.Close(fd))
	}
	// And the real ones, which sort several addresses of a name that way.
	hosts, err := os.OpenFile("/etc/hosts", os.O_APPEND|os.O_WRONLY, 0)
	must(err)
	_, err = hosts.WriteString("\n203.0.113.2 many.example\n203.0.113.3 many.example\n2001:db8::2 many.example\n2001:db8::3 many.example\n")
	must(err)
	must(hosts.Close())
	if ips, err := (&net.Resolver{PreferGo: true}).LookupIPAddr(t.Context(), "many.example"); err != nil || len(ips) < 4 {
		t.Fatalf("%v, %v", ips, err)
	}
	libc := exec.Command("getent", "ahosts", "many.example")
	if b, err := libc.Output(); err != nil || !strings.Contains(string(b), "203.0.113.3") {
		t.Fatalf("%s, %v", b, err)
	}

	// Sent, in every way there is, several times each.
	for _, a := range []struct {
		to                netip.AddrPort
		mapped, connected bool
	}{{at("203.0.113.10", 1000), false, true}, {at("203.0.113.11", 1001), false, false}, {at("2001:db8::10", 1002), false, true}, {at("2001:db8::11", 1003), false, false},
		{at("203.0.113.12", 1004), true, true}, {at("203.0.113.13", 1005), true, false}} {
		fd := open(a.to.Addr().Is6() || a.mapped)
		if a.connected {
			must(unix.Connect(fd, sockaddr(a.to, a.mapped)))
		}
		for range 5 {
			if a.connected {
				_, err = unix.Write(fd, []byte("x"))
			} else {
				err = unix.Sendto(fd, []byte("x"), 0, sockaddr(a.to, a.mapped))
			}
			if err != nil && err != unix.ECONNREFUSED {
				t.Fatalf("%v: %v", a.to, err)
			}
		}
		must(unix.Close(fd))
		want[a.to] = 1
	}
	// Not worth a word: the host itself, multicast and broadcast.
	fd := open(false)
	must(unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_BROADCAST, 1))
	for _, ip := range []string{"127.0.0.1", "127.0.0.53", "224.0.0.251", "239.255.255.250", "255.255.255.255"} {
		_ = unix.Sendto(fd, []byte("x"), 0, sockaddr(at(ip, 1900), false))
	}
	must(unix.Close(fd))
	fd = open(true)
	for _, ip := range []string{"::1", "ff02::fb", "127.0.0.1"} {
		_ = unix.Sendto(fd, []byte("x"), 0, sockaddr(at(ip, 1900), true))
	}
	must(unix.Close(fd))

	// A server answers, on a socket of its own for each family and on one for both. The clients are programs that send, so they are reported.
	for i, x := range []struct {
		own  netip.Addr
		both bool
	}{{own4, false}, {own6, true}, {own4, true}} {
		port := uint16(5300 + i)
		server := open(x.both)
		any := netip.IPv4Unspecified()
		if x.both {
			any = netip.IPv6Unspecified()
		}
		must(unix.Bind(server, sockaddr(netip.AddrPortFrom(any, port), false)))
		client := open(x.own.Is6())
		to := netip.AddrPortFrom(x.own, port)
		for range 3 {
			must(unix.Sendto(client, []byte("question"), 0, sockaddr(to, false)))
			b := make([]byte, 100)
			_, from, err := unix.Recvfrom(server, b, 0)
			must(err)
			must(unix.Sendto(server, []byte("answer"), 0, from))
			_, _, err = unix.Recvfrom(client, b, 0)
			must(err)
		}
		want[to] = 1
		// The same server of its own accord.
		first := netip.AddrPortFrom(netip.MustParseAddr("203.0.113.20"), port)
		_ = unix.Sendto(server, []byte("x"), 0, sockaddr(first, x.both))
		if !probe { // there a port that was chosen is not looked at
			want[first] = 1
		}
		must(unix.Close(server))
		must(unix.Close(client))
	}

	got := sentTo(s, os.Getpid())
	for a, n := range want {
		if got[a] != n {
			t.Errorf("%s: %d events, want %d", a, got[a], n)
		}
		delete(got, a)
	}
	for a, n := range got {
		t.Errorf("%d events about %s, which nobody sent to or which was an answer", n, a)
	}
}

// The resolver of the C library, in a process of its own, and the limit for one process.
func TestDatagramLimitsInTheKernel(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL") == "" {
		t.Skip("OPENLOG_TEST_KERNEL is not set")
	}
	s, err := Open(Options{Connections: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	for i := range 200 {
		_ = unix.Sendto(fd, []byte("x"), 0, &unix.SockaddrInet4{Port: 2000 + i, Addr: [4]byte{203, 0, 113, 30}})
	}
	libc := exec.Command("getent", "ahosts", "many.example")
	if err := libc.Run(); err != nil {
		t.Logf("getent: %v", err)
	}
	all := map[int]int{}
	for quiet := 0; quiet < 2; {
		v, err := s.Read(200 * time.Millisecond)
		if err != nil {
			quiet++
			continue
		}
		if c, ok := v.(*Connect); ok && c.UDP {
			all[int(c.PID)]++
			if int(c.PID) == libc.Process.Pid {
				t.Errorf("getaddrinfo sent nothing: %+v", c)
			}
		}
	}
	if n := all[os.Getpid()]; n != ratePer {
		t.Errorf("%d events of one process, want %d", n, ratePer)
	}
}

// What a datagram costs more, in nanoseconds. It measures and judges nothing: OPENLOG_TEST_KERNEL_COST=1.
func TestDatagramCost(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL_COST") == "" {
		t.Skip("OPENLOG_TEST_KERNEL_COST is not set")
	}
	own := ownAddress(t, false)
	const n = 1_000_000
	flood := func() (send, answer float64) {
		server, _ := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
		client, _ := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
		defer unix.Close(server)
		defer unix.Close(client)
		to := &unix.SockaddrInet4{Port: 5400, Addr: own.As4()}
		if err := unix.Bind(server, to); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 64)
		at := time.Now()
		for range n {
			_ = unix.Sendto(client, b, unix.MSG_DONTWAIT, to)
		}
		send = float64(time.Since(at).Nanoseconds()) / n
		for {
			if _, _, err := unix.Recvfrom(server, b, unix.MSG_DONTWAIT); err != nil {
				break
			}
		}
		at = time.Now()
		for range n / 4 { // one question and one answer
			_ = unix.Sendto(client, b, 0, to)
			_, from, err := unix.Recvfrom(server, b, 0)
			if err != nil {
				t.Fatal(err)
			}
			_ = unix.Sendto(server, b, 0, from)
			_, _, _ = unix.Recvfrom(client, b, 0)
		}
		return send, float64(time.Since(at).Nanoseconds()) / (n / 4)
	}
	flood()
	for range 3 {
		s0, a0 := flood()
		for _, probe := range []bool{false, true} {
			s, err := Open(Options{Connections: true, Probe: probe})
			if err != nil {
				t.Fatal(err)
			}
			s1, a1 := flood()
			events := 0
			for _, c := range sentTo(s, os.Getpid()) {
				events += c
			}
			s.Close()
			t.Logf("probe=%t: a datagram %.0f -> %.0f ns, question and answer %.0f -> %.0f ns, %d events", probe, s0, s1, a0, a1, events)
		}
	}
}
