package posture

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// ssh reports that root, or a password, is let in by the SSH server as it is configured: options of its command line, then its files in the order sshd reads them, the
// first value of an option being the one that counts.
//
// sshd lets passwords in when nobody says otherwise. That is how Debian and Ubuntu come and is a note; a file that says yes is somebody's decision and is reported.
func (h *Host) ssh(_ context.Context, r *result) error {
	c, err := h.sshd()
	if err != nil {
		return err
	}
	if c == nil {
		r.note("no SSH server is installed")
		return nil
	}
	c.judge(r)
	return nil
}

// sshd reads the configuration of the SSH server; nil = there is none.
func (h *Host) sshd() (*sshConfig, error) {
	c := &sshConfig{h: h}
	file := "/etc/ssh/sshd_config"
	procs, err := h.procs()
	if err != nil {
		return nil, err
	}
	running := false
	for i := range procs {
		p := &procs[i]
		if p.container != "" || p.comm != "sshd" {
			continue
		}
		// The one that listens, not one of a session. It writes "sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups" over its arguments.
		args := p.args
		if t := p.title(); strings.Contains(t, "[listener]") {
			args = strings.Fields(strings.TrimPrefix(t, "sshd: "))
		} else if !strings.HasPrefix(args[0], "/") {
			continue
		}
		if f := c.arguments(args[1:]); f != "" {
			file = f
		}
		running = true
		break
	}
	if !running && !h.exists("/usr/sbin/sshd") {
		return nil, nil
	}
	if err := c.file(file, nil, 0); err != nil && !(gone(err) && file == "/etc/ssh/sshd_config") {
		return nil, err
	}
	return c, nil
}

type sshLine struct {
	key  string
	args []string
	// match is the Match line the option is under, nil outside of one.
	match *sshMatch
}

type sshMatch struct {
	text     string
	criteria [][2]string
}

type sshConfig struct {
	h     *Host
	lines []sshLine
}

// arguments takes the options of the command line and returns the file it names.
func (c *sshConfig) arguments(args []string) (file string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-o") && !strings.HasPrefix(a, "-f") {
			continue
		}
		v := a[2:]
		if v == "" && i+1 < len(args) {
			i++
			v = args[i]
		}
		if a[1] == 'f' {
			file = v
		} else {
			c.add(v, nil)
		}
	}
	return file
}

func (c *sshConfig) add(l string, m *sshMatch) []string {
	// "Key value", "Key=value", "Key = value"
	i := strings.IndexAny(l, " \t=")
	if i < 0 {
		return nil
	}
	w := words(strings.TrimLeft(strings.TrimSpace(l[i:]), "= \t"))
	if j := slices.IndexFunc(w, func(s string) bool { return strings.HasPrefix(s, "#") }); j >= 0 {
		w = w[:j]
	}
	key := strings.ToLower(l[:i])
	c.lines = append(c.lines, sshLine{key: key, args: w, match: m})
	return w
}

// file reads a configuration file. A Match block ends with the file it is in.
func (c *sshConfig) file(p string, m *sshMatch, depth int) error {
	if depth > 16 {
		return nil
	}
	text, err := c.h.read(p)
	if err != nil {
		return err
	}
	outer := m
	for l := range strings.Lines(text) {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		args := c.add(l, m)
		if len(args) == 0 {
			continue
		}
		switch key := c.lines[len(c.lines)-1].key; key {
		case "match":
			m = parseMatch(args)
			if outer != nil { // included from a block: both have to hold
				m.criteria = append(slices.Clone(outer.criteria), m.criteria...)
				m.text = outer.text + " " + m.text
			}
		case "include":
			for _, pattern := range args {
				if !path.IsAbs(pattern) {
					pattern = path.Join("/etc/ssh", pattern)
				}
				if err := c.include(pattern, m, depth); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *sshConfig) include(pattern string, m *sshMatch, depth int) error {
	// Glob leaves out directories it may not read, and what is in them would be missing here.
	dir := path.Dir(pattern)
	if !strings.ContainsAny(dir, "*?[") {
		if _, err := os.ReadDir(c.h.abs(dir)); err != nil && !gone(err) {
			return err
		}
	}
	found, _ := filepath.Glob(c.h.abs(pattern))
	slices.Sort(found)
	for _, f := range found {
		rel, err := filepath.Rel(c.h.Root+"/", f)
		if err != nil {
			continue
		}
		if err := c.file("/"+rel, m, depth+1); err != nil && !gone(err) {
			return err
		}
	}
	return nil
}

func parseMatch(args []string) *sshMatch {
	m := &sshMatch{text: strings.Join(args, " ")}
	for i := 0; i < len(args); i++ {
		k, v, joined := strings.Cut(args[i], "=")
		k = strings.ToLower(k)
		if k != "all" && !joined && i+1 < len(args) {
			i++
			v = args[i]
		}
		m.criteria = append(m.criteria, [2]string{k, v})
	}
	return m
}

// How certain it is that a block applies.
const (
	never = iota
	sometimes
	always
)

// applies says whether the block applies to a connection of root (or of anybody) from anywhere.
func (m *sshMatch) applies(root bool, groups []string) int {
	out := always
	for _, c := range m.criteria {
		k := sometimes
		switch c[0] {
		case "all":
			k = always
		case "invalid-user":
			k = never
		case "user":
			if root {
				if k = never; matchList(c[1], "root") {
					k = always
				}
			} else if c[1] == "*" {
				k = always
			}
		case "group":
			if root {
				if k = never; slices.ContainsFunc(groups, func(g string) bool { return matchList(c[1], g) }) {
					k = always
				}
			}
		}
		out = min(out, k)
	}
	return out
}

// matchList matches a comma-separated list of patterns, of which one that begins with ! excludes.
func matchList(list, name string) bool {
	yes := false
	for p := range strings.SplitSeq(list, ",") {
		not := strings.HasPrefix(p, "!")
		if matchPattern(strings.TrimPrefix(p, "!"), name) {
			if not {
				return false
			}
			yes = true
		}
	}
	return yes
}

func matchPattern(p, name string) bool {
	re := strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(p))
	ok, err := regexp.MatchString("^(?:"+re+")$", name)
	return err == nil && ok
}

// value is the one sshd uses for root, or for anybody, when nothing is known about the connection: that of the first block that certainly applies, else the first outside
// of all blocks. ok is false when nothing sets it.
func (c *sshConfig) value(root bool, groups []string, keys ...string) (args []string, ok bool) {
	for _, l := range c.lines {
		if l.match != nil && slices.Contains(keys, l.key) && l.match.applies(root, groups) == always {
			return l.args, true
		}
	}
	for _, l := range c.lines {
		if l.match == nil && slices.Contains(keys, l.key) {
			return l.args, true
		}
	}
	return nil, false
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return strings.ToLower(args[0])
}

func (c *sshConfig) judge(r *result) {
	groups := c.h.rootGroups()
	passwords, why := c.passwords(false, groups)
	rootPasswords, _ := c.passwords(true, groups)

	login, _ := c.value(true, groups, "permitrootlogin")
	refused := c.rootRefused(groups)
	with := "with a key only"
	if rootPasswords != "" {
		with = "with a password too"
	}
	if first(login) == "yes" && refused == "" {
		r.add(sensorevent.StateSSHRootLogin, "sshd", "", "PermitRootLogin is yes: root may log in directly, %s", with)
	}
	switch passwords {
	case "yes":
		r.add(sensorevent.StateSSHPassword, "sshd", "", "%s", why)
	case "default":
		r.note("sshd lets passwords in, because nothing turns that off (PasswordAuthentication is not set); this is how the distribution comes and is not reported")
	}

	// What a block opens for some connections.
	for _, l := range c.lines {
		if l.match == nil || first(l.args) != "yes" {
			continue
		}
		object := "Match " + l.match.text
		switch l.key {
		case "permitrootlogin":
			if first(login) != "yes" && refused == "" && l.match.applies(true, groups) == sometimes {
				r.add(sensorevent.StateSSHPartly, object, "root", "PermitRootLogin is yes for connections that match %s", l.match.text)
			}
		case "passwordauthentication":
			if passwords == "" && l.match.applies(false, groups) == sometimes {
				r.add(sensorevent.StateSSHPartly, object, "password", "PasswordAuthentication is yes for connections that match %s", l.match.text)
			}
		}
	}
}

// passwords says whether a password is enough to log in: "yes", "default" when only the built-in default says so, or "".
func (c *sshConfig) passwords(root bool, groups []string) (is, why string) {
	// publickey,password asks for both. Without a list any single method is enough.
	if methods, ok := c.value(root, groups, "authenticationmethods"); ok && first(methods) != "any" {
		if !slices.ContainsFunc(methods, func(list string) bool {
			for m := range strings.SplitSeq(list, ",") {
				if m, _, _ = strings.Cut(m, ":"); m != "password" && m != "keyboard-interactive" {
					return false
				}
			}
			return true
		}) {
			return "", ""
		}
	}
	v, set := c.value(root, groups, "passwordauthentication")
	if first(v) == "yes" {
		return "yes", "PasswordAuthentication is yes"
	}
	if !set {
		return "default", ""
	}
	// Passwords are off, and PAM may still ask for one through the other door.
	kbd, kbdSet := c.value(root, groups, "kbdinteractiveauthentication", "challengeresponseauthentication")
	pam, _ := c.value(root, groups, "usepam")
	if (!kbdSet || first(kbd) == "yes") && first(pam) == "yes" && c.h.pamAsksPassword() {
		return "yes", "PasswordAuthentication is no, but KbdInteractiveAuthentication is not, and PAM asks for the same password there"
	}
	return "", ""
}

var pamPassword = regexp.MustCompile(`(?m)^\s*(?:@include\s+common-auth|-?auth\s+(?:substack|include|required|requisite|sufficient|\[[^\]]*\])\s+(?:password-auth|system-auth|common-auth|pam_unix\.so))\b`)

func (h *Host) pamAsksPassword() bool {
	s, err := h.read("/etc/pam.d/sshd")
	return err == nil && pamPassword.MatchString(s)
}

// rootRefused says what keeps root out whatever PermitRootLogin is.
func (c *sshConfig) rootRefused(groups []string) string {
	names := func(key string) (out []string) {
		for _, l := range c.lines {
			if l.key == key && l.match == nil {
				out = append(out, l.args...)
			}
		}
		return out
	}
	user := func(p string) bool { p, _, _ = strings.Cut(p, "@"); return matchPattern(p, "root") }
	group := func(p string) bool {
		return slices.ContainsFunc(groups, func(g string) bool { return matchPattern(p, g) })
	}
	// "root@192.0.2.1" denies root from one address only.
	if slices.ContainsFunc(names("denyusers"), func(p string) bool { return !strings.Contains(p, "@") && user(p) }) {
		return "DenyUsers"
	}
	if l := names("allowusers"); len(l) > 0 && !slices.ContainsFunc(l, user) {
		return "AllowUsers"
	}
	if slices.ContainsFunc(names("denygroups"), group) {
		return "DenyGroups"
	}
	if l := names("allowgroups"); len(l) > 0 && !slices.ContainsFunc(l, group) {
		return "AllowGroups"
	}
	return ""
}

func (h *Host) rootGroups() []string {
	out := []string{"root"}
	s, _ := h.read("/etc/group")
	for l := range strings.Lines(s) {
		if f := strings.Split(strings.TrimSpace(l), ":"); len(f) == 4 && slices.Contains(strings.Split(f[3], ","), "root") {
			out = append(out, f[0])
		}
	}
	return out
}
