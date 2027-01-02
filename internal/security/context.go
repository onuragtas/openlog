package security

import (
	"context"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// The context of a finding (docs/contracts/security.md §12, D-174): what openlog knew when it opened, in a small fixed vocabulary that the
// consoles have names for. It is not part of the finding's identity, so a process id or an address in it does not make another finding.

// Keys of Finding.Context.
const (
	CtxProcess       = "process"
	CtxCommandLine   = "command_line"
	CtxParent        = "parent"
	CtxProcessChain  = "process_chain" // the program and its parents, "bash < sshd < systemd"
	CtxPID           = "pid"
	CtxParentPID     = "parent_pid"
	CtxDirectory     = "directory"
	CtxUser          = "user"
	CtxTargetUser    = "target_user" // who sudo ran it as
	CtxLoginUser     = "login_user"
	CtxLoginMethod   = "login_method"
	CtxLoginAddress  = "login_address"
	CtxLoginAt       = "login_at" // RFC 3339
	CtxLoginOthers   = "login_other_addresses"
	CtxContainer     = "container"
	CtxImage         = "image"
	CtxUnit          = "systemd_unit"
	CtxRemoteAddress = "remote_address"
	CtxRemotePort    = "remote_port"
	CtxFile          = "file"
	CtxFileOwner     = "file_owner"
	CtxPackage       = "package"
	CtxSHA256        = "sha256"
)

var contextKeys = []string{CtxProcess, CtxCommandLine, CtxParent, CtxProcessChain, CtxPID, CtxParentPID, CtxDirectory, CtxUser, CtxTargetUser, CtxLoginUser,
	CtxLoginMethod, CtxLoginAddress, CtxLoginAt, CtxLoginOthers, CtxContainer, CtxImage, CtxUnit, CtxRemoteAddress, CtxRemotePort, CtxFile, CtxFileOwner,
	CtxPackage, CtxSHA256}

const maxContextValue = 300

// cleanContext keeps the known keys, one line each, without credentials.
func cleanContext(in map[string]string) map[string]string {
	out := map[string]string{}
	for _, k := range contextKeys {
		limit := maxContextValue
		if k == CtxCommandLine {
			limit = sensorevent.MaxCommandLine
		}
		// Masked before it is cut: a secret that is cut in half no longer looks like one.
		if k == CtxRemoteAddress || k == CtxLoginAddress {
			if a, err := netip.ParseAddr(in[k]); err == nil {
				out[k] = a.Unmap().WithZone("").String()
				continue
			}
		}
		if v := Clean(Mask(oneLine(in[k], 8*limit)), limit); v != "" {
			out[k] = v
		}
	}
	return out
}

var (
	sudoCommand   = regexp.MustCompile(`\bCOMMAND=(.+)$`)
	sudoDirectory = regexp.MustCompile(`\bPWD=(\S+) ;`)
	sudoTarget    = regexp.MustCompile(`\bUSER=(\S+) ;`)
	peerPort      = regexp.MustCompile(` port (\d{1,5})\b`)
)

// logContext is what a line of the system log says about itself.
func logContext(e *Event, fields map[string]string) map[string]string {
	c := map[string]string{CtxUser: fields["user"], CtxRemoteAddress: fields["src_ip"], CtxLoginMethod: fields["method"], CtxUnit: fields["unit"],
		CtxTargetUser: fields["target"]}
	if c[CtxRemoteAddress] != "" {
		if m := peerPort.FindStringSubmatch(e.Message); m != nil {
			c[CtxRemotePort] = m[1]
		}
	}
	if e.Program == "sudo" {
		if m := sudoCommand.FindStringSubmatch(e.Message); m != nil {
			c[CtxCommandLine] = m[1]
		}
		if m := sudoDirectory.FindStringSubmatch(e.Message); m != nil {
			c[CtxDirectory] = m[1]
		}
		if m := sudoTarget.FindStringSubmatch(e.Message); m != nil && c[CtxTargetUser] == "" {
			c[CtxTargetUser] = m[1]
		}
		if c[CtxUser] == "" {
			if user, _, ok := strings.Cut(e.Message, " : "); ok {
				c[CtxUser] = user
			}
		}
	}
	return c
}

func processContext(p *sensorevent.Process) map[string]string {
	c := map[string]string{CtxProcess: p.Program, CtxCommandLine: p.CommandLine, CtxParent: p.Parent, CtxUser: p.User, CtxLoginUser: p.LoginUser,
		CtxPID: number(p.PID), CtxParentPID: number(p.PPID)}
	if p.Container {
		c[CtxContainer] = "yes" // which one is looked up later
	}
	return c
}

func connectionContext(x *sensorevent.Connection, port string) map[string]string {
	c := map[string]string{CtxProcess: x.Program, CtxUser: x.User, CtxPID: number(x.PID), CtxRemoteAddress: x.RemoteIP, CtxRemotePort: port}
	if x.Container {
		c[CtxContainer] = "yes"
	}
	return c
}

func (c *fileChange) context() map[string]string {
	out := map[string]string{CtxFile: c.Path}
	f := c.New
	if f == nil {
		f = c.Old
	}
	if f != nil {
		out[CtxFileOwner], out[CtxPackage], out[CtxSHA256], out[CtxUser] = f.Owner, f.Package, f.SHA256, f.User
	}
	return out
}

func number(n uint32) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(n), 10)
}

// ContextRequest asks for what else is known about an event.
type ContextRequest struct {
	TenantID string
	HostID   string
	At       time.Time
	Known    map[string]string
}

// ContextReader finds what openlog has stored about an event besides the event itself. What it cannot find is left out of the answer.
type ContextReader interface {
	EventContext(ctx context.Context, r ContextRequest) (map[string]string, error)
}

// ---- links: what makes two findings one attack ----

// Phases of an attack.
const (
	PhaseAccess    = "access"
	PhaseExecution = "execution"
	PhaseNetwork   = "network"
)

// commonPrograms run on every host all the time, so that two findings name the same one says nothing.
var commonPrograms = []string{"systemd", "init", "sshd", "sshd-session", "sshd-auth", "sudo", "su", "login", "cron", "crond", "containerd-shim", "containerd-shim-runc-v2",
	"containerd", "dockerd", "runc", "tini", "supervisord"}

func linkProgram(program string) bool {
	base := program[strings.LastIndexByte(program, '/')+1:]
	return base != "" && !slices.Contains(commonPrograms, base)
}

// eventLinks are the keys by which a finding can be joined with others. Addresses and file hashes hold across hosts, users and programs on one.
func eventLinks(category, host string, c map[string]string) []string {
	if category == CategoryHostState { // about openlog's own view of the host, not about what somebody does there
		return nil
	}
	var out []string
	add := func(k string) {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	if addr := c[CtxRemoteAddress]; addr != "" {
		if scope, dest := destination(addr); scope == ScopeExternal {
			add("ip:" + dest)
		}
	}
	if h := strings.ToLower(c[CtxSHA256]); len(h) >= 32 {
		add("hash:" + h)
	}
	if host == "" {
		return out
	}
	// Who logged in says more than who the process runs as. root without a login is every service of the host.
	user := c[CtxLoginUser]
	if user == "" && (c[CtxUser] != "root" || c[CtxLoginMethod] != "") {
		user = c[CtxUser]
	}
	if user != "" {
		add("user:" + host + ":" + user)
	}
	if p := c[CtxProcess]; linkProgram(p) {
		add("process:" + host + ":" + p)
	}
	// What a shell started has the shell in common with everything else, and nothing more.
	if p := c[CtxParent]; linkProgram(p) && sensorevent.Tool(p) != sensorevent.ToolShell {
		add("process:" + host + ":" + p)
	}
	return out
}

// accessFiles are the files that decide who gets in.
var accessFiles = []string{sensorevent.CategoryAuthorizedKeys, sensorevent.CategorySudoers, sensorevent.CategorySSHD, sensorevent.CategoryPAM, sensorevent.CategoryAccounts}

func (r *Rule) phase(fields map[string]string) string {
	switch r.Category {
	case CategoryProcess, CategoryAttach:
		return PhaseExecution
	case CategoryConnection, CategoryInbound:
		return PhaseNetwork
	case CategorySignIn:
		return PhaseAccess
	case CategoryFile:
		if slices.Contains(accessFiles, fields["FileCategory"]) {
			return PhaseAccess
		}
		return PhaseExecution
	case CategoryHostState:
		return ""
	}
	// A rule over the log: logins and accounts are access, what sudo and cron ran is execution.
	if fields["src_ip"] != "" || slices.Contains(accessPrograms, fields["program"]) {
		return PhaseAccess
	}
	return PhaseExecution
}

// accessPrograms write about logins and accounts.
var accessPrograms = []string{"sshd", "sshd-session", "useradd", "adduser", "usermod", "userdel", "chsh", "groupadd", "gpasswd", "passwd", "chpasswd", "chage"}
