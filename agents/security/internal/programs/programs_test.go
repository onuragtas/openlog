package programs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// host is a made-up /proc.
type host struct {
	*testing.T
	dir string
	c   *Collector
}

func newHost(t *testing.T) *host {
	h := &host{T: t, dir: t.TempDir()}
	h.write("proc/uptime", "10000.50 1.0\n")
	h.c = &Collector{Proc: filepath.Join(h.dir, "proc"), Stamp: func() string { return "1" },
		Listed: func(context.Context, []string) (map[string]bool, error) { return nil, nil }}
	return h
}

func (h *host) write(name, body string) string {
	h.Helper()
	p := filepath.Join(h.dir, name)
	if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte(body), 0o755)); err != nil {
		h.Fatal(err)
	}
	return p
}

// run starts a process; age in seconds.
func (h *host) run(pid, parent, age int, cgroup, exe string) {
	h.Helper()
	d := fmt.Sprintf("proc/%d/", pid)
	h.write(d+"cgroup", "0::"+cgroup+"\n")
	h.write(d+"stat", fmt.Sprintf("%d (a) b) S %d 1 1 0 -1 4194304 1 1 1 1 1 1 1 1 20 0 1 0 %d 1 1", pid, parent, (10000-age)*100))
	_ = os.Remove(filepath.Join(h.dir, d, "exe"))
	if err := os.Symlink(exe, filepath.Join(h.dir, d, "exe")); err != nil {
		h.Fatal(err)
	}
}

func (h *host) collect() sensorevent.Programs {
	h.Helper()
	r, err := h.c.Collect(h.Context())
	if err != nil {
		h.Fatal(err)
	}
	for i := range r.Programs {
		r.Programs[i].Path = strings.TrimPrefix(r.Programs[i].Path, h.dir)
	}
	return r
}

func TestCollect(t *testing.T) {
	h := newHost(t)
	api, pkg := h.write("opt/shop/api", "api v1"), h.write("opt/vendor/agent", "packaged")
	h.c.Listed = func(_ context.Context, paths []string) (map[string]bool, error) {
		return map[string]bool{pkg: true}, nil
	}
	h.run(10, 1, 5000, "/system.slice/shop.service", api)
	h.run(11, 1, 5000, "/system.slice/system-shop.slice/shop@2.service", api)
	h.run(12, 1, 5000, "/system.slice/vendor.service", pkg)
	h.run(13, 1, 5000, "/system.slice/ssh.service", "/usr/sbin/sshd")
	h.run(14, 1, 5000, "/system.slice/web.service", "/usr/bin/node")
	h.run(15, 1, 5000, "/user.slice/user-1000.slice/user@1000.service/app.slice/mine.service", h.write("home/a/mine", "mine"))
	h.run(16, 1, 5000, "/system.slice/docker-"+strings.Repeat("a", 64)+".scope", h.write("x/container", "c"))
	h.run(17, 1, 5000, "/system.slice/pod.service/libpod-payload-"+strings.Repeat("a", 64), h.write("x/container", "c"))
	h.run(18, 10, 5, "/system.slice/shop.service", h.write("opt/shop/helper", "short"))
	h.run(19, 10, 500, "/system.slice/shop.service", h.write("opt/shop/worker", "long"))
	h.run(20, 10, 500, "/system.slice/shop.service", "/usr/bin/python3.11")
	h.run(21, 1, 5000, "/system.slice/mem.service", "/memfd:x (deleted)")
	h.run(22, 1, 5000, "/", h.write("x/none", "no service"))
	r := h.collect()
	var got []string
	for _, p := range r.Programs {
		got = append(got, fmt.Sprintf("%s %s %s", p.Path, strings.Join(p.Units, ","), p.Skipped))
	}
	want := []string{"/opt/shop/api shop.service,shop@2.service ", "/opt/shop/worker shop.service ", "/usr/bin/node web.service interpreter"}
	if !slices.Equal(got, want) || r.Truncated {
		t.Fatalf("%q", got)
	}
	sum := sha256.Sum256([]byte("api v1"))
	if r.Programs[0].SHA256 != hex.EncodeToString(sum[:]) || r.Programs[0].Size != 6 || r.Programs[2].SHA256 != "" {
		t.Fatalf("%+v", r.Programs)
	}
}

func TestHashIsReadOnceAndAgainAfterAChange(t *testing.T) {
	h := newHost(t)
	api := h.write("opt/shop/api", strings.Repeat("a", 3*chunk))
	h.run(10, 1, 5000, "/system.slice/shop.service", api)
	pauses, slept := 0, time.Duration(0)
	h.c.Share = 0.005
	h.c.Pause = func(_ context.Context, d time.Duration) { pauses++; slept = max(slept, d) }
	first := h.collect().Programs[0].SHA256
	if pauses != 3 || slept > maxPause || slept == 0 {
		t.Fatalf("%d pauses of up to %s", pauses, slept)
	}
	if h.collect(); pauses != 3 {
		t.Fatal("read again")
	}
	// Another file is put in its place, with the same size and time of change.
	at := time.Unix(1700000000, 0)
	_ = os.Chtimes(api, at, at)
	h.collect()
	pauses = 0
	_ = os.Remove(api)
	h.write("opt/shop/api", strings.Repeat("b", 3*chunk))
	_ = os.Chtimes(api, at, at)
	if second := h.collect().Programs[0].SHA256; second == first || pauses != 3 {
		t.Fatal("the change was not seen")
	}
}

func TestLimits(t *testing.T) {
	h := newHost(t)
	h.c.maxSize = 10
	h.run(10, 1, 5000, "/system.slice/big.service", h.write("opt/big/big", "more than ten bytes"))
	if p := h.collect().Programs[0]; p.Skipped != sensorevent.SkippedTooLarge || p.SHA256 != "" {
		t.Fatalf("%+v", p)
	}
	for i := range sensorevent.MaxPrograms + 5 {
		h.run(100+i, 1, 5000, fmt.Sprintf("/system.slice/s%d.service", i), h.write(fmt.Sprintf("opt/s/%d", i), "x"))
	}
	if r := h.collect(); len(r.Programs) != sensorevent.MaxPrograms || !r.Truncated {
		t.Fatalf("%d %v", len(r.Programs), r.Truncated)
	}
	// What the package manager cannot tell is not guessed: a program of a package would look like a stranger's.
	h.c.Stamp = func() string { return "2" }
	h.c.Listed = func(context.Context, []string) (map[string]bool, error) { return nil, errors.New("locked") }
	if _, err := h.c.Collect(t.Context()); err == nil {
		t.Fatal("no error")
	}
}
