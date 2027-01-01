package kernel

import (
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The programs in a real kernel. It needs root with CAP_BPF and CAP_PERFMON and the host's PID namespace (test/run.sh kernel).
func TestInTheKernel(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL") == "" {
		t.Skip("OPENLOG_TEST_KERNEL is not set")
	}
	s, err := Open(true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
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
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	var shell, connect bool
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end) && !(shell && connect); {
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
		case *Connect:
			if e.Port == port && e.Addr[0] == 127 {
				connect = true
				if e.PID != uint32(os.Getpid()) {
					t.Errorf("%+v, this is %d", e, os.Getpid())
				}
			}
		}
	}
	if !shell || !connect {
		t.Fatalf("program seen: %t, connection seen: %t", shell, connect)
	}
}
