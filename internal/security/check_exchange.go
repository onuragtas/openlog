package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

const (
	// pollRemote is how often a host asks that runs queries from openlog: somebody may be waiting for a test. pollHost is for the others.
	pollRemote = 15
	pollHost   = 60
	// pollTesting is for a host on which somebody tried a query within testingFor: the next try is seconds away.
	pollTesting = 5
	testingFor  = 10 * time.Minute
)

// ExchangeChecks takes what a host sent about its custom checks and answers with what it should run. The caller has proven that the
// request comes from this host; only then does a query leave openlog, and only then is a result believed.
func (s *Store) ExchangeChecks(ctx context.Context, tenantID string, in *customcheck.Request) (*customcheck.Response, error) {
	var orgID string
	if err := s.pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE tenant_id = $1 AND deleted_at IS NULL`, tenantID).Scan(&orgID); err != nil {
		return nil, mapErr(err)
	}
	now := s.clock()
	remote := map[string]bool{}
	out := &customcheck.Response{PollSeconds: pollHost}
	offered := make([]customcheck.Database, 0, len(in.Databases))
	for _, d := range in.Databases {
		if !customcheck.NamePattern.MatchString(d.Name) || len(offered) == 50 {
			continue
		}
		offered = append(offered, customcheck.Database{Name: d.Name, Engine: oneLine(d.Engine, 40), RemoteSQL: d.RemoteSQL, Values: oneLine(d.Values, 20)})
		if remote[d.Name] = d.RemoteSQL; d.RemoteSQL {
			out.PollSeconds = pollRemote
		}
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO security_check_hosts (org_id, host_id, host_name, agent_version, databases, last_seen_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (org_id, host_id) DO UPDATE SET host_name = EXCLUDED.host_name, agent_version = EXCLUDED.agent_version, databases = EXCLUDED.databases,
			last_seen_at = EXCLUDED.last_seen_at`, orgID, in.HostID, oneLine(in.HostName, 300), oneLine(in.Agent, 128), offered, now); err != nil {
		return nil, err
	}
	if err := s.syncHostChecks(ctx, orgID, in, now); err != nil {
		return nil, err
	}
	checks, err := s.hostChecks(ctx, orgID, in.HostID)
	if err != nil {
		return nil, err
	}
	for i := range in.Results {
		r := &in.Results[i]
		id := r.Check
		if r.Host != "" {
			id = hostCheckID(in.HostID, r.Host)
		}
		c, ok := checks[id]
		if !ok || (r.Host != "") != (c.Origin == OriginHost) || c.Origin == OriginConsole && r.Version != c.Version {
			continue // deleted, switched off or edited since
		}
		if err := s.applyCheckResult(ctx, orgID, &c, r, now); err != nil {
			var ve *ValidationError
			if !errors.As(err, &ve) {
				return nil, err // the host keeps its results and sends them again
			}
		}
	}
	for _, t := range in.Tests {
		if !validID(t.Check) {
			continue
		}
		cleanResult(&t)
		if _, err := s.pool.Exec(ctx, `UPDATE security_check_tests SET status = 'done', result = $4 WHERE id = $1 AND org_id = $2 AND host_id = $3 AND status = 'running'`,
			t.Check, orgID, in.HostID, t); err != nil {
			return nil, err
		}
	}

	out.Checks, out.Inspections = []customcheck.Check{}, []customcheck.Inspection{}
	for _, id := range sortedKeys(checks) {
		c := checks[id]
		if c.Origin != OriginConsole {
			continue
		}
		if q := c.Definition.Query; q != nil {
			// Also when the host does not allow it: its refusal is what the console then shows.
			if !remote[q.Database] {
				stripped := *q
				stripped.SQL = "SELECT 1" // the host would refuse the query; it need not see it
				stripped.Kind, stripped.Columns = customcheck.KindRows, []customcheck.Column{}
				q = &stripped
			}
			out.Checks = append(out.Checks, customcheck.Check{ID: c.ID, Version: c.Version, Query: *q})
		} else if w := c.Definition.Watch; w.Inspect != "" {
			ins := customcheck.Inspection{ID: c.ID, Version: c.Version, Database: w.Inspect, Tables: w.Tables, DecoyRoles: w.DecoyRoles, DecoyTables: []string{}}
			for _, t := range w.DecoyTables {
				ins.DecoyTables = append(ins.DecoyTables, t.Name)
			}
			out.Inspections = append(out.Inspections, ins)
		}
	}
	b, err := json.Marshal([]any{out.Checks, out.Inspections})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	if out.Revision = hex.EncodeToString(sum[:16]); out.Revision == in.Revision {
		out.Checks, out.Inspections = nil, nil
	}
	rows, err := s.pool.Query(ctx, `UPDATE security_check_tests SET status = 'running' WHERE org_id = $1 AND host_id = $2 AND status = 'queued' AND created_at > $3
		RETURNING id::text, query`, orgID, in.HostID, now.Add(-checkTestExpires))
	if err != nil {
		return nil, err
	}
	out.Tests, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (customcheck.Check, error) {
		var (
			c   customcheck.Check
			raw []byte
		)
		if err := row.Scan(&c.ID, &raw); err != nil {
			return c, err
		}
		return c, json.Unmarshal(raw, &c.Query)
	})
	if err != nil {
		return nil, err
	}
	var testing bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_check_tests WHERE org_id = $1 AND host_id = $2 AND created_at > $3)`,
		orgID, in.HostID, now.Add(-testingFor)).Scan(&testing); err != nil {
		return nil, err
	}
	if testing {
		out.PollSeconds = pollTesting
	}
	return out, nil
}

// hostChecks returns the switched-on checks of one host by id.
func (s *Store) hostChecks(ctx context.Context, orgID, hostID string) (map[string]Check, error) {
	rows, err := s.pool.Query(ctx, checkCols+`WHERE c.org_id = $1 AND c.host_id = $2 AND c.enabled`, orgID, hostID)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, s.scanCheck)
	out := make(map[string]Check, len(list))
	for _, c := range list {
		out[c.ID] = c
	}
	return out, err
}

// hostCheckID is the id of a check that is defined on a host: two hosts may use the same name.
func hostCheckID(hostID, name string) string {
	sum := sha256.Sum256([]byte(hostID))
	return hostCheckPrefix + hex.EncodeToString(sum[:5]) + "." + name
}

// syncHostChecks stores the definitions in the host's file as they are now. One that is no longer there stays and goes silent, because
// taking a line out of a file is also how somebody would make a check disappear; a person deletes it here.
func (s *Store) syncHostChecks(ctx context.Context, orgID string, in *customcheck.Request, now time.Time) error {
	if len(in.Checks) == 0 {
		return nil
	}
	known := map[string]CheckDefinition{}
	rows, err := s.pool.Query(ctx, `SELECT id, definition FROM security_checks WHERE org_id = $1 AND host_id = $2 AND origin = 'host'`, orgID, in.HostID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var (
			id  string
			raw []byte
			d   CheckDefinition
		)
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		if err := json.Unmarshal(raw, &d); err != nil {
			rows.Close()
			return err
		}
		known[id] = d
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i, h := range in.Checks {
		if i == maxHostChecks || !customcheck.NamePattern.MatchString(h.Name) {
			break
		}
		id := hostCheckID(in.HostID, h.Name)
		d := CheckDefinition{Name: orDefault(h.Title, h.Name), Severity: h.Severity, Remediation: h.Remediation, HostID: in.HostID, Query: &customcheck.Query{Kind: h.Kind,
			Database: h.Database, Columns: h.Columns, AllowedRows: h.AllowedRows, Operator: h.Operator, Threshold: h.Threshold, IntervalSeconds: h.IntervalSeconds,
			TimeoutSeconds: h.TimeoutSeconds, SQL: "SELECT " + customcheck.SincePlaceholder}}
		// The SQL stays on the host; a stand-in lets the rest be checked like any other definition.
		if err := d.normalize(); err != nil {
			continue
		}
		d.Query.SQL = ""
		old, ok := known[id]
		if ok && sameDefinition(&old, &d) {
			continue
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_checks (org_id, id, type, origin, host_id, definition, created_at, updated_at, active_since) VALUES ($1, $2, 'query', 'host', $3, $4, $5, $5, $5)
			ON CONFLICT (org_id, id) DO UPDATE SET definition = EXCLUDED.definition, version = security_checks.version + 1, updated_at = EXCLUDED.updated_at,
				updated_by = NULL WHERE security_checks.origin = 'host'`, orgID, id, in.HostID, d, now)
		b.Queue(`INSERT INTO security_check_versions (org_id, check_id, version, definition, created_at) SELECT org_id, id, version, definition, $3 FROM security_checks
			WHERE org_id = $1 AND id = $2 ON CONFLICT DO NOTHING`, orgID, id, now)
		action := "security.check.create"
		if ok {
			action = "security.check.update"
		}
		details := checkSummary(&d, 0)
		delete(details, "version")
		delete(details, "sql_sha256")
		details["origin"] = "host"
		audit(b, orgID, Actor{}, action, "security_check", id, details)
		if err := s.pool.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
	}
	return nil
}

func sameDefinition(a, b *CheckDefinition) bool {
	x, errA := json.Marshal(a)
	y, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(x) == string(y)
}

// cleanResult bounds what a host sent. The values are foreign text.
func cleanResult(r *customcheck.Result) {
	if r.Error = oneLine(r.Error, 60); r.Status != customcheck.StatusOK && r.Status != customcheck.StatusViolated {
		r.Status = customcheck.StatusError
	}
	r.Rows = r.Rows[:min(len(r.Rows), customcheck.EventRows)]
	for i := range r.Rows {
		row := &r.Rows[i]
		row.Key = oneLine(row.Key, 64)
		row.Values = row.Values[:min(len(row.Values), customcheck.MaxColumns)]
		for j, v := range row.Values {
			row.Values[j] = Clean(Mask(oneLine(v, 1000)), 1000)
		}
	}
	r.Problems = r.Problems[:min(len(r.Problems), 500)]
	for i := range r.Problems {
		p := &r.Problems[i]
		p.Code, p.Subject = oneLine(p.Code, 60), oneLine(p.Subject, 200)
	}
}

// applyCheckResult stores a result and opens or closes the finding of a query. What is wrong with the run itself, and with the audit a
// watch relies on, is reported by the engine (check_states.go).
func (s *Store) applyCheckResult(ctx context.Context, orgID string, c *Check, r *customcheck.Result, now time.Time) error {
	cleanResult(r)
	if r.StartedAt.IsZero() || r.StartedAt.After(now) {
		r.StartedAt = now // a clock that is ahead must not make this the newest word forever
	}
	r.StartedAt = r.StartedAt.UTC().Truncate(time.Microsecond)
	obs := c.observations(r)
	groups, err := groupObservations(obs, now)
	if err != nil {
		return err
	}
	route, err := s.loadRouting(ctx, orgID)
	if err != nil {
		return err
	}
	stored := *r
	stored.Rows = stored.Rows[:min(len(stored.Rows), customcheck.SampleRows)]
	return s.inTx(ctx, func(tx pgx.Tx) error {
		// The check's row orders the results of one check, and keeps an edit from being overtaken by a result of the old version.
		var version int
		if err := tx.QueryRow(ctx, `SELECT version FROM security_checks WHERE org_id = $1 AND id = $2 AND enabled FOR UPDATE`, orgID, c.ID).Scan(&version); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		if c.Origin == OriginConsole && version != c.Version {
			return nil
		}
		// A watch whose log was read before its first inspection has a row without a real result: its started_at is the epoch.
		tag, err := tx.Exec(ctx, `INSERT INTO security_check_state AS s (org_id, check_id, status, error, failures, started_at, received_at, last_success_at, result)
			VALUES ($1, $2, $3, $4, CASE WHEN $3 = 'error' THEN 1 ELSE 0 END, $5, $6, CASE WHEN $3 <> 'error' THEN $5::timestamptz END, $7)
			ON CONFLICT (org_id, check_id) DO UPDATE SET status = EXCLUDED.status, error = EXCLUDED.error,
				failures = CASE WHEN EXCLUDED.status = 'error' THEN s.failures + 1 ELSE 0 END, started_at = EXCLUDED.started_at, received_at = EXCLUDED.received_at,
				last_success_at = coalesce(EXCLUDED.last_success_at, s.last_success_at), result = EXCLUDED.result
			WHERE s.started_at < EXCLUDED.started_at`, orgID, c.ID, r.Status, r.Error, r.StartedAt, now, stored)
		if err != nil || tag.RowsAffected() == 0 {
			return err // sent twice, or older than what is known
		}
		if err := saveCheckRun(ctx, tx, orgID, c, r, version); err != nil {
			return err
		}
		if len(groups) > 0 {
			if _, err := s.observeTx(ctx, tx, orgID, groups, "", route); err != nil {
				return err
			}
		}
		if c.Definition.Query == nil || c.Definition.Query.Kind == customcheck.KindEvents || r.Status != customcheck.StatusOK {
			return nil
		}
		// Only a run that worked closes the finding; an error says nothing about the data.
		rows, err := tx.Query(ctx, `SELECT id::text FROM security_findings WHERE org_id = $1 AND source = $2 AND rule_id = $3 AND kind = 'state' AND status <> 'resolved'
			ORDER BY fingerprint FOR UPDATE`, orgID, SourceChecks, c.ID)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(ids) == 0 {
			return err
		}
		return resolveFixed(ctx, tx, orgID, ids, "", r.StartedAt, now)
	})
}

// saveCheckRun adds a line to the history, or counts one more run in the last line when nothing changed.
func saveCheckRun(ctx context.Context, tx pgx.Tx, orgID string, c *Check, r *customcheck.Result, version int) error {
	n := r.RowCount
	if c.Definition.Watch != nil {
		n = len(r.Problems)
	}
	tag, err := tx.Exec(ctx, `UPDATE security_check_runs SET runs = runs + 1, last_at = $7, duration_ms = $8
		WHERE id = (SELECT id FROM security_check_runs WHERE org_id = $1 AND check_id = $2 ORDER BY id DESC LIMIT 1)
			AND version = $3 AND status = $4 AND error = $5 AND row_count = $6 AND value IS NOT DISTINCT FROM $9`,
		orgID, c.ID, version, r.Status, r.Error, n, r.StartedAt, r.Millis, r.Value)
	if err != nil || tag.RowsAffected() > 0 {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO security_check_runs (org_id, check_id, version, status, error, row_count, value, first_at, last_at, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9)`, orgID, c.ID, version, r.Status, r.Error, n, r.Value, r.StartedAt, r.Millis)
	return err
}

// observations are the findings of a result: one for a state, one for each row of events.
func (c *Check) observations(r *customcheck.Result) []Observation {
	d := &c.Definition
	q := d.Query
	if q == nil || r.Status != customcheck.StatusViolated {
		return nil
	}
	base := Observation{Source: SourceChecks, RuleID: c.ID, Kind: KindState, Severity: d.Severity, Title: d.Name, Description: d.Description, Remediation: d.Remediation,
		Subject: Subject{Type: SubjectHost, ID: d.HostID, Name: c.HostName}, Item: q.Database, Scope: "check:" + c.ID, ObservedAt: r.StartedAt, Urgent: true, HostVerified: ptr(true)}
	if q.Kind != customcheck.KindEvents {
		base.Evidence = []Evidence{{At: r.StartedAt, Text: summary(q, r)}}
		for i := range r.Rows {
			if e, ok := rowEvidence(q, &r.Rows[i], r.StartedAt); ok && q.Kind == customcheck.KindRows || ok && len(q.Columns) > 1 {
				base.Evidence = append(base.Evidence, e)
			}
		}
		return []Observation{base}
	}
	var out []Observation
	for i := range r.Rows {
		row := &r.Rows[i]
		if row.Key == "" {
			continue
		}
		o := base
		o.Kind, o.Scope, o.Urgent = KindEvent, "", false
		o.EventKey = hashKey("custom-check", c.ID, row.Key)
		// A masked value can be equal for two rows; the key, a hash only the host can make, tells them apart.
		o.Item = "#" + row.Key[:min(len(row.Key), 12)]
		if len(row.Values) > 0 {
			if v := row.Values[0]; strings.Contains(v, maskText) {
				o.Item = v + " " + o.Item
			} else {
				o.Item = v
			}
		}
		o.Item = Clean(q.Columns[0].Name+"="+o.Item, 1000)
		if e, ok := rowEvidence(q, row, r.StartedAt); ok {
			o.Evidence = []Evidence{e}
		}
		out = append(out, o)
	}
	return out
}

func summary(q *customcheck.Query, r *customcheck.Result) string {
	if q.Kind == customcheck.KindNumber {
		if r.Value == nil {
			return "the value is " + q.Operator + " " + number(q.Threshold)
		}
		return fmt.Sprintf("%s = %s, reported when %s %s", q.Columns[0].Name, number(*r.Value), q.Operator, number(q.Threshold))
	}
	text := strconv.Itoa(r.RowCount) + " rows"
	if r.RowCount == 1 {
		text = "1 row"
	}
	if r.Truncated {
		text = "more than " + text
	}
	if q.AllowedRows > 0 {
		text += fmt.Sprintf(", %d are accepted", q.AllowedRows)
	}
	return text
}

func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func rowEvidence(q *customcheck.Query, row *customcheck.Row, at time.Time) (Evidence, bool) {
	if len(row.Values) == 0 {
		return Evidence{}, false
	}
	parts, attrs := []string{}, map[string]string{}
	for i, v := range row.Values {
		if i < len(q.Columns) {
			parts = append(parts, q.Columns[i].Name+"="+v)
			attrs[q.Columns[i].Name] = v
		}
	}
	return Evidence{At: at, Text: strings.Join(parts, ", "), Attributes: attrs}, true
}
