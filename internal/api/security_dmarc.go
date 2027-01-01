package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/dmarc"
	"github.com/onuragtas/openlog/internal/security"
)

// DMARC reports (docs/contracts/dmarc.md, D-176). A report can also come with the key that scanners send results with.

func (s *Server) dmarcRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/security/dmarc", auth.ActReadSecurity, s.getDMARC)
	route("PUT /api/v1/security/dmarc/settings", auth.ActWriteSecurity, s.updateDMARC)
	route("POST /api/v1/security/dmarc/read", auth.ActWriteSecurity, s.readDMARC)
	route("POST /api/v1/security/dmarc/reports", auth.ActIngestReports, s.addDMARCReports)
	route("GET /api/v1/security/dmarc/domains/{domain}", auth.ActReadSecurity, s.getDMARCDomain)
	route("POST /api/v1/security/dmarc/domains/{domain}/allowed", auth.ActWriteSecurity, s.allowDMARCSource)
	route("DELETE /api/v1/security/dmarc/allowed/{id}", auth.ActWriteSecurity, s.deleteDMARCSource)
}

type dmarcMailboxJSON struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Folder   string `json:"folder"`
	// PasswordSet says that one is stored; the password itself is never shown.
	PasswordSet        bool                 `json:"password_set"`
	PasswordUnreadable bool                 `json:"password_unreadable"`
	LastReadAt         *string              `json:"last_read_at"`
	LastOKAt           *string              `json:"last_ok_at"`
	LastError          string               `json:"last_error"`
	NextReadAt         *string              `json:"next_read_at"`
	LastResult         security.DMARCResult `json:"last_result"`
}

type dmarcDomainJSON struct {
	Domain       string  `json:"domain"`
	Policy       string  `json:"policy"`
	SubPolicy    string  `json:"sub_policy"`
	Percent      int     `json:"percent"`
	Reports      int     `json:"reports"`
	Reporters    int     `json:"reporters"`
	From         *string `json:"from"`
	To           *string `json:"to"`
	Current      bool    `json:"current"`
	Messages     int64   `json:"messages"`
	Passed       int64   `json:"passed"`
	Sources      int     `json:"sources"`
	Unauthorized int     `json:"unauthorized"`
	// ReadyForReject: every legitimate sender passed for 14 days and the policy is weaker than reject.
	ReadyForReject bool `json:"ready_for_reject"`
}

type dmarcSourceJSON struct {
	Address      string `json:"address"`
	Name         string `json:"name"`
	Owner        string `json:"owner"`
	Messages     int64  `json:"messages"`
	SPF          int64  `json:"spf_passed"`
	DKIM         int64  `json:"dkim_passed"`
	Passed       int64  `json:"passed"`
	LastSeenAt   string `json:"last_seen_at"`
	Allowed      bool   `json:"allowed"`
	Unauthorized bool   `json:"unauthorized"`
}

type dmarcAllowedJSON struct {
	ID             string `json:"id"`
	Network        string `json:"network"`
	Note           string `json:"note"`
	CreatedByEmail string `json:"created_by_email"`
	CreatedAt      string `json:"created_at"`
}

func dmarcDomainResponse(d *security.DMARCDomain) dmarcDomainJSON {
	return dmarcDomainJSON{Domain: d.Domain, Policy: d.Policy, SubPolicy: d.SubPolicy, Percent: d.Percent, Reports: d.Reports, Reporters: d.Reporters,
		From: optTime(d.From), To: optTime(d.To), Current: d.Current, Messages: d.Messages, Passed: d.Passed, Sources: d.SourceCount, Unauthorized: d.Unauthorized,
		ReadyForReject: d.Ready}
}

func (s *Server) getDMARC(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	set, err := s.security.DMARCSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	domains, err := s.security.DMARCDomains(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]dmarcDomainJSON, 0, len(domains))
	for i := range domains {
		out = append(out, dmarcDomainResponse(&domains[i]))
	}
	var box *dmarcMailboxJSON
	if set.Host != "" {
		if set.LastResult.UnprovenDomains == nil {
			set.LastResult.UnprovenDomains = []string{}
		}
		box = &dmarcMailboxJSON{Host: set.Host, Username: set.User, Folder: set.Folder, PasswordSet: set.PasswordSet, PasswordUnreadable: set.PasswordUnreadable,
			LastReadAt: optTime(set.LastReadAt), LastOKAt: optTime(set.LastOKAt), LastError: set.LastError, NextReadAt: optTime(set.NextRunAt), LastResult: set.LastResult}
	}
	writeJSON(w, http.StatusOK, map[string]any{"min_messages": set.MinMessages, "mailbox": box, "secrets_configured": s.security.SecretsConfigured(), "domains": out})
	return nil
}

func (s *Server) updateDMARC(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		MinMessages int `json:"min_messages"`
		Mailbox     *struct {
			Host     string  `json:"host"`
			Username string  `json:"username"`
			Folder   string  `json:"folder"`
			Password *string `json:"password"`
		} `json:"mailbox"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	set := security.DMARCSettings{MinMessages: in.MinMessages}
	var password *string
	if m := in.Mailbox; m != nil {
		if strings.TrimSpace(m.Host) == "" {
			return badRequest("mailbox.host is required; send mailbox null to remove it")
		}
		set.Host, set.User, set.Folder, password = m.Host, m.Username, m.Folder, m.Password
	}
	if _, err := s.security.UpdateDMARCSettings(r.Context(), p.OrgID, set, password, s.securityActor(r, p)); err != nil {
		return err
	}
	return s.getDMARC(w, r, p)
}

func (s *Server) readDMARC(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		FromStart bool `json:"from_start"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.security.RequestDMARC(r.Context(), p.OrgID, in.FromStart, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

// addDMARCReports takes the file as the receiver sent it: XML, gzip, zip, or the whole e-mail.
func (s *Server) addDMARCReports(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, dmarc.MaxFile))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return &apiError{http.StatusRequestEntityTooLarge, "invalid_argument", "a report is at most 16 MiB"}
	}
	if err != nil {
		return badRequest("the body could not be read")
	}
	res, err := s.security.AddDMARCReports(r.Context(), p.OrgID, data, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, res)
	return nil
}

func (s *Server) getDMARCDomain(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	d, err := s.security.DMARCDomain(r.Context(), p.OrgID, strings.ToLower(r.PathValue("domain")))
	if err != nil {
		return err
	}
	names := map[string]security.AddressDetails{}
	if s.addresses != nil && len(d.Sources) > 0 {
		list := make([]string, len(d.Sources))
		for i := range d.Sources {
			list[i] = d.Sources[i].Address
		}
		names = s.addresses.Describe(r.Context(), p.OrgID, list)
	}
	sources := make([]dmarcSourceJSON, 0, len(d.Sources))
	for _, x := range d.Sources {
		sources = append(sources, dmarcSourceJSON{Address: x.Address, Name: names[x.Address].Name, Owner: names[x.Address].Owner, Messages: x.Messages, SPF: x.SPF, DKIM: x.DKIM,
			Passed: x.Passed, LastSeenAt: formatTime(x.LastSeen), Allowed: x.Allowed, Unauthorized: x.Unauthorized})
	}
	allowed := make([]dmarcAllowedJSON, 0, len(d.Allowed))
	for _, x := range d.Allowed {
		allowed = append(allowed, dmarcAllowedJSON{ID: x.ID, Network: x.Network, Note: x.Note, CreatedByEmail: x.CreatedBy, CreatedAt: formatTime(x.CreatedAt)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"domain": dmarcDomainResponse(d), "sources": sources, "allowed": allowed})
	return nil
}

func (s *Server) allowDMARCSource(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Network string `json:"network"`
		Note    string `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.security.AllowDMARCSource(r.Context(), p.OrgID, security.DMARCAllowed{Domain: r.PathValue("domain"), Network: in.Network, Note: in.Note},
		s.securityActor(r, p)); err != nil {
		return err
	}
	return s.getDMARCDomain(w, r, p)
}

func (s *Server) deleteDMARCSource(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteDMARCSource(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
