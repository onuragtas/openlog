package sensor

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

type fakeDB struct {
	shipped map[string]string // path -> hash the package shipped
	busy    bool
}

func (d *fakeDB) Annotate(_ context.Context, _ string, l []sensorevent.File) {
	for i := range l {
		if sum, ok := d.shipped[l[i].Path]; ok {
			l[i].Package, l[i].Pristine = "pkg", sum == l[i].SHA256
		}
	}
}

func (d *fakeDB) Owns(_ context.Context, paths []string) map[string]bool {
	out := map[string]bool{}
	for _, p := range paths {
		_, out[p] = d.shipped[p]
	}
	return out
}
func (d *fakeDB) Busy() bool { return d.busy }

func result(pairs ...string) files.Result {
	var r files.Result
	for _, p := range pairs {
		path, sum, _ := strings.Cut(p, "=")
		r.Files = append(r.Files, sensorevent.File{Path: path, Type: "file", SHA256: sum, Mode: "644"})
	}
	return r
}

func TestTracker(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	db := &fakeDB{shipped: map[string]string{"/p": "1", "/q": "1"}}
	tr := &tracker{category: sensorevent.CategoryCron}
	want := func(step string, r files.Result, expect ...string) {
		t.Helper()
		changed, removed := tr.pass(ctx, r, db, now)
		var got []string
		for _, f := range changed {
			got = append(got, fmt.Sprintf("%s=%s %t", f.Path, f.SHA256, f.Pristine))
		}
		for _, x := range removed {
			got = append(got, fmt.Sprintf("-%s %t", x.Path, x.Explained))
		}
		if !slices.Equal(got, expect) {
			t.Fatalf("%s: %q, want %q", step, got, expect)
		}
	}
	want("first", result("/p=1", "/q=1", "/a=1"))
	want("same", result("/p=1", "/q=1", "/a=1"))
	want("changed", result("/p=1", "/q=1", "/a=2"), "/a=2 false")

	// An upgrade: the file is new before the package manager has written down that it is.
	db.busy = true
	want("unpacked", result("/p=2", "/q=1", "/a=2"))
	db.shipped["/p"] = "2"
	want("recorded", result("/p=2", "/q=1", "/a=2"))
	db.busy = false
	want("finished", result("/p=2", "/q=1", "/a=2"), "/p=2 true")
	db.busy = true
	// Somebody uses the noise: it is said when the package manager is done, or after a while.
	want("held", result("/p=2", "/q=1", "/a=3"))
	db.busy = false
	want("done", result("/p=2", "/q=1", "/a=3"), "/a=3 false")
	db.busy = true
	want("held again", result("/p=2", "/q=1", "/a=4"))
	now = now.Add(holdFor)
	want("long enough", result("/p=2", "/q=1", "/a=4"), "/a=4 false")
	want("held, one after the other", result("/p=2", "/q=1", "/a=6"))
	want("held, one after the other", result("/p=2", "/q=1", "/a=7"))
	db.busy = false
	want("both are said", result("/p=2", "/q=1", "/a=7"), "/a=6 false", "/a=7 false")
	db.busy = true
	want("back to 4", result("/p=2", "/q=1", "/a=4"))
	now = now.Add(holdFor)
	want("back to 4", result("/p=2", "/q=1", "/a=4"), "/a=4 false")
	want("held, and put back", result("/p=2", "/q=1", "/a=5"))
	want("it was there", result("/p=2", "/q=1", "/a=4"), "/a=5 false")
	db.busy = false
	want("and is back", result("/p=2", "/q=1", "/a=4"), "/a=4 false")

	db.busy = true
	want("came", result("/p=2", "/q=1", "/a=4", "/tmp=1", "/x.dpkg-new=1"))
	want("and went", result("/p=2", "/q=1", "/a=4"))
	db.busy = false
	want("said", result("/p=2", "/q=1", "/a=4"), "/tmp=1 false")
	want("and gone", result("/p=2", "/q=1", "/a=4"), "-/tmp false")

	delete(db.shipped, "/q")
	want("a package was removed", result("/p=2", "/a=4"), "-/q true")
	want("a file was deleted", result("/a=4"), "-/p false")
	want("a directory that cannot be read", files.Result{Err: errors.New("x")})
	want("and can again", result("/a=4"))
}

func TestInOrder(t *testing.T) {
	var got []string
	for _, r := range inOrder(result("/a=1", "/b=1", "/a=2", "/a=3").Files) {
		s := ""
		for _, f := range r {
			s += f.Path + f.SHA256
		}
		got = append(got, s)
	}
	if !slices.Equal(got, []string{"/a1/b1", "/a2", "/a3"}) {
		t.Errorf("%q", got)
	}
}

func TestFolder(t *testing.T) {
	now := time.Now()
	f := newFolder()
	p := sensorevent.Process{Program: "/bin/x", CommandLine: "x 1", Count: 1}
	sent := 0
	for range 1000 {
		if f.process(&p, now, false) {
			sent++
		}
	}
	if sent != 1 || len(f.close(now, false)) != 0 {
		t.Fatalf("%d sent", sent)
	}
	out := f.close(now.Add(f.window), false)
	if len(out) != 1 || out[0].body.(sensorevent.Process).Count != 999 {
		t.Fatalf("%+v", out)
	}
	for i := range 3000 {
		q := p
		q.CommandLine = fmt.Sprint("x ", i)
		if f.process(&q, now, false) {
			sent++
		}
	}
	if f.shed == 0 || sent > f.perMinute+1 {
		t.Fatalf("%d sent, %d shed", sent, f.shed)
	}
	// What tells most is never shed, and keeps its command line.
	a, b := p, p
	a.Gained, b.Gained, b.CommandLine = true, true, "x 2"
	if !f.process(&a, now, true) || !f.process(&b, now, true) {
		t.Fatal("shed a process that became root")
	}
	g := newFolder()
	if c := p; !g.process(&p, now, true) || g.process(&c, now, true) {
		t.Fatal("coarse")
	}
	d := p
	d.CommandLine = "other"
	if g.process(&d, now, true) {
		t.Fatal("coarse folding looks at the command line")
	}
}

// A build runs the same command as somebody outside of it, and within the same five minutes.
func TestFolderKeepsBuildsApart(t *testing.T) {
	now, f := time.Now(), newFolder()
	in := sensorevent.Process{Program: "/usr/bin/curl", CommandLine: "curl x", User: "jenkins", Directory: "/var/lib/jenkins/workspace/a", Count: 1}
	other, out, job := in, in, in
	other.Directory, out.Directory, job.StartedBy = "/var/lib/jenkins/workspace/b", "/var/lib/jenkins", sensorevent.StartedByJob
	if !f.process(&in, now, false) || f.process(&other, now, false) || !f.process(&out, now, false) || !f.process(&job, now, false) {
		t.Fatal("folded wrongly")
	}
	a := sensorevent.Attach{Program: "/usr/bin/x", TargetProgram: "/usr/sbin/sshd", Count: 1}
	b := a
	b.TargetProgram = "/usr/bin/y"
	if !f.attach(&a, now) || f.attach(&a, now) || !f.attach(&b, now) {
		t.Fatal("attach")
	}
}

// UDP and TCP to the same place are two events of two kinds.
func TestFolderKeepsTheProtocolApart(t *testing.T) {
	now, f := time.Now(), newFolder()
	tcp := sensorevent.Connection{Program: "/bin/x", RemoteIP: "203.0.113.7", RemotePort: 443, Count: 1}
	udp := tcp
	udp.Protocol = sensorevent.ProtocolUDP
	if !f.connection(&tcp, now) || !f.connection(&udp, now) || f.connection(&udp, now) {
		t.Fatal("one is taken for the other")
	}
	if out := f.close(now.Add(f.window), false); len(out) != 1 || out[0].kind != sensorevent.KindDatagram || out[0].body.(sensorevent.Connection).Protocol != "udp" {
		t.Fatalf("%+v", out)
	}
}

func TestBudget(t *testing.T) {
	now := time.Now()
	b := &budget{cpuLimit: 2, memLimit: 100 << 20}
	step := func(n int, cpu float64, rss int64) (level int) {
		for range n {
			now = now.Add(budgetTick)
			level, _ = b.step(cpu, rss, now, false)
		}
		return level
	}
	if l := step(20, 1.9, 50<<20); l != 0 {
		t.Fatal(l)
	}
	if l := step(1, 11, 50<<20); l != 1 { // average of a minute: 3.4
		t.Fatal(l)
	}
	if l := step(60, 3.9, 0); l != 1 {
		t.Fatal("blind for a little more than the limit", l)
	}
	b.samples = nil
	if l := step(budgetSpan-1, 5, 0); l != 1 {
		t.Fatal("judged before a minute has passed")
	}
	if l := step(1, 5, 0); l != 2 || !strings.Contains(b.reason, "CPU") {
		t.Fatal(l, b.reason)
	}
	if l := step(25, 0.1, 0); l != 2 {
		t.Fatal("came back too early")
	}
	if l := step(10, 0.1, 0); l != 1 {
		t.Fatal(l)
	}
	if l := step(40, 0.1, 0); l != 0 || b.reason != "" {
		t.Fatal(l, b.reason)
	}
	if l := step(1, 0.1, 200<<20); l != 1 || !strings.Contains(b.reason, "memory") {
		t.Fatal(l, b.reason)
	}
}

func TestStarting(t *testing.T) {
	s := &Sensor{started: time.Now()}
	after := func(d time.Duration) bool { return s.starting(s.started.Add(d)) }
	if !after(5*time.Minute) || after(2*time.Hour) {
		t.Error("the first look is not over, and must be some day")
	}
	s.scanned.Store(true)
	if !after(5 * time.Minute) {
		t.Error("large programs are still being hashed")
	}
	s.hashed.Store(true)
	if after(5*time.Minute) || !after(time.Minute) {
		t.Error("everything was read")
	}
}

// The first walk over every file system may cost 8%. It is over when it is over, and the minute after it is judged by itself.
func TestBudgetAfterTheStart(t *testing.T) {
	now := time.Now()
	b := &budget{cpuLimit: 2, memLimit: 100 << 20}
	for range 20 {
		now = now.Add(budgetTick)
		if l, _ := b.step(8, 0, now, true); l != 0 {
			t.Fatal("judged while it starts")
		}
	}
	for i := range 20 {
		now = now.Add(budgetTick)
		cpu := 1.2
		if i == 0 { // the walk ended within this one
			cpu = 7
		}
		if l, why := b.step(cpu, 0, now, false); l != 0 {
			t.Fatal(i, why)
		}
	}
}
