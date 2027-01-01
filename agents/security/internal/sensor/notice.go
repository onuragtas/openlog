package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/evidence"
	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/agents/security/internal/kernel"
	"github.com/onuragtas/openlog/agents/security/internal/posture"
	"github.com/onuragtas/openlog/agents/security/internal/queue"
	"github.com/onuragtas/openlog/agents/security/internal/send"
	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// notice reports something that happened and that only the host could judge.
func (s *Sensor) notice(n sensorevent.Notice) {
	n.Detail = mask.Truncate(n.Detail, 1000)
	s.log.Warn("noticed", "state", n.State, "object", n.Object, "reason", n.Reason)
	s.enqueue([]send.Event{{Kind: sensorevent.KindNotice, At: time.Now(), Body: n}}, queue.PriorityFiles)
}

// ---- who changed the accounts ----

// accountTools are the programs that are meant to change /etc/passwd and its companions.
var accountTools = []string{"useradd", "usermod", "userdel", "groupadd", "groupmod", "groupdel", "groupmems", "gpasswd", "passwd", "chpasswd", "chgpasswd", "chage", "chfn", "chsh",
	"adduser", "deluser", "addgroup", "delgroup", "newusers", "vipw", "vigr", "pwck", "grpck", "pwconv", "pwunconv", "grpconv", "grpunconv", "systemd-sysusers", "systemd-sysuser",
	"update-passwd", "unix_update", "luseradd", "lusermod", "luserdel", "lgroupadd", "lgroupmod", "lgroupdel", "lpasswd", "lchage", "sss_useradd", "sss_usermod"}

const (
	// A tool is taken for the reason of a change for this long after it was started; an editor for longer, because somebody sits in front of it.
	toolWindow   = 10 * time.Minute
	editorWindow = 2 * time.Hour
)

// accountWriter remembers when the tools ran. Call its methods with Sensor.mu held.
type accountWriter struct {
	ran map[string]time.Time
	// since is when the kernel began to tell about every program; zero = it does not.
	since time.Time
}

func (w *accountWriter) started(p *sensorevent.Process, now time.Time) {
	name := path.Base(p.Program)
	if p.Container || !slices.Contains(accountTools, name) {
		return
	}
	if w.ran == nil {
		w.ran = map[string]time.Time{}
	}
	w.ran[name] = now
}

// by names the tool that explains a change found now, when the files were looked at before at last. "" = not known.
func (w *accountWriter) by(now, last time.Time, running func() string) string {
	found, at := "", time.Time{}
	for name, t := range w.ran {
		window := toolWindow
		if name == "vipw" || name == "vigr" {
			window = editorWindow
		}
		if now.Sub(t) <= window && t.After(at) {
			found, at = name, t
		}
	}
	if found != "" {
		return found
	}
	if name := running(); name != "" {
		return name
	}
	if w.since.IsZero() || last.IsZero() || w.since.After(last) {
		return ""
	}
	return sensorevent.WriterNone
}

func runningTool() string {
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		if e.Name()[0] < '0' || e.Name()[0] > '9' {
			continue
		}
		if b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm")); err == nil {
			if name := strings.TrimSpace(string(b)); slices.Contains(accountTools, name) {
				return name
			}
		}
	}
	return ""
}

// ---- guarded files ----

// guardEvery is how often the files are looked up again: one that is replaced is another file, and is not watched until then.
const guardEvery = 5 * time.Second

// guardedFile is a file only some programs may open.
type guardedFile struct {
	path     string
	programs []string
	ino      uint64
	devs     []uint64
}

func (g *guardedFile) allows(program string) bool {
	return slices.ContainsFunc(g.programs, func(p string) bool { return p == program || p == path.Base(program) })
}

var jenkinsFiles = []string{"secrets/master.key", "secrets/hudson.util.Secret", "credentials.xml"}

// guardedFiles finds the files the configuration names. Those of Jenkins are looked for where its packages, its image and its volumes have them.
func (s *Sensor) guardedFiles() []guardedFile {
	var out []guardedFile
	add := func(p string, programs []string) {
		if !slices.ContainsFunc(out, func(g guardedFile) bool { return g.path == p }) {
			out = append(out, guardedFile{path: p, programs: programs})
		}
	}
	for _, g := range s.cfg.Guarded {
		if g.Preset == "" {
			add(g.Path, g.Programs)
			continue
		}
		dirs := []string{g.Path}
		if g.Path == "" {
			dirs = append([]string{"/var/lib/jenkins", "/var/jenkins_home", "/root/.jenkins", "/home/jenkins/.jenkins"}, (&posture.Host{}).MountSources("/var/jenkins_home")...)
		}
		for _, d := range dirs {
			if g.Path != "" || exists(filepath.Join(d, jenkinsFiles[0])) {
				for _, f := range jenkinsFiles {
					add(filepath.Join(d, f), g.Programs)
				}
			}
		}
	}
	return out
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// guard keeps the kernel's list of the files. Only the goroutine that reads the kernel's events uses it.
type guard struct {
	files         []guardedFile
	found, looked time.Time
	told          map[string]time.Time
	failed        string
}

func (s *Sensor) refreshGuard(src *kernel.Source, now time.Time) {
	g := &s.guard
	if len(s.cfg.Guarded) == 0 || now.Sub(g.looked) < guardEvery {
		return
	}
	g.looked = now
	if now.Sub(g.found) >= time.Minute { // containers come and go
		g.found, g.files = now, s.guardedFiles()
	}
	inodes := map[uint64]bool{}
	for i := range g.files {
		f := &g.files[i]
		if f.ino, f.devs = identify(f.path); f.ino != 0 {
			inodes[f.ino] = true
		}
	}
	msg := ""
	if err := src.Guard(inodes); err != nil {
		msg = err.Error()
	}
	if msg != g.failed {
		g.failed = msg
		if msg != "" {
			s.log.Warn("the kernel does not say who opens a file; only programs that name a guarded file are noticed", "error", msg)
		}
	}
}

// opened judges the opening of a guarded file.
func (s *Sensor) opened(e *kernel.Enricher, x *kernel.Opened, now time.Time) {
	if x.PID == uint32(os.Getpid()) {
		return
	}
	for i := range s.guard.files {
		f := &s.guard.files[i]
		if f.ino == x.Inode && slices.Contains(f.devs, uint64(x.Dev>>20)<<32|uint64(x.Dev&0xfffff)) {
			p := e.Opener(x)
			s.guardedRead(f, &p, now)
			return
		}
	}
}

// named is what is left where the kernel does not tell who opens a file: a program that is started with its name.
func (s *Sensor) named(p *sensorevent.Process, now time.Time) {
	if s.guard.failed == "" {
		return
	}
	for i := range s.guard.files {
		f := &s.guard.files[i]
		if strings.Contains(p.CommandLine, f.path) || strings.Contains(p.CommandLine, filepath.Join(path.Base(path.Dir(f.path)), path.Base(f.path))) {
			s.guardedRead(f, p, now)
		}
	}
}

func (s *Sensor) guardedRead(f *guardedFile, p *sensorevent.Process, now time.Time) {
	if f.allows(p.Program) {
		return
	}
	key := f.path + "\x00" + p.Program + "\x00" + p.User
	if now.Sub(s.guard.told[key]) < time.Minute {
		return
	}
	if s.guard.told == nil || len(s.guard.told) > 1000 {
		s.guard.told = map[string]time.Time{}
	}
	s.guard.told[key] = now
	where := ""
	if p.Container {
		where = " in a container"
	}
	s.notice(sensorevent.Notice{Check: sensorevent.CheckGuarded, State: sensorevent.StateGuardedRead, Object: f.path, Reason: path.Base(p.Program),
		Detail: fmt.Sprintf("%s, which only %s may open, was opened by %s (user %s, process %d%s): %s", f.path, strings.Join(f.programs, " or "), p.Program, p.User, p.PID, where, p.CommandLine)})
	s.takeEvidence("guarded_read", p.Program, p.PID)
}

// ---- modules ----

// module reports a kernel module from outside the kernel the moment it is loaded, unless a package brought it.
func (s *Sensor) module(ctx context.Context, e *kernel.Enricher, x *kernel.Module) {
	by, user := e.Name(x.PID), e.User(x.UID)
	if by == "" {
		by = x.Comm
	}
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		owner, file, err := (&posture.Host{}).ModuleSource(ctx, x.Name)
		if err == nil && owner != "" {
			return
		}
		what := "it is not part of the kernel"
		if x.Taints&kernel.TaintUnsigned != 0 {
			what = "nobody signed it"
		}
		if file == "" {
			file = "a file that is not among the modules of this kernel"
		}
		s.notice(sensorevent.Notice{Check: sensorevent.CheckKernel, State: sensorevent.StateModuleLoaded, Object: x.Name,
			Detail: fmt.Sprintf("the kernel module %s was loaded by %s (user %s); %s, and no package installed it: %s", x.Name, by, user, what, file)})
	}()
}

// ---- logs that got smaller ----

// trails are the files in which a login or a command leaves a trace, and that nobody makes smaller but the rotation of logs.
var trails = []string{"/var/log/wtmp", "/var/log/btmp", "/var/log/lastlog", "/var/log/auth.log", "/var/log/secure", "/var/log/syslog", "/var/log/messages", "/var/log/audit/audit.log"}

// historyFiles are made shorter by the shell itself. Only one that was emptied is reported.
var historyFiles = []string{"/root/.bash_history", "/root/.zsh_history"}

const (
	trailsEvery = 30 * time.Second
	trailsSave  = 10 * time.Minute
	minHistory  = 2048
)

// trail is what a file was at the last look.
type trail struct {
	Ino  uint64    `json:"ino"`
	Size int64     `json:"size"`
	At   time.Time `json:"at"`
}

func (s *Sensor) trailsFile() string { return filepath.Join(s.cfg.StateDir, "logs.json") }

func (s *Sensor) trailLoop(ctx context.Context) {
	if !s.cfg.Checks {
		return
	}
	known := map[string]trail{}
	if b, err := os.ReadFile(s.trailsFile()); err == nil {
		_ = json.Unmarshal(b, &known)
	}
	save := func() {
		if b, err := json.Marshal(known); err == nil {
			_ = os.WriteFile(s.trailsFile(), b, 0o600)
		}
	}
	defer save()
	for saved := time.Now(); ; {
		for _, n := range lookAtTrails("", known, time.Now()) {
			s.notice(n)
		}
		if time.Since(saved) >= trailsSave {
			save()
			saved = time.Now()
		}
		if !sleep(ctx, trailsEvery) {
			return
		}
	}
}

// lookAtTrails compares the files with what they were. Rotation moves a file away or copies it before it empties it: either way there is a file next to it that was written
// since. Without one, somebody removed what was in it.
func lookAtTrails(root string, known map[string]trail, now time.Time) []sensorevent.Notice {
	var out []sensorevent.Notice
	for _, p := range slices.Concat(trails, historyFiles) {
		full := filepath.Join(root+"/", p)
		fi, err := os.Lstat(full)
		old, had := known[p]
		if err != nil {
			// A history that is removed comes back with the next shell, and a log with the next line.
			if had && old.Size > 0 && os.IsNotExist(err) && !rotated(full, old) && now.Sub(old.At) < 24*time.Hour {
				out = append(out, sensorevent.Notice{Check: sensorevent.CheckLogs, State: sensorevent.StateLogShrunk, Object: p, Reason: "removed",
					Detail: fmt.Sprintf("%s was removed; it had %d bytes at %s", p, old.Size, old.At.UTC().Format(time.DateTime))})
			}
			delete(known, p)
			continue
		}
		ino := files.Inode(fi)
		size := fi.Size()
		known[p] = trail{Ino: ino, Size: size, At: now}
		if !had || size >= old.Size && ino == old.Ino {
			continue
		}
		if slices.Contains(historyFiles, p) {
			if old.Size < minHistory || size > old.Size/10 {
				continue
			}
		} else if size >= old.Size || rotated(full, old) {
			continue
		}
		reason := "shortened"
		if size == 0 {
			reason = "emptied"
		}
		out = append(out, sensorevent.Notice{Check: sensorevent.CheckLogs, State: sensorevent.StateLogShrunk, Object: p, Reason: reason,
			Detail: fmt.Sprintf("%s has %d bytes and had %d at %s, and no rotation moved the rest next to it", p, size, old.Size, old.At.UTC().Format(time.DateTime))})
	}
	return out
}

// rotated reports whether the old content is next to the file: under another name of the same inode, or in a file put there since the last look that is not much smaller than
// what is gone, or is compressed.
func rotated(full string, old trail) bool {
	dir, base := filepath.Split(full)
	stem := strings.TrimSuffix(base, path.Ext(base))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		n := e.Name()
		// auth.log.1, auth.log-20270101.gz, auth-20270101.log
		if n == base || !strings.HasPrefix(n, base+".") && !strings.HasPrefix(n, base+"-") && (stem == base || !strings.HasPrefix(n, stem+"-")) {
			continue
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		if files.Inode(fi) == old.Ino && fi.Size() >= old.Size {
			return true
		}
		if !files.Changed(fi).Before(old.At.Add(-time.Minute)) && (compressed.MatchString(n) && fi.Size() > 0 || fi.Size() >= old.Size) {
			return true
		}
	}
	return false
}

var compressed = regexp.MustCompile(`\.(?:gz|xz|bz2|zst|lz4)$`)

// ---- evidence ----

const (
	// One package for a trigger and program a day, and no more than a few in a short time: whoever can cause them must not be able to fill the queue.
	evidenceAgain = 24 * time.Hour
	evidenceSpan  = 10 * time.Minute
	evidenceMost  = 5
)

// evidenceLimit decides which triggers get a package.
type evidenceLimit struct {
	told map[string]time.Time
	last []time.Time
}

func (l *evidenceLimit) take(key string, now time.Time) bool {
	if now.Sub(l.told[key]) < evidenceAgain {
		return false
	}
	l.last = slices.DeleteFunc(l.last, func(t time.Time) bool { return now.Sub(t) >= evidenceSpan })
	if len(l.last) >= evidenceMost {
		return false
	}
	if l.told == nil || len(l.told) > 1000 {
		l.told = map[string]time.Time{}
	}
	l.told[key], l.last = now, append(l.last, now)
	return true
}

// takeEvidence writes down what the host looks like and sends it. It returns at once; what is known of the process is read first, because it may end.
func (s *Sensor) takeEvidence(trigger, program string, pid uint32) {
	s.evidenceMu.Lock()
	ok := s.evidence.take(trigger+"\x00"+program, time.Now())
	s.evidenceMu.Unlock()
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		users := s.files.Users()
		h := &evidence.Host{Containers: (&posture.Host{}).ContainerLines, User: func(uid uint32) string {
			if n := users[uid]; n != "" {
				return n
			}
			return fmt.Sprint(uid)
		}}
		sections := append([]sensorevent.EvidenceSection{h.Process(pid)}, h.Rest(ctx)...)
		s.enqueue([]send.Event{{Kind: sensorevent.KindEvidence, At: time.Now(), Body: evidence.Pack(trigger, program, pid, sections)}}, queue.PriorityFiles)
		s.log.Info("evidence taken", "trigger", trigger, "program", program)
	}()
}

var (
	// runtimes copy themselves to memory before they start a container (rules/sensor-fileless.yml).
	runtimes       = regexp.MustCompile(`^/memfd:runc_cloned|^/proc/self/exe$|/\.?(?:runc|crun)$`)
	runtimeParents = regexp.MustCompile(`^$|/\.?(?:runc|crun|containerd-shim[a-z0-9-]*|conmon|dockerd|containerd|buildkitd|podman)$`)
	// A website that starts a shell. Some do on purpose, and then it is one package a day.
	webAccounts  = regexp.MustCompile(`^(?:www-data|apache|nginx|httpd|www|wwwrun|http)$`)
	webServers   = regexp.MustCompile(`/(?:nginx|apache2|httpd|lighttpd|caddy|php-fpm[\d.]*|php-cgi[\d.]*)$`)
	sendsMail    = regexp.MustCompile(`^(?:/\S*/)?(?:ba|da)?sh -c (?:-- )?/usr/(?:s?bin|lib)/sendmail(?: [\w@.=+-]+)*\s*$`)
	pipedToShell = regexp.MustCompile(`\b(?:curl|wget)\b[^|]*\|\s*(?:sudo\s+)?(?:/usr)?(?:/bin/)?(?:ba|da|z|k)?sh\b`)
)

// critical says why a started program is worth a package, "" when it is not. The rules are openlog's; these are the signs among them that leave no doubt on the host.
func critical(p *sensorevent.Process) string {
	tool := sensorevent.Tool(p.Program)
	switch {
	case p.Socket && (tool == sensorevent.ToolShell || tool == sensorevent.ToolInterpreter):
		return "socket"
	case p.Deleted && !(p.EUID == 0 && runtimes.MatchString(p.Program) && runtimeParents.MatchString(p.Parent)):
		return "deleted"
	case p.Gained && !p.Container:
		return "gained"
	case (tool == sensorevent.ToolShell || tool == sensorevent.ToolDownload) && p.LoginUser == "" && webAccounts.MatchString(p.User) && webServers.MatchString(p.Parent) && !sendsMail.MatchString(p.CommandLine):
		return "web_shell"
	case strings.Contains(p.CommandLine, "/dev/tcp/") && (strings.Contains(p.CommandLine, "0>&1") || strings.Contains(p.CommandLine, ">&")), pipedToShell.MatchString(p.CommandLine):
		return "command"
	}
	return ""
}
