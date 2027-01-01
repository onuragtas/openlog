package kernel

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Place is a port in a network.
type Place struct {
	NetNs uint32
	Port  uint16
}

// Listener is the program that listens somewhere.
type Listener struct {
	Program   string // "" when it ended meanwhile
	Container bool
}

// Listeners finds out who listens in the places. A place in a network that no process is in is not in the answer. It looks at every process that is in one of the networks,
// so it is asked every few minutes and not for every connection.
func Listeners(proc string, places map[Place]bool) map[Place]Listener {
	networks := map[uint32]map[string]Place{} // network -> socket -> place
	for p := range places {
		networks[p.NetNs] = nil
	}
	out := map[Place]Listener{}
	entries, err := os.ReadDir(proc)
	if err != nil {
		return out
	}
	own := depth(filepath.Join(proc, "self"))
	for _, e := range entries {
		if e.Name()[0] < '0' || e.Name()[0] > '9' {
			continue
		}
		dir := filepath.Join(proc, e.Name())
		var st syscall.Stat_t
		if syscall.Stat(filepath.Join(dir, "ns/net"), &st) != nil {
			continue
		}
		ns := uint32(st.Ino)
		sockets, wanted := networks[ns]
		if !wanted {
			continue
		}
		if sockets == nil { // the first process of this network
			sockets = map[string]Place{}
			for _, t := range []string{"net/tcp", "net/tcp6"} {
				listening(filepath.Join(dir, t), func(port uint16, inode string) {
					if p := (Place{ns, port}); places[p] {
						sockets[inode] = p
						out[p] = Listener{}
					}
				})
			}
			networks[ns] = sockets
			for p := range places {
				if _, ok := out[p]; !ok && p.NetNs == ns {
					out[p] = Listener{}
				}
			}
		}
		fds, err := os.ReadDir(filepath.Join(dir, "fd"))
		if err != nil {
			continue
		}
		for _, fd := range fds {
			l, err := os.Readlink(filepath.Join(dir, "fd", fd.Name()))
			if err != nil || !strings.HasPrefix(l, "socket:[") {
				continue
			}
			p, ok := sockets[strings.TrimSuffix(strings.TrimPrefix(l, "socket:["), "]")]
			if !ok || out[p].Program != "" && out[p].Program != "/usr/lib/systemd/systemd" { // systemd holds the sockets of services it starts on demand
				continue
			}
			if exe, err := os.Readlink(filepath.Join(dir, "exe")); err == nil {
				out[p] = Listener{Program: clip(strings.TrimSuffix(exe, " (deleted)")), Container: depth(dir) > own}
			}
		}
	}
	return out
}

// depth is how many PID namespaces a process is in.
func depth(dir string) int {
	b, err := os.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		return 0
	}
	for l := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(l, "NSpid:"); ok {
			return len(strings.Fields(v))
		}
	}
	return 0
}

func listening(table string, fn func(port uint16, inode string)) {
	f, err := os.Open(table)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		w := strings.Fields(sc.Text())
		if len(w) < 10 || w[3] != "0A" {
			continue
		}
		_, p, _ := strings.Cut(w[1], ":")
		if port, err := strconv.ParseUint(p, 16, 16); err == nil {
			fn(uint16(port), w[9])
		}
	}
}
