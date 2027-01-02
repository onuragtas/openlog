//go:build integration

package security

import (
	"testing"
	"time"
)

// What counts as fixed (docs/contracts/security.md §17): openlog looked and the problem was gone. A person's word and a scan that works again do not.
func TestFixTimes(t *testing.T) {
	e := newEnv(t)
	const day = 24 * time.Hour
	start := e.clock()
	at := func(days int) { e.advance(start.Add(-time.Duration(days) * day).Sub(e.clock())) }
	scope := []string{"image:shop"}
	f := func(rules ...string) (out []Observation) {
		for _, r := range rules {
			out = append(out, finding(r, "shop", scope[0]))
		}
		return out
	}
	id := func(rule string) string {
		t.Helper()
		l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule})
		e.must(err)
		if len(l) != 1 {
			t.Fatalf("%s: %d findings", rule, len(l))
		}
		return l[0].ID
	}
	resolve := func(rule string) {
		t.Helper()
		changed, err := e.s.SetStatus(e.ctx, e.org, []string{id(rule)}, StatusResolved, "", e.actor)
		e.must(err)
		if len(changed) != 1 {
			t.Fatalf("%s was not resolved", rule)
		}
	}

	at(60)
	e.run("1", RunComplete, scope, f("old")...)
	at(50)
	e.run("2", RunComplete, scope)
	at(20)
	e.run("3", RunComplete, scope, f("day", "late", "again", "word", "risk", "stays")...)
	_, err := e.s.CreateException(e.ctx, e.org, id("risk"), "known", e.user, start.Add(30*day), e.actor)
	e.must(err)
	at(19)
	e.run("4", RunComplete, scope, f("late", "again", "word", "risk", "stays")...) // day: 1 day
	resolve("again")
	resolve("word") // never looked at again below, so it stays a person's word
	at(18)
	e.run("5", RunFailed, scope, f("late", "again", "risk", "stays")...) // again is open again
	at(16)
	e.run("6", RunComplete, scope, f("late", "risk", "stays")...) // again: 2 days from the last opening; the failed scan works again
	at(10)
	e.run("7", RunComplete, scope, f("risk", "stays")...) // late: 10 days, and the target is 7
	e.observe(e.event("login", "1", SeverityCritical))
	at(9)
	resolve("openlog.test")
	at(0)

	rows, all, err := e.s.FixTimes(e.ctx, e.org, start.Add(-30*day))
	e.must(err)
	check := func(name string, x FixTimes, opened, closed, fixed, target, inTime, handled, open, overdue int, median, handledMedian time.Duration) {
		t.Helper()
		got := [...]int{x.Opened, x.Closed, x.Fixed, x.WithTarget, x.InTime, x.Handled, x.Open, x.Overdue}
		if want := [...]int{opened, closed, fixed, target, inTime, handled, open, overdue}; got != want {
			t.Errorf("%s: opened, closed, fixed, with target, in time, handled, open, overdue: %v, want %v", name, got, want)
		}
		for what, m := range map[string][2]time.Duration{"fixed": {value(x.FixedMedian), median}, "handled": {value(x.HandledMedian), handledMedian}} {
			if m[0] != m[1] {
				t.Errorf("%s: median of %s %v, want %v", name, what, m[0], m[1])
			}
		}
	}
	if len(rows) != 5 || rows[0].Severity != SeverityCritical || rows[1].FixDays != 7 || rows[4].FixDays != 0 {
		t.Fatalf("%+v", rows)
	}
	check("critical", rows[0], 1, 1, 0, 0, 0, 1, 0, 0, -1, day)
	check("high", rows[1], 6, 4, 3, 3, 2, 1, 1, 1, 2*day, day)
	check("medium", rows[2], 1, 1, 0, 0, 0, 0, 0, 0, -1, -1) // the scan that failed
	check("all", all, 8, 6, 3, 3, 2, 2, 1, 1, 2*day, day)

	if _, all, err = e.s.FixTimes(e.ctx, e.org, start.Add(-90*day)); err != nil || all.Fixed != 4 || value(all.FixedMedian) != 6*day {
		t.Errorf("90 days: %+v %v", all, err)
	}

	r, err := e.s.Report(e.ctx, e.org, start.Add(-30*day))
	e.must(err)
	if r.Summary.Overdue != 1 || len(r.Worst) != 1 || len(r.Overdue) != 1 || r.Overdue[0].RuleID != "stays" || r.ExceptionsN != 1 || r.Exceptions[0].OwnerEmail != e.actor.Email {
		t.Errorf("%+v", r)
	}

	// Another organization sees none of it.
	if _, all, err = newEnv(t).fixTimes(); err != nil || all != (FixTimes{}) {
		t.Errorf("another organization: %+v %v", all, err)
	}
}

func (e *env) fixTimes() ([]FixTimes, FixTimes, error) {
	return e.s.FixTimes(e.ctx, e.org, e.clock().Add(-365*24*time.Hour))
}

func value(d *time.Duration) time.Duration {
	if d == nil {
		return -1
	}
	return *d
}

// A report shows the worst attack first, and leaves out those of before the period.
func TestReportAttacks(t *testing.T) {
	e := newEnv(t)
	put := func(severity, status string, age time.Duration) {
		e.exec(`INSERT INTO security_attacks (org_id, status, severity, base_severity, first_seen_at, last_seen_at, created_at, updated_at) VALUES ($1, $2, $3, $3, $4, $4, $4, $4)`,
			e.org, status, severity, e.clock().Add(-age))
	}
	put(SeverityMedium, StatusOpen, time.Hour)
	put(SeverityCritical, StatusResolved, 48*time.Hour)
	put(SeverityCritical, StatusOpen, 60*24*time.Hour)
	n, list, err := e.s.attacksSince(e.ctx, e.org, e.clock().Add(-30*24*time.Hour), 10)
	e.must(err)
	if n.Total != 2 || n.Open != 1 || n.BySeverity[SeverityCritical] != 1 || len(list) != 2 || list[0].Severity != SeverityCritical {
		t.Errorf("%+v %+v", n, list)
	}
}
