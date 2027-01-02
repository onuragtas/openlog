package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// Exceptions by pattern, changes that weakened the protection, the security log, what is watched, and the import (docs/contracts/security-operations.md, D-185).

func (s *Server) operationRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/security/exception-patterns", auth.ActReadSecurity, s.listExceptionPatterns)
	route("POST /api/v1/security/exception-patterns", auth.ActWriteSecurity, s.createExceptionPattern)
	route("POST /api/v1/security/exception-patterns/preview", auth.ActReadSecurity, s.previewExceptionPattern)
	route("DELETE /api/v1/security/exception-patterns/{id}", auth.ActWriteSecurity, s.endExceptionPattern)
	route("POST /api/v1/security/findings/{id}/allow", auth.ActWriteSecurity, s.allowFinding)
	route("GET /api/v1/security/protection/changes", auth.ActReadSecurity, s.listProtectionChanges)
	route("POST /api/v1/security/protection/changes/{id}/undo", auth.ActWriteSecurity, s.undoProtectionChange)
	route("GET /api/v1/security/ports", auth.ActReadSecurity, s.listKnownPorts)
	route("POST /api/v1/security/ports", auth.ActWriteSecurity, s.expectPort)
	route("DELETE /api/v1/security/ports/{id}", auth.ActWriteSecurity, s.removeKnownPort)
	route("POST /api/v1/security/import", auth.ActWriteSecurity, s.importSecurity)
}

type exceptionPatternJSON struct {
	ID             string  `json:"id"`
	RuleID         string  `json:"rule_id"`
	HostID         string  `json:"host_id"`
	HostName       string  `json:"host_name"`
	Item           string  `json:"item"`
	Reason         string  `json:"reason"`
	Origin         string  `json:"origin"`
	OwnerUserID    string  `json:"owner_user_id"`
	OwnerEmail     string  `json:"owner_email"`
	CreatedByEmail string  `json:"created_by_email"`
	CreatedAt      string  `json:"created_at"`
	ExpiresAt      string  `json:"expires_at"`
	EndedAt        *string `json:"ended_at"`
	EndReason      string  `json:"end_reason"`
	LastUsedAt     *string `json:"last_used_at"`
	Findings       int     `json:"findings"`
}

func patternResponse(p *security.ExceptionPattern) exceptionPatternJSON {
	return exceptionPatternJSON{ID: p.ID, RuleID: p.RuleID, HostID: p.HostID, HostName: p.HostName, Item: p.Item, Reason: p.Reason, Origin: p.Origin, OwnerUserID: p.OwnerID, OwnerEmail: p.OwnerEmail,
		CreatedByEmail: p.CreatedByEmail, CreatedAt: formatTime(p.CreatedAt), ExpiresAt: formatTime(p.ExpiresAt), EndedAt: optTime(p.EndedAt), EndReason: p.EndReason, LastUsedAt: optTime(p.LastUsedAt),
		Findings: p.Findings}
}

type exceptionPatternInput struct {
	RuleID      string `json:"rule_id"`
	HostID      string `json:"host_id"`
	Item        string `json:"item"`
	Reason      string `json:"reason"`
	OwnerUserID string `json:"owner_user_id"`
	ExpiresAt   string `json:"expires_at"`
}

func (in *exceptionPatternInput) pattern() (security.ExceptionPattern, error) {
	p := security.ExceptionPattern{RuleID: in.RuleID, HostID: in.HostID, Item: in.Item, Reason: in.Reason, OwnerID: in.OwnerUserID}
	if in.ExpiresAt == "" {
		return p, nil
	}
	at, err := parseTime(in.ExpiresAt)
	if err != nil {
		return p, badRequest("expires_at: %v", err)
	}
	p.ExpiresAt = at
	return p, nil
}

func (s *Server) listExceptionPatterns(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := exceptionList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	state, err := choices(r, "state", "active", "ended")
	if err != nil {
		return err
	}
	list, total, err := s.security.Patterns(r.Context(), p.OrgID, len(state) == 1 && state[0] == "ended", l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]exceptionPatternJSON, 0, len(list))
	for i := range list {
		out = append(out, patternResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"patterns": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) createExceptionPattern(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in exceptionPatternInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	x, err := in.pattern()
	if err != nil {
		return err
	}
	out, accepted, err := s.security.CreatePattern(r.Context(), p.OrgID, x, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, map[string]any{"pattern": patternResponse(out), "accepted": accepted})
	return nil
}

func (s *Server) previewExceptionPattern(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in exceptionPatternInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	x, err := in.pattern()
	if err != nil {
		return err
	}
	n, titles, err := s.security.PreviewPattern(r.Context(), p.OrgID, x)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"findings": n, "examples": titles})
	return nil
}

func (s *Server) endExceptionPattern(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.EndPattern(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type protectionChangeJSON struct {
	ID          string  `json:"id"`
	At          string  `json:"at"`
	Kind        string  `json:"kind"`
	Target      string  `json:"target"`
	Name        string  `json:"name"`
	ActorEmail  string  `json:"actor_email"`
	APIKeyName  string  `json:"actor_api_key_name"`
	ActorIP     string  `json:"actor_ip"`
	CanUndo     bool    `json:"can_undo"`
	Told        int     `json:"told_channels"`
	UndoneAt    *string `json:"undone_at"`
	UndoneEmail string  `json:"undone_by_email"`
}

func protectionResponse(c *security.ProtectionChange) protectionChangeJSON {
	return protectionChangeJSON{ID: c.ID, At: formatTime(c.At), Kind: c.Kind, Target: c.Target, Name: c.Name, ActorEmail: c.ActorEmail, APIKeyName: c.APIKeyName, ActorIP: c.ActorIP,
		CanUndo: c.CanUndo, Told: c.Told, UndoneAt: optTime(c.UndoneAt), UndoneEmail: c.UndoneEmail}
}

var protectionList = listSpec{columns: map[string]string{"at": "at"}, sort: "at", limit: 20, maxLimit: 200}

func (s *Server) listProtectionChanges(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := protectionList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	list, total, err := s.security.ProtectionChanges(r.Context(), p.OrgID, l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]protectionChangeJSON, 0, len(list))
	for i := range list {
		out = append(out, protectionResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"changes": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) undoProtectionChange(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	c, err := s.security.UndoProtectionChange(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, protectionResponse(c))
	return nil
}

// allowFinding marks a new port or connection as expected (security.AllowFinding).
func (s *Server) allowFinding(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		EveryHost bool   `json:"every_host"`
		Note      string `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	n, err := s.security.AllowFinding(r.Context(), p.OrgID, r.PathValue("id"), in.EveryHost, in.Note, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"closed": n})
	return nil
}

const securityLogMax = 500

// securityLog searches the lines about logins, sudo and accounts, which are kept for longer than the other logs (security.SecurityLog). It reads ClickHouse, so it checks the
// permission itself.
func (s *Server) securityLog(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	q := r.URL.Query()
	now := time.Now().UTC()
	f := security.SecurityLogFilter{HostID: q.Get("host_id"), Query: strings.TrimSpace(q.Get("q")), From: now.Add(-7 * 24 * time.Hour), To: now.Add(time.Minute), Limit: 100}
	if len(f.Query) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	for name, to := range map[string]*time.Time{"from": &f.From, "to": &f.To} {
		if v := q.Get(name); v != "" {
			at, err := parseTime(v)
			if err != nil {
				return badRequest("%s: %v", name, err)
			}
			*to = at
		}
	}
	if !f.From.Before(f.To) {
		return badRequest("from must be before to")
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > securityLogMax {
			return badRequest("limit must be between 1 and %d", securityLogMax)
		}
		f.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 100_000 {
			return badRequest("offset must be between 0 and 100000")
		}
		f.Offset = n
	}
	f.Limit++
	list, err := security.SecurityLog(r.Context(), sc, f)
	if err != nil {
		return err
	}
	more := len(list) == f.Limit
	if more {
		list = list[:len(list)-1]
	}
	set, err := s.security.Settings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(list))
	for _, x := range list {
		out = append(out, map[string]any{"at": formatTime(x.At), "host_id": x.HostID, "host_name": x.HostName, "program": x.Program, "text": x.Text})
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": out, "has_more": more, "keep_days": set.LogKeepDays, "to": formatTime(f.To)})
	return nil
}

// securityCoverage says what is watched, what waits for a setting and what is off (security.Coverage).
func (s *Server) securityCoverage(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	now := time.Now()
	c, _, _, err := s.coverage(r.Context(), sc, p.OrgID, now)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, struct {
		*security.Coverage
		EvaluatedAt string `json:"evaluated_at"`
	}{c, formatTime(now)})
	return nil
}

// coverage also returns what it stands on: the state of every check and the open findings that belong to none.
func (s *Server) coverage(ctx context.Context, sc *query.Scope, orgID string, now time.Time) (*security.Coverage, map[string]security.CheckState, int, error) {
	states, unmapped, err := s.checkStates(ctx, sc, orgID, now)
	if err != nil {
		return nil, nil, 0, err
	}
	logs, err := security.SystemLogSenders(ctx, sc, now.Add(-24*time.Hour))
	if err != nil {
		return nil, nil, 0, err
	}
	c, err := s.security.Coverage(ctx, orgID, security.CoverageInput{States: states, SystemLog: logs})
	return c, states, unmapped, err
}

const maxImportBody = 2 << 20

// importSecurity takes over what another tool knew (security.Import).
func (s *Server) importSecurity(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		File   json.RawMessage `json:"file"`
		DryRun bool            `json:"dry_run"`
	}
	if err := decodeJSONLimit(r, &in, maxImportBody); err != nil {
		return err
	}
	// A misspelt field would otherwise be dropped without a word, and with it a limit such as the host.
	dec := json.NewDecoder(bytes.NewReader(in.File))
	dec.DisallowUnknownFields()
	var f security.ImportFile
	if err := dec.Decode(&f); err != nil {
		return badRequest("file: %v", err)
	}
	rep, err := s.security.Import(r.Context(), p.OrgID, &f, in.DryRun, auth.Authorize(p, auth.ActManageReviews) == nil, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, struct {
		*security.ImportReport
		Saved bool `json:"saved"`
	}{rep, !in.DryRun})
	return nil
}

// ---- known listening ports ----

type knownPortJSON struct {
	ID             string `json:"id"`
	HostID         string `json:"host_id"`
	HostName       string `json:"host_name"`
	Protocol       string `json:"protocol"`
	Port           int    `json:"port"`
	Program        string `json:"program"`
	State          string `json:"state"`
	FirstSeenAt    string `json:"first_seen_at"`
	LastSeenAt     string `json:"last_seen_at"`
	DecidedByEmail string `json:"decided_by_email"`
	Note           string `json:"note"`
}

func knownPortResponse(p *security.KnownPort) knownPortJSON {
	return knownPortJSON{ID: p.ID, HostID: p.HostID, HostName: p.HostName, Protocol: p.Protocol, Port: p.Port, Program: p.Program, State: p.State, FirstSeenAt: formatTime(p.FirstSeen),
		LastSeenAt: formatTime(p.LastSeen), DecidedByEmail: p.DecidedByEmail, Note: p.Note}
}

var knownPortList = listSpec{columns: map[string]string{"port": "port"}, sort: "port", limit: 50, maxLimit: 200}

func (s *Server) listKnownPorts(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := knownPortList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := security.PortFilter{State: q.Get("state"), HostID: q.Get("host_id"), Query: strings.TrimSpace(q.Get("q")), Limit: l.limit, Offset: l.offset}
	switch f.State {
	case "", security.PortLearned, security.PortReported, security.PortExpected:
	default:
		return badRequest("state must be learned, reported or expected")
	}
	if len(f.Query) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	list, total, err := s.security.KnownPorts(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	out := make([]knownPortJSON, 0, len(list))
	for i := range list {
		out = append(out, knownPortResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"ports": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) expectPort(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		HostID   string `json:"host_id"`
		Protocol string `json:"protocol"`
		Port     *int   `json:"port"`
		Program  string `json:"program"`
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Port == nil {
		return badRequest("port is required")
	}
	x, err := s.security.ExpectPort(r.Context(), p.OrgID, in.HostID, in.Protocol, *in.Port, in.Program, in.Note, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, knownPortResponse(x))
	return nil
}

func (s *Server) removeKnownPort(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.RemovePort(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
