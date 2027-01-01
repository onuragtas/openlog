package api

import (
	"context"
	"errors"
	"slices"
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
	f     *security.Finding
}

// ReviewSource makes the source of a review.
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
		x.s.log.Warn("a question of a security review failed", "what", what, "finding_id", x.f.ID, "err", err)
	}
	return &aireview.Unavailable{What: what}
}

// reviewTimelineEvents keeps a timeline inside what one answer may hold.
const reviewTimelineEvents = 60

func (x *reviewSource) Timeline(ctx context.Context, at time.Time, before, after time.Duration) (any, error) {
	out, err := x.s.readTimeline(ctx, x.sc, x.orgID, x.f, at, before, after, nil, reviewTimelineEvents)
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
		if f.ID != x.f.ID {
			findings = append(findings, map[string]any{"title": f.Title, "item": f.Item, "subject": f.Subject, "severity": f.Severity, "status": f.Status, "last_seen": f.LastSeenAt})
		}
	}
	return map[string]any{"value": q.Value, "from": q.From, "to": q.To, "hosts": hosts, "findings_that_name_it": findings, "more_findings": total > len(found)}, nil
}

func (x *reviewSource) Decisions(ctx context.Context) (any, error) {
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
