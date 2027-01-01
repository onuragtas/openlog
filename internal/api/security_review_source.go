package api

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview"
)

// reviewSource answers the questions of a review (docs/contracts/security-review.md §5). It is bound to the organization and the finding
// when it is made: nothing a question holds can point it at another organization, and it has no method that writes.
type reviewSource struct {
	s     *Server
	sc    *query.Scope
	orgID string
	f     *security.Finding // nil for a question that somebody asked (§10)
	names map[string]string // of hosts, once they were read
}

// ReviewSource makes the source of a review, or with f = nil of an answer to a question.
func (s *Server) ReviewSource(orgID, tenantID string, f *security.Finding) (aireview.Source, error) {
	sc, err := s.db.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	return &reviewSource{s: s, sc: sc, orgID: orgID, f: f}, nil
}

// lost keeps the error for the operator and tells Claude only that the data is missing.
func (x *reviewSource) lost(what string, err error) error {
	if !errors.Is(err, context.Canceled) {
		id := ""
		if x.f != nil {
			id = x.f.ID
		}
		x.s.log.Warn("a question of a security review failed", "what", what, "org_id", x.orgID, "finding_id", id, "err", err)
	}
	return &aireview.Unavailable{What: what}
}

// reviewTimelineEvents keeps a timeline inside what one answer may hold.
const reviewTimelineEvents = 60

func (x *reviewSource) Timeline(ctx context.Context, at time.Time, before, after time.Duration) (any, error) {
	return x.timeline(ctx, x.f, at, before, after)
}

// HostTimeline is the timeline of a host without a finding in its middle.
func (x *reviewSource) HostTimeline(ctx context.Context, hostID string, at time.Time, before, after time.Duration) (any, error) {
	return x.timeline(ctx, &security.Finding{Kind: security.KindEvent, Subject: security.Subject{Type: security.SubjectHost, ID: hostID}}, at, before, after)
}

func (x *reviewSource) timeline(ctx context.Context, f *security.Finding, at time.Time, before, after time.Duration) (any, error) {
	out, err := x.s.readTimeline(ctx, x.sc, x.orgID, f, at, before, after, nil, reviewTimelineEvents)
	if err != nil {
		return nil, x.lost("the timeline", err)
	}
	// Without what is empty: it costs tokens and says nothing.
	events := []map[string]any{}
	for _, e := range out["events"].([]timelineEventJSON) {
		m := map[string]any{"time": e.Time, "type": e.Type, "relation": e.Relation}
		for k, v := range map[string]string{"title": e.Title, "severity": e.Severity, "service": e.Service, "address": e.Address} {
			if v != "" {
				m[k] = v
			}
		}
		if e.Until != nil {
			m["until"] = *e.Until
		}
		if e.NotBefore != nil {
			m["not_before"] = *e.NotBefore
		}
		if e.Count > 1 {
			m["count"] = e.Count
		}
		for k, v := range e.Details {
			if v != "" {
				m[k] = v
			}
		}
		events = append(events, m)
	}
	out["events"] = events
	delete(out, "finding_id")
	return out, nil
}

func (x *reviewSource) Logs(ctx context.Context, q aireview.LogQuery) (any, error) {
	list, more, err := security.HostLogs(ctx, x.sc, q.HostID, q.From, q.To, q.Contains, q.Limit)
	if err != nil {
		return nil, x.lost("the logs", err)
	}
	return map[string]any{"host_id": q.HostID, "from": q.From, "to": q.To, "lines": list, "more": more}, nil
}

func (x *reviewSource) SensorEvents(ctx context.Context, q aireview.SensorQuery) (any, error) {
	sensor, _, _, err := x.s.security.Sensor(ctx, x.orgID, q.HostID)
	if errors.Is(err, security.ErrNotFound) {
		return map[string]any{"host_id": q.HostID, "sensor": "none: programs and connections of this host are not recorded"}, nil
	}
	if err != nil {
		return nil, x.lost("the sensor events", err)
	}
	list, more, err := security.SensorActivities(ctx, x.sc, q.HostID, q.From, q.To, q.Kind, q.Contains, q.Limit)
	if err != nil {
		return nil, x.lost("the sensor events", err)
	}
	return map[string]any{"host_id": q.HostID, "from": q.From, "to": q.To, "sensor": sensor.State, "sensor_since": sensor.FirstContactAt, "events": list, "more": more}, nil
}

func (x *reviewSource) Changes(ctx context.Context, r aireview.Range) (any, error) {
	services, err := hostdeploy.Services(ctx, x.sc, r.HostID, r.From.Add(-24*time.Hour))
	if err != nil {
		return nil, x.lost("the changes", err)
	}
	t := &timelineScope{sc: x.sc, hostID: r.HostID, services: services, from: r.From, to: r.To}
	changes, more, err := t.changes(ctx)
	if err != nil {
		return nil, x.lost("the changes", err)
	}
	deployments, _, err := t.deployments(ctx)
	if err != nil {
		return nil, x.lost("the deployments", err)
	}
	out := []map[string]any{}
	for _, e := range changes[:min(len(changes), reviewTimelineEvents)] {
		m := map[string]any{"seen_at": formatTime(e.at), "what": e.Title, "category": e.Details["category"], "kind": e.Details["kind"], "during_deployment": e.Details["during_deployment"]}
		if e.NotBefore != nil {
			m["not_before"] = *e.NotBefore
		}
		if v := e.Details["explained_by"]; v != "" {
			m["explained_by"] = v
		}
		out = append(out, m)
	}
	deployed := []map[string]any{}
	for _, d := range deployments {
		deployed = append(deployed, map[string]any{"time": formatTime(d.at), "service": d.Service, "version": d.Title, "previous_version": d.Details["previous_version"]})
	}
	return map[string]any{"host_id": r.HostID, "from": r.From, "to": r.To, "changes": out, "more": more || len(changes) > len(out), "deployments": deployed}, nil
}

func (x *reviewSource) Elsewhere(ctx context.Context, q aireview.ElsewhereQuery) (any, error) {
	hosts, err := security.Mentions(ctx, x.sc, q.Value, q.From, q.To)
	if err != nil {
		return nil, x.lost("the other hosts", err)
	}
	found, total, err := x.s.security.List(ctx, x.orgID, security.Filter{Query: q.Value, Sort: "last_seen", Limit: 20})
	if err != nil {
		return nil, x.lost("the other findings", err)
	}
	findings := []map[string]any{}
	for _, f := range found {
		if x.f == nil || f.ID != x.f.ID {
			findings = append(findings, map[string]any{"title": f.Title, "item": f.Item, "subject": f.Subject, "severity": f.Severity, "status": f.Status, "last_seen": f.LastSeenAt})
		}
	}
	return map[string]any{"value": q.Value, "from": q.From, "to": q.To, "hosts": hosts, "findings_that_name_it": findings, "more_findings": total > len(found)}, nil
}

func (x *reviewSource) Decisions(ctx context.Context) (any, error) {
	if x.f == nil {
		return nil, errNoFinding
	}
	list, err := x.s.security.EarlierDecisions(ctx, x.orgID, x.f)
	if err != nil {
		return nil, x.lost("the earlier decisions", err)
	}
	return map[string]any{"findings": list}, nil
}

func (x *reviewSource) OpenlogActivity(ctx context.Context, r aireview.Range) (any, error) {
	windows, err := x.s.security.ScannerWindows(ctx, x.orgID, []string{r.HostID}, r.From, r.To)
	if err != nil {
		return nil, x.lost("the scans", err)
	}
	set, err := x.s.security.ScanSettings(ctx, x.orgID)
	if err != nil {
		return nil, x.lost("the scans", err)
	}
	agent, err := x.s.security.HostAgent(ctx, x.orgID, r.HostID)
	if err != nil {
		return nil, x.lost("the agents", err)
	}
	scans := []map[string]any{}
	for _, w := range windows {
		scans = append(scans, map[string]any{"from": w.From, "to": w.To, "from_addresses": w.Sources})
	}
	out := map[string]any{"host_id": r.HostID, "from": r.From, "to": r.To, "scans_of_this_host": scans, "scanner_addresses": set.SourceAddresses, "scanning_enabled": set.Enabled,
		"agent": agent}
	if sensor, _, _, err := x.s.security.Sensor(ctx, x.orgID, r.HostID); err == nil {
		out["security_sensor"] = map[string]any{"state": sensor.State, "first_contact": sensor.FirstContactAt}
	}
	if x.f == nil {
		return out, nil
	}
	if addresses := x.f.Addresses(); len(addresses) > 0 {
		own := map[string]any{}
		if hosts, err := x.s.hostAddresses(ctx, x.sc); err != nil {
			out["addresses_of_the_finding"] = "it is not known whether they belong to hosts of the organization"
		} else {
			for _, a := range addresses {
				own[a] = "not an address of a host that openlog monitors"
				for _, h := range hosts {
					if slices.Contains(h.Addresses, a) {
						own[a] = "an address of the organization's own host " + h.HostID
					}
				}
			}
			out["addresses_of_the_finding"] = own
		}
	}
	return out, nil
}

// allowedEach bounds every list of Allowed.
const allowedEach = 100

func (x *reviewSource) Allowed(ctx context.Context, hostID string) (any, error) {
	here := func(id string) bool { return id == "" || id == hostID }
	expected, _, err := x.s.security.ListExpected(ctx, x.orgID, "", false, 1000, 0)
	if err != nil {
		return nil, x.lost("the expected entries", err)
	}
	logins := []map[string]any{}
	for _, e := range expected {
		if here(e.HostID) && len(logins) < allowedEach {
			logins = append(logins, map[string]any{"kind": e.Kind, "all_hosts": e.HostID == "", "user": e.User, "network": e.Network, "target": e.Target, "command": e.Command, "reason": e.Reason,
				"entered_by": e.CreatedBy, "entered_at": e.CreatedAt, "until": e.ExpiresAt})
		}
	}
	outbound, err := x.s.security.Outbound(ctx, x.orgID)
	if err != nil {
		return nil, x.lost("the allowed connections", err)
	}
	connections := []map[string]any{}
	for _, r := range outbound.Rules {
		if here(r.HostID) && len(connections) < allowedEach {
			connections = append(connections, map[string]any{"decision": r.Decision, "all_hosts": r.HostID == "", "program": r.Program, "destination": r.Destination, "port": r.Port, "note": r.Note})
		}
	}
	exceptions, _, err := x.s.security.ListExceptions(ctx, x.orgID, false, 1000, 0)
	if err != nil {
		return nil, x.lost("the accepted risks", err)
	}
	accepted := []map[string]any{}
	for _, e := range exceptions {
		if e.Subject.ID == hostID && len(accepted) < allowedEach {
			accepted = append(accepted, map[string]any{"finding": e.FindingTitle, "reason": e.Reason, "owner": e.OwnerEmail, "until": e.ExpiresAt})
		}
	}
	out := map[string]any{"host_id": hostID, "expected_logins_and_sudo": logins, "connections": connections, "connection_alerts_on": outbound.Alerts, "accepted_risks": accepted}
	set, err := x.s.security.OriginSettings(ctx, x.orgID)
	if err != nil {
		return nil, x.lost("the origin of programs", err)
	}
	if set.State == security.OriginOff {
		out["programs"] = "openlog does not know which programs the CI built: program origin is switched off"
		return out, nil
	}
	items, total, err := x.s.security.OriginItems(ctx, x.orgID, security.OriginFilter{HostID: hostID, Limit: allowedEach})
	if err != nil {
		return nil, x.lost("the origin of programs", err)
	}
	programs := []map[string]any{}
	for i := range items {
		it := &items[i]
		m := map[string]any{"kind": it.Kind, "name": it.Name, "used_by": it.UsedBy, "result": it.Verdict, "since": it.Since}
		if it.Build != nil {
			m["built_by"] = map[string]any{"job": it.Build.Job, "build": it.Build.Number, "commit": it.Build.Commit, "at": it.Build.BuiltAt}
		}
		programs = append(programs, m)
	}
	out["programs"], out["more_programs"] = programs, total > len(items)
	return out, nil
}

// ---- for questions ----

var errNoFinding = errors.New("there is no finding to start from")

const reviewHosts = 100

func (x *reviewSource) hostNames(ctx context.Context) (map[string]string, error) {
	if x.names == nil {
		names, err := x.s.hostNames(ctx, x.sc)
		if err != nil {
			return nil, err
		}
		x.names = names
	}
	return x.names, nil
}

func (x *reviewSource) HostName(ctx context.Context, id string) string {
	names, err := x.hostNames(ctx)
	if err != nil {
		return ""
	}
	return names[id]
}

func (x *reviewSource) Hosts(ctx context.Context, contains string) (any, error) {
	rows, err := x.sc.Query(ctx, x.sc.From(query.Hosts).Columns("host_id", "argMax(host_name, last_seen)", "max(last_seen) AS seen").GroupBy("host_id").OrderBy("host_id").Limit(x.s.cfg.MaxRows))
	if err != nil {
		return nil, x.lost("the hosts", err)
	}
	defer rows.Close()
	type host struct {
		ID       string    `json:"host_id"`
		Name     string    `json:"name"`
		LastSeen time.Time `json:"last_seen"`
		Sensor   string    `json:"security_sensor"`
	}
	list := []host{}
	for rows.Next() {
		h := host{Sensor: "none"}
		if err := rows.Scan(&h.ID, &h.Name, &h.LastSeen); err != nil {
			return nil, x.lost("the hosts", err)
		}
		if contains == "" || strings.Contains(strings.ToLower(h.Name+" "+h.ID), strings.ToLower(contains)) {
			list = append(list, h)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, x.lost("the hosts", err)
	}
	slices.SortStableFunc(list, func(a, b host) int { return cmp.Compare(a.Name, b.Name) })
	total := len(list)
	list = list[:min(total, reviewHosts)]
	sensors, _, err := x.s.security.Sensors(ctx, x.orgID, "", 1000, 0)
	if err != nil {
		return nil, x.lost("the sensors", err)
	}
	state := map[string]string{}
	for _, v := range sensors {
		state[v.HostID] = v.State
	}
	for i := range list {
		if v := state[list[i].ID]; v != "" {
			list[i].Sensor = v
		}
	}
	return map[string]any{"hosts": list, "total": total}, nil
}

func (x *reviewSource) Findings(ctx context.Context, q aireview.FindingQuery) (any, error) {
	f := security.Filter{Statuses: q.Statuses, Severities: q.Severities, Query: q.Contains, Sort: "severity", Limit: q.Limit}
	if q.HostID != "" {
		f.SubjectType, f.SubjectID = security.SubjectHost, q.HostID
	}
	list, total, err := x.s.security.List(ctx, x.orgID, f)
	if err != nil {
		return nil, x.lost("the findings", err)
	}
	out := []map[string]any{}
	for _, v := range list {
		m := map[string]any{"id": v.ID, "title": v.Title, "severity": v.Severity, "status": v.Status, "kind": v.Kind, "subject": v.Subject, "first_seen": v.FirstSeenAt,
			"last_seen": v.LastSeenAt, "occurrences": v.Occurrences}
		if v.Item != "" {
			m["item"] = v.Item
		}
		if v.DueAt != nil {
			m["fix_by"], m["overdue"] = *v.DueAt, v.Overdue
		}
		out = append(out, m)
	}
	return map[string]any{"findings": out, "total": total}, nil
}

func (x *reviewSource) Finding(ctx context.Context, id string) (any, error) {
	f, err := x.s.security.Get(ctx, x.orgID, id)
	if errors.Is(err, security.ErrNotFound) {
		return nil, errors.New("there is no finding with this id")
	}
	if err != nil {
		return nil, x.lost("the finding", err)
	}
	return aireview.FindingView(f), nil
}

func (x *reviewSource) Logins(ctx context.Context, r aireview.Range) (any, error) {
	logins, more, err := security.Logins(ctx, x.sc, r.HostID, r.From, r.To, timelineLogLines)
	if err != nil {
		return nil, x.lost("the logins", err)
	}
	out := []map[string]any{}
	events := loginEvents(logins, nil)
	for _, e := range events[max(0, len(events)-reviewTimelineEvents):] {
		m := map[string]any{"time": formatTime(e.at), "type": e.Type, "user": e.Details["user"], "text": e.Title}
		if e.Address != "" {
			m["address"] = e.Address
		}
		if e.Count > 1 {
			m["count"], m["until"] = e.Count, e.Until
		}
		out = append(out, m)
	}
	return map[string]any{"host_id": r.HostID, "from": r.From, "to": r.To, "logins": out, "more": more || len(events) > len(out)}, nil
}
