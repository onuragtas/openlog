package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// The security sensor (docs/contracts/security-sensor.md, D-163): which hosts have one, what it reported, and the outbound allowlist. The
// permissions are those of the findings.

type sensorJSON struct {
	HostID   string `json:"host_id"`
	HostName string `json:"host_name"`
	// State is ok, silent or degraded.
	State          string  `json:"state"`
	FirstContactAt string  `json:"first_contact_at"`
	LastContactAt  string  `json:"last_contact_at"`
	StatusAt       *string `json:"status_at"`
	LearningUntil  *string `json:"learning_until"`
	UDPLearning    *string `json:"udp_learning_until"`
	OpenFindings   int     `json:"open_findings"`
	sensorevent.Status
}

type sensorCategoryJSON struct {
	Category   string `json:"category"`
	Files      int    `json:"files"`
	BaselineAt string `json:"baseline_at"`
	LastAt     string `json:"last_at"`
}

type sensorFileJSON struct {
	Category  string `json:"category"`
	Path      string `json:"path"`
	Type      string `json:"type"`
	Mode      string `json:"mode"`
	Owner     string `json:"owner"`
	Package   string `json:"package"`
	Pristine  bool   `json:"pristine"`
	ChangedAt string `json:"changed_at"`
}

// sensorCheckJSON is one check of how the host is set up.
type sensorCheckJSON struct {
	Check      string `json:"check"`
	ReportedAt string `json:"reported_at"`
	// CompletedAt is when it last ran to its end, null = never.
	CompletedAt  *string  `json:"completed_at"`
	Error        string   `json:"error"`
	Notes        []string `json:"notes"`
	OpenFindings int      `json:"open_findings"`
	// Controls are the settings of the check hardening; the score is how many of them are right.
	Controls []hardeningControlJSON `json:"controls,omitempty"`
}

type hardeningControlJSON struct {
	ID    string        `json:"id"`
	OK    bool          `json:"ok"`
	Value string        `json:"value"`
	Title security.Text `json:"title"`
	Fix   string        `json:"fix"`
}

type sensorDetailJSON struct {
	sensorJSON
	Categories   []sensorCategoryJSON `json:"categories"`
	ChangedFiles []sensorFileJSON     `json:"changed_files"`
	Checks       []sensorCheckJSON    `json:"checks"`
}

func sensorResponse(x *security.Sensor) sensorJSON {
	return sensorJSON{HostID: x.HostID, HostName: x.HostName, State: x.State, FirstContactAt: formatTime(x.FirstContactAt), LastContactAt: formatTime(x.LastContactAt),
		StatusAt: optTime(x.StatusAt), LearningUntil: optTime(x.LearningUntil), UDPLearning: optTime(x.UDPLearningUntil), OpenFindings: x.OpenFindings, Status: x.Status}
}

var sensorList = listSpec{columns: map[string]string{"name": "name"}, sort: "name", asc: map[string]bool{"name": true}, limit: 50, maxLimit: 200}

func (s *Server) listSensors(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := sensorList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	list, total, err := s.security.Sensors(r.Context(), p.OrgID, q, l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]sensorJSON, 0, len(list))
	for i := range list {
		out = append(out, sensorResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sensors": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) getSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, cats, files, err := s.security.Sensor(r.Context(), p.OrgID, r.PathValue("host_id"))
	if err != nil {
		return err
	}
	checks, err := s.security.Posture(r.Context(), p.OrgID, x.HostID)
	if err != nil {
		return err
	}
	out := sensorDetailJSON{sensorJSON: sensorResponse(x), Categories: []sensorCategoryJSON{}, ChangedFiles: []sensorFileJSON{}, Checks: []sensorCheckJSON{}}
	for _, c := range checks {
		x := sensorCheckJSON{Check: c.Check, ReportedAt: formatTime(c.ReportedAt), CompletedAt: optTime(c.CompleteAt), Error: c.Error, Notes: c.Notes, OpenFindings: c.Open}
		for _, k := range c.Controls {
			text := security.HardeningTextOf(k.ID)
			x.Controls = append(x.Controls, hardeningControlJSON{ID: k.ID, OK: k.OK, Value: k.Value, Title: text.Title, Fix: text.Fix})
		}
		out.Checks = append(out.Checks, x)
	}
	for _, c := range cats {
		out.Categories = append(out.Categories, sensorCategoryJSON{Category: c.Category, Files: c.Files, BaselineAt: formatTime(c.BaselineAt), LastAt: formatTime(c.LastAt)})
	}
	for _, f := range files {
		out.ChangedFiles = append(out.ChangedFiles, sensorFileJSON{Category: f.Category, Path: f.File.Path, Type: f.File.Type, Mode: f.File.Mode,
			Owner: f.File.Owner, Package: f.File.Package, Pristine: f.File.Pristine, ChangedAt: formatTime(f.ChangedAt)})
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) forgetSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.ForgetSensor(r.Context(), p.OrgID, r.PathValue("host_id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) resetSensorBaseline(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.ResetBaseline(r.Context(), p.OrgID, r.PathValue("host_id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- events ----

type sensorEventJSON struct {
	ID          string `json:"id"`
	At          string `json:"at"`
	HostID      string `json:"host_id"`
	Kind        string `json:"kind"`
	Program     string `json:"program"`
	CommandLine string `json:"command_line"`
	Parent      string `json:"parent"`
	User        string `json:"user"`
	LoginUser   string `json:"login_user"`
	RemoteIP    string `json:"remote_ip"`
	RemotePort  int    `json:"remote_port"`
	Protocol    string `json:"protocol"`
	Container   bool   `json:"container"`
	Count       int64  `json:"count"`
}

// listSensorEvents reads the programs a host started and the connections it opened, newest first.
func (s *Server) listSensorEvents(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	// wrap lets everybody in who may read telemetry, and these are command lines of other people's hosts.
	p, _ := auth.PrincipalFrom(r.Context())
	if p == nil {
		return &apiError{http.StatusForbidden, "permission_denied", "not allowed"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	w.Header().Set("Cache-Control", "no-store")
	q := r.URL.Query()
	host := q.Get("host_id")
	if host == "" {
		return badRequest("host_id is required")
	}
	kinds, err := choices(r, "kind", sensorevent.KindProcess, sensorevent.KindConnection)
	if err != nil {
		return err
	}
	if len(kinds) == 1 {
		kinds = security.SensorKinds(kinds[0])
	} else {
		kinds = security.SensorKinds("")
	}
	from, to, err := s.timeRange(r)
	if err != nil {
		return err
	}
	limit, err := intParam(r, "limit", 50, 200)
	if err != nil {
		return err
	}
	sel := sc.From(query.SecurityEvents).Columns("toUnixTimestamp64Milli(timestamp) AS ts", "event_id AS eid", "kind AS k", "detail AS d").
		Where("host_id = {host:String}").Param("host", host).Where("kind IN {kinds:Array(String)}").Param("kinds", kinds).
		Where("timestamp >= fromUnixTimestamp64Milli({t_from:Int64}) AND timestamp < fromUnixTimestamp64Milli({t_to:Int64})").
		Param("t_from", from.UnixMilli()).Param("t_to", to.UnixMilli())
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		if len(text) > 200 {
			return badRequest("q: at most 200 bytes")
		}
		sel.Where("(positionCaseInsensitiveUTF8(command_line, {q:String}) > 0 OR positionCaseInsensitiveUTF8(program, {q:String}) > 0 OR user_name = {q:String} OR peer_ip = {q:String})").
			Param("q", text)
	}
	rows, err := sc.Query(r.Context(), sel.OrderBy("ts DESC", "eid").Limit(limit+1))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []sensorEventJSON{}
	for rows.Next() {
		var (
			ts     int64
			detail string
			e      = sensorEventJSON{HostID: host}
		)
		if err := rows.Scan(&ts, &e.ID, &e.Kind, &detail); err != nil {
			return err
		}
		if e.Kind == sensorevent.KindDatagram {
			e.Kind = sensorevent.KindConnection
		}
		e.At = formatTime(time.UnixMilli(ts))
		// One struct reads both kinds: their fields have the same names where they mean the same.
		var d struct {
			sensorevent.Process
			RemoteIP   string `json:"remote_ip"`
			RemotePort int    `json:"remote_port"`
			Protocol   string `json:"protocol"`
		}
		if json.Unmarshal([]byte(detail), &d) == nil {
			e.Program, e.CommandLine, e.Parent, e.User, e.LoginUser = d.Program, d.CommandLine, d.Parent, d.User, d.LoginUser
			e.Protocol = d.Protocol
			e.RemoteIP, e.RemotePort, e.Container, e.Count = d.RemoteIP, d.RemotePort, d.Container, int64(max(1, d.Count))
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	more := len(out) > limit
	writeJSON(w, http.StatusOK, map[string]any{"events": slices.Clip(out[:min(len(out), limit)]), "has_more": more})
	return nil
}

// ---- outbound allowlist ----

type outboundRuleJSON struct {
	ID             string `json:"id"`
	HostID         string `json:"host_id"`
	Program        string `json:"program"`
	Destination    string `json:"destination"`
	Port           int    `json:"port"`
	Protocol       string `json:"protocol"`
	Decision       string `json:"decision"`
	Note           string `json:"note"`
	CreatedByEmail string `json:"created_by_email"`
	CreatedAt      string `json:"created_at"`
}

type outboundProposalJSON struct {
	HostID      string `json:"host_id"`
	Program     string `json:"program"`
	Destination string `json:"destination"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Hosts       int    `json:"hosts"`
	// Tool is shell, interpreter or download: decide about such a program one by one.
	Tool        string `json:"tool"`
	FirstSeenAt string `json:"first_seen_at"`
	LastSeenAt  string `json:"last_seen_at"`
}

func (s *Server) getOutbound(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	o, err := s.security.Outbound(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	rules := make([]outboundRuleJSON, 0, len(o.Rules))
	for _, x := range o.Rules {
		rules = append(rules, outboundRuleJSON{ID: x.ID, HostID: x.HostID, Program: x.Program, Destination: x.Destination, Port: x.Port, Protocol: x.Protocol, Decision: x.Decision,
			Note: x.Note, CreatedByEmail: x.CreatedBy, CreatedAt: formatTime(x.CreatedAt)})
	}
	proposals := make([]outboundProposalJSON, 0, len(o.Proposals))
	for _, x := range o.Proposals {
		proposals = append(proposals, outboundProposalJSON{HostID: x.HostID, Program: x.Program, Destination: x.Destination, Port: x.Port, Protocol: x.Protocol, Hosts: x.Hosts,
			Tool: x.Tool, FirstSeenAt: formatTime(x.FirstSeen), LastSeenAt: formatTime(x.LastSeen)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts_enabled": o.Alerts, "hosts_learning": o.Learning, "hosts_learning_udp": o.LearningUDP, "hosts_learned": o.LearnedHosts, "learned_counts": o.Learned,
		"rules": rules, "proposals": proposals})
	return nil
}

func (s *Server) decideOutbound(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Rules []struct {
			HostID      string `json:"host_id"`
			Program     string `json:"program"`
			Destination string `json:"destination"`
			Port        int    `json:"port"`
			Protocol    string `json:"protocol"`
			Decision    string `json:"decision"`
			Note        string `json:"note"`
		} `json:"rules"`
	}
	if err := decodeJSONLimit(r, &in, 1<<20); err != nil {
		return err
	}
	rules := make([]security.OutboundRule, len(in.Rules))
	for i, x := range in.Rules {
		rules[i] = security.OutboundRule{HostID: x.HostID, Program: x.Program, Destination: x.Destination, Port: x.Port, Protocol: x.Protocol, Decision: x.Decision, Note: x.Note}
	}
	if err := s.security.DecideOutbound(r.Context(), p.OrgID, rules, s.securityActor(r, p)); err != nil {
		return err
	}
	return s.getOutbound(w, r, p)
}

func (s *Server) deleteOutbound(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteOutbound(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) setOutboundAlerts(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled *bool `json:"enabled"`
		// Learned is left out by consoles that do not know it: what was learned then counts.
		Learned *bool `json:"learned_counts"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return badRequest("enabled is required")
	}
	if err := s.security.SetOutboundAlerts(r.Context(), p.OrgID, *in.Enabled, in.Learned == nil || *in.Learned, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
