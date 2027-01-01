// Package kernel tells which programs a host starts and which connections it opens, from two small eBPF programs
// (docs/contracts/security-sensor.md §5).
//
// Why eBPF and not the audit system: audit has one rule set and one reader per machine. Loading rules of our own would change what an auditd that is
// already there records, and it would change the cost of every system call. These programs attach to two tracepoints, and whatever audit does goes on
// as before.
//
// The programs are written instruction by instruction, like the profiler's (D-148), so that the repository needs no clang. They read kernel structures
// at offsets taken from the running kernel's own description of its types (BTF) when they are loaded, so they fit every kernel that has one.
//
// This file has no build tag: the programs are plain data and their shape is tested everywhere. Loading them is in kernel_linux.go.
package kernel

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"github.com/cilium/ebpf/btf"
)

const (
	mapEvents = "ol_sec_events"
	mapLost   = "ol_sec_lost"

	kindExec    = 1
	kindConnect = 2

	sizeInterp = 256
	sizeArgs   = 1024

	offLevel  = 36 // in both kinds
	offInterp = 56
	offArgs   = offInterp + sizeInterp
	sizeExec  = offArgs + sizeArgs
	offComm   = 56
	sizeConn  = 72

	// ringBytes holds about 3000 programs started at once.
	ringBytes = 4 << 20

	tcpSynSent = 2
	tcpClose   = 7
	afINET6    = 10
)

// Offsets are where the running kernel keeps what the programs read.
type Offsets struct {
	TaskMM, TaskParent, TaskTgid, TaskCred, TaskPid uint32
	TaskLoginUID                                    int64 // -1: a kernel built without audit
	CredUID, CredEUID                               uint32
	MMArgStart, MMArgEnd, MMExeFile                 uint32
	FileInode, InodeMode, InodeUID, InodeNlink      uint32
	PidLevel                                        uint32
	PidNumbers, UpidNs, NsInum, TaskLeader          uint32
	BprmInterp                                      uint32
	SockFamily, SockDport, SockDaddr, SockDaddr6    uint32
}

// FindOffsets reads the offsets from a kernel's type description.
func FindOffsets(spec *btf.Spec) (Offsets, error) {
	var (
		o    Offsets
		errs []error
	)
	get := func(to *uint32, typ, member string) {
		off, err := offsetOf(spec, typ, member)
		if err != nil {
			errs = append(errs, err)
		}
		*to = off
	}
	get(&o.TaskMM, "task_struct", "mm")
	get(&o.TaskParent, "task_struct", "real_parent")
	get(&o.TaskTgid, "task_struct", "tgid")
	get(&o.TaskCred, "task_struct", "cred")
	get(&o.TaskPid, "task_struct", "thread_pid")
	get(&o.CredUID, "cred", "uid")
	get(&o.CredEUID, "cred", "euid")
	get(&o.MMArgStart, "mm_struct", "arg_start")
	get(&o.MMArgEnd, "mm_struct", "arg_end")
	get(&o.MMExeFile, "mm_struct", "exe_file")
	get(&o.FileInode, "file", "f_inode")
	get(&o.InodeMode, "inode", "i_mode")
	get(&o.InodeUID, "inode", "i_uid")
	get(&o.InodeNlink, "inode", "i_nlink")
	get(&o.PidLevel, "pid", "level")
	get(&o.PidNumbers, "pid", "numbers")
	get(&o.UpidNs, "upid", "ns")
	get(&o.TaskLeader, "task_struct", "group_leader")
	get(&o.BprmInterp, "linux_binprm", "interp")
	get(&o.SockFamily, "sock_common", "skc_family")
	get(&o.SockDport, "sock_common", "skc_dport")
	get(&o.SockDaddr, "sock_common", "skc_daddr")
	get(&o.SockDaddr6, "sock_common", "skc_v6_daddr")
	var outer, inner uint32
	get(&outer, "pid_namespace", "ns")
	get(&inner, "ns_common", "inum")
	o.NsInum = outer + inner
	var upid *btf.Struct
	if err := spec.TypeByName("upid", &upid); err != nil || upid.Size != upidSize {
		errs = append(errs, errors.New("struct upid has an unexpected size"))
	}
	o.TaskLoginUID = -1
	if off, err := offsetOf(spec, "task_struct", "loginuid"); err == nil {
		o.TaskLoginUID = int64(off)
	}
	return o, errors.Join(errs...)
}

func offsetOf(spec *btf.Spec, typ, member string) (uint32, error) {
	var s *btf.Struct
	if err := spec.TypeByName(typ, &s); err != nil {
		return 0, fmt.Errorf("struct %s: %w", typ, err)
	}
	if off, ok := find(s.Members, member); ok {
		return off, nil
	}
	return 0, fmt.Errorf("struct %s has no member %s", typ, member)
}

// find looks into members without a name too: many fields of the kernel sit in such a struct or union.
func find(members []btf.Member, name string) (uint32, bool) {
	for _, m := range members {
		if m.Name == name {
			return m.Offset.Bytes(), true
		}
		if m.Name != "" {
			continue
		}
		var inner []btf.Member
		switch t := btf.UnderlyingType(m.Type).(type) {
		case *btf.Struct:
			inner = t.Members
		case *btf.Union:
			inner = t.Members
		}
		if off, ok := find(inner, name); ok {
			return m.Offset.Bytes() + off, true
		}
	}
	return 0, false
}

func eventsSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapEvents, Type: ebpf.RingBuf, MaxEntries: ringBytes}
}

// lostSpec counts events for which the ring had no room.
func lostSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapLost, Type: ebpf.Array, KeySize: 4, ValueSize: 8, MaxEntries: 1}
}

// upidSize is the size of an element of pid.numbers: the number of a process in one PID namespace.
const upidSize = 16

// Namespace is the PID namespace the sensor itself is in. On an ordinary host that is the first one, and the kernel's numbers are those of /proc. In a virtual
// machine that is a container itself (LXC, WSL, OrbStack) they are not: a process then has one number per level, and what runs beside this one is not ours to see.
type Namespace struct {
	Level uint32
	Inode uint32
}

// ownNamespace drops a record of a process that is not in the sensor's namespace, and replaces the number of the process by the one that counts there. It expects the
// task in R8 and uses R9.
func ownNamespace(o Offsets, ns Namespace) asm.Instructions {
	if ns.Level == 0 {
		return nil
	}
	return join(
		readPointer(asm.R9, asm.R8, o.TaskLeader),
		readPointer(asm.R9, asm.R9, o.TaskPid),
		asm.Instructions{
			asm.LoadMem(asm.R1, asm.R7, offLevel, asm.Word),
			asm.JLT.Imm(asm.R1, int32(ns.Level), "discard"),
		},
		readKernel(4, 4, asm.R9, o.PidNumbers+ns.Level*upidSize),
		readPointer(asm.R9, asm.R9, o.PidNumbers+ns.Level*upidSize+o.UpidNs),
		readPointer(asm.R9, asm.R9, o.NsInum),
		asm.Instructions{
			asm.LSh.Imm(asm.R9, 32), asm.RSh.Imm(asm.R9, 32), // the inode is the lower half of what was read
			asm.LoadImm(asm.R1, int64(ns.Inode), asm.DWord),
			asm.JNE.Reg(asm.R9, asm.R1, "discard"),
			asm.Ja.Label("ours"),
			asm.Mov.Reg(asm.R1, asm.R7).WithSymbol("discard"),
			asm.Mov.Imm(asm.R2, 0),
			asm.FnRingbufDiscard.Call(),
			asm.Ja.Label("out"),
			asm.Mov.Imm(asm.R0, 0).WithSymbol("ours"),
		})
}

// levelProgram returns the depth of the PID namespace of whoever runs it.
func levelProgram(o Offsets) *ebpf.ProgramSpec {
	return &ebpf.ProgramSpec{Name: "ol_sec_level", Type: ebpf.RawTracepoint, License: "GPL", Instructions: join(
		asm.Instructions{asm.FnGetCurrentTask.Call(), asm.Mov.Reg(asm.R8, asm.R0)},
		readPointer(asm.R9, asm.R8, o.TaskPid),
		readPointer(asm.R0, asm.R9, o.PidLevel),
		asm.Instructions{asm.LSh.Imm(asm.R0, 32), asm.RSh.Imm(asm.R0, 32), asm.Return()})}
}

// Registers: R6 the context, R7 the record in the ring, R8 the current task, R9 a pointer being followed. slot is a place on the stack.
const (
	slot    = -8
	slotCtx = -16
)

// readKernel copies size bytes at src+off to offset to of the record. A failed read leaves zeros.
func readKernel(to int32, size int32, src asm.Register, off uint32) asm.Instructions {
	return asm.Instructions{
		asm.Mov.Reg(asm.R3, src), asm.Add.Imm(asm.R3, int32(off)),
		asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, to),
		asm.Mov.Imm(asm.R2, size),
		asm.FnProbeReadKernel.Call(),
	}
}

// readPointer loads the 8 bytes at src+off into dst; 0 when they cannot be read.
func readPointer(dst, src asm.Register, off uint32) asm.Instructions {
	return asm.Instructions{
		asm.Mov.Reg(asm.R3, src), asm.Add.Imm(asm.R3, int32(off)),
		asm.Mov.Reg(asm.R1, asm.RFP), asm.Add.Imm(asm.R1, slot),
		asm.Mov.Imm(asm.R2, 8),
		asm.FnProbeReadKernel.Call(),
		asm.LoadMem(dst, asm.RFP, slot, asm.DWord),
	}
}

func join(parts ...asm.Instructions) asm.Instructions {
	var out asm.Instructions
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// reserve takes size bytes of the ring and sets the first head bytes to zero; what follows them is always written.
func reserve(kind, size, head int32) asm.Instructions {
	out := asm.Instructions{
		asm.LoadMapPtr(asm.R1, 0).WithReference(mapEvents),
		asm.Mov.Imm(asm.R2, size),
		asm.Mov.Imm(asm.R3, 0),
		asm.FnRingbufReserve.Call(),
		asm.JEq.Imm(asm.R0, 0, "lost"),
		asm.Mov.Reg(asm.R7, asm.R0),
		asm.Mov.Imm(asm.R1, 0),
	}
	for off := int32(0); off < head; off += 8 {
		out = append(out, asm.StoreMem(asm.R7, int16(off), asm.R1, asm.DWord))
	}
	return append(out, asm.StoreImm(asm.R7, 0, int64(kind), asm.Word),
		asm.FnGetCurrentPidTgid.Call(),
		asm.RSh.Imm(asm.R0, 32),
		asm.StoreMem(asm.R7, 4, asm.R0, asm.Word))
}

// finish hands the record over, and counts the ones there was no room for.
func finish() asm.Instructions {
	return asm.Instructions{
		asm.Mov.Reg(asm.R1, asm.R7),
		asm.Mov.Imm(asm.R2, 0),
		asm.FnRingbufSubmit.Call(),
		asm.Ja.Label("out"),

		asm.StoreImm(asm.RFP, slot, 0, asm.Word).WithSymbol("lost"),
		asm.LoadMapPtr(asm.R1, 0).WithReference(mapLost),
		asm.Mov.Reg(asm.R2, asm.RFP), asm.Add.Imm(asm.R2, slot),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, "out"),
		asm.Mov.Imm(asm.R1, 1),
		asm.AddAtomic.Mem(asm.R0, asm.R1, asm.DWord, 0),

		asm.Mov.Imm(asm.R0, 0).WithSymbol("out"),
		asm.Return(),
	}
}

// execProgram runs after a process has become another program: sched_process_exec(task, old_pid, bprm). By then its memory is the new
// program's, so the arguments read from it are what the program sees and not what was there while it was being started.
func execProgram(o Offsets, ns Namespace) *ebpf.ProgramSpec {
	parent := readKernel(8, 4, asm.R9, o.TaskTgid)
	if ns.Level > 0 { // R9 is the parent, and stays it
		parent = join(readPointer(asm.R6, asm.R9, o.TaskLeader), readPointer(asm.R6, asm.R6, o.TaskPid), readKernel(8, 4, asm.R6, o.PidNumbers+ns.Level*upidSize),
			asm.Instructions{asm.LoadMem(asm.R6, asm.RFP, slotCtx, asm.DWord)})
	}
	login := asm.Instructions{asm.StoreImm(asm.R7, 20, -1, asm.Word)}
	if o.TaskLoginUID >= 0 {
		login = readKernel(20, 4, asm.R8, uint32(o.TaskLoginUID))
	}
	return &ebpf.ProgramSpec{Name: "ol_sec_exec", Type: ebpf.RawTracepoint, License: "GPL", Instructions: join(
		asm.Instructions{asm.Mov.Reg(asm.R6, asm.R1), asm.StoreMem(asm.RFP, slotCtx, asm.R1, asm.DWord)},
		reserve(kindExec, sizeExec, offInterp),
		asm.Instructions{asm.LoadMem(asm.R8, asm.R6, 0, asm.DWord)},

		readPointer(asm.R9, asm.R8, o.TaskCred),
		readKernel(12, 4, asm.R9, o.CredUID),
		readKernel(16, 4, asm.R9, o.CredEUID),
		login,
		readPointer(asm.R9, asm.R8, o.TaskPid),
		readKernel(offLevel, 4, asm.R9, o.PidLevel),
		ownNamespace(o, ns),

		readPointer(asm.R9, asm.R8, o.TaskParent),
		parent,
		readPointer(asm.R9, asm.R9, o.TaskCred),
		readKernel(40, 4, asm.R9, o.CredEUID),

		readPointer(asm.R9, asm.R8, o.TaskMM),
		readPointer(asm.R9, asm.R9, o.MMExeFile),
		readPointer(asm.R9, asm.R9, o.FileInode),
		readKernel(24, 2, asm.R9, o.InodeMode),
		readKernel(28, 4, asm.R9, o.InodeNlink),
		readKernel(32, 4, asm.R9, o.InodeUID),

		// The path the kernel started: for a script that of its interpreter.
		asm.Instructions{asm.LoadMem(asm.R9, asm.R6, 16, asm.DWord)},
		readPointer(asm.R3, asm.R9, o.BprmInterp),
		asm.Instructions{
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offInterp),
			asm.Mov.Imm(asm.R2, sizeInterp),
			asm.FnProbeReadKernelStr.Call(),
			asm.StoreMem(asm.R7, 48, asm.R0, asm.Word),
		},

		// The arguments, as they lie in the process's memory: separated by zero bytes.
		readPointer(asm.R9, asm.R8, o.TaskMM),
		readPointer(asm.R6, asm.R9, o.MMArgEnd), // the context is no longer needed
		readPointer(asm.R9, asm.R9, o.MMArgStart),
		asm.Instructions{
			asm.JLE.Reg(asm.R6, asm.R9, "submit"),
			asm.Sub.Reg(asm.R6, asm.R9),
			asm.JLE.Imm(asm.R6, sizeArgs-1, "fits"),
			asm.Mov.Imm(asm.R6, sizeArgs-1),
			asm.And.Imm(asm.R6, sizeArgs-1).WithSymbol("fits"),
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offArgs),
			asm.Mov.Reg(asm.R2, asm.R6),
			asm.Mov.Reg(asm.R3, asm.R9),
			asm.FnProbeReadUser.Call(),
			asm.JNE.Imm(asm.R0, 0, "submit"),
			asm.StoreMem(asm.R7, 44, asm.R6, asm.Word),
			asm.Mov.Imm(asm.R0, 0).WithSymbol("submit"),
		},
		finish())}
}

// connectProgram runs when a TCP socket changes its state: inet_sock_set_state(sk, old, new). The change to SYN_SENT happens inside
// connect(), so the current process is the one that connects.
func connectProgram(o Offsets, ns Namespace) *ebpf.ProgramSpec {
	return &ebpf.ProgramSpec{Name: "ol_sec_connect", Type: ebpf.RawTracepoint, License: "GPL", Instructions: join(
		asm.Instructions{
			asm.Mov.Reg(asm.R6, asm.R1),
			asm.LoadMem(asm.R1, asm.R6, 8, asm.DWord),
			asm.LoadMem(asm.R2, asm.R6, 16, asm.DWord),
			asm.JNE.Imm32(asm.R1, tcpClose, "out"),
			asm.JNE.Imm32(asm.R2, tcpSynSent, "out"),
		},
		reserve(kindConnect, sizeConn, sizeConn),
		asm.Instructions{
			asm.FnGetCurrentUidGid.Call(),
			asm.StoreMem(asm.R7, 8, asm.R0, asm.Word),
			asm.FnGetCurrentTask.Call(),
			asm.Mov.Reg(asm.R8, asm.R0),
		},
		readPointer(asm.R9, asm.R8, o.TaskPid),
		readKernel(offLevel, 4, asm.R9, o.PidLevel),
		ownNamespace(o, ns),
		asm.Instructions{asm.LoadMem(asm.R9, asm.R6, 0, asm.DWord)},
		readKernel(16, 2, asm.R9, o.SockFamily),
		readKernel(18, 2, asm.R9, o.SockDport),
		readKernel(40, 4, asm.R9, o.SockDaddr),
		asm.Instructions{
			asm.LoadMem(asm.R1, asm.R7, 16, asm.Half),
			asm.JNE.Imm(asm.R1, afINET6, "comm"),
		},
		readKernel(40, 16, asm.R9, o.SockDaddr6),
		asm.Instructions{
			asm.Mov.Reg(asm.R1, asm.R7).WithSymbol("comm"), asm.Add.Imm(asm.R1, offComm),
			asm.Mov.Imm(asm.R2, 16),
			asm.FnGetCurrentComm.Call(),
		},
		finish())}
}

// ---- records ----

// Exec is a program that was started, as the kernel saw it.
type Exec struct {
	PID, PPID, UID, EUID, LoginUID uint32
	ParentEUID                     uint32
	Mode, Nlink, FileUID           uint32
	Level                          uint32 // depth of the PID namespace; 0 = the host's
	Interp                         string
	Args                           []string
	Truncated                      bool
}

// Connect is a TCP connection attempt.
type Connect struct {
	PID, UID, Level uint32
	Family          uint16
	Port            uint16
	Addr            [16]byte
	Comm            string
}

var errShort = errors.New("kernel: short record")

// decode reads one record of the ring: *Exec or *Connect.
func decode(b []byte) (any, error) {
	if len(b) < sizeConn {
		return nil, errShort
	}
	u32 := func(off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }
	switch u32(0) {
	case kindExec:
		if len(b) < sizeExec {
			return nil, errShort
		}
		e := &Exec{PID: u32(4), PPID: u32(8), UID: u32(12), EUID: u32(16), LoginUID: u32(20), Mode: u32(24), Nlink: u32(28), FileUID: u32(32), Level: u32(36),
			ParentEUID: u32(40)}
		if n := int(int32(u32(48))); n > 1 && n <= sizeInterp {
			e.Interp = string(b[offInterp : offInterp+n-1])
		}
		n := min(int(u32(44)), sizeArgs)
		e.Truncated = n == sizeArgs-1
		start := 0
		args := b[offArgs : offArgs+n]
		for i, ch := range args {
			if ch == 0 {
				e.Args = append(e.Args, string(args[start:i]))
				start = i + 1
			}
		}
		if start < len(args) {
			e.Args = append(e.Args, string(args[start:]))
		}
		return e, nil
	case kindConnect:
		c := &Connect{PID: u32(4), UID: u32(8), Level: u32(offLevel), Family: binary.LittleEndian.Uint16(b[16:]), Port: binary.BigEndian.Uint16(b[18:])}
		copy(c.Addr[:], b[40:56])
		comm := b[offComm : offComm+16]
		for i, ch := range comm {
			if ch == 0 {
				comm = comm[:i]
				break
			}
		}
		c.Comm = string(comm)
		return c, nil
	}
	return nil, fmt.Errorf("kernel: unknown record %d", u32(0))
}
