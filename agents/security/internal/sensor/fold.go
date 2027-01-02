package sensor

import (
	"strconv"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// folder sends the first of several equal events at once and counts the others, so that a job that starts the same program a thousand times a minute is two
// events and not a thousand.
type folder struct {
	window time.Duration
	// perMinute bounds the different events of a minute; the rest is shed.
	perMinute int
	open      map[string]*folded
	minute    time.Time
	sent      int
	shed      int64
}

type folded struct {
	until time.Time
	more  uint32
	again func(count uint32) any
	kind  string
}

const maxFolded = 5000

func newFolder() *folder {
	return &folder{window: 5 * time.Minute, perMinute: 1200, open: map[string]*folded{}}
}

// process returns whether to send the event now. coarse leaves the command line out of what makes two events equal.
func (f *folder) process(p *sensorevent.Process, now time.Time, coarse bool) bool {
	telling := p.Socket || p.Deleted || p.Gained || p.SetUID
	key := "p\x00" + p.Program + "\x00" + p.Parent + "\x00" + p.User + "\x00" + p.LoginUser + "\x00" +
		strconv.FormatBool(p.Socket) + strconv.FormatBool(p.Deleted) + strconv.FormatBool(p.Gained) + strconv.FormatBool(p.SetUID) + strconv.FormatBool(p.Container) +
		// A build and what runs outside of it are never equal.
		p.StartedBy + strconv.FormatBool(p.OutsideWorkspace())
	if !coarse || telling {
		key += "\x00" + p.CommandLine
	}
	c := *p
	return f.add(sensorevent.KindProcess, key, now, telling, func(n uint32) any { c.Count = n; return c })
}

func (f *folder) attach(x *sensorevent.Attach, now time.Time) bool {
	c := *x
	return f.add(sensorevent.KindAttach, "a\x00"+x.Program+"\x00"+x.User+"\x00"+x.LoginUser+"\x00"+x.TargetProgram+"\x00"+x.TargetUser+"\x00"+strconv.FormatBool(x.SameSession)+
		strconv.FormatBool(x.Container)+strconv.FormatBool(x.TargetContainer), now, true, func(n uint32) any { c.Count = n; return c })
}

func (f *folder) connection(x *sensorevent.Connection, now time.Time) bool {
	c := *x
	return f.add(x.Kind(), "c\x00"+x.Program+"\x00"+x.User+"\x00"+x.RemoteIP+"\x00"+strconv.Itoa(int(x.RemotePort))+x.Protocol, now, false,
		func(n uint32) any { c.Count = n; return c })
}

func (f *folder) add(kind, key string, now time.Time, always bool, again func(uint32) any) bool {
	if o := f.open[key]; o != nil && now.Before(o.until) {
		o.more++
		return false
	}
	if now.Sub(f.minute) >= time.Minute {
		f.minute, f.sent = now, 0
	}
	if !always && (f.sent >= f.perMinute || len(f.open) >= maxFolded) {
		f.shed++
		return false
	}
	f.sent++
	// A window that just ended and has not been closed yet still has its count; closing it is left to close.
	if o := f.open[key]; o != nil && o.more > 0 {
		o.until = now.Add(f.window)
		o.more++
		return false
	}
	f.open[key] = &folded{until: now.Add(f.window), again: again, kind: kind}
	return true
}

type foldedEvent struct {
	kind string
	body any
}

// close returns the counts of the windows that have ended; all ends every window.
func (f *folder) close(now time.Time, all bool) []foldedEvent {
	var out []foldedEvent
	for k, o := range f.open {
		if !all && now.Before(o.until) {
			continue
		}
		if o.more > 0 {
			out = append(out, foldedEvent{o.kind, o.again(o.more)})
		}
		delete(f.open, k)
	}
	return out
}
