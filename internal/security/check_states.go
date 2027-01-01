package security

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// What is wrong with a check itself: it does not run, it went silent, or the audit log its watch reads is off. None of it may look like
// "nothing was found".

// States of CategoryCheckState (field State).
const (
	StateCheckFailed = "check_failed"
	StateCheckSilent = "check_silent"
	StateAuditOff    = "audit_off"
	StateAuditSetup  = "audit_setup"
	StateAuditSilent = "audit_silent"
)

const (
	checkSilentAfter = 15 * time.Minute
	// failuresBefore is how many runs in a row fail before it is a finding: a database that restarts is no news. A check that runs seldom
	// is reported at its first failure.
	failuresBefore = 2
	seldom         = 30 * time.Minute
	// unreadableFor is how long a line that could not be read counts.
	unreadableFor = time.Hour
)

// problemText explains a code of an inspection, and says whether it means that the watch may see nothing.
var problemText = map[string]struct {
	off  bool
	text string
}{
	customcheck.ProblemAuditMissing:        {true, "the audit extension (pgaudit, server_audit) is not loaded"},
	customcheck.ProblemAuditOff:            {true, "the audit log is switched off"},
	customcheck.ProblemAuditClasses:        {true, "the audit log leaves out schema and privilege changes, or the access to tables"},
	customcheck.ProblemAuditRole:           {true, "pgaudit.role is empty or names a role that does not exist, so no table is audited"},
	customcheck.ProblemAuditOverride:       {true, "a role or database has an audit setting of its own, which can hide what it does"},
	customcheck.ProblemConnections:         {true, "connections are not logged"},
	customcheck.ProblemLinePrefix:          {true, "the log lines do not say which role did it, on which database and from where (log_line_prefix)"},
	customcheck.ProblemTableNotAudited:     {true, "writes to this table are not audited: the audit role lacks INSERT, UPDATE or DELETE on it"},
	customcheck.ProblemDecoyNotAudited:     {true, "the decoy table is not audited: the audit role lacks a right on it"},
	customcheck.ProblemTableMissing:        {false, "this table does not exist"},
	customcheck.ProblemDecoyRoleMissing:    {false, "the decoy account does not exist"},
	customcheck.ProblemDecoyRoleNoLogin:    {false, "the decoy account may not sign in, so an attempt looks like any other error"},
	customcheck.ProblemDecoyRolePrivileged: {false, "the decoy account has a right, a membership or an administrator's attribute: its password opens something"},
	customcheck.ProblemDecoyTableMissing:   {false, "the decoy table does not exist"},
	customcheck.ProblemValuesInLog:         {false, "the audit log holds statements, and with them values"},
}

// problemLines is a problem only the log itself shows.
const problemLines = "line_prefix"

func (s *sensorRun) checkStates(ctx context.Context) error {
	st := s.e.store
	checks, err := st.ListChecks(ctx, s.st.OrgID)
	if err != nil {
		return err
	}
	var failed, silent, off, setup, quiet []hostState
	state := func(c *Check, at time.Time, reason, detail, text string) hostState {
		database := ""
		if c.Definition.Query != nil {
			database = c.Definition.Query.Database
		} else {
			database = c.Definition.Watch.Database
		}
		return hostState{host: c.Definition.HostID, name: c.HostName, at: at, text: text,
			check: map[string]string{"Check": c.ID, "Name": c.Definition.Name, "Database": database, "Reason": reason, "Detail": detail}}
	}
	for i := range checks {
		c := &checks[i]
		if !c.Enabled {
			continue
		}
		if r := c.State; r != nil && c.reports() {
			if r.Status == customcheck.StatusError && (r.Failures >= failuresBefore || c.interval() >= seldom) {
				failed = append(failed, state(c, r.StartedAt, r.Error, "", fmt.Sprintf("the last %d runs ended with %s", r.Failures, r.Error)))
			} else if r.Status != customcheck.StatusError && r.Result.Truncated && c.Definition.Query != nil && c.Definition.Query.Kind == customcheck.KindEvents {
				failed = append(failed, state(c, r.StartedAt, "too_many_rows", "", fmt.Sprintf("more than %d new rows in one run; those that were left out are not reported", customcheck.EventRows)))
			}
			for _, p := range r.Result.Problems {
				known, ok := problemText[p.Code]
				text := orDefault(known.text, p.Code)
				if p.Subject != "" {
					text = p.Subject + ": " + text
				}
				if x := state(c, r.StartedAt, p.Code, p.Subject, text); known.off || !ok {
					off = append(off, x)
				} else {
					setup = append(setup, x)
				}
			}
		}
		if c.silent(s.now) {
			at := c.lastResult()
			text := "no result since " + at.UTC().Format(time.RFC3339)
			if c.State == nil {
				text = "no host has run it since it was switched on or edited at " + at.UTC().Format(time.RFC3339)
			}
			silent = append(silent, state(c, at, "", "", text))
		}
		if c.Definition.Watch == nil {
			continue
		}
		if at, ok := c.quiet(s.now); ok {
			quiet = append(quiet, state(c, at, "", "", "no line of this database since "+at.UTC().Format(time.RFC3339)))
		}
		if c.State != nil && c.State.UnreadableAt != nil && s.now.Sub(*c.State.UnreadableAt) < unreadableFor && !hasProblem(c.State.Result.Problems, problemLines) {
			off = append(off, state(c, *c.State.UnreadableAt, problemLines, "", "lines of the audit log do not say which role did it, on which database and from where; they cannot be judged"))
		}
	}
	for _, x := range []struct {
		state string
		now   []hostState
	}{{StateCheckFailed, failed}, {StateAuditOff, off}, {StateAuditSetup, setup}} {
		if err := s.syncState(ctx, x.state, x.now); err != nil {
			return err
		}
	}
	// Silence is judged only against an ingest that was listening for all of it.
	if ok, err := st.ingestListening(ctx, s.now, checkSilentAfter); err != nil || !ok {
		return err
	}
	if err := s.syncState(ctx, StateCheckSilent, silent); err != nil {
		return err
	}
	return s.syncState(ctx, StateAuditSilent, quiet)
}

func hasProblem(list []customcheck.Problem, code string) bool {
	for _, p := range list {
		if p.Code == code {
			return true
		}
	}
	return false
}

// pruneChecks deletes what no longer has a use.
func (s *Store) pruneChecks(ctx context.Context, now time.Time) error {
	b := &pgx.Batch{}
	b.Queue(`DELETE FROM security_check_runs WHERE last_at < $1`, now.Add(-checkHistoryKept))
	b.Queue(`DELETE FROM security_check_tests WHERE created_at < $1`, now.Add(-time.Hour))
	b.Queue(`DELETE FROM security_check_hosts WHERE last_seen_at < $1`, now.Add(-30*24*time.Hour))
	return s.pool.SendBatch(ctx, b).Close()
}
