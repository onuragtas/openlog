package security

import (
	"cmp"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Machines without an agent (docs/contracts/discovery.md, D-179). Hosts report what their kernel knows of other machines anyway, and the
// scanner can ask a network that an administrator named. This file decides which of these sightings are one machine, which are a host that
// has an agent, and which stored machine they belong to. It is a pure function of its input; machines_store.go keeps the result.

// Ways a machine is known.
const (
	ViaNeighbor   = "neighbor"   // in the neighbour table of a host
	ViaConnection = "connection" // at the other end of a host's open connection
	ViaProbe      = "probe"      // answered the scanner
)

// Decisions about a machine. MachineNew is the state of one without a decision.
const (
	MachineNew           = "new"
	MachineInstall       = "install"
	MachineCannotInstall = "cannot_install"
	MachineNotOurs       = "not_ours"
	MachineIgnored       = "ignored"
)

const (
	// maxMachines bounds what one organization can store: whoever holds a license key can report neighbours.
	maxMachines       = 5000
	maxMachineAddrs   = 16
	maxMachinePorts   = 32
	maxMachineSeenBy  = 20
	maxAddrsPerMAC    = 8 // more than that is a router that answers for others
	machineKeep       = 90 * 24 * time.Hour
	machineLearning   = 7 * 24 * time.Hour
	observerForgotten = 7 * 24 * time.Hour
	// hostAddressFresh is how recently a host must have reported an address for it to be the host's whatever else is seen there.
	hostAddressFresh = 24 * time.Hour
)

// HostInterface is a network interface of a host with an agent.
type HostInterface struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac"`
	Addresses []string `json:"addresses"`
}

// HostNeighbor is an item of the inventory category network_neighbor.
type HostNeighbor struct {
	Address     string   `json:"address"`
	MAC         string   `json:"mac"`
	Interface   string   `json:"interface"`
	Seen        []string `json:"seen"`
	Gateway     bool     `json:"gateway"`
	Ports       []int    `json:"ports"`
	ConfirmedAt string   `json:"confirmed_at"`
}

// HostNetwork is what the latest inventory of a host says about its networks.
type HostNetwork struct {
	HostID, HostName string
	ReportedAt       time.Time
	Interfaces       []HostInterface
	Neighbors        []HostNeighbor
}

// MachineAddress is an address a machine was seen at.
type MachineAddress struct {
	Address    string    `json:"address"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

// MachinePort is a TCP port that was open.
type MachinePort struct {
	Port       int       `json:"port"`
	Via        string    `json:"via"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

// MachineObserver is who saw a machine: a host, or the scanner in a network (ID network:<cidr>).
type MachineObserver struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Via        string    `json:"via"`
	Interface  string    `json:"interface,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

// MachineEvidence is what the scanner read from a machine. The machine wrote it.
type MachineEvidence struct {
	SSHBanner string   `json:"ssh_banner,omitempty"`
	TLSNames  []string `json:"tls_names,omitempty"`
	HTTPTitle string   `json:"http_title,omitempty"`
}

// Machine is a machine without an agent, or one that had none.
type Machine struct {
	ID            string
	MAC           string
	Address       netip.Addr
	Addresses     []MachineAddress
	FirstAddress  netip.Addr
	FirstObserver string
	Name          string
	Gateway       bool
	Ports         []MachinePort
	SeenBy        []MachineObserver
	Evidence      MachineEvidence
	ProbedAt      *time.Time
	FirstSeenAt   time.Time
	LastSeenAt    time.Time
	Announce      bool

	Decision     string
	Reason       string
	IgnoredUntil *time.Time
	DecidedEmail string
	DecidedAt    *time.Time

	// HostID is the host whose agent reports this machine now.
	HostID   string
	ClosedAt *time.Time
}

// ProbedMachine is a machine that answered the scanner.
type ProbedMachine struct {
	Address string `json:"address"`
	MAC     string `json:"mac"`
	Name    string `json:"name"` // reverse DNS
	Ports   []int  `json:"ports"`
	MachineEvidence
}

// sighting is one look at one address.
type sighting struct {
	observer MachineObserver
	addr     netip.Addr
	mac      string
	gateway  bool
	ports    []int
	at       time.Time
	probe    *ProbedMachine
}

var (
	// hostVirtualInterface are bridges and tunnels for the containers of one machine: the same addresses are on every host.
	hostVirtualInterface = regexp.MustCompile(`^(lo|docker|br-|veth|virbr|cni|flannel|cali|tunl|kube|dummy|podman|lxc|cilium|nodelocaldns)`)
	macAddress           = regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)
)

// machineMAC returns the address if it names one machine: not one that routers share to take over from each other (VRRP, HSRP), a group
// address, or none at all.
func machineMAC(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if !macAddress.MatchString(s) || s == "00:00:00:00:00:00" || strings.Contains("13579bdf", s[1:2]) {
		return ""
	}
	for _, shared := range []string{"00:00:5e:00:01:", "00:00:5e:00:02:", "00:00:0c:07:ac:", "00:00:0c:9f:f"} {
		if strings.HasPrefix(s, shared) {
			return ""
		}
	}
	return s
}

// machineAddr accepts an address a machine may be stored with: a private one.
func machineAddr(s string) (netip.Addr, bool) {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil || a.Zone() != "" {
		return a, false
	}
	a = a.Unmap()
	return a, a.IsPrivate()
}

// hostOwner is a host that reports an address.
type hostOwner struct {
	host string
	mac  string // of the interface; "" = not known
}

// knownHosts are the machines that have an agent.
type knownHosts struct {
	macs  map[string]string
	fresh map[netip.Addr][]hostOwner
	old   map[netip.Addr]string // reported, but not in the last day
}

func newKnownHosts(hosts []HostNetwork, now time.Time) *knownHosts {
	k := &knownHosts{macs: map[string]string{}, fresh: map[netip.Addr][]hostOwner{}, old: map[netip.Addr]string{}}
	for _, h := range hosts {
		for _, i := range h.Interfaces {
			if hostVirtualInterface.MatchString(i.Name) {
				continue
			}
			mac := machineMAC(i.MAC)
			if mac != "" {
				k.macs[mac] = h.HostID
			}
			for _, s := range i.Addresses {
				if p, err := netip.ParsePrefix(s); err == nil {
					s = p.Addr().String()
				}
				a, ok := machineAddr(s)
				switch {
				case !ok:
				case now.Sub(h.ReportedAt) <= hostAddressFresh:
					k.fresh[a] = append(k.fresh[a], hostOwner{h.HostID, mac})
				default:
					k.old[a] = h.HostID
				}
			}
		}
	}
	return k
}

// owner returns the host that a hardware address and an address belong to, or "". routed says that the hardware address was seen with
// other addresses too, so it is that of a router in between.
func (k *knownHosts) owner(mac string, a netip.Addr, routed bool) string {
	if h := k.macs[mac]; mac != "" && h != "" {
		return h
	}
	for _, o := range k.fresh[a] {
		// Another hardware address at the address of a host is another machine: private addresses are used again in the next network.
		if mac == "" || o.mac == "" || routed {
			return o.host
		}
	}
	if mac == "" {
		return k.old[a]
	}
	return ""
}

// hostSightings turns the inventories into sightings. Nothing in them is believed further than it can be checked: anybody with the
// license key can send one.
func hostSightings(hosts []HostNetwork, now time.Time) []sighting {
	var out []sighting
	for _, h := range hosts {
		if now.Sub(h.ReportedAt) > hostAddressFresh {
			continue
		}
		for _, n := range h.Neighbors {
			a, ok := machineAddr(n.Address)
			if !ok || hostVirtualInterface.MatchString(n.Interface) {
				continue
			}
			s := sighting{observer: MachineObserver{ID: h.HostID, Name: h.HostName, Via: ViaConnection, Interface: oneLine(n.Interface, 50)}, addr: a, mac: machineMAC(n.MAC),
				gateway: n.Gateway, ports: n.Ports, at: h.ReportedAt}
			if slices.Contains(n.Seen, ViaNeighbor) {
				s.observer.Via = ViaNeighbor
				// An open connection is a sign of life at the time of the report, an entry of the table at the time it was confirmed.
				if at, err := time.Parse(time.RFC3339, n.ConfirmedAt); err == nil && at.Before(s.at) && !slices.Contains(n.Seen, ViaConnection) {
					s.at = at
				}
			}
			if s.at.After(now) {
				s.at = now
			}
			if now.Sub(s.at) > machineKeep {
				continue
			}
			s.at = s.at.UTC().Truncate(time.Microsecond)
			out = append(out, s)
		}
	}
	return out
}

// machineGroup are sightings of one machine.
type machineGroup struct {
	mac  string
	list []sighting
}

func (g *machineGroup) addrs() map[netip.Addr]bool {
	out := map[netip.Addr]bool{}
	for _, s := range g.list {
		out[s.addr] = true
	}
	return out
}

func (g *machineGroup) latest() *sighting {
	best := &g.list[0]
	for i := range g.list {
		if s := &g.list[i]; s.at.After(best.at) || (s.at.Equal(best.at) && (s.addr.Is4() && !best.addr.Is4() || s.addr.Is4() == best.addr.Is4() && s.addr.Less(best.addr))) {
			best = s
		}
	}
	return best
}

// groupSightings puts together what is one machine: the same hardware address, or without one the same address. What belongs to a host
// with an agent is left out.
func groupSightings(list []sighting, known *knownHosts) []machineGroup {
	// A router that answers for a whole network, or passes its packets on, shows one hardware address for many.
	perMAC := map[string]map[netip.Addr]bool{}
	for _, s := range list {
		if s.mac != "" {
			if perMAC[s.mac] == nil {
				perMAC[s.mac] = map[netip.Addr]bool{}
			}
			perMAC[s.mac][s.addr] = true
		}
	}
	byMAC, byAddr := map[string]*machineGroup{}, map[netip.Addr]*machineGroup{}
	var loose []sighting
	for _, s := range list {
		same := 0 // addresses of the same family: one of each is usual for one machine
		for a := range perMAC[s.mac] {
			if a.Is4() == s.addr.Is4() {
				same++
			}
		}
		if known.owner(s.mac, s.addr, same > 1) != "" {
			continue
		}
		if s.mac == "" || (same > maxAddrsPerMAC && s.addr.Is4()) {
			s.mac = ""
			loose = append(loose, s)
			continue
		}
		g := byMAC[s.mac]
		if g == nil {
			g = &machineGroup{mac: s.mac}
			byMAC[s.mac] = g
		}
		g.list = append(g.list, s)
	}
	for _, g := range byMAC {
		at := g.latest().at
		for a := range g.addrs() {
			if o := byAddr[a]; o == nil || at.After(o.latest().at) || (at.Equal(o.latest().at) && g.mac < o.mac) {
				byAddr[a] = g
			}
		}
	}
	for _, s := range loose {
		g := byAddr[s.addr]
		if g == nil {
			g = &machineGroup{}
			byAddr[s.addr] = g
		}
		g.list = append(g.list, s)
	}
	seen := map[*machineGroup]bool{}
	var out []machineGroup
	for _, m := range []map[*machineGroup]bool{groupSet(byMAC), groupSet(byAddr)} {
		for g := range m {
			if !seen[g] {
				seen[g] = true
				out = append(out, *g)
			}
		}
	}
	slices.SortFunc(out, func(a, b machineGroup) int {
		return cmp.Or(a.latest().addr.Compare(b.latest().addr), cmp.Compare(a.mac, b.mac))
	})
	return out
}

func groupSet[K comparable](m map[K]*machineGroup) map[*machineGroup]bool {
	out := map[*machineGroup]bool{}
	for _, g := range m {
		out[g] = true
	}
	return out
}

// machineChanges are what reconciling found out. Save holds new machines (without an ID) and changed ones.
type machineChanges struct {
	Save    []*Machine
	Delete  []string // rows that turned out to be another one
	Dropped int      // new machines beyond maxMachines
}

// reconcileMachines brings the stored machines up to date. learned says whether an observer has been looking for long enough; alerts
// whether new machines are to be announced.
func reconcileMachines(stored []*Machine, list []sighting, known *knownHosts, learned func(observer string) bool, alerts bool, now time.Time) machineChanges {
	var out machineChanges
	byMAC, byAddr := map[string]*Machine{}, map[netip.Addr][]*Machine{}
	for _, m := range stored {
		if m.MAC != "" {
			byMAC[m.MAC] = m
		}
		byAddr[m.Address] = append(byAddr[m.Address], m)
	}
	latest := func(a netip.Addr, unnamed bool) *Machine {
		var best *Machine
		for _, m := range byAddr[a] {
			if (!unnamed || m.MAC == "") && (best == nil || m.LastSeenAt.After(best.LastSeenAt)) {
				best = m
			}
		}
		return best
	}
	touched, deleted := map[*Machine]bool{}, map[*Machine]bool{}
	total := len(stored)
	for _, g := range groupSightings(list, known) {
		var m *Machine
		if g.mac == "" {
			m = latest(g.latest().addr, false)
		} else {
			m = byMAC[g.mac]
			for a := range g.addrs() {
				// Known by its address until now; from now on by its hardware address too.
				u := latest(a, true)
				if u == nil || deleted[u] || u == m {
					continue
				}
				if m == nil {
					m = u
					continue
				}
				absorb(m, u)
				deleted[u] = true
				out.Delete = append(out.Delete, u.ID)
			}
		}
		if m != nil && deleted[m] {
			continue
		}
		if m == nil {
			if total++; total > maxMachines {
				out.Dropped++
				continue
			}
			s := g.latest()
			m = &Machine{FirstSeenAt: s.at, FirstAddress: s.addr, FirstObserver: s.observer.ID, Address: s.addr}
			for i := range g.list {
				if o := g.list[i].observer.ID; learned(o) {
					m.FirstObserver, m.Announce = o, alerts
				}
			}
		}
		m.update(&g)
		touched[m] = true
	}
	for _, m := range stored {
		if touched[m] || deleted[m] || m.HostID != "" {
			continue
		}
		if h := known.owner(m.MAC, m.Address, false); h != "" {
			m.HostID, m.ClosedAt = h, &now
			touched[m] = true
		}
	}
	for m := range touched {
		if !deleted[m] {
			out.Save = append(out.Save, m)
		}
	}
	slices.SortFunc(out.Save, func(a, b *Machine) int {
		return cmp.Or(cmp.Compare(a.ID, b.ID), a.Address.Compare(b.Address), cmp.Compare(a.MAC, b.MAC))
	})
	slices.Sort(out.Delete)
	return out
}

// absorb moves what is known about the same machine from u into m.
func absorb(m, u *Machine) {
	if u.FirstSeenAt.Before(m.FirstSeenAt) {
		m.FirstSeenAt = u.FirstSeenAt
	}
	if m.Decision == "" && u.Decision != "" {
		m.Decision, m.Reason, m.IgnoredUntil, m.DecidedEmail, m.DecidedAt = u.Decision, u.Reason, u.IgnoredUntil, u.DecidedEmail, u.DecidedAt
	}
	m.Ports = mergePorts(m.Ports, u.Ports)
	m.SeenBy = mergeObservers(m.SeenBy, u.SeenBy)
}

// update adds sightings to a machine.
func (m *Machine) update(g *machineGroup) {
	if g.mac != "" {
		m.MAC = g.mac
	}
	// An address was this machine's until something else is seen there; the list says when.
	last := g.latest()
	if !last.at.Before(m.LastSeenAt) {
		m.Address, m.LastSeenAt = last.addr, last.at
	}
	if last.at.Before(m.FirstSeenAt) {
		m.FirstSeenAt = last.at
	}
	m.HostID, m.ClosedAt = "", nil
	if slices.ContainsFunc(g.list, func(s sighting) bool { return s.probe == nil }) { // a probe does not know gateways
		m.Gateway = slices.ContainsFunc(g.list, func(s sighting) bool { return s.gateway })
	}
	for i := range g.list {
		s := &g.list[i]
		m.Addresses = mergeAddresses(m.Addresses, MachineAddress{s.addr.String(), s.at})
		o := s.observer
		o.Name, o.LastSeenAt = oneLine(o.Name, 300), s.at
		m.SeenBy = mergeObservers(m.SeenBy, []MachineObserver{o})
		via := ViaConnection
		if s.probe != nil {
			via = ViaProbe
			// The probe says what is open now; what it asked for and found closed is closed.
			m.Ports = slices.DeleteFunc(m.Ports, func(p MachinePort) bool { return p.Via == ViaProbe && !p.LastSeenAt.After(s.at) })
			m.Evidence, m.ProbedAt = s.probe.MachineEvidence, &s.at
			if s.probe.Name != "" {
				m.Name = s.probe.Name
			}
		}
		var ports []MachinePort
		for _, p := range s.ports {
			if p > 0 && p < 65536 {
				ports = append(ports, MachinePort{p, via, s.at})
			}
		}
		m.Ports = mergePorts(m.Ports, ports)
	}
}

func mergeAddresses(list []MachineAddress, x MachineAddress) []MachineAddress {
	list = slices.Clone(list)
	if i := slices.IndexFunc(list, func(o MachineAddress) bool { return o.Address == x.Address }); i < 0 {
		list = append(list, x)
	} else if x.LastSeenAt.After(list[i].LastSeenAt) {
		list[i] = x
	}
	slices.SortStableFunc(list, func(a, b MachineAddress) int {
		return cmp.Or(b.LastSeenAt.Compare(a.LastSeenAt), cmp.Compare(a.Address, b.Address))
	})
	return list[:min(len(list), maxMachineAddrs)]
}

// portStale is when a connection that was seen no longer says that the port is open.
const portStale = 30 * 24 * time.Hour

func mergePorts(list, more []MachinePort) []MachinePort {
	list = slices.Clone(list)
	var newest time.Time
	for _, x := range more {
		if i := slices.IndexFunc(list, func(o MachinePort) bool { return o.Port == x.Port }); i < 0 {
			list = append(list, x)
		} else if !x.LastSeenAt.Before(list[i].LastSeenAt) {
			list[i] = x
		}
	}
	for _, x := range list {
		newest = later(newest, x.LastSeenAt)
	}
	list = slices.DeleteFunc(list, func(p MachinePort) bool { return newest.Sub(p.LastSeenAt) > portStale })
	slices.SortFunc(list, func(a, b MachinePort) int {
		return cmp.Or(b.LastSeenAt.Compare(a.LastSeenAt), cmp.Compare(a.Port, b.Port))
	})
	list = list[:min(len(list), maxMachinePorts)]
	slices.SortFunc(list, func(a, b MachinePort) int { return cmp.Compare(a.Port, b.Port) })
	return list
}

func mergeObservers(list, more []MachineObserver) []MachineObserver {
	list = slices.Clone(list)
	for _, x := range more {
		if i := slices.IndexFunc(list, func(o MachineObserver) bool { return o.ID == x.ID }); i < 0 {
			list = append(list, x)
		} else if !x.LastSeenAt.Before(list[i].LastSeenAt) {
			list[i] = x
		}
	}
	slices.SortStableFunc(list, func(a, b MachineObserver) int {
		return cmp.Or(b.LastSeenAt.Compare(a.LastSeenAt), cmp.Compare(a.ID, b.ID))
	})
	return list[:min(len(list), maxMachineSeenBy)]
}
