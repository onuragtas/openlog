package evidence

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func host(t *testing.T) (*Host, func(p, s string)) {
	root := t.TempDir()
	put := func(p, s string) {
		t.Helper()
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &Host{Root: root, User: func(uint32) string { return "www-data" }}, put
}

func TestEvidence(t *testing.T) {
	h, put := host(t)
	put("/proc/stat", "cpu 1\nbtime 1799000000\n")
	stat := func(pid, ppid int, comm string) {
		put(fmt.Sprintf("/proc/%d/stat", pid), fmt.Sprintf("%d (%s) S %d 1 1 0 -1 0 0 0 0 0 0 0 0 0 20 0 1 0 100 0", pid, comm, ppid))
	}
	stat(1, 0, "systemd")
	stat(2, 0, "kthreadd")
	stat(3, 2, "kworker")
	stat(50, 1, "php-fpm")
	stat(51, 50, "bash")
	put("/proc/51/cmdline", "bash\x00-c\x00mysql --password=hunter2 x\x00")
	put("/proc/51/environ", "API_TOKEN=hunter2\x00PATH=/bin\x00")
	put("/proc/51/status", "Name:\tbash\nUid:\t33\t33\t33\t33\nSigQ:\t1\n")
	put("/proc/1/net/tcp", "  sl  local_address rem_address   st tx rx tr tm retr uid timeout inode\n   0: 0700A8C0:0016 00000000:0000 0A 0:0 0:0 0 0 0 11 1\n   1: 0700A8C0:C001 097100CB:115C 01 0:0 0:0 0 33 0 77 1\n")
	if err := os.MkdirAll(filepath.Join(h.Root, "/proc/51/fd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("socket:[77]", filepath.Join(h.Root, "/proc/51/fd/0")); err != nil {
		t.Fatal(err)
	}
	put("/tmp/new.sh", "secret text")
	put("/var/www/html/old.php", "x")
	rec := make([]byte, wtmpLayout(runtime.GOARCH).size)
	rec[0] = 7
	copy(rec[8:], "pts/0")
	copy(rec[44:], "alice")
	copy(rec[76:], "192.0.2.4")
	binary.LittleEndian.PutUint32(rec[wtmpLayout(runtime.GOARCH).seconds:], 1_798_761_600)
	put("/var/log/wtmp", string(rec))
	h.Containers = func() []string { return []string{"shop shop:1"} }

	p := h.Process(51)
	e := Pack("socket", "/usr/bin/bash", 51, append([]sensorevent.EvidenceSection{p}, h.Rest(context.Background())...))
	text := fmt.Sprint(e)
	for _, want := range []string{"started by 50", "environment API_TOKEN", "environment PATH=/bin", "Uid: 33 33 33 33", "· · 51 user www-data", "tcp connected 192.168.0.7:49153 with 203.0.113.9:4444 bash (process 51)",
		"tcp listening 192.168.0.7:22", "signed in: alice at 2027-01-01 00:00:00 on pts/0 from 192.0.2.4", "/tmp/new.sh", "shop shop:1", "open 0: socket:[77]"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing", want)
		}
	}
	for _, no := range []string{"hunter2", "secret text", "kworker"} {
		if strings.Contains(text, no) {
			t.Errorf("%q is in it", no)
		}
	}
	h.Now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if s := fmt.Sprint(h.Rest(context.Background())); strings.Contains(s, "/tmp/new.sh") {
		t.Error("a file that did not change lately")
	}
	if s := h.Process(99); !strings.Contains(fmt.Sprint(s), "already ended") {
		t.Errorf("%+v", s)
	}
}

func TestPackStaysSmall(t *testing.T) {
	var s []sensorevent.EvidenceSection
	for _, n := range []string{"a", "b", "c"} {
		x := sensorevent.EvidenceSection{Name: n}
		for range 5000 {
			x.Lines = append(x.Lines, strings.Repeat("x y ", 200))
		}
		s = append(s, x)
	}
	e := Pack("x", "", 0, s)
	size := 0
	for _, x := range e.Sections {
		for _, l := range x.Lines {
			size += len(l)
		}
	}
	if len(e.Sections) != 3 || !e.Truncated || size > sensorevent.MaxEvidenceBytes {
		t.Errorf("%d sections, %d bytes, truncated %t", len(e.Sections), size, e.Truncated)
	}
}
