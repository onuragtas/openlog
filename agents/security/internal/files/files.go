// Package files reads the files that decide who can get into a host and what it runs, and reports what they are, never what is in them
// (docs/contracts/security-sensor.md §4).
//
// Every pass reads everything again. Time stamps and change notifications can be forged or missed; a hash of what is there cannot.
package files

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	maxHashed  = 256 << 20 // a larger file is reported by its size
	maxDepth   = 6
	maxKeyFile = 4 << 20
)

// source is a place where files of a category are.
type source struct {
	path string
	// deep walks subdirectories too.
	deep bool
}

// sources lists what each category reads. Home directories and setuid programs are added by the code.
//
// /run/systemd/system is left out: it is written anew at every boot, and nothing in it survives one.
var sources = map[string][]source{
	sensorevent.CategorySSHD: {{"/etc/ssh/sshd_config", false}, {"/etc/ssh/sshd_config.d", true}, {"/etc/ssh/sshrc", false}},
	sensorevent.CategoryPAM: {{"/etc/pam.conf", false}, {"/etc/pam.d", true}, {"/usr/lib/security", false}, {"/usr/lib64/security", false},
		{"/usr/lib/x86_64-linux-gnu/security", false}, {"/usr/lib/aarch64-linux-gnu/security", false}, {"/lib/x86_64-linux-gnu/security", false},
		{"/lib/aarch64-linux-gnu/security", false}},
	sensorevent.CategorySudoers: {{"/etc/sudoers", false}, {"/etc/sudoers.d", true}, {"/etc/sudo.conf", false}, {"/etc/doas.conf", false}},
	sensorevent.CategoryCron: {{"/etc/crontab", false}, {"/etc/anacrontab", false}, {"/etc/cron.d", true}, {"/etc/cron.hourly", true}, {"/etc/cron.daily", true},
		{"/etc/cron.weekly", true}, {"/etc/cron.monthly", true}, {"/var/spool/cron", true}},
	sensorevent.CategorySystemd: {{"/etc/systemd/system", true}, {"/etc/systemd/user", true}, {"/usr/lib/systemd/system", true}, {"/lib/systemd/system", true},
		{"/usr/local/lib/systemd/system", true}, {"/etc/systemd/system-generators", true}, {"/usr/lib/systemd/system-generators", true},
		{"/usr/local/lib/systemd/system-generators", true}},
	sensorevent.CategoryPreload: {{"/etc/ld.so.preload", false}, {"/etc/ld.so.conf", false}, {"/etc/ld.so.conf.d", true}},
	// What a shell runs for everybody who logs in, and what the boot and the greeting run as root. Of the files in home directories only root's: people change theirs.
	sensorevent.CategoryProfile: {{"/etc/profile", false}, {"/etc/profile.d", true}, {"/etc/bash.bashrc", false}, {"/etc/bashrc", false}, {"/etc/bash.bash_logout", false},
		{"/etc/zsh", true}, {"/etc/zshenv", false}, {"/etc/zshrc", false}, {"/etc/csh.cshrc", false}, {"/etc/csh.login", false}, {"/etc/environment", false}, {"/etc/rc.local", false},
		{"/etc/rc.d/rc.local", false}, {"/etc/init.d", true}, {"/etc/update-motd.d", true}, {"/root/.bashrc", false}, {"/root/.bash_profile", false}, {"/root/.bash_login", false},
		{"/root/.profile", false}, {"/root/.bash_logout", false}, {"/root/.zshrc", false}, {"/root/.zshenv", false}},
}

// Collector reads the files below Root.
type Collector struct {
	// Root is "" on a host; tests use a directory.
	Root string
	// Watched are the files and directories of CategoryWatched.
	Watched []string
	// Packages says which programs belong to one (programs.go); nil = nobody does.
	Packages Ownership
	// Room waits until hashing large files fits into the budget of the sensor; nil = it always does.
	Room func(ctx context.Context)
	// suid remembers what the walk found (suid.go).
	suid     suidState
	programs programState
	hashes   map[string]hashedFile
}

func (c *Collector) abs(p string) string { return filepath.Join(c.Root+"/", p) }

// Result is what one category looks like now.
type Result struct {
	Files []sensorevent.File
	// Skip: this is not the time to look, or there is nothing to look at on this host. Nothing is then known.
	Skip bool
	// Err says what could not be read. Files is then not everything, and a missing file is not known to be gone.
	Err error
}

// Collect reads one category.
func (c *Collector) Collect(ctx context.Context, category string) Result {
	n := c.names()
	if category == sensorevent.CategorySUID {
		return c.collectSUID(ctx, n)
	}
	if category == sensorevent.CategoryPrograms {
		return c.collectPrograms(ctx, n)
	}
	if category == sensorevent.CategoryWatched && len(c.Watched) == 0 {
		return Result{Skip: true}
	}
	r := &reader{c: c, category: category, names: n, seen: map[string]bool{}}
	if category == sensorevent.CategoryAuthorizedKeys {
		r.authorizedKeys()
	} else if category == sensorevent.CategoryAccounts {
		r.accounts()
	} else if category == sensorevent.CategoryWatched {
		r.ctx = ctx
		for _, p := range c.Watched {
			r.read(p, true, 0)
		}
		c.forget()
	} else {
		for _, s := range sources[category] {
			r.read(s.path, s.deep, 0)
		}
		if category == sensorevent.CategorySystemd {
			for _, h := range n.homes {
				r.read(path.Join(h.dir, ".config/systemd/user"), true, 0)
			}
		}
	}
	return r.result()
}

type reader struct {
	c        *Collector
	category string
	names    *names
	seen     map[string]bool // real paths, because /lib may be a link to /usr/lib
	files    []sensorevent.File
	errs     []error
	over     bool
	// ctx is set when files may be large: they are then hashed at a slow pace, and again only when they changed.
	ctx context.Context
}

func (r *reader) fail(err error) {
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) && len(r.errs) < 5 {
		r.errs = append(r.errs, err)
	}
}

func (r *reader) result() Result {
	slices.SortFunc(r.files, func(a, b sensorevent.File) int { return strings.Compare(a.Path, b.Path) })
	if r.over {
		r.errs = append(r.errs, fmt.Errorf("more than %d files; the rest is not watched", sensorevent.MaxFiles))
	}
	return Result{Files: r.files, Err: errors.Join(r.errs...)}
}

// read adds a file, or the files of a directory. A directory given by name may be a link (/lib); one met inside another is not followed.
func (r *reader) read(p string, deep bool, depth int) {
	full := r.c.abs(p)
	fi, err := os.Lstat(full)
	if err != nil {
		r.fail(err)
		return
	}
	dir := fi.IsDir()
	if !dir && depth == 0 && fi.Mode()&fs.ModeSymlink != 0 {
		if st, err := os.Stat(full); err == nil && st.IsDir() {
			dir = true
		}
	}
	if !dir {
		r.add(p, fi)
		return
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		r.fail(err)
		return
	}
	if r.seen[real] {
		return
	}
	r.seen[real] = true
	if depth == 0 { // one name for one file, whichever link led to it
		if rel, err := filepath.Rel(r.c.Root+"/", real); err == nil && !strings.HasPrefix(rel, "..") {
			p = "/" + rel
		}
	}
	entries, err := os.ReadDir(real)
	r.fail(err)
	for _, e := range entries {
		if !e.IsDir() || deep && depth < maxDepth {
			r.read(path.Join(p, e.Name()), deep, depth+1)
		}
	}
}

var unpacking = regexp.MustCompile(`\.dpkg-(new|tmp)$|;[0-9a-f]{8}$`)

// Unpacking reports whether a name is one dpkg or rpm gives a file before it is moved to its place. dpkg leaves configuration files under it between its two steps, when
// it is not running. Nothing that reads the watched directories takes files of that name. A setuid program of that name can be run, and is reported like any other.
func Unpacking(p string) bool { return unpacking.MatchString(p) }

// notJobs are files at(1) keeps for itself next to its jobs.
var notJobs = []string{"/var/spool/cron/atjobs/.SEQ", "/var/spool/cron/atjobs/.lockfile"}

func (r *reader) add(p string, fi fs.FileInfo) {
	if Unpacking(p) || slices.Contains(notJobs, p) || strings.HasPrefix(p, "/var/spool/cron/atspool/") {
		return
	}
	if len(p) > sensorevent.MaxPath || strings.ContainsRune(p, 0) {
		return
	}
	if len(r.files) >= sensorevent.MaxFiles {
		r.over = true
		return
	}
	f, ok := describe(p, fi, r.names)
	if !ok {
		return
	}
	full := r.c.abs(p)
	hashFile := hashFile
	if r.ctx != nil {
		hashFile = func(string) (string, error) { return r.c.hashOnce(r.ctx, p) }
	}
	var err error
	if f.Type == "symlink" {
		f.Target, _ = os.Readlink(full)
		// A unit that is switched on is a link to one that is watched itself. Elsewhere what is behind the link is what counts.
		if r.category != sensorevent.CategorySystemd {
			if f.SHA256, err = hashFile(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
				r.fail(err)
			}
		}
	} else if f.SHA256, err = hashFile(full); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return // gone since the directory was read
		}
		r.fail(err)
	}
	r.files = append(r.files, f)
}

// describe turns a directory entry into a File without its hash. ok is false for what is neither a file nor a link.
func describe(p string, fi fs.FileInfo, n *names) (sensorevent.File, bool) {
	f := sensorevent.File{Path: p, Type: "file"}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		f.Type = "symlink"
	case !fi.Mode().IsRegular():
		return f, false
	default:
		f.Size = fi.Size()
	}
	f.Mode = octal(fi.Mode())
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		f.UID, f.GID = st.Uid, st.Gid
		f.Owner, f.Group = n.users[st.Uid], n.groups[st.Gid]
	}
	return f, true
}

func octal(m fs.FileMode) string {
	v := uint32(m.Perm())
	if m&fs.ModeSetuid != 0 {
		v |= 0o4000
	}
	if m&fs.ModeSetgid != 0 {
		v |= 0o2000
	}
	if m&fs.ModeSticky != 0 {
		v |= 0o1000
	}
	return strconv.FormatUint(uint64(v), 8)
}

// openRegular opens a file without ever waiting for it: a FIFO put in its place must not stop the sensor.
func openRegular(full string) (*os.File, fs.FileInfo, error) {
	f, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = fmt.Errorf("%s: %w", full, errNotRegular)
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, fi, nil
}

var errNotRegular = errors.New("not a regular file")

func hashFile(full string) (string, error) {
	f, fi, err := openRegular(full)
	if errors.Is(err, errNotRegular) { // a link to /dev/null, which is how a service is masked
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	if fi.Size() > maxHashed {
		return fmt.Sprintf("size:%d", fi.Size()), nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxHashed)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ---- users ----

type home struct{ user, dir string }

type names struct {
	users, groups map[uint32]string
	homes         []home
}

// names reads /etc/passwd and /etc/group. Users of a directory service are not in it; the directories below /home are added for them.
func (c *Collector) names() *names {
	n := &names{users: map[uint32]string{}, groups: map[uint32]string{}}
	seen := map[string]bool{}
	add := func(user, dir string) {
		if dir = path.Clean("/" + dir); dir != "/" && !seen[dir] && !strings.HasPrefix(dir, "/proc") && !strings.HasPrefix(dir, "/dev") {
			seen[dir] = true
			n.homes = append(n.homes, home{user, dir})
		}
	}
	lines(c.abs("/etc/passwd"), func(f []string) {
		if len(f) < 6 {
			return
		}
		if id, err := strconv.ParseUint(f[2], 10, 32); err == nil {
			if _, dup := n.users[uint32(id)]; !dup {
				n.users[uint32(id)] = f[0]
			}
		}
		add(f[0], f[5])
	})
	lines(c.abs("/etc/group"), func(f []string) {
		if len(f) >= 3 {
			if id, err := strconv.ParseUint(f[2], 10, 32); err == nil {
				n.groups[uint32(id)] = f[0]
			}
		}
	})
	if entries, err := os.ReadDir(c.abs("/home")); err == nil {
		for _, e := range entries {
			add(e.Name(), path.Join("/home", e.Name()))
		}
	}
	return n
}

func lines(file string, fn func(fields []string)) {
	b, err := os.ReadFile(file)
	if err != nil {
		return
	}
	for l := range strings.Lines(string(b)) {
		fn(strings.Split(strings.TrimSpace(l), ":"))
	}
}

// Users maps user ids to names.
func (c *Collector) Users() map[uint32]string { return c.names().users }

// ---- authorized_keys ----

func (r *reader) authorizedKeys() {
	patterns := r.keyFilePatterns()
	for _, h := range r.names.homes {
		for _, p := range patterns {
			p = strings.NewReplacer("%%", "%", "%h", h.dir, "%u", h.user).Replace(p)
			if !path.IsAbs(p) {
				p = path.Join(h.dir, p)
			}
			p = path.Clean(p)
			if r.seen[p] {
				continue
			}
			r.seen[p] = true
			fi, err := os.Lstat(r.c.abs(p))
			if err != nil {
				r.fail(err)
				continue
			}
			before := len(r.files)
			r.add(p, fi)
			if len(r.files) == before {
				continue
			}
			f := &r.files[len(r.files)-1]
			f.User = h.user
			if f.Keys, err = readKeys(r.c.abs(p)); err != nil {
				r.fail(err)
			}
		}
	}
}

// keyFilePatterns are the files sshd reads keys from: its defaults and whatever AuthorizedKeysFile names, in any Match block.
func (r *reader) keyFilePatterns() []string {
	out := []string{".ssh/authorized_keys", ".ssh/authorized_keys2"}
	configs := []string{"/etc/ssh/sshd_config"}
	if entries, err := os.ReadDir(r.c.abs("/etc/ssh/sshd_config.d")); err == nil {
		for _, e := range entries {
			configs = append(configs, path.Join("/etc/ssh/sshd_config.d", e.Name()))
		}
	}
	for _, c := range configs {
		f, _, err := openRegular(r.c.abs(c))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(io.LimitReader(f, 1<<20))
		for sc.Scan() {
			w := strings.Fields(strings.Replace(sc.Text(), "=", " ", 1))
			if len(w) < 2 || !strings.EqualFold(w[0], "AuthorizedKeysFile") {
				continue
			}
			for _, p := range w[1:] {
				if p = strings.Trim(p, `"`); p != "none" && !slices.Contains(out, p) && len(out) < 20 {
					out = append(out, p)
				}
			}
		}
		f.Close()
	}
	return out
}

func readKeys(full string) ([]sensorevent.AuthorizedKey, error) {
	f, _, err := openRegular(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotRegular) {
			err = nil
		}
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxKeyFile))
	if err != nil {
		return nil, err
	}
	var out []sensorevent.AuthorizedKey
	for l := range bytes.Lines(b) {
		if k, ok := parseKey(string(bytes.TrimSpace(l))); ok && len(out) < sensorevent.MaxKeys {
			out = append(out, k)
		}
	}
	return out, nil
}

// parseKey reads "[options] type base64 [comment]". The comment is often a person's name or address and is not sent.
func parseKey(line string) (sensorevent.AuthorizedKey, bool) {
	var k sensorevent.AuthorizedKey
	if line == "" || line[0] == '#' {
		return k, false
	}
	words := splitQuoted(line)
	for i := 0; i+1 < len(words) && i < 2; i++ {
		blob, err := base64.StdEncoding.DecodeString(words[i+1])
		// The blob starts with its own type, which is how a key is told from an option.
		if err != nil || len(blob) < 4 || !bytes.HasPrefix(blob[4:], []byte(words[i])) {
			continue
		}
		sum := sha256.Sum256(blob)
		k.Fingerprint, k.Type = "SHA256:"+base64.RawStdEncoding.EncodeToString(sum[:]), words[i]
		if i == 1 {
			k.Options = mask.Truncate(mask.Text(words[0]), 300)
		}
		return k, true
	}
	return k, false
}

// splitQuoted splits at blanks outside double quotes.
func splitQuoted(s string) []string {
	var (
		out    []string
		cur    strings.Builder
		quoted bool
	)
	for i := 0; i < len(s); i++ {
		switch ch := s[i]; {
		case ch == '\\' && quoted && i+1 < len(s):
			cur.WriteByte(ch)
			i++
			cur.WriteByte(s[i])
		case ch == '"':
			quoted = !quoted
			cur.WriteByte(ch)
		case (ch == ' ' || ch == '\t') && !quoted:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(ch)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// WatchDirs are the directories a change notification is useful for.
func (c *Collector) WatchDirs() []string {
	var out []string
	add := func(p string) {
		if fi, err := os.Stat(c.abs(p)); err == nil && fi.IsDir() && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	var walk func(p string, depth int)
	walk = func(p string, depth int) {
		add(p)
		entries, err := os.ReadDir(c.abs(p))
		if err != nil || depth >= maxDepth || len(out) > 2000 {
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				walk(path.Join(p, e.Name()), depth+1)
			}
		}
	}
	for _, category := range sensorevent.Categories {
		for _, s := range sources[category] {
			if s.deep {
				walk(s.path, 0)
			} else {
				add(path.Dir(s.path))
			}
		}
	}
	for _, p := range c.Watched {
		if fi, err := os.Stat(c.abs(p)); err == nil && fi.IsDir() {
			walk(p, 0)
		} else {
			add(path.Dir(p))
		}
	}
	for _, h := range c.names().homes {
		add(path.Join(h.dir, ".ssh"))
	}
	return out
}
