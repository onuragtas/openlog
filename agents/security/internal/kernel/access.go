package kernel

import (
	"runtime"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
)

// A process that attaches to another one or reads its memory (docs/contracts/security-sensor.md §5). Every way there asks security_ptrace_access_check, and so does everybody who
// reads /proc, so the mode decides first: PTRACE_MODE_ATTACH_REALCREDS is ptrace (ATTACH, SEIZE), process_vm_readv, process_vm_writev and pidfd_getfd. The last one takes an open
// file and no memory, and container tools use it, so it is marked while it runs and left out.

const (
	mapAccess  = "ol_sec_access"
	mapGetFile = "ol_sec_getfile"

	accessHook = "security_ptrace_access_check"

	modeAttach    = 0x02 // PTRACE_MODE_ATTACH
	modeRealCreds = 0x10 // PTRACE_MODE_REALCREDS

	// A program that is this many generations or fewer below the tracer was started under it: strace prog, or gdb, which starts prog through a shell.
	accessAncestors = 4
	accessKeySize   = 16
	maxAccess       = 4096
	maxGetFile      = 1024
	// The same two processes are reported again after this long. Programs that share memory this way do it thousands of times a second.
	accessAgain = int64(3600e9)

	slotAccess    = -40 // the key of ol_sec_access: both processes, and a part of the place of their memory, which changes with the program
	slotAccessNow = -48
	slotThread    = -56
	slotWord      = -64

	offTargetPID     = 12
	offTargetEUID    = 16
	offLoginUID      = 20
	offTargetLogin   = 24
	offSession       = 28
	offTargetSession = 32
	offEUID          = 40
	offTargetLevel   = 44
)

func accessSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapAccess, Type: ebpf.LRUHash, KeySize: accessKeySize, ValueSize: 8, MaxEntries: maxAccess}
}

func getFileSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapGetFile, Type: ebpf.LRUHash, KeySize: 8, ValueSize: 8, MaxEntries: maxGetFile}
}

// syscallName is the kernel's function for a system call of a 64-bit program.
func syscallName(name string) string {
	if runtime.GOARCH == "amd64" {
		return "__x64_sys_" + name
	}
	return "__" + runtime.GOARCH + "_sys_" + name
}

// accessProgram runs when the kernel has decided whether a process may attach to another one: security_ptrace_access_check(child, mode). probe attaches it as a kprobe, which
// runs before the decision, so refused attempts are reported as well.
func accessProgram(o Offsets, ns Namespace, probe bool) *ebpf.ProgramSpec {
	p := &ebpf.ProgramSpec{Name: "ol_sec_access", Type: ebpf.Tracing, AttachType: ebpf.AttachTraceFExit, AttachTo: accessHook, License: "GPL"}
	child, mode := int16(0), int16(8)
	allowed := asm.Instructions{
		asm.LoadMem(asm.R2, asm.R1, 16, asm.DWord),
		asm.LSh.Imm(asm.R2, 32),
		asm.JNE.Imm(asm.R2, 0, "out"),
	}
	if probe {
		p.Type, p.AttachType, p.AttachTo, allowed = ebpf.Kprobe, ebpf.AttachNone, "", nil
		if runtime.GOARCH == "amd64" {
			child, mode = 112, 104 // rdi and rsi in struct pt_regs
		}
	}
	// Whether the tracer is an ancestor of the other process. R9 goes up from it.
	ancestors := asm.Instructions{asm.Mov.Reg(asm.R9, asm.R6)}
	for range accessAncestors {
		ancestors = join(ancestors, readPointer(asm.R9, asm.R9, o.TaskParent), readStack(slotWord, 4, asm.R9, o.TaskTgid),
			asm.Instructions{
				asm.LoadMem(asm.R1, asm.RFP, slotWord, asm.Word),
				asm.LoadMem(asm.R2, asm.RFP, slotAccess, asm.Word),
				asm.JEq.Reg(asm.R1, asm.R2, "out"),
			})
	}
	memory := func(task asm.Register, to int16) asm.Instructions {
		return join(readPointer(asm.R9, task, o.TaskMM), asm.Instructions{asm.StoreMem(asm.RFP, to, asm.R9, asm.Word)})
	}
	pid := readKernel(offTargetPID, 4, asm.R6, o.TaskTgid)
	if ns.Level > 0 {
		pid = join(readPointer(asm.R9, asm.R6, o.TaskLeader), readPointer(asm.R9, asm.R9, o.TaskPid), readKernel(offTargetPID, 4, asm.R9, o.PidNumbers+ns.Level*upidSize))
	}
	login := asm.Instructions{asm.StoreImm(asm.R7, offLoginUID, -1, asm.Word), asm.StoreImm(asm.R7, offTargetLogin, -1, asm.Word)}
	if o.TaskLoginUID >= 0 {
		login = join(readKernel(offLoginUID, 4, asm.R8, uint32(o.TaskLoginUID)), readKernel(offTargetLogin, 4, asm.R6, uint32(o.TaskLoginUID)))
	}
	if o.TaskSession >= 0 {
		login = join(login, readKernel(offSession, 4, asm.R8, uint32(o.TaskSession)), readKernel(offTargetSession, 4, asm.R6, uint32(o.TaskSession)))
	}
	p.Instructions = join(
		asm.Instructions{
			asm.LoadMem(asm.R2, asm.R1, mode, asm.DWord),
			asm.And.Imm(asm.R2, modeAttach|modeRealCreds),
			asm.JNE.Imm(asm.R2, modeAttach|modeRealCreds, "out"),
		},
		allowed,
		asm.Instructions{
			asm.LoadMem(asm.R6, asm.R1, child, asm.DWord),
			asm.FnGetCurrentPidTgid.Call(),
			asm.StoreMem(asm.RFP, slotThread, asm.R0, asm.DWord),
			asm.RSh.Imm(asm.R0, 32),
			asm.StoreMem(asm.RFP, slotAccess, asm.R0, asm.Word),
			asm.FnGetCurrentTask.Call(),
			asm.Mov.Reg(asm.R8, asm.R0),
		},
		stackCall(asm.FnMapLookupElem, mapGetFile, slotThread, 0, 0),
		asm.Instructions{asm.JNE.Imm(asm.R0, 0, "out")},
		readStack(slotAccess+4, 4, asm.R6, o.TaskTgid),
		ancestors,
		memory(asm.R8, slotAccess+8), memory(asm.R6, slotAccess+12),
		stackCall(asm.FnMapLookupElem, mapAccess, slotAccess, 0, 0),
		asm.Instructions{
			asm.JEq.Imm(asm.R0, 0, "new"),
			asm.LoadMem(asm.R9, asm.R0, 0, asm.DWord),
			asm.FnKtimeGetNs.Call(),
			asm.Sub.Reg(asm.R0, asm.R9),
			asm.LoadImm(asm.R1, accessAgain, asm.DWord),
			asm.JLT.Reg(asm.R0, asm.R1, "out"),
			asm.FnKtimeGetNs.Call().WithSymbol("new"),
			asm.StoreMem(asm.RFP, slotAccessNow, asm.R0, asm.DWord),
		},
		stackCall(asm.FnMapUpdateElem, mapAccess, slotAccess, slotAccessNow, 0),
		reserve(kindAccess, sizeConn, sizeConn),
		who(o, ns),
		readPointer(asm.R9, asm.R8, o.TaskCred), readKernel(offEUID, 4, asm.R9, o.CredEUID),
		readPointer(asm.R9, asm.R6, o.TaskCred), readKernel(offTargetEUID, 4, asm.R9, o.CredEUID),
		readPointer(asm.R9, asm.R6, o.TaskPid), readKernel(offTargetLevel, 4, asm.R9, o.PidLevel),
		login, pid,
		asm.Instructions{
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offComm),
			asm.Mov.Imm(asm.R2, 16),
			asm.FnGetCurrentComm.Call(),
		},
		finish(ns))
	return p
}

// getFileProgram marks a thread while it is in pidfd_getfd. The mark goes when the call ends, or a call that fails early would hide what the thread does next.
func getFileProgram(begin, probe bool) *ebpf.ProgramSpec {
	p := &ebpf.ProgramSpec{Name: "ol_sec_getfile", Type: ebpf.Tracing, AttachType: ebpf.AttachTraceFExit, AttachTo: syscallName("pidfd_getfd"), License: "GPL"}
	if begin {
		p.AttachType = ebpf.AttachTraceFEntry
	}
	if probe {
		p.Type, p.AttachType, p.AttachTo = ebpf.Kprobe, ebpf.AttachNone, ""
	}
	key := asm.Instructions{asm.FnGetCurrentPidTgid.Call(), asm.StoreMem(asm.RFP, slotThread, asm.R0, asm.DWord)}
	call := stackCall(asm.FnMapDeleteElem, mapGetFile, slotThread, 0, 0)
	if begin {
		call = stackCall(asm.FnMapUpdateElem, mapGetFile, slotThread, slotThread, 0)
	}
	p.Instructions = join(key, call, asm.Instructions{asm.Mov.Imm(asm.R0, 0), asm.Return()})
	return p
}

// Access is a process that attached to another one or got at its memory. The same two are reported once an hour.
type Access struct {
	PID, UID, EUID, LoginUID, Session, Level                    uint32
	TargetPID, TargetEUID, TargetLogin, TargetSess, TargetLevel uint32
	Comm                                                        string
}
