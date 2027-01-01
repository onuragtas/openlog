package kernel

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// The programs in a real kernel. It needs root with CAP_BPF and CAP_PERFMON and the host's PID namespace (test/run.sh kernel).
func TestInTheKernel(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL") == "" {
		t.Skip("OPENLOG_TEST_KERNEL is not set")
	}
	s, err := Open(Options{Processes: true, Connections: true, Guard: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for name, err := range s.Missing {
		t.Errorf("%s: %v", name, err)
	}
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var st syscall.Stat_t
	if err := syscall.Stat(secret, &st); err != nil {
		t.Fatal(err)
	}
	if err := s.Guard(map[uint64]bool{st.Ino: true}); err != nil {
		t.Fatal(err)
	}
	// The loopback address is left out in the kernel, so the connection goes to another one of this machine.
	own := ""
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && n.IP.To4()[0] != 10 {
			own = n.IP.String()
		}
	}
	if own != "" {
		ln, err := net.Listen("tcp", ":0") // both families on one socket
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		port := ln.Addr().(*net.TCPAddr).Port
		for range 3 {
			c, err := net.Dial("tcp4", net.JoinHostPort(own, strconv.Itoa(port)))
			if err != nil {
				t.Fatal(err)
			}
			a, err := ln.Accept()
			if err != nil {
				t.Fatal(err)
			}
			a.Close()
			c.Close()
		}
		var ns syscall.Stat_t
		if err := syscall.Stat("/proc/self/ns/net", &ns); err != nil {
			t.Fatal(err)
		}
		var n uint64
		for _, a := range s.Accepted() {
			if int(a.Port) == port && a.IP.String() == own {
				n += a.Count
				if uint32(ns.Ino) != a.NetNs {
					t.Errorf("namespace %d, want %d", a.NetNs, ns.Ino)
				}
			}
		}
		place := Place{NetNs: uint32(ns.Ino), Port: uint16(port)}
		if l := Listeners("/proc", map[Place]bool{place: true}); !strings.HasSuffix(l[place].Program, "kernel.test") || l[place].Container {
			t.Errorf("who listens: %+v", l)
		}
		if n != 3 {
			t.Errorf("%d accepted connections were counted, want 3", n)
		}
		for _, a := range s.Accepted() {
			if int(a.Port) == port {
				t.Error("counted twice")
			}
		}
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	const marker = "openlog-kernel-test"
	cmd := exec.Command("/bin/sh", "-c", "sleep 0.2 # "+marker)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	reader := exec.Command("cat", secret)
	if err := reader.Run(); err != nil {
		t.Fatal(err)
	}
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	var shell, connect, open bool
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end) && !(shell && connect && open); {
		v, err := s.Read(time.Second)
		if err != nil {
			continue
		}
		switch e := v.(type) {
		case *Exec:
			if strings.Contains(strings.Join(e.Args, " "), marker) {
				shell = true
				if e.Interp != "/bin/sh" || e.PID != uint32(cmd.Process.Pid) || e.PPID != uint32(os.Getpid()) || e.Level != s.Level || e.Nlink == 0 || e.Mode&0o111 == 0 || e.EUID != uint32(os.Geteuid()) {
					t.Errorf("%+v", e)
				}
			}
		case *Opened:
			if e.Inode == st.Ino && e.Comm == "cat" {
				open = true
				if e.PID != uint32(reader.Process.Pid) || e.Level != s.Level || unix.Mkdev(e.Dev>>20, e.Dev&0xfffff) != st.Dev {
					t.Errorf("%+v, device %x", e, st.Dev)
				}
			}
		case *Connect:
			if e.Port == port && e.Addr[0] == 127 {
				connect = true
				if e.PID != uint32(os.Getpid()) {
					t.Errorf("%+v, this is %d", e, os.Getpid())
				}
			}
		}
	}
	if !shell || !connect || !open {
		t.Fatalf("program seen: %t, connection seen: %t, opening seen: %t", shell, connect, open)
	}
}
