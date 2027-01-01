package security

import (
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

var machineNow = time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)

func testHost(id, mac, address string, neighbors ...HostNeighbor) HostNetwork {
	return HostNetwork{HostID: id, HostName: "name-" + id, ReportedAt: machineNow.Add(-time.Minute), Neighbors: neighbors,
		Interfaces: []HostInterface{{Name: "eth0", MAC: mac, Addresses: []string{address}}, {Name: "docker0", MAC: "02:42:00:00:00:01", Addresses: []string{"172.17.0.1/16"}}}}
}

func testNeighbor(address, mac string) HostNeighbor {
	return HostNeighbor{Address: address, MAC: mac, Interface: "eth0", Seen: []string{"neighbor"}, ConfirmedAt: machineNow.Add(-time.Hour).Format(time.RFC3339)}
}

func testPeer(address string, ports ...int) HostNeighbor {
	return HostNeighbor{Address: address, Seen: []string{"connection"}, Ports: ports}
}

const (
	macA = "00:11:22:00:00:0a"
	macB = "00:11:22:00:00:0b"
	macC = "00:11:22:00:00:0c"
	macR = "00:11:22:00:00:01" // a router
)

// look runs one reconciliation and returns the machines afterwards, the way the store keeps them.
func look(stored []*Machine, hosts ...HostNetwork) []*Machine {
	ch := reconcileMachines(stored, hostSightings(hosts, machineNow), newKnownHosts(hosts, machineNow), func(string) bool { return false }, false, machineNow)
	out := slices.DeleteFunc(slices.Clone(stored), func(m *Machine) bool { return slices.Contains(ch.Delete, m.ID) })
	for _, m := range ch.Save {
		if m.ID == "" {
			m.ID = fmt.Sprintf("m%d", len(out)+1)
			out = append(out, m)
		}
	}
	return out
}

func describe(list []*Machine) []string {
	out := []string{}
	for _, m := range list {
		s := strings.TrimSpace(m.Address.String() + " " + m.MAC)
		if m.HostID != "" {
			s += " -> " + m.HostID
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

func TestMachinesMatching(t *testing.T) {
	for name, c := range map[string]struct {
		stored []*Machine
		hosts  []HostNetwork
		want   []string
	}{
		"two hosts see one machine": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC), testNeighbor("10.0.0.2", macB)),
			testHost("h2", macB, "10.0.0.2/24", testNeighbor("10.0.0.9", macC), testNeighbor("10.0.0.1", macA))}, []string{"10.0.0.9 " + macC}},
		"several addresses are one machine": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC), testNeighbor("fd00::9", macC),
			testNeighbor("10.0.0.10", macC))}, []string{"10.0.0.9 " + macC}},
		"a connection belongs to the machine with the address": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC)),
			testHost("h2", macB, "10.1.0.2/24", testPeer("10.0.0.9", 5432))}, []string{"10.0.0.9 " + macC}},
		"another address of a host is the host": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.50", macB)), testHost("h2", macB, "10.0.0.2/24")}, []string{}},
		"the same address in another network": {nil, []HostNetwork{testHost("h1", macA, "192.168.1.1/24", testNeighbor("192.168.1.2", macC)), testHost("h2", macB, "192.168.1.2/24")},
			[]string{"192.168.1.2 " + macC}},
		"a host behind a router": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.254", macR), testNeighbor("10.0.0.2", macR)), testHost("h2", macB, "10.0.0.2/24")},
			[]string{"10.0.0.254 " + macR}},
		"a shared address of two routers": {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.254", "00:00:5e:00:01:0a"))}, []string{"10.0.0.254"}},
		"not private, and a container":    {nil, []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("203.0.113.5", macC), HostNeighbor{Address: "172.17.0.5", MAC: macB, Interface: "docker0", Seen: []string{"neighbor"}})}, []string{}},
		"a changed address is no new machine": {[]*Machine{{ID: "m1", MAC: macC, Address: netip.MustParseAddr("10.0.0.9"), LastSeenAt: machineNow.Add(-48 * time.Hour)}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.77", macC))}, []string{"10.0.0.77 " + macC}},
		"an address that went to another machine": {[]*Machine{{ID: "m1", MAC: macC, Address: netip.MustParseAddr("10.0.0.9"), LastSeenAt: machineNow.Add(-48 * time.Hour)}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macB))}, []string{"10.0.0.9 " + macB, "10.0.0.9 " + macC}},
		"the hardware address is learned later": {[]*Machine{{ID: "m1", Address: netip.MustParseAddr("10.0.0.9"), LastSeenAt: machineNow.Add(-time.Hour)}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC))}, []string{"10.0.0.9 " + macC}},
		"two entries turn out to be one": {[]*Machine{{ID: "m1", Address: netip.MustParseAddr("10.0.0.9"), LastSeenAt: machineNow.Add(-time.Hour)},
			{ID: "m2", MAC: macC, Address: netip.MustParseAddr("10.0.0.8"), LastSeenAt: machineNow.Add(-time.Hour)}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC))}, []string{"10.0.0.9 " + macC}},
		"an agent was installed": {[]*Machine{{ID: "m1", MAC: macC, Address: netip.MustParseAddr("10.0.0.9")}, {ID: "m2", Address: netip.MustParseAddr("10.0.0.8")}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.8/24"), testHost("h2", macC, "10.0.0.30/24")}, []string{"10.0.0.8 -> h1", "10.0.0.9 " + macC + " -> h2"}},
		"a host took over the address of a machine": {[]*Machine{{ID: "m1", MAC: macC, Address: netip.MustParseAddr("10.0.0.9")}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.9/24")}, []string{"10.0.0.9 " + macC}},
		"the agent is gone": {[]*Machine{{ID: "m1", MAC: macC, Address: netip.MustParseAddr("10.0.0.9"), HostID: "h9", ClosedAt: &machineNow}},
			[]HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC))}, []string{"10.0.0.9 " + macC}},
	} {
		t.Run(name, func(t *testing.T) {
			got := look(c.stored, c.hosts...)
			if d := describe(got); !reflect.DeepEqual(d, c.want) {
				t.Errorf("got %v, want %v", d, c.want)
			}
			if again := look(got, c.hosts...); !reflect.DeepEqual(describe(again), c.want) {
				t.Errorf("a second look changed it: %v", describe(again))
			}
		})
	}
}

// A router that answers for a whole network shows its own hardware address for each: these are machines, not one.
func TestMachinesProxyARP(t *testing.T) {
	var list []HostNeighbor
	for i := range maxAddrsPerMAC + 2 {
		list = append(list, testNeighbor(fmt.Sprintf("10.0.0.%d", 100+i), macR))
	}
	got := look(nil, testHost("h1", macA, "10.0.0.1/24", list...))
	if len(got) != maxAddrsPerMAC+2 || got[0].MAC != "" {
		t.Errorf("%d machines: %v", len(got), describe(got))
	}
}

func TestMachinesKeepDetails(t *testing.T) {
	got := look(nil, testHost("h1", macA, "10.0.0.1/24", HostNeighbor{Address: "10.0.0.9", MAC: macC, Interface: "eth0", Seen: []string{"neighbor", "connection"}, Gateway: true, Ports: []int{443, 22, 99999}}),
		testHost("h2", macB, "10.0.0.2/24", testNeighbor("10.0.0.9", macC)))
	if len(got) != 1 {
		t.Fatal(describe(got))
	}
	m := got[0]
	if len(m.Ports) != 2 || m.Ports[0].Port != 22 || m.Ports[0].Via != ViaConnection || !m.Gateway {
		t.Errorf("ports %+v, gateway %v", m.Ports, m.Gateway)
	}
	if len(m.SeenBy) != 2 || m.SeenBy[0].ID != "h1" || m.SeenBy[0].Name != "name-h1" || !m.SeenBy[1].LastSeenAt.Equal(machineNow.Add(-time.Hour)) {
		t.Errorf("seen by %+v", m.SeenBy)
	}
	// An old entry of a neighbour table is no sign of life now.
	if !m.LastSeenAt.Equal(machineNow.Add(-time.Minute)) {
		t.Errorf("last seen %s", m.LastSeenAt)
	}
	decided := machineNow
	m.Decision, m.Reason, m.DecidedAt = MachineNotOurs, "printer of the landlord", &decided
	got = look(got, testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.44", macC)))
	if len(got) != 1 || got[0].Decision != MachineNotOurs || got[0].Address.String() != "10.0.0.9" || len(got[0].Addresses) != 2 {
		t.Errorf("after an older sighting elsewhere: %+v", got[0])
	}
}

func TestMachinesAnnounce(t *testing.T) {
	hosts := []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC)), testHost("h2", macB, "10.0.0.2/24", testNeighbor("10.0.0.9", macC))}
	for _, c := range []struct {
		learned string
		alerts  bool
		want    bool
	}{{"", true, false}, {"h2", true, true}, {"h2", false, false}} {
		ch := reconcileMachines(nil, hostSightings(hosts, machineNow), newKnownHosts(hosts, machineNow), func(o string) bool { return o == c.learned }, c.alerts, machineNow)
		if len(ch.Save) != 1 || ch.Save[0].Announce != c.want {
			t.Errorf("learned %q, alerts %v: %+v", c.learned, c.alerts, ch.Save)
		}
	}
}

func TestMachinesLimit(t *testing.T) {
	stored := make([]*Machine, maxMachines)
	for i := range stored {
		stored[i] = &Machine{ID: fmt.Sprint(i), Address: netip.AddrFrom4([4]byte{10, 9, byte(i >> 8), byte(i)})}
	}
	hosts := []HostNetwork{testHost("h1", macA, "10.0.0.1/24", testNeighbor("10.0.0.9", macC))}
	ch := reconcileMachines(stored, hostSightings(hosts, machineNow), newKnownHosts(hosts, machineNow), func(string) bool { return false }, false, machineNow)
	if len(ch.Save) != 0 || ch.Dropped != 1 {
		t.Errorf("%d saved, %d dropped", len(ch.Save), ch.Dropped)
	}
}

func TestGuessSystem(t *testing.T) {
	ports := func(list ...int) (out []MachinePort) {
		for _, p := range list {
			out = append(out, MachinePort{Port: p})
		}
		return out
	}
	for name, c := range map[string]struct {
		m    Machine
		want string
	}{
		"nothing":                     {Machine{}, ""},
		"only a web server":           {Machine{Ports: ports(80, 443)}, ""},
		"Samba is not Windows":        {Machine{Ports: ports(22, 445), Evidence: MachineEvidence{SSHBanner: "SSH-2.0-OpenSSH_9.2p1 Debian-2+deb12u3"}}, "linux likely"},
		"Samba alone says nothing":    {Machine{Ports: ports(445)}, ""},
		"FreeBSD":                     {Machine{Evidence: MachineEvidence{SSHBanner: "SSH-2.0-OpenSSH_9.7 FreeBSD-20240806"}}, "freebsd likely"},
		"OpenSSH names no system":     {Machine{Evidence: MachineEvidence{SSHBanner: "SSH-2.0-OpenSSH_8.7"}}, "linux possible"},
		"Windows with SSH":            {Machine{Evidence: MachineEvidence{SSHBanner: "SSH-2.0-OpenSSH_for_Windows_9.5"}}, "windows likely"},
		"Windows":                     {Machine{Ports: ports(135, 445, 3389)}, "windows likely"},
		"remote desktop can be Linux": {Machine{Ports: ports(3389)}, "windows possible"},
		"a printer":                   {Machine{Ports: ports(80, 631, 9100)}, "printer likely"},
		"node_exporter":               {Machine{Ports: ports(22, 9100)}, ""},
		"the gateway":                 {Machine{Gateway: true}, "network_device possible"},
		"a gateway that is a server":  {Machine{Gateway: true, Evidence: MachineEvidence{SSHBanner: "SSH-2.0-OpenSSH_9.6p1 Ubuntu-3ubuntu13"}}, "linux likely"},
		"a hypervisor":                {Machine{Ports: ports(22, 8006), Evidence: MachineEvidence{HTTPTitle: "pve1 - Proxmox Virtual Environment"}}, "linux likely"},
	} {
		got := ""
		if g := GuessSystem(&c.m); g != nil {
			if got = g.System + " " + g.Certainty; g.Reason == "" {
				t.Errorf("%s: no reason", name)
			}
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	for mac, want := range map[string]string{"52:54:00:12:34:56": "QEMU/KVM", "6a:11:22:33:44:55": "random", macA: "", "": ""} {
		if got := MACVendor(mac); got != want {
			t.Errorf("MACVendor(%q) = %q, want %q", mac, got, want)
		}
	}
}

func TestHostNetworksOf(t *testing.T) {
	old := testHost("h4", macC, "10.5.0.1/24")
	old.ReportedAt = machineNow.Add(-25 * time.Hour)
	got := HostNetworksOf([]HostNetwork{testHost("h1", macA, "10.0.0.1/24"), testHost("h2", macB, "10.0.0.2/24"), testHost("h3", macC, "10.20.30.40/16"),
		testHost("h5", macC, "10.7.0.5/32"), testHost("h6", macC, "203.0.113.5/24"), old}, machineNow)
	want := map[netip.Prefix]int{netip.MustParsePrefix("10.0.0.0/24"): 2, netip.MustParsePrefix("10.20.30.0/24"): 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestScanCheckIgnoresDiscovery(t *testing.T) {
	if got := scanCheck(ScannerName(scantarget.ScanDiscovery), "network:10.0.0.0/24"); got != "" {
		t.Errorf("looking who is there counts as %s", got)
	}
}
