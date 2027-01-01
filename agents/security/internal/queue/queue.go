// Package queue keeps events on the disk until openlog has confirmed them (docs/contracts/security-sensor.md §3).
//
// One file holds the events of about a second. A file is written completely, or not at all, and removed only after the server took it. When there is no
// room the oldest file with the least important events goes first, and what was in it is counted.
package queue

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Priorities. File reports are changes on top of each other and the most telling; they are given up last.
const (
	PriorityFiles  = 0
	PriorityEvents = 1
)

// Item is a queued file.
type Item struct {
	Seq      uint64
	Priority int
	Events   int
	Size     int64
}

func (i Item) name() string { return fmt.Sprintf("%020d-%d-%d.pb", i.Seq, i.Priority, i.Events) }

// Queue is a directory of payloads. It is safe for concurrent use.
type Queue struct {
	dir string
	max int64

	mu    sync.Mutex
	items []Item // by Seq
	bytes int64
	next  uint64
	lost  int64
	// Ready is signalled when something was added.
	Ready chan struct{}
}

// Open reads what an earlier run left behind.
func Open(dir string, maxBytes int64) (*Queue, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	q := &Queue{dir: dir, max: maxBytes, next: 1, Ready: make(chan struct{}, 1)}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		base, ok := strings.CutSuffix(e.Name(), ".pb")
		if !ok {
			if strings.HasSuffix(e.Name(), ".tmp") {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
			continue
		}
		f := strings.Split(base, "-")
		fi, err := e.Info()
		if len(f) != 3 || err != nil {
			continue
		}
		seq, err1 := strconv.ParseUint(f[0], 10, 64)
		prio, err2 := strconv.Atoi(f[1])
		n, err3 := strconv.Atoi(f[2])
		if errors.Join(err1, err2, err3) != nil {
			continue
		}
		q.items = append(q.items, Item{Seq: seq, Priority: prio, Events: n, Size: fi.Size()})
		q.bytes += fi.Size()
		q.next = max(q.next, seq+1)
	}
	slices.SortFunc(q.items, func(a, b Item) int {
		if a.Seq < b.Seq {
			return -1
		}
		return 1
	})
	if b, err := os.ReadFile(q.lostFile()); err == nil && len(b) == 8 {
		q.lost = int64(binary.LittleEndian.Uint64(b))
	}
	if len(q.items) > 0 {
		q.signal()
	}
	return q, nil
}

func (q *Queue) lostFile() string { return filepath.Join(q.dir, "lost") }

func (q *Queue) signal() {
	select {
	case q.Ready <- struct{}{}:
	default:
	}
}

// Add stores a payload. An error means that it is not stored and its events are counted as lost.
func (q *Queue) Add(payload []byte, events, priority int) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	size := int64(len(payload))
	for q.bytes+size > q.max && len(q.items) > 0 {
		q.drop(priority)
		if q.bytes+size > q.max && !q.canDrop(priority) {
			break
		}
	}
	if q.bytes+size > q.max {
		q.addLost(int64(events))
		return errors.New("the queue is full")
	}
	it := Item{Seq: q.next, Priority: priority, Events: events, Size: size}
	if err := write(filepath.Join(q.dir, it.name()), payload); err != nil {
		q.addLost(int64(events))
		return err
	}
	q.next++
	q.items = append(q.items, it)
	q.bytes += size
	q.signal()
	return nil
}

// canDrop reports whether something may make room for a payload of this priority: never something more important.
func (q *Queue) canDrop(priority int) bool {
	return slices.ContainsFunc(q.items, func(i Item) bool { return i.Priority >= priority })
}

func (q *Queue) drop(priority int) {
	at := -1
	for i, it := range q.items {
		if it.Priority >= priority && (at < 0 || it.Priority > q.items[at].Priority) {
			at = i
		}
	}
	if at < 0 {
		return
	}
	q.addLost(int64(q.items[at].Events))
	q.remove(at)
}

func (q *Queue) remove(at int) {
	_ = os.Remove(filepath.Join(q.dir, q.items[at].name()))
	q.bytes -= q.items[at].Size
	q.items = slices.Delete(q.items, at, at+1)
}

// write makes the payload survive a power failure before it returns.
func write(path string, b []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// Next returns the oldest payload; ok is false when there is none.
func (q *Queue) Next() (it Item, payload []byte, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) > 0 {
		it = q.items[0]
		b, err := os.ReadFile(filepath.Join(q.dir, it.name()))
		if err == nil {
			return it, b, true
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return it, nil, false // a disk that does not answer now may do so later
		}
		q.addLost(int64(it.Events)) // somebody deleted it
		q.remove(0)
	}
	return Item{}, nil, false
}

// Done removes a payload the server has taken.
func (q *Queue) Done(it Item) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if at := slices.IndexFunc(q.items, func(i Item) bool { return i.Seq == it.Seq }); at >= 0 {
		q.remove(at)
	}
}

// AddLost counts events that were lost elsewhere.
func (q *Queue) AddLost(n int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.addLost(n)
}

func (q *Queue) addLost(n int64) {
	if n <= 0 {
		return
	}
	q.lost += n
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(q.lost))
	_ = os.WriteFile(q.lostFile(), b[:], 0o600)
}

// Stats returns how many events and bytes wait, and how many events were lost since the sensor was installed.
func (q *Queue) Stats() (events int, bytes, lost int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, i := range q.items {
		events += i.Events
	}
	return events, q.bytes, q.lost
}
