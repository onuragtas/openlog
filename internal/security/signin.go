package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Attacks on the sign-in of openlog itself (docs/contracts/security.md §4, D-169). The API counts failed sign-ins in sign_in_failures; an
// organization sees those of its members. They are read from there and not from the audit log, whose entries about them are limited.
const (
	signInFailuresHour  = 10 // of one account in an hour
	signInFailuresDay   = 20 // or in a day, which is what is left of a slow attack after the limits
	signInCodeFailures  = 5
	signInSprayAccounts = 5
	maxSignInRows       = 500
)

// Subjects of these findings.
const (
	SubjectAccount = "account" // ID is the user id, Name the e-mail address
	SubjectAddress = "address"
)

// signInEvent is one thing to report about a sign-in.
type signInEvent struct {
	state   string
	subject Subject
	source  string
	at      time.Time
	key     string
	text    string
}

func (s *sensorRun) signIns(ctx context.Context) error {
	found, err := s.e.store.signInEvents(ctx, s.st.OrgID, s.now)
	if err != nil {
		return err
	}
	var obs []Observation
	for _, f := range found {
		e := Event{At: f.at, Category: CategorySignIn, Fields: map[string]string{"State": f.state, "Source": f.source},
			context: map[string]string{CtxRemoteAddress: f.source},
			key:     hashKey(f.state, f.subject.ID, f.source, f.key)}
		for _, o := range s.match(&e, f.text) {
			o.Subject = f.subject
			obs = append(obs, o)
		}
	}
	return s.observe(ctx, obs)
}

func (s *Store) signInEvents(ctx context.Context, orgID string, now time.Time) ([]signInEvent, error) {
	hour, day := now.Add(-time.Hour), now.Add(-24*time.Hour)
	stamp := func(t time.Time) string { return t.UTC().Truncate(time.Hour).Format(time.RFC3339) }
	var out []signInEvent

	rows, err := s.pool.Query(ctx, `SELECT u.id::text, u.email, coalesce(sum(f.failures) FILTER (WHERE f.last_at > $2), 0), sum(f.failures), count(DISTINCT f.source),
			coalesce(sum(f.code_failures) FILTER (WHERE f.last_at > $2), 0), max(f.last_at), (array_agg(f.source ORDER BY f.failures DESC) FILTER (WHERE f.source <> ''))[1:3]
		FROM sign_in_failures f JOIN memberships m ON m.user_id = f.user_id AND m.org_id = $1 JOIN users u ON u.id = f.user_id
		WHERE f.last_at > $3 AND f.failures > 0 GROUP BY u.id
		HAVING max(f.last_at) > $2 AND (coalesce(sum(f.failures) FILTER (WHERE f.last_at > $2), 0) >= $4 OR sum(f.failures) >= $5
			OR coalesce(sum(f.code_failures) FILTER (WHERE f.last_at > $2), 0) >= $6)
		ORDER BY u.id LIMIT $7`, orgID, hour, day, signInFailuresHour, signInFailuresDay, signInCodeFailures, maxSignInRows)
	if err != nil {
		return nil, err
	}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		var (
			id, email                       string
			inHour, inDay, addresses, codes int
			last                            time.Time
			top                             []string
		)
		if err := r.Scan(&id, &email, &inHour, &inDay, &addresses, &codes, &last, &top); err != nil {
			return struct{}{}, err
		}
		who := Subject{Type: SubjectAccount, ID: id, Name: email}
		if inHour >= signInFailuresHour || inDay >= signInFailuresDay {
			out = append(out, signInEvent{state: SignInFailures, subject: who, at: last, key: stamp(last),
				text: fmt.Sprintf("%d failed sign-ins within an hour and %d within a day, from %d addresses, most from %s", inHour, inDay, addresses, orDefault(strings.Join(top, ", "), "unknown"))})
		}
		if codes >= signInCodeFailures {
			out = append(out, signInEvent{state: SignInCodeFailures, subject: who, at: last, key: stamp(last),
				text: fmt.Sprintf("the password was right and the second factor wrong %d times within an hour", codes)})
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}

	rows, err = s.pool.Query(ctx, `SELECT u.id::text, u.email, f.source, f.success_at, f.success_failures
		FROM sign_in_failures f JOIN memberships m ON m.user_id = f.user_id AND m.org_id = $1 JOIN users u ON u.id = f.user_id
		WHERE f.success_at > $2 ORDER BY f.success_at DESC LIMIT $3`, orgID, now.Add(-2*time.Hour), maxSignInRows)
	if err != nil {
		return nil, err
	}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		var (
			e   = signInEvent{state: SignInAfterFailures, subject: Subject{Type: SubjectAccount}}
			n   int
			err = r.Scan(&e.subject.ID, &e.subject.Name, &e.source, &e.at, &n)
		)
		e.key = e.at.UTC().Format(time.RFC3339Nano)
		e.text = fmt.Sprintf("signed in from %s, where this account had not signed in from before, after %d failed attempts within an hour", orDefault(e.source, "unknown"), n)
		out = append(out, e)
		return struct{}{}, err
	})
	if err != nil {
		return nil, err
	}

	rows, err = s.pool.Query(ctx, `SELECT f.source, count(DISTINCT f.user_id), sum(f.failures), max(f.last_at)
		FROM sign_in_failures f JOIN memberships m ON m.user_id = f.user_id AND m.org_id = $1
		WHERE f.last_at > $2 AND f.failures > 0 AND f.source <> '' GROUP BY f.source HAVING count(DISTINCT f.user_id) >= $3 ORDER BY f.source LIMIT $4`,
		orgID, hour, signInSprayAccounts, maxSignInRows)
	if err != nil {
		return nil, err
	}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		e := signInEvent{state: SignInManyAccounts}
		var accounts, n int
		err := r.Scan(&e.source, &accounts, &n, &e.at)
		e.subject, e.key = Subject{Type: SubjectAddress, ID: e.source}, stamp(e.at)
		e.text = fmt.Sprintf("%d failed sign-ins for %d accounts from %s within an hour", n, accounts, e.source)
		out = append(out, e)
		return struct{}{}, err
	})
	return out, err
}
