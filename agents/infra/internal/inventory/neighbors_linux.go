package inventory

import (
	"encoding/binary"
	"net"
	"net/netip"
	"os"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
	"github.com/onuragtas/openlog/agents/infra/internal/procfs"
)

// kernelNeighbors reads the neighbour table. Netlink also has IPv6 and says when the kernel last heard from a machine; it answers for the
// agent's own network namespace, so an agent in a container with another one reads the host's /proc instead.
func kernelNeighbors(fs *hostfs.FS) []kernelNeighbor {
	if !fs.IsHostRoot() {
		host, err1 := fs.Readlink(fs.ProcSelf() + "/ns/net")
		own, err2 := os.Readlink("/proc/self/ns/net")
		if err1 != nil || err2 != nil || host != own {
			return readARP(fs)
		}
	}
	rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_UNSPEC)
	if err != nil {
		return readARP(fs)
	}
	names := map[int]string{}
	out, err := parseNeighborDump(rib, time.Now(), func(index int) string {
		if _, ok := names[index]; !ok {
			if i, err := net.InterfaceByIndex(index); err == nil {
				names[index] = i.Name
			} else {
				names[index] = ""
			}
		}
		return names[index]
	})
	if err != nil {
		return readARP(fs)
	}
	return out
}

// From linux/neighbour.h; package syscall has none of it.
const (
	ndmsgLen      = 12
	ndaDst        = 1
	ndaLLAddr     = 2
	ndaCacheInfo  = 3
	nudReachable  = 0x02
	nudStale      = 0x04
	nudDelay      = 0x08
	nudProbe      = 0x10
	ntfProxy      = 0x08
	userHZ        = 100 // the unit of nda_cacheinfo on every architecture Go runs on
	nudHasAnswers = nudReachable | nudStale | nudDelay | nudProbe
)

// parseNeighborDump reads the answer to RTM_GETNEIGH. Entries that were never answered, or were written by a program, are left out.
func parseNeighborDump(rib []byte, now time.Time, name func(index int) string) ([]kernelNeighbor, error) {
	msgs, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return nil, err
	}
	var out []kernelNeighbor
	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWNEIGH || len(m.Data) < ndmsgLen {
			continue
		}
		d := m.Data
		index, state, flags := int(int32(binary.NativeEndian.Uint32(d[4:]))), binary.NativeEndian.Uint16(d[8:]), d[10]
		if (d[0] != syscall.AF_INET && d[0] != syscall.AF_INET6) || state&nudHasAnswers == 0 || flags&ntfProxy != 0 {
			continue
		}
		var n kernelNeighbor
		for a := d[ndmsgLen:]; len(a) >= 4; {
			l, kind := int(binary.NativeEndian.Uint16(a)), binary.NativeEndian.Uint16(a[2:])
			if l < 4 || l > len(a) {
				break
			}
			v := a[4:l]
			switch kind {
			case ndaDst:
				n.Address, _ = netip.AddrFromSlice(v)
			case ndaLLAddr:
				if len(v) == 6 {
					n.MAC = net.HardwareAddr(v).String()
				}
			case ndaCacheInfo:
				if len(v) >= 4 {
					n.Confirmed = now.Add(-time.Duration(binary.NativeEndian.Uint32(v)) * time.Second / userHZ)
				}
			}
			a = a[min((l+3)&^3, len(a)):]
		}
		if !n.Address.IsValid() || n.MAC == "" || n.MAC == "00:00:00:00:00:00" {
			continue
		}
		n.Neighbor = procfs.Neighbor{Address: n.Address, MAC: n.MAC, Interface: name(index)}
		out = append(out, n)
	}
	return out, nil
}
