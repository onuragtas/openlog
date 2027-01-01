//go:build integration

package security

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/store/postgres"
)

// From the failed attempt the API records to the finding and its notification, with the real stores on both sides.
func TestSignInFindings(t *testing.T) {
	// Failures are counted by the clock's hours, and an attack does not wait for the next one: the same must be found when it goes across the hour.
	for minute, again := range map[int]string{10: "2", 57: "3"} {
		t.Run(fmt.Sprintf("minute %d", minute), func(t *testing.T) { testSignInFindings(t, minute, again) })
	}
}

// again is how often the account is reported for failures at the end: once for each hour of the clock that had them.
func testSignInFindings(t *testing.T, minute int, again string) {
	e := newEnv(t)
	e.now = e.now.Truncate(time.Hour).Add(time.Duration(minute) * time.Minute)
	e.useChannels(e.channel("slack"))
	st := postgres.NewStore(e.s.pool)
	en := NewEngine(e.s, nil, EngineOptions{Instance: uuid.NewString(), Log: quiet(), Now: e.clock})
	tick := func() {
		t.Helper()
		e.advance(time.Minute)
		_, err := en.RunSensorOnce(e.ctx)
		e.must(err)
		if n := e.count(`SELECT count(*) FROM security_sensor_streams WHERE org_id = $1 AND last_error <> ''`, e.org); n != 0 {
			t.Fatal("the evaluation failed")
		}
	}
	fail := func(user string, n int, source string, code bool) {
		t.Helper()
		for range n {
			e.must(st.AddSignInFailure(e.ctx, user, source, code, e.clock()))
		}
	}
	rules := func() string {
		t.Helper()
		rows, err := e.s.pool.Query(e.ctx, `SELECT rule_id || ' ' || subject_type || ' ' || occurrences || ' ' || status FROM security_findings WHERE org_id = $1 ORDER BY rule_id`, e.org)
		e.must(err)
		defer rows.Close()
		var out []string
		for rows.Next() {
			var s string
			e.must(rows.Scan(&s))
			out = append(out, strings.TrimPrefix(s, "openlog."))
		}
		return strings.Join(out, ", ")
	}

	// A few mistakes are nothing.
	fail(e.user, 9, "203.0.113.7", false)
	tick()
	if got := rules(); got != "" {
		t.Fatalf("after nine failures: %s", got)
	}
	fail(e.user, 1, "203.0.113.8", false)
	tick()
	tick() // reading the same numbers again changes nothing
	if got := rules(); got != "signin-failures account 1 open" {
		t.Fatalf("after ten failures: %s", got)
	}
	f := e.only()
	if f.Subject.ID != e.user || f.Subject.Name != e.actor.Email || !strings.Contains(f.Evidence[0].Text, "10 failed sign-ins") {
		t.Errorf("%+v", f)
	}

	// From a known place a success says nothing. From a new one after all this it is sent at once.
	e.must(st.RecordSignIn(e.ctx, e.user, nil, "192.0.2.1", true, e.clock()))
	tick()
	if n := e.sent("finding"); n != 0 {
		t.Errorf("%d notifications for a sign-in from a known place", n)
	}
	e.must(st.RecordSignIn(e.ctx, e.user, nil, "203.0.113.7", false, e.clock()))
	tick()
	tick()
	if got := rules(); got != "signin-after-failures account 1 open, signin-failures account 1 open" {
		t.Errorf("after the sign-in: %s", got)
	}
	e.advance(noticeHold)
	e.tell()
	if n := e.sent("finding"); n != 1 {
		t.Errorf("%d notifications", n)
	}

	// The right password with a wrong code.
	fail(e.user, 5, "203.0.113.9", true)
	tick()
	if got := rules(); !strings.Contains(got, "signin-code-failures account 1 open") {
		t.Errorf("after wrong codes: %s", got)
	}

	// One address, many accounts. Accounts of other organizations do not count, and their organization sees its own only.
	other := newEnv(t)
	for i := range 6 {
		var id string
		e.must(e.s.pool.QueryRow(e.ctx, `INSERT INTO users (email, name, password_hash) VALUES ($1, 'x', 'x') RETURNING id::text`, fmt.Sprintf("m%d-%s@example.com", i, uuid.NewString())).Scan(&id))
		org := e.org
		if i >= 4 {
			org = other.org
		}
		e.exec(`INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, 'viewer')`, org, id)
		fail(id, 1, "198.51.100.4", false)
	}
	tick()
	if got := rules(); strings.Contains(got, "many-accounts") {
		t.Errorf("four accounts of this organization are reported: %s", got)
	}
	fail(e.user, 1, "198.51.100.4", false)
	tick()
	if got := rules(); !strings.Contains(got, "signin-many-accounts address 1 open") {
		t.Errorf("five accounts are not: %s", got)
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, other.org); n != 0 {
		t.Errorf("the other organization got %d findings", n)
	}

	// The next hour of the same attack is the same finding.
	e.advance(61 * time.Minute)
	fail(e.user, 10, "203.0.113.7", false)
	tick()
	if got := rules(); !strings.Contains(got, "signin-failures account "+again+" open") {
		t.Errorf("an hour later: %s", got)
	}
}
