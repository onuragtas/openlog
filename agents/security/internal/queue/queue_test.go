package queue

import (
	"bytes"
	"testing"
)

func open(t *testing.T, dir string, max int64) *Queue {
	t.Helper()
	q, err := Open(dir, max)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestNothingIsLostAcrossARestart(t *testing.T) {
	dir := t.TempDir()
	q := open(t, dir, 1000)
	for _, s := range []string{"a", "b", "c"} {
		if err := q.Add([]byte(s), 1, PriorityEvents); err != nil {
			t.Fatal(err)
		}
	}
	it, b, _ := q.Next()
	if string(b) != "a" {
		t.Fatalf("%q", b)
	}
	// Sent, and the process dies before it is confirmed: it is sent again.
	q = open(t, dir, 1000)
	if _, b, _ := q.Next(); string(b) != "a" {
		t.Fatalf("%q", b)
	}
	q.Done(it)
	q = open(t, dir, 1000)
	if _, b, _ := q.Next(); string(b) != "b" {
		t.Fatalf("%q", b)
	}
	if n, _, lost := q.Stats(); n != 2 || lost != 0 {
		t.Fatalf("%d waiting, %d lost", n, lost)
	}
	_ = q.Add([]byte("d"), 1, PriorityEvents)
	if last := q.items[len(q.items)-1]; last.Seq != 4 {
		t.Fatalf("a number was used twice: %d", last.Seq)
	}
}

func TestOverflowIsCountedAndSparesFileReports(t *testing.T) {
	dir := t.TempDir()
	q := open(t, dir, 100)
	ten := bytes.Repeat([]byte("x"), 10)
	_ = q.Add(ten, 1, PriorityFiles)
	for range 20 {
		_ = q.Add(ten, 3, PriorityEvents)
	}
	n, size, lost := q.Stats()
	if size != 100 || n != 1+9*3 || lost != 11*3 {
		t.Fatalf("%d events, %d bytes, %d lost", n, size, lost)
	}
	if it, _, _ := q.Next(); it.Priority != PriorityFiles {
		t.Fatal("a file report was given up for events")
	}
	for range 20 {
		_ = q.Add(ten, 1, PriorityFiles)
	}
	if err := q.Add(ten, 5, PriorityEvents); err == nil {
		t.Fatal("events pushed a file report out")
	}
	_, _, before := q.Stats()
	if _, _, after := open(t, dir, 100).Stats(); after != before || after <= lost {
		t.Fatalf("the count did not survive the restart: %d, %d", before, after)
	}
}
