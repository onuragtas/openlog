package aireview

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/onuragtas/openlog/internal/security"
)

// Range is a time range on one host.
type Range struct {
	HostID   string
	From, To time.Time
}

// LogQuery selects log lines of a host.
type LogQuery struct {
	Range
	Contains string
	Limit    int
}

// SensorQuery selects what the security sensor of a host recorded.
type SensorQuery struct {
	Range
	Kind     string // process, connection or "" for both
	Contains string
	Limit    int
}

// ElsewhereQuery looks for an address or a user name on every host.
type ElsewhereQuery struct {
	Value    string
	From, To time.Time
}

// Source answers the questions. An implementation is bound to one organization and one finding, and only reads; answers are encoded as
// JSON, masked and cut by the caller.
type Source interface {
	// Timeline is what openlog knows around a moment on the finding's subject.
	Timeline(ctx context.Context, at time.Time, before, after time.Duration) (any, error)
	Logs(ctx context.Context, q LogQuery) (any, error)
	SensorEvents(ctx context.Context, q SensorQuery) (any, error)
	Changes(ctx context.Context, r Range) (any, error)
	Elsewhere(ctx context.Context, q ElsewhereQuery) (any, error)
	// Decisions are what people decided about findings like this one.
	Decisions(ctx context.Context) (any, error)
	// OpenlogActivity is what openlog itself did on the host: scans, its agents, deployments it knows of.
	OpenlogActivity(ctx context.Context, r Range) (any, error)
	// Allowed is what people of the organization said is normal on a host, and where the programs on it come from.
	Allowed(ctx context.Context, hostID string) (any, error)

	// The rest is for questions, which do not start from a finding.

	// Hosts are the hosts whose name or id contains the text, "" = all.
	Hosts(ctx context.Context, contains string) (any, error)
	Findings(ctx context.Context, q FindingQuery) (any, error)
	Finding(ctx context.Context, id string) (any, error)
	Logins(ctx context.Context, r Range) (any, error)
	HostTimeline(ctx context.Context, hostID string, at time.Time, before, after time.Duration) (any, error)
	// HostName is what people call a host; "" = not known.
	HostName(ctx context.Context, id string) string
}

// FindingQuery selects findings.
type FindingQuery struct {
	Statuses, Severities []string
	HostID               string
	Contains             string
	Limit                int
}

// Limits of the questions.
const (
	maxRange        = 24 * time.Hour
	maxLines        = 100
	defaultLines    = 40
	defaultAround   = 15 * time.Minute
	maxSearchText   = 200
	minSearchText   = 2
	maxElsewhereAge = 14 * 24 * time.Hour
)

const (
	toolDecisions = "earlier_decisions"
	toolAllowed   = "allowed_here"
)

type tool struct {
	name, description string
	properties        map[string]any
	required          []string
	run               func(ctx context.Context, c *Case, in *toolInput) (any, error)
}

// toolInput is the input of every tool; each uses the part it declares.
type toolInput struct {
	At            string `json:"at"`
	MinutesBefore int    `json:"minutes_before"`
	MinutesAfter  int    `json:"minutes_after"`
	HostID        string `json:"host_id"`
	From          string `json:"from"`
	To            string `json:"to"`
	Contains      string `json:"contains"`
	Kind          string `json:"kind"`
	Value         string `json:"value"`
	Limit         int    `json:"limit"`

	Status   []string `json:"status"`
	Severity []string `json:"severity"`
	ID       string   `json:"id"`
}

func str(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
func number(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

var rangeProperties = map[string]any{
	"host_id": str("The host. Default: the host of the finding."),
	"from":    str("Start, RFC 3339 in UTC. Default: 15 minutes before the finding."),
	"to":      str("End, RFC 3339 in UTC, at most 24 hours after from. Default: 15 minutes after the finding."),
}

func with(extra map[string]any) map[string]any {
	out := map[string]any{}
	for _, m := range []map[string]any{rangeProperties, extra} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// tools is in a fixed order: the list is the start of every request, and a request that starts like the one before is read from the cache.
var tools = []tool{
	{"timeline", "What openlog knows around a moment on the host or service of the finding, in one list ordered by time: other findings, logins and sudo, " +
		"requests and errors of services, changes of packages, users and ports, deployments, sensor events. Start here.",
		map[string]any{"at": str("The moment, RFC 3339 in UTC. Default: the time of the finding."),
			"minutes_before": number("1 to 1440, default 15."), "minutes_after": number("1 to 1440, default 15.")}, nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			at, err := parseAt("at", in.At, c.At)
			if err != nil {
				return nil, err
			}
			return c.Source.Timeline(ctx, at, minutes(in.MinutesBefore), minutes(in.MinutesAfter))
		}},
	{"search_logs", "Log lines of one host in a time range, oldest first, from every source on it (journal, files, containers).",
		with(map[string]any{"contains": str("Only lines that contain this text, ignoring case: a user name, an address, a program."),
			"limit": number("1 to 100, default 40.")}), nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			r, err := in.hostRange(c)
			if err != nil {
				return nil, err
			}
			return c.Source.Logs(ctx, LogQuery{Range: r, Contains: clip(in.Contains), Limit: lines(in.Limit)})
		}},
	{"sensor_events", "Programs that were started on a host, with command line, parent program and the user who had logged in, and its outgoing connections. Only hosts " +
		"with openlog's security sensor have them; the answer says when this one has none.",
		with(map[string]any{"kind": map[string]any{"type": "string", "enum": []string{"process", "connection"}, "description": "Only these. Default: both."},
			"contains": str("Only events whose program, command line, user or address contains this text."), "limit": number("1 to 100, default 40.")}), nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			r, err := in.hostRange(c)
			if err != nil {
				return nil, err
			}
			if in.Kind != "" && in.Kind != "process" && in.Kind != "connection" {
				return nil, fmt.Errorf("kind must be process or connection")
			}
			return c.Source.SensorEvents(ctx, SensorQuery{Range: r, Kind: in.Kind, Contains: clip(in.Contains), Limit: lines(in.Limit)})
		}},
	{"host_changes", "What changed on a host in a time range: packages, users, groups, listening ports, services, kernel modules, and the deployments next to the changes.",
		with(nil), nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			r, err := in.hostRange(c)
			if err != nil {
				return nil, err
			}
			return c.Source.Changes(ctx, r)
		}},
	{"seen_elsewhere", "Where else in the organization an address or a user name appears: in the system logs and sensor events of every host, and in other findings.",
		map[string]any{"value": str("One IP address or one user name."), "from": str("Start, RFC 3339 in UTC, at most 14 days before to. Default: 7 days before the finding."),
			"to": str("End, RFC 3339 in UTC. Default: one hour after the finding.")}, []string{"value"},
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			v := strings.TrimSpace(in.Value)
			if len(v) < minSearchText || len(v) > maxSearchText || strings.ContainsAny(v, " \t\n") {
				return nil, fmt.Errorf("value must be one address or one user name")
			}
			from, to, err := timeRange(in.From, in.To, c.At.Add(-7*24*time.Hour), c.At.Add(time.Hour), maxElsewhereAge)
			if err != nil {
				return nil, err
			}
			return c.Source.Elsewhere(ctx, ElsewhereQuery{Value: v, From: from, To: to})
		}},
	{toolDecisions, "What people decided about earlier findings of the same rule or on the same host: closed, accepted with a reason, with their notes.",
		map[string]any{}, nil,
		func(ctx context.Context, c *Case, _ *toolInput) (any, error) { return c.Source.Decisions(ctx) }},
	{"openlog_activity", "Whether openlog itself caused this: its vulnerability scans of the host with the addresses they came from, its agents and sensor there, and " +
		"whether an address of the finding belongs to one of the organization's own hosts.",
		with(nil), nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			r, err := in.hostRange(c)
			if err != nil {
				return nil, err
			}
			return c.Source.OpenlogActivity(ctx, r)
		}},
	{toolAllowed, "What people of the organization entered in openlog as normal for a host: expected logins and sudo, allowed connections, accepted risks with their reasons, and " +
		"which programs and images on it their CI built. An entry covers exactly what it names. When nothing covers what the finding shows, say so.",
		map[string]any{"host_id": rangeProperties["host_id"]}, nil,
		func(ctx context.Context, c *Case, in *toolInput) (any, error) {
			host := in.HostID
			if host == "" && c.Finding != nil && c.Finding.Subject.Type == security.SubjectHost {
				host = c.Finding.Subject.ID
			}
			if host == "" {
				return nil, fmt.Errorf("name a host in host_id")
			}
			return c.Source.Allowed(ctx, host)
		}},
}

func toolParams(tools []tool) []anthropic.BetaToolUnionParam {
	out := make([]anthropic.BetaToolUnionParam, 0, len(tools))
	for _, t := range tools {
		out = append(out, anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{Name: t.name, Description: anthropic.String(t.description),
			InputSchema: anthropic.BetaToolInputSchemaParam{Properties: t.properties, Required: t.required, ExtraFields: map[string]any{"additionalProperties": false}}}})
	}
	return out
}

func lines(n int) int {
	if n <= 0 {
		return defaultLines
	}
	return min(n, maxLines)
}

func clip(s string) string { return security.Clean(s, maxSearchText) }

func parseAt(name, v string, def time.Time) (time.Time, error) {
	if v == "" {
		return def, nil
	}
	t, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		return t, fmt.Errorf("%s must be a time such as 2026-01-31T14:05:00Z", name)
	}
	return t.UTC(), nil
}

func timeRange(from, to string, defFrom, defTo time.Time, longest time.Duration) (time.Time, time.Time, error) {
	f, err := parseAt("from", from, defFrom)
	if err != nil {
		return f, f, err
	}
	t, err := parseAt("to", to, defTo)
	if err != nil {
		return f, t, err
	}
	if from != "" && to == "" && !t.After(f) {
		t = f.Add(defaultAround)
	}
	if to != "" && from == "" && !t.After(f) {
		f = t.Add(-defaultAround)
	}
	if !t.After(f) {
		return f, t, fmt.Errorf("to must be after from")
	}
	if t.Sub(f) > longest {
		return f, t, fmt.Errorf("the range is longer than %d hours", int(longest/time.Hour))
	}
	return f, t, nil
}

func (in *toolInput) hostRange(c *Case) (Range, error) {
	r := Range{HostID: in.HostID}
	if r.HostID == "" && c.Finding != nil && c.Finding.Subject.Type == security.SubjectHost {
		r.HostID = c.Finding.Subject.ID
	}
	if r.HostID == "" {
		return r, fmt.Errorf("name a host in host_id")
	}
	from, to := c.At.Add(-defaultAround), c.At.Add(defaultAround)
	if c.Finding == nil {
		from, to = c.At.Add(-maxRange), c.At
	}
	var err error
	r.From, r.To, err = timeRange(in.From, in.To, from, to, maxRange)
	return r, err
}

// call runs one tool. An error is for Claude to read, so it is either its own mistake or says no more than that the data is not there.
func (c *Case) call(ctx context.Context, name string, raw json.RawMessage) (any, error) {
	tools := c.tools()
	i := slices.IndexFunc(tools, func(t tool) bool { return t.name == name })
	if i < 0 {
		return nil, fmt.Errorf("there is no tool %q", security.Clean(name, 50))
	}
	var in toolInput
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, fmt.Errorf("the input does not match the schema")
		}
	}
	return tools[i].run(ctx, c, &in)
}
