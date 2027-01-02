// Package confine is for the parts of openlog that start programs which read what strangers wrote (openlog-scanner, openlog-reviewer): it
// keeps those programs from what the parent holds, lets them yield to everything else on the machine, and says when the machine is too
// busy for them.
package confine

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// PressureLimits say when the machine is too busy: the share of time, in percent, in which something had to wait for a
// resource (Linux pressure stall information). /proc/pressure is the whole machine's, inside a container too.
type PressureLimits struct {
	CPU, Memory, IO float64
	// Required: without the information nothing is started.
	Required bool
	// Setting names the variable that makes it not required, for the message.
	Setting string
}

// idleEnough: with this much of the processors idle, waiting for a processor is not the machine's problem. A container that uses up its
// own CPU limit counts as waiting in the numbers of the whole machine, so a scan would otherwise stop itself.
const idleEnough = 15.0

// runningCPU is the limit for what runs already, when its own is lower. A scan waits for processors itself and so raises the number that would stop it;
// its container has a CPU limit, which is what keeps it from the others.
const runningCPU = 90.0

// runningIO is the same for the disk: a scan reads its checks and writes its results, and the minutes it ran are lost when it is stopped.
const runningIO = 60.0

// freeEnough is the same for memory: a service at its own memory limit counts as waiting in the numbers of the whole machine, however much of it is free.
const freeEnough = 20.0

// Pressure reads the machine's pressure.
type Pressure struct {
	limits PressureLimits
	proc   string
	last   cpuTimes
	at     time.Time
	idle   float64 // percent since the reading before; -1 = unknown
}

// NewPressure creates a reader; proc is normally /proc.
func NewPressure(limits PressureLimits, proc string) *Pressure {
	p := &Pressure{limits: limits, proc: proc, idle: -1}
	p.last, _ = readCPU(filepath.Join(proc, "stat"))
	p.at = time.Now()
	return p
}

type cpuTimes struct{ idle, total float64 }

func readCPU(path string) (cpuTimes, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return cpuTimes{}, err
	}
	line, _, _ := strings.Cut(string(b), "\n")
	f := strings.Fields(line)
	if len(f) < 6 || f[0] != "cpu" {
		return cpuTimes{}, fmt.Errorf("%s: unexpected format", path)
	}
	var t cpuTimes
	for i, v := range f[1:min(len(f), 9)] { // guest time is part of user time
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return t, err
		}
		t.total += n
		if i == 3 || i == 4 { // idle, iowait
			t.idle += n
		}
	}
	return t, nil
}

// freeMemory returns the percentage of the machine's memory that programs can still get, 0 when it is not known.
func freeMemory(path string) float64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var total, available float64
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total, _ = strconv.ParseFloat(f[1], 64)
		case "MemAvailable:":
			available, _ = strconv.ParseFloat(f[1], 64)
		}
	}
	if total <= 0 {
		return 0
	}
	return 100 * available / total
}

// psi returns the share of time in which some task, or for memory every task, waited. window is avg10 or avg60.
func psi(path, kind, window string) (float64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || f[0] != kind {
			continue
		}
		for _, v := range f[1:] {
			if n, ok := strings.CutPrefix(v, window+"="); ok {
				return strconv.ParseFloat(n, 64)
			}
		}
	}
	return 0, fmt.Errorf("%s has no %s %s", path, kind, window)
}

// Busy returns why no scan should run now, "" when one may. To start, the last minute counts; a running scan is stopped by the last ten
// seconds.
func (p *Pressure) Busy(running bool) string {
	if now := time.Now(); now.Sub(p.at) >= time.Second {
		if t, err := readCPU(filepath.Join(p.proc, "stat")); err == nil && t.total > p.last.total {
			p.idle = 100 * (t.idle - p.last.idle) / (t.total - p.last.total)
			p.last, p.at = t, now
		}
	}
	windows := []string{"avg10", "avg60"}
	cpu, io := p.limits.CPU, p.limits.IO
	if running {
		windows, cpu, io = windows[:1], max(cpu, runningCPU), max(io, runningIO)
	}
	for _, r := range []struct {
		name, kind string
		limit      float64
	}{{"memory", "full", p.limits.Memory}, {"io", "full", io}, {"cpu", "some", cpu}} {
		for _, w := range windows {
			v, err := psi(filepath.Join(p.proc, "pressure", r.name), r.kind, w)
			if err != nil {
				if !p.limits.Required {
					return ""
				}
				return "the machine's pressure is not known (" + err.Error() + "); see " + p.limits.Setting
			}
			if v > r.limit {
				if r.name == "cpu" && p.idle >= idleEnough || r.name == "memory" && freeMemory(filepath.Join(p.proc, "meminfo")) >= freeEnough {
					continue
				}
				return fmt.Sprintf("%s pressure is %.0f%% (limit %.0f%%)", r.name, v, r.limit)
			}
		}
	}
	return ""
}
