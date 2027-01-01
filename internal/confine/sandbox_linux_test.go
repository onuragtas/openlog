package confine

import (
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// TestMain lets the test binary stand in for the program that starts others through itself, and for the program that is started.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == Arg {
		_, _ = os.Stderr.WriteString(Exec(os.Args[2:]).Error())
		os.Exit(126)
	}
	if len(os.Args) == 3 && os.Args[1] == "-connect" {
		c, err := net.Dial("tcp", os.Args[2])
		if err != nil {
			_, _ = os.Stdout.WriteString(err.Error())
			os.Exit(1)
		}
		_ = c.Close()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestPortsOfAStartedProgram(t *testing.T) {
	if err := CanLimitPorts(); err != nil {
		t.Skip(err)
	}
	listen := func() (string, uint16) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = l.Close() })
		_, port, _ := net.SplitHostPort(l.Addr().String())
		n, _ := strconv.ParseUint(port, 10, 16)
		return l.Addr().String(), uint16(n)
	}
	allowed, port := listen()
	other, _ := listen()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	connect := func(addr string) (string, error) {
		path, args := Command(self, []string{"-connect", addr}, Limits{Ports: []uint16{port}, Yield: true})
		out, err := exec.Command(path, args...).CombinedOutput()
		return string(out), err
	}
	if out, err := connect(allowed); err != nil {
		t.Errorf("the allowed port: %v %s", err, out)
	}
	if out, err := connect(other); err == nil || !strings.Contains(out, "permission denied") {
		t.Errorf("another port: %v %s", err, out)
	}
}

func TestAStartedProgramYields(t *testing.T) {
	path, args := Command("/bin/cat", []string{"/proc/self/stat"}, Limits{Yield: true})
	out, err := exec.Command(path, args...).CombinedOutput()
	if f := strings.Fields(string(out)); err != nil || len(f) < 19 || f[18] != "19" {
		t.Fatalf("%v %s", err, out)
	}
}
