package security

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// What an administrator expects (docs/contracts/security.md §4.1, D-183): who logs in from where, and who uses sudo. An expected event is not
// reported and teaches nothing, so that the first one after an entry has ended is new.

// Kinds of an expected entry.
const (
	ExpectSSH  = "ssh_login"
	ExpectSudo = "sudo"
)

// Origins of an expected entry.
const (
	OriginManual  = "manual"
	OriginFinding = "finding"
	OriginImport  = "import"
)

const (
	maxExpected = 2000 // entries of one organization that have not ended
	// expectedKeep is how long an ended entry counts. It is longer than a learned value is kept (Prune): without the entry such a value would be
	// known again.
	expectedKeep = 190 * 24 * time.Hour
)

// Expected is one entry. Empty fields mean any.
type Expected struct {
	ID       string
	Kind     string
	HostID   string
	HostName string
	User     string
	Network  string // ssh_login: an address or a network
	Target   string // sudo: who the command runs as
	// Command is a pattern for the whole command line, where * is any text.
	Command    string
	Reason     string
	Origin     string
	CreatedBy  string
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	EndedAt    *time.Time
	LastUsedAt *time.Time
}

// expectedFact is what an event has to compare.
type expectedFact struct {
	kind, host, user, target, command string
	source                            netip.Addr
}

// end is when the entry stops counting; zero = never.
func (x *Expected) end() time.Time {
	var end time.Time
	for _, t := range []*time.Time{x.ExpiresAt, x.EndedAt} {
		if t != nil && (end.IsZero() || t.Before(end)) {
			end = t.UTC()
		}
	}
	return end
}

// covers does not look at the time.
func (x *Expected) covers(f *expectedFact) bool {
	if x.Kind != f.kind || x.HostID != "" && x.HostID != f.host || x.User != "" && x.User != f.user {
		return false
	}
	if x.Kind == ExpectSudo {
		return (x.Target == "" || x.Target == f.target) && (x.Command == "" || wildcard(x.Command, f.command))
	}
	if x.Network == "" {
		return true
	}
	p, err := parseNetwork(x.Network)
	return err == nil && f.source.IsValid() && p.Contains(f.source)
}

// wildcard matches the whole of s, where * in the pattern is any text.
func wildcard(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == s
	}
	first, last := parts[0], parts[len(parts)-1]
	if len(s) < len(first)+len(last) || !strings.HasPrefix(s, first) || !strings.HasSuffix(s, last) {
		return false
	}
	s = s[len(first) : len(s)-len(last)]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(s, p)
		if i < 0 {
			return false
		}
		s = s[i+len(p):]
	}
	return true
}

// parseNetwork reads an address or a network.
func parseNetwork(s string) (netip.Prefix, error) {
	if p, err := netip.ParsePrefix(s); err == nil {
		if p.Addr().Is4In6() {
			return netip.Prefix{}, fmt.Errorf("write it as an IPv4 network")
		}
		return p.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.Zone() != "" {
		return netip.Prefix{}, fmt.Errorf("must be an address or a network such as 192.0.2.0/24")
	}
	a = a.Unmap()
	return netip.PrefixFrom(a, a.BitLen()), nil
}

func parseSource(s string) netip.Addr {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}
	}
	return a.Unmap().WithZone("")
}

// fact is what of a hit an entry compares.
func (h *hit) fact() *expectedFact {
	return newFact(h.rule.Expected.Kind, h.event.HostID, h.event.Message, h.fields)
}

// newFact takes an event apart. The line of sudo holds the directory of the user and the arguments as they are, so either can contain a second
// "USER=" or "COMMAND=" that somebody put there. Such a line says nothing certain, and only an entry for everything the user does covers it.
func newFact(kind, host, text string, fields map[string]string) *expectedFact {
	f := &expectedFact{kind: kind, host: host, user: fields["user"], source: parseSource(fields["src_ip"])}
	if strings.Count(text, "COMMAND=") > 1 || strings.Count(text, " USER=") > 1 {
		return f
	}
	f.target = fields["target"]
	if m := sudoCommand.FindStringSubmatch(text); m != nil {
		f.command = m[1]
	}
	return f
}

// expectations are the entries of one organization, those that ended not too long ago included.
type expectations []Expected

// find says which entry covers what happened at a moment ("" = none) and, without one, when the last one that did had ended.
func (l expectations) find(f *expectedFact, at time.Time) (id string, lapsed time.Time) {
	for i := range l {
		if !l[i].covers(f) {
			continue
		}
		end := l[i].end()
		if end.IsZero() || at.Before(end) {
			return l[i].ID, time.Time{}
		}
		lapsed = later(lapsed, end)
	}
	return "", lapsed
}

const expectedSelect = `SELECT x.id::text, x.kind, x.host_id, coalesce(h.host_name, ''), x.user_name, x.network, x.target, x.command, x.reason, x.origin,
	coalesce(u.email, ''), x.created_at, x.expires_at, x.ended_at, x.last_used_at FROM security_expected x LEFT JOIN users u ON u.id = x.created_by` + hostNameJoin

func scanExpected(row pgx.CollectableRow) (Expected, error) {
	var x Expected
	return x, row.Scan(&x.ID, &x.Kind, &x.HostID, &x.HostName, &x.User, &x.Network, &x.Target, &x.Command, &x.Reason, &x.Origin, &x.CreatedBy, &x.CreatedAt,
		&x.ExpiresAt, &x.EndedAt, &x.LastUsedAt)
}

func (s *Store) expectations(ctx context.Context, orgID string) (expectations, error) {
	rows, err := s.pool.Query(ctx, expectedSelect+` WHERE x.org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanExpected)
}

// saveExpectedUse records when entries last covered something.
func (s *Store) saveExpectedUse(ctx context.Context, used map[string]time.Time) error {
	if len(used) == 0 {
		return nil
	}
	b := &pgx.Batch{}
	for _, id := range sortedKeys(used) {
		b.Queue(`UPDATE security_expected SET last_used_at = $2 WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < $2)`, id, used[id])
	}
	return s.pool.SendBatch(ctx, b).Close()
}

// ListExpected returns the entries that count, or with ended those that no longer do, newest first.
func (s *Store) ListExpected(ctx context.Context, orgID, kind string, ended bool, limit, offset int) ([]Expected, int, error) {
	cond := ` WHERE x.org_id = $1 AND ($2 = '' OR x.kind = $2) AND (x.ended_at IS NOT NULL OR coalesce(x.expires_at <= $3, false)) = $4`
	now := s.clock()
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_expected x`+cond, orgID, kind, now, ended).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, expectedSelect+cond+` ORDER BY x.created_at DESC, x.id LIMIT $5 OFFSET $6`, orgID, kind, now, ended, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanExpected)
	return out, total, err
}

func (x *Expected) normalize(now time.Time) error {
	for _, f := range []struct {
		name string
		v    *string
		max  int
	}{{"host_id", &x.HostID, 256}, {"user", &x.User, 256}, {"target_user", &x.Target, 256}, {"command", &x.Command, 1024}} {
		*f.v = strings.TrimSpace(*f.v)
		if len(*f.v) > f.max || oneLine(*f.v, f.max) != *f.v {
			return invalid(f.name, "must be one line of at most %d bytes", f.max)
		}
		if *f.v == "*" {
			*f.v = ""
		}
	}
	if x.Network = strings.TrimSpace(x.Network); x.Network == "*" {
		x.Network = ""
	}
	if x.Reason = Clean(x.Reason, 1000); x.Reason == "" {
		return invalid("reason", "is required")
	}
	if x.ExpiresAt != nil {
		at := x.ExpiresAt.UTC().Truncate(time.Microsecond)
		if !at.After(now) {
			return invalid("expires_at", "must be in the future")
		}
		x.ExpiresAt = &at
	}
	switch x.Kind {
	case ExpectSSH:
		if x.Target != "" || x.Command != "" {
			return invalid("command", "belongs to sudo")
		}
		if x.Network != "" {
			p, err := parseNetwork(x.Network)
			if err != nil {
				return invalid("network", "%v", err)
			}
			if x.Network = p.String(); p.IsSingleIP() {
				x.Network = p.Addr().String()
			}
		}
		if x.User == "" && x.Network == "" {
			return invalid("user", "a user or a network is required; to report no login at all, switch the rule off")
		}
	case ExpectSudo:
		if x.Network != "" {
			return invalid("network", "belongs to SSH logins")
		}
		if x.User == "" {
			return invalid("user", "is required")
		}
		// sudo logs the full path. A bare name would also cover a program of that name in a directory anybody can write to.
		if x.Command != "" && !strings.HasPrefix(x.Command, "/") {
			return invalid("command", "must begin with the full path, such as /usr/bin/apt-get *")
		}
	default:
		return invalid("kind", "must be %s or %s", ExpectSSH, ExpectSudo)
	}
	return nil
}

// ExpectedResult says what adding entries did.
type ExpectedResult struct {
	Entries []Expected
	// Closed is how many open findings they cover and were closed.
	Closed int
}

// AddExpected stores entries; one about the same replaces reason and end of the one before. Open findings they cover are closed, and so is
// findingID ("" = none), the one a person was looking at.
func (s *Store) AddExpected(ctx context.Context, orgID string, in []Expected, findingID string, a Actor) (*ExpectedResult, error) {
	if len(in) == 0 || len(in) > maxExpected {
		return nil, invalid("entries", "between 1 and %d at once", maxExpected)
	}
	now := s.clock()
	entries := slices.Clone(in)
	for i := range entries {
		if err := entries[i].normalize(now); err != nil {
			return nil, err
		}
	}
	if findingID != "" {
		f, err := s.Get(ctx, orgID, findingID)
		if err != nil {
			return nil, err
		}
		if x := f.Expectable(); x == nil || x.Kind != entries[0].Kind {
			return nil, invalid("finding_id", "this finding is not about something that can be expected")
		}
	}
	ids := make([]string, len(entries))
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// The organization's row serializes the count with the inserts.
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_expected WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE)
			AND ended_at IS NULL`, orgID).Scan(&n); err != nil {
			return err
		}
		if n+len(entries) > maxExpected {
			return invalid("entries", "at most %d in one organization", maxExpected)
		}
		b := &pgx.Batch{}
		for i := range entries {
			x := &entries[i]
			b.Queue(`INSERT INTO security_expected (org_id, kind, host_id, user_name, network, target, command, reason, origin, created_by, created_at, expires_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (org_id, kind, host_id, user_name, network, target, md5(command))
				WHERE ended_at IS NULL DO UPDATE SET reason = EXCLUDED.reason, origin = EXCLUDED.origin, created_by = EXCLUDED.created_by,
				created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at RETURNING id::text`,
				orgID, x.Kind, x.HostID, x.User, x.Network, x.Target, x.Command, x.Reason, orDefault(x.Origin, OriginManual), nullID(a.UserID), now, x.ExpiresAt).
				QueryRow(func(row pgx.Row) error { return row.Scan(&ids[i]) })
			audit(b, orgID, a, "security.expected.add", "security_expected", x.label(), x.auditDetails())
		}
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, expectedSelect+` WHERE x.org_id = $1 AND x.id = ANY($2::uuid[]) ORDER BY x.created_at, x.id`, orgID, ids)
	if err != nil {
		return nil, err
	}
	out := &ExpectedResult{}
	if out.Entries, err = pgx.CollectRows(rows, scanExpected); err != nil {
		return nil, err
	}
	out.Closed, err = s.closeExpected(ctx, orgID, out.Entries, findingID, a)
	return out, err
}

func (x *Expected) label() string {
	if x.Kind == ExpectSudo {
		return x.User + " as " + orDefault(x.Target, "*")
	}
	return orDefault(x.User, "*") + " from " + orDefault(x.Network, "*")
}

func (x *Expected) auditDetails() map[string]any {
	d := map[string]any{"kind": x.Kind, "host_id": x.HostID, "reason": Clean(x.Reason, 500)}
	if x.Command != "" {
		d["command"] = Clean(Mask(x.Command), 500)
	}
	if x.ExpiresAt != nil {
		d["expires_at"] = x.ExpiresAt.Format(time.RFC3339)
	}
	return d
}

// closeExpected resolves the open findings the entries cover completely, and findingID whatever else it holds: a person has just looked at it.
func (s *Store) closeExpected(ctx context.Context, orgID string, entries []Expected, findingID string, a Actor) (int, error) {
	rules, err := expectedRules()
	if err != nil {
		return 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.source = 'rules' AND f.rule_id = ANY($2)
		AND f.status IN ('open', 'acknowledged') ORDER BY f.last_seen_at DESC LIMIT 2000`, orgID, sortedKeys(rules))
	if err != nil {
		return 0, err
	}
	var open []*Finding
	for rows.Next() {
		f, err := scanFinding(rows)
		if err != nil {
			rows.Close()
			return 0, err
		}
		open = append(open, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var ids []string
	if findingID != "" {
		ids = append(ids, findingID)
	}
	for _, f := range open {
		if f.ID != findingID && coveredBy(f, rules[f.RuleID].Expected.Kind, entries) {
			ids = append(ids, f.ID)
		}
	}
	closed := 0
	for part := range slices.Chunk(ids, MaxBulk) {
		done, err := s.SetStatus(ctx, orgID, part, StatusResolved, "Expected: "+entries[0].Reason, a)
		if err != nil {
			return closed, err
		}
		closed += len(done)
	}
	return closed, nil
}

// coveredBy reports whether everything a finding holds is covered by one of the entries. Of a finding with more events than samples only an entry for
// every command is enough.
func coveredBy(f *Finding, kind string, entries []Expected) bool {
	if len(f.Evidence) == 0 {
		return false
	}
	complete := int64(len(f.Evidence)) >= f.Occurrences
	for i := range f.Evidence {
		fact := evidenceFact(f, kind, &f.Evidence[i])
		if !slices.ContainsFunc(entries, func(x Expected) bool { return x.covers(fact) && (complete || x.Command == "") }) {
			return false
		}
	}
	return true
}

func evidenceFact(f *Finding, kind string, e *Evidence) *expectedFact {
	return newFact(kind, f.Subject.ID, e.Text, e.Attributes)
}

// expectedRules are the built-in rules that entries apply to.
func expectedRules() (map[string]*Rule, error) {
	base, err := builtinRules()
	out := map[string]*Rule{}
	for _, b := range base {
		if b.rule.Expected != nil {
			out[b.rule.ID] = b.rule
		}
	}
	return out, err
}

// Expectable is the entry "this is expected" on a finding would add, from its newest sample; nil when the finding is about something else. The
// person chooses how far it goes.
func (f *Finding) Expectable() *Expected {
	rules, err := expectedRules()
	if err != nil || f.Source != SourceRules || rules[f.RuleID] == nil || f.Subject.Type != SubjectHost || len(f.Evidence) == 0 {
		return nil
	}
	kind := rules[f.RuleID].Expected.Kind
	fact := evidenceFact(f, kind, &f.Evidence[len(f.Evidence)-1])
	x := &Expected{Kind: kind, HostID: f.Subject.ID, HostName: f.Subject.Name, User: fact.user, Target: fact.target}
	if kind == ExpectSudo {
		// What was masked or cut off can be any text.
		x.Command = strings.ReplaceAll(fact.command, maskText, "*")
		if cut, ok := strings.CutSuffix(x.Command, "…"); ok {
			x.Command = cut + "*"
		}
	} else if fact.source.IsValid() {
		x.Network = sourceNetwork(fact.source.String()) // as it is learned
	}
	return x
}

// EndExpected ends an entry. What it covered is reported the next time it happens.
func (s *Store) EndExpected(ctx context.Context, orgID, id string, a Actor) error {
	if !validID(id) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var x Expected
		if err := tx.QueryRow(ctx, `UPDATE security_expected SET ended_at = $3, ended_by = $4 WHERE org_id = $1 AND id = $2 AND ended_at IS NULL
			RETURNING kind, host_id, user_name, network, target, command, reason`, orgID, id, s.clock(), nullID(a.UserID)).
			Scan(&x.Kind, &x.HostID, &x.User, &x.Network, &x.Target, &x.Command, &x.Reason); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.expected.remove", "security_expected", x.label(), x.auditDetails())
		return tx.SendBatch(ctx, b).Close()
	})
}

// ---- import ----

// maxImportBytes bounds the text of an import.
const maxImportBytes = 256 << 10

// ImportError is a line that cannot be used.
type ImportError struct {
	Line    int
	Message string
}

// ParseExpected reads lines of user, network and host, separated by commas, semicolons, tabs or spaces. * or nothing is any; what follows # is a comment.
// A host is named by its id or its name.
func (s *Store) ParseExpected(ctx context.Context, orgID, text string) ([]Expected, []ImportError, error) {
	if len(text) > maxImportBytes {
		return nil, nil, invalid("text", "at most %d bytes", maxImportBytes)
	}
	rows, err := s.pool.Query(ctx, `SELECT host_id, host_name FROM agent_hosts WHERE org_id = $1
		UNION SELECT host_id, '' FROM security_learning WHERE org_id = $1 AND host_id <> ''`, orgID)
	if err != nil {
		return nil, nil, err
	}
	byName := map[string][]string{}
	var host, name string
	if _, err := pgx.ForEachRow(rows, []any{&host, &name}, func() error {
		for _, k := range []string{host, name} {
			if k = strings.ToLower(k); k != "" && !slices.Contains(byName[k], host) {
				byName[k] = append(byName[k], host)
			}
		}
		return nil
	}); err != nil {
		return nil, nil, err
	}
	var (
		out  []Expected
		bad  []ImportError
		seen = map[string]bool{}
	)
	for i, line := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line, _, _ = strings.Cut(line, "#")
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		fail := func(format string, args ...any) {
			bad = append(bad, ImportError{Line: i + 1, Message: fmt.Sprintf(format, args...)})
		}
		fields := splitImport(line)
		if len(out)+len(bad) == 0 && len(fields) > 1 && strings.EqualFold(fields[0], "user") && strings.EqualFold(fields[1], "network") {
			continue // the heading
		}
		if len(fields) < 2 || len(fields) > 3 {
			fail("needs user, network and host")
			continue
		}
		x := Expected{Kind: ExpectSSH, User: fields[0], Network: fields[1], Reason: "import", Origin: OriginImport}
		if len(fields) == 3 && fields[2] != "" && fields[2] != "*" {
			ids := byName[strings.ToLower(fields[2])]
			if len(ids) != 1 {
				if len(ids) == 0 {
					fail("no host is called %s", Clean(fields[2], 200))
				} else {
					fail("%d hosts are called %s; use the host id", len(ids), Clean(fields[2], 200))
				}
				continue
			}
			x.HostID = ids[0]
		}
		if err := x.normalize(s.clock()); err != nil {
			fail("%v", err)
			continue
		}
		if key := x.HostID + "\x00" + x.User + "\x00" + x.Network; !seen[key] {
			seen[key] = true
			out = append(out, x)
		}
	}
	return out, bad, nil
}

func splitImport(line string) []string {
	var out []string
	if strings.ContainsAny(line, ",;\t") {
		out = strings.Split(strings.NewReplacer(";", ",", "\t", ",").Replace(line), ",")
	} else {
		out = strings.Fields(line)
	}
	for i := range out {
		out[i] = strings.Trim(strings.TrimSpace(out[i]), `"'`)
	}
	for len(out) > 3 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}
