package kernel

import (
	"bufio"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Enricher turns records into events with what /proc says about the processes. A process can be gone before it is looked at; what the kernel
// itself reported is then all there is.
type Enricher struct {
	Proc string // "/proc"
	// Level is Source.Level.
	Level uint32
	// User maps a user id to its name.
	User func(uid uint32) string
	// Commands keeps the command lines of processes, for Opener.
	Commands bool

	procs map[uint32]*proc
	order []uint32
}

// proc is what is remembered of a process.
type proc struct {
	exe, cmd string
	// setuid: an earlier program of this process was setuid root. doas and sometimes sudo become the program they start, and that is how it is meant to be.
	setuid bool
}

const maxProcs = 8192

func (e *Enricher) proc(pid uint32) *proc {
	if e.procs == nil {
		e.procs = map[uint32]*proc{}
	}
	p := e.procs[pid]
	if p == nil {
		if len(e.order) >= maxProcs {
			for _, old := range e.order[:maxProcs/4] {
				delete(e.procs, old)
			}
			e.order = append(e.order[:0], e.order[maxProcs/4:]...)
		}
		p = &proc{}
		e.procs[pid] = p
		e.order = append(e.order, pid)
	}
	return p
}

func (e *Enricher) path(pid uint32, name string) string {
	return filepath.Join(e.Proc, strconv.FormatUint(uint64(pid), 10), name)
}

func (e *Enricher) exe(pid uint32) string {
	s, err := os.Readlink(e.path(pid, "exe"))
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(s, " (deleted)") // Process.Deleted says it, and says it from the inode
}

const noLogin = ^uint32(0)

// Process describes a started program.
func (e *Enricher) Process(x *Exec) sensorevent.Process {
	exe := e.exe(x.PID)
	deleted := x.Nlink == 0
	// Between the event and now the process may have become yet another program; the kernel's word is about the right one. It is a path as
	// it was given, so it is only used when /proc has no answer or disagrees with it.
	// A path in /proc means something else here than there.
	if exe == "" || filepath.Base(exe) != filepath.Base(x.Interp) && !strings.HasPrefix(x.Interp, "/proc/") && !strings.HasPrefix(x.Interp, "/dev/fd/") {
		if resolved, err := filepath.EvalSymlinks(x.Interp); x.Level <= e.Level && filepath.IsAbs(x.Interp) && !strings.HasPrefix(x.Interp, "/proc/") && err == nil {
			exe = resolved
		} else if exe == "" {
			exe = x.Interp
		}
	}
	setuid := x.Mode&0o4000 != 0 && x.FileUID == 0
	p := e.proc(x.PID)
	out := sensorevent.Process{PID: x.PID, PPID: x.PPID, Program: clip(exe), Parent: clip(e.parent(x.PPID)), UID: x.UID, EUID: x.EUID, User: e.User(x.EUID),
		SetUID: setuid, Deleted: deleted, Container: x.Level > e.Level, Count: 1}
	if x.LoginUID != noLogin {
		out.LoginUser = e.User(x.LoginUID)
	}
	out.Gained = x.EUID == 0 && x.ParentEUID != 0 && !setuid && !p.setuid && !e.proc(x.PPID).setuid
	cmd := strings.Join(x.Args, " ")
	out.CommandLine = mask.Truncate(mask.Cmdline(exe, strings.ToValidUTF8(cmd, "?")), sensorevent.MaxCommandLine)
	if t := sensorevent.Tool(exe); t == sensorevent.ToolShell || t == sensorevent.ToolInterpreter {
		out.Socket = e.onNetwork(x.PID)
	}
	p.exe, p.setuid = exe, p.setuid || setuid
	if e.Commands {
		p.cmd = out.CommandLine
	}
	return out
}

func (e *Enricher) parent(pid uint32) string {
	if p := e.procs[pid]; p != nil && p.exe != "" {
		return p.exe
	}
	return e.exe(pid)
}

func clip(s string) string { return mask.Truncate(strings.ToValidUTF8(s, "?"), 512) }

// Connection describes a connection attempt; ok is false for one to the host itself.
func (e *Enricher) Connection(c *Connect) (sensorevent.Connection, bool) {
	var ip netip.Addr
	if c.Family == afINET6 {
		ip = netip.AddrFrom16(c.Addr).Unmap()
	} else {
		ip = netip.AddrFrom4([4]byte(c.Addr[:4]))
	}
	if ip.IsLoopback() || ip.IsUnspecified() {
		return sensorevent.Connection{}, false
	}
	exe := e.exe(c.PID)
	if exe == "" {
		exe = e.parent(c.PID)
	}
	if exe == "" {
		exe = c.Comm
	}
	out := sensorevent.Connection{PID: c.PID, Program: clip(exe), User: e.User(c.UID), RemoteIP: ip.String(), RemotePort: c.Port,
		Container: c.Level > e.Level, Count: 1}
	if c.UDP {
		out.Protocol = sensorevent.ProtocolUDP
	}
	return out, true
}

// Opener describes the process that opened a file. Its command line is what /proc has: a program that ran for a moment left only its path.
func (e *Enricher) Opener(x *Opened) sensorevent.Process {
	p := sensorevent.Process{PID: x.PID, UID: x.UID, EUID: x.UID, User: e.User(x.UID), Container: x.Level > e.Level, Count: 1}
	p.Program = clip(e.Name(x.PID))
	if k := e.procs[x.PID]; k != nil {
		p.CommandLine = k.cmd
	}
	if p.Program == "" {
		p.Program = x.Comm
	}
	if p.CommandLine == "" {
		if b, err := os.ReadFile(e.path(x.PID, "cmdline")); err == nil {
			cmd := strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
			p.CommandLine = mask.Truncate(mask.Cmdline(p.Program, strings.ToValidUTF8(cmd, "?")), sensorevent.MaxCommandLine)
		}
	}
	return p
}

// Name is the path of the program a process runs, "" when it is not known.
func (e *Enricher) Name(pid uint32) string {
	if s := e.exe(pid); s != "" {
		return s
	}
	if p := e.procs[pid]; p != nil {
		return p.exe
	}
	return ""
}

// onNetwork reports whether standard input or output of the process is a TCP connection. sshd and others use sockets inside the host for the same purpose,
// so the socket is looked up.
func (e *Enricher) onNetwork(pid uint32) bool {
	inodes := map[string]bool{}
	for _, fd := range []string{"fd/0", "fd/1"} {
		if l, err := os.Readlink(e.path(pid, fd)); err == nil && strings.HasPrefix(l, "socket:[") {
			inodes[strings.TrimSuffix(strings.TrimPrefix(l, "socket:["), "]")] = true
		}
	}
	if len(inodes) == 0 {
		return false
	}
	for _, table := range []string{"net/tcp", "net/tcp6", "net/udp", "net/udp6"} {
		f, err := os.Open(e.path(pid, table))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for n := 0; sc.Scan() && n < 100_000; n++ {
			if w := strings.Fields(sc.Text()); len(w) > 9 && inodes[w[9]] {
				f.Close()
				return true
			}
		}
		f.Close()
	}
	return false
}
