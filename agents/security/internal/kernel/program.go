// Package kernel tells which programs a host starts and which connections it opens, from a few small eBPF programs
// (docs/contracts/security-sensor.md §5).
//
// Why eBPF and not the audit system: audit has one rule set and one reader per machine. Loading rules of our own would change what an auditd that is
// already there records, and it would change the cost of every system call. These programs attach to tracepoints, and whatever audit does goes on
// as before.
//
// The programs are written instruction by instruction, like the profiler's (D-148), so that the repository needs no clang. They read kernel structures
// at offsets taken from the running kernel's own description of its types (BTF) when they are loaded, so they fit every kernel that has one.
//
// This file has no build tag: the programs are plain data and their shape is tested everywhere. Loading them is in kernel_linux.go.
package kernel

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"github.com/cilium/ebpf/btf"
)

const (
	mapEvents  = "ol_sec_events"
	mapLost    = "ol_sec_lost"
	mapInbound = "ol_sec_inbound"
	mapGuarded = "ol_sec_guarded"

	kindExec    = 1
	kindConnect = 2
	kindOpen    = 3
	kindModule  = 4
	kindAccess  = 5

	sizeInterp = 256
	sizeArgs   = 1024

	offLevel  = 36 // in both kinds
	offInterp = 56
	offArgs   = offInterp + sizeInterp
	sizeExec  = offArgs + sizeArgs
	offComm   = 56
	sizeConn  = 72

	offModuleComm = 40
	offModuleName = 56
	sizeModName   = 56 // MODULE_NAME_LEN on 64 bits
	sizeModule    = offModuleName + sizeModName

	// ringBytes holds about 3000 programs started at once.
	ringBytes = 4 << 20

	tcpEstablished = 1
	tcpSynSent     = 2
	tcpSynRecv     = 3
	tcpClose       = 7
	afINET         = 2
	afINET6        = 10
)

// Offsets are where the running kernel keeps what the programs read.
type Offsets struct {
	TaskMM, TaskParent, TaskTgid, TaskCred, TaskPid uint32
	TaskLoginUID                                    int64 // -1: a kernel built without audit
	TaskSession                                     int64 // the same; the number of the login session
	CredUID, CredEUID                               uint32
	MMArgStart, MMArgEnd, MMExeFile                 uint32
	FileInode, InodeMode, InodeUID, InodeNlink      uint32
	PidLevel                                        uint32
	PidNumbers, UpidNs, NsInum, TaskLeader          uint32
	BprmInterp                                      uint32
	SockFamily, SockDport, SockDaddr, SockDaddr6    uint32
	SockNum, SockNet, NetNsInum                     uint32
	InodeIno, InodeSb, SbDev                        uint32
	ModName, ModTaints                              uint32
	// HasModules is false for a kernel that loads none.
	HasModules bool
	// Datagram is nil when DatagramErr says why outgoing UDP cannot be seen.
	Datagram    *DatagramOffsets
	DatagramErr error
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
	get(&o.SockNum, "sock_common", "skc_num")
	get(&o.SockNet, "sock_common", "skc_net")
	get(&o.InodeIno, "inode", "i_ino")
	get(&o.InodeSb, "inode", "i_sb")
	get(&o.SbDev, "super_block", "s_dev")
	var outer, inner uint32
	get(&outer, "pid_namespace", "ns")
	get(&inner, "ns_common", "inum")
	o.NsInum = outer + inner
	get(&outer, "net", "ns")
	o.NetNsInum = outer + inner
	name, err1 := offsetOf(spec, "module", "name")
	taints, err2 := offsetOf(spec, "module", "taints")
	o.ModName, o.ModTaints, o.HasModules = name, taints, err1 == nil && err2 == nil
	var upid *btf.Struct
	if err := spec.TypeByName("upid", &upid); err != nil || upid.Size != upidSize {
		errs = append(errs, errors.New("struct upid has an unexpected size"))
	}
	if o.Datagram, o.DatagramErr = findDatagramOffsets(spec); o.DatagramErr != nil {
		o.Datagram = nil
	}
	o.TaskLoginUID = -1
	if off, err := offsetOf(spec, "task_struct", "loginuid"); err == nil {
		o.TaskLoginUID = int64(off)
	}
	o.TaskSession = -1
	if off, err := offsetOf(spec, "task_struct", "sessionid"); err == nil {
		o.TaskSession = int64(off)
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
	bits, ok := findBits(members, name)
	return bits / 8, ok
}

func findBits(members []btf.Member, name string) (uint32, bool) {
	for _, m := range members {
		if m.Name == name {
			return uint32(m.Offset), true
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
		if off, ok := findBits(inner, name); ok {
			return uint32(m.Offset) + off, true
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
			asm.Mov.Imm(asm.R2, 1), // BPF_RB_NO_WAKEUP: what others start must not cost the sensor a look each time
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

// finish hands the record over, and counts the ones there was no room for. The kernel wakes the sensor only when it has read everything before the record. What ownNamespace
// discards without waking it stays unread, and would make it find the next record up to a second later, when a short program is gone. So there it is woken each time.
func finish(ns Namespace) asm.Instructions {
	wake := int32(0)
	if ns.Level > 0 {
		wake = 2 // BPF_RB_FORCE_WAKEUP
	}
	return asm.Instructions{
		asm.Mov.Reg(asm.R1, asm.R7),
		asm.Mov.Imm(asm.R2, wake),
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
		finish(ns))}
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
		finish(ns))}
}

// stack places of inboundProgram and openProgram, below those above.
const (
	slotInode = -24
	slotCount = -24
	slotKey   = -48
	// Of the key of ol_sec_inbound: the address, the network namespace, the port and the family.
	inboundKeySize = 24
	maxInbound     = 8192
	maxGuarded     = 256
)

// inboundSpec counts accepted connections by who made them. They are not events of their own: a busy server accepts thousands a second. When there are more addresses
// than places, those that were not seen for the longest time go.
func inboundSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapInbound, Type: ebpf.LRUHash, KeySize: inboundKeySize, ValueSize: 8, MaxEntries: maxInbound}
}

// guardedSpec holds the inode numbers of the files of which every opening is an event.
func guardedSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapGuarded, Type: ebpf.Hash, KeySize: 8, ValueSize: 4, MaxEntries: maxGuarded}
}

// readStack copies size bytes at src+off to a place on the stack.
func readStack(to int32, size int32, src asm.Register, off uint32) asm.Instructions {
	return asm.Instructions{
		asm.Mov.Reg(asm.R3, src), asm.Add.Imm(asm.R3, int32(off)),
		asm.Mov.Reg(asm.R1, asm.RFP), asm.Add.Imm(asm.R1, to),
		asm.Mov.Imm(asm.R2, size),
		asm.FnProbeReadKernel.Call(),
	}
}

// inboundProgram runs on the same tracepoint as connectProgram and counts connections that were accepted: inet_sock_set_state(sk, SYN_RECV, ESTABLISHED). The current
// process has nothing to do with it then, so who listens is looked up later. Nothing but the addresses is read.
func inboundProgram(o Offsets) *ebpf.ProgramSpec {
	return &ebpf.ProgramSpec{Name: "ol_sec_inbound", Type: ebpf.RawTracepoint, License: "GPL", Instructions: join(
		asm.Instructions{
			asm.Mov.Reg(asm.R6, asm.R1),
			asm.LoadMem(asm.R1, asm.R6, 8, asm.DWord),
			asm.LoadMem(asm.R2, asm.R6, 16, asm.DWord),
			asm.JNE.Imm32(asm.R1, tcpSynRecv, "out"),
			asm.JNE.Imm32(asm.R2, tcpEstablished, "out"),
			asm.LoadMem(asm.R9, asm.R6, 0, asm.DWord),
			asm.Mov.Imm(asm.R1, 0),
			asm.StoreMem(asm.RFP, slotKey, asm.R1, asm.DWord),
			asm.StoreMem(asm.RFP, slotKey+8, asm.R1, asm.DWord),
			asm.StoreMem(asm.RFP, slotKey+16, asm.R1, asm.DWord),
		},
		readStack(slotKey+22, 2, asm.R9, o.SockFamily),
		readStack(slotKey+20, 2, asm.R9, o.SockNum),
		asm.Instructions{
			asm.LoadMem(asm.R1, asm.RFP, slotKey+22, asm.Half),
			asm.JEq.Imm(asm.R1, afINET6, "six"),
		},
		readStack(slotKey, 4, asm.R9, o.SockDaddr),
		asm.Instructions{
			// The host itself and the largest private network are not worth a place.
			asm.LoadMem(asm.R1, asm.RFP, slotKey, asm.Byte),
			asm.JEq.Imm(asm.R1, 127, "out"),
			asm.JEq.Imm(asm.R1, 10, "out"),
			asm.Ja.Label("namespace"),
			asm.Mov.Imm(asm.R0, 0).WithSymbol("six"),
		},
		readStack(slotKey, 16, asm.R9, o.SockDaddr6),
		asm.Instructions{asm.Mov.Imm(asm.R0, 0).WithSymbol("namespace")},
		readPointer(asm.R8, asm.R9, o.SockNet),
		readStack(slotKey+16, 4, asm.R8, o.NetNsInum),
		asm.Instructions{
			asm.LoadMapPtr(asm.R1, 0).WithReference(mapInbound),
			asm.Mov.Reg(asm.R2, asm.RFP), asm.Add.Imm(asm.R2, slotKey),
			asm.FnMapLookupElem.Call(),
			asm.JEq.Imm(asm.R0, 0, "first"),
			asm.Mov.Imm(asm.R1, 1),
			asm.AddAtomic.Mem(asm.R0, asm.R1, asm.DWord, 0),
			asm.Ja.Label("out"),
			asm.Mov.Imm(asm.R1, 1).WithSymbol("first"),
			asm.StoreMem(asm.RFP, slotCount, asm.R1, asm.DWord),
			asm.LoadMapPtr(asm.R1, 0).WithReference(mapInbound),
			asm.Mov.Reg(asm.R2, asm.RFP), asm.Add.Imm(asm.R2, slotKey),
			asm.Mov.Reg(asm.R3, asm.RFP), asm.Add.Imm(asm.R3, slotCount),
			asm.Mov.Imm(asm.R4, 0),
			asm.FnMapUpdateElem.Call(),
			asm.Mov.Imm(asm.R0, 0).WithSymbol("out"),
			asm.Return(),
		})}
}

// openProgram runs whenever a file is opened (security_file_open) and reports the files in ol_sec_guarded. It is loaded only when the host names some, because it costs
// every opening a look into that map.
func openProgram(o Offsets, ns Namespace) *ebpf.ProgramSpec {
	return &ebpf.ProgramSpec{Name: "ol_sec_open", Type: ebpf.Tracing, AttachType: ebpf.AttachTraceFEntry, AttachTo: "security_file_open", License: "GPL", Instructions: join(
		asm.Instructions{asm.LoadMem(asm.R9, asm.R1, 0, asm.DWord)},
		readPointer(asm.R9, asm.R9, o.FileInode),
		readPointer(asm.R8, asm.R9, o.InodeIno),
		asm.Instructions{
			asm.StoreMem(asm.RFP, slotInode, asm.R8, asm.DWord),
			asm.LoadMapPtr(asm.R1, 0).WithReference(mapGuarded),
			asm.Mov.Reg(asm.R2, asm.RFP), asm.Add.Imm(asm.R2, slotInode),
			asm.FnMapLookupElem.Call(),
			asm.JEq.Imm(asm.R0, 0, "out"),
		},
		reserve(kindOpen, sizeConn, sizeConn),
		asm.Instructions{asm.StoreMem(asm.R7, 16, asm.R8, asm.DWord)},
		readPointer(asm.R9, asm.R9, o.InodeSb),
		readKernel(24, 4, asm.R9, o.SbDev),
		who(o, ns),
		asm.Instructions{
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offComm),
			asm.Mov.Imm(asm.R2, 16),
			asm.FnGetCurrentComm.Call(),
		},
		finish(ns))}
}

// who writes the user and the namespace of the current process.
func who(o Offsets, ns Namespace) asm.Instructions {
	return join(
		asm.Instructions{
			asm.FnGetCurrentUidGid.Call(),
			asm.StoreMem(asm.R7, 8, asm.R0, asm.Word),
			asm.FnGetCurrentTask.Call(),
			asm.Mov.Reg(asm.R8, asm.R0),
		},
		readPointer(asm.R9, asm.R8, o.TaskPid),
		readKernel(offLevel, 4, asm.R9, o.PidLevel),
		ownNamespace(o, ns))
}

// moduleProgram runs when a kernel module has been put in place and before it does anything: module_load(mod). Modules that are part of the kernel and signed are left out.
func moduleProgram(o Offsets, ns Namespace) *ebpf.ProgramSpec {
	return &ebpf.ProgramSpec{Name: "ol_sec_module", Type: ebpf.RawTracepoint, License: "GPL", Instructions: join(
		asm.Instructions{asm.LoadMem(asm.R6, asm.R1, 0, asm.DWord)},
		readPointer(asm.R8, asm.R6, o.ModTaints),
		asm.Instructions{
			asm.Mov.Reg(asm.R1, asm.R8),
			asm.And.Imm(asm.R1, TaintOutOfTree|TaintUnsigned),
			asm.JEq.Imm(asm.R1, 0, "out"),
		},
		reserve(kindModule, sizeModule, sizeModule),
		asm.Instructions{
			asm.StoreMem(asm.R7, 16, asm.R8, asm.DWord),
			asm.FnGetCurrentUidGid.Call(),
			asm.StoreMem(asm.R7, 8, asm.R0, asm.Word),
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offModuleName),
			asm.Mov.Imm(asm.R2, sizeModName),
			asm.Mov.Reg(asm.R3, asm.R6), asm.Add.Imm(asm.R3, int32(o.ModName)),
			asm.FnProbeReadKernelStr.Call(),
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offModuleComm),
			asm.Mov.Imm(asm.R2, 16),
			asm.FnGetCurrentComm.Call(),
		},
		finish(ns))}
}

// What a module does to the trust in the kernel.
const (
	TaintOutOfTree = 1 << 12 // O
	TaintUnsigned  = 1 << 13 // E
)

// ---- records ----

// Opened is a guarded file that was opened.
type Opened struct {
	PID, UID, Level uint32
	Inode           uint64
	Dev             uint32 // as the kernel writes it: 12 bits major, 20 bits minor
	Comm            string
}

// Module is a module from outside the kernel that was loaded.
type Module struct {
	PID, UID uint32
	Taints   uint64
	Name     string
	Comm     string
}

// Accepted are the connections one address made to one port.
type Accepted struct {
	IP    netip.Addr
	NetNs uint32
	Port  uint16
	Count uint64
}

func decodeAccepted(key []byte, count uint64) (Accepted, bool) {
	a := Accepted{NetNs: binary.LittleEndian.Uint32(key[16:]), Port: binary.LittleEndian.Uint16(key[20:]), Count: count}
	switch binary.LittleEndian.Uint16(key[22:]) {
	case afINET:
		a.IP = netip.AddrFrom4([4]byte(key[:4]))
	case afINET6:
		a.IP = netip.AddrFrom16([16]byte(key[:16])).Unmap()
	default:
		return a, false
	}
	return a, true
}

func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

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

// Connect is a TCP connection attempt, or the first datagram of UDP to a destination.
type Connect struct {
	UDP             bool
	PID, UID, Level uint32
	Family          uint16
	Port            uint16
	Addr            [16]byte
	Comm            string
}

var errShort = errors.New("kernel: short record")

// decode reads one record of the ring: *Exec, *Connect, *Opened, *Access or *Module.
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
		c := &Connect{UDP: u32(offProtocol) == protocolUDP, PID: u32(4), UID: u32(8), Level: u32(offLevel), Family: binary.LittleEndian.Uint16(b[16:]), Port: binary.BigEndian.Uint16(b[18:])}
		copy(c.Addr[:], b[40:56])
		c.Comm = cString(b[offComm : offComm+16])
		return c, nil
	case kindOpen:
		return &Opened{PID: u32(4), UID: u32(8), Level: u32(offLevel), Inode: binary.LittleEndian.Uint64(b[16:]), Dev: u32(24), Comm: cString(b[offComm : offComm+16])}, nil
	case kindAccess:
		return &Access{PID: u32(4), UID: u32(8), EUID: u32(offEUID), LoginUID: u32(offLoginUID), Session: u32(offSession), Level: u32(offLevel), TargetPID: u32(offTargetPID),
			TargetEUID: u32(offTargetEUID), TargetLogin: u32(offTargetLogin), TargetSess: u32(offTargetSession), TargetLevel: u32(offTargetLevel), Comm: cString(b[offComm : offComm+16])}, nil
	case kindModule:
		if len(b) < sizeModule {
			return nil, errShort
		}
		return &Module{PID: u32(4), UID: u32(8), Taints: binary.LittleEndian.Uint64(b[16:]), Comm: cString(b[offModuleComm : offModuleComm+16]),
			Name: cString(b[offModuleName : offModuleName+sizeModName])}, nil
	}
	return nil, fmt.Errorf("kernel: unknown record %d", u32(0))
}
