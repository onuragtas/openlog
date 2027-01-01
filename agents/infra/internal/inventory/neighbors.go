package inventory

import (
	"cmp"
	"net/netip"
	"regexp"
	"slices"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
	"github.com/onuragtas/openlog/agents/infra/internal/procfs"
)

// CategoryNetworkNeighbor are other machines on this host's networks, as its kernel already knows them (D-179). Nothing is sent to find
// them: the neighbour table and the table of open connections are read.
const CategoryNetworkNeighbor = "network_neighbor"

const (
	maxNeighbors     = 512
	maxNeighborPorts = 16
	// neighborMaxAge leaves out what the kernel has not heard from for a day: it keeps entries of machines that are long gone.
	neighborMaxAge = 24 * time.Hour
)

// How a neighbour is known.
const (
	SeenNeighbor   = "neighbor"   // the kernel resolved its hardware address
	SeenConnection = "connection" // there is an open TCP connection
)

// NetworkNeighbor is the body of a "network_neighbor" item.
type NetworkNeighbor struct {
	Address   string `json:"address"`
	MAC       string `json:"mac,omitempty"`
	Interface string `json:"interface,omitempty"`
	// Seen: neighbor, connection.
	Seen []string `json:"seen"`
	// Gateway: the default route goes through it.
	Gateway bool `json:"gateway,omitempty"`
	// Ports this host has an open connection to.
	Ports []int `json:"ports,omitempty"`
	// ConfirmedAt is when the kernel last heard from it; absent when the kernel does not say.
	ConfirmedAt string `json:"confirmed_at,omitempty"`

	confirmed time.Time
}

// kernelNeighbor is an entry of the kernel's neighbour table.
type kernelNeighbor struct {
	procfs.Neighbor
	Confirmed time.Time // zero = not known
}

var (
	// containerInterface are bridges and tunnels for containers and virtual machines of this host alone. What is behind them is part of
	// this host and not another machine. A bridge with another name (vmbr0 of Proxmox) connects to the real network.
	containerInterface = regexp.MustCompile(`^(lo$|docker|br-[0-9a-f]{12}$|veth|virbr|cni|flannel|cali|tunl|kube|dummy|podman|lxc|lxdbr|cilium|nodelocaldns|weave|antrea|ovn)`)
	// clusterInterface: this host is a Kubernetes node. Connections to a service show the service's address, which no machine has.
	clusterInterface = regexp.MustCompile(`^(cni|flannel|cali|tunl|kube|cilium|nodelocaldns|weave|antrea|ovn)`)
)

// collectNeighbors reads the other machines this host knows. interfaces are the host's own.
func collectNeighbors(fs *hostfs.FS, interfaces []NetworkInterface, table func(*hostfs.FS) []kernelNeighbor, now time.Time) []NetworkNeighbor {
	var peers []procfs.Peer
	listening := map[int]bool{}
	for _, s := range ReadSockets(fs) {
		if s.Protocol == "tcp" {
			listening[s.Port] = true
		}
	}
	for _, f := range []string{"tcp", "tcp6"} {
		if b, err := fs.ReadFile(fs.ProcSelf() + "/net/" + f); err == nil {
			peers = append(peers, procfs.ParsePeers(b, listening)...)
		}
	}
	var gateways []netip.Addr
	if b, err := fs.ReadFile(fs.ProcSelf() + "/net/route"); err == nil {
		gateways = procfs.DefaultGateways(b)
	}
	return joinNeighbors(interfaces, table(fs), peers, gateways, now)
}

func readARP(fs *hostfs.FS) []kernelNeighbor {
	b, err := fs.ReadFile(fs.ProcSelf() + "/net/arp")
	if err != nil {
		return nil
	}
	var out []kernelNeighbor
	for _, n := range procfs.ParseARP(b) {
		out = append(out, kernelNeighbor{Neighbor: n})
	}
	return out
}

func joinNeighbors(interfaces []NetworkInterface, table []kernelNeighbor, peers []procfs.Peer, gateways []netip.Addr, now time.Time) []NetworkNeighbor {
	own := map[netip.Addr]bool{}
	var inside []netip.Prefix // networks of containers on this host
	node := false
	for _, i := range interfaces {
		node = node || clusterInterface.MatchString(i.Name)
		for _, s := range i.Addresses {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				continue
			}
			own[p.Addr().Unmap()] = true
			if containerInterface.MatchString(i.Name) {
				inside = append(inside, p.Masked())
			}
		}
	}
	// IsPrivate: 10/8, 172.16/12, 192.168/16 and fc00::/7.
	skip := func(a netip.Addr) bool {
		return !a.IsPrivate() || own[a] || slices.ContainsFunc(inside, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	found := map[netip.Addr]*NetworkNeighbor{}
	entry := func(a netip.Addr) *NetworkNeighbor {
		n := found[a]
		if n == nil {
			n = &NetworkNeighbor{Address: a.String(), Seen: []string{}, Gateway: slices.Contains(gateways, a)}
			found[a] = n
		}
		return n
	}
	for _, k := range table {
		a := k.Address.Unmap().WithZone("")
		if containerInterface.MatchString(k.Interface) || skip(a) || (!k.Confirmed.IsZero() && now.Sub(k.Confirmed) > neighborMaxAge) {
			continue
		}
		n := entry(a)
		if n.MAC != "" && !k.Confirmed.After(n.confirmed) {
			continue // the same address on two interfaces
		}
		n.MAC, n.Interface, n.confirmed, n.Seen = k.MAC, k.Interface, k.Confirmed, []string{SeenNeighbor}
		n.ConfirmedAt = ""
		if !k.Confirmed.IsZero() {
			n.ConfirmedAt = k.Confirmed.UTC().Format(time.RFC3339)
		}
	}
	for _, p := range peers {
		if skip(p.Address) || (node && found[p.Address] == nil) {
			continue
		}
		n := entry(p.Address)
		if !slices.Contains(n.Seen, SeenConnection) {
			n.Seen = append(n.Seen, SeenConnection)
		}
		if p.Port > 0 && len(n.Ports) < maxNeighborPorts && !slices.Contains(n.Ports, p.Port) {
			n.Ports = append(n.Ports, p.Port)
		}
	}
	out := make([]NetworkNeighbor, 0, len(found))
	for _, n := range found {
		slices.Sort(n.Ports)
		out = append(out, *n)
	}
	// What is known best comes first, so that the limit cuts the rest.
	rank := func(n NetworkNeighbor) int {
		switch {
		case n.Gateway:
			return 0
		case n.MAC != "":
			return 1
		}
		return 2
	}
	slices.SortFunc(out, func(a, b NetworkNeighbor) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), b.confirmed.Compare(a.confirmed), cmp.Compare(a.Address, b.Address))
	})
	return out[:min(len(out), maxNeighbors)]
}
