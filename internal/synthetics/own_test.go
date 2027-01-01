package synthetics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestOwnServicesBlocks(t *testing.T) {
	now := time.Unix(0, 0)
	dns := map[string]string{"clickhouse": "172.18.0.3", "localhost": "127.0.0.1", "shared": "10.0.0.7"}
	o := NewOwnServices(ServiceAt("clickhouse:9000", 8123), ServiceAt("localhost:5432"), ServiceAt("shared:9092"), ServiceAt(":9464"))
	o.now = func() time.Time { return now }
	o.local = func() []netip.Addr {
		return []netip.Addr{netip.MustParseAddr("10.0.0.7"), netip.MustParseAddr("127.0.0.1")}
	}
	o.lookup = func(_ context.Context, h string) ([]netip.Addr, error) {
		if a, ok := dns[h]; ok {
			return []netip.Addr{netip.MustParseAddr(a)}, nil
		}
		return nil, errors.New("no such host")
	}
	check := func(addr string, port uint16, want bool) {
		t.Helper()
		if got := o.Blocks(netip.MustParseAddr(addr), port); got != want {
			t.Errorf("Blocks(%s, %d) = %v, want %v", addr, port, got, want)
		}
	}
	check("172.18.0.3", 8123, true)
	check("172.18.0.3", 4444, true) // another machine: every port
	check("::ffff:172.18.0.3", 8123, true)
	check("172.18.0.4", 8123, false)
	check("127.0.0.1", 5432, true)
	check("::1", 5432, true)
	check("0.0.0.0", 5432, true)
	check("10.0.0.7", 5432, true) // the machine's own address reaches the same listener
	check("10.0.0.7", 9464, true)
	check("127.0.0.1", 9092, true)
	check("127.0.0.1", 8081, false) // something else on this machine
	check("10.0.0.7", 443, false)
	check("169.254.169.254", 80, true)
	check("fe80::1%eth0", 80, true)
	check("fd00:ec2::254", 80, true)

	// A container that got a new address is found again; while its name does not resolve, the last address stays refused.
	dns["clickhouse"] = "172.18.0.9"
	now = now.Add(2 * time.Minute)
	check("172.18.0.9", 8123, true)
	delete(dns, "clickhouse")
	now = now.Add(2 * time.Minute)
	check("172.18.0.9", 8123, true)
}

// A check against openlog's own database is refused for every network check, also where private networks are allowed, and a
// redirect does not get around it.
func TestCheckerRefusesOwnServices(t *testing.T) {
	hit := false
	db := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hit = true }))
	defer db.Close()
	target := strings.TrimPrefix(db.URL, "http://")
	front := httptest.NewServer(http.RedirectHandler(db.URL, http.StatusFound))
	defer front.Close()
	c := NewChecker(CheckerOptions{AllowPrivateNetworks: true, Own: NewOwnServices(ServiceAt(target))})
	for name, in := range map[string]Input{
		"http":     {Type: TypeHTTP, URL: db.URL, Method: "GET", TimeoutMs: 2000, ExpectedStatus: []int{200}},
		"redirect": {Type: TypeHTTP, URL: front.URL, Method: "GET", TimeoutMs: 2000, ExpectedStatus: []int{200}},
		"tcp":      {Type: TypeTCP, Target: target, TimeoutMs: 2000},
		"tls":      {Type: TypeTLS, Target: target, TimeoutMs: 2000},
	} {
		r := c.Run(context.Background(), Due{Check: Check{Input: in}})
		if r.Success || r.ErrorKind != ErrorBlocked {
			t.Errorf("%s: success=%v kind=%q message=%q, want blocked", name, r.Success, r.ErrorKind, r.Error)
		}
	}
	if hit {
		t.Error("a request reached the database")
	}
}

// The message of a failed assertion is readable by every member: it must not carry what the response said.
func TestAssertionMessageHidesTheValue(t *testing.T) {
	msg := assert(Input{AssertionType: AssertJSONPath, AssertionPath: "data.0", AssertionValue: "-"}, []byte(`{"data":["secret row"]}`))
	if msg == "" || strings.Contains(msg, "secret") {
		t.Fatalf("message %q", msg)
	}
}
