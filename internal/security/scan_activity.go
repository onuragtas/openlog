package security

import (
	"context"
	"errors"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// What openlog's own scan leaves in a host's log is not a finding (docs/contracts/scanner.md §6). An attacker would like the same
// treatment, so every condition below is a separate reason to report after all:
//
//   - the host was being scanned at that moment, in a scan openlog handed out, and
//   - the connection came from an address an administrator entered as the scanner's before that scan started, and
//   - the line is one that a visitor without an account causes. A login that succeeded is never excused, whoever it came from: the
//     scanner has no account anywhere. Neither is a failed login to an account that exists, nor one under a name the scanner does not use.
//   - and there are not more of them than a scan causes.
//
// What is excused is kept (security_scan_suppressed) and shown with the scan.

const (
	// scanClockSkew is how far a host's clock may be off.
	scanClockSkew = time.Minute
	// maxSuppressedLogins and maxSuppressedEvents are per scan.
	maxSuppressedLogins = 20
	maxSuppressedEvents = 500
)

// ScannerWindow is a time in which a host was being scanned from known addresses.
type ScannerWindow struct {
	JobID    string
	HostID   string
	Sources  []netip.Addr
	From, To time.Time
}

// covers reports whether the scan explains a connection from src to the host at that time.
func (w *ScannerWindow) covers(hostID string, src netip.Addr, at time.Time) bool {
	return w.HostID == hostID && !at.Before(w.From) && !at.After(w.To) && slices.Contains(w.Sources, src.Unmap().WithZone(""))
}

// ScannerWindows returns when the hosts were being scanned between from and to. Other sources of connection findings use it too.
func (s *Store) ScannerWindows(ctx context.Context, orgID string, hostIDs []string, from, to time.Time) ([]ScannerWindow, error) {
	// The deadline ends it even when the scanner goes on: whoever took the scanner over cannot make the time longer.
	rows, err := s.pool.Query(ctx, `SELECT id::text, ref, source_addresses, started_at, least(coalesce(finished_at, lease_until), deadline_at) FROM security_scan_jobs
		WHERE org_id = $1 AND kind = 'host' AND ref = ANY($2) AND cardinality(source_addresses) > 0 AND cardinality(addresses) > 0 AND started_at <= $4
		AND least(coalesce(finished_at, lease_until), deadline_at) >= $3 ORDER BY started_at`, orgID, hostIDs, from.Add(-scanClockSkew), to.Add(scanClockSkew))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ScannerWindow, error) {
		var (
			w       ScannerWindow
			sources []string
		)
		if err := row.Scan(&w.JobID, &w.HostID, &sources, &w.From, &w.To); err != nil {
			return w, err
		}
		for _, v := range sources {
			if a, err := netip.ParseAddr(v); err == nil {
				w.Sources = append(w.Sources, a.Unmap())
			}
		}
		w.From, w.To = w.From.Add(-scanClockSkew), w.To.Add(scanClockSkew)
		return w, nil
	})
}

// scannerLogin is the account name OpenVAS uses to see how a server refuses an unknown account. It makes the name up for each try.
var scannerLogin = regexp.MustCompile(`^OpenVASVT[A-Za-z0-9]*$`)

// Lines sshd writes about a visitor that never logged in. The user name in them is the visitor's own text and may look like the rest of
// the line, so the address is what follows the last "from" or stands before the last "port".
var (
	sshdUnknownLogin = regexp.MustCompile(`^(?:Failed (?:none|password|publickey|keyboard-interactive/pam) for invalid|Invalid) user (.*) from (\S+)(?: port \d+)?(?: ssh2)?$`)
	sshdPreauthUser  = regexp.MustCompile(`^(?:Connection (?:closed|reset) by|Disconnected from) invalid user (.*) (\S+) port \d+ \[preauth\]$`)
	sshdPreauth      = []*regexp.Regexp{
		regexp.MustCompile(`^Connection (?:closed|reset) by (\S+) port \d+(?: \[preauth\])?$`),
		regexp.MustCompile(`^Received disconnect from (\S+) port \d+:\d+: .*\[preauth\]$`),
		regexp.MustCompile(`^Disconnected from (\S+) port \d+ \[preauth\]$`),
		regexp.MustCompile(`^Unable to negotiate with (\S+) port \d+: .*\[preauth\]$`),
		regexp.MustCompile(`^Did not receive identification string from (\S+)(?: port \d+)?$`),
		regexp.MustCompile(`^drop connection #\d+ from \[([^\]]+)\]:\d+ on \[[^\]]+\]:\d+ penalty: connections without attempting authentication$`),
		regexp.MustCompile(`^banner exchange: Connection from (\S+) port \d+: (?:invalid format|could not read protocol version)$`),
	}
)

// visitor reports whether an event is one that a scan without an account causes, from which address, and whether it tried to log in.
func visitor(e *Event) (src netip.Addr, login, ok bool) {
	if e.Program != "sshd" && !strings.HasPrefix(e.Program, "sshd-") {
		return src, false, false
	}
	addr := ""
	if m := sshdUnknownLogin.FindStringSubmatch(e.Message); m != nil {
		if !scannerLogin.MatchString(m[1]) {
			return src, false, false
		}
		addr, login = m[2], true
	} else if m := sshdPreauthUser.FindStringSubmatch(e.Message); m != nil {
		if !scannerLogin.MatchString(m[1]) {
			return src, false, false
		}
		addr = m[2]
	} else {
		for _, re := range sshdPreauth {
			if m := re.FindStringSubmatch(e.Message); m != nil {
				addr = m[1]
				break
			}
		}
	}
	src, err := netip.ParseAddr(addr)
	return src, login, err == nil
}

// scanGuard takes the scanner's own activity out of what the rules matched.
type scanGuard struct {
	store   *Store
	orgID   string
	windows []ScannerWindow
	// dry: nothing is recorded (rule_preview.go).
	dry bool
}

var errDry = errors.New("dry run")

// suppressible is an event a scan explains.
type suppressible struct {
	event  *Event
	ruleID string
	jobID  string
	source string
	login  bool
}

func (s *Store) newScanGuard(ctx context.Context, orgID string, hosts []string, from, to time.Time) (*scanGuard, error) {
	if len(hosts) == 0 {
		return &scanGuard{}, nil
	}
	w, err := s.ScannerWindows(ctx, orgID, hosts, from, to)
	return &scanGuard{store: s, orgID: orgID, windows: w}, err
}

func (g *scanGuard) explains(e *Event, ruleID string) (suppressible, bool) {
	if len(g.windows) == 0 {
		return suppressible{}, false
	}
	src, login, ok := visitor(e)
	if !ok {
		return suppressible{}, false
	}
	for i := range g.windows {
		if g.windows[i].covers(e.HostID, src, e.At) {
			return suppressible{event: e, ruleID: ruleID, jobID: g.windows[i].JobID, source: src.String(), login: login}, true
		}
	}
	return suppressible{}, false
}

// suppress records the events and returns those that were: what does not fit under the limits of its scan is reported like anybody
// else's. Asking again for an event gives the same answer, because the engine reads every log more than once.
func (g *scanGuard) suppress(ctx context.Context, list []suppressible) (map[[16]byte]bool, error) {
	out := map[[16]byte]bool{}
	if len(list) == 0 {
		return out, nil
	}
	slices.SortStableFunc(list, func(a, b suppressible) int {
		if c := strings.Compare(a.jobID, b.jobID); c != 0 {
			return c
		}
		return a.event.At.Compare(b.event.At)
	})
	err := g.store.inTx(ctx, func(tx pgx.Tx) error {
		clear(out)
		for start := 0; start < len(list); {
			job, end := list[start].jobID, start
			for end < len(list) && list[end].jobID == job {
				end++
			}
			if err := g.suppressOf(ctx, tx, job, list[start:end], out); err != nil {
				return err
			}
			start = end
		}
		if g.dry {
			return errDry // rolls back
		}
		return nil
	})
	if errors.Is(err, errDry) {
		err = nil
	}
	return out, err
}

func (g *scanGuard) suppressOf(ctx context.Context, tx pgx.Tx, job string, list []suppressible, out map[[16]byte]bool) error {
	// The row of the scan serializes the count.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM security_scan_jobs WHERE id = $1 FOR UPDATE`, job); err != nil {
		return err
	}
	known := map[[16]byte]bool{}
	logins := 0
	rows, err := tx.Query(ctx, `SELECT event_key, source LIKE 'login:%' FROM security_scan_suppressed WHERE job_id = $1`, job)
	if err != nil {
		return err
	}
	for rows.Next() {
		var (
			key   []byte
			login bool
		)
		if err := rows.Scan(&key, &login); err != nil {
			rows.Close()
			return err
		}
		known[[16]byte(key)] = true
		if login {
			logins++
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	b := &pgx.Batch{}
	for i := range list {
		x := &list[i]
		if !known[x.event.key] {
			if len(known) >= maxSuppressedEvents || (x.login && logins >= maxSuppressedLogins) {
				continue
			}
			source := x.source
			if x.login {
				logins++
				source = "login:" + source
			}
			known[x.event.key] = true
			b.Queue(`INSERT INTO security_scan_suppressed (job_id, event_key, org_id, rule_id, host_id, source, occurred_at, text) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				job, x.event.key[:], g.orgID, x.ruleID, x.event.HostID, source, x.event.At, Clean(Mask(Clean(x.event.Raw, 4*MaxEvidenceText)), MaxEvidenceText))
		}
		out[x.event.key] = true
	}
	if b.Len() == 0 {
		return nil
	}
	b.Queue(`UPDATE security_scan_jobs SET suppressed = $2 WHERE id = $1`, job, len(known))
	return tx.SendBatch(ctx, b).Close()
}

// SuppressedEvent is a log line that was not reported because a scan caused it.
type SuppressedEvent struct {
	RuleID string
	HostID string
	Source string
	At     time.Time
	Text   string
}

// SuppressedEvents lists what a scan caused, oldest first.
func (s *Store) SuppressedEvents(ctx context.Context, orgID, jobID string) ([]SuppressedEvent, error) {
	if _, err := s.ScanJob(ctx, orgID, jobID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT rule_id, host_id, source, occurred_at, text FROM security_scan_suppressed WHERE org_id = $1 AND job_id::text = $2
		ORDER BY occurred_at, event_key LIMIT 500`, orgID, jobID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (SuppressedEvent, error) {
		var e SuppressedEvent
		err := row.Scan(&e.RuleID, &e.HostID, &e.Source, &e.At, &e.Text)
		e.Source = strings.TrimPrefix(e.Source, "login:")
		return e, err
	})
}
