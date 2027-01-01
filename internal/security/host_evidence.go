package security

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What a host looked like when its sensor saw something critical (docs/contracts/security-sensor.md §11, D-186). The sensor decides by itself when to write it down; here the
// packages taken around the times of a finding are found again. They live as long as the other events of the sensor: 30 days.
const (
	hostEvidenceBefore = time.Minute
	hostEvidenceAfter  = 3 * time.Minute
	maxHostEvidence    = 5
)

// HostEvidence is one package.
type HostEvidence struct {
	At time.Time
	sensorevent.Evidence
}

// HostEvidence returns the packages of the host of a finding that were taken when it was seen, the newest first.
func (f *Finding) HostEvidence(ctx context.Context, sc *query.Scope) ([]HostEvidence, error) {
	if f.Subject.Type != SubjectHost || f.Source != SourceRules {
		return nil, nil
	}
	times := []time.Time{f.FirstSeenAt, f.LastSeenAt}
	for _, e := range f.Evidence {
		times = append(times, e.At)
	}
	from, to := slices.MinFunc(times, time.Time.Compare).Add(-hostEvidenceBefore), slices.MaxFunc(times, time.Time.Compare).Add(hostEvidenceAfter)
	// The times first: a package can be large, and few of them belong to this finding.
	rows, err := sc.Query(ctx, sc.From(query.SecurityEvents).Columns("toUnixTimestamp64Milli(timestamp) AS ts", "event_id AS eid").
		Where("host_id = {host:String} AND kind = {kind:String}").Param("host", f.Subject.ID).Param("kind", sensorevent.KindEvidence).
		Where("timestamp >= fromUnixTimestamp64Milli({t_from:Int64}) AND timestamp <= fromUnixTimestamp64Milli({t_to:Int64})").
		Param("t_from", from.UnixMilli()).Param("t_to", to.UnixMilli()).OrderBy("ts DESC", "eid").Limit(5000))
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var (
			ts int64
			id string
		)
		if err := rows.Scan(&ts, &id); err != nil {
			rows.Close()
			return nil, err
		}
		at := time.UnixMilli(ts)
		if len(ids) < maxHostEvidence && slices.ContainsFunc(times, func(t time.Time) bool {
			return at.After(t.Add(-hostEvidenceBefore)) && at.Before(t.Add(hostEvidenceAfter))
		}) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return nil, err
	}
	rows, err = sc.Query(ctx, sc.From(query.SecurityEvents).Columns("toUnixTimestamp64Milli(timestamp) AS ts", "event_id AS eid", "detail AS d").
		Where("host_id = {host:String} AND kind = {kind:String}").Param("host", f.Subject.ID).Param("kind", sensorevent.KindEvidence).
		Where("timestamp >= fromUnixTimestamp64Milli({t_from:Int64}) AND timestamp <= fromUnixTimestamp64Milli({t_to:Int64})").
		Param("t_from", from.UnixMilli()).Param("t_to", to.UnixMilli()).
		Where("event_id IN {ids:Array(String)}").Param("ids", ids).OrderBy("ts DESC", "eid").Limit(2*maxHostEvidence))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HostEvidence
	for rows.Next() {
		var (
			ts     int64
			id, d  string
			e      HostEvidence
			parsed = &e.Evidence
		)
		if err := rows.Scan(&ts, &id, &d); err != nil {
			return nil, err
		}
		if i := slices.Index(ids, id); i < 0 || json.Unmarshal([]byte(d), parsed) != nil {
			continue // a retry is the same package again
		}
		ids = slices.DeleteFunc(ids, func(x string) bool { return x == id })
		e.At = time.UnixMilli(ts).UTC()
		e.clean()
		out = append(out, e)
	}
	return out, rows.Err()
}

// clean masks once more. The host did, with the rules its version knew.
func (e *HostEvidence) clean() {
	e.Trigger, e.Program = Clean(e.Trigger, 60), Clean(Mask(e.Program), 1000)
	if e.Sections == nil {
		e.Sections = []sensorevent.EvidenceSection{}
	}
	for i := range e.Sections {
		s := &e.Sections[i]
		s.Name = Clean(s.Name, 60)
		if s.Lines == nil {
			s.Lines = []string{}
		}
		for j, l := range s.Lines {
			s.Lines[j] = Clean(Mask(l), 2*sensorevent.MaxEvidenceLine)
		}
	}
}

// AuditEvidence records that somebody read them: they hold command lines of everything that ran on the host.
func (s *Store) AuditEvidence(ctx context.Context, orgID string, f *Finding, a Actor) error {
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.finding.evidence", "security_finding", f.ID, map[string]any{"title": f.Title})
	return s.pool.SendBatch(ctx, b).Close()
}
