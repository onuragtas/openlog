package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/scim"
	"github.com/onuragtas/openlog/internal/sso"
)

// SetSSO enables single sign-on, domain verification and SCIM (docs/contracts/api.md "Single sign-on", "SCIM";
// D-077, D-078). Requires SetAccounts; must be called before Run.
func (s *Server) SetSSO(svc *sso.Service) {
	s.sso = svc
	s.srv.Handler = s.Handler()
}

// ssoService is the type of Server.sso (declared here so api.go needs no import of internal/sso).
type ssoService = *sso.Service

// maxACSBody bounds the form posted to the SAML assertion consumer service.
const maxACSBody = 1 << 20

// decodeJSONLimit is decodeJSON with a larger body limit (pasted SAML metadata).
func decodeJSONLimit(r *http.Request, v any, limit int64) error {
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct != "application/json" {
		return badRequest("Content-Type must be application/json")
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, limit)).Decode(v); err != nil {
		return badRequest("invalid JSON body: %v", err)
	}
	return nil
}

func (s *Server) ssoRoutes(mux *http.ServeMux) {
	if s.accounts == nil || s.sso == nil {
		return
	}
	authed := func(pattern string, h accountFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			if err := h(rec, r, p); err != nil {
				s.writeAccountError(rec, pattern, err)
			}
		}))
	}
	public := func(pattern string, h publicFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			if err := h(rec, r); err != nil {
				s.writeAccountError(rec, pattern, err)
			}
		}))
	}

	public("POST /api/v1/auth/sso/discover", s.ssoDiscover)
	public("POST /api/v1/auth/sso/start", s.ssoStart)
	// An app on a device (D-202).
	public("POST /api/v1/auth/sso/device/start", s.ssoDeviceStart)
	public("POST /api/v1/auth/sso/device", s.ssoDeviceExchange)
	public("GET /api/v1/sso/device/begin", s.ssoDeviceBegin)
	public("GET /api/v1/sso/device/signed-out", s.ssoDeviceSignedOut)
	public("GET /api/v1/sso/oidc/callback", s.ssoOIDCCallback)
	public("GET /api/v1/sso/oidc/logout/callback", s.ssoOIDCLogoutCallback)
	public("GET /api/v1/sso/saml/{connection_id}/metadata", s.ssoSAMLMetadata)
	public("POST /api/v1/sso/saml/{connection_id}/acs", s.ssoSAMLACS)
	public("GET /api/v1/sso/saml/{connection_id}/slo", s.ssoSAMLSLO)
	public("POST /api/v1/sso/saml/{connection_id}/slo", s.ssoSAMLSLO)
	// Back-channel and front-channel logout from the identity provider (D-098).
	public("POST /api/v1/sso/saml/{connection_id}/slo/soap", s.ssoSAMLSOAPLogout)
	public("POST /api/v1/sso/oidc/{connection_id}/backchannel-logout", s.ssoOIDCBackchannelLogout)
	public("GET /api/v1/sso/oidc/{connection_id}/frontchannel-logout", s.ssoOIDCFrontchannelLogout)
	public("GET /api/v1/sso/saml/complete", s.ssoSAMLComplete)
	public("POST /api/v1/sso/domains/verify-email", s.ssoVerifyDomainEmail)

	authed("GET /api/v1/auth/sso/session", s.ssoSessionInfo)
	authed("POST /api/v1/auth/sso/logout", s.ssoLogout)

	// Single-connection API (the organization's default connection, D-077).
	authed("GET /api/v1/sso/connection", s.ssoGetConnection)
	authed("PUT /api/v1/sso/connection", s.ssoSaveConnection)
	authed("DELETE /api/v1/sso/connection", s.ssoDeleteConnection)
	authed("POST /api/v1/sso/connection/test", s.ssoTestConnection)
	authed("POST /api/v1/sso/connection/test/start", s.ssoStartTest)
	authed("PUT /api/v1/sso/enforcement", s.ssoEnforcement)
	authed("GET /api/v1/sso/role-mappings", s.ssoListRoleMappings)
	authed("PUT /api/v1/sso/role-mappings", s.ssoReplaceRoleMappings)

	// Several connections per organization (D-088).
	authed("GET /api/v1/sso/connections", s.ssoListConnections)
	authed("POST /api/v1/sso/connections", s.ssoCreateConnection)
	authed("GET /api/v1/sso/connections/{id}", s.ssoGetConnection)
	authed("PUT /api/v1/sso/connections/{id}", s.ssoUpdateConnection)
	authed("DELETE /api/v1/sso/connections/{id}", s.ssoDeleteConnection)
	authed("POST /api/v1/sso/connections/{id}/test", s.ssoTestConnection)
	authed("POST /api/v1/sso/connections/{id}/test/start", s.ssoStartTest)
	authed("POST /api/v1/sso/connections/{id}/refresh", s.ssoRefreshConnection)
	authed("POST /api/v1/sso/connections/{id}/metadata/accept", s.ssoAcceptMetadata)
	authed("PUT /api/v1/sso/connections/{id}/enforcement", s.ssoEnforcement)
	authed("GET /api/v1/sso/connections/{id}/role-mappings", s.ssoListRoleMappings)
	authed("PUT /api/v1/sso/connections/{id}/role-mappings", s.ssoReplaceRoleMappings)

	authed("GET /api/v1/sso/domains", s.ssoListDomains)
	authed("POST /api/v1/sso/domains", s.ssoAddDomain)
	authed("PUT /api/v1/sso/domains/{id}", s.ssoAssignDomain)
	authed("POST /api/v1/sso/domains/{id}/verify", s.ssoVerifyDomain)
	authed("DELETE /api/v1/sso/domains/{id}", s.ssoDeleteDomain)
	authed("GET /api/v1/scim/tokens", s.scimListTokens)
	authed("POST /api/v1/scim/tokens", s.scimCreateToken)
	authed("DELETE /api/v1/scim/tokens/{id}", s.scimRevokeToken)

	h := scim.NewHandler(s.sso, s.accounts.Meta, s.log)
	mux.Handle(scim.BasePath+"/", s.instrument(scim.BasePath, func(rec *statusRecorder, r *http.Request) { h.ServeHTTP(rec, r) }))
}

// ---- response shapes ----

type ssoOIDCJSON struct {
	Issuer               string   `json:"issuer"`
	ClientID             string   `json:"client_id"`
	Scopes               []string `json:"scopes"`
	RequireEmailVerified bool     `json:"require_email_verified"`
	ClientSecretSet      bool     `json:"client_secret_set"`
}

type ssoSAMLJSON struct {
	IdPMetadataURL      string   `json:"idp_metadata_url"`
	IdPEntityID         string   `json:"idp_entity_id"`
	IdPSSOURL           string   `json:"idp_sso_url"`
	IdPSLOURL           *string  `json:"idp_slo_url"`
	IdPCertificates     []string `json:"idp_certificates"`
	IdPCertNotAfter     *string  `json:"idp_cert_not_after"`
	AllowIdPInitiated   bool     `json:"allow_idp_initiated"`
	RelayStateAllowlist []string `json:"relay_state_allowlist"`
	SignAuthnRequests   bool     `json:"sign_authn_requests"`
	// Metadata trust (D-098).
	MetadataSigningCertificates []string                `json:"metadata_signing_certificates"`
	AllowUnsignedMetadata       bool                    `json:"allow_unsigned_metadata"`
	PendingMetadata             *ssoPendingMetadataJSON `json:"pending_metadata"`
}

type ssoPendingMetadataJSON struct {
	Digest            string   `json:"digest"`
	Reason            string   `json:"reason"`
	DetectedAt        string   `json:"detected_at"`
	IdPCertificates   []string `json:"idp_certificates"`
	IdPSSOURL         string   `json:"idp_sso_url"`
	IdPSLOURL         *string  `json:"idp_slo_url"`
	SignerCertificate *string  `json:"signer_certificate"`
}

type ssoTestJSON struct {
	At      string         `json:"at"`
	OK      bool           `json:"ok"`
	Current bool           `json:"current"`
	Error   string         `json:"error"`
	Details map[string]any `json:"details"`
}

type ssoHealthJSON struct {
	Status             string  `json:"status"`
	Message            string  `json:"message"`
	CheckedAt          *string `json:"checked_at"`
	NextAt             *string `json:"next_at"`
	Failures           int     `json:"failures"`
	MetadataValidUntil *string `json:"metadata_valid_until"`
}

type ssoConnectionJSON struct {
	ID                       string        `json:"id"`
	Protocol                 string        `json:"protocol"`
	Name                     string        `json:"name"`
	Enabled                  bool          `json:"enabled"`
	Default                  bool          `json:"default"`
	OIDC                     *ssoOIDCJSON  `json:"oidc"`
	SAML                     *ssoSAMLJSON  `json:"saml"`
	EmailAttribute           string        `json:"email_attribute"`
	NameAttribute            string        `json:"name_attribute"`
	GroupsAttribute          string        `json:"groups_attribute"`
	JITEnabled               bool          `json:"jit_enabled"`
	DefaultRole              string        `json:"default_role"`
	SessionMaxAgeSeconds     int64         `json:"session_max_age_seconds"`
	LogoutRedirectAllowlist  []string      `json:"logout_redirect_allowlist"`
	AllowExternalInvitations bool          `json:"allow_external_invitations"`
	Enforce                  bool          `json:"enforce"`
	BreakGlassUserIDs        []string      `json:"break_glass_user_ids"`
	ConfigVersion            int           `json:"config_version"`
	Tested                   bool          `json:"tested"`
	LastTest                 *ssoTestJSON  `json:"last_test"`
	Health                   ssoHealthJSON `json:"health"`
	CreatedAt                string        `json:"created_at"`
	UpdatedAt                string        `json:"updated_at"`
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func (s *Server) ssoConnectionResponse(c sso.Connection, isDefault bool) *ssoConnectionJSON {
	h := s.sso.ConnectionHealth(c)
	out := &ssoConnectionJSON{ID: c.ID, Protocol: string(c.Protocol), Name: c.Name, Enabled: c.Enabled, Default: isDefault,
		EmailAttribute: c.EmailAttribute, NameAttribute: c.NameAttribute, GroupsAttribute: c.GroupsAttribute,
		JITEnabled: c.JITEnabled, DefaultRole: string(c.DefaultRole), SessionMaxAgeSeconds: int64(c.SessionMaxAge / time.Second),
		LogoutRedirectAllowlist: nonNilStrings(c.LogoutRedirectAllowlist), AllowExternalInvitations: c.AllowExternalInvitations,
		Enforce: c.Enforce, BreakGlassUserIDs: nonNilStrings(c.BreakGlassUserIDs), ConfigVersion: c.ConfigVersion, Tested: c.Tested(),
		Health: ssoHealthJSON{Status: h.Status, Message: h.Message, CheckedAt: optTime(h.CheckedAt), NextAt: optTime(h.NextAt),
			Failures: h.Failures, MetadataValidUntil: optTime(h.MetadataValidUntil)},
		CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt)}
	if c.OIDC != nil {
		out.OIDC = &ssoOIDCJSON{Issuer: c.OIDC.Issuer, ClientID: c.OIDC.ClientID, Scopes: nonNilStrings(c.OIDC.Scopes),
			RequireEmailVerified: c.OIDC.RequireEmailVerified, ClientSecretSet: len(c.SecretEnc) > 0}
	}
	if c.SAML != nil {
		out.SAML = &ssoSAMLJSON{IdPMetadataURL: c.SAML.IdPMetadataURL, IdPEntityID: c.SAML.IdPEntityID, IdPSSOURL: c.SAML.IdPSSOURL,
			IdPSLOURL: ssoOptString(c.SAML.IdPSLOURL), IdPCertificates: nonNilStrings(c.SAML.IdPCertificates), AllowIdPInitiated: c.SAML.AllowIdPInitiated,
			RelayStateAllowlist: nonNilStrings(c.SAML.RelayStateAllowlist), SignAuthnRequests: c.SAML.SignAuthnRequests,
			MetadataSigningCertificates: sso.CertificateFingerprints(c.SAML.MetadataSigningCerts), AllowUnsignedMetadata: c.SAML.AllowUnsignedMetadata}
		if pm := c.SAML.PendingMetadata; pm != nil {
			out.SAML.PendingMetadata = &ssoPendingMetadataJSON{Digest: pm.Digest, Reason: pm.Reason, DetectedAt: formatTime(pm.DetectedAt),
				IdPCertificates: nonNilStrings(pm.IdPCertificates), IdPSSOURL: pm.IdPSSOURL, IdPSLOURL: ssoOptString(pm.IdPSLOURL),
				SignerCertificate: ssoOptString(pm.SignerCertificate)}
		}
		if c.SAML.IdPCertNotAfter != "" {
			v := c.SAML.IdPCertNotAfter
			out.SAML.IdPCertNotAfter = &v
		}
	}
	if c.LastTestAt != nil {
		d := c.LastTestDetails
		if d == nil {
			d = map[string]any{}
		}
		// current: a successful test of the current settings; a failed test is always the latest attempt.
		out.LastTest = &ssoTestJSON{At: formatTime(*c.LastTestAt), OK: c.LastTestOK, Current: !c.LastTestOK || c.Tested(),
			Error: c.LastTestError, Details: d}
	}
	return out
}

// writeSSOState answers the SSO settings: c is the addressed connection (nil: none), all connections are listed.
func (s *Server) writeSSOState(w http.ResponseWriter, r *http.Request, p *auth.Principal, c *sso.Connection, status int) error {
	conns, err := s.sso.ListConnections(r.Context(), p)
	if err != nil {
		return err
	}
	sp := map[string]any{"oidc_redirect_uri": s.sso.OIDCRedirectURL(), "oidc_post_logout_redirect_uri": s.sso.OIDCPostLogoutRedirectURL(),
		"scim_base_url": s.sso.SCIMBaseURL(), "saml_entity_id": nil, "saml_acs_url": nil, "saml_slo_url": nil, "saml_metadata_url": nil,
		"saml_certificate_pem": nil, "saml_slo_soap_url": nil, "oidc_backchannel_logout_uri": nil, "oidc_frontchannel_logout_uri": nil}
	var conn *ssoConnectionJSON
	list := make([]*ssoConnectionJSON, 0, len(conns))
	for i, x := range conns {
		list = append(list, s.ssoConnectionResponse(x, i == 0))
	}
	if c != nil {
		isDefault := len(conns) > 0 && conns[0].ID == c.ID
		conn = s.ssoConnectionResponse(*c, isDefault)
		if c.Protocol == sso.ProtocolSAML && c.SAML != nil {
			sp["saml_entity_id"], sp["saml_acs_url"], sp["saml_slo_url"] = s.sso.SAMLEntityID(c.ID), s.sso.SAMLACSURL(c.ID), s.sso.SAMLSLOURL(c.ID)
			sp["saml_metadata_url"], sp["saml_certificate_pem"] = s.sso.SAMLEntityID(c.ID), c.SAML.SPCertificatePEM
			sp["saml_slo_soap_url"] = s.sso.SAMLSOAPLogoutURL(c.ID)
		}
		if c.Protocol == sso.ProtocolOIDC {
			sp["oidc_backchannel_logout_uri"], sp["oidc_frontchannel_logout_uri"] = s.sso.OIDCBackchannelLogoutURL(c.ID), s.sso.OIDCFrontchannelLogoutURL(c.ID)
		}
	}
	cfg := s.sso.Config()
	writeJSON(w, status, map[string]any{"available": s.sso.Available(), "secrets_encrypted": cfg.SecretBox.Encrypted(),
		"scim_enabled": s.sso.SCIMEnabled(), "email_verification_available": cfg.Mailer != nil && cfg.PublicURL != "",
		"domain_email_local_parts": sso.DomainEmailLocalParts, "service_provider": sp, "connection": conn, "connections": list})
	return nil
}

// ---- admin ----

func (s *Server) ssoGetConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	c, err := s.sso.GetConnection(r.Context(), p, r.PathValue("id"))
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) && r.PathValue("id") == "" {
			return s.writeSSOState(w, r, p, nil, http.StatusOK)
		}
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

func (s *Server) ssoListConnections(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.writeSSOState(w, r, p, nil, http.StatusOK)
}

func parseConnectionInput(r *http.Request) (sso.ConnectionInput, error) {
	var in struct {
		Protocol string `json:"protocol"`
		Name     string `json:"name"`
		Enabled  bool   `json:"enabled"`
		OIDC     *struct {
			Issuer               string   `json:"issuer"`
			ClientID             string   `json:"client_id"`
			ClientSecret         *string  `json:"client_secret"`
			Scopes               []string `json:"scopes"`
			RequireEmailVerified *bool    `json:"require_email_verified"`
		} `json:"oidc"`
		SAML *struct {
			IdPMetadataURL      string   `json:"idp_metadata_url"`
			IdPMetadataXML      string   `json:"idp_metadata_xml"`
			AllowIdPInitiated   bool     `json:"allow_idp_initiated"`
			RelayStateAllowlist []string `json:"relay_state_allowlist"`
			SignAuthnRequests   bool     `json:"sign_authn_requests"`
			// Metadata trust (D-098): omitted certificate keeps the pinned one of an unchanged URL, "" removes it.
			MetadataSigningCertificatePEM *string `json:"metadata_signing_certificate_pem"`
			AllowUnsignedMetadata         bool    `json:"allow_unsigned_metadata"`
		} `json:"saml"`
		EmailAttribute           string   `json:"email_attribute"`
		NameAttribute            string   `json:"name_attribute"`
		GroupsAttribute          string   `json:"groups_attribute"`
		JITEnabled               *bool    `json:"jit_enabled"`
		DefaultRole              string   `json:"default_role"`
		SessionMaxAgeSeconds     int64    `json:"session_max_age_seconds"`
		LogoutRedirectAllowlist  []string `json:"logout_redirect_allowlist"`
		AllowExternalInvitations *bool    `json:"allow_external_invitations"`
	}
	if err := decodeJSONLimit(r, &in, 1<<20); err != nil {
		return sso.ConnectionInput{}, err
	}
	if in.SessionMaxAgeSeconds < 0 || in.SessionMaxAgeSeconds > 1<<31 {
		return sso.ConnectionInput{}, badRequest("session_max_age_seconds is out of range")
	}
	ci := sso.ConnectionInput{Protocol: sso.Protocol(in.Protocol), Name: in.Name, Enabled: in.Enabled,
		EmailAttribute: in.EmailAttribute, NameAttribute: in.NameAttribute, GroupsAttribute: in.GroupsAttribute,
		JITEnabled: in.JITEnabled, DefaultRole: auth.Role(in.DefaultRole), SessionMaxAge: time.Duration(in.SessionMaxAgeSeconds) * time.Second,
		LogoutRedirectAllowlist: in.LogoutRedirectAllowlist, AllowExternalInvitations: in.AllowExternalInvitations}
	switch ci.Protocol {
	case sso.ProtocolOIDC:
		if in.OIDC == nil {
			return ci, badRequest("oidc settings are required")
		}
		ci.Issuer, ci.ClientID, ci.ClientSecret, ci.Scopes, ci.RequireEmailVerified =
			in.OIDC.Issuer, in.OIDC.ClientID, in.OIDC.ClientSecret, in.OIDC.Scopes, in.OIDC.RequireEmailVerified
	case sso.ProtocolSAML:
		if in.SAML == nil {
			return ci, badRequest("saml settings are required")
		}
		ci.IdPMetadataURL, ci.IdPMetadataXML, ci.AllowIdPInitiated, ci.RelayStateAllowlist, ci.SignAuthnRequests =
			in.SAML.IdPMetadataURL, in.SAML.IdPMetadataXML, in.SAML.AllowIdPInitiated, in.SAML.RelayStateAllowlist, in.SAML.SignAuthnRequests
		ci.MetadataSigningCertificatePEM, ci.AllowUnsignedMetadata = in.SAML.MetadataSigningCertificatePEM, in.SAML.AllowUnsignedMetadata
	}
	return ci, nil
}

func (s *Server) ssoSaveConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ci, err := parseConnectionInput(r)
	if err != nil {
		return err
	}
	c, err := s.sso.SaveConnection(r.Context(), p, ci, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

func (s *Server) ssoCreateConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ci, err := parseConnectionInput(r)
	if err != nil {
		return err
	}
	c, err := s.sso.CreateConnection(r.Context(), p, ci, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusCreated)
}

func (s *Server) ssoUpdateConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ci, err := parseConnectionInput(r)
	if err != nil {
		return err
	}
	c, err := s.sso.UpdateConnection(r.Context(), p, r.PathValue("id"), ci, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

func (s *Server) ssoDeleteConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.sso.DeleteConnection(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) ssoTestConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	checks, err := s.sso.TestConnection(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r))
	if err != nil {
		return err
	}
	type checkJSON struct {
		Name    string `json:"name"`
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}
	out := make([]checkJSON, 0, len(checks))
	ok := true
	for _, c := range checks {
		out = append(out, checkJSON{c.Name, c.OK, c.Message})
		ok = ok && c.OK
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "checks": out})
	return nil
}

func (s *Server) ssoStartTest(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	st, err := s.sso.StartTest(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r))
	if err != nil {
		return err
	}
	if st.Binding != "" { // not for a device, see sso.Service.BeginDevice
		http.SetCookie(w, s.sso.BindingCookie(st))
	}
	writeJSON(w, http.StatusOK, map[string]string{"redirect_url": st.URL})
	return nil
}

func (s *Server) ssoRefreshConnection(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	c, err := s.sso.RefreshNow(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

func (s *Server) ssoAcceptMetadata(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Digest string `json:"digest"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	c, err := s.sso.AcceptMetadata(r.Context(), p, r.PathValue("id"), in.Digest, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

func (s *Server) ssoEnforcement(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enforce           bool     `json:"enforce"`
		BreakGlassUserIDs []string `json:"break_glass_user_ids"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	c, err := s.sso.UpdateEnforcement(r.Context(), p, r.PathValue("id"), in.Enforce, in.BreakGlassUserIDs, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.writeSSOState(w, r, p, &c, http.StatusOK)
}

type roleMappingJSON struct {
	Group string `json:"group"`
	Role  string `json:"role"`
}

func roleMappingsResponse(ms []sso.RoleMapping, connectionID string) map[string]any {
	out := make([]roleMappingJSON, 0, len(ms))
	for _, m := range ms {
		out = append(out, roleMappingJSON{m.Group, string(m.Role)})
	}
	return map[string]any{"mappings": out, "connection_id": ssoOptString(connectionID)}
}

func (s *Server) ssoListRoleMappings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ms, err := s.sso.ListRoleMappings(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, roleMappingsResponse(ms, r.PathValue("id")))
	return nil
}

func (s *Server) ssoReplaceRoleMappings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Mappings []roleMappingJSON `json:"mappings"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	ms := make([]sso.RoleMapping, 0, len(in.Mappings))
	for _, m := range in.Mappings {
		ms = append(ms, sso.RoleMapping{Group: m.Group, Role: auth.Role(m.Role)})
	}
	out, err := s.sso.ReplaceRoleMappings(r.Context(), p, r.PathValue("id"), ms, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, roleMappingsResponse(out, r.PathValue("id")))
	return nil
}

type domainJSON struct {
	ID                 string            `json:"id"`
	Domain             string            `json:"domain"`
	Verified           bool              `json:"verified"`
	VerifiedAt         *string           `json:"verified_at"`
	VerificationMethod *string           `json:"verification_method"`
	DNSRecord          map[string]string `json:"dns_record"`
	EmailAddress       *string           `json:"email_address"`
	EmailExpiresAt     *string           `json:"email_expires_at"`
	LastCheckedAt      *string           `json:"last_checked_at"`
	ConnectionID       *string           `json:"connection_id"`
	CreatedAt          string            `json:"created_at"`
}

func ssoOptString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func domainResponse(d sso.Domain) domainJSON {
	name, value := sso.DNSRecord(d)
	out := domainJSON{ID: d.ID, Domain: d.Domain, Verified: d.VerifiedAt != nil, VerifiedAt: optTime(d.VerifiedAt),
		VerificationMethod: ssoOptString(d.VerificationMethod), DNSRecord: map[string]string{"type": "TXT", "name": name, "value": value},
		EmailAddress: ssoOptString(d.EmailAddress), EmailExpiresAt: optTime(d.EmailExpiresAt), LastCheckedAt: optTime(d.LastCheckedAt),
		ConnectionID: ssoOptString(d.ConnectionID), CreatedAt: formatTime(d.CreatedAt)}
	if d.EmailExpiresAt == nil {
		out.EmailAddress = nil
	}
	return out
}

func (s *Server) ssoListDomains(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ds, err := s.sso.ListDomains(r.Context(), p)
	if err != nil {
		return err
	}
	out := make([]domainJSON, 0, len(ds))
	for _, d := range ds {
		out = append(out, domainResponse(d))
	}
	writeJSON(w, http.StatusOK, map[string]any{"domains": out})
	return nil
}

func (s *Server) ssoAddDomain(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Domain string `json:"domain"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	d, err := s.sso.AddDomain(r.Context(), p, in.Domain, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, domainResponse(d))
	return nil
}

func (s *Server) ssoAssignDomain(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		ConnectionID *string `json:"connection_id"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	id := ""
	if in.ConnectionID != nil {
		id = *in.ConnectionID
	}
	d, err := s.sso.AssignDomain(r.Context(), p, r.PathValue("id"), id, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, domainResponse(d))
	return nil
}

func (s *Server) ssoVerifyDomain(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Method         string `json:"method"`
		EmailLocalPart string `json:"email_local_part"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	var d sso.Domain
	var err error
	switch in.Method {
	case "dns_txt", "":
		d, err = s.sso.VerifyDomainDNS(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r))
	case "email":
		d, err = s.sso.SendDomainVerificationEmail(r.Context(), p, r.PathValue("id"), in.EmailLocalPart, s.accounts.Meta(r))
	default:
		return badRequest("method must be dns_txt or email")
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, domainResponse(d))
	return nil
}

func (s *Server) ssoDeleteDomain(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.sso.DeleteDomain(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type scimTokenJSON struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Prefix         string  `json:"prefix"`
	CreatedByEmail string  `json:"created_by_email"`
	CreatedAt      string  `json:"created_at"`
	LastUsedAt     *string `json:"last_used_at"`
	ExpiresAt      *string `json:"expires_at"`
	RevokedAt      *string `json:"revoked_at"`
}

func scimTokenResponse(t sso.SCIMToken) scimTokenJSON {
	return scimTokenJSON{ID: t.ID, Name: t.Name, Prefix: t.Prefix, CreatedByEmail: t.CreatedByEmail, CreatedAt: formatTime(t.CreatedAt),
		LastUsedAt: optTime(t.LastUsedAt), ExpiresAt: optTime(t.ExpiresAt), RevokedAt: optTime(t.RevokedAt)}
}

func (s *Server) scimListTokens(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ts, err := s.sso.ListSCIMTokens(r.Context(), p)
	if err != nil {
		return err
	}
	out := make([]scimTokenJSON, 0, len(ts))
	for _, t := range ts {
		out = append(out, scimTokenResponse(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out, "base_url": s.sso.SCIMBaseURL(), "enabled": s.sso.SCIMEnabled()})
	return nil
}

func (s *Server) scimCreateToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Name      string  `json:"name"`
		ExpiresAt *string `json:"expires_at"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	var expires *time.Time
	if in.ExpiresAt != nil && *in.ExpiresAt != "" {
		t, err := parseTime(*in.ExpiresAt)
		if err != nil {
			return badRequest("expires_at: %v", err)
		}
		expires = &t
	}
	t, secret, err := s.sso.CreateSCIMToken(r.Context(), p, in.Name, expires, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": scimTokenResponse(t), "secret": secret})
	return nil
}

func (s *Server) scimRevokeToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.sso.RevokeSCIMToken(r.Context(), p, r.PathValue("id"), s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- public sign-in ----

func (s *Server) ssoDiscover(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	d, err := s.sso.Discover(r.Context(), in.Email, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	out := map[string]any{"sso": d.SSO, "organization_name": nil, "connection_name": nil, "protocol": nil, "enforced": d.Enforced}
	if d.SSO {
		out["organization_name"], out["connection_name"], out["protocol"] = d.OrganizationName, d.ConnectionName, d.Protocol
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) ssoStart(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Redirect string `json:"redirect"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	st, err := s.sso.StartLogin(r.Context(), in.Email, in.Redirect, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	http.SetCookie(w, s.sso.BindingCookie(st))
	writeJSON(w, http.StatusOK, map[string]string{"redirect_url": st.URL})
	return nil
}

// ssoDeviceStart is ssoStart for an app: the answer is an address for the system's authentication browser.
func (s *Server) ssoDeviceStart(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email         string `json:"email"`
		CodeChallenge string `json:"code_challenge"`
		DeviceName    string `json:"device_name"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	st, err := s.sso.StartDeviceLogin(r.Context(), in.Email, in.CodeChallenge, in.DeviceName, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": st.URL, "expires_at": formatTime(st.Expires)})
	return nil
}

// ssoDeviceBegin is the first thing that browser opens.
func (s *Server) ssoDeviceBegin(w http.ResponseWriter, r *http.Request) error {
	st, page := s.sso.BeginDevice(r.Context(), r.URL.Query().Get("ticket"), s.accounts.Meta(r))
	if page != nil {
		return s.writeDevicePage(w, r, page)
	}
	http.SetCookie(w, s.sso.BindingCookie(st))
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Location", st.URL)
	w.WriteHeader(http.StatusSeeOther)
	return nil
}

// ssoDeviceExchange answers like a sign-in with a password on a device (loginDevice).
func (s *Server) ssoDeviceExchange(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	res, err := s.sso.ExchangeDeviceCode(r.Context(), in.Code, in.CodeVerifier, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.startDeviceSession(w, r, res)
}

func (s *Server) ssoDeviceSignedOut(w http.ResponseWriter, r *http.Request) error {
	return s.writeDevicePage(w, r, sso.DeviceSignedOutPage())
}

func (s *Server) writeDevicePage(w http.ResponseWriter, r *http.Request, p *sso.DevicePage) error {
	b, err := p.HTML(s.accounts.Meta(r).Locale)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", sso.DevicePageCSP)
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
	return nil
}

func cookieReader(r *http.Request) func(string) string {
	return func(name string) string {
		if c, err := r.Cookie(name); err == nil {
			return c.Value
		}
		return ""
	}
}

// ---- single logout ----

func (s *Server) ssoSessionInfo(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	info, err := s.sso.SessionInfo(r.Context(), p)
	if err != nil {
		return err
	}
	out := map[string]any{"sso": info.SSO, "protocol": nil, "connection_id": nil, "connection_name": nil, "idp_logout": info.IdPLogout}
	if info.SSO {
		out["protocol"], out["connection_id"], out["connection_name"] = info.Protocol, info.ConnectionID, info.ConnectionName
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) ssoLogout(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Redirect string `json:"redirect"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(r, &in); err != nil {
			return err
		}
	}
	res, err := s.sso.Logout(r.Context(), p, in.Redirect, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	http.SetCookie(w, s.accounts.ClearedCookie())
	out := map[string]any{"protocol": nil, "redirect_url": ssoOptString(res.RedirectURL), "post": nil, "revoked_sessions": res.Revoked}
	if res.Protocol != "" {
		out["protocol"] = res.Protocol
	}
	if res.PostURL != "" {
		out["post"] = map[string]any{"url": res.PostURL, "fields": res.PostFields}
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) ssoOIDCLogoutCallback(w http.ResponseWriter, r *http.Request) error {
	return s.ssoRedirect(w, r, s.sso.OIDCLogoutCallback(r.Context(), r.URL.Query().Get("state")))
}

func (s *Server) ssoSAMLSLO(w http.ResponseWriter, r *http.Request) error {
	in := sso.SLOInput{Method: r.Method, RawQuery: r.URL.RawQuery, Form: url.Values{}}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, maxACSBody)
		if err := r.ParseForm(); err != nil {
			return badRequest("invalid form body")
		}
		in.Form = r.PostForm
	}
	o := s.sso.SAMLSLO(r.Context(), r.PathValue("connection_id"), in, s.accounts.Meta(r))
	w.Header().Set("Referrer-Policy", "no-referrer")
	switch {
	case o.HTML != nil:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", o.CSP)
		w.Header().Set("X-Frame-Options", "DENY")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(o.HTML)
	case o.External:
		w.Header().Set("Location", o.Redirect)
		w.WriteHeader(http.StatusSeeOther)
	default:
		return s.ssoRedirect(w, r, sso.Outcome{Redirect: o.Redirect})
	}
	return nil
}

// maxLogoutBody bounds the form of an OIDC back-channel logout.
const maxLogoutBody = 64 << 10

// ssoOIDCBackchannelLogout is the OIDC back-channel logout URI: 200 when the logout_token was accepted, 400
// {"error", "error_description"} when not, 503 when the sessions could not be ended.
func (s *Server) ssoOIDCBackchannelLogout(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, code, desc string) error {
		writeJSON(w, status, map[string]string{"error": code, "error_description": desc})
		return nil
	}
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/x-www-form-urlencoded" {
		return fail(http.StatusBadRequest, "invalid_request", "Content-Type must be application/x-www-form-urlencoded")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxLogoutBody)
	if err := r.ParseForm(); err != nil {
		return fail(http.StatusBadRequest, "invalid_request", "invalid form body")
	}
	err := s.sso.OIDCBackchannelLogout(r.Context(), r.PathValue("connection_id"), r.PostForm.Get("logout_token"), s.accounts.Meta(r))
	var rejected *sso.LogoutRejectedError
	switch {
	case err == nil:
		w.WriteHeader(http.StatusOK)
		return nil
	case errors.As(err, &rejected):
		return fail(http.StatusBadRequest, "invalid_request", rejected.Reason)
	default:
		return fail(http.StatusServiceUnavailable, "temporarily_unavailable", "single logout is temporarily unavailable")
	}
}

// ssoOIDCFrontchannelLogout is the OIDC front-channel logout URI, loaded by the provider in an iframe: an empty page
// that only the issuer's origin may frame (Content-Security-Policy frame-ancestors, no X-Frame-Options).
func (s *Server) ssoOIDCFrontchannelLogout(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	o := s.sso.OIDCFrontchannelLogout(r.Context(), r.PathValue("connection_id"), q.Get("iss"), q.Get("sid"), s.accounts.Meta(r))
	h := w.Header()
	h.Set("Cache-Control", "no-cache, no-store")
	h.Set("Pragma", "no-cache")
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", o.CSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(o.Status)
	_, _ = w.Write(o.HTML)
	return nil
}

// ssoSAMLSOAPLogout is the SAML SOAP single logout service (back-channel LogoutRequest from the IdP).
func (s *Server) ssoSAMLSOAPLogout(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxACSBody)
	o := sso.SOAPFault("Client", "invalid request body")
	if body, err := io.ReadAll(r.Body); err == nil {
		o = s.sso.SAMLSOAPLogout(r.Context(), r.PathValue("connection_id"), body, s.accounts.Meta(r))
	}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.WriteHeader(o.Status)
	_, _ = w.Write(o.Body)
	return nil
}

// ssoRedirect applies an sso.Outcome: session cookie, binding cookie removal and a 303 to the UI, or the page that leads back to an app.
func (s *Server) ssoRedirect(w http.ResponseWriter, r *http.Request, o sso.Outcome) error {
	if o.Session != nil {
		http.SetCookie(w, s.accounts.SessionCookie(o.Session.Token, o.Session.Session.ExpiresAt))
	}
	if o.ClearCookie != "" {
		http.SetCookie(w, s.sso.ClearBindingCookie(o.ClearCookie))
	}
	if o.Device != nil {
		return s.writeDevicePage(w, r, o.Device)
	}
	target := o.Redirect
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") {
		target = "/"
	}
	// The callback URL carries the authorization code: never send it as Referer to the next page.
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusSeeOther)
	return nil
}

func (s *Server) ssoOIDCCallback(w http.ResponseWriter, r *http.Request) error {
	return s.ssoRedirect(w, r, s.sso.OIDCCallback(r.Context(), r.URL.Query(), cookieReader(r), s.accounts.Meta(r)))
}

func (s *Server) ssoSAMLACS(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxACSBody)
	if err := r.ParseForm(); err != nil {
		return badRequest("invalid form body")
	}
	return s.ssoRedirect(w, r, s.sso.SAMLACS(r.Context(), r.PathValue("connection_id"), r.PostForm.Get("SAMLResponse"), r.PostForm.Get("RelayState"), s.accounts.Meta(r)))
}

func (s *Server) ssoSAMLComplete(w http.ResponseWriter, r *http.Request) error {
	return s.ssoRedirect(w, r, s.sso.SAMLComplete(r.Context(), r.URL.Query().Get("state"), cookieReader(r), s.accounts.Meta(r)))
}

func (s *Server) ssoSAMLMetadata(w http.ResponseWriter, r *http.Request) error {
	c, err := s.sso.Store().GetConnectionByID(r.Context(), r.PathValue("connection_id"))
	if err != nil || c.Protocol != sso.ProtocolSAML {
		if err == nil || errors.Is(err, auth.ErrNotFound) {
			return notFound("no such SAML connection")
		}
		return err
	}
	b, err := s.sso.SAMLMetadata(c)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
	return nil
}

func (s *Server) ssoVerifyDomainEmail(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	d, err := s.sso.ConsumeDomainEmailToken(r.Context(), in.Token, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"domain": d.Domain})
	return nil
}
