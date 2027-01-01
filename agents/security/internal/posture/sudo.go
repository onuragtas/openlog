package posture

import (
	"context"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// sudo reports who becomes root without a password: a rule NOPASSWD: ALL, or Defaults that ask nobody for one. Rules for single commands are left alone, because whether
// one of them leads to a shell depends on the command.
func (h *Host) sudo(_ context.Context, r *result) error {
	s := &sudoers{h: h, aliases: map[string][]string{}, seen: map[string]bool{}}
	err := s.file("/etc/sudoers", 0)
	if gone(err) {
		r.note("sudo is not installed")
		return nil
	}
	if err != nil {
		return err
	}
	for _, p := range s.specs { // after everything was read: an alias may be defined below its use
		s.spec(p.line, p.file, p.platform)
	}
	for _, u := range s.rules {
		for _, who := range s.expand(u.users, 0) {
			if who == "root" || who == "#0" || strings.HasPrefix(who, "!") {
				continue
			}
			if u.platform {
				r.note("%s becomes root without a password, as images of cloud providers are made (%s); not reported", who, u.file)
				continue
			}
			name := who
			switch {
			case who == "ALL":
				name = "everybody"
			case strings.HasPrefix(who, "%"):
				name = "group " + strings.TrimLeft(who, "%:")
			}
			r.add(sensorevent.StateSudoNoPassword, name, "", "%s: %s may run every command as root without a password (%s)", u.file, name, u.why)
		}
	}
	return nil
}

type sudoers struct {
	h       *Host
	specs   []sudoSpec
	rules   []sudoRule
	aliases map[string][]string
	seen    map[string]bool
}

type sudoSpec struct {
	line, file string
	platform   bool
}

type sudoRule struct {
	file, why string
	users     []string
	// platform: cloud-init or a provider's agent wrote it for the account the image comes with, whose password is locked.
	platform bool
}

var (
	sudoTag     = regexp.MustCompile(`\b(NOPASSWD|PASSWD|NOEXEC|EXEC|SETENV|NOSETENV|LOG_INPUT|NOLOG_INPUT|LOG_OUTPUT|NOLOG_OUTPUT|MAIL|NOMAIL|FOLLOW|NOFOLLOW|INTERCEPT|NOINTERCEPT)\s*:\s*`)
	sudoBlanks  = regexp.MustCompile(`\s*,\s*`)
	sudoOption  = regexp.MustCompile(`^(?:ROLE|TYPE|CWD|CHROOT|TIMEOUT|NOTBEFORE|NOTAFTER|APPARMOR_PROFILE|PRIVS|LIMITPRIVS)=\S+\s*`)
	sudoDefault = regexp.MustCompile(`^Defaults(?::(\S+))?\s+(.*)$`)
	noAuth      = regexp.MustCompile(`(?:^|,)\s*!\s*authenticate\b`)
)

func (s *sudoers) file(p string, depth int) error {
	if depth > 20 || s.seen[p] {
		return nil
	}
	s.seen[p] = true
	text, err := s.h.read(p)
	if err != nil {
		return err
	}
	platform := path.Base(p) == "90-cloud-init-users" && strings.Contains(text, "Created by cloud-init") || path.Base(p) == "google_sudoers"
	text = strings.ReplaceAll(text, "\\\n", " ")
	for l := range strings.Lines(text) {
		l = strings.TrimSpace(l)
		if f := strings.Fields(l); len(f) >= 2 && slices.Contains([]string{"@include", "#include", "@includedir", "#includedir"}, f[0]) {
			if err := s.include(path.Join("/", orRelative(f[1], path.Dir(p))), strings.HasSuffix(f[0], "dir"), depth); err != nil {
				return err
			}
			continue
		}
		if l = uncomment(l); l == "" {
			continue
		}
		s.line(l, p, platform)
	}
	return nil
}

func orRelative(p, dir string) string {
	if p = strings.Trim(p, `"`); path.IsAbs(p) {
		return p
	}
	return path.Join(dir, p)
}

func (s *sudoers) include(p string, dir bool, depth int) error {
	if strings.Contains(p, "%") {
		return nil // depends on the host's name
	}
	if !dir {
		if err := s.file(p, depth+1); !gone(err) {
			return err
		}
		return nil
	}
	full, err := inRoot(s.h.Root, p)
	if err != nil {
		if gone(err) {
			return nil
		}
		return err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return err
	}
	for _, e := range entries {
		// sudo itself skips these.
		if strings.Contains(e.Name(), ".") || strings.HasSuffix(e.Name(), "~") || e.IsDir() {
			continue
		}
		if err := s.file(path.Join(p, e.Name()), depth+1); err != nil && !gone(err) {
			return err
		}
	}
	return nil
}

// uncomment removes a comment. "#1000" is a user id.
func uncomment(l string) string {
	for i := 0; i < len(l); i++ {
		if l[i] == '#' && (i == 0 || l[i-1] != '\\') && (i+1 >= len(l) || l[i+1] < '0' || l[i+1] > '9') {
			return strings.TrimSpace(l[:i])
		}
	}
	return l
}

func (s *sudoers) line(l, file string, platform bool) {
	for _, kind := range []string{"User_Alias", "Cmnd_Alias", "Cmd_Alias", "Runas_Alias", "Host_Alias"} {
		if rest, ok := strings.CutPrefix(l, kind); ok && rest != "" && (rest[0] == ' ' || rest[0] == '\t') {
			for def := range strings.SplitSeq(rest, " : ") {
				if name, list, ok := strings.Cut(def, "="); ok {
					s.aliases[strings.TrimSpace(name)] = commas(list)
				}
			}
			return
		}
	}
	if m := sudoDefault.FindStringSubmatch(l); m != nil {
		if noAuth.MatchString(m[2]) {
			users := []string{"ALL"}
			if m[1] != "" {
				users = commas(m[1])
			}
			s.rules = append(s.rules, sudoRule{file: file, why: "Defaults !authenticate", users: users, platform: platform})
		}
		return
	}
	if strings.HasPrefix(l, "Defaults") {
		return // for a host, a command or a target user
	}
	s.specs = append(s.specs, sudoSpec{l, file, platform})
}

// spec reads "users hosts = (target) tags: commands".
func (s *sudoers) spec(l, file string, platform bool) {
	who, rest, ok := strings.Cut(l, "=")
	if !ok {
		return
	}
	f := strings.Fields(sudoBlanks.ReplaceAllString(strings.TrimSpace(who), ","))
	if len(f) < 2 {
		return
	}
	users := commas(strings.Join(f[:len(f)-1], " ")) // the name of a group may hold blanks
	rest = sudoTag.ReplaceAllString(rest, "$1:")
	for i, spec := range strings.Split(rest, " : ") {
		if i > 0 { // "HOST = commands" once more
			if _, spec, ok = strings.Cut(spec, "="); !ok {
				continue
			}
		}
		if s.everything(spec) {
			s.rules = append(s.rules, sudoRule{file: file, why: "NOPASSWD for ALL", users: users, platform: platform})
			return
		}
	}
}

// everything reports whether the commands hold ALL, as root and without a password. Tags and the target user apply to the commands after them too.
func (s *sudoers) everything(spec string) bool {
	free, root := false, true
	for _, c := range splitOutside(spec) {
		c = strings.TrimSpace(c)
		if strings.HasPrefix(c, "(") {
			i := strings.IndexByte(c, ')')
			if i < 0 {
				return false
			}
			as, _, _ := strings.Cut(c[1:i], ":")
			list := s.expand(commas(as), 0)
			root = strings.TrimSpace(as) != "" && (slices.Contains(list, "ALL") || slices.Contains(list, "root") || slices.Contains(list, "#0"))
			c = strings.TrimSpace(c[i+1:])
		}
		for {
			if m := sudoOption.FindString(c); m != "" {
				c = c[len(m):]
				continue
			}
			tag, rest, ok := strings.Cut(c, ":")
			if !ok || !sudoTag.MatchString(tag+":") || strings.ContainsAny(tag, " /") {
				break
			}
			switch tag {
			case "NOPASSWD":
				free = true
			case "PASSWD":
				free = false
			}
			c = strings.TrimSpace(rest)
		}
		if free && root && slices.Contains(s.expand([]string{c}, 0), "ALL") {
			return true
		}
	}
	return false
}

func splitOutside(s string) []string {
	var out []string
	depth, from := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out, from = append(out, s[from:i]), i+1
			}
		}
	}
	return append(out, s[min(from, len(s)):])
}

func commas(s string) []string {
	var out []string
	for w := range strings.SplitSeq(s, ",") {
		if w = strings.Trim(strings.TrimSpace(w), `"`); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// expand replaces aliases by what they stand for.
func (s *sudoers) expand(names []string, depth int) []string {
	var out []string
	for _, n := range names {
		if l, ok := s.aliases[n]; ok && depth < 5 {
			out = append(out, s.expand(l, depth+1)...)
		} else {
			out = append(out, n)
		}
	}
	return out
}
