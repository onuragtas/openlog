package kernel

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cilium/ebpf/asm"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestDecode(t *testing.T) {
	b := make([]byte, sizeExec)
	for off, v := range map[int]uint32{0: kindExec, 4: 10, 8: 9, 12: 1000, 16: 0, 20: 1000, 24: 0o104755, 28: 1, 32: 0, 36: 1, 40: 1000, 44: 17, 48: 14} {
		binary.LittleEndian.PutUint32(b[off:], v)
	}
	copy(b[offInterp:], "/usr/bin/sudo\x00")
	copy(b[offArgs:], "sudo\x00-u\x00a b\x00last")
	v, err := decode(b)
	if err != nil {
		t.Fatal(err)
	}
	e := v.(*Exec)
	if e.Interp != "/usr/bin/sudo" || !slices.Equal(e.Args, []string{"sudo", "-u", "a b", "last"}) || e.ParentEUID != 1000 || e.Level != 1 || e.Truncated {
		t.Fatalf("%+v", e)
	}
	c := make([]byte, sizeConn)
	binary.LittleEndian.PutUint32(c, kindConnect)
	binary.LittleEndian.PutUint16(c[16:], 2)
	binary.BigEndian.PutUint16(c[18:], 443)
	copy(c[40:], []byte{203, 0, 113, 9})
	copy(c[offComm:], "curl\x00x")
	v, err = decode(c)
	if err != nil || v.(*Connect).Port != 443 || v.(*Connect).Comm != "curl" {
		t.Fatalf("%+v, %v", v, err)
	}
	if v.(*Connect).UDP {
		t.Error("a TCP connection")
	}
	c[offProtocol] = protocolUDP
	if v, err = decode(c); err != nil || !v.(*Connect).UDP {
		t.Fatalf("%+v, %v", v, err)
	}
	x := make([]byte, sizeConn)
	for off, v := range map[int]uint32{0: kindAccess, 4: 10, offTargetPID: 9, 8: 1000, offTargetEUID: 33, offLoginUID: 1000, offTargetLogin: noLogin, offSession: 4, offLevel: 1} {
		binary.LittleEndian.PutUint32(x[off:], v)
	}
	copy(x[offComm:], "gdb")
	if v, err = decode(x); err != nil || *v.(*Access) != (Access{PID: 10, UID: 1000, LoginUID: 1000, Session: 4, Level: 1, TargetPID: 9, TargetEUID: 33, TargetLogin: noLogin, Comm: "gdb"}) {
		t.Fatalf("%+v, %v", v, err)
	}
	m := make([]byte, sizeModule)
	binary.LittleEndian.PutUint32(m, kindModule)
	binary.LittleEndian.PutUint64(m[16:], TaintUnsigned)
	copy(m[offModuleComm:], "insmod")
	copy(m[offModuleName:], "rootkit")
	if v, err = decode(m); err != nil || *v.(*Module) != (Module{Taints: TaintUnsigned, Name: "rootkit", Comm: "insmod"}) {
		t.Fatalf("%+v, %v", v, err)
	}
	key := make([]byte, inboundKeySize)
	copy(key, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 203, 0, 113, 9}) // IPv4 on a socket for both
	binary.LittleEndian.PutUint16(key[20:], 443)
	binary.LittleEndian.PutUint16(key[22:], afINET6)
	if a, ok := decodeAccepted(key, 3); !ok || a.IP.String() != "203.0.113.9" || a.Port != 443 || a.Count != 3 {
		t.Fatalf("%+v", a)
	}
	for _, bad := range [][]byte{nil, c[:10], b[:sizeConn], make([]byte, sizeExec)} {
		if _, err := decode(bad); err == nil {
			t.Error("a broken record was read")
		}
	}
}

// Every jump must have a target and every record offset must lie in the record; the rest is the kernel verifier's word (test/containers.sh).
func TestProgramsAssemble(t *testing.T) {
	nested := Namespace{Level: 1, Inode: 1}
	udp := Offsets{Datagram: &DatagramOffsets{}}
	for name, p := range map[string]asm.Instructions{"exec": execProgram(Offsets{TaskLoginUID: -1}, Namespace{}).Instructions, "connect": connectProgram(Offsets{}, Namespace{}).Instructions,
		"exec, nested": execProgram(Offsets{}, nested).Instructions, "connect, nested": connectProgram(Offsets{}, nested).Instructions,
		"inbound": inboundProgram(Offsets{}).Instructions, "open": openProgram(Offsets{}, Namespace{}).Instructions, "open, nested": openProgram(Offsets{}, nested).Instructions,
		"module": moduleProgram(Offsets{}, nested).Instructions,
		"access": accessProgram(Offsets{TaskLoginUID: -1, TaskSession: -1}, Namespace{}, false).Instructions, "access, nested": accessProgram(Offsets{}, nested, false).Instructions,
		"access, probe": accessProgram(Offsets{}, nested, true).Instructions, "getfile": getFileProgram(true, false).Instructions, "getfile, end": getFileProgram(false, true).Instructions,
		"send": sendProgram(udp, Namespace{}, false, false).Instructions, "send, IPv6, nested": sendProgram(udp, nested, true, false).Instructions,
		"send, probe": sendProgram(udp, nested, false, true).Instructions, "receive": receiveProgram(udp, false).Instructions,
		"receive, IPv6": receiveProgram(udp, true).Instructions} {
		labels := map[string]bool{}
		for _, i := range p {
			if s := i.Symbol(); s != "" {
				if labels[s] {
					t.Errorf("%s: label %s twice", name, s)
				}
				labels[s] = true
			}
		}
		for n, i := range p {
			if i.OpCode == asm.InvalidOpCode {
				t.Errorf("%s: instruction %d does not exist", name, n)
			}
			if r := i.Reference(); r != "" && !labels[r] && !strings.HasPrefix(r, "ol_sec_") {
				t.Errorf("%s: jump to %s, which is nowhere", name, r)
			}
		}
	}
}

func TestEnrich(t *testing.T) {
	proc := t.TempDir()
	mk := func(pid, exe string, fds map[string]string, tcp string) {
		dir := filepath.Join(proc, pid)
		_ = os.MkdirAll(filepath.Join(dir, "fd"), 0o755)
		_ = os.MkdirAll(filepath.Join(dir, "net"), 0o755)
		_ = os.Symlink(exe, filepath.Join(dir, "exe"))
		for n, l := range fds {
			_ = os.Symlink(l, filepath.Join(dir, "fd", n))
		}
		_ = os.WriteFile(filepath.Join(dir, "net/tcp"), []byte(tcp), 0o644)
	}
	head := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	mk("10", "/opt/x/bash", map[string]string{"0": "socket:[77]"}, head+"   0: 0100007F:1F90 0100007F:0001 01 00000000:00000000 00:00000000 00000000     0        0 77 1\n")
	mk("11", "/opt/x/bash", map[string]string{"0": "socket:[78]"}, head) // a socket inside the host, as sshd uses
	e := &Enricher{Proc: proc, User: func(uid uint32) string { return map[uint32]string{0: "root", 1000: "alice"}[uid] }}
	p := e.Process(&Exec{PID: 10, Interp: "/opt/x/bash", LoginUID: 1000, Nlink: 1, Args: []string{"bash", "-c", "x --password hunter2"}})
	if !p.Socket || p.LoginUser != "alice" || p.User != "root" || p.Gained || p.CommandLine != "bash -c x --password ***" {
		t.Errorf("%+v", p)
	}
	if p := e.Process(&Exec{PID: 11, Interp: "/opt/x/bash", LoginUID: noLogin}); p.Socket || p.LoginUser != "" || !p.Deleted {
		t.Errorf("%+v", p)
	}
	root := func(pid, ppid, mode uint32) bool {
		return e.Process(&Exec{PID: pid, PPID: ppid, UID: 0, EUID: 0, ParentEUID: 1000, Mode: mode, Nlink: 1, Interp: "/opt/x/y"}).Gained
	}
	if root(20, 1, 0o104755) { // doas itself
		t.Error("a setuid program may")
	}
	if root(20, 1, 0o100755) { // and what it becomes
		t.Error("doas became the program it started")
	}
	if !root(21, 1, 0o100755) {
		t.Error("nothing explains why this is root")
	}
	if _, ok := e.Connection(&Connect{Family: 2, Addr: [16]byte{127, 0, 0, 1}}); ok {
		t.Error("the host itself")
	}
	if c, ok := e.Connection(&Connect{PID: 99, Family: 2, Port: 443, Addr: [16]byte{203, 0, 113, 9}, Comm: "curl"}); !ok || c.Program != "curl" || c.RemoteIP != "203.0.113.9" {
		t.Errorf("%+v", c)
	} else if c.Protocol != "" {
		t.Errorf("TCP is %q", c.Protocol)
	}
	if c, ok := e.Connection(&Connect{UDP: true, Family: 10, Port: 53, Addr: [16]byte{10: 0xff, 0xff, 203, 0, 113, 9}}); !ok || c.Protocol != "udp" || c.RemoteIP != "203.0.113.9" {
		t.Errorf("%+v", c)
	}
}

func TestWhoStartedAProgram(t *testing.T) {
	proc := t.TempDir()
	mk := func(pid, ppid int, exe, cwd string) {
		dir := filepath.Join(proc, strconv.Itoa(pid))
		_ = os.RemoveAll(dir)
		_ = os.MkdirAll(dir, 0o755)
		_ = os.Symlink(exe, filepath.Join(dir, "exe"))
		_ = os.Symlink(cwd, filepath.Join(dir, "cwd"))
		_ = os.WriteFile(filepath.Join(dir, "stat"), []byte(fmt.Sprintf("%d (a) b) S %d 1 1 0", pid, ppid)), 0o644)
	}
	e := &Enricher{Proc: proc, User: func(uint32) string { return "alice" }}
	pid := 100
	run := func(ppid int, exe string, args ...string) (string, int) {
		pid++
		mk(pid, ppid, exe, "/home/alice")
		return e.Process(&Exec{PID: uint32(pid), PPID: uint32(ppid), Interp: exe, LoginUID: 1000, Nlink: 1, Args: args}).StartedBy, pid
	}
	mk(1, 0, "/usr/lib/systemd/systemd", "/")
	mk(10, 1, "/usr/sbin/sshd", "/")
	mk(11, 10, "/usr/sbin/sshd", "/")
	mk(20, 1, "/usr/sbin/cron", "/")
	mk(21, 20, "/usr/sbin/cron", "/")
	expect := func(what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	by, shell := run(11, "/usr/bin/bash", "-bash")
	expect("the shell of a login", by, sensorevent.StartedByPerson)
	mk(50, shell, "/usr/bin/bash", "/") // a subshell, which started no program of its own
	by, _ = run(50, "/usr/bin/id", "id")
	expect("below a subshell", by, sensorevent.StartedByPerson)
	_, sudo := run(shell, "/usr/bin/sudo", "sudo", "apt", "upgrade")
	by, apt := run(sudo, "/usr/bin/apt", "apt", "upgrade")
	expect("apt itself", by, sensorevent.StartedByPerson)
	_, dpkg := run(apt, "/usr/bin/dpkg", "dpkg", "--configure", "-a")
	by, script := run(dpkg, "/usr/bin/dash", "/bin/sh", "/var/lib/dpkg/info/x.postinst")
	expect("the script of a package", by, sensorevent.StartedByPackage)
	by, _ = run(script, "/usr/sbin/update-rc.d", "update-rc.d")
	expect("what it starts", by, sensorevent.StartedByPackage)
	_, dnf := run(shell, "/usr/bin/python3.9", "/usr/bin/python3", "/usr/bin/dnf", "upgrade")
	by, _ = run(dnf, "/usr/bin/gpg", "gpg")
	expect("below a package manager that is a script", by, sensorevent.StartedByPackage)
	by, _ = run(21, "/usr/bin/dash", "sh", "-c", "x")
	expect("cron", by, sensorevent.StartedByJob)
	by, _ = run(999, "/usr/bin/id", "id")
	expect("a parent that is gone", by, "")
	mk(shell, 20, "/usr/sbin/cron", "/") // the number of the shell is somebody else's now
	by, _ = run(shell, "/usr/bin/dash", "sh")
	expect("a number that was used again", by, sensorevent.StartedByJob)

	p := e.Process(&Exec{PID: uint32(script), Interp: "/usr/bin/dash", LoginUID: noLogin, Nlink: 1})
	if p.StartedBy != "" || p.Directory != "/home/alice" {
		t.Errorf("without a login: %+v", p)
	}
	mk(60, 1, "/usr/bin/curl", "/srv/API_TOKEN=abc123/"+strings.Repeat("x", 600))
	if d := e.directory(60); !strings.HasPrefix(d, "/srv/API_TOKEN=***/xx") || len(d) > sensorevent.MaxDirectory {
		t.Errorf("directory %q", d)
	}

	mk(70, 1, "/usr/bin/gdb", "/")
	_ = os.WriteFile(filepath.Join(proc, "70/cmdline"), []byte("gdb\x00-p\x0010\x00"), 0o644)
	a := e.Attach(&Access{PID: 70, TargetPID: 10, LoginUID: 1000, TargetLogin: 1000, Session: 4, TargetSess: 4})
	if a.Program != "/usr/bin/gdb" || a.TargetProgram != "/usr/sbin/sshd" || a.CommandLine != "gdb -p 10" || !a.SameSession || a.LoginUser != "alice" {
		t.Errorf("%+v", a)
	}
	if a := e.Attach(&Access{PID: 71, TargetPID: 10, LoginUID: noLogin, TargetLogin: noLogin, Session: noLogin, TargetSess: noLogin, Comm: "x"}); a.SameSession || a.Program != "x" || a.LoginUser != "" {
		t.Errorf("%+v", a)
	}
}
