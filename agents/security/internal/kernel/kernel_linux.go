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
	Level uint32
	// Missing says why a part that the sensor can do without is not there.
	Missing map[string]error
	// UDP: outgoing datagrams are seen. UDPNote says what of them is not.
	UDP     bool
	UDPNote string
	// Attach: it is seen when a process attaches to another one. AttachNote says what is different on this kernel.
	Attach     bool
	AttachNote string

	maps             *ebpf.Collection
	extra            []*ebpf.Collection
	inbound, guarded *ebpf.Map
	links            []link.Link
	reader           *ringbuf.Reader
	lost             *ebpf.Map
	last             uint64
	mu               sync.Mutex
}

// Open loads the programs and attaches them. The error says what this kernel lacks. What is less than processes and connections is left out when the kernel does not
// have it, and Source.Missing says so.
func Open(what Options) (*Source, error) {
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
	maps := map[string]*ebpf.MapSpec{mapEvents: eventsSpec(), mapLost: lostSpec()}
	programs, points := map[string]*ebpf.ProgramSpec{}, map[string]string{}
	if what.Processes {
		programs["exec"], points["exec"] = execProgram(o, ns), "sched_process_exec"
	}
	if what.Connections {
		programs["connect"], points["connect"] = connectProgram(o, ns), "inet_sock_set_state"
	}
	coll, err := ebpf.NewCollection(&ebpf.CollectionSpec{Maps: maps, Programs: programs})
	if err != nil {
		return nil, explain(err)
	}
	s := &Source{Level: ns.Level, maps: coll, lost: coll.Maps[mapLost], Missing: map[string]error{}}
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
	if what.Connections {
		s.more(Inbound, inboundProgram(o), inboundSpec(), func(p *ebpf.Program) (link.Link, error) {
			return link.AttachRawTracepoint(link.RawTracepointOptions{Name: "inet_sock_set_state", Program: p})
		})
	}
	if what.Connections {
		s.datagrams(o, ns, what.Probe)
	}
	if what.Processes {
		s.attaching(o, ns, what.Probe)
	}
	if what.Processes && o.HasModules {
		s.more(Modules, moduleProgram(o, ns), nil, func(p *ebpf.Program) (link.Link, error) {
			return link.AttachRawTracepoint(link.RawTracepointOptions{Name: "module_load", Program: p})
		})
	}
	if what.Guard {
		s.more(Guard, openProgram(o, ns), guardedSpec(), func(p *ebpf.Program) (link.Link, error) {
			return link.AttachTracing(link.TracingOptions{Program: p})
		})
	}
	return s, nil
}

// more adds a program that the sensor can do without.
func (s *Source) more(name string, p *ebpf.ProgramSpec, m *ebpf.MapSpec, attach func(*ebpf.Program) (link.Link, error)) {
	cs := &ebpf.CollectionSpec{Maps: map[string]*ebpf.MapSpec{mapEvents: eventsSpec(), mapLost: lostSpec()}, Programs: map[string]*ebpf.ProgramSpec{name: p}}
	if m != nil {
		cs.Maps[m.Name] = m
	}
	coll, err := ebpf.NewCollectionWithOptions(cs, ebpf.CollectionOptions{MapReplacements: map[string]*ebpf.Map{mapEvents: s.maps.Maps[mapEvents], mapLost: s.lost}})
	if err != nil {
		s.Missing[name] = explain(err)
		return
	}
	l, err := attach(coll.Programs[name])
	if err != nil {
		coll.Close()
		s.Missing[name] = explain(err)
		return
	}
	s.links, s.extra = append(s.links, l), append(s.extra, coll)
	switch name {
	case Inbound:
		s.inbound = coll.Maps[mapInbound]
	case Guard:
		s.guarded = coll.Maps[mapGuarded]
	}
}

// noteFixedPorts says what is not seen without receiveProgram.
const noteFixedPorts = "this kernel does not show what a program receives, so UDP from a port that the program chose itself is not reported"

// datagrams adds the programs for outgoing UDP.
func (s *Source) datagrams(o Offsets, ns Namespace, probe bool) {
	if o.Datagram == nil {
		s.Missing[UDP] = o.DatagramErr
		return
	}
	families := []bool{false}
	if _, err := os.Stat("/proc/net/if_inet6"); err == nil { // otherwise the kernel has no IPv6, and not its functions either
		families = append(families, true)
	}
	if !probe && o.Datagram.RecvArgs > 0 {
		if s.attachDatagrams(o, ns, families, false) == nil {
			s.UDP = true
			return
		}
	}
	if err := s.attachDatagrams(o, ns, families, true); err != nil {
		s.Missing[UDP] = explain(err)
		return
	}
	s.UDP, s.UDPNote = true, noteFixedPorts
}

func (s *Source) attachDatagrams(o Offsets, ns Namespace, families []bool, probe bool) (err error) {
	cs := &ebpf.CollectionSpec{Maps: map[string]*ebpf.MapSpec{mapEvents: eventsSpec(), mapLost: lostSpec(), mapSent: sentSpec(), mapRate: rateSpec()},
		Programs: map[string]*ebpf.ProgramSpec{}}
	var names []string
	for _, six := range families {
		names = append(names, udpName("sendmsg", six))
		cs.Programs[udpName("sendmsg", six)] = sendProgram(o, ns, six, probe)
		if !probe {
			names = append(names, udpName("recvmsg", six))
			cs.Programs[udpName("recvmsg", six)] = receiveProgram(o, six)
		}
	}
	coll, err := ebpf.NewCollectionWithOptions(cs, ebpf.CollectionOptions{MapReplacements: map[string]*ebpf.Map{mapEvents: s.maps.Maps[mapEvents], mapLost: s.lost}})
	if err != nil {
		return err
	}
	var links []link.Link
	defer func() {
		if err != nil {
			for _, l := range links {
				_ = l.Close()
			}
			coll.Close()
		}
	}()
	for _, name := range names {
		var l link.Link
		if probe {
			l, err = link.Kprobe(name, coll.Programs[name], nil)
		} else {
			l, err = link.AttachTracing(link.TracingOptions{Program: coll.Programs[name]})
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		links = append(links, l)
	}
	s.links, s.extra = append(s.links, links...), append(s.extra, coll)
	return nil
}

// noteAttempts says what is different without the decision of the kernel.
const noteAttempts = "this kernel does not show whether attaching to a process was allowed, so refused attempts are reported as well"

// attaching adds the programs that see a process attach to another one.
func (s *Source) attaching(o Offsets, ns Namespace, probe bool) {
	if !probe && s.attachAccess(o, ns, false) == nil {
		s.Attach = true
		return
	}
	if err := s.attachAccess(o, ns, true); err != nil {
		s.Missing[Attach] = explain(err)
		return
	}
	s.Attach, s.AttachNote = true, noteAttempts
}

func (s *Source) attachAccess(o Offsets, ns Namespace, probe bool) (err error) {
	const begin, end, access = "getfile_begin", "getfile_end", "access"
	coll, err := ebpf.NewCollectionWithOptions(&ebpf.CollectionSpec{
		Maps: map[string]*ebpf.MapSpec{mapEvents: eventsSpec(), mapLost: lostSpec(), mapAccess: accessSpec(), mapGetFile: getFileSpec()},
		Programs: map[string]*ebpf.ProgramSpec{begin: getFileProgram(true, probe), end: getFileProgram(false, probe),
			access: accessProgram(o, ns, probe)}}, ebpf.CollectionOptions{MapReplacements: map[string]*ebpf.Map{mapEvents: s.maps.Maps[mapEvents], mapLost: s.lost}})
	if err != nil {
		return err
	}
	var links []link.Link
	defer func() {
		if err != nil {
			for _, l := range links {
				_ = l.Close()
			}
			coll.Close()
		}
	}()
	for _, name := range []string{end, begin, access} { // in this order no mark can stay
		var l link.Link
		switch {
		case !probe:
			l, err = link.AttachTracing(link.TracingOptions{Program: coll.Programs[name]})
		case name == access:
			l, err = link.Kprobe(accessHook, coll.Programs[name], nil)
		case name == begin:
			l, err = link.Kprobe(syscallName("pidfd_getfd"), coll.Programs[name], nil)
		default:
			l, err = link.Kretprobe(syscallName("pidfd_getfd"), coll.Programs[name], nil)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		links = append(links, l)
	}
	s.links, s.extra = append(s.links, links...), append(s.extra, coll)
	return nil
}

// Guard makes the opening of the files with these inode numbers an event, and of no others.
func (s *Source) Guard(inodes map[uint64]bool) error {
	if s.guarded == nil {
		return s.Missing[Guard]
	}
	var (
		key  uint64
		on   uint32
		gone []uint64
	)
	for it := s.guarded.Iterate(); it.Next(&key, &on); {
		if !inodes[key] {
			gone = append(gone, key)
		}
	}
	for _, k := range gone {
		_ = s.guarded.Delete(k)
	}
	for k := range inodes {
		if err := s.guarded.Put(k, uint32(1)); err != nil {
			return err
		}
	}
	return nil
}

// Accepted returns the connections that were accepted since the last call.
func (s *Source) Accepted() []Accepted {
	if s.inbound == nil {
		return nil
	}
	var (
		out   []Accepted
		keys  [][inboundKeySize]byte
		key   [inboundKeySize]byte
		count uint64
	)
	for it := s.inbound.Iterate(); it.Next(&key, &count); {
		keys = append(keys, key)
	}
	for _, k := range keys {
		if s.inbound.LookupAndDelete(k, &count) != nil { // dropped since, or a kernel before 5.14
			if s.inbound.Lookup(k, &count) != nil || s.inbound.Delete(k) != nil {
				continue
			}
		}
		if a, ok := decodeAccepted(k[:], count); ok {
			out = append(out, a)
		}
	}
	return out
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

// Read returns the next record (*Exec, *Connect, *Opened, *Access or *Module), or os.ErrDeadlineExceeded when nothing came for a while.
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
	for _, c := range s.extra {
		c.Close()
	}
	if s.maps != nil {
		s.maps.Close()
	}
}
