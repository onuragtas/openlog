package scanner

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

type oneName struct{}

func (oneName) LookupAddr(context.Context, string) ([]string, error) {
	return []string{"nas.example.com."}, nil
}

func portOf(t *testing.T, address string) int {
	t.Helper()
	a, err := netip.ParseAddrPort(strings.TrimPrefix(strings.TrimPrefix(address, "https://"), "http://"))
	if err != nil {
		t.Fatal(err)
	}
	return int(a.Port())
}

// What a machine says about itself is read, and nothing is sent to a port that may belong to a printer.
func TestDiscoveryLook(t *testing.T) {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html><head><TITLE lang=en>\n My &amp; NAS \x1b[31m</TITLE></head>")
	})
	plain, secure := httptest.NewServer(page), httptest.NewTLSServer(page)
	defer plain.Close()
	defer secure.Close()
	listen := func(serve func(c net.Conn)) int {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = l.Close() })
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				serve(c)
			}
		}()
		return portOf(t, l.Addr().String())
	}
	ssh := listen(func(c net.Conn) { _, _ = io.WriteString(c, "SSH-2.0-OpenSSH_9.2p1 Debian-2\r\n"); _ = c.Close() })
	printed := make(chan string, 10)
	printer := listen(func(c net.Conn) { b, _ := io.ReadAll(c); printed <- string(b); _ = c.Close() })

	d := &Discovery{Rate: 1000, ports: []int{ssh, portOf(t, plain.URL), portOf(t, secure.URL), printer, 1}, ssh: []int{ssh}, plain: []int{portOf(t, plain.URL)}, tls: []int{portOf(t, secure.URL)},
		timeout: time.Second, dns: oneName{}}
	local := netip.MustParseAddr("127.0.0.1")
	got, err := d.knock(t.Context(), []netip.Addr{local}, func(int) {})
	if err != nil || got[local] == nil || len(got[local].ports) != 4 || !got[local].refused {
		t.Fatalf("answers: %+v, %v", got[local], err)
	}
	m := d.look(t.Context(), local, got[local])
	if m.SSHBanner != "SSH-2.0-OpenSSH_9.2p1 Debian-2" || m.HTTPTitle != "My & NAS [31m" || m.Name != "nas.example.com" || !slices.Contains(m.TLSNames, "example.com") {
		t.Errorf("machine: %+v", m)
	}
	select {
	case s := <-printed:
		if s != "" {
			t.Errorf("the printer printed %q", s)
		}
	case <-time.After(5 * time.Second):
		t.Error("the printer was not asked")
	}
	if len(printed) != 0 {
		t.Error("the printer was asked twice")
	}
}

func TestDiscoveryRefusesOtherNetworks(t *testing.T) {
	d := NewDiscovery(1000)
	for _, list := range [][]string{nil, {"127.0.0.0/24"}, {"8.8.8.0/24"}, {"10.0.0.0/8"}, {"10.0.0.0/24", "10.0.1.0/24"}, {"10.0.0.1"}} {
		j := &Job{Addresses: list}
		if _, err := d.Scan(t.Context(), j, func(string, int) {}); err == nil || j.machines != nil {
			t.Errorf("%v was searched", list)
		}
	}
}

func TestDiscoveryNeighbors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "arp")
	if err := os.WriteFile(file, []byte("IP address       HW type     Flags       HW address            Mask     Device\n"+
		"10.0.0.5         0x1         0x2         00:11:22:33:44:AA     *        eth0\n"+
		"10.0.0.6         0x1         0x0         00:00:00:00:00:00     *        eth0\n"+
		"10.0.1.7         0x1         0x2         00:11:22:33:44:bb     *        eth0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := (&Discovery{arp: file}).neighbors(netip.MustParsePrefix("10.0.0.0/24"))
	if len(got) != 1 || got[netip.MustParseAddr("10.0.0.5")] != "00:11:22:33:44:aa" {
		t.Errorf("neighbours: %v", got)
	}
}

func TestDiscoverySendsItsMachinesFirst(t *testing.T) {
	j := testJob()
	j.Scan = "discovery"
	f := newFakeOpenlog(t, j)
	r, _ := testRunner(f, nil)
	r.engines = map[string]Engine{"discovery": fakeEngine{func(_ context.Context, j *Job) ([]security.ResultsFinding, error) {
		j.machines = []security.ProbedMachine{{Address: "10.0.0.5", MachineEvidence: security.MachineEvidence{SSHBanner: "SSH-2.0-x"}}}
		return nil, nil
	}}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	res := f.wait(t, r, ctx)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.machines) != 1 || !strings.Contains(f.machines[0], `"address":"10.0.0.5"`) || !strings.Contains(f.machines[0], `"ssh_banner":"SSH-2.0-x"`) || res.Run.Status != security.RunComplete {
		t.Errorf("sent %v, then %+v", f.machines, res.Run)
	}
}

// Run in a container on a Docker network with other containers: OPENLOG_TEST_NETWORK is that network, and OPENLOG_TEST_EXPECT what to find,
// as "address port,port banner-part;...". OPENLOG_TEST_EXCLUDE is an address to leave out.
func TestDiscoveryLive(t *testing.T) {
	network := os.Getenv("OPENLOG_TEST_NETWORK")
	if network == "" {
		t.Skip("OPENLOG_TEST_NETWORK is not set")
	}
	d := NewDiscovery(200)
	d.dns = net.DefaultResolver
	j := &Job{Addresses: []string{network}, Exclude: []string{os.Getenv("OPENLOG_TEST_EXCLUDE")}}
	began := time.Now()
	if _, err := d.Scan(t.Context(), j, func(string, int) {}); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d machines in %s", len(j.machines), time.Since(began).Round(time.Second))
	for _, m := range j.machines {
		t.Logf("%+v", m)
		if ownAddresses()[netip.MustParseAddr(m.Address)] {
			t.Errorf("the scanner found itself at %s", m.Address)
		}
		if m.Address == os.Getenv("OPENLOG_TEST_EXCLUDE") {
			t.Errorf("%s was not left out", m.Address)
		}
	}
	for _, want := range strings.Split(os.Getenv("OPENLOG_TEST_EXPECT"), ";") {
		f := strings.Split(want, " ")
		i := slices.IndexFunc(j.machines, func(m security.ProbedMachine) bool { return m.Address == f[0] })
		if i < 0 {
			t.Errorf("%s was not found", f[0])
			continue
		}
		m := j.machines[i]
		if got := strings.Trim(strings.ReplaceAll(fmt.Sprint(m.Ports), " ", ","), "[]"); got != f[1] || !strings.Contains(m.SSHBanner+m.HTTPTitle, f[2]) || m.MAC == "" {
			t.Errorf("%s: %+v, want ports %s and %q", f[0], m, f[1], f[2])
		}
	}
}
