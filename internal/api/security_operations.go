package api

import (
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// Exceptions by pattern, and changes that weakened the protection (docs/contracts/security-operations.md §5 and §6, D-185).

func (s *Server) operationRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/security/exception-patterns", auth.ActReadSecurity, s.listExceptionPatterns)
	route("POST /api/v1/security/exception-patterns", auth.ActWriteSecurity, s.createExceptionPattern)
	route("POST /api/v1/security/exception-patterns/preview", auth.ActReadSecurity, s.previewExceptionPattern)
	route("DELETE /api/v1/security/exception-patterns/{id}", auth.ActWriteSecurity, s.endExceptionPattern)
	route("POST /api/v1/security/findings/{id}/allow", auth.ActWriteSecurity, s.allowFinding)
	route("GET /api/v1/security/protection/changes", auth.ActReadSecurity, s.listProtectionChanges)
	route("POST /api/v1/security/protection/changes/{id}/undo", auth.ActWriteSecurity, s.undoProtectionChange)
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
