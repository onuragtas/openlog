package scanner

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Discovery asks who is on a private network that an administrator named (docs/contracts/discovery.md §3, D-179). It opens a few TCP
// connections to each address and reads what a visitor is told without asking: the SSH greeting, the certificate and the title of the
// start page. It tries no hole and no password.
type Discovery struct {
	// Rate is connections per second.
	Rate int

	// For tests.
	ports []int
	// What is sent to an open port. Nothing goes to any other: a printer prints whatever arrives at 9100.
	ssh, plain, tls []int
	timeout         time.Duration
	arp             string
	dns             interface {
		LookupAddr(ctx context.Context, addr string) ([]string, error)
	}
}

// discoveryPorts are those that tell most about what a machine is.
var discoveryPorts = []int{22, 80, 135, 443, 445, 631, 3306, 3389, 5432, 6379, 8006, 8080, 8443, 9100}

const (
	discoveryTimeout = 1500 * time.Millisecond
	discoveryWorkers = 64
	// A network where nearly every address answers has something in between that answers for all of them.
	everywhereShare = 0.9
	everywhereMin   = 50
)

// NewDiscovery creates the engine.
func NewDiscovery(rate int) *Discovery {
	return &Discovery{Rate: rate, ports: discoveryPorts, ssh: []int{22}, plain: []int{80, 8080}, tls: []int{443, 8006, 8443}, timeout: discoveryTimeout, arp: "/proc/net/arp", dns: net.DefaultResolver}
}

// Status implements Engine.
func (d *Discovery) Status(context.Context) security.ScannerEngine {
	return security.ScannerEngine{Name: "Network discovery", Ready: true}
}

// answer is what one address did.
type answer struct {
	ports   []int
	refused bool // it said no, so somebody is there
}

// Scan implements Engine. What it finds are machines and not findings; they are left in the job.
func (d *Discovery) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	if len(j.Addresses) != 1 {
		return nil, errors.New("openlog named no network")
	}
	// Checked here too: openlog's word is not enough to connect to somewhere else.
	network, err := scantarget.Network(j.Addresses[0])
	if err != nil {
		return nil, err
	}
	all := scantarget.NetworkAddrs(network)
	self := ownAddresses()
	targets := slices.DeleteFunc(slices.Clone(all), func(a netip.Addr) bool { return self[a] || slices.Contains(j.Exclude, a.String()) })
	answers, err := d.knock(ctx, targets, func(done int) {
		report("looking for machines in "+network.String(), 2+done*68/max(1, len(targets)*len(d.ports)))
	})
	if err != nil {
		return nil, err
	}
	macs := d.neighbors(network)
	found := map[netip.Addr]*answer{}
	refusedOnly := 0
	for a, x := range answers {
		if len(x.ports) > 0 {
			found[a] = x
		} else if x.refused {
			refusedOnly++
		}
	}
	var problem error
	if open := len(found); open >= everywhereMin && float64(open) > everywhereShare*float64(len(targets)) {
		return nil, incomplete("%d of %d addresses answered, so something on the way answers for machines that do not exist; nothing was recorded", open, len(targets))
	}
	if refusedOnly >= everywhereMin && float64(refusedOnly+len(found)) > everywhereShare*float64(len(targets)) {
		problem = incomplete("%d addresses without an open port refused connections, so a firewall on the way refuses for machines that do not exist; those were left out", refusedOnly)
	} else {
		for a, x := range answers {
			if len(x.ports) == 0 && x.refused {
				found[a] = x
			}
		}
	}
	// On its own network the scanner's kernel has found out who is there, also where every port is closed.
	for _, a := range targets {
		if macs[a] != "" && found[a] == nil {
			found[a] = &answer{}
		}
	}
	list := make([]netip.Addr, 0, len(found))
	for a := range found {
		list = append(list, a)
	}
	slices.SortFunc(list, netip.Addr.Compare)
	j.machines = make([]security.ProbedMachine, len(list))
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		done int
		next = make(chan int)
	)
	for range min(16, len(list)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				m := d.look(ctx, list[i], found[list[i]])
				m.MAC = macs[list[i]]
				mu.Lock()
				j.machines[i] = m
				done++
				report("reading what the machines say about themselves", 70+done*28/len(list))
				mu.Unlock()
			}
		}()
	}
	for i := range list {
		next <- i // look returns at once when ctx is done
	}
	close(next)
	wg.Wait()
	return nil, problem
}

// ownAddresses are the scanner's own: it would find itself.
func ownAddresses() map[netip.Addr]bool {
	out := map[netip.Addr]bool{}
	list, _ := net.InterfaceAddrs()
	for _, a := range list {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			out[p.Addr().Unmap()] = true
		}
	}
	return out
}

// knock connects to every port of every address, port by port, so that one machine does not get all its connections at once.
func (d *Discovery) knock(ctx context.Context, targets []netip.Addr, progress func(done int)) (map[netip.Addr]*answer, error) {
	type try struct {
		addr netip.Addr
		port int
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		out   = map[netip.Addr]*answer{}
		queue = make(chan try)
		local error
	)
	dialer := net.Dialer{Timeout: d.timeout}
	for range discoveryWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range queue {
				c, err := dialer.DialContext(ctx, "tcp", netip.AddrPortFrom(t.addr, uint16(t.port)).String())
				if err == nil {
					_ = c.Close()
				}
				mu.Lock()
				switch {
				case err == nil:
					if out[t.addr] == nil {
						out[t.addr] = &answer{}
					}
					out[t.addr].ports = append(out[t.addr].ports, t.port)
				case errors.Is(err, syscall.ECONNREFUSED):
					if out[t.addr] == nil {
						out[t.addr] = &answer{}
					}
					out[t.addr].refused = true
				case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EMFILE), errors.Is(err, syscall.ENFILE), errors.Is(err, syscall.EADDRNOTAVAIL),
					errors.Is(err, syscall.EACCES), errors.Is(err, syscall.EPERM):
					local = err // says something about this machine and nothing about the other
				}
				mu.Unlock()
			}
		}()
	}
	tick := time.NewTicker(time.Second / time.Duration(max(1, d.Rate)))
	defer tick.Stop()
	done := 0
send:
	for _, port := range d.ports {
		for _, a := range targets {
			select {
			case <-ctx.Done():
				break send
			case <-tick.C:
			}
			select {
			case <-ctx.Done():
				break send
			case queue <- try{a, port}:
			}
			if done++; done%50 == 0 {
				progress(done)
			}
		}
	}
	close(queue)
	wg.Wait()
	for _, x := range out {
		slices.Sort(x.ports)
	}
	if local != nil && len(out) == 0 {
		return nil, fmt.Errorf("the scanner cannot connect to this network: %w", local)
	}
	return out, nil // stopped early: what was found until then is kept, and the runner says that it was stopped
}

// neighbors reads the hardware addresses that the scanner's kernel learned. In a container with a network of its own there are none of the
// machines behind the router.
func (d *Discovery) neighbors(network netip.Prefix) map[netip.Addr]string {
	out := map[netip.Addr]string{}
	b, err := os.ReadFile(d.arp)
	if err != nil {
		return out
	}
	for line := range strings.Lines(string(b)) {
		f := strings.Fields(line)
		if len(f) < 6 || f[3] == "00:00:00:00:00:00" {
			continue
		}
		a, err := netip.ParseAddr(f[0])
		flags, ferr := strconv.ParseUint(strings.TrimPrefix(f[2], "0x"), 16, 32)
		if err == nil && ferr == nil && flags&0x2 != 0 && network.Contains(a) {
			out[a] = strings.ToLower(f[3])
		}
	}
	return out
}

// look reads what a machine says about itself.
func (d *Discovery) look(ctx context.Context, a netip.Addr, x *answer) security.ProbedMachine {
	m := security.ProbedMachine{Address: a.String(), Ports: append([]int{}, x.ports...)}
	if ctx.Err() != nil {
		return m
	}
	dctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	if names, err := d.dns.LookupAddr(dctx, a.String()); err == nil && len(names) > 0 {
		slices.Sort(names)
		m.Name = security.Clean(strings.TrimSuffix(names[0], "."), 253)
	}
	cancel()
	for _, p := range x.ports {
		at := netip.AddrPortFrom(a, uint16(p)).String()
		switch {
		case slices.Contains(d.ssh, p):
			m.SSHBanner = d.greeting(ctx, at)
		case slices.Contains(d.plain, p) && m.HTTPTitle == "":
			m.HTTPTitle, _ = d.title(ctx, "http://"+at)
		case slices.Contains(d.tls, p):
			title, names := d.title(ctx, "https://"+at)
			if m.HTTPTitle == "" || p == 8006 {
				m.HTTPTitle = title
			}
			if len(m.TLSNames) == 0 {
				m.TLSNames = names
			}
		}
	}
	return m
}

// greeting reads the line an SSH server sends first. Nothing is sent to it.
func (d *Discovery) greeting(ctx context.Context, at string) string {
	dialer := net.Dialer{Timeout: d.timeout}
	c, err := dialer.DialContext(ctx, "tcp", at)
	if err != nil {
		return ""
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	line, _ := bufio.NewReader(io.LimitReader(c, 255)).ReadString('\n')
	if !strings.HasPrefix(line, "SSH-") {
		return ""
	}
	return security.Clean(line, 255)
}

var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// title reads the start page, without following it anywhere else, and the names in the certificate.
func (d *Discovery) title(ctx context.Context, address string) (title string, names []string) {
	t := &http.Transport{DisableKeepAlives: true, TLSHandshakeTimeout: 3 * time.Second, DialContext: (&net.Dialer{Timeout: d.timeout}).DialContext,
		// Whose certificate it is matters here, not whether it is valid.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS10, VerifyConnection: func(s tls.ConnectionState) error { //nolint:gosec // see above
			if len(s.PeerCertificates) > 0 {
				c := s.PeerCertificates[0]
				names = append([]string{c.Subject.CommonName}, c.DNSNames...)
			}
			return nil
		}}}
	hc := &http.Client{Transport: t, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/", nil)
	if err != nil {
		return "", nil
	}
	req.Header.Set("User-Agent", "openlog-scanner")
	if res, err := hc.Do(req); err == nil {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		_ = res.Body.Close()
		if x := titleTag.FindSubmatch(b); x != nil {
			title = security.Clean(strings.Join(strings.Fields(html.UnescapeString(string(bytes.ToValidUTF8(x[1], nil)))), " "), 200)
		}
	}
	clean := []string{}
	for _, n := range names {
		if n = security.Clean(n, 253); n != "" && !slices.Contains(clean, n) && len(clean) < 5 {
			clean = append(clean, n)
		}
	}
	return title, clean
}
