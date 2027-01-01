package inventory

import (
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
	"github.com/onuragtas/openlog/agents/infra/internal/procfs"
)

const tcpHead = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"

func tcpRow(local, remote, state string) string {
	return "   1: " + local + " " + remote + " " + state + " 00000000:00000000 00:00000000 00000000     0        0 9001 1 0 100 0 0 10 0\n"
}

// The host is 192.168.1.20 with a Docker bridge. It knows a gateway, a neighbour and a database behind the gateway.
func TestCollectNeighbors(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"proc/1/net/arp": "IP address       HW type     Flags       HW address            Mask     Device\n" +
			"192.168.1.1      0x1         0x2         00:11:22:33:44:01     *        eth0\n" +
			"192.168.1.30     0x1         0x2         00:11:22:33:44:30     *        vmbr0\n" +
			"192.168.1.31     0x1         0x0         00:00:00:00:00:00     *        eth0\n" + // did not answer
			"192.168.1.32     0x1         0x6         00:11:22:33:44:32     *        eth0\n" + // written by a program
			"203.0.113.9      0x1         0x2         00:11:22:33:44:99     *        eth0\n" + // public
			"172.17.0.2       0x1         0x2         02:42:ac:11:00:02     *        docker0\n" +
			"172.18.0.5       0x1         0x2         02:42:ac:12:00:05     *        br-0123456789ab\n",
		"proc/1/net/route": "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
			"eth0\t00000000\t0101A8C0\t0003\t0\t0\t0\t00000000\t0\t0\t0\n" +
			"eth0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n",
		"proc/1/net/tcp": tcpHead + tcpRow("00000000:0016", "00000000:0000", "0A") +
			tcpRow("1401A8C0:C350", "0500000A:1538", "01") + // we connected to 10.0.0.5:5432
			tcpRow("1401A8C0:0016", "1E01A8C0:D431", "01") + // 192.168.1.30 connected to our port 22
			tcpRow("1401A8C0:C351", "0600000A:1538", "02") + // 10.0.0.6 has not answered
			tcpRow("010011AC:C352", "020011AC:0050", "01") + // a container of this host
			tcpRow("1401A8C0:C353", "1401A8C0:0016", "01"), // this host itself
		"proc/1/net/tcp6": tcpHead + tcpRow("0000000000000000FFFF00001401A8C0:C360", "0000000000000000FFFF00000500000A:0050", "01"),
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := collectNeighbors(hostfs.New(root), []NetworkInterface{{Name: "eth0", Addresses: []string{"192.168.1.20/24"}}, {Name: "docker0", Addresses: []string{"172.17.0.1/16"}}},
		readARP, time.Now())
	b, _ := json.Marshal(got)
	want := `[{"address":"192.168.1.1","mac":"00:11:22:33:44:01","interface":"eth0","seen":["neighbor"],"gateway":true},` +
		`{"address":"192.168.1.30","mac":"00:11:22:33:44:30","interface":"vmbr0","seen":["neighbor","connection"]},` +
		`{"address":"10.0.0.5","seen":["connection"],"ports":[80,5432]}]`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}

func TestJoinNeighbors(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	entry := func(a, mac, ifc string, age time.Duration) kernelNeighbor {
		return kernelNeighbor{Neighbor: procfs.Neighbor{Address: netip.MustParseAddr(a), MAC: mac, Interface: ifc}, Confirmed: now.Add(-age)}
	}
	addresses := func(list []NetworkNeighbor) []string {
		out := []string{}
		for _, n := range list {
			out = append(out, n.Address)
		}
		return out
	}
	eth := NetworkInterface{Name: "eth0", Addresses: []string{"10.0.0.2/24", "fd00::2/64"}}
	table := []kernelNeighbor{entry("10.0.0.3", "a", "eth0", time.Hour), entry("10.0.0.4", "b", "eth0", 25*time.Hour), entry("fd00::3", "a", "eth0", time.Minute),
		entry("fe80::3", "a", "eth0", 0)}
	peers := []procfs.Peer{{Address: netip.MustParseAddr("10.9.0.1"), Port: 443}, {Address: netip.MustParseAddr("10.0.0.3"), Port: 22}}
	got := joinNeighbors([]NetworkInterface{eth}, table, peers, nil, now)
	// A machine the kernel has not heard from for a day is not there any more; a link-local address names no machine on its own.
	if want := []string{"fd00::3", "10.0.0.3", "10.9.0.1"}; !reflect.DeepEqual(addresses(got), want) {
		t.Errorf("got %v, want %v", addresses(got), want)
	}
	if got[1].ConfirmedAt != "2027-01-01T11:00:00Z" || !reflect.DeepEqual(got[1].Ports, []int{22}) {
		t.Errorf("10.0.0.3: %+v", got[1])
	}
	// On a Kubernetes node a connection can name a service, which is no machine. Neighbours still count.
	got = joinNeighbors([]NetworkInterface{eth, {Name: "cni0", Addresses: []string{"10.42.0.1/24"}}}, table, peers, nil, now)
	if want := []string{"fd00::3", "10.0.0.3"}; !reflect.DeepEqual(addresses(got), want) {
		t.Errorf("node: got %v, want %v", addresses(got), want)
	}
	// The limit cuts what is known least.
	many := []kernelNeighbor{entry("10.0.0.3", "a", "eth0", 0)}
	peers = nil
	for i := range 2 * maxNeighbors {
		peers = append(peers, procfs.Peer{Address: netip.AddrFrom4([4]byte{10, 8, byte(i >> 8), byte(i)})})
	}
	if got = joinNeighbors([]NetworkInterface{eth}, many, peers, nil, now); len(got) != maxNeighbors || got[0].MAC != "a" {
		t.Errorf("limit: %d, first %+v", len(got), got[0])
	}
}

func TestNeighborItems(t *testing.T) {
	d := &Data{Neighbors: []NetworkNeighbor{{Address: "10.0.0.3", Seen: []string{SeenNeighbor}}}}
	if items := d.Items(); len(items) != 1 || items[0].Category != "network_neighbor" || items[0].Key != "10.0.0.3" {
		t.Errorf("items: %+v", items)
	}
}
