package posture

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What was on the host before the sensor came. The watch over files takes the first look for how things are meant to be; these places are empty on an ordinary host,
// so what is in them is reported whenever it was put there.

// accounts reports accounts that are root under another name, and those without a password. /etc/shadow is not read.
func (h *Host) accounts(_ context.Context, r *result) error {
	if _, err := h.read("/etc/passwd"); err != nil {
		return err
	}
	for _, a := range (&files.Collector{Root: h.Root}).Accounts() {
		if a.UID == 0 && a.Name != "root" {
			r.add(sensorevent.StateAccountRoot, a.Name, "", "the account %s has the user id 0: whoever signs in with it is root", a.Name)
		}
		if a.NoPassword && a.Login {
			r.add(sensorevent.StateAccountNoPassword, a.Name, "", "the password field of %s in /etc/passwd is empty: no password is asked for where PAM allows that", a.Name)
		}
	}
	return nil
}

// allocators are libraries that programs are started with on purpose, for memory and for tests.
var allocators = regexp.MustCompile(`^lib(?:jemalloc|tcmalloc|mimalloc|hoard|nss_wrapper|uid_wrapper|socket_wrapper|fakeroot|faketime|eatmydata|stdbuf|gtk3-nocsd|asan|tsan|ubsan|SegFault|memusage|pcprofile|dlfaker|vglfaker)[\w.+-]*\.so[\w.]*$`)

var pamRuns = regexp.MustCompile(`^\s*-?(?:auth|account|password|session)\s+(?:\[[^\]]*\]|\S+)\s+(?:\S*/)?(pam_exec|pam_script)\.so\b(.*)$`)

// preload reports code that gets into every program or every sign-in without being one: libraries of /etc/ld.so.preload and of LD_PRELOAD, and programs PAM runs.
func (h *Host) preload(ctx context.Context, r *result) error {
	text, err := h.read("/etc/ld.so.preload")
	if err != nil && !gone(err) {
		return err
	}
	var libs []string
	for l := range strings.Lines(text) {
		l, _, _ = strings.Cut(l, "#")
		libs = append(libs, strings.FieldsFunc(l, func(c rune) bool { return c == ' ' || c == '\t' || c == ':' || c == '\n' })...)
	}
	for _, l := range libs {
		r.add(sensorevent.StatePreloadFile, l, "", "/etc/ld.so.preload loads %s into every program that starts", l)
	}
	if err := h.pamPrograms(ctx, r); err != nil {
		return err
	}
	return h.preloaded(ctx, r)
}

func (h *Host) pamPrograms(ctx context.Context, r *result) error {
	type line struct{ file, module, args string }
	var (
		found []line
		paths []string
	)
	entries, err := os.ReadDir(h.abs("/etc/pam.d"))
	if err != nil && !gone(err) {
		return err
	}
	list := []string{"/etc/pam.conf"}
	for _, e := range entries {
		if !files.Unpacking(e.Name()) {
			list = append(list, path.Join("/etc/pam.d", e.Name()))
		}
	}
	for _, p := range list {
		text, err := h.read(p)
		if err != nil {
			continue
		}
		for l := range strings.Lines(text) {
			if p == "/etc/pam.conf" { // begins with the name of the service
				_, l, _ = strings.Cut(strings.TrimSpace(l), " ")
			}
			m := pamRuns.FindStringSubmatch(strings.TrimRight(l, "\n"))
			if m == nil {
				continue
			}
			x := line{file: p, module: m[1], args: m[2]}
			found = append(found, x)
			if prog := pamProgram(x.args); prog != "" && h.exists(prog) { // rpm gives no answer about a file that is not there
				paths = append(paths, prog)
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	owners := map[string]string{}
	if db := h.pkgs(); db.Kind() != "" && len(paths) > 0 {
		if owners, err = db.Owners(ctx, paths); err != nil {
			return err
		}
	}
	for _, x := range found {
		prog := pamProgram(x.args)
		if o := owners[prog]; prog != "" && o != "" {
			r.note("%s runs %s of the package %s at every sign-in; not reported", x.file, prog, o)
			continue
		}
		what := prog
		if what == "" {
			what = "the scripts of " + x.module
		}
		r.add(sensorevent.StatePAMExec, x.file, x.module, "%s runs %s with %s at every sign-in, and is handed the password when it asks for it", x.file, what, x.module)
	}
	return nil
}

// pamProgram is the program a line of pam_exec starts. Its arguments are not repeated: they can hold anything.
func pamProgram(args string) string {
	for _, a := range strings.Fields(args) {
		if path.IsAbs(a) {
			return path.Clean(a)
		}
	}
	return ""
}

// preloaded looks at LD_PRELOAD of the programs that run. Only the path of the library is taken from the environment.
func (h *Host) preloaded(ctx context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	byID := h.containers(procs)
	type use struct {
		lib   string
		where *container
		root  string
		who   string
	}
	var (
		uses []use
		ask  []string
		seen = map[string]bool{}
	)
	for i := range procs {
		p := &procs[i]
		h.pace()
		v := h.environ(p)["LD_PRELOAD"]
		for _, lib := range strings.FieldsFunc(v, func(c rune) bool { return c == ' ' || c == ':' }) {
			if allocators.MatchString(path.Base(lib)) {
				continue
			}
			u := use{lib: lib, where: byID[p.container], root: h.procRoot(p), who: program(p)}
			if key := fmt.Sprint(p.container, "\x00", lib, "\x00", u.who); !seen[key] {
				seen[key] = true
				uses = append(uses, u)
				if u.where == nil && path.IsAbs(lib) && h.exists(lib) {
					ask = append(ask, realPath(h.Root, lib))
				}
			}
		}
	}
	owners := map[string]string{}
	if db := h.pkgs(); db.Kind() != "" && len(ask) > 0 {
		if owners, err = db.Owners(ctx, ask); err != nil {
			return err
		}
	}
	for _, u := range uses {
		who := u.who
		if u.where != nil {
			who += " in container " + u.where.name
			// What came with the image is how its maker wanted it. What was written since is not.
			if upper := h.upperDir(u.where); upper != "" {
				if _, err := lstat(filepath.Join(upper, u.lib)); gone(err) {
					if _, err := inRoot(u.root, u.lib); err == nil {
						r.note("%s runs with %s, which is part of its image; not reported", who, u.lib)
						continue
					}
				}
			}
		} else if o := owners[realPath(h.Root, u.lib)]; o != "" {
			r.note("%s runs with %s of the package %s; not reported", who, u.lib, o)
			continue
		}
		r.add(sensorevent.StatePreloadEnv, who, u.lib, "%s runs with LD_PRELOAD=%s: the library is in the program and sees and changes everything it does", who, u.lib)
	}
	return nil
}

// realPath follows the links of a path of the host; the path itself when that does not work.
func realPath(root, p string) string {
	full, err := inRoot(root, p)
	if err != nil {
		return path.Clean(p)
	}
	rel, err := filepath.Rel(root+"/", full)
	if err != nil {
		return path.Clean(p)
	}
	return path.Join("/", filepath.ToSlash(rel))
}
