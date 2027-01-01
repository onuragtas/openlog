//go:build apt

package inventory

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
)

// Asks apt itself about every installed package of a real Debian or Ubuntu (test/aptlists/run.sh).
func TestAptAgrees(t *testing.T) {
	c := &Collector{FS: hostfs.New("/")}
	c.Collect()
	start := time.Now()
	for c.PackageListsRead() == 0 {
		if time.Since(start) > time.Minute {
			t.Fatal("the lists were not read")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Logf("read in %s", time.Since(start).Round(time.Millisecond))
	d := c.Collect()
	if !d.OS.PackageLists {
		t.Fatal("no answer")
	}
	args := []string{"policy"}
	for _, p := range d.Packages {
		args = append(args, p.Name)
	}
	out, err := exec.Command("apt-cache", args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	candidates, name := map[string]string{}, ""
	for line := range strings.Lines(string(out)) {
		if v, ok := strings.CutPrefix(line, "  Candidate: "); ok {
			candidates[name] = strings.TrimSpace(v)
		} else if line[0] != ' ' {
			name = strings.TrimSuffix(strings.TrimSpace(line), ":")
		}
	}
	for _, p := range d.Packages {
		if apt := candidates[p.Name]; (p.Candidate != "") != (apt != p.Version) {
			t.Errorf("%s %s: candidate %q, apt says %q", p.Name, p.Version, p.Candidate, apt)
		}
		if p.Candidate != "" || p.DroppedIn != "" || p.Hold {
			t.Logf("%s %s (%s): candidate %q, dropped in %q, hold %v", p.Name, p.Version, p.Source, p.Candidate, p.DroppedIn, p.Hold)
		}
	}
	t.Logf("%d packages compared", len(candidates))
}
