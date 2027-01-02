package kernel

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The ways to attach to another process, done by a copy of this test for the one below.
func TestAttachHelper(t *testing.T) {
	how, pid := os.Getenv("OPENLOG_TEST_ATTACH"), 0
	if how == "" {
		t.Skip("only for TestAttachInTheKernel")
	}
	runtime.LockOSThread()
	pid, _ = strconv.Atoi(os.Getenv("OPENLOG_TEST_ATTACH_PID"))
	var b [8]byte
	local, remote := unix.Iovec{Base: &b[0], Len: 8}, unix.RemoteIovec{Base: uintptr(unsafe.Pointer(&b[0])), Len: 8}
	switch how {
	case "attach":
		if err := syscall.PtraceAttach(pid); err != nil {
			t.Fatal(err)
		}
		var st syscall.WaitStatus
		_, _ = syscall.Wait4(pid, &st, 0, nil)
		_ = syscall.PtraceDetach(pid)
	case "seize", "own":
		if how == "own" {
			c := exec.Command("sleep", "5")
			if err := c.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = c.Process.Kill() }()
			pid = c.Process.Pid
		}
		if _, _, e := syscall.RawSyscall6(syscall.SYS_PTRACE, unix.PTRACE_SEIZE, uintptr(pid), 0, 0, 0, 0); e != 0 {
			t.Fatal(e)
		}
	case "memory": // the address is that of this process; what counts is that the call was allowed
		for range 1000 {
			if _, err := unix.ProcessVMReadv(pid, []unix.Iovec{local}, []unix.RemoteIovec{remote}, 0); err != nil && !errors.Is(err, syscall.EFAULT) {
				t.Fatal(err)
			}
		}
	case "file":
		fd, err := unix.PidfdOpen(pid, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := unix.PidfdGetfd(fd, 1, 0); err != nil {
			t.Fatal(err)
		}
	case "marked": // a call that fails before the kernel asks must not hide what comes next
		_, _ = unix.PidfdGetfd(-1, 1, 0)
		if _, _, e := syscall.RawSyscall6(syscall.SYS_PTRACE, unix.PTRACE_SEIZE, uintptr(pid), 0, 0, 0, 0); e != 0 {
			t.Fatal(e)
		}
	case "look": // what ps does
		_, _ = os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
		_, _ = os.ReadFile("/proc/" + strconv.Itoa(pid) + "/environ")
	}
}

func TestAttachInTheKernel(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL") == "" {
		t.Skip("OPENLOG_TEST_KERNEL is not set")
	}
	for _, probe := range []bool{false, true} {
		t.Run("probe="+strconv.FormatBool(probe), func(t *testing.T) { attachInTheKernel(t, probe) })
	}
}

func attachInTheKernel(t *testing.T, probe bool) {
	s, err := Open(Options{Processes: true, Probe: probe})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !s.Attach || s.Missing[Attach] != nil || (s.AttachNote != "") != probe {
		t.Fatalf("attach %t, note %q, missing %v", s.Attach, s.AttachNote, s.Missing)
	}
	target := exec.Command("sleep", "60")
	if err := target.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = target.Process.Kill(); _ = target.Wait() }()
	for _, tc := range []struct {
		how  string
		want int
	}{{"attach", 1}, {"seize", 1}, {"memory", 1}, {"marked", 1}, {"own", 0}, {"file", 0}, {"look", 0}} {
		c := exec.Command(os.Args[0], "-test.run=^TestAttachHelper$")
		c.Env = append(os.Environ(), "OPENLOG_TEST_ATTACH="+tc.how, "OPENLOG_TEST_ATTACH_PID="+strconv.Itoa(target.Process.Pid))
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", tc.how, err, out)
		}
		got := 0
		for end := time.Now().Add(700 * time.Millisecond); time.Now().Before(end); {
			rec, err := s.Read(100 * time.Millisecond)
			if a, ok := rec.(*Access); ok && err == nil && int(a.PID) == c.Process.Pid {
				got++
				if int(a.TargetPID) != target.Process.Pid || a.EUID != 0 || a.TargetEUID != 0 || a.Comm == "" || a.Level != a.TargetLevel || a.Session != a.TargetSess {
					t.Errorf("%s: %+v, target %d", tc.how, a, target.Process.Pid)
				}
			}
		}
		if got != tc.want {
			t.Errorf("%s: %d events, want %d", tc.how, got, tc.want)
		}
	}
}

// What the program costs the ones it looks at in vain: whoever reads /proc.
func TestAttachCost(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_KERNEL_COST") == "" {
		t.Skip("OPENLOG_TEST_KERNEL_COST is not set")
	}
	measure := func() time.Duration {
		best := time.Hour
		for range 5 {
			began := time.Now()
			for range 100_000 {
				_, _ = os.Readlink("/proc/1/exe")
			}
			best = min(best, time.Since(began)/100_000)
		}
		return best
	}
	before := measure()
	for _, probe := range []bool{false, true} {
		s, err := Open(Options{Processes: true, Probe: probe})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("readlink /proc/1/exe: %v without, %v with (probe %t)", before, measure(), probe)
		s.Close()
	}
}
