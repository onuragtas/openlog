package api

import (
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// What the internet reaches of the own public addresses (docs/contracts/security.md §16, D-187): the settings, and the last answers.

// SetSecurityExposure tells which index the alert process asks; "" = none, by the operator's choice. Must be called after SetSecurity and before Run.
func (s *Server) SetSecurityExposure(url string) {
	s.exposureURL = url
	s.srv.Handler = s.Handler()
}

type exposedAddressJSON struct {
	Address    string   `json:"address"`
	HostID     string   `json:"host_id"`
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	AskedAt    *string  `json:"asked_at"`
	AnsweredAt *string  `json:"answered_at"`
	Known      bool     `json:"known"`
	Ports      []int    `json:"ports"`
	CVEs       []string `json:"cves"`
	Tags       []string `json:"tags"`
	Error      string   `json:"error"`
}

func (s *Server) writeExposure(w http.ResponseWriter, r *http.Request, p *auth.Principal, x *security.ExposureSettings) error {
	list, err := s.security.ExposedAddresses(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]exposedAddressJSON, 0, len(list))
	for _, a := range list {
		out = append(out, exposedAddressJSON{Address: a.Address.String(), HostID: a.HostID, Name: a.Name, Source: a.Source, AskedAt: optTime(a.AskedAt), AnsweredAt: optTime(a.AnsweredAt),
			Known: a.Known, Ports: a.Ports, CVEs: a.CVEs, Tags: a.Tags, Error: a.Error})
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": x.Enabled, "allowed": s.exposureURL != "", "index_url": s.exposureURL, "addresses": x.Addresses, "allowed_ports": x.AllowedPorts, "results": out})
	return nil
}

func (s *Server) getExposure(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, err := s.security.ExposureSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	return s.writeExposure(w, r, p, x)
}

func (s *Server) updateExposure(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled      *bool    `json:"enabled"`
		Addresses    []string `json:"addresses"`
		AllowedPorts []int    `json:"allowed_ports"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return badRequest("enabled is required")
	}
	x, err := s.security.UpdateExposureSettings(r.Context(), p.OrgID, security.ExposureSettings{Enabled: *in.Enabled, Addresses: in.Addresses, AllowedPorts: in.AllowedPorts}, s.securityActor(r, p))
	if err != nil {
		return err
	}
	return s.writeExposure(w, r, p, x)
}
