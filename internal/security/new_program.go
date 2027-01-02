package security

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// The first time a person runs a program on a host (docs/contracts/security-sensor.md §6, D-193). What is known stands in security_baselines like what the rules over the log
// learned, so that the learning page shows it and a person can remove it there. Since when a host learns stands in security_learning, with the rule and the host.

// RuleNewProgram learns from the programs the security sensor sees.
const RuleNewProgram = builtinPrefix + "sensor-new-program"

const (
	// programLearning is twice as long as that of the others: many things are done only every other week.
	programLearning = 14 * 24 * time.Hour
	// maxPersonPrograms bounds what is remembered of a person on a host. Who runs more different programs than this is told apart by nothing, and not reported any more.
	maxPersonPrograms = 500
	// programRefresh is how old the last time a program was seen may be before it is written again.
	programRefresh = time.Hour

	anyProgram = "any program"
)

// learnsFromSensor reports whether a rule learns from something else than the log.
func learnsFromSensor(rule string) bool {
	return rule == RuleOutbound || rule == RuleNewPort || rule == RuleNewProgram
}

// temporaryDirs hold programs with names made up for one run. openlog.sensor-temp-program reports them.
var temporaryDirs = []string{"/tmp/", "/var/tmp/", "/dev/shm/", "/run/"}

// generated are parts of names that differ from one build to the next: UUIDs, hashes, and the directories of Nix.
var generated = regexp.MustCompile(`[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}|[0-9a-f]{12,}|(^/nix/store/)[0-9a-z]{32}`)

// personProgram is who ran what, as it is remembered; "" = not a program that somebody in a login session started on the host. The program is without the numbers in its path
// (stableProgram), so an update of its package changes nothing.
func personProgram(p *sensorevent.Process) string {
	if p.StartedBy != sensorevent.StartedByPerson || p.LoginUser == "" || p.Container || !strings.HasPrefix(p.Program, "/") || sensorevent.CI(p.LoginUser) != "" ||
		slices.ContainsFunc(temporaryDirs, func(d string) bool { return strings.HasPrefix(p.Program, d) }) {
		return ""
	}
	return Clean(personPrefix(p.LoginUser)+stableProgram(generated.ReplaceAllString(p.Program, "${1}#")), 500)
}

func personPrefix(user string) string { return user + ": " }

// programsSeen is what one page of events says about the programs of people.
type programsSeen struct {
	// fresh are the events with a program that is new; known those with one that is not.
	fresh, known map[string]bool
	updates      map[baselineKey]baseline
}

func (p *programsSeen) field(event string) string {
	switch {
	case p.fresh[event]:
		return "true"
	case p.known[event]:
		return "false"
	}
	return ""
}

// newPrograms decides for every program a person started whether they ran it on that host before.
func (s *sensorRun) newPrograms(ctx context.Context, rows []SensorRow) (*programsSeen, error) {
	out := &programsSeen{fresh: map[string]bool{}, known: map[string]bool{}, updates: map[baselineKey]baseline{}}
	if !slices.ContainsFunc(s.rules, func(r *Rule) bool { return r.ID == RuleNewProgram }) {
		return out, nil // and it learns anew when it is switched on
	}
	type run struct {
		row   *SensorRow
		user  string
		value string
	}
	var (
		runs  []run
		hosts []string
		keys  []baselineKey
		began = map[string]time.Time{}
	)
	begin := func(r *SensorRow) {
		if at, ok := began[r.HostID]; !ok || r.At.Before(at) {
			began[r.HostID] = r.At
		}
	}
	for i := range rows {
		r := &rows[i]
		switch r.Kind {
		case sensorevent.KindStatus:
			var st sensorevent.Status
			if json.Unmarshal([]byte(r.Detail), &st) == nil && st.Sessions {
				begin(r)
			}
		case sensorevent.KindProcess:
			var p sensorevent.Process
			if json.Unmarshal([]byte(r.Detail), &p) != nil {
				continue
			}
			if v := personProgram(&p); v != "" {
				begin(r) // the event can be here before the status that announces it
				runs, hosts = append(runs, run{r, p.LoginUser, v}), append(hosts, r.HostID)
				keys = append(keys, baselineKey{RuleNewProgram, r.HostID, v}, baselineKey{RuleNewProgram, r.HostID, personPrefix(p.LoginUser) + anyProgram})
			}
		}
	}
	if len(began) > 0 {
		if err := s.e.store.beginProgramLearning(ctx, s.st.OrgID, began); err != nil {
			return nil, err
		}
	}
	if len(runs) == 0 {
		return out, nil
	}
	since, err := s.e.store.programLearningSince(ctx, s.st.OrgID, hosts)
	if err != nil {
		return nil, err
	}
	known, err := s.e.store.baselines(ctx, s.st.OrgID, keys)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{} // of the people with something new
	slices.SortStableFunc(runs, func(a, b run) int { return a.row.At.Compare(b.row.At) })
	for _, x := range runs {
		at, id := x.row.At, x.row.EventID
		if b, ok := known[baselineKey{RuleNewProgram, x.row.HostID, personPrefix(x.user) + anyProgram}]; ok && !b.forgottenAt(at) {
			out.known[id] = true
			continue
		}
		k := baselineKey{RuleNewProgram, x.row.HostID, x.value}
		b, had := known[k]
		removed := had && b.forgottenAt(at)
		if had && !removed {
			// Events are read more than once. The one that was reported stays the one that was new.
			if b.reported && !at.After(b.first) {
				out.fresh[id] = true
				continue
			}
			out.known[id] = true
			if at.Sub(b.last) >= programRefresh || at.Before(b.first) {
				b = b.seen(true, at, false)
				known[k], out.updates[k] = b, b
			}
			continue
		}
		who := x.row.HostID + "\x00" + x.user
		if _, ok := counts[who]; !ok {
			if counts[who], err = s.e.store.personPrograms(ctx, s.st.OrgID, x.row.HostID, x.user); err != nil {
				return nil, err
			}
		}
		until, _ := s.outbound.ends.until(RuleNewProgram, x.row.HostID, since[x.row.HostID], programLearning)
		fresh := removed || !at.Before(until)
		if !had {
			counts[who]++
		}
		if counts[who] > maxPersonPrograms {
			k.value = personPrefix(x.user) + anyProgram
			b, had = known[k]
		}
		b = b.seen(had, at, fresh)
		known[k], out.updates[k] = b, b
		out.fresh[id], out.known[id] = fresh, !fresh
	}
	return out, nil
}

// beginProgramLearning notes since when hosts say who started a program.
func (s *Store) beginProgramLearning(ctx context.Context, orgID string, since map[string]time.Time) error {
	hosts := sortedKeys(since)
	times := make([]time.Time, len(hosts))
	for i, h := range hosts {
		times[i] = since[h]
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO security_learning (org_id, rule_id, host_id, since) SELECT $1, $2, n.host, n.since FROM unnest($3::text[], $4::timestamptz[]) n(host, since)
		WHERE NOT EXISTS (SELECT 1 FROM security_learning x WHERE x.org_id = $1 AND x.rule_id = $2 AND x.host_id = n.host) ON CONFLICT DO NOTHING`, orgID, RuleNewProgram, hosts, times)
	return err
}

func (s *Store) programLearningSince(ctx context.Context, orgID string, hosts []string) (map[string]time.Time, error) {
	return s.learning(ctx, `SELECT host_id, since FROM security_learning WHERE org_id = $1 AND rule_id = '`+RuleNewProgram+`' AND host_id = ANY($2)`, orgID, hosts)
}

// personPrograms counts what is remembered of a person on a host.
func (s *Store) personPrograms(ctx context.Context, orgID, host, user string) (n int, err error) {
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM security_baselines WHERE org_id = $1 AND rule_id = $2 AND host_id = $3 AND starts_with(value, $4)`,
		orgID, RuleNewProgram, host, personPrefix(user)).Scan(&n)
	return n, err
}
