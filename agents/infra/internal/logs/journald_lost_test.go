//go:build !windows

package logs

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// fakeJournal is a journalctl that prints one entry, or none when the file "empty" exists.
func fakeJournal(t *testing.T, h *harness, cursor string) (empty func()) {
	t.Helper()
	bin := h.path("journalctl")
	script := "#!/bin/sh\n[ -e " + h.path("empty") + " ] || printf '__CURSOR=" + cursor + "\\nMESSAGE=x\\n\\n'\ncase \"$*\" in *--follow*) exec sleep 60 ;; *) echo >> " + h.path("asked") + " ;; esac\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	h.cfg.Files = nil
	h.cfg.Journald.Enabled, h.cfg.Journald.JournalctlPath = true, bin
	return func() {
		if err := os.WriteFile(h.path("empty"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func cursorAt(at time.Time) string { return fmt.Sprintf("s=aa;i=1;b=bb;m=1;t=%x;x=cc", at.UnixMicro()) }

func TestAJournalThatWasEmptiedIsReported(t *testing.T) {
	h := newHarness(t)
	empty := fakeJournal(t, h, cursorAt(time.Now()))
	if err := os.MkdirAll(h.path("var/log/journal/m"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.path("var/log/journal/m/system.journal"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	h.start()
	h.m.journalCheck = 100 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); h.m.Run(ctx) }()
	defer func() { cancel(); <-done }()
	lost := func() (n int) {
		for _, b := range h.sink.bodies() {
			if strings.HasPrefix(b, JournalLostText) {
				n++
			}
		}
		return n
	}
	// Until it was looked for a few times, however slow the machine is.
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if b, _ := os.ReadFile(h.path("asked")); len(b) >= 3 {
			break
		}
	}
	if lost() != 0 {
		t.Fatalf("reported while the entry is there: %q", h.sink.bodies())
	}
	empty()
	deadline := time.Now().Add(30 * time.Second)
	for lost() == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if lost() == 0 {
		t.Fatalf("not reported: %q", h.sink.bodies())
	}
}

func TestSameEntry(t *testing.T) {
	a := "s=1;i=9;b=bb;m=5;t=60d1;x=ff"
	if !sameEntry(a, "s=2;i=1;b=bb;m=5;t=60d1;x=ff") {
		t.Error("an entry that journald copied to the disk is another one")
	}
	if sameEntry(a, "s=1;i=10;b=bb;m=6;t=60d2;x=fe") || sameEntry("", "") {
		t.Error("two entries are the same")
	}
}
