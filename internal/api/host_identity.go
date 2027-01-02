package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/hostidentity"
)

// SetHostIdentity enables /api/v1/host-identity (docs/contracts/host-identity.md). It also needs SetAccounts (postgres
// auth mode). Must be called before Run.
func (s *Server) SetHostIdentity(m *hostidentity.Manager) {
	s.hostIdentity = m
	s.srv.Handler = s.Handler()
}

// Reading follows the fleet: every role. Deciding which key speaks for a machine is changing the fleet: an admin in a
// signed-in browser session, never an API key.
func (s *Server) hostIdentityRoutes(mux *http.ServeMux) {
	if s.hostIdentity == nil || s.accounts == nil {
		return
	}
	route := func(pattern string, write bool, h fleetFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			if ae := fleetAllowed(p, write); ae != nil {
				writeError(rec, ae)
				return
			}
			if err := h(rec, r, p); err != nil {
				s.writeHostIdentityError(rec, pattern, err)
			}
		}))
	}
	route("GET /api/v1/host-identity", false, s.getHostIdentity)
	route("PUT /api/v1/host-identity", true, s.putHostIdentity)
	route("GET /api/v1/host-identity/hosts", false, s.listHostIdentities)
	route("GET /api/v1/host-identity/hosts/{host_id}", false, s.getHostIdentityHost)
	route("DELETE /api/v1/host-identity/hosts/{host_id}", true, s.forgetHostIdentity)
	route("POST /api/v1/host-identity/hosts/{host_id}/approve", true, s.decideHostIdentity((*hostidentity.Manager).Approve))
	route("POST /api/v1/host-identity/hosts/{host_id}/reject", true, s.decideHostIdentity((*hostidentity.Manager).Reject))
	route("POST /api/v1/host-identity/hosts/{host_id}/revoke", true, s.decideHostIdentity((*hostidentity.Manager).Revoke))
}

func (s *Server) writeHostIdentityError(w http.ResponseWriter, route string, err error) {
	switch {
	case errors.Is(err, hostidentity.ErrInvalid):
		writeError(w, &apiError{http.StatusBadRequest, "invalid_argument", "invalid argument: check mode, state and fingerprint"})
	case errors.Is(err, hostidentity.ErrNotFound):
		writeError(w, &apiError{http.StatusNotFound, "not_found", "no such host or key"})
	case errors.Is(err, hostidentity.ErrChanged):
		writeError(w, &apiError{http.StatusConflict, "failed_precondition", "the host's key changed; reload and try again"})
	default:
		s.writeAccountError(w, route, err)
	}
}

func (s *Server) identityActor(r *http.Request, p *auth.Principal) hostidentity.Actor {
	return hostidentity.Actor{UserID: p.UserID, Email: p.Email, IP: s.accounts.Meta(r).IP,
		APIKeyID: p.APIKeyID, APIKeyName: p.APIKeyName, Device: p.DeviceName, Elevated: p.Elevated()}
}

// ---- response shapes ----

type hostIdentityOverviewJSON struct {
	Mode   string `json:"mode"`
	Counts struct {
		Active     int `json:"active"`
		Revoked    int `json:"revoked"`
		Unapproved int `json:"unapproved"`
		Pending    int `json:"pending"`
		Failing    int `json:"failing"`
		Unenrolled int `json:"unenrolled"`
	} `json:"counts"`
}

func hostIdentityOverview(o hostidentity.Overview) hostIdentityOverviewJSON {
	out := hostIdentityOverviewJSON{Mode: string(o.Mode)}
	out.Counts.Active, out.Counts.Revoked, out.Counts.Pending = o.Active, o.Revoked, o.Pending
	out.Counts.Unapproved = o.Unapproved
	out.Counts.Failing, out.Counts.Unenrolled = o.Failing, o.Unenrolled
	return out
}

type hostIdentityKeyJSON struct {
	Fingerprint string `json:"fingerprint"`
	Status      string `json:"status"`
	Requests    int64  `json:"requests"`
	FirstSeenAt string `json:"first_seen_at"`
	LastSeenAt  string `json:"last_seen_at"`
	LastAddress string `json:"last_address"`
}

type hostIdentityFailureJSON struct {
	Reason      string `json:"reason"`
	Requests    int64  `json:"requests"`
	FirstAt     string `json:"first_at"`
	LastAt      string `json:"last_at"`
	LastAddress string `json:"last_address"`
}

type hostIdentityHostJSON struct {
	HostID           string                    `json:"host_id"`
	HostName         string                    `json:"host_name"`
	Fingerprint      string                    `json:"fingerprint"`
	Status           string                    `json:"status"`
	EnrolledAt       string                    `json:"enrolled_at"`
	EnrolledFrom     string                    `json:"enrolled_from"`
	LastVerifiedAt   *string                   `json:"last_verified_at"`
	ApprovedAt       *string                   `json:"approved_at"`
	ApprovedByEmail  *string                   `json:"approved_by_email"`
	RevokedAt        *string                   `json:"revoked_at"`
	PasswordsAllowed bool                      `json:"passwords_allowed"`
	OtherKeys        []hostIdentityKeyJSON     `json:"other_keys"`
	Failures         []hostIdentityFailureJSON `json:"failures"`
}

func hostIdentityHost(h hostidentity.Host) hostIdentityHostJSON {
	out := hostIdentityHostJSON{HostID: h.HostID, HostName: h.HostName, Fingerprint: h.Fingerprint, Status: h.Status,
		EnrolledAt: formatTime(h.EnrolledAt), EnrolledFrom: h.EnrolledFrom, LastVerifiedAt: optTime(h.LastVerifiedAt),
		ApprovedAt: optTime(h.ApprovedAt), ApprovedByEmail: optString(h.ApprovedBy), RevokedAt: optTime(h.RevokedAt), PasswordsAllowed: h.PasswordsAllowed && h.Status == hostidentity.StatusActive,
		OtherKeys: []hostIdentityKeyJSON{}, Failures: []hostIdentityFailureJSON{}}
	for _, c := range h.Candidates {
		out.OtherKeys = append(out.OtherKeys, hostIdentityKeyJSON{Fingerprint: c.Fingerprint, Status: c.Status, Requests: c.Requests,
			FirstSeenAt: formatTime(c.FirstSeenAt), LastSeenAt: formatTime(c.LastSeenAt), LastAddress: c.LastAddress})
	}
	for _, f := range h.Failures {
		out.Failures = append(out.Failures, hostIdentityFailureJSON{Reason: f.Reason, Requests: f.Requests,
			FirstAt: formatTime(f.FirstAt), LastAt: formatTime(f.LastAt), LastAddress: f.LastAddress})
	}
	return out
}

// ---- handlers ----

func (s *Server) getHostIdentity(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	o, err := s.hostIdentity.Overview(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, hostIdentityOverview(o))
	return nil
}

func (s *Server) putHostIdentity(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Mode string `json:"mode"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	o, err := s.hostIdentity.SetMode(r.Context(), p.OrgID, hostidentity.Mode(in.Mode), s.identityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, hostIdentityOverview(o))
	return nil
}

func (s *Server) listHostIdentities(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	q := r.URL.Query()
	f := hostidentity.HostFilter{State: q.Get("state"), Query: q.Get("q"), After: q.Get("cursor"), Limit: 100}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return badRequest("limit must be a positive integer")
		}
		f.Limit = min(n, 500)
	}
	hosts, next, err := s.hostIdentity.Hosts(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	out := make([]hostIdentityHostJSON, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, hostIdentityHost(h))
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": out, "next_cursor": optString(next)})
	return nil
}

// getHostIdentityHost answers 200 with host null for a host without a key: that is a state the host page shows, not an
// error.
func (s *Server) getHostIdentityHost(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	o, err := s.hostIdentity.Overview(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := struct {
		Mode string                `json:"mode"`
		Host *hostIdentityHostJSON `json:"host"`
	}{Mode: string(o.Mode)}
	h, err := s.hostIdentity.Host(r.Context(), p.OrgID, r.PathValue("host_id"))
	if err == nil {
		j := hostIdentityHost(h)
		out.Host = &j
	} else if !errors.Is(err, hostidentity.ErrNotFound) {
		return err
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) forgetHostIdentity(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.hostIdentity.Forget(r.Context(), p.OrgID, r.PathValue("host_id"), s.identityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) decideHostIdentity(do func(m *hostidentity.Manager, ctx context.Context, orgID, hostID, fingerprint string, a hostidentity.Actor) (hostidentity.Host, error)) fleetFunc {
	return func(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
		var in struct {
			Fingerprint string `json:"fingerprint"`
		}
		if err := decodeJSON(r, &in); err != nil {
			return err
		}
		h, err := do(s.hostIdentity, r.Context(), p.OrgID, r.PathValue("host_id"), in.Fingerprint, s.identityActor(r, p))
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, hostIdentityHost(h))
		return nil
	}
}
