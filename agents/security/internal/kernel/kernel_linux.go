package kernel

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/btf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

// Source delivers what the kernel sees.
type Source struct {
	// Level is the depth of the PID namespace the sensor is in; a process below it is in a container.
	Level  uint32
	maps   *ebpf.Collection
	links  []link.Link
	reader *ringbuf.Reader
	lost   *ebpf.Map
	last   uint64
	mu     sync.Mutex
}

// Open loads the programs and attaches them. The error says what this kernel lacks.
func Open(processes, connections bool) (*Source, error) {
	spec, err := btf.LoadKernelSpec()
	if err != nil {
		return nil, fmt.Errorf("the kernel does not describe its types (BTF, /sys/kernel/btf/vmlinux): %w", err)
	}
	o, err := FindOffsets(spec)
	if err != nil {
		return nil, fmt.Errorf("this kernel looks different from what the sensor knows: %w", err)
	}
	_ = rlimit.RemoveMemlock() // kernels before 5.11 count maps against it; without the capability the load below says so
	ns := ownLevel(o)
	cs := &ebpf.CollectionSpec{Maps: map[string]*ebpf.MapSpec{mapEvents: eventsSpec(), mapLost: lostSpec()}, Programs: map[string]*ebpf.ProgramSpec{}}
	points := map[string]string{}
	if processes {
		cs.Programs["exec"], points["exec"] = execProgram(o, ns), "sched_process_exec"
	}
	if connections {
		cs.Programs["connect"], points["connect"] = connectProgram(o, ns), "inet_sock_set_state"
	}
	coll, err := ebpf.NewCollection(cs)
	if err != nil {
		return nil, explain(err)
	}
	s := &Source{Level: ns.Level, maps: coll, lost: coll.Maps[mapLost]}
	for name, tp := range points {
		l, err := link.AttachRawTracepoint(link.RawTracepointOptions{Name: tp, Program: coll.Programs[name]})
		if err != nil {
			s.Close()
			return nil, fmt.Errorf("tracepoint %s: %w", tp, explain(err))
		}
		s.links = append(s.links, l)
	}
	if s.reader, err = ringbuf.NewReader(coll.Maps[mapEvents]); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// ownLevel finds the PID namespace of this process. Kernels before 5.10 cannot be asked; there it is taken for the first one, which it nearly always is.
func ownLevel(o Offsets) Namespace {
	p, err := ebpf.NewProgram(levelProgram(o))
	if err != nil {
		return Namespace{}
	}
	defer p.Close()
	level, err := p.Run(&ebpf.RunOptions{Context: make([]byte, 64)})
	if err != nil || level == 0 || level > 32 {
		return Namespace{}
	}
	var st syscall.Stat_t
	if err := syscall.Stat("/proc/self/ns/pid", &st); err != nil {
		return Namespace{}
	}
	return Namespace{Level: level, Inode: uint32(st.Ino)}
}

func explain(err error) error {
	switch {
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("the kernel refuses eBPF programs (needs CAP_BPF and CAP_PERFMON, kernel 5.8 or newer, and no lockdown): %w", err)
	case errors.Is(err, ebpf.ErrNotSupported):
		return fmt.Errorf("the kernel is too old for these eBPF programs (5.8 or newer): %w", err)
	}
	return err
}

// Read returns the next record, *Exec or *Connect, or os.ErrDeadlineExceeded when nothing came for a while.
func (s *Source) Read(wait time.Duration) (any, error) {
	s.reader.SetDeadline(time.Now().Add(wait))
	rec, err := s.reader.Read()
	if err != nil {
		return nil, err
	}
	return decode(rec.RawSample)
}

// Lost returns how many events the kernel had no room for since the last call.
func (s *Source) Lost() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n uint64
	if s.lost == nil || s.lost.Lookup(uint32(0), &n) != nil {
		return 0
	}
	d := n - s.last
	s.last = n
	return int64(d)
}

// Close detaches the programs and frees everything.
func (s *Source) Close() {
	for _, l := range s.links {
		_ = l.Close()
	}
	if s.reader != nil {
		_ = s.reader.Close()
	}
	if s.maps != nil {
		s.maps.Close()
	}
}
