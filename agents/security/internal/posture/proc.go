package posture

import (
	"bufio"
	"encoding/json"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// process is a running process as /proc shows it.
type process struct {
	pid, ppid int
	comm      string
	args      []string
	// container is the id of the container it runs in, "" on the host itself.
	container string
	started   time.Time
}

func (p *process) title() string { return strings.Join(p.args, " ") }

var containerID = regexp.MustCompile(`[0-9a-f]{64}`)

const maxArgs = 64 << 10

// procs lists the processes. Kernel threads, which have no arguments, are left out.
func (h *Host) procs() ([]process, error) {
	entries, err := os.ReadDir(h.abs("/proc"))
	if err != nil {
		return nil, err
	}
	boot := h.bootTime()
	// A sensor that runs in a container takes that container for its host.
	own := ""
	if b, err := readPlain(h.abs("/proc/1/cgroup"), maxConfig); err == nil {
		own = lastID(string(b))
	}
	var out []process
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		dir := h.abs(path.Join("/proc", e.Name()))
		cmd, err := readPlain(filepath.Join(dir, "cmdline"), maxArgs)
		if err != nil || len(cmd) == 0 {
			continue
		}
		p := process{pid: pid, args: strings.Split(strings.TrimRight(string(cmd), "\x00"), "\x00")}
		stat, err := readPlain(filepath.Join(dir, "stat"), 4096)
		if err != nil {
			continue
		}
		// "pid (comm) S ppid ...": comm may hold blanks and brackets.
		s := string(stat)
		i, j := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
		if i < 0 || j < i {
			continue
		}
		p.comm = s[i+1 : j]
		if f := strings.Fields(s[j+1:]); len(f) > 19 {
			p.ppid, _ = strconv.Atoi(f[1])
			ticks, _ := strconv.ParseInt(f[19], 10, 64)
			p.started = boot.Add(time.Duration(ticks) * time.Second / 100) // USER_HZ is 100 on every architecture there is a sensor for
		}
		if b, err := readPlain(filepath.Join(dir, "cgroup"), maxConfig); err == nil {
			if id := lastID(string(b)); id != own {
				p.container = id
			}
		}
		out = append(out, p)
	}
	h.pace()
	return out, nil
}

// lastID is the innermost container a cgroup file names.
func lastID(s string) string {
	l := containerID.FindAllString(s, -1)
	if len(l) == 0 {
		return ""
	}
	return l[len(l)-1]
}

func (h *Host) bootTime() time.Time {
	b, err := readPlain(h.abs("/proc/stat"), 16<<20)
	if err != nil {
		return time.Time{}
	}
	for l := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(l, "btime "); ok {
			n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			return time.Unix(n, 0)
		}
	}
	return time.Time{}
}

// procRoot is the root directory of a process, in which its paths are meant.
func (h *Host) procRoot(p *process) string {
	if p.container == "" {
		return h.Root
	}
	return h.abs(path.Join("/proc", strconv.Itoa(p.pid), "root"))
}

func (h *Host) environ(p *process) map[string]string {
	out := map[string]string{}
	b, err := readPlain(h.abs(path.Join("/proc", strconv.Itoa(p.pid), "environ")), 1<<20)
	if err != nil {
		return out
	}
	for kv := range strings.SplitSeq(string(b), "\x00") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			out[k] = v
		}
	}
	return out
}

// ---- containers ----

// container is a running container.
type container struct {
	id, name string
	image    string
	// pid is its first process.
	pid int
	// created and started are zero when the runtime is not Docker.
	created, started time.Time
	// ports are the ports Docker publishes, by the port inside. portsKnown is false for another runtime.
	ports      map[uint16][]netip.AddrPort
	portsKnown bool
}

// containers describes the containers the processes belong to, by id. The runtime is not asked, because whoever may ask it is root: Docker writes down what is needed here.
func (h *Host) containers(procs []process) map[string]*container {
	out := map[string]*container{}
	for i := range procs {
		p := &procs[i]
		if p.container == "" {
			continue
		}
		c := out[p.container]
		if c == nil {
			c = &container{id: p.container, name: p.container[:12], pid: p.pid}
			out[p.container] = c
			h.docker(c)
		} else if p.pid < c.pid {
			c.pid = p.pid
		}
		if !c.portsKnown && (c.started.IsZero() || p.started.Before(c.started)) {
			c.started = p.started
		}
	}
	return out
}

// dockerRoot is where Docker keeps its files.
func (h *Host) dockerRoot() string {
	var cfg struct {
		DataRoot string `json:"data-root"`
	}
	if s, err := h.read("/etc/docker/daemon.json"); err == nil && json.Unmarshal([]byte(s), &cfg) == nil && path.IsAbs(cfg.DataRoot) {
		return cfg.DataRoot
	}
	return "/var/lib/docker"
}

func (h *Host) docker(c *container) {
	b, err := readPlain(h.abs(path.Join(h.dockerRoot(), "containers", c.id, "config.v2.json")), 8<<20)
	if err != nil {
		return
	}
	// The file holds the environment as well. Only what is named here is kept.
	var cfg struct {
		Name    string
		Created time.Time
		State   struct{ StartedAt time.Time }
		Config  struct{ Image string }
		// Ports are null while nothing is published.
		NetworkSettings struct {
			Ports map[string][]struct{ HostIp, HostPort string } //nolint:revive // Docker's name
		}
	}
	if json.Unmarshal(b, &cfg) != nil {
		return
	}
	if n := strings.TrimPrefix(cfg.Name, "/"); n != "" {
		c.name = n
	}
	c.image, c.created, c.started, c.portsKnown, c.ports = cfg.Config.Image, cfg.Created, cfg.State.StartedAt, true, map[uint16][]netip.AddrPort{}
	for inside, list := range cfg.NetworkSettings.Ports {
		n, proto, _ := strings.Cut(inside, "/")
		port, err := strconv.ParseUint(n, 10, 16)
		if err != nil || proto != "tcp" {
			continue
		}
		for _, b := range list {
			ip, err := netip.ParseAddr(b.HostIp)
			if err != nil {
				ip = netip.IPv4Unspecified()
			}
			if hp, err := strconv.ParseUint(b.HostPort, 10, 16); err == nil {
				c.ports[uint16(port)] = append(c.ports[uint16(port)], netip.AddrPortFrom(ip, uint16(hp)))
			}
		}
	}
}

// upperDir is the directory that holds what the container wrote, "" when it has none that can be read.
func (h *Host) upperDir(c *container) string {
	b, err := readPlain(h.abs(path.Join("/proc", strconv.Itoa(c.pid), "mountinfo")), 4<<20)
	if err != nil {
		return ""
	}
	for l := range strings.Lines(string(b)) {
		left, right, ok := strings.Cut(l, " - ")
		f, r := strings.Fields(left), strings.Fields(right)
		if !ok || len(f) < 5 || len(r) < 3 || f[4] != "/" || r[0] != "overlay" {
			continue
		}
		for opt := range strings.SplitSeq(r[2], ",") {
			if dir, ok := strings.CutPrefix(opt, "upperdir="); ok {
				if !path.IsAbs(dir) { // Docker shortens a long list of layers by working in this directory
					dir = path.Join(h.dockerRoot(), "overlay2", dir)
				}
				return h.abs(dir)
			}
		}
	}
	return ""
}

// ---- sockets ----

// listening returns the TCP addresses the processes listen on. They share one network.
func (h *Host) listening(pids ...int) ([]netip.AddrPort, error) {
	inodes := map[string]bool{}
	for _, pid := range pids {
		dir := h.abs(path.Join("/proc", strconv.Itoa(pid), "fd"))
		fds, err := os.ReadDir(dir)
		if err != nil {
			if pid != pids[0] && gone(err) {
				continue
			}
			return nil, err
		}
		for _, fd := range fds {
			if l, err := os.Readlink(filepath.Join(dir, fd.Name())); err == nil {
				if i, ok := strings.CutPrefix(l, "socket:["); ok {
					inodes[strings.TrimSuffix(i, "]")] = true
				}
			}
		}
	}
	var out []netip.AddrPort
	for _, table := range []string{"tcp", "tcp6"} {
		f, err := os.Open(h.abs(path.Join("/proc", strconv.Itoa(pids[0]), "net", table)))
		if err != nil {
			continue // a host without IPv6
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			w := strings.Fields(sc.Text())
			if len(w) < 10 || w[3] != "0A" || !inodes[w[9]] {
				continue
			}
			if a, ok := kernelAddr(w[1]); ok && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
		f.Close()
	}
	slices.SortFunc(out, netip.AddrPort.Compare)
	return out, nil
}

// kernelAddr reads "0100007F:0CEA": every four bytes are a number of a little-endian machine.
func kernelAddr(s string) (netip.AddrPort, bool) {
	a, p, ok := strings.Cut(s, ":")
	port, err := strconv.ParseUint(p, 16, 16)
	if !ok || err != nil || len(a) != 8 && len(a) != 32 {
		return netip.AddrPort{}, false
	}
	b := make([]byte, 0, 16)
	for i := 0; i < len(a); i += 8 {
		v, err := strconv.ParseUint(a[i:i+8], 16, 32)
		if err != nil {
			return netip.AddrPort{}, false
		}
		b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
	}
	ip, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(ip.Unmap(), uint16(port)), true
}

// address is an IPv4 address of the network the process is in that is not a loopback one; of the host (process 1), one that other machines use.
func (h *Host) address(pid int) (netip.Addr, bool) {
	b, err := readPlain(h.abs(path.Join("/proc", strconv.Itoa(pid), "net/fib_trie")), 16<<20)
	if err != nil {
		return netip.Addr{}, false
	}
	var last netip.Addr
	for l := range strings.Lines(string(b)) {
		l = strings.TrimSpace(l)
		if a, ok := strings.CutPrefix(l, "|-- "); ok {
			last, _ = netip.ParseAddr(a)
		} else if strings.HasPrefix(l, "/32 host LOCAL") && last.Is4() && !last.IsLoopback() && (pid != 1 || !h.inner(last)) {
			return last, true
		}
	}
	return netip.Addr{}, false
}

// bridges are the interfaces that lead to containers and virtual machines of this host and to nobody else.
var bridges = regexp.MustCompile(`^(docker\d*|br-[0-9a-f]{12}|cni\d*|cni-podman\d+|podman\d*|virbr\d+|lxcbr\d+|lxdbr\d+|flannel.*|cali.*)$`)

// inner reports whether an address of the host is on such an interface.
func (h *Host) inner(ip netip.Addr) bool {
	if !ip.Is4() {
		return false
	}
	b, err := readPlain(h.abs("/proc/1/net/route"), 4<<20)
	if err != nil {
		return false
	}
	for l := range strings.Lines(string(b)) {
		f := strings.Fields(l)
		if len(f) < 8 || !bridges.MatchString(f[0]) {
			continue
		}
		net, ok1 := kernelAddr(f[1] + ":0")
		mask, ok2 := kernelAddr(f[7] + ":0")
		if !ok1 || !ok2 {
			continue
		}
		n, m, a := net.Addr().As4(), mask.Addr().As4(), ip.As4()
		same := m != [4]byte{}
		for i := range a {
			same = same && a[i]&m[i] == n[i]
		}
		if same {
			return true
		}
	}
	return false
}

// open reports whether an address the host listens on can be reached from another machine, as far as the host's own configuration goes. A firewall is not looked at.
func (h *Host) open(a netip.Addr) bool { return !a.IsLoopback() && !h.inner(a) }
