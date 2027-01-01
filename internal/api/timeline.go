package api

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/security"
)

// The timeline of a finding (docs/contracts/security.md §9, D-164): what openlog knows about the same host, service or address in the
// minutes around it, in one list ordered by time. Being next to each other in time is all the entries have in common. The answer says
// so, and each entry says what connects it to the finding.
//
// Every source is one or two bounded queries of its own. One that fails or is cut does not take the others with it, and is named:
// an empty list must not read as "nothing happened" when nobody looked.

const (
	timelineWindow    = time.Hour
	timelineMinWindow = time.Minute
	timelineMaxWindow = 24 * time.Hour
	timelineLimit     = 300
	timelineMaxLimit  = 1000
	// timelinePerSource bounds what one source may add, so that a busy one leaves room for the others.
	timelinePerSource = 200
	timelineLogLines  = 5000
	// timelineRoutesBefore is how long a route must have been quiet to be new.
	timelineRoutesBefore = 7 * 24 * time.Hour
	timelineParallel     = 3
)

// Sources of a timeline.
const (
	tlFindings    = "findings"
	tlRequests    = "requests"
	tlErrors      = "errors"
	tlLogins      = "logins"
	tlChanges     = "changes"
	tlDeployments = "deployments"
	tlEvents      = "host_events"
)

var timelineSources = []string{tlFindings, tlRequests, tlErrors, tlLogins, tlChanges, tlDeployments, tlEvents}

// SetHostEvents gives the finding timeline what a sensor recorded. Must be called before Run.
func (s *Server) SetHostEvents(src security.HostEventSource) { s.hostEvents = src }

type timelineEventJSON struct {
	Time string `json:"time"`
	// Until is the end of something that repeated.
	Until *string `json:"until"`
	// NotBefore is set when only an interval is known: it happened between not_before and time.
	NotBefore *string `json:"not_before"`
	Source    string  `json:"source"`
	// Type says what it is; the consoles have a text for each.
	Type string `json:"type"`
	// Relation is what connects it to the finding: this (the finding itself), subject, host, service or address.
	Relation string `json:"relation"`
	// Title is text from the monitored system.
	Title     string            `json:"title"`
	Severity  string            `json:"severity"`
	Count     uint64            `json:"count"`
	Service   string            `json:"service"`
	Address   string            `json:"address"`
	TraceID   string            `json:"trace_id"`
	FindingID string            `json:"finding_id"`
	Details   map[string]string `json:"details"`

	at time.Time
}

type timelineSourceJSON struct {
	Source string `json:"source"`
	// Status: ok, none (does not apply to this finding), unavailable (openlog has no such data), failed.
	Status string `json:"status"`
	Count  int    `json:"count"`
	// Truncated: there was more than is shown.
	Truncated bool   `json:"truncated"`
	Message   string `json:"message"`
}

// timelineScope is what the sources look for.
type timelineScope struct {
	sc        *query.Scope
	hostID    string
	services  []hostdeploy.Service
	addresses []string
	from, to  time.Time
}

func (x *timelineScope) serviceNames() []string {
	out := []string{}
	for _, s := range x.services {
		if !slices.Contains(out, s.Name) {
			out = append(out, s.Name)
		}
	}
	return out
}

// anchor is the moment a timeline is about: the newest event, or when a state was first seen open.
func timelineAnchor(f *security.Finding) time.Time {
	if f.Kind == security.KindEvent {
		return f.LastSeenAt
	}
	return f.OpenedAt
}

// findingTimeline reads telemetry, so it is bound to a tenant like every read of it, and it is about a finding, so it needs the
// permission of one as well.
func (s *Server) findingTimeline(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	before, err := parseBoundedDuration(r, "before", timelineWindow, timelineMinWindow, timelineMaxWindow)
	if err != nil {
		return err
	}
	after, err := parseBoundedDuration(r, "after", timelineWindow, timelineMinWindow, timelineMaxWindow)
	if err != nil {
		return err
	}
	want, err := choices(r, "source", timelineSources...)
	if err != nil {
		return err
	}
	limit := timelineLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 {
			return badRequest("limit must be a positive integer")
		}
	}
	limit = min(limit, timelineMaxLimit, s.cfg.MaxRows)
	f, err := s.security.Get(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return securityError(err)
	}
	at := timelineAnchor(f)
	if v := r.URL.Query().Get("at"); v != "" {
		if at, err = parseTime(v); err != nil {
			return badRequest("at: %v", err)
		}
	}
	if err := s.security.AuditTimeline(r.Context(), p.OrgID, f, s.securityActor(r, p)); err != nil {
		return err
	}
	out, err := s.readTimeline(r.Context(), sc, p.OrgID, f, at, before, after, want, limit)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// readTimeline puts the timeline of a finding together; want limits it to some sources, empty = all.
func (s *Server) readTimeline(ctx context.Context, sc *query.Scope, orgID string, f *security.Finding, at time.Time, before, after time.Duration, want []string, limit int) (map[string]any, error) {
	x := &timelineScope{sc: sc, addresses: f.Addresses(), from: at.Add(-before), to: at.Add(after)}
	servicesErr := error(nil)
	switch f.Subject.Type {
	case security.SubjectHost:
		x.hostID = f.Subject.ID
		x.services, servicesErr = hostdeploy.Services(ctx, sc, x.hostID, x.from.Add(-24*time.Hour))
	case "service":
		x.services, servicesErr = s.namedService(ctx, sc, f.Subject.ID)
	}
	if servicesErr != nil {
		s.log.Warn("cannot read the services of a finding's subject", "finding_id", f.ID, "err", servicesErr)
	}

	type reader struct {
		name    string
		applies bool
		read    func(context.Context) ([]timelineEventJSON, bool, error)
	}
	// A service whose lookup failed still applies; its sources say that they failed and not that there is nothing to look at.
	lost := x.hostID == "" && servicesErr != nil
	onServices := x.hostID != "" || len(x.services) > 0 || lost
	needsServices := func(read func(context.Context) ([]timelineEventJSON, bool, error)) func(context.Context) ([]timelineEventJSON, bool, error) {
		if !lost {
			return read
		}
		return func(context.Context) ([]timelineEventJSON, bool, error) { return nil, false, servicesErr }
	}
	readers := []reader{
		{tlFindings, true, func(ctx context.Context) ([]timelineEventJSON, bool, error) {
			return s.timelineFindings(ctx, orgID, f, x)
		}},
		{tlRequests, onServices || len(x.addresses) > 0, needsServices(x.requests)},
		{tlErrors, onServices, needsServices(x.errors)},
		{tlLogins, x.hostID != "", func(ctx context.Context) ([]timelineEventJSON, bool, error) { return s.timelineLogins(ctx, x) }},
		{tlChanges, x.hostID != "", x.changes},
		{tlDeployments, onServices, func(ctx context.Context) ([]timelineEventJSON, bool, error) {
			if servicesErr != nil {
				return nil, false, servicesErr
			}
			return x.deployments(ctx)
		}},
		{tlEvents, x.hostID != "", func(ctx context.Context) ([]timelineEventJSON, bool, error) { return s.timelineHostEvents(ctx, x) }},
	}
	sources := make([]timelineSourceJSON, 0, len(readers))
	results := make([][]timelineEventJSON, len(readers))
	var wg sync.WaitGroup
	slots := make(chan struct{}, timelineParallel)
	for _, rd := range readers {
		if len(want) > 0 && !slices.Contains(want, rd.name) {
			continue
		}
		sources = append(sources, timelineSourceJSON{Source: rd.name, Status: "none"})
		i := len(sources) - 1
		switch {
		case !rd.applies:
			continue
		case rd.name == tlEvents && s.hostEvents == nil:
			sources[i].Status = "unavailable"
			continue
		}
		st := &sources[i] // here and not in the goroutine: the loop goes on appending, within the capacity
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			events, more, err := rd.read(ctx)
			if err != nil {
				ae := s.toAPIError(err)
				s.log.Warn("a source of a finding timeline failed", "source", rd.name, "finding_id", f.ID, "err", err)
				st.Status, st.Message = "failed", ae.message
				return
			}
			st.Status, st.Truncated = "ok", more
			if len(events) > timelinePerSource {
				events, st.Truncated = nearest(events, at, timelinePerSource), true
			}
			st.Count, results[i] = len(events), events
		}()
	}
	wg.Wait()
	if errors.Is(ctx.Err(), context.Canceled) { // when time ran out, what was read by then is still an answer
		return nil, ctx.Err()
	}

	events := slices.Concat(results...)
	truncated := len(events) > limit
	if truncated {
		events = nearest(events, at, limit)
	}
	slices.SortStableFunc(events, func(a, b timelineEventJSON) int { return a.at.Compare(b.at) })
	for i := range events {
		events[i].Time = formatTime(events[i].at)
		if events[i].Details == nil {
			events[i].Details = map[string]string{}
		}
	}
	if events == nil {
		events = []timelineEventJSON{}
	}
	names := x.serviceNames()
	addresses := x.addresses
	if addresses == nil {
		addresses = []string{}
	}
	return map[string]any{"finding_id": f.ID, "at": formatTime(at), "from": formatTime(x.from), "to": formatTime(x.to),
		// The one thing a reader must not lose, so it is part of the answer and not only of the documentation.
		"basis":  "correlation",
		"scope":  map[string]any{"host_id": x.hostID, "services": names, "addresses": addresses},
		"events": events, "truncated": truncated, "sources": sources}, nil
}

// nearest keeps the n events closest to at.
func nearest(events []timelineEventJSON, at time.Time, n int) []timelineEventJSON {
	slices.SortStableFunc(events, func(a, b timelineEventJSON) int { return cmp.Compare(a.at.Sub(at).Abs(), b.at.Sub(at).Abs()) })
	return events[:min(n, len(events))]
}

// namedService finds the namespaces and environments of a service a finding is about.
func (s *Server) namedService(ctx context.Context, sc *query.Scope, name string) ([]hostdeploy.Service, error) {
	rows, err := sc.Query(ctx, sc.From(query.ApmServices).Columns("service_name", "service_namespace", "deployment_environment").
		Where("service_name = {service:String}").Param("service", name).
		GroupBy("service_name", "service_namespace", "deployment_environment").Limit(20))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []hostdeploy.Service
	for rows.Next() {
		var x hostdeploy.Service
		if err := rows.Scan(&x.Name, &x.Namespace, &x.Environment); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ---- findings ----

func (s *Server) timelineFindings(ctx context.Context, orgID string, f *security.Finding, x *timelineScope) ([]timelineEventJSON, bool, error) {
	var out []timelineEventJSON
	in := func(t time.Time) bool { return !t.Before(x.from) && !t.After(x.to) }
	add := func(g *security.Finding, relation, typ, title string, at time.Time) {
		if in(at) {
			out = append(out, timelineEventJSON{at: at, Source: tlFindings, Type: typ, Relation: relation, Title: title, Severity: g.Severity, Count: 1,
				FindingID: g.ID, Details: map[string]string{"rule_id": g.RuleID, "source": g.Source}})
		}
	}
	for _, e := range f.Evidence {
		if f.Kind == security.KindEvent {
			add(f, "this", "finding_event", e.Text, e.At)
		}
	}
	if f.Kind == security.KindState {
		add(f, "this", "finding_opened", f.Title, f.OpenedAt)
	}
	others, err := s.security.Around(ctx, orgID, f, x.addresses, x.from, x.to, timelinePerSource+1)
	if err != nil {
		return nil, false, err
	}
	more := len(others) > timelinePerSource
	for i := range others {
		o := &others[i]
		relation := "address"
		if o.Subject.Type == f.Subject.Type && o.Subject.ID == f.Subject.ID {
			relation = "subject"
		}
		if o.Kind == security.KindEvent {
			add(o, relation, "finding_event", o.Title, o.FirstSeenAt)
			if !o.LastSeenAt.Equal(o.FirstSeenAt) {
				add(o, relation, "finding_event", o.Title, o.LastSeenAt)
			}
		} else {
			add(o, relation, "finding_opened", o.Title, o.OpenedAt)
		}
		if o.ResolvedAt != nil {
			add(o, relation, "finding_resolved", o.Title, *o.ResolvedAt)
		}
	}
	return out, more, nil
}

// ---- requests ----

// What makes a minute of requests worth showing. The numbers are of stored traces, so a sampled service needs more to reach them.
const (
	burstDenied  = 10 // 401 and 403
	burstMissing = 20 // 404
	burstFailed  = 10 // 5xx
)

// Paths nobody asks for in earnest. A request for one of the first group is a probe whatever the answer, and a successful answer is the
// interesting one; those of the second are ordinary pages of an application that has them, so only a refusal makes them a probe.
const (
	probePaths = `(?i)(/\.env|/\.git/|/\.aws/|/\.ssh/|/\.svn/|/etc/passwd|/proc/self|\.\./|%2e%2e(/|%2f)|/vendor/phpunit|/actuator/(env|heapdump)|/hnap1|/boaform|/cgi-bin/)`
	adminPaths = `(?i)(/wp-login\.php|/wp-admin|/xmlrpc\.php|/phpmyadmin|/server-status|/solr/admin|/manager/html|/console/login)`
	probeTools = `(?i)(sqlmap|nikto|nuclei|masscan|zgrab|gobuster|dirbuster|feroxbuster|wpscan|acunetix|nessus|openvas|nmap|ffuf|w3af|arachni)`
)

const (
	// spanPath is the path of a request without its query, which can hold a password reset token.
	spanPath = "cutQueryStringAndFragment(multiIf(attributes['url.path'] != '', attributes['url.path'], attributes['http.target'] != '', attributes['http.target'], " +
		"attributes['url.full'] != '', path(attributes['url.full']), path(attributes['http.url'])))"
	// spanTarget has the query, to look for a probe in and never to show.
	spanTarget = "concat(attributes['url.path'], ' ', attributes['url.query'], ' ', attributes['http.target'], ' ', attributes['url.full'], ' ', attributes['http.url'])"
	spanAgent  = "concat(attributes['user_agent.original'], attributes['http.user_agent'])"
	spanClient = "multiIf(attributes['client.address'] != '', attributes['client.address'], attributes['http.client_ip'] != '', attributes['http.client_ip'], " +
		"attributes['network.peer.address'] != '', attributes['network.peer.address'], attributes['net.sock.peer.addr'] != '', attributes['net.sock.peer.addr'], attributes['net.peer.ip'])"
)

// onSubject limits a read of spans to the finding's host, or to the service when it is about one.
func (x *timelineScope) onSubject(q *query.Select) *query.Select {
	q.Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64}) AND timestamp <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", x.from.UnixNano()).Param("t_to", x.to.UnixNano())
	if names := x.serviceNames(); len(names) > 0 { // the first column of the sorting key after the tenant
		q.Where("service_name IN {services:Array(String)}").Param("services", names)
	}
	if x.hostID != "" {
		q.Where("host_id = {host_id:String}").Param("host_id", x.hostID)
	}
	return q
}

func (x *timelineScope) relation() string {
	if x.hostID != "" {
		return "host"
	}
	return "service"
}

func (x *timelineScope) requests(ctx context.Context) ([]timelineEventJSON, bool, error) {
	var out []timelineEventJSON
	more := false
	if x.hostID != "" || len(x.services) > 0 {
		bursts, cut, err := x.requestBursts(ctx)
		if err != nil {
			return nil, false, err
		}
		routes, err := x.newRoutes(ctx)
		if err != nil {
			return nil, false, err
		}
		out, more = append(bursts, routes...), cut
	}
	if len(x.addresses) > 0 {
		from, cut, err := x.requestsFrom(ctx)
		if err != nil {
			return nil, false, err
		}
		out, more = append(out, from...), more || cut
	}
	return out, more, nil
}

// requestBursts reads the minutes in which a service refused, missed or failed unusually many requests, or was probed.
func (x *timelineScope) requestBursts(ctx context.Context) ([]timelineEventJSON, bool, error) {
	probe := "(match(" + spanTarget + ", {probe_paths:String}) OR match(" + spanAgent + ", {probe_tools:String}) OR (http_status_code >= 400 AND match(" + spanTarget + ", {admin_paths:String})))"
	q := x.onSubject(x.sc.From(query.Spans).Columns(
		"service_name AS svc", "toStartOfMinute(timestamp) AS minute", "min(timestamp) AS first_at", "max(timestamp) AS last_at",
		"countIf(http_status_code IN (401, 403)) AS denied", "countIf(http_status_code = 404) AS missing", "countIf(http_status_code >= 500) AS failed",
		"countIf("+probe+") AS probes", "countIf("+probe+" AND http_status_code >= 200 AND http_status_code < 300) AS answered",
		"argMaxIf(trace_id, http_status_code < 300, "+probe+") AS probe_trace", "argMaxIf("+spanPath+", http_status_code < 300, "+probe+") AS probe_path",
		"anyIf("+spanAgent+", match("+spanAgent+", {probe_tools:String})) AS tool",
		"anyIf(trace_id, http_status_code IN (401, 403)) AS denied_trace", "anyIf(trace_id, http_status_code = 404) AS missing_trace",
		"anyIf(trace_id, http_status_code >= 500) AS failed_trace",
		"anyIf("+spanClient+", "+probe+" OR http_status_code IN (401, 403, 404)) AS client")).
		Where("is_entry AND transaction_type = 'web'").
		Param("probe_paths", probePaths).Param("admin_paths", adminPaths).Param("probe_tools", probeTools).
		GroupBy("svc", "minute").
		Having("(denied >= "+strconv.Itoa(burstDenied)+" OR missing >= "+strconv.Itoa(burstMissing)+" OR failed >= "+strconv.Itoa(burstFailed)+" OR probes > 0)").
		OrderBy("answered DESC", "probes + denied + missing + failed DESC", "minute", "svc").Limit(timelinePerSource + 1)
	rows, err := x.sc.Query(ctx, q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []timelineEventJSON
	n := 0
	for rows.Next() {
		var (
			svc, probeTrace, probePath, tool, deniedTrace, missingTrace, failedTrace, client string
			minute, first, last                                                              time.Time
			denied, missing, failed, probes, answered                                        uint64
		)
		if err := rows.Scan(&svc, &minute, &first, &last, &denied, &missing, &failed, &probes, &answered, &probeTrace, &probePath, &tool,
			&deniedTrace, &missingTrace, &failedTrace, &client); err != nil {
			return nil, false, err
		}
		if n++; n > timelinePerSource {
			return out, true, nil
		}
		add := func(typ string, count uint64, trace string, details map[string]string) {
			e := timelineEventJSON{at: first, Source: tlRequests, Type: typ, Relation: x.relation(), Service: svc, Count: count, TraceID: trace,
				Address: foreign(client, 64), Details: details}
			if last.After(first) {
				until := formatTime(last)
				e.Until = &until
			}
			out = append(out, e)
		}
		if probes > 0 {
			add("request_probe", probes, probeTrace, map[string]string{"answered": strconv.FormatUint(answered, 10), "tool": foreign(tool, 200)})
			out[len(out)-1].Title = foreign(probePath, 300)
		}
		if denied >= burstDenied {
			add("status_burst", denied, deniedTrace, map[string]string{"status": "401, 403"})
		}
		if missing >= burstMissing {
			add("status_burst", missing, missingTrace, map[string]string{"status": "404"})
		}
		if failed >= burstFailed {
			add("status_burst", failed, failedTrace, map[string]string{"status": "5xx"})
		}
	}
	return out, false, rows.Err()
}

// newRoutes reads the routes that were asked for in the window and not once in the week before it, of services that were there then.
func (x *timelineScope) newRoutes(ctx context.Context) ([]timelineEventJSON, error) {
	names := x.serviceNames()
	if len(names) == 0 {
		return nil, nil
	}
	week := func(q *query.Select) *query.Select {
		return q.Where("service_name IN {services:Array(String)}").Param("services", names).Where("transaction_type = 'web'").
			Where("timestamp >= fromUnixTimestamp64Nano({t_week:Int64}) AND timestamp <= fromUnixTimestamp64Nano({t_to:Int64})").
			Param("t_week", x.from.Add(-timelineRoutesBefore).UnixNano()).Param("t_to", x.to.UnixNano()).Param("t_from", x.from.UnixNano())
	}
	const isNew = "min(timestamp) >= fromUnixTimestamp64Nano({t_from:Int64})"
	known := week(x.sc.From(query.ApmTransactions1m).Columns("service_name")).GroupBy("service_name").Having("NOT (" + isNew + ")")
	rows, err := x.sc.Query(ctx, week(x.sc.From(query.ApmTransactions1m).Columns("service_name", "transaction_name", "min(timestamp) AS first_at", "sum(samples) AS n")).
		WhereIn("service_name", known).GroupBy("service_name", "transaction_name").Having(isNew).OrderBy("first_at", "transaction_name").Limit(30))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []timelineEventJSON
	for rows.Next() {
		e := timelineEventJSON{Source: tlRequests, Type: "new_route", Relation: "service"}
		if err := rows.Scan(&e.Service, &e.Title, &e.at, &e.Count); err != nil {
			return nil, err
		}
		e.Title = foreign(e.Title, 300)
		out = append(out, e)
	}
	return out, rows.Err()
}

// requestsFrom reads the requests of the finding's addresses to any service of the organization.
func (x *timelineScope) requestsFrom(ctx context.Context) ([]timelineEventJSON, bool, error) {
	q := x.sc.From(query.Spans).Columns("service_name AS svc", "toStartOfMinute(timestamp) AS minute", spanClient+" AS client",
		"min(timestamp) AS first_at", "max(timestamp) AS last_at", "count() AS n", "countIf(http_status_code >= 400) AS refused", "any(trace_id) AS trace",
		"any("+spanPath+") AS sample_path").
		Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64}) AND timestamp <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", x.from.UnixNano()).Param("t_to", x.to.UnixNano()).
		Where("is_entry AND "+spanClient+" IN {addresses:Array(String)}").Param("addresses", x.addresses).
		GroupBy("svc", "minute", "client").OrderBy("n DESC", "minute", "svc", "client").Limit(timelinePerSource + 1)
	rows, err := x.sc.Query(ctx, q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []timelineEventJSON
	for rows.Next() {
		var minute, last time.Time
		var refused uint64
		e := timelineEventJSON{Source: tlRequests, Type: "address_requests", Relation: "address"}
		if err := rows.Scan(&e.Service, &minute, &e.Address, &e.at, &last, &e.Count, &refused, &e.TraceID, &e.Title); err != nil {
			return nil, false, err
		}
		if len(out) == timelinePerSource {
			return out, true, nil
		}
		if last.After(e.at) {
			until := formatTime(last)
			e.Until = &until
		}
		e.Title, e.Details = foreign(e.Title, 300), map[string]string{"refused": strconv.FormatUint(refused, 10)}
		out = append(out, e)
	}
	return out, false, rows.Err()
}

// foreign makes text of a monitored system safe to answer with: no control characters, no credentials, bounded.
func foreign(s string, max int) string {
	return security.Clean(security.Mask(strings.Join(strings.Fields(security.Clean(s, 4*max)), " ")), max)
}

// ---- errors ----

func (x *timelineScope) errors(ctx context.Context) ([]timelineEventJSON, bool, error) {
	q := x.onSubject(x.sc.From(query.Spans).Columns("service_name AS svc", "error_group_id AS gid", "min(timestamp) AS first_at", "max(timestamp) AS last_at",
		"count() AS n", "any(toString(error_type)) AS etype", "any(error_message) AS emsg", "any(trace_id) AS trace")).
		Where("error_group_id != 0").GroupBy("svc", "gid").OrderBy("n DESC", "gid").Limit(timelinePerSource + 1)
	rows, err := x.sc.Query(ctx, q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var (
		out  []timelineEventJSON
		ids  []string
		more bool
	)
	for rows.Next() {
		var gid uint64
		var last time.Time
		var etype, msg string
		e := timelineEventJSON{Source: tlErrors, Type: "error_group", Relation: x.relation()}
		if err := rows.Scan(&e.Service, &gid, &e.at, &last, &e.Count, &etype, &msg, &e.TraceID); err != nil {
			return nil, false, err
		}
		if len(out) == timelinePerSource {
			more = true
			break
		}
		if last.After(e.at) {
			until := formatTime(last)
			e.Until = &until
		}
		e.Title = foreign(msg, 300)
		e.Details = map[string]string{"error_type": foreign(etype, 200), "group_id": apm.GroupIDString(gid), "new": "false"}
		out, ids = append(out, e), append(ids, strconv.FormatUint(gid, 10))
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, more, err
	}
	// An error nobody had seen before the window says more than one that comes every day.
	rows2, err := x.sc.Query(ctx, x.sc.From(query.ApmErrorGroups).Columns("error_group_id AS gid", "min(first_seen) AS m_first").
		Where("toString(error_group_id) IN {ids:Array(String)}").Param("ids", ids).GroupBy("gid").Limit(len(ids)))
	if err != nil {
		return nil, false, err
	}
	defer rows2.Close()
	fresh := map[string]bool{}
	for rows2.Next() {
		var gid uint64
		var first time.Time
		if err := rows2.Scan(&gid, &first); err != nil {
			return nil, false, err
		}
		fresh[apm.GroupIDString(gid)] = !first.Before(x.from)
	}
	for i := range out {
		if fresh[out[i].Details["group_id"]] {
			out[i].Details["new"] = "true"
		}
	}
	return out, more, rows2.Err()
}

// ---- logins ----

func (s *Server) timelineLogins(ctx context.Context, x *timelineScope) ([]timelineEventJSON, bool, error) {
	logins, more, err := security.Logins(ctx, x.sc, x.hostID, x.from, x.to, timelineLogLines)
	if err != nil {
		return nil, false, err
	}
	return loginEvents(logins, x.addresses), more, nil
}

// loginEvents puts the failed logins of one address within ten minutes on one line: a guessing attack has thousands. logins are the
// newest first.
func loginEvents(logins []security.Login, addresses []string) []timelineEventJSON {
	type key struct {
		address string
		slot    int64
	}
	var out []timelineEventJSON
	failed := map[key]int{}
	users := map[key][]string{}
	for i := len(logins) - 1; i >= 0; i-- {
		l := logins[i]
		relation := "host"
		if l.Address != "" && slices.Contains(addresses, l.Address) {
			relation = "address"
		}
		if l.Kind == security.LoginFailed {
			k := key{l.Address, l.At.Unix() / 600}
			if !slices.Contains(users[k], l.User) && len(users[k]) < 10 {
				users[k] = append(users[k], l.User)
			}
			if j, ok := failed[k]; ok {
				until := formatTime(l.At)
				out[j].Count, out[j].Until = out[j].Count+1, &until
				out[j].Details["user"] = strings.Join(users[k], ", ")
				continue
			}
			failed[k] = len(out)
		}
		out = append(out, timelineEventJSON{at: l.At, Source: tlLogins, Type: l.Kind, Relation: relation, Title: l.Text, Address: l.Address, Count: 1,
			Details: map[string]string{"user": l.User}})
	}
	return out
}

// ---- changes, deployments, host events ----

func (x *timelineScope) changes(ctx context.Context) ([]timelineEventJSON, bool, error) {
	found, err := hostdeploy.Of(ctx, x.sc, x.services, x.from.Add(-hostdeploy.MaxInterval), x.to.Add(hostdeploy.MaxInterval))
	if err != nil {
		return nil, false, err
	}
	// The change happened between two snapshots, so the snapshot that shows it can be after the window.
	q := x.sc.From(query.InventoryChanges).Final().Columns("time AS at", "previous_time AS prev", "category AS cat", "item_key AS ikey", "kind AS knd", "explained_by AS exby").
		Where("host_id = {host_id:String}").Param("host_id", x.hostID).
		Where("time >= fromUnixTimestamp64Nano({t_from:Int64}) AND time <= fromUnixTimestamp64Nano({t_late:Int64}) AND previous_time <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", x.from.UnixNano()).Param("t_to", x.to.UnixNano()).Param("t_late", x.to.Add(24*time.Hour).UnixNano())
	changeRank(q, found)
	q.OrderBy("(exby != '') + during", "at", "cat", "ikey", "knd").Limit(timelinePerSource + 1)
	rows, err := x.sc.Query(ctx, q)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []timelineEventJSON
	for rows.Next() {
		var prev time.Time
		var category, kind, explained string
		var during uint8
		e := timelineEventJSON{Source: tlChanges, Type: "inventory_change", Relation: "host", Count: 1}
		if err := rows.Scan(&e.at, &prev, &category, &e.Title, &kind, &explained, &during); err != nil {
			return nil, false, err
		}
		if len(out) == timelinePerSource {
			return out, true, nil
		}
		since := formatTime(prev)
		e.Title, e.NotBefore = foreign(e.Title, 300), &since
		e.Details = map[string]string{"category": category, "kind": kind, "explained_by": foreign(explained, 200), "during_deployment": strconv.FormatBool(during == 1)}
		out = append(out, e)
	}
	return out, false, rows.Err()
}

func (x *timelineScope) deployments(ctx context.Context) ([]timelineEventJSON, bool, error) {
	found, err := hostdeploy.Of(ctx, x.sc, x.services, x.from, x.to)
	if err != nil {
		return nil, false, err
	}
	var out []timelineEventJSON
	for _, d := range found {
		out = append(out, timelineEventJSON{at: d.Time, Source: tlDeployments, Type: "deployment", Relation: "service", Service: d.Service, Count: 1,
			Title: foreign(d.Version, 200), Details: map[string]string{"previous_version": foreign(d.PreviousVersion, 200), "environment": d.Environment,
				"namespace": d.Namespace, "rollback": strconv.FormatBool(d.Rollback)}})
	}
	return out, false, nil
}

func (s *Server) timelineHostEvents(ctx context.Context, x *timelineScope) ([]timelineEventJSON, bool, error) {
	list, err := s.hostEvents.HostEvents(ctx, x.sc.Tenant(), x.hostID, x.from, x.to, timelinePerSource+1)
	if err != nil {
		return nil, false, err
	}
	more := len(list) > timelinePerSource
	var out []timelineEventJSON
	for _, h := range list[:min(len(list), timelinePerSource)] {
		e := timelineEventJSON{at: h.At, Source: tlEvents, Type: "host_" + h.Kind, Relation: "host", Title: foreign(h.Title, 500), Count: 1, Details: map[string]string{}}
		for k, v := range h.Attributes {
			e.Details[k] = foreign(v, 300)
			for _, a := range x.addresses {
				if v == a {
					e.Relation, e.Address = "address", a
				}
			}
		}
		out = append(out, e)
	}
	return out, more, nil
}
