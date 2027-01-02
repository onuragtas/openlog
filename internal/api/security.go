package api

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Security findings (docs/contracts/security.md, D-161). Reading needs security.read and changing security.write, both of which are an
// admin's by default; a scanner sends its results with a key that can do only that.

// maxResultsBody bounds one request of scanner results.
const maxResultsBody = 16 << 20

// SetSecurity enables /api/v1/security/*. Must be called before Run.
func (s *Server) SetSecurity(store *security.Store) {
	s.security = store
	s.rulePreviews = security.NewRulePreviewer(store, security.ClickHouseLogs{DB: s.db}, security.ClickHouseSensor{DB: s.db})
	s.srv.Handler = s.Handler()
}

func (s *Server) securityRoutes(mux *http.ServeMux) {
	if s.security == nil || s.accounts == nil {
		return
	}
	route := func(pattern string, act auth.Action, h accountFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			if ae := authorize(p, act); ae != nil {
				writeError(rec, ae)
				return
			}
			if err := h(rec, r, p); err != nil {
				s.writeAccountError(rec, pattern, securityError(err))
			}
		}))
	}
	route("GET /api/v1/security/findings", auth.ActReadSecurity, s.listFindings)
	route("GET /api/v1/security/findings/{id}", auth.ActReadSecurity, s.getFinding)
	mux.Handle("GET /api/v1/security/findings/{id}/timeline", s.wrap("GET /api/v1/security/findings/{id}/timeline", s.findingTimeline)) // timeline.go
	mux.Handle("GET /api/v1/security/compliance", s.wrap("GET /api/v1/security/compliance", s.securityCompliance))                      // compliance.go
	route("POST /api/v1/security/findings/status", auth.ActWriteSecurity, s.setFindingStatus)
	route("PUT /api/v1/security/findings/{id}/assignee", auth.ActWriteSecurity, s.assignFinding)
	route("POST /api/v1/security/findings/{id}/notes", auth.ActWriteSecurity, s.addFindingNote)
	route("POST /api/v1/security/findings/{id}/exception", auth.ActWriteSecurity, s.createSecurityException)
	route("GET /api/v1/security/exceptions", auth.ActReadSecurity, s.listSecurityExceptions)
	route("DELETE /api/v1/security/exceptions/{id}", auth.ActWriteSecurity, s.revokeSecurityException)
	route("GET /api/v1/security/rules", auth.ActReadSecurity, s.listSecurityRules)
	route("POST /api/v1/security/rules", auth.ActWriteSecurity, s.createSecurityRule)
	route("PUT /api/v1/security/rules/{id}", auth.ActWriteSecurity, s.updateSecurityRule)
	route("PUT /api/v1/security/rules/{id}/enabled", auth.ActWriteSecurity, s.enableSecurityRule)
	route("DELETE /api/v1/security/rules/{id}", auth.ActWriteSecurity, s.deleteSecurityRule)
	route("GET /api/v1/security/settings", auth.ActReadSecurity, s.getSecuritySettings)
	route("PUT /api/v1/security/settings", auth.ActWriteSecurity, s.updateSecuritySettings)
	route("GET /api/v1/security/scans", auth.ActReadSecurity, s.listSecurityScans)
	// security_sensor.go (D-163)
	route("GET /api/v1/security/sensors", auth.ActReadSecurity, s.listSensors)
	route("GET /api/v1/security/sensors/{host_id}", auth.ActReadSecurity, s.getSensor)
	route("DELETE /api/v1/security/sensors/{host_id}", auth.ActWriteSecurity, s.forgetSensor)
	route("POST /api/v1/security/sensors/{host_id}/baseline", auth.ActWriteSecurity, s.resetSensorBaseline)
	mux.Handle("GET /api/v1/security/events", s.wrap("GET /api/v1/security/events", s.listSensorEvents)) // reads ClickHouse; checks security.read itself
	mux.Handle("GET /api/v1/security/coverage", s.wrap("GET /api/v1/security/coverage", s.securityCoverage))
	mux.Handle("GET /api/v1/security/report", s.wrap("GET /api/v1/security/report", s.securityReport)) // security_report.go (D-195)
	mux.Handle("GET /api/v1/security/log", s.wrap("GET /api/v1/security/log", s.securityLog))          // security_operations.go; checks security.read itself
	route("GET /api/v1/security/outbound", auth.ActReadSecurity, s.getOutbound)
	route("POST /api/v1/security/outbound/rules", auth.ActWriteSecurity, s.decideOutbound)
	route("DELETE /api/v1/security/outbound/rules/{id}", auth.ActWriteSecurity, s.deleteOutbound)
	route("PUT /api/v1/security/outbound/alerts", auth.ActWriteSecurity, s.setOutboundAlerts)
	route("POST /api/v1/security/results", auth.ActIngestFindings, s.ingestResults)
	route("POST /api/v1/security/results/sarif", auth.ActIngestFindings, s.ingestSARIF)
	s.ruleFormRoutes(mux, route)  // security_rule_form.go (D-197)
	s.hostWatchRoutes(mux, route) // security_host.go (D-186)
	s.learningRoutes(route)       // security_learning.go (D-183)
	s.checkRoutes(route)          // security_checks.go (D-175)
	s.machineRoutes(route)        // machines.go (D-179)
	s.scannerRoutes(mux, route)   // scanner.go
	s.dmarcRoutes(route)          // security_dmarc.go (D-176)
	s.originRoutes(route)         // security_origin.go (D-176)
	s.reviewRoutes(route)         // security_review.go
	s.reviewerRoutes(mux)         // security_reviewer.go: the side of openlog-reviewer (D-184)
	s.blockRoutes(mux, route)     // blocks.go
	s.attackRoutes(route)         // security_attacks.go
	s.operationRoutes(route)      // security_operations.go (D-185)
}

func securityError(err error) error {
	var ve *security.ValidationError
	switch {
	case errors.As(err, &ve):
		return &apiError{http.StatusBadRequest, "invalid_argument", ve.Error()}
	case errors.Is(err, security.ErrUnknownOwner):
		return &apiError{http.StatusBadRequest, "invalid_argument", err.Error()}
	case errors.Is(err, security.ErrNotFound):
		return notFound("not found")
	case errors.Is(err, security.ErrStaleRun), errors.Is(err, security.ErrRunFinished):
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	case errors.Is(err, security.ErrConflict):
		return &apiError{http.StatusConflict, "failed_precondition", "the finding, exception or rule is not in a state that allows this"}
	case errors.Is(err, security.ErrLimit):
		return &apiError{http.StatusConflict, "failed_precondition", "the organization already has the maximum number of rules; delete some first"}
	}
	return err
}

func (s *Server) securityActor(r *http.Request, p *auth.Principal) security.Actor {
	return security.Actor{UserID: p.UserID, Email: p.Email, IP: s.accounts.Meta(r).IP, APIKeyID: p.APIKeyID, APIKeyName: p.APIKeyName,
		Device: p.DeviceName, Elevated: p.Elevated()}
}

// ---- response shapes ----

type securityEvidenceJSON struct {
	At         string            `json:"at"`
	Text       string            `json:"text"`
	Attributes map[string]string `json:"attributes"`
}

type securityHistoryJSON struct {
	At         string         `json:"at"`
	Kind       string         `json:"kind"`
	ActorEmail string         `json:"actor_email"`
	APIKeyName string         `json:"actor_api_key_name"`
	Note       string         `json:"note"`
	Details    map[string]any `json:"details"`
}

type securityExceptionJSON struct {
	ID              string            `json:"id"`
	FindingID       string            `json:"finding_id"`
	FindingTitle    string            `json:"finding_title,omitempty"`
	FindingSeverity string            `json:"finding_severity,omitempty"`
	Subject         *security.Subject `json:"subject,omitempty"`
	Reason          string            `json:"reason"`
	OwnerUserID     string            `json:"owner_user_id"`
	OwnerEmail      string            `json:"owner_email"`
	CreatedByEmail  string            `json:"created_by_email,omitempty"`
	CreatedAt       string            `json:"created_at"`
	ExpiresAt       string            `json:"expires_at"`
	EndedAt         *string           `json:"ended_at"`
	EndReason       string            `json:"end_reason"`
}

type findingJSON struct {
	ID             string                 `json:"id"`
	Source         string                 `json:"source"`
	RuleID         string                 `json:"rule_id"`
	Kind           string                 `json:"kind"`
	Severity       string                 `json:"severity"`
	Title          string                 `json:"title"`
	Subject        security.Subject       `json:"subject"`
	Item           string                 `json:"item"`
	Status         string                 `json:"status"`
	AssigneeUserID string                 `json:"assignee_user_id"`
	AssigneeEmail  string                 `json:"assignee_email"`
	FirstSeenAt    string                 `json:"first_seen_at"`
	LastSeenAt     string                 `json:"last_seen_at"`
	Occurrences    int64                  `json:"occurrences"`
	OpenedAt       string                 `json:"opened_at"`
	DueAt          *string                `json:"due_at"`
	Overdue        bool                   `json:"overdue"`
	Exception      *securityExceptionJSON `json:"exception"`
	// Notice has to be shown with the finding: the licence of the data it was made from asks for it.
	Notice string `json:"notice,omitempty"`
	// Deployments are those in whose window every change this finding reports happened. They say nothing about its cause.
	Deployments []security.Deployment `json:"deployments"`
	// AttackID is the attack it belongs to, "" = none.
	AttackID string `json:"attack_id"`
	// MaxExceptionDays is how long its risk may be accepted for.
	MaxExceptionDays int `json:"max_exception_days"`
}

// openVASNotice is what the Open Database License (§4.3) asks of whoever shows something made from the database. Keep the link.
const openVASNotice = "Contains information from the Greenbone Community Feed by Greenbone AG, which is made available under the Open Database License (ODbL) 1.0: https://opendatacommons.org/licenses/odbl/1-0/"

func findingNotice(source string) string {
	if source == security.ScannerName(scantarget.ScanOpenVAS) {
		return openVASNotice
	}
	return ""
}

type findingDetailJSON struct {
	findingJSON
	Description         string                 `json:"description"`
	Remediation         string                 `json:"remediation"`
	References          []string               `json:"references"`
	Scope               string                 `json:"scope"`
	HostVerified        *bool                  `json:"host_verified"`
	ReopenCount         int                    `json:"reopen_count"`
	AcknowledgedAt      *string                `json:"acknowledged_at"`
	AcknowledgedByEmail string                 `json:"acknowledged_by_email"`
	ResolvedAt          *string                `json:"resolved_at"`
	ResolvedByEmail     string                 `json:"resolved_by_email"`
	ResolveReason       string                 `json:"resolve_reason"`
	Evidence            []securityEvidenceJSON `json:"evidence"`
	History             []securityHistoryJSON  `json:"history"`
	// Blockable are the addresses on the internet that the finding names; the console offers to block them.
	Blockable []string `json:"blockable_addresses"`
	// AllowKind: it is about something that can be marked as expected with POST .../allow.
	AllowKind string `json:"allow_kind"`
	// Context is what was known when it opened, Addresses what is known about the addresses in it now.
	Context   map[string]string `json:"context"`
	Addresses []addressJSON     `json:"addresses"`
	// Expectable is the entry "this is expected" would add; null = the finding is about something that cannot be expected.
	Expectable *expectableJSON `json:"expectable"`
}

func exceptionResponse(e *security.Exception) *securityExceptionJSON {
	if e == nil {
		return nil
	}
	out := &securityExceptionJSON{ID: e.ID, FindingID: e.FindingID, FindingTitle: e.FindingTitle, FindingSeverity: e.Severity, Reason: e.Reason,
		OwnerUserID: e.OwnerID, OwnerEmail: e.OwnerEmail, CreatedByEmail: e.CreatedByEmail, CreatedAt: formatTime(e.CreatedAt),
		ExpiresAt: formatTime(e.ExpiresAt), EndedAt: optTime(e.EndedAt), EndReason: e.EndReason}
	if e.Subject.Type != "" {
		out.Subject = &e.Subject
	}
	return out
}

func findingResponse(f *security.Finding) findingJSON {
	deployments := f.Deployments
	if deployments == nil {
		deployments = []security.Deployment{}
	}
	return findingJSON{ID: f.ID, Source: f.Source, RuleID: f.RuleID, Kind: f.Kind, Severity: f.Severity, Title: f.Title, Subject: f.Subject, Item: f.Item,
		Status: f.Status, AssigneeUserID: f.AssigneeID, AssigneeEmail: f.AssigneeEmail, FirstSeenAt: formatTime(f.FirstSeenAt),
		LastSeenAt: formatTime(f.LastSeenAt), Occurrences: f.Occurrences, OpenedAt: formatTime(f.OpenedAt), DueAt: optTime(f.DueAt), Overdue: f.Overdue,
		Exception: exceptionResponse(f.Exception), Deployments: deployments, Notice: findingNotice(f.Source),
		AttackID: f.AttackID, MaxExceptionDays: int(security.MaxExceptionOf(f.RuleID).Hours() / 24)}
}

func findingDetailResponse(f *security.Finding) findingDetailJSON {
	out := findingDetailJSON{findingJSON: findingResponse(f), Description: f.Description, Remediation: f.Remediation, References: f.References,
		Scope: f.Scope, HostVerified: f.HostVerified, ReopenCount: f.ReopenCount, AcknowledgedAt: optTime(f.AcknowledgedAt),
		AcknowledgedByEmail: f.AcknowledgedBy, ResolvedAt: optTime(f.ResolvedAt), ResolvedByEmail: f.ResolvedByEmail, ResolveReason: f.ResolveReason,
		Evidence: []securityEvidenceJSON{}, History: []securityHistoryJSON{}, Context: f.Context, Addresses: []addressJSON{}, Blockable: f.BlockableAddresses(),
		AllowKind: f.AllowKind(), Expectable: expectableResponse(f)}
	for _, e := range f.Evidence {
		attrs := e.Attributes
		if attrs == nil {
			attrs = map[string]string{}
		}
		out.Evidence = append(out.Evidence, securityEvidenceJSON{At: formatTime(e.At), Text: e.Text, Attributes: attrs})
	}
	for _, h := range f.History {
		out.History = append(out.History, securityHistoryJSON{At: formatTime(h.At), Kind: h.Kind, ActorEmail: h.ActorEmail, APIKeyName: h.APIKeyName,
			Note: h.Note, Details: h.Details})
	}
	return out
}

// ---- findings ----

var findingList = listSpec{columns: security.FindingSorts, sort: "severity", asc: map[string]bool{"due": true, "title": true, "subject": true},
	limit: 50, maxLimit: 200}

// choices splits a comma-separated parameter and checks every value.
func choices(r *http.Request, name string, allowed ...string) ([]string, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	out := strings.Split(v, ",")
	for _, x := range out {
		if !slices.Contains(allowed, x) {
			return nil, badRequest("%s must be one or more of %s", name, strings.Join(allowed, ", "))
		}
	}
	return out, nil
}

func (s *Server) listFindings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := findingList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := security.Filter{Source: q.Get("source"), RuleID: q.Get("rule_id"), SubjectType: q.Get("subject_type"), SubjectID: q.Get("subject_id"),
		AssigneeID: q.Get("assignee_user_id"), Query: strings.TrimSpace(q.Get("q")), Sort: l.sort, Asc: l.asc, Limit: l.limit, Offset: l.offset}
	if f.Statuses, err = choices(r, "status", security.StatusOpen, security.StatusAcknowledged, security.StatusAccepted, security.StatusResolved); err != nil {
		return err
	}
	if f.Severities, err = choices(r, "severity", security.Severities...); err != nil {
		return err
	}
	kind, err := choices(r, "kind", security.KindEvent, security.KindState)
	if err != nil {
		return err
	}
	if len(kind) == 1 {
		f.Kind = kind[0]
	}
	switch q.Get("overdue") {
	case "", "false":
	case "true":
		f.Overdue = true
	default:
		return badRequest("overdue must be true or false")
	}
	if len(f.Query) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	list, total, err := s.security.List(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	sum, err := s.security.Summary(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]findingJSON, 0, len(list))
	for i := range list {
		out = append(out, findingResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"findings": out, "total": total, "has_more": l.offset+len(out) < total,
		"summary": map[string]any{"by_status": sum.ByStatus, "by_severity": sum.BySeverity, "overdue": sum.Overdue, "sources": sum.Sources}})
	return nil
}

func (s *Server) getFinding(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	f, err := s.security.View(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	s.writeFindingDetail(w, r, p, f)
	return nil
}

func (s *Server) writeFindingDetail(w http.ResponseWriter, r *http.Request, p *auth.Principal, f *security.Finding) {
	out := findingDetailResponse(f)
	out.Addresses = s.findingAddresses(r.Context(), p, f)
	writeJSON(w, http.StatusOK, out)
}

// writeFinding answers a change with the finding as it is now. The change itself is audited, so this is not a second view.
func (s *Server) writeFinding(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	f, err := s.security.Get(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	s.writeFindingDetail(w, r, p, f)
	return nil
}

func (s *Server) setFindingStatus(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
		Note   string   `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	changed, err := s.security.SetStatus(r.Context(), p.OrgID, in.IDs, in.Status, in.Note, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"changed": changed})
	return nil
}

func (s *Server) assignFinding(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		UserID string `json:"user_id"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.security.Assign(r.Context(), p.OrgID, r.PathValue("id"), in.UserID, s.securityActor(r, p)); err != nil {
		return err
	}
	return s.writeFinding(w, r, p)
}

func (s *Server) addFindingNote(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Note string `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.security.AddNote(r.Context(), p.OrgID, r.PathValue("id"), in.Note, s.securityActor(r, p)); err != nil {
		return err
	}
	return s.writeFinding(w, r, p)
}

// ---- exceptions ----

func (s *Server) createSecurityException(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Reason      string `json:"reason"`
		OwnerUserID string `json:"owner_user_id"`
		ExpiresAt   string `json:"expires_at"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.ExpiresAt == "" {
		return badRequest("expires_at is required; there are no permanent exceptions")
	}
	at, err := parseTime(in.ExpiresAt)
	if err != nil {
		return badRequest("expires_at: %v", err)
	}
	e, err := s.security.CreateException(r.Context(), p.OrgID, r.PathValue("id"), in.Reason, in.OwnerUserID, at, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, exceptionResponse(e))
	return nil
}

var exceptionList = listSpec{columns: map[string]string{"expires": "expires"}, sort: "expires", limit: 50, maxLimit: 200}

func (s *Server) listSecurityExceptions(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := exceptionList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	state, err := choices(r, "state", "active", "ended")
	if err != nil {
		return err
	}
	list, total, err := s.security.ListExceptions(r.Context(), p.OrgID, len(state) == 1 && state[0] == "ended", l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]*securityExceptionJSON, 0, len(list))
	for i := range list {
		out = append(out, exceptionResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"exceptions": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) revokeSecurityException(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.RevokeException(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- rules ----

type securityRuleJSON struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Builtin     bool   `json:"builtin"`
	// Category is empty for a rule over the log, else the kind of sensor events it reads. Tags name ATT&CK techniques.
	Category  string   `json:"category"`
	Tags      []string `json:"tags"`
	Enabled   bool     `json:"enabled"`
	LearnDays int      `json:"learn_days"`
	// ExpectedKind is set for a rule with expected entries and a strict mode (security_learning.go).
	ExpectedKind   string   `json:"expected_kind"`
	Strict         bool     `json:"strict"`
	StrictSeverity string   `json:"strict_severity"`
	References     []string `json:"references"`
	FalsePositives []string `json:"false_positives"`
	Source         string   `json:"source"`
	OpenFindings   int      `json:"open_findings"`
	// Error says why a stored rule is not evaluated.
	Error          string  `json:"error"`
	UpdatedByEmail string  `json:"updated_by_email"`
	UpdatedAt      *string `json:"updated_at"`
}

func ruleResponse(v *security.RuleView) securityRuleJSON {
	out := securityRuleJSON{ID: v.ID, Title: v.ID, Builtin: v.Builtin, Enabled: v.Enabled, Source: v.Source, OpenFindings: v.Findings, Error: v.Error,
		UpdatedByEmail: v.UpdatedByEmail, UpdatedAt: optTime(v.UpdatedAt), References: []string{}, FalsePositives: []string{}, Tags: []string{},
		Strict: v.StrictSince != nil, StrictSeverity: v.StrictSeverity}
	if r := v.Rule; r != nil {
		out.Category, out.Tags = r.Category, append(out.Tags, r.Tags...)
		out.Title, out.Description, out.Severity = r.Title, r.Description, r.Severity
		out.References, out.FalsePositives = append(out.References, r.References...), append(out.FalsePositives, r.FalsePositives...)
		if r.Learn != nil {
			out.LearnDays = r.Learn.Days
		}
		if r.Expected != nil {
			out.ExpectedKind = r.Expected.Kind
		}
	}
	return out
}

func (s *Server) listSecurityRules(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.ListRules(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	streams, err := s.security.Streams(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]securityRuleJSON, 0, len(list))
	for i := range list {
		out = append(out, ruleResponse(&list[i]))
	}
	status := make([]map[string]any, 0, len(streams))
	for _, x := range streams {
		status = append(status, map[string]any{"stream": x.Stream, "evaluated_to": optTime(x.EvaluatedTo), "last_run_at": optTime(x.LastRunAt), "last_error": x.LastError})
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": out, "evaluation": status})
	return nil
}

func (s *Server) saveSecurityRule(w http.ResponseWriter, r *http.Request, p *auth.Principal, id string) error {
	var in struct {
		Source string `json:"source"`
	}
	if err := decodeJSONLimit(r, &in, 2*security.MaxRuleBytes); err != nil {
		return err
	}
	rule, err := s.security.SaveRule(r.Context(), p.OrgID, id, in.Source, id == "", s.securityActor(r, p))
	if errors.Is(err, security.ErrConflict) {
		return &apiError{http.StatusConflict, "already_exists", "a rule with this id exists"}
	}
	if err != nil {
		return err
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	list, err := s.security.ListRules(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	for i := range list {
		if list[i].ID == rule.ID {
			writeJSON(w, status, ruleResponse(&list[i]))
			return nil
		}
	}
	return notFound("the rule was deleted in the meantime")
}

func (s *Server) createSecurityRule(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.saveSecurityRule(w, r, p, "")
}

func (s *Server) updateSecurityRule(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.saveSecurityRule(w, r, p, r.PathValue("id"))
}

func (s *Server) enableSecurityRule(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return badRequest("enabled is required")
	}
	if err := s.security.SetRuleEnabled(r.Context(), p.OrgID, r.PathValue("id"), *in.Enabled, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) deleteSecurityRule(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteRule(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- settings and scans ----

type securitySettingsJSON struct {
	FixDays        map[string]int `json:"fix_days"`
	ChannelIDs     []string       `json:"channel_ids"`
	DigestEnabled  bool           `json:"digest_enabled"`
	DigestHour     int            `json:"digest_hour"`
	DigestTimezone string         `json:"digest_timezone"`
	// Left out by consoles that do not know them, which changes nothing.
	DigestDaily *bool     `json:"digest_daily"`
	DecoyUsers  *[]string `json:"decoy_users"`
	Language    *string   `json:"language"`
	LogKeepDays *int      `json:"log_keep_days"`
	// NotifySeverity is the mildest severity sent at once. A request without it keeps the stored one.
	NotifySeverity string `json:"notify_severity"`
}

func securitySettingsResponse(x *security.Settings) securitySettingsJSON {
	return securitySettingsJSON{FixDays: x.FixDays, ChannelIDs: x.ChannelIDs, DigestEnabled: x.DigestEnabled, DigestHour: x.DigestHour, DigestTimezone: x.DigestTimezone,
		DigestDaily: &x.DigestDaily, DecoyUsers: &x.DecoyUsers, Language: &x.Language, LogKeepDays: &x.LogKeepDays, NotifySeverity: x.NotifySeverity}
}

func (s *Server) getSecuritySettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, err := s.security.Settings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, securitySettingsResponse(x))
	return nil
}

func (s *Server) updateSecuritySettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in securitySettingsJSON
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	old, err := s.security.Settings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	set := security.Settings{FixDays: in.FixDays, ChannelIDs: in.ChannelIDs, DigestEnabled: in.DigestEnabled, DigestHour: in.DigestHour, DigestTimezone: in.DigestTimezone,
		DigestDaily: old.DigestDaily, DecoyUsers: old.DecoyUsers, Language: old.Language, LogKeepDays: old.LogKeepDays, NotifySeverity: in.NotifySeverity}
	if in.DigestDaily != nil {
		set.DigestDaily = *in.DigestDaily
	}
	if in.DecoyUsers != nil {
		set.DecoyUsers = *in.DecoyUsers
	}
	if in.Language != nil {
		set.Language = *in.Language
	}
	if in.LogKeepDays != nil {
		set.LogKeepDays = *in.LogKeepDays
	}
	x, err := s.security.UpdateSettings(r.Context(), p.OrgID, set, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, securitySettingsResponse(x))
	return nil
}

func (s *Server) listSecurityScans(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.ScanScopes(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(list))
	for _, x := range list {
		out = append(out, map[string]any{"scanner": x.Scanner, "scope": x.Scope, "last_status": x.LastStatus, "last_started_at": optTime(x.LastStartedAt),
			"last_finished_at": optTime(x.LastFinishedAt), "last_complete_at": optTime(x.LastCompleteAt), "next_due_at": optTime(x.NextDueAt), "overdue": x.Overdue})
	}
	writeJSON(w, http.StatusOK, map[string]any{"scans": out})
	return nil
}

// ---- results of external scanners ----

func (s *Server) applyRun(w http.ResponseWriter, r *http.Request, p *auth.Principal, run security.Run) error {
	run.APIKeyID = p.APIKeyID
	var job *security.ScanJob
	if allowed(p, auth.ActRunScans) { // openlog-scanner: the results of the scan it holds and of nothing else
		var err error
		if run, job, err = s.security.PrepareScanRun(r.Context(), p.OrgID, p.APIKeyID, run); err != nil {
			return err
		}
	} else if strings.HasPrefix(run.Scanner, security.ReservedScannerPrefix) {
		return badRequest("run.scanner: names that begin with %s are those of openlog's own scans", security.ReservedScannerPrefix)
	}
	res, err := s.security.ApplyRun(r.Context(), p.OrgID, run)
	if err != nil {
		return err
	}
	if job != nil && !run.More {
		if err := s.security.FinishScan(r.Context(), p.OrgID, job, res, s.now()); err != nil {
			return err
		}
	}
	if !run.More && !res.Duplicate {
		s.accounts.Audit(r.Context(), p, s.accounts.Meta(r), "security.results.ingest", "security_run", res.ID,
			map[string]any{"scanner": res.Scanner, "scope": res.Scopes, "status": res.Status, "findings": res.Findings, "opened": res.Opened, "resolved": res.Resolved})
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": res.ID, "run_id": res.Key, "scanner": res.Scanner, "scope": res.Scopes, "status": res.Status,
		"findings": res.Findings, "opened": res.Opened, "resolved": res.Resolved, "error": res.Error, "duplicate": res.Duplicate})
	return nil
}

// ingestResults takes openlog's own format.
func (s *Server) ingestResults(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in security.Results
	r.Body = http.MaxBytesReader(w, r.Body, maxResultsBody)
	if err := decodeJSONLimit(r, &in, maxResultsBody+1); err != nil {
		return tooLargeBody(err)
	}
	return s.applyRun(w, r, p, in.ToRun())
}

// ingestSARIF takes a SARIF file as a tool wrote it; what SARIF does not say is in the query.
func (s *Server) ingestSARIF(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" && ct != "application/sarif+json" {
		return badRequest("Content-Type must be application/sarif+json or application/json")
	}
	q := r.URL.Query()
	run := security.Run{Scanner: q.Get("scanner"), Key: q.Get("run_id"), Status: q.Get("status"), Error: q.Get("error")}
	if v := q.Get("scope"); v != "" {
		run.Scopes = []string{v}
	}
	started, err := parseTime(q.Get("started_at"))
	if err != nil {
		return badRequest("started_at: %v", err)
	}
	run.StartedAt = started
	if v := q.Get("next_within"); v != "" {
		if run.NextWithin, err = time.ParseDuration(v); err != nil {
			return badRequest("next_within: must be a duration such as 26h")
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxResultsBody))
	if err != nil {
		return tooLargeBody(badRequest("cannot read the body: %v", err))
	}
	if run, err = security.SARIFRun(body, run); err != nil {
		return err
	}
	return s.applyRun(w, r, p, run)
}

func tooLargeBody(err error) error {
	if strings.Contains(err.Error(), "request body too large") {
		return &apiError{http.StatusRequestEntityTooLarge, "invalid_argument", "the body is larger than 16 MiB; send several requests with the same run id"}
	}
	return err
}
