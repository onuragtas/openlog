package inventory

import (
	"encoding/binary"
	"net/netip"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
)

func neighborMessage(family byte, state uint16, flags byte, attrs ...[]byte) []byte {
	body := make([]byte, ndmsgLen)
	body[0], body[10] = family, flags
	binary.NativeEndian.PutUint32(body[4:], 2)
	binary.NativeEndian.PutUint16(body[8:], state)
	for i, v := range attrs {
		a := make([]byte, 4, 4+len(v))
		binary.NativeEndian.PutUint16(a, uint16(4+len(v)))
		binary.NativeEndian.PutUint16(a[2:], uint16(i+1)) // NDA_DST, NDA_LLADDR, NDA_CACHEINFO
		a = append(a, v...)
		for len(a)%4 != 0 {
			a = append(a, 0)
		}
		body = append(body, a...)
	}
	h := make([]byte, syscall.NLMSG_HDRLEN)
	binary.NativeEndian.PutUint32(h, uint32(len(h)+len(body)))
	binary.NativeEndian.PutUint16(h[4:], syscall.RTM_NEWNEIGH)
	return append(h, body...)
}

func TestParseNeighborDump(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	mac := []byte{0, 0x11, 0x22, 0x33, 0x44, 0x55}
	age := make([]byte, 16)
	binary.NativeEndian.PutUint32(age, 60*userHZ)
	v4, v6 := netip.MustParseAddr("10.0.0.3").AsSlice(), netip.MustParseAddr("fd00::3").AsSlice()
	var rib []byte
	for _, m := range [][]byte{
		neighborMessage(syscall.AF_INET, nudStale, 0, v4, mac, age),
		neighborMessage(syscall.AF_INET6, nudReachable, 0, v6, mac, age),
		neighborMessage(syscall.AF_INET, 0x01, 0, v4, mac, age),                // incomplete
		neighborMessage(syscall.AF_INET, 0x20, 0, v4, mac, age),                // failed
		neighborMessage(syscall.AF_INET, 0x80, 0, v4, mac, age),                // permanent
		neighborMessage(syscall.AF_INET, nudReachable, ntfProxy, v4, mac),      // this host answers for it
		neighborMessage(syscall.AF_INET, nudReachable, 0, v4, make([]byte, 6)), // no hardware address
		neighborMessage(syscall.AF_BRIDGE, nudReachable, 0, v4, mac),
	} {
		rib = append(rib, m...)
	}
	got, err := parseNeighborDump(rib, now, func(i int) string { return map[int]string{2: "eth0"}[i] })
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
	for i, want := range []string{"10.0.0.3", "fd00::3"} {
		if n := got[i]; n.Address.String() != want || n.MAC != "00:11:22:33:44:55" || n.Interface != "eth0" || !n.Confirmed.Equal(now.Add(-time.Minute)) {
			t.Errorf("entry %d: %+v", i, n)
		}
	}
	// What is cut off must not crash the agent.
	for i := range rib {
		_, _ = parseNeighborDump(rib[:i], now, func(int) string { return "" })
	}
}

// Run in a container next to another one that it has talked to: OPENLOG_TEST_NEIGHBOR is that one's address.
func TestKernelNeighborsLive(t *testing.T) {
	want := os.Getenv("OPENLOG_TEST_NEIGHBOR")
	if want == "" {
		t.Skip("OPENLOG_TEST_NEIGHBOR is not set")
	}
	for name, table := range map[string]func(*hostfs.FS) []kernelNeighbor{"netlink": kernelNeighbors, "arp": readARP} {
		found := false
		for _, n := range table(hostfs.New("/")) {
			t.Logf("%s: %+v", name, n)
			found = found || (n.Address.String() == want && n.MAC != "" && n.Interface != "" && (name == "arp" || time.Since(n.Confirmed) < 5*time.Minute))
		}
		if !found {
			t.Errorf("%s: %s is not in the neighbour table", name, want)
		}
	}
}
