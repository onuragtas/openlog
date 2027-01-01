package security

import (
	"crypto/sha256"
	"net/netip"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Log attributes of the infra agent (docs/contracts/semantic-conventions.md §4).
const (
	attrLogSource  = "openlog.log.source"
	attrLogPath    = "log.file.path"
	attrIdentifier = "openlog.syslog.identifier"
	attrUnit       = "openlog.systemd.unit"
	attrCommand    = "process.command"
	attrPID        = "process.pid"
	attrContainer  = "container.name"
)

// systemLogSources are where the operating system writes its own log. Containers and applications are not in it: what they print is
// not evidence about the host, whatever it looks like.
var systemLogSources = []string{"journald", "file"}

// logSourceContainer is read for a database watch that names the container, and for nothing else.
const logSourceContainer = "container"

// LogRecord is one row of the log store.
type LogRecord struct {
	At         time.Time
	HostID     string
	HostName   string
	Body       string
	Attributes map[string]string // the attributes above
	// Verified says whether the request this record came in proved its host; nil = not recorded.
	Verified *bool
}

// Event is a log record of the operating system, taken apart.
type Event struct {
	At       time.Time
	HostID   string
	HostName string
	// Program wrote the message: sshd, sudo... "" when that is not known.
	Program string
	Message string
	// Category is set for an event of the security sensor (sensor_rules.go); "" = a log line.
	Category string
	Raw      string
	// Fields are what a rule can test: program, message, pid, unit, command, source, file.path, host.name, syslog.host.
	Fields map[string]string
	// Verified is LogRecord.Verified: about this very event, not about the host in general.
	Verified *bool
	// context is what the event says about itself (context.go).
	context map[string]string
	// listed says which kind of public list an address is on, "" = none (address_lists.go); nil = not known.
	listed func(address string) string
	// decoys are the names of the organization's decoy SSH accounts.
	decoys []string
	key    [16]byte
}

var (
	// "Jan  5 10:11:12 web-1 sshd[1234]: message" (rsyslog's traditional format: RHEL, Debian up to 11).
	syslogTraditional = regexp.MustCompile(`(?s)^(?:<\d{1,3}>)?([A-Z][a-z]{2} [ \d]\d \d\d:\d\d:\d\d) (\S+) ([^\s:\[\]]+)(?:\[(\d+)\])?: ?(.*)$`)
	// "2027-01-05T10:11:12.123456+00:00 web-1 sshd[1234]: message" (Debian 12 and Ubuntu 24.04 on).
	syslogISO = regexp.MustCompile(`(?s)^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:?\d\d)) (\S+) ([^\s:\[\]]+)(?:\[(\d+)\])?: ?(.*)$`)
	// Files syslog writes, with or without a rotation suffix. An application's own file can contain any line it likes.
	systemLogFile = regexp.MustCompile(`^(?:auth\.log|secure|syslog|messages|cron|cron\.log|user\.log|kern\.log|audit\.log)(?:[-.]\d+)?$`)
)

// comms are the process names that may write under a syslog identifier. Any local user can log under any identifier (logger -t sshd),
// but journald records the real process name next to it.
var comms = map[string]string{"sshd": "sshd", "sshd-session": "sshd", "sshd-auth": "sshd", "sudo": "sudo", "su": "su"}

// ParseEvent takes a log record apart.
func ParseEvent(r LogRecord) Event {
	a := r.Attributes
	e := Event{At: r.At, HostID: r.HostID, HostName: r.HostName, Raw: r.Body, Message: r.Body, Verified: r.Verified}
	when := r.At.UTC().Format(time.RFC3339Nano)
	pid, syslogHost := a[attrPID], ""
	switch a[attrLogSource] {
	case "journald":
		e.Program = a[attrIdentifier]
		if e.Program == "" {
			e.Program = a[attrCommand]
		}
		if want, ok := comms[e.Program]; ok && a[attrCommand] != "" && !strings.HasPrefix(a[attrCommand], want) {
			e.Program = a[attrCommand]
		}
	case "file":
		if !systemLogFile.MatchString(path.Base(a[attrLogPath])) {
			break
		}
		m := syslogTraditional.FindStringSubmatch(r.Body)
		if m == nil {
			m = syslogISO.FindStringSubmatch(r.Body)
		}
		if m == nil && strings.HasPrefix(path.Base(a[attrLogPath]), "audit.log") {
			e.Program = "audit" // auditd's own file has no syslog header
		}
		if m != nil {
			// A file's record has the time it was read, which differs when it is read again; the line has its own.
			when, syslogHost, e.Program, pid, e.Message = m[1], m[2], m[3], m[4], m[5]
		}
	}
	e.Program = path.Base("/" + e.Program)
	if e.Program == "/" {
		e.Program = ""
	}
	e.Message = strings.TrimSpace(e.Message)
	e.Fields = map[string]string{"program": e.Program, "message": e.Message, "pid": pid, "unit": a[attrUnit], "command": a[attrCommand],
		"source": a[attrLogSource], "file.path": a[attrLogPath], "host.name": r.HostName, "syslog.host": syslogHost}
	parts := []string{r.HostID, a[attrLogSource], when, e.Program, pid, e.Message}
	if r.Verified != nil {
		// A copy of a line that somebody else sent first must not make the host's own line look like a repetition of it.
		parts = append(parts, strconv.FormatBool(*r.Verified))
	}
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	copy(e.key[:], h[:16])
	return e
}

// sourceNetwork is the part of an address that identifies where a login came from: an IPv4 address, or the /64 of an IPv6 one, whose
// other half many systems change every day.
func sourceNetwork(s string) string {
	ip, err := netip.ParseAddr(s)
	if err != nil {
		return s
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is4() {
		return ip.String()
	}
	p, _ := ip.Prefix(64)
	return p.String()
}
