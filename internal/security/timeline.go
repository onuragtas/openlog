package security

import (
	"context"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
)

// What the timeline of a finding needs beyond telemetry (docs/contracts/security.md §9, D-164): other findings around it, logins
// from the system log, and what a sensor recorded. The timeline itself is put together in internal/api/timeline.go.

// HostEvent is something a sensor saw on a host.
type HostEvent struct {
	At time.Time
	// Kind is process, connection or file.
	Kind string
	// Title is one line of text for a person: the command line, already masked on the host, or the address connected to.
	Title      string
	Attributes map[string]string
}

// Kinds of a HostEvent.
const (
	HostEventProcess    = "process"
	HostEventConnection = "connection"
	HostEventFile       = "file"
)

// HostEventSource reads what a sensor recorded on one host in [from, to), oldest first, at most limit events. The timeline works
// without one and says that it has none.
type HostEventSource interface {
	HostEvents(ctx context.Context, tenantID, hostID string, from, to time.Time, limit int) ([]HostEvent, error)
}

// AuditTimeline records that somebody read the timeline of a finding: like the finding itself, it says where an organization is weak.
func (s *Store) AuditTimeline(ctx context.Context, orgID string, f *Finding, a Actor) error {
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.finding.timeline", "security_finding", f.ID, map[string]any{"title": f.Title})
	return s.pool.SendBatch(ctx, b).Close()
}

// MaxTimelineAddresses bounds the addresses a finding is looked up by.
const MaxTimelineAddresses = 5

var addressToken = regexp.MustCompile(`[0-9A-Fa-f:.]{3,45}`)

// Addresses are the network addresses the finding names: in its item and in the attributes of its evidence. The text of the
// evidence is left out, because a log line also names the host's own address.
func (f *Finding) Addresses() []string {
	var out []string
	add := func(s string) {
		for _, tok := range addressToken.FindAllString(s, -1) {
			ip, err := netip.ParseAddr(strings.TrimRight(tok, ".:"))
			if err != nil || ip.IsUnspecified() || ip.IsLoopback() {
				continue
			}
			if a := ip.Unmap().String(); !slices.Contains(out, a) && len(out) < MaxTimelineAddresses {
				out = append(out, a)
			}
		}
	}
	for _, k := range []string{CtxRemoteAddress, CtxLoginAddress} {
		if v := f.Context[k]; !strings.Contains(v, "/") { // a network is not an address
			add(v)
		}
	}
	for i := len(f.Evidence) - 1; i >= 0; i-- { // the newest sample first
		for _, k := range sortedKeys(f.Evidence[i].Attributes) {
			if k == "src_ip" || k == "destinationIp" || strings.HasSuffix(k, "address") || strings.HasSuffix(k, "_ip") || strings.HasSuffix(k, ".ip") {
				add(f.Evidence[i].Attributes[k])
			}
		}
	}
	// "root from 2001:db8:1:2::/64" is a network and not an address; ParseAddr takes the part before the slash for one.
	for _, word := range strings.Fields(f.Item) {
		if !strings.Contains(word, "/") {
			add(word)
		}
	}
	return out
}

// Around returns the other findings about the same subject, or that name one of the addresses, that were seen, opened or closed in
// [from, to], the most severe first.
func (s *Store) Around(ctx context.Context, orgID string, f *Finding, addresses []string, from, to time.Time, limit int) ([]Finding, error) {
	patterns := make([]string, 0, len(addresses))
	for _, a := range addresses {
		// A whole address: 10.0.0.1 is not in 10.0.0.12.
		patterns = append(patterns, `(^|[^0-9A-Fa-f:.])`+regexp.QuoteMeta(a)+`($|[^0-9A-Fa-f:.]|\.($|[^0-9]))`)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.id::text <> $2
		AND (f.first_seen_at BETWEEN $3 AND $4 OR f.last_seen_at BETWEEN $3 AND $4 OR f.opened_at BETWEEN $3 AND $4 OR f.resolved_at BETWEEN $3 AND $4)
		AND ((f.subject_type = $5 AND f.subject_id = $6) OR EXISTS (SELECT 1 FROM unnest($7::text[]) AS p(re) WHERE f.item ~ p.re OR f.evidence::text ~ p.re))
		ORDER BY `+severityExpr+` DESC, f.last_seen_at DESC, f.id LIMIT $8`,
		orgID, f.ID, from, to, f.Subject.Type, f.Subject.ID, patterns, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Finding{}
	for rows.Next() {
		x, err := scanFinding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *x)
	}
	return out, rows.Err()
}

// Kinds of a Login.
const (
	LoginAccepted = "login_ok"
	LoginFailed   = "login_failed"
	LoginSudo     = "sudo"
	LoginSu       = "su"
)

// Login is one line of the system log about somebody getting in or becoming somebody else.
type Login struct {
	At      time.Time
	Kind    string
	User    string
	Address string
	Text    string // masked
}

// loginKeywords is what a line of these kinds contains; ClickHouse filters by it.
var loginKeywords = []string{"Accepted ", "Failed ", "COMMAND=", "session opened for user"}

var loginLines = []struct {
	program string
	kind    string
	re      *regexp.Regexp
}{
	{"sshd", LoginAccepted, regexp.MustCompile(`^Accepted \S+ for (?P<user>\S+) from (?P<ip>\S+) port \d+`)},
	{"sshd", LoginFailed, regexp.MustCompile(`^Failed \S+ for (?:invalid user )?(?P<user>.*) from (?P<ip>\S+) port \d+`)},
	{"sudo", LoginSudo, regexp.MustCompile(`^(?P<user>\S+) : .*COMMAND=`)},
	{"su", LoginSu, regexp.MustCompile(`session opened for user (?P<user>[^\s(]+)`)},
}

// ParseLogin reads a log record as a login; ok is false when it is not one.
func ParseLogin(r LogRecord) (Login, bool) {
	e := ParseEvent(r)
	program := e.Program
	if p, ok := comms[program]; ok {
		program = p
	}
	for _, l := range loginLines {
		if l.program != program {
			continue
		}
		m := l.re.FindStringSubmatch(e.Message)
		if m == nil {
			continue
		}
		out := Login{At: e.At, Kind: l.kind, Text: Clean(Mask(e.Message), 300)}
		out.User = oneLine(m[l.re.SubexpIndex("user")], 100)
		if i := l.re.SubexpIndex("ip"); i >= 0 {
			if ip, err := netip.ParseAddr(m[i]); err == nil {
				out.Address = ip.Unmap().WithZone("").String()
			}
		}
		return out, true
	}
	return Login{}, false
}

// Logins reads the logins of one host in [from, to), the newest first, from at most limit log lines. more reports that there were
// more lines than that.
func Logins(ctx context.Context, sc *query.Scope, hostID string, from, to time.Time, limit int) (out []Login, more bool, err error) {
	q := selectRecords(sc, systemLogSources)
	whereTime(q, from, to)
	whereKeywords(q, loginKeywords)
	q.Where("host_id = {host_id:String}").Param("host_id", hostID).OrderBy("ts DESC").Limit(limit + 1)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		r, err := scanRecord(rows.Scan)
		if err != nil {
			return nil, false, err
		}
		if n++; n > limit {
			return out, true, nil
		}
		if x, ok := ParseLogin(r); ok {
			out = append(out, x)
		}
	}
	return out, false, rows.Err()
}
