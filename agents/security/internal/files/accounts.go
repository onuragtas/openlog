package files

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// accounts reads who exists on the host. /etc/passwd and /etc/group are open to everybody and are read. /etc/shadow and /etc/gshadow hold the hashes of passwords and are
// not: what is reported is that they were written, by the times and the number of their inode.
func (r *reader) accounts() {
	for _, p := range []string{"/etc/passwd", "/etc/group"} {
		before := len(r.files)
		r.read(p, false, 0)
		if len(r.files) == before {
			continue
		}
		f := &r.files[len(r.files)-1]
		if p == "/etc/passwd" {
			f.Accounts = r.c.accounts()
		} else {
			f.Groups = r.c.groups()
		}
	}
	for _, p := range []string{"/etc/shadow", "/etc/gshadow"} {
		if fi, ok := r.c.Unread(p); ok {
			if f, ok := describe(p, fi, r.names); ok {
				f.Size, f.Stamp = 0, stampOf(fi)
				r.files = append(r.files, f)
			}
		}
	}
}

// Unread looks at what a file is, without opening it. The service's own sandbox puts something else over /etc/shadow, so it is looked at the way process 1 sees it.
func (c *Collector) Unread(p string) (fs.FileInfo, bool) {
	if fi, err := os.Lstat(c.abs(path.Join("/proc/1/root", p))); err == nil {
		return fi, true
	}
	fi, err := os.Lstat(c.abs(p))
	if err != nil || fi.Mode().Perm() == 0 && fi.Size() == 0 { // the sandbox
		return nil, false
	}
	return fi, true
}

func stampOf(fi fs.FileInfo) string {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d/%d/%d", st.Ino, fi.ModTime().UnixNano(), changeTime(st).UnixNano())
}

var noLogin = []string{"nologin", "false", "sync", "shutdown", "halt", "git-shell", "rssh", "true"}

func (c *Collector) accounts() []sensorevent.Account {
	var out []sensorevent.Account
	lines(c.abs("/etc/passwd"), func(f []string) {
		if len(f) < 7 || f[0] == "" || strings.HasPrefix(f[0], "#") || len(out) >= sensorevent.MaxAccounts {
			return
		}
		uid, err := strconv.ParseUint(f[2], 10, 32)
		if err != nil {
			return
		}
		// An empty shell is /bin/sh.
		out = append(out, sensorevent.Account{Name: f[0], UID: uint32(uid), Login: !slices.Contains(noLogin, path.Base(f[6])), NoPassword: f[1] == ""})
	})
	return out
}

// Accounts returns the accounts of /etc/passwd.
func (c *Collector) Accounts() []sensorevent.Account { return c.accounts() }

func (c *Collector) groups() []sensorevent.Group {
	main := map[string][]string{}
	lines(c.abs("/etc/passwd"), func(f []string) {
		if len(f) >= 7 {
			main[f[3]] = append(main[f[3]], f[0])
		}
	})
	var out []sensorevent.Group
	lines(c.abs("/etc/group"), func(f []string) {
		if len(f) < 4 || !slices.Contains(sensorevent.PrivilegedGroups, f[0]) {
			return
		}
		g := sensorevent.Group{Name: f[0], Members: slices.Clone(main[f[2]])}
		for m := range strings.SplitSeq(f[3], ",") {
			if m = strings.TrimSpace(m); m != "" {
				g.Members = append(g.Members, m)
			}
		}
		slices.Sort(g.Members)
		g.Members = slices.Compact(g.Members)
		if len(g.Members) > sensorevent.MaxAccounts {
			g.Members = g.Members[:sensorevent.MaxAccounts]
		}
		out = append(out, g)
	})
	return out
}

// Inode is the number of a file.
func Inode(fi fs.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return st.Ino
	}
	return 0
}

// Changed is when the inode of a file changed last, which no program can set.
func Changed(fi fs.FileInfo) time.Time {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return changeTime(st)
	}
	return time.Time{}
}
