package security

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// What the learning rules know, until when they learn, and how a person ends it (docs/contracts/security.md §4.1, D-183).

// RuleOutbound learns from the connections the security sensor sees (sensor_store.go), not from the log.
const RuleOutbound = builtinPrefix + "sensor-outbound"

// endsKept is how long the end of a learning matters: no rule learns longer than 30 days, and no log is read that is older than maxLogAge.
const endsKept = 60 * 24 * time.Hour

// learningEnd is a person's decision that what was learned until then is enough.
type learningEnd struct {
	rule, host string // "" = all
	at         time.Time
}

type learningEnds []learningEnd

// until is when learning that began at since is over, and whether a person ended it before its time. An end counts for what had begun before it.
func (l learningEnds) until(rule, host string, since time.Time, length time.Duration) (time.Time, bool) {
	until, ended := since.Add(length), false
	for _, e := range l {
		if (e.rule == "" || e.rule == rule) && (e.host == "" || e.host == host) && !e.at.Before(since) && e.at.Before(until) {
			until, ended = e.at, true
		}
	}
	return until, ended
}

func (s *Store) learningEnds(ctx context.Context, orgID string) (learningEnds, error) {
	rows, err := s.pool.Query(ctx, `SELECT rule_id, host_id, ended_at FROM security_learning_ends WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (learningEnd, error) {
		var e learningEnd
		return e, row.Scan(&e.rule, &e.host, &e.at)
	})
}

// strictMode is how a rule reports everything that is not expected.
type strictMode struct {
	since    time.Time
	severity string // "" = the rule's own
}

// knowledge is what one evaluation of an organization needs besides the learned values.
type knowledge struct {
	expected expectations
	ends     learningEnds
	strict   map[string]strictMode
}

func (s *Store) knowledge(ctx context.Context, orgID string) (*knowledge, error) {
	k := &knowledge{strict: map[string]strictMode{}}
	var err error
	if k.expected, err = s.expectations(ctx, orgID); err != nil {
		return nil, err
	}
	if k.ends, err = s.learningEnds(ctx, orgID); err != nil {
		return nil, err
	}
	stored, err := s.storedRules(ctx, orgID)
	for id, r := range stored {
		if r.strictSince != nil {
			k.strict[id] = strictMode{since: r.strictSince.UTC(), severity: r.strictSeverity}
		}
	}
	return k, err
}

// strictFor returns the strict mode an event falls under. One from before it was switched on is judged by what was learned.
func (k *knowledge) strictFor(r *Rule, at time.Time) *strictMode {
	if m, ok := k.strict[r.ID]; ok && r.Expected != nil && !at.Before(m.since) {
		return &m
	}
	return nil
}

// ---- learned values ----

// itemKey is one item behind a learned value: a user with the source that was learned.
type itemKey struct {
	baselineKey
	item string
}

type learnedItem struct {
	baseline
	user, source, target string
	times                []time.Time // of this page
}

// forgottenAt reports whether a person had removed what b says when something happened.
func (b *baseline) forgottenAt(at time.Time) bool {
	return b.forgotten != nil && b.last.Before(*b.forgotten) && !at.Before(*b.forgotten)
}

func (h *hit) itemKey() itemKey {
	return itemKey{h.baselineKey(), Clean(fill(h.rule.Item, h.fields), 500)}
}

func (s *Store) learnedItems(ctx context.Context, orgID string, keys []itemKey) (map[itemKey]learnedItem, error) {
	var rules, hosts, values, items []string
	for _, k := range keys {
		rules, hosts, values, items = append(rules, k.rule), append(hosts, k.host), append(values, k.value), append(items, k.item)
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT i.rule_id, i.host_id, i.value, i.item, i.first_seen, i.last_seen, i.reported, i.forgotten_at
		FROM unnest($2::text[], $3::text[], $4::text[], $5::text[]) k(rule_id, host_id, value, item) JOIN security_learned_items i
		ON i.org_id = $1 AND i.rule_id = k.rule_id AND i.host_id = k.host_id AND i.value = k.value AND i.item = k.item`, orgID, rules, hosts, values, items)
	if err != nil {
		return nil, err
	}
	out := map[itemKey]learnedItem{}
	var (
		k itemKey
		x learnedItem
	)
	_, err = pgx.ForEachRow(rows, []any{&k.rule, &k.host, &k.value, &k.item, &x.first, &x.last, &x.reported, &x.forgotten}, func() error {
		out[k] = x
		return nil
	})
	return out, err
}

func queueItems(b *pgx.Batch, orgID string, all map[itemKey]learnedItem) {
	keys := make([]itemKey, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b itemKey) int {
		return strings.Compare(a.rule+"\x00"+a.host+"\x00"+a.value+"\x00"+a.item, b.rule+"\x00"+b.host+"\x00"+b.value+"\x00"+b.item)
	})
	for _, k := range keys {
		x := all[k]
		// Runs overlap, and two can read the same log: only what is newer than all that was counted is counted. One that arrives after a later one of the
		// same item is missing from the count.
		b.Queue(`INSERT INTO security_learned_items AS x (org_id, rule_id, host_id, value, item, user_name, source, target, first_seen, last_seen, reported, occurrences)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, cardinality($12::timestamptz[])) ON CONFLICT (org_id, rule_id, host_id, value, item) DO UPDATE SET
			first_seen = least(x.first_seen, EXCLUDED.first_seen), last_seen = greatest(x.last_seen, EXCLUDED.last_seen), reported = x.reported OR EXCLUDED.reported,
			occurrences = x.occurrences + (SELECT count(*) FROM unnest($12::timestamptz[]) t WHERE t > x.last_seen)`,
			orgID, k.rule, k.host, k.value, k.item, Clean(x.user, 500), Clean(x.source, 500), Clean(x.target, 500), x.first, x.last, x.reported, x.times)
	}
}

// Learned is an entry of what a rule knows, as a person sees it.
type Learned struct {
	ID       string // names the entry for ForgetLearned
	RuleID   string
	HostID   string
	HostName string
	Value    string
	User     string // ssh_login and sudo; "" for what an older version learned
	Source   string // ssh_login: the address, or the /64 of an IPv6 one
	Target   string // sudo: who the command ran as
	Program  string // connections
	Dest     string
	Port     int
	Protocol string // "" = TCP
	Tool     string

	FirstSeen, LastSeen time.Time
	Occurrences         int64 // 0 = not counted
	// Reported: it was new when it was seen and raised a finding, and is known since.
	Reported bool
	// Expected: an entry of an administrator covers it too; for a connection, the allowlist.
	Expected bool
}

// LearnedFilter selects learned entries.
type LearnedFilter struct {
	RuleID, HostID, Query string
	Limit, Offset         int
}

// Learned lists what a rule knows, newest first.
func (s *Store) Learned(ctx context.Context, orgID string, f LearnedFilter) ([]Learned, int, error) {
	if f.RuleID == "" {
		return nil, 0, invalid("rule_id", "is required")
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	known := `SELECT i.host_id, i.value, i.item, i.user_name, i.source, i.target, '' AS program, '' AS destination, 0 AS port, '' AS tool,
			CASE WHEN i.item = i.value THEN least(i.first_seen, b.first_seen) ELSE i.first_seen END AS first_seen, i.last_seen, i.occurrences, i.reported
		FROM security_learned_items i LEFT JOIN security_baselines b ON b.org_id = i.org_id AND b.rule_id = i.rule_id AND b.host_id = i.host_id AND b.value = i.value
		WHERE i.org_id = $1 AND i.rule_id = $2 AND (i.forgotten_at IS NULL OR i.last_seen >= i.forgotten_at)
		UNION ALL SELECT b.host_id, b.value, '', '', '', '', '', '', 0, '', b.first_seen, b.last_seen, 0, b.reported FROM security_baselines b
		WHERE b.org_id = $1 AND b.rule_id = $2 AND (b.forgotten_at IS NULL OR b.last_seen >= b.forgotten_at)
			AND NOT EXISTS (SELECT 1 FROM security_learned_items i WHERE i.org_id = b.org_id AND i.rule_id = b.rule_id AND i.host_id = b.host_id AND i.value = b.value)`
	if f.RuleID == RuleOutbound {
		known = `SELECT o.host_id, '' AS value, '' AS item, '' AS user_name, '' AS source, '' AS target, o.program, o.destination, o.port, o.tool, o.first_seen, o.last_seen,
			o.occurrences, false AS reported FROM security_outbound_seen o WHERE o.org_id = $1 AND $2 <> ''`
	}
	if f.RuleID == RuleNewPort {
		known = `SELECT o.host_id, '' AS value, '' AS item, '' AS user_name, '' AS source, '' AS target, o.program, o.protocol AS destination, o.port, '' AS tool, o.first_seen, o.last_seen,
			0::bigint AS occurrences, o.state = 'reported' AS reported FROM security_ports o WHERE o.org_id = $1 AND o.host_id <> '' AND o.state IN ('learned', 'reported') AND $2 <> ''`
	}
	from := ` FROM (` + known + `) k LEFT JOIN agent_hosts h ON h.org_id = $1 AND h.host_id = k.host_id WHERE ($3 = '' OR k.host_id = $3) AND ($4 = '' OR position(lower($4) IN
		lower(concat_ws(' ', k.value, k.item, k.program, k.destination, k.host_id, h.host_name))) > 0)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+from, orgID, f.RuleID, f.HostID, f.Query).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT k.host_id, coalesce(h.host_name, ''), k.value, k.item, k.user_name, k.source, k.target, k.program, k.destination, k.port, k.tool,
		k.first_seen, k.last_seen, k.occurrences, k.reported`+from+` ORDER BY k.last_seen DESC, k.host_id, k.value, k.item, k.program, k.destination, k.port LIMIT $5 OFFSET $6`,
		orgID, f.RuleID, f.HostID, f.Query, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Learned, error) {
		x := Learned{RuleID: f.RuleID}
		var item string
		err := row.Scan(&x.HostID, &x.HostName, &x.Value, &item, &x.User, &x.Source, &x.Target, &x.Program, &x.Dest, &x.Port, &x.Tool,
			&x.FirstSeen, &x.LastSeen, &x.Occurrences, &x.Reported)
		x.ID = learnedID{Rule: x.RuleID, Host: x.HostID, Value: x.Value, Item: item, Program: x.Program, Dest: x.Dest, Port: x.Port}.String()
		if x.RuleID == RuleOutbound {
			x.Protocol, x.Dest = splitStored(x.Dest)
		}
		if user, program, ok := strings.Cut(x.Value, ": "); x.RuleID == RuleNewProgram && ok {
			x.User, x.Program = user, program
		}
		if x.RuleID == RuleNewPort {
			x.Value = knownPort{protocol: x.Dest, port: x.Port}.label(x.Program)
			x.Program, x.Dest, x.Port = "", "", 0
		}
		return x, err
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, s.markExpected(ctx, orgID, f.RuleID, out)
}

func (s *Store) markExpected(ctx context.Context, orgID, rule string, list []Learned) error {
	if rule == RuleOutbound {
		policy, err := s.outboundPolicy(ctx, orgID)
		for i := range list {
			x := &list[i]
			scope, ip := seenDestination(x.Dest)
			x.Expected = policy.decision(x.HostID, x.Program, x.Protocol, scope, ip, x.Port) == OutboundAllow
		}
		return err
	}
	rules, err := expectedRules()
	if err != nil || rules[rule] == nil {
		return err
	}
	kind := rules[rule].Expected.Kind
	entries, err := s.expectations(ctx, orgID)
	now := s.clock()
	for i := range list {
		x := &list[i]
		if kind == ExpectSSH && x.Source == "" { // of an older version, which kept the source only
			x.Source = x.Value
		} else if user, target, ok := strings.Cut(x.Value, " as "); kind == ExpectSudo && x.User == "" && ok {
			x.User, x.Target = user, target
		}
		fact := &expectedFact{kind: kind, host: x.HostID, user: x.User, target: x.Target}
		if p, err := parseNetwork(x.Source); err == nil {
			fact.source = p.Addr()
		}
		id, _ := entries.find(fact, now)
		x.Expected = id != ""
	}
	return err
}

// learnedID names a learned entry towards the API; nothing in it is secret.
type learnedID struct {
	Rule, Host, Value, Item, Program, Dest string
	Port                                   int
}

func (l learnedID) String() string {
	b, _ := json.Marshal([]any{l.Rule, l.Host, l.Value, l.Item, l.Program, l.Dest, l.Port})
	return base64.RawURLEncoding.EncodeToString(b)
}

func parseLearnedID(s string) (l learnedID, err error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	parts := []any{&l.Rule, &l.Host, &l.Value, &l.Item, &l.Program, &l.Dest, &l.Port}
	if err == nil {
		err = json.Unmarshal(b, &parts)
	}
	if err != nil || l.Rule == "" {
		return l, invalid("ids", "unknown entry")
	}
	return l, nil
}

// ForgetLearned removes entries. The next time one of them is seen it is new, also while its host still learns. It returns how many there were.
func (s *Store) ForgetLearned(ctx context.Context, orgID string, ids []string, a Actor) (int, error) {
	if len(ids) == 0 || len(ids) > MaxBulk {
		return 0, invalid("ids", "between 1 and %d entries", MaxBulk)
	}
	keys := make([]learnedID, len(ids))
	for i, id := range ids {
		var err error
		if keys[i], err = parseLearnedID(id); err != nil {
			return 0, err
		}
	}
	slices.SortFunc(keys, func(a, b learnedID) int { return strings.Compare(a.String(), b.String()) })
	now, removed := s.clock(), 0
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		removed = 0
		b := &pgx.Batch{}
		for _, k := range keys {
			details := map[string]any{"rule_id": k.Rule, "host_id": k.Host}
			name := orDefault(k.Item, k.Value)
			if k.Rule == RuleNewPort {
				tag, err := tx.Exec(ctx, `UPDATE security_ports SET state = 'removed' WHERE org_id = $1 AND host_id = $2 AND protocol = $3 AND port = $4 AND program = $5
					AND state IN ('learned', 'reported')`, orgID, k.Host, k.Dest, k.Port, k.Program)
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 {
					continue
				}
				name = knownPort{protocol: k.Dest, port: k.Port}.label(k.Program)
				lookAgain(b, orgID, k.Host)
			} else if k.Rule == RuleOutbound {
				tag, err := tx.Exec(ctx, `DELETE FROM security_outbound_seen WHERE org_id = $1 AND host_id = $2 AND program = $3 AND destination = $4 AND port = $5`,
					orgID, k.Host, k.Program, k.Dest, k.Port)
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 {
					continue
				}
				protocol, dest := splitStored(k.Dest)
				name = fmt.Sprintf("%s to %s:%s", k.Program, dest, portText(protocol, k.Port))
			} else {
				// The value first, as the engine writes them. Later than the last time it was seen, whatever the clock of the host says.
				var last time.Time
				if err := tx.QueryRow(ctx, `SELECT last_seen FROM security_baselines WHERE org_id = $1 AND rule_id = $2 AND host_id = $3 AND value = $4 FOR UPDATE`,
					orgID, k.Rule, k.Host, k.Value).Scan(&last); err != nil {
					if mapErr(err) == ErrNotFound {
						continue
					}
					return err
				}
				if _, err := tx.Exec(ctx, `UPDATE security_learned_items SET forgotten_at = greatest($6, last_seen + interval '1 microsecond')
					WHERE org_id = $1 AND rule_id = $2 AND host_id = $3 AND value = $4 AND item = $5`, orgID, k.Rule, k.Host, k.Value, k.Item, now); err != nil {
					return err
				}
				// The value stays known while somebody else stands behind it.
				if _, err := tx.Exec(ctx, `UPDATE security_baselines b SET forgotten_at = greatest($5, last_seen + interval '1 microsecond')
					WHERE org_id = $1 AND rule_id = $2 AND host_id = $3 AND value = $4 AND NOT EXISTS (SELECT 1 FROM security_learned_items i
						WHERE i.org_id = b.org_id AND i.rule_id = b.rule_id AND i.host_id = b.host_id AND i.value = b.value
						AND (i.forgotten_at IS NULL OR i.last_seen >= i.forgotten_at))`, orgID, k.Rule, k.Host, k.Value, now); err != nil {
					return err
				}
			}
			removed++
			audit(b, orgID, a, "security.learned.remove", "security_learned", Clean(name, 500), details)
		}
		return tx.SendBatch(ctx, b).Close()
	})
	return removed, err
}

// ---- status ----

// LearningRule is how far a rule that learns is.
type LearningRule struct {
	RuleID   string
	Title    string
	Severity string // in strict mode the one chosen for it
	Days     int
	// ExpectedKind is set for a rule that has expected entries and a strict mode.
	ExpectedKind string
	Strict       bool
	// Reports is false while nothing of the rule can be reported whatever it sees: alerts for the outbound allowlist are off.
	Reports bool
	// Learning and Learned count hosts. NextUntil and LastUntil are when the first and the last of those that learn is done.
	Learning, Learned    int
	NextUntil, LastUntil *time.Time
}

// LearningHost is how far a host is.
type LearningHost struct {
	HostID, HostName string
	Rules            []HostRule
}

// HostRule is one rule on one host.
type HostRule struct {
	RuleID string
	Since  time.Time
	Until  time.Time
	// Ended: a person ended it before its time.
	Ended bool
}

// Learning is what a person needs to know while openlog is still silent about some things.
type Learning struct {
	Rules []LearningRule
	// Hosts are those with a learning rule that they have something to learn for, by name.
	Hosts []LearningHost
	// Immediate are the rules that report from the first moment.
	Immediate []RuleView
	// WithoutLog are hosts with an agent that reported within a day and have sent no system log: no rule over the log can see anything there.
	WithoutLog []LearningHost
}

// learningHostsMax bounds the hosts of one answer.
const learningHostsMax = 2000

// Learning returns the state of all rules that learn. hostID limits it to one host ("" = all).
func (s *Store) Learning(ctx context.Context, orgID, hostID string) (*Learning, error) {
	out := &Learning{Rules: []LearningRule{}, Hosts: []LearningHost{}, Immediate: []RuleView{}, WithoutLog: []LearningHost{}}
	all, err := s.ListRules(ctx, orgID)
	if err != nil {
		return nil, err
	}
	policy, err := s.outboundPolicy(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for _, v := range all {
		r := v.Rule
		switch {
		case r == nil || !v.Enabled:
		case r.Learn != nil || learnsFromSensor(r.ID):
			x := LearningRule{RuleID: v.ID, Title: r.Title, Severity: r.Severity, Days: int(OutboundLearning / (24 * time.Hour)), Strict: v.StrictSince != nil, Reports: true}
			if r.Learn != nil {
				x.Days = r.Learn.Days
			} else if r.ID == RuleOutbound {
				x.Reports = policy.alerts
			} else if r.ID == RuleNewProgram {
				x.Days = int(programLearning / (24 * time.Hour))
			}
			if r.Expected != nil {
				x.ExpectedKind = r.Expected.Kind
			}
			if x.Strict {
				x.Severity = orDefault(v.StrictSeverity, x.Severity)
			}
			out.Rules = append(out.Rules, x)
		default:
			out.Immediate = append(out.Immediate, v)
		}
	}
	slices.SortStableFunc(out.Immediate, func(a, b RuleView) int { return severityRank(a.Rule.Severity) - severityRank(b.Rule.Severity) })

	ruleSince, hosts := map[string]time.Time{}, map[string]*LearningHost{}
	logSince, programSince := map[string]time.Time{}, map[string]time.Time{}
	rows, err := s.pool.Query(ctx, `SELECT x.rule_id, x.host_id, coalesce(h.host_name, ''), x.since FROM security_learning x`+hostNameJoin+`
		WHERE x.org_id = $1 AND (x.host_id = '' OR $2 = '' OR x.host_id = $2)`, orgID, hostID)
	if err != nil {
		return nil, err
	}
	var (
		rule, host, name string
		since            time.Time
	)
	if _, err := pgx.ForEachRow(rows, []any{&rule, &host, &name, &since}, func() error {
		if host == "" {
			ruleSince[rule] = since
			return nil
		}
		switch rule {
		case "":
			logSince[host] = since
		case RuleNewProgram:
			programSince[host] = since
		default:
			return nil
		}
		hosts[host] = &LearningHost{HostID: host, HostName: name}
		return nil
	}); err != nil {
		return nil, err
	}
	sensorSince := map[string]time.Time{}
	rows, err = s.pool.Query(ctx, `SELECT x.host_id, coalesce(nullif(x.host_name, ''), h.host_name, ''), x.learning_since FROM security_sensors x`+hostNameJoin+`
		WHERE x.org_id = $1 AND x.learning_since IS NOT NULL AND ($2 = '' OR x.host_id = $2)`, orgID, hostID)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&host, &name, &since}, func() error {
		sensorSince[host] = since
		if hosts[host] == nil {
			hosts[host] = &LearningHost{HostID: host, HostName: name}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	portSince := map[string]time.Time{}
	rows, err = s.pool.Query(ctx, `SELECT x.host_id, coalesce(h.host_name, ''), x.learning_since FROM security_port_hosts x`+hostNameJoin+`
		WHERE x.org_id = $1 AND ($2 = '' OR x.host_id = $2)`, orgID, hostID)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&host, &name, &since}, func() error {
		portSince[host] = since
		if hosts[host] == nil {
			hosts[host] = &LearningHost{HostID: host, HostName: name}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	now := s.clock()
	for i := range out.Rules {
		x := &out.Rules[i]
		begun := logSince
		switch x.RuleID {
		case RuleOutbound:
			begun = sensorSince
		case RuleNewPort:
			begun = portSince
		case RuleNewProgram:
			begun = programSince
		}
		for _, id := range sortedKeys(begun) {
			at := begun[id]
			if !learnsFromSensor(x.RuleID) {
				on, ok := ruleSince[x.RuleID]
				if !ok {
					continue // not evaluated yet
				}
				at = later(at, on)
			}
			until, ended := policy.ends.until(x.RuleID, id, at, time.Duration(x.Days)*24*time.Hour)
			hosts[id].Rules = append(hosts[id].Rules, HostRule{RuleID: x.RuleID, Since: at, Until: until, Ended: ended})
			if !until.After(now) {
				x.Learned++
				continue
			}
			x.Learning++
			if x.NextUntil == nil || until.Before(*x.NextUntil) {
				x.NextUntil = ptr(until)
			}
			if x.LastUntil == nil || until.After(*x.LastUntil) {
				x.LastUntil = ptr(until)
			}
		}
	}
	for _, h := range hosts {
		if len(h.Rules) > 0 {
			out.Hosts = append(out.Hosts, *h)
		}
	}
	sortHosts(out.Hosts)
	out.Hosts = out.Hosts[:min(len(out.Hosts), learningHostsMax)]

	rows, err = s.pool.Query(ctx, `SELECT x.host_id, x.host_name FROM agent_hosts x WHERE x.org_id = $1 AND ($2 = '' OR x.host_id = $2) AND x.last_sync_at > $3 AND x.agent_os IN ('', 'linux')
		AND NOT EXISTS (SELECT 1 FROM security_learning l WHERE l.org_id = x.org_id AND l.rule_id = '' AND l.host_id = x.host_id) LIMIT $4`, orgID, hostID, now.Add(-24*time.Hour), learningHostsMax)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&host, &name}, func() error {
		out.WithoutLog = append(out.WithoutLog, LearningHost{HostID: host, HostName: name})
		return nil
	}); err != nil {
		return nil, err
	}
	sortHosts(out.WithoutLog)
	return out, nil
}

func sortHosts(l []LearningHost) {
	slices.SortFunc(l, func(a, b LearningHost) int {
		return strings.Compare(strings.ToLower(orDefault(a.HostName, a.HostID))+"\x00"+a.HostID, strings.ToLower(orDefault(b.HostName, b.HostID))+"\x00"+b.HostID)
	})
}

// EndLearning ends the learning of a rule ("" = all) on a host ("" = all) now. What has been seen until now is known; everything else is new.
func (s *Store) EndLearning(ctx context.Context, orgID, rule, host string, a Actor) error {
	if rule != "" {
		list, err := s.ListRules(ctx, orgID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(list, func(v RuleView) bool {
			return v.ID == rule && v.Rule != nil && (v.Rule.Learn != nil || learnsFromSensor(rule))
		}) {
			return invalid("rule_id", "no rule with this id learns")
		}
	}
	if host != "" {
		var known bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_learning WHERE org_id = $1 AND host_id = $2)
			OR EXISTS (SELECT 1 FROM security_sensors WHERE org_id = $1 AND host_id = $2) OR EXISTS (SELECT 1 FROM agent_hosts WHERE org_id = $1 AND host_id = $2)`,
			orgID, host).Scan(&known); err != nil {
			return err
		}
		if !known {
			return ErrNotFound
		}
	}
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO security_learning_ends (org_id, rule_id, host_id, ended_at, ended_by) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
		orgID, rule, host, s.clock(), nullID(a.UserID))
	audit(b, orgID, a, "security.learning.end", "security_rule", orDefault(rule, "*"), map[string]any{"rule_id": rule, "host_id": host})
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// SetRuleStrict switches the strict mode of a built-in rule. severity "" = the rule's own.
func (s *Store) SetRuleStrict(ctx context.Context, orgID, rule string, strict bool, severity string, a Actor) error {
	rules, err := expectedRules()
	if err != nil {
		return err
	}
	if rules[rule] == nil {
		return invalid("rule", "this rule has no strict mode")
	}
	if severity != "" && !ValidSeverity(severity) {
		return invalid("severity", "must be one of %s", strings.Join(Severities, ", "))
	}
	if !strict {
		severity = ""
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_rules (org_id, rule_id, strict_since, strict_severity, created_by, updated_by, created_at, updated_at)
			VALUES ($1, $2, CASE WHEN $3 THEN $5::timestamptz END, $4, $6, $6, $5, $5) ON CONFLICT (org_id, rule_id) DO UPDATE SET
			strict_since = CASE WHEN $3 THEN coalesce(security_rules.strict_since, $5) END, strict_severity = $4, updated_by = $6, updated_at = $5`,
			orgID, rule, strict, severity, now, nullID(a.UserID))
		audit(b, orgID, a, "security.rule.strict", "security_rule", rule, map[string]any{"strict": strict, "severity": severity})
		return tx.SendBatch(ctx, b).Close()
	})
}

// LearningNote says in a message which rules do not report everything yet, "" = none. Nobody should take that silence for an answer.
func (s *Store) LearningNote(ctx context.Context, orgID, zone string, lang notify.Lang) (string, error) {
	l, err := s.Learning(ctx, orgID, "")
	if err != nil {
		return "", err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc, zone = time.UTC, "UTC"
	}
	var (
		names []string
		hosts int
		last  time.Time
	)
	for _, r := range l.Rules {
		if r.Learning > 0 && !r.Strict && r.Reports {
			names = append(names, ruleTitle(lang, r.RuleID, r.Title))
			hosts, last = max(hosts, r.Learning), later(last, *r.LastUntil)
		}
	}
	if len(names) == 0 {
		return "", nil
	}
	return lang.F("Still learning until %s (%s), on up to %d hosts: %s. These rules report nothing new before that; all others report at once.", last.In(loc).Format("2006-01-02 15:04"), zone, hosts,
		strings.Join(names, ", ")), nil
}

// noteHosts records since when hosts send their system log, for those the rules have not asked about yet: a person wants to see that a host learns, and
// until when, before the first login there.
func (e *Engine) noteHosts(ctx context.Context, st *stream, now time.Time) error {
	rows, err := e.store.pool.Query(ctx, `SELECT x.host_id FROM agent_hosts x WHERE x.org_id = $1 AND x.last_sync_at > $2
		AND NOT EXISTS (SELECT 1 FROM security_learning l WHERE l.org_id = x.org_id AND l.rule_id = '' AND l.host_id = x.host_id) ORDER BY x.host_id LIMIT 1000`, st.OrgID, now.Add(-24*time.Hour))
	if err != nil {
		return err
	}
	hosts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(hosts) == 0 {
		return err
	}
	// Most hosts without a log never send one. The long query is for those that do.
	recent, err := e.logs.FirstSeen(ctx, st.TenantID, hosts, now.Add(-recentHorizon))
	if err != nil || len(recent) == 0 {
		return err
	}
	first, err := e.logs.FirstSeen(ctx, st.TenantID, sortedKeys(recent), now.Add(-maxLogAge))
	if err != nil {
		return err
	}
	return e.store.saveHostLearning(ctx, st.OrgID, first)
}

// seenDestination is the scope and the address of a destination as security_outbound_seen has it.
func seenDestination(dest string) (string, netip.Addr) {
	if dest == ScopeInternal {
		return ScopeInternal, netip.Addr{}
	}
	if p, err := netip.ParsePrefix(dest); err == nil {
		return ScopeExternal, p.Addr()
	}
	ip, _ := netip.ParseAddr(dest)
	return ScopeExternal, ip
}

// TestNote is the language of a channel's messages, and what a test message says to one that findings go to: the rules that do not report everything yet.
func (s *Store) TestNote(ctx context.Context, orgID, channelID string) (notify.Lang, string, error) {
	route, err := s.loadRouting(ctx, orgID)
	if err != nil {
		return "", "", err
	}
	lang, now := route.lang(channelID), s.clock()
	to := slices.Concat(route.channels(alert.TypeSecurityFinding, alert.SeverityWarning, map[string]string{"security.severity": SeverityHigh}, now),
		route.channels(alert.TypeSecurityDigest, alert.SeverityInfo, map[string]string{}, now))
	if !slices.ContainsFunc(to, func(c alert.ChannelRef) bool { return c.ID == channelID }) {
		return lang, "", nil
	}
	set, err := s.Settings(ctx, orgID)
	if err != nil {
		return lang, "", err
	}
	note, err := s.LearningNote(ctx, orgID, set.DigestTimezone, lang)
	return lang, note, err
}
