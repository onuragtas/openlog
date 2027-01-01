package api

import (
	"net/http"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What the sensor wrote down about a host at a critical moment, and who is expected to connect to hosts from the internet (docs/contracts/security-sensor.md §5 and §11,
// D-186).

func (s *Server) hostWatchRoutes(mux *http.ServeMux, route func(string, auth.Action, accountFunc)) {
	// Both read ClickHouse and check security.read themselves.
	mux.Handle("GET /api/v1/security/findings/{id}/evidence", s.wrap("GET /api/v1/security/findings/{id}/evidence", s.findingEvidence))
	mux.Handle("GET /api/v1/security/inbound", s.wrap("GET /api/v1/security/inbound", s.getInbound))
	route("PUT /api/v1/security/inbound", auth.ActWriteSecurity, s.setInbound)
}

// mayReadSecurity is for handlers of wrap, which lets everybody in who may read telemetry.
func mayReadSecurity(r *http.Request) (*auth.Principal, error) {
	p, _ := auth.PrincipalFrom(r.Context())
	if p == nil {
		return nil, &apiError{http.StatusForbidden, "permission_denied", "not allowed"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return nil, ae
	}
	return p, nil
}

type hostEvidenceJSON struct {
	At string `json:"at"`
	sensorevent.Evidence
}

func (s *Server) findingEvidence(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, err := mayReadSecurity(r)
	if err != nil {
		return err
	}
	f, err := s.security.Get(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return securityError(err)
	}
	list, err := f.HostEvidence(r.Context(), sc)
	if err != nil {
		return err
	}
	out := make([]hostEvidenceJSON, 0, len(list))
	for _, e := range list {
		out = append(out, hostEvidenceJSON{At: formatTime(e.At), Evidence: e.Evidence})
	}
	if len(out) > 0 {
		if err := s.security.AuditEvidence(r.Context(), p.OrgID, f, s.securityActor(r, p)); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"packages": out})
	return nil
}

type inboundSeenJSON struct {
	HostID      string `json:"host_id"`
	HostName    string `json:"host_name"`
	Program     string `json:"program"`
	Port        int    `json:"port"`
	Connections int64  `json:"connections"`
	// Unexpected are some of the addresses no entry covers; UnexpectedCount is how many there are.
	Unexpected      []string `json:"unexpected"`
	UnexpectedCount int      `json:"unexpected_count"`
	LastAt          string   `json:"last_at"`
}

func (s *Server) getInbound(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, err := mayReadSecurity(r)
	if err != nil {
		return err
	}
	x, err := s.security.Inbound(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	seen, err := x.Seen(r.Context(), sc, time.Now())
	if err != nil {
		return err
	}
	out := make([]inboundSeenJSON, 0, len(seen))
	for _, i := range seen {
		out = append(out, inboundSeenJSON{HostID: i.HostID, HostName: i.HostName, Program: i.Program, Port: i.Port, Connections: i.Connections, Unexpected: i.Unexpected,
			UnexpectedCount: i.UnexpectedCount, LastAt: formatTime(i.LastAt)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts_enabled": x.Alerts, "expected": x.Expected, "seen": out})
	return nil
}

func (s *Server) setInbound(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Alerts   *bool    `json:"alerts_enabled"`
		Expected []string `json:"expected"`
	}
	if err := decodeJSONLimit(r, &in, 256<<10); err != nil {
		return err
	}
	if in.Alerts == nil {
		return badRequest("alerts_enabled is required")
	}
	x, err := s.security.SetInbound(r.Context(), p.OrgID, security.InboundSettings{Alerts: *in.Alerts, Expected: in.Expected}, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts_enabled": x.Alerts, "expected": x.Expected})
	return nil
}
