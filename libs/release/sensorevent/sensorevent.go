// Package sensorevent is what openlog-security-agent sends (docs/contracts/security-sensor.md §3): one OTLP log record per
// event, with the event as JSON in the body. Agent and backend share these types, so the two cannot drift apart. It has no
// dependency outside the standard library.
//
// Fields are only ever added. A reader ignores what it does not know, because agents and servers are updated at different times.
package sensorevent

import (
	"path"
	"slices"
	"strings"
)

// Log record attributes.
const (
	// Prefix starts the event name of every sensor event. Ingest takes such records only with a proven host identity.
	Prefix = "openlog.security."
	// AttrEventID is the sensor's own id of the event. A retry has the same one.
	AttrEventID = "openlog.security.event_id"
)

// Kinds; the event name is Prefix + kind.
const (
	KindStatus     = "status"
	KindFiles      = "files"
	KindProcess    = "process"
	KindConnection = "connection"
	// KindDatagram is a Connection with ProtocolUDP. It is a kind of its own because a server that does not know UDP would take it for TCP, on hosts whose learning of
	// TCP is over, and report every one. Such a server keeps the event and makes nothing of it.
	KindDatagram = "datagram"
	// KindAttach says that a process attached to another one (Attach).
	KindAttach = "attach"
)

// Categories of files, in the order they are reported.
const (
	CategorySSHD           = "sshd"
	CategoryPAM            = "pam"
	CategorySudoers        = "sudoers"
	CategoryCron           = "cron"
	CategorySystemd        = "systemd"
	CategoryPreload        = "preload"
	CategoryAuthorizedKeys = "authorized_keys"
	CategorySUID           = "suid"
	// CategoryAccounts are /etc/passwd and its companions: who exists, never a password or its hash.
	CategoryAccounts = "accounts"
	// CategoryProfile is what shells and the boot run for everybody: /etc/profile.d, rc.local...
	CategoryProfile = "profile"
	// CategoryWatched are the files the host's own configuration names (OPENLOG_SECURITY_WATCH).
	CategoryWatched = "watched"
	// CategoryPrograms are programs in the directories of programs that no package owns. Only those are reported, so an installed package is no change.
	CategoryPrograms = "programs"
)

// Categories lists the file categories.
var Categories = []string{CategorySSHD, CategoryPAM, CategorySudoers, CategoryCron, CategorySystemd, CategoryPreload, CategoryAuthorizedKeys, CategorySUID,
	CategoryAccounts, CategoryProfile, CategoryWatched, CategoryPrograms}

// Limits, enforced on both sides.
const (
	MaxFiles       = 4000 // per category
	MaxKeys        = 500  // per authorized_keys file
	MaxCommandLine = 1024
	MaxPath        = 1024
	MaxDirectory   = 512
)

// StatusInterval is how often the sensor reports in seconds. Silence is measured against it.
const StatusInterval = 60

// Status is the regular report of the sensor about itself. It is also the sign of life.
type Status struct {
	Version   string `json:"version"`
	Kernel    string `json:"kernel,omitempty"`
	StartedAt int64  `json:"started_at"` // unix seconds
	// What is being watched. Reason says why something is not.
	Files       bool   `json:"files"`
	Processes   bool   `json:"processes"`
	Connections bool   `json:"connections"`
	Reason      string `json:"reason,omitempty"`
	// UDP: outgoing datagrams are seen as well, and not only TCP connections. UDPReason says what of them is not.
	UDP       bool   `json:"udp,omitempty"`
	UDPReason string `json:"udp_reason,omitempty"`
	// Attach: it is seen when a process attaches to another one. AttachReason says why not, or what is different on this kernel.
	Attach       bool   `json:"attach,omitempty"`
	AttachReason string `json:"attach_reason,omitempty"`
	// Sessions: the sensor is one that sets Process.StartedBy and Process.Directory.
	Sessions bool `json:"sessions,omitempty"`
	// Shedding is 0 normally. 1: repeated process events are folded harder. 2: kernel events are off for a while. Files are
	// never given up.
	Shedding       int    `json:"shedding"`
	SheddingReason string `json:"shedding_reason,omitempty"`
	// Lost counts events that were dropped before they could be sent, since the sensor was installed; LostRecent those since the
	// status before.
	Lost       int64 `json:"lost"`
	LostRecent int64 `json:"lost_recent"`
	// Shed counts events left out on purpose while shedding, since the status before.
	Shed        int64   `json:"shed"`
	QueueEvents int     `json:"queue_events"`
	QueueBytes  int64   `json:"queue_bytes"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryBytes int64   `json:"memory_bytes"`
}

// Files is a report about one category of files.
type Files struct {
	Category string `json:"category"`
	// Session and Seq order the reports of a host: Session is when the sensor started, Seq counts every file report from 1.
	Session int64 `json:"session"`
	Seq     int64 `json:"seq"`
	// Complete: Entries is everything there is in the category, so what is missing is gone. Otherwise only what changed.
	Complete bool   `json:"complete"`
	Entries  []File `json:"entries,omitempty"`
	// Removed are files that disappeared (never set in a complete report).
	Removed []RemovedFile `json:"removed,omitempty"`
	// Error says why the category could not be read completely. Such a report is never Complete.
	Error string `json:"error,omitempty"`
}

// File is one watched file: never its content.
type File struct {
	Path string `json:"path"`
	// Type is file, symlink or dir.
	Type   string `json:"type"`
	SHA256 string `json:"sha256,omitempty"`
	Size   int64  `json:"size,omitempty"`
	// Mode is the octal mode with the setuid, setgid and sticky bits, such as "4755".
	Mode   string `json:"mode"`
	UID    uint32 `json:"uid"`
	GID    uint32 `json:"gid"`
	Owner  string `json:"owner,omitempty"`
	Group  string `json:"group,omitempty"`
	Target string `json:"target,omitempty"` // of a symlink
	// Package owns the path. Pristine: the file is what that package shipped, so a change to it is the package's.
	Package  string `json:"package,omitempty"`
	Pristine bool   `json:"pristine,omitempty"`
	// Keys and User are set for authorized_keys.
	Keys []AuthorizedKey `json:"keys,omitempty"`
	User string          `json:"user,omitempty"`
	// Accounts and Groups are set for /etc/passwd and /etc/group.
	Accounts []Account `json:"accounts,omitempty"`
	Groups   []Group   `json:"groups,omitempty"`
	// Stamp stands for the content of a file the sensor does not read (/etc/shadow): it differs when the file was written.
	Stamp string `json:"stamp,omitempty"`
	// Writer is set for a change of the accounts: the tool for accounts that ran at that time, WriterNone when none did, "" when that is not known, as
	// after a start of the sensor.
	Writer string `json:"writer,omitempty"`
}

// WriterNone: no tool for accounts ran when the file changed.
const WriterNone = "none"

// MaxAccounts is how many accounts of /etc/passwd are reported.
const MaxAccounts = 1000

// Account is one line of /etc/passwd.
type Account struct {
	Name string `json:"name"`
	UID  uint32 `json:"uid"`
	// Login: the shell is one that lets somebody work, and not nologin or false.
	Login bool `json:"login,omitempty"`
	// NoPassword: the password field is empty, so anybody can sign in where that is allowed. What /etc/shadow says is not known.
	NoPassword bool `json:"no_password,omitempty"`
}

// Group is a group whose members can become root, with those who have it as their main group.
type Group struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

// SameGroups reports whether the members are the same. They can differ while /etc/group does not: an account has its main group in /etc/passwd.
func SameGroups(a, b []Group) bool {
	return slices.EqualFunc(a, b, func(x, y Group) bool { return x.Name == y.Name && slices.Equal(x.Members, y.Members) })
}

// PrivilegedGroups are the ones a member of can become root.
var PrivilegedGroups = []string{"sudo", "wheel", "admin", "root", "docker", "lxd", "disk", "shadow"}

// AuthorizedKey is one line of an authorized_keys file. Neither the key nor its comment is sent.
type AuthorizedKey struct {
	Fingerprint string `json:"fingerprint"` // SHA256:..., as ssh-keygen -l prints it
	Type        string `json:"type"`
	Options     string `json:"options,omitempty"` // masked
}

// RemovedFile is a file that is gone.
type RemovedFile struct {
	Path string `json:"path"`
	// Explained: a package owned it and no longer lists it.
	Explained bool `json:"explained,omitempty"`
}

// Process is a program that was started.
type Process struct {
	PID         uint32 `json:"pid"`
	PPID        uint32 `json:"ppid"`
	Program     string `json:"program"` // path of the executable
	CommandLine string `json:"command_line,omitempty"`
	Parent      string `json:"parent,omitempty"` // path of the parent's executable
	UID         uint32 `json:"uid"`
	EUID        uint32 `json:"euid"`
	User        string `json:"user,omitempty"`
	// LoginUser is who logged in at the start of the session, whatever sudo and su did since; "" = no login (a service).
	LoginUser string `json:"login_user,omitempty"`
	// SetUID: the executable has the setuid bit and belongs to root.
	SetUID bool `json:"setuid,omitempty"`
	// Deleted: the executable has no name in any file system (deleted, or only in memory).
	Deleted bool `json:"deleted,omitempty"`
	// Socket: standard input or output is a network socket.
	Socket bool `json:"socket,omitempty"`
	// Gained: runs as root although neither the parent did nor the executable is setuid.
	Gained    bool   `json:"gained,omitempty"`
	Container bool   `json:"container,omitempty"`
	Count     uint32 `json:"count"`
	// Directory is where the program was started, masked; "" = the process had ended before it could be read.
	Directory string `json:"directory,omitempty"`
	// StartedBy is set for a program in a login session: StartedByPerson and so on; "" = not known.
	StartedBy string `json:"started_by,omitempty"`
}

// What a program in a login session goes back to. cron opens a session for its jobs too, and a package manager starts many programs for the person who called it.
const (
	StartedByPerson  = "person"
	StartedByJob     = "job"
	StartedByPackage = "package"
)

// Attach is a process that attached to another one (ptrace) or got at its memory (process_vm_readv, process_vm_writev). The first fields are those of Process, and about the one
// that attached. One that traces what it started itself is not reported.
type Attach struct {
	PID         uint32 `json:"pid"`
	Program     string `json:"program"`
	CommandLine string `json:"command_line,omitempty"`
	User        string `json:"user,omitempty"` // as which it ran
	LoginUser   string `json:"login_user,omitempty"`
	Container   bool   `json:"container,omitempty"`
	Count       uint32 `json:"count"`

	TargetPID       uint32 `json:"target_pid"`
	TargetProgram   string `json:"target_program,omitempty"`
	TargetUser      string `json:"target_user,omitempty"`
	TargetContainer bool   `json:"target_container,omitempty"`
	// SameSession: both belong to the same login session.
	SameSession bool `json:"same_session,omitempty"`
}

// ProtocolUDP is Connection.Protocol in a KindDatagram.
const ProtocolUDP = "udp"

// Connection is an outgoing TCP connection attempt, or datagrams of UDP that a program sent without having been asked. Of UDP Count is not how many there were: the kernel
// reports a destination again only after an hour.
type Connection struct {
	PID        uint32 `json:"pid"`
	Program    string `json:"program"`
	User       string `json:"user,omitempty"`
	RemoteIP   string `json:"remote_ip"`
	RemotePort uint16 `json:"remote_port"`
	// Protocol is ProtocolUDP; "" = TCP, also from sensors that know nothing else.
	Protocol  string `json:"protocol,omitempty"`
	Container bool   `json:"container,omitempty"`
	Count     uint32 `json:"count"`
}

// Kind is the kind of event that a connection is sent as.
func (c *Connection) Kind() string {
	if c.Protocol == ProtocolUDP {
		return KindDatagram
	}
	return KindConnection
}

// Kinds of programs that can connect to anything on somebody's behalf.
const (
	ToolShell       = "shell"
	ToolInterpreter = "interpreter"
	ToolDownload    = "download"
)

var tools = map[string]string{
	"sh": ToolShell, "bash": ToolShell, "dash": ToolShell, "zsh": ToolShell, "ksh": ToolShell, "mksh": ToolShell, "ash": ToolShell,
	"fish": ToolShell, "csh": ToolShell, "tcsh": ToolShell, "busybox": ToolShell, "rbash": ToolShell,
	"python": ToolInterpreter, "perl": ToolInterpreter, "ruby": ToolInterpreter, "php": ToolInterpreter, "node": ToolInterpreter,
	"nodejs": ToolInterpreter, "lua": ToolInterpreter, "tclsh": ToolInterpreter, "awk": ToolInterpreter, "gawk": ToolInterpreter,
	"mawk": ToolInterpreter, "java": ToolInterpreter, "deno": ToolInterpreter, "bun": ToolInterpreter, "pwsh": ToolInterpreter,
	"curl": ToolDownload, "wget": ToolDownload, "nc": ToolDownload, "ncat": ToolDownload, "netcat": ToolDownload, "socat": ToolDownload,
	"ftp": ToolDownload, "tftp": ToolDownload, "lftp": ToolDownload, "aria2c": ToolDownload, "fetch": ToolDownload, "openssl": ToolDownload,
	"telnet": ToolDownload, "scp": ToolDownload, "sftp": ToolDownload, "rsync": ToolDownload, "rclone": ToolDownload, "ssh": ToolDownload,
}

// Tool says whether a program is a shell, an interpreter or a download tool: what it connects to says nothing about the program,
// only about what it was told to do. "" = none of them.
func Tool(program string) string {
	base := strings.ToLower(path.Base(program))
	if t := tools[base]; t != "" {
		return t
	}
	// python3.11, php8.2, ruby3.1, lua5.4, nc.traditional, bash-static
	name, _, _ := strings.Cut(strings.TrimRight(base, "0123456789."), ".")
	name, _, _ = strings.Cut(name, "-")
	return tools[strings.TrimRight(name, "0123456789")]
}
