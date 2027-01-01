package pkgdb

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Listed returns which of the paths belong to an installed package, whatever they hold now. Unlike Annotate it asks for any path, which for rpm
// means going through every file of every package: remember the answer until Stamp changes. An error means that the answer is not known.
func (d *DB) Listed(ctx context.Context, paths []string) (map[string]bool, error) {
	want := map[string][]string{}
	for _, p := range paths {
		want[norm(p)] = append(want[norm(p)], p)
	}
	out := map[string]bool{}
	see := func(p string) {
		for _, orig := range want[norm(p)] {
			out[orig] = true
		}
	}
	switch {
	case len(paths) == 0:
	case d.exists("/var/lib/dpkg/status"):
		info := d.abs("/var/lib/dpkg/info")
		entries, err := os.ReadDir(info)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".list") {
				scan(filepath.Join(info, e.Name()), func(l []byte) { see(string(l)) })
			}
		}
		for from, m := range d.diversions() { // a file of a package under another name, and what the package manager was told to expect in its place
			see(m.to)
			see(from)
		}
	case d.exists("/var/lib/rpm") || d.exists("/usr/lib/sysimage/rpm"):
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		const format = `[%{FILENAMES}\n]`
		if d.Run != nil {
			b, err := d.Run(ctx, "-qa", "--qf", format)
			for l := range strings.Lines(string(b)) {
				see(strings.TrimRight(l, "\n"))
			}
			return out, err
		}
		cmd := exec.CommandContext(ctx, "/usr/bin/rpm", "-qa", "--qf", format)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "HOME=/nonexistent"}
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(pipe)
		sc.Buffer(make([]byte, 0, 16<<10), 1<<20)
		for sc.Scan() {
			see(sc.Text())
		}
		if err := cmd.Wait(); err != nil {
			return nil, fmt.Errorf("rpm: %w", err)
		}
	}
	return out, nil
}
