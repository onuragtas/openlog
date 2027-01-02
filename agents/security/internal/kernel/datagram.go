package kernel

import (
	"errors"
	"runtime"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"github.com/cilium/ebpf/btf"
)

// Outgoing UDP (docs/contracts/security-sensor.md §5). There is no connection to wait for: connect() of a UDP socket sends nothing, and programs use it only to ask for the
// route. So the programs sit where a datagram is handed over to be sent, and the kernel itself remembers what was reported: a program that sends a thousand datagrams a second to
// one place costs one look into a map for each.

const (
	mapSent = "ol_sec_udp"
	mapRate = "ol_sec_udp_rate"

	protocolUDP = 17
	offProtocol = 12 // of a connection's record

	// Of the key of ol_sec_udp: the address (IPv4 as ::ffff:a.b.c.d), the process, a part of the place of its memory, which changes when it becomes another program, and the port.
	sentKeySize = 32
	maxSent     = 32768
	maxRate     = 1024

	// What is still in use is reported again after this long, or openlog would forget it.
	sentAgain = int64(3600e9)
	// Of one process so many different destinations are reported in a while. A resolver that asks the servers of every domain itself has thousands.
	rateSpan = int64(300e9)
	ratePer  = 60

	bindPortLock = 8 // SOCK_BINDPORT_LOCK: the program chose the port itself

	// Places on the stack, below slot.
	slotPeer    = -56
	slotNow     = -64
	slotRate    = -80
	slotRateKey = -88
	slotName    = -120
)

// DatagramOffsets are where the kernel keeps what the programs for UDP read besides.
type DatagramOffsets struct {
	SockState, MsgName uint32
	// UserLocks is the byte that has the bit of bindPortLock, UserLocksMask the bit.
	UserLocks     uint32
	UserLocksMask int32
	// RecvArgs is how many arguments udp_recvmsg has; its result comes after them.
	RecvArgs int
}

func findDatagramOffsets(spec *btf.Spec) (*DatagramOffsets, error) {
	var (
		d                DatagramOffsets
		s                *btf.Struct
		f                *btf.Func
		err1, err2, err3 error
	)
	d.SockState, err1 = offsetOf(spec, "sock_common", "skc_state")
	d.MsgName, err2 = offsetOf(spec, "msghdr", "msg_name")
	if err3 = spec.TypeByName("sock", &s); err3 == nil {
		if bits, ok := findBits(s.Members, "sk_userlocks"); ok {
			bits += 3 // bindPortLock is the fourth bit
			d.UserLocks, d.UserLocksMask = bits/8, 1<<(bits%8)
		} else {
			err3 = errors.New("struct sock has no member sk_userlocks")
		}
	}
	if spec.TypeByName("udp_recvmsg", &f) == nil {
		if p, ok := f.Type.(*btf.FuncProto); ok {
			d.RecvArgs = len(p.Params)
		}
	}
	return &d, errors.Join(err1, err2, err3)
}

func sentSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapSent, Type: ebpf.LRUHash, KeySize: sentKeySize, ValueSize: 8, MaxEntries: maxSent}
}

func rateSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: mapRate, Type: ebpf.LRUHash, KeySize: 8, ValueSize: 16, MaxEntries: maxRate}
}

// stackCall calls a helper of maps with the key, and the value if there is one, at these places of the stack.
func stackCall(fn asm.BuiltinFunc, name string, key, value, flags int32) asm.Instructions {
	out := asm.Instructions{
		asm.LoadMapPtr(asm.R1, 0).WithReference(name),
		asm.Mov.Reg(asm.R2, asm.RFP), asm.Add.Imm(asm.R2, key),
	}
	if fn == asm.FnMapUpdateElem {
		out = append(out, asm.Mov.Reg(asm.R3, asm.RFP), asm.Add.Imm(asm.R3, value), asm.Mov.Imm(asm.R4, flags))
	}
	return append(out, fn.Call())
}

// peer writes the key of ol_sec_udp: who the datagram goes to or came from, and this process. It expects the socket in R6 and the message in R9, leaves the task in R8, and goes
// to "out" for what is not worth a place: the host itself, and multicast and broadcast, which do not leave the network.
func peer(o Offsets, six, sending bool) asm.Instructions {
	d := o.Datagram
	mapped := int32(-0x10000) // the third word of ::ffff:a.b.c.d
	var out asm.Instructions
	out = append(out, asm.Mov.Imm(asm.R1, 0))
	for off := int16(0); off < sentKeySize; off += 8 {
		out = append(out, asm.StoreMem(asm.RFP, slotPeer+off, asm.R1, asm.DWord))
	}
	connected := join(
		asm.Instructions{asm.Mov.Imm(asm.R0, 0).WithSymbol("connected")},
		readStack(slotName, 1, asm.R6, d.SockState),
		asm.Instructions{asm.LoadMem(asm.R1, asm.RFP, slotName, asm.Byte), asm.JNE.Imm(asm.R1, tcpEstablished, "out")},
		readStack(slotPeer+24, 2, asm.R6, o.SockDport))
	out = join(out, readPointer(asm.R9, asm.R9, d.MsgName), asm.Instructions{asm.JEq.Imm(asm.R9, 0, "connected")})
	port := asm.Instructions{asm.LoadMem(asm.R1, asm.RFP, slotName+2, asm.Half), asm.StoreMem(asm.RFP, slotPeer+24, asm.R1, asm.Half)}
	if six {
		out = join(out, readStack(slotName, 28, asm.R9, 0),
			asm.Instructions{
				asm.LoadMem(asm.R1, asm.RFP, slotName, asm.Half),
				asm.JEq.Imm(asm.R1, afINET, "out"), // the kernel hands it on to udp_sendmsg
				asm.JNE.Imm(asm.R1, afINET6, "connected"),
			}, port,
			asm.Instructions{
				asm.LoadMem(asm.R1, asm.RFP, slotName+8, asm.DWord), asm.StoreMem(asm.RFP, slotPeer, asm.R1, asm.DWord),
				asm.LoadMem(asm.R1, asm.RFP, slotName+16, asm.DWord), asm.StoreMem(asm.RFP, slotPeer+8, asm.R1, asm.DWord),
				asm.Ja.Label("have"),
			},
			connected, readStack(slotPeer, 16, asm.R6, o.SockDaddr6),
			asm.Instructions{
				asm.LoadMem(asm.R1, asm.RFP, slotPeer, asm.Byte).WithSymbol("have"),
				asm.JEq.Imm(asm.R1, 0xff, "out"),
				asm.LoadMem(asm.R1, asm.RFP, slotPeer, asm.DWord),
				asm.JNE.Imm(asm.R1, 0, "elsewhere"),
				asm.LoadMem(asm.R1, asm.RFP, slotPeer+8, asm.DWord),
				asm.JEq.Imm(asm.R1, 0, "out"),
				asm.LoadImm(asm.R2, 1<<56, asm.DWord), // ::1
				asm.JEq.Reg(asm.R1, asm.R2, "out"),
				asm.LoadMem(asm.R1, asm.RFP, slotPeer+8, asm.Word),
				asm.JNE.Imm32(asm.R1, mapped, "elsewhere"),
			})
		if sending { // handed on as well
			out = append(out, asm.Ja.Label("out"))
		} else {
			out = append(out, asm.LoadMem(asm.R1, asm.RFP, slotPeer+12, asm.Byte), asm.JEq.Imm(asm.R1, 127, "out"))
		}
	} else {
		out = join(out, readStack(slotName, 16, asm.R9, 0), port,
			asm.Instructions{
				asm.LoadMem(asm.R1, asm.RFP, slotName+4, asm.Word), asm.StoreMem(asm.RFP, slotPeer+12, asm.R1, asm.Word),
				asm.Ja.Label("have"),
			},
			connected, readStack(slotPeer+12, 4, asm.R6, o.SockDaddr),
			asm.Instructions{
				asm.StoreImm(asm.RFP, slotPeer+10, 0xffff, asm.Half).WithSymbol("have"),
				asm.LoadMem(asm.R1, asm.RFP, slotPeer+12, asm.Byte),
				asm.JEq.Imm(asm.R1, 0, "out"),
				asm.JEq.Imm(asm.R1, 127, "out"),
				asm.JGE.Imm(asm.R1, 224, "out"),
			})
	}
	return join(out,
		asm.Instructions{
			asm.LoadMem(asm.R1, asm.RFP, slotPeer+24, asm.Half).WithSymbol("elsewhere"),
			asm.JEq.Imm(asm.R1, 0, "out"), // the kernel refuses it
			asm.FnGetCurrentPidTgid.Call(),
			asm.RSh.Imm(asm.R0, 32),
			asm.StoreMem(asm.RFP, slotPeer+16, asm.R0, asm.Word),
			asm.FnGetCurrentTask.Call(),
			asm.Mov.Reg(asm.R8, asm.R0),
		},
		readPointer(asm.R9, asm.R8, o.TaskMM),
		asm.Instructions{asm.StoreMem(asm.RFP, slotPeer+20, asm.R9, asm.Word)})
}

// chosePort goes to a label when the program chose the local port of the socket in R6 itself, or when it did not.
func chosePort(d *DatagramOffsets, chose bool, label string) asm.Instructions {
	jump := asm.JEq
	if chose {
		jump = asm.JNE
	}
	return join(readStack(slotName, 1, asm.R6, d.UserLocks),
		asm.Instructions{asm.LoadMem(asm.R1, asm.RFP, slotName, asm.Byte), asm.And.Imm(asm.R1, d.UserLocksMask), jump.Imm(asm.R1, 0, label)})
}

func udpName(what string, six bool) string {
	if six {
		return "udpv6_" + what
	}
	return "udp_" + what
}

// sendProgram runs when a program sends a datagram: udp_sendmsg(sk, msg, len) and its twin for IPv6. probe attaches it as a kprobe, for kernels without the cheaper way. There
// nobody looks at what is received (receiveProgram), and every socket with a port the program chose is left out instead.
func sendProgram(o Offsets, ns Namespace, six, probe bool) *ebpf.ProgramSpec {
	p := &ebpf.ProgramSpec{Name: "ol_sec_send", Type: ebpf.Tracing, AttachType: ebpf.AttachTraceFEntry, AttachTo: udpName("sendmsg", six), License: "GPL"}
	sk, msg := int16(0), int16(8)
	var own asm.Instructions
	if probe {
		p.Type, p.AttachType, p.AttachTo = ebpf.Kprobe, ebpf.AttachNone, ""
		if runtime.GOARCH == "amd64" {
			sk, msg = 112, 104 // rdi and rsi in struct pt_regs
		}
		own = chosePort(o.Datagram, true, "out")
	}
	p.Instructions = join(
		asm.Instructions{asm.LoadMem(asm.R6, asm.R1, sk, asm.DWord), asm.LoadMem(asm.R9, asm.R1, msg, asm.DWord)},
		own,
		peer(o, six, true),
		stackCall(asm.FnMapLookupElem, mapSent, slotPeer, 0, 0),
		asm.Instructions{
			asm.JEq.Imm(asm.R0, 0, "new"),
			asm.LoadMem(asm.R9, asm.R0, 0, asm.DWord),
			asm.JEq.Imm(asm.R9, 0, "out"), // an answer
			asm.FnKtimeGetNs.Call(),
			asm.Sub.Reg(asm.R0, asm.R9),
			asm.LoadImm(asm.R1, sentAgain, asm.DWord),
			asm.JLT.Reg(asm.R0, asm.R1, "out"),
			asm.FnKtimeGetNs.Call().WithSymbol("new"),
			asm.StoreMem(asm.RFP, slotNow, asm.R0, asm.DWord),
		},
		stackCall(asm.FnMapUpdateElem, mapSent, slotPeer, slotNow, 0),
		asm.Instructions{
			asm.LoadMem(asm.R1, asm.RFP, slotPeer+16, asm.Word),
			asm.StoreMem(asm.RFP, slotRateKey, asm.R1, asm.DWord),
		},
		stackCall(asm.FnMapLookupElem, mapRate, slotRateKey, 0, 0),
		asm.Instructions{
			asm.LoadMem(asm.R2, asm.RFP, slotNow, asm.DWord),
			asm.JNE.Imm(asm.R0, 0, "again"),
			asm.StoreMem(asm.RFP, slotRate, asm.R2, asm.DWord),
			asm.Mov.Imm(asm.R1, 1),
			asm.StoreMem(asm.RFP, slotRate+8, asm.R1, asm.DWord),
		},
		stackCall(asm.FnMapUpdateElem, mapRate, slotRateKey, slotRate, 0),
		asm.Instructions{
			asm.Ja.Label("report"),
			asm.LoadMem(asm.R1, asm.R0, 0, asm.DWord).WithSymbol("again"),
			asm.Mov.Reg(asm.R3, asm.R2),
			asm.Sub.Reg(asm.R3, asm.R1),
			asm.LoadImm(asm.R1, rateSpan, asm.DWord),
			asm.JLT.Reg(asm.R3, asm.R1, "count"),
			asm.StoreMem(asm.R0, 0, asm.R2, asm.DWord),
			asm.Mov.Imm(asm.R1, 1),
			asm.StoreMem(asm.R0, 8, asm.R1, asm.DWord),
			asm.Ja.Label("report"),
			asm.LoadMem(asm.R1, asm.R0, 8, asm.DWord).WithSymbol("count"),
			asm.JGE.Imm(asm.R1, ratePer, "out"),
			asm.Add.Imm(asm.R1, 1),
			asm.StoreMem(asm.R0, 8, asm.R1, asm.DWord),
			asm.Mov.Imm(asm.R0, 0).WithSymbol("report"),
		},
		reserve(kindConnect, sizeConn, sizeConn),
		who(o, ns),
		asm.Instructions{
			asm.StoreImm(asm.R7, offProtocol, protocolUDP, asm.Word),
			asm.StoreImm(asm.R7, 16, afINET6, asm.Half),
			asm.LoadMem(asm.R1, asm.RFP, slotPeer+24, asm.Half), asm.StoreMem(asm.R7, 18, asm.R1, asm.Half),
			asm.LoadMem(asm.R1, asm.RFP, slotPeer, asm.DWord), asm.StoreMem(asm.R7, 40, asm.R1, asm.DWord),
			asm.LoadMem(asm.R1, asm.RFP, slotPeer+8, asm.DWord), asm.StoreMem(asm.R7, 48, asm.R1, asm.DWord),
			asm.Mov.Reg(asm.R1, asm.R7), asm.Add.Imm(asm.R1, offComm),
			asm.Mov.Imm(asm.R2, 16),
			asm.FnGetCurrentComm.Call(),
		},
		finish(ns))
	return p
}

// receiveProgram runs when a program has received a datagram on a port it chose itself. Whoever sent it spoke first, so what the program sends there is an answer and not a
// connection it opens. What the program sent to before stays what it is.
func receiveProgram(o Offsets, six bool) *ebpf.ProgramSpec {
	d := o.Datagram
	return &ebpf.ProgramSpec{Name: "ol_sec_receive", Type: ebpf.Tracing, AttachType: ebpf.AttachTraceFExit, AttachTo: udpName("recvmsg", six), License: "GPL", Instructions: join(
		asm.Instructions{
			asm.LoadMem(asm.R6, asm.R1, 0, asm.DWord), asm.LoadMem(asm.R9, asm.R1, 8, asm.DWord),
			asm.LoadMem(asm.R1, asm.R1, int16(8*d.RecvArgs), asm.DWord),
			asm.LSh.Imm(asm.R1, 32),
			asm.JSLT.Imm(asm.R1, 0, "out"), // there was nothing
		},
		chosePort(d, false, "out"),
		peer(o, six, false),
		stackCall(asm.FnMapLookupElem, mapSent, slotPeer, 0, 0),
		asm.Instructions{
			asm.JNE.Imm(asm.R0, 0, "out"),
			asm.StoreMem(asm.RFP, slotNow, asm.R0, asm.DWord),
		},
		stackCall(asm.FnMapUpdateElem, mapSent, slotPeer, slotNow, 1), // BPF_NOEXIST
		asm.Instructions{asm.Mov.Imm(asm.R0, 0).WithSymbol("out"), asm.Return()})}
}
