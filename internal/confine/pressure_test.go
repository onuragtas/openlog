package confine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPressure(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	line := func(kind string, avg10, avg60 float64) string {
		return fmt.Sprintf("%s avg10=%.2f avg60=%.2f avg300=0.00 total=1\n", kind, avg10, avg60)
	}
	calm := func() {
		for _, r := range []string{"cpu", "memory", "io"} {
			write("pressure/"+r, line("some", 1, 1)+line("full", 0, 0))
		}
	}
	limits := PressureLimits{CPU: 40, Memory: 5, IO: 30, Required: true}
	busy := func(running bool, idle int) string {
		write("stat", "cpu  100 0 100 1000 0 0 0 0 0 0\n")
		p := NewPressure(limits, dir)
		write("stat", fmt.Sprintf("cpu  %d 0 100 %d 0 0 0 0 0 0\n", 200-idle, 1000+idle))
		p.at = time.Now().Add(-5 * time.Second)
		return p.Busy(running)
	}
	calm()
	if got := busy(false, 50); got != "" {
		t.Fatal(got)
	}
	write("pressure/memory", line("some", 50, 50)+line("full", 2, 9))
	if got := busy(false, 50); !strings.Contains(got, "memory pressure is 9%") {
		t.Errorf("the last minute does not count: %q", got)
	}
	if got := busy(true, 50); got != "" {
		t.Errorf("a running scan is stopped for what is over: %q", got)
	}
	// A service at its own memory limit looks like this. It is the machine's problem only when little is free.
	for free, want := range map[int]bool{700: true, 100: false} {
		write("meminfo", fmt.Sprintf("MemTotal: 1000 kB\nMemFree: 10 kB\nMemAvailable: %d kB\n", free))
		if got := busy(false, 50); (got == "") != want {
			t.Errorf("%d of 1000 are free: %q", free, got)
		}
	}
	calm()
	write("pressure/io", line("some", 90, 90)+line("full", 36, 36))
	if got := busy(false, 50); !strings.Contains(got, "io pressure") {
		t.Errorf("%q", got)
	}
	if got := busy(true, 50); got != "" {
		t.Errorf("a scan stops for what it may cause itself: %q", got)
	}
	write("pressure/io", line("some", 90, 90)+line("full", 61, 0))
	if got := busy(true, 50); !strings.Contains(got, "io pressure") {
		t.Errorf("%q", got)
	}
	calm()
	write("pressure/cpu", line("some", 95, 95)) // a scan at its own CPU limit looks like this
	if got := busy(true, 60); got != "" {
		t.Errorf("a scan would stop itself: %q", got)
	}
	if got := busy(true, 3); !strings.Contains(got, "cpu pressure") {
		t.Errorf("%q", got)
	}
	write("pressure/cpu", line("some", 68, 68)) // a scan on a machine with four processors
	if got := busy(true, 3); got != "" {
		t.Errorf("a scan would stop itself: %q", got)
	}
	if got := busy(false, 3); !strings.Contains(got, "limit 40%") {
		t.Errorf("one would start on a busy machine: %q", got)
	}
	if err := os.RemoveAll(filepath.Join(dir, "pressure")); err != nil {
		t.Fatal(err)
	}
	if got := busy(false, 50); got == "" {
		t.Error("an unknown pressure is taken for none")
	}
	limits.Required = false
	if got := busy(false, 50); got != "" {
		t.Error(got)
	}
}
