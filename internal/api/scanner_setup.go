package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/ratelimit"
	"github.com/onuragtas/openlog/internal/security"
)

// Setting up openlog-scanner from the console (docs/contracts/scanner.md §2 and §9, D-170): a one-time code that the scanner exchanges for
// its own key, removing a scanner, and the settings it takes from here. openlog never starts a container; the code is given to the machine
// by the person who creates it.

// A code has 192 random bits. The limits only keep somebody who tries anyway from costing anything.
const (
	enrollPurpose       = "scanner-enroll"
	enrollPerIP         = 30 // per minute
	enrollRefusalsPerIP = 10
)

func (s *Server) scannerSetupRoutes(mux *http.ServeMux, route func(string, auth.Action, accountFunc), only func(accountFunc) accountFunc) {
	route("POST /api/v1/security/scanner/codes", auth.ActManageScanner, only(s.createScannerCode))
	route("DELETE /api/v1/security/scanner/codes/{id}", auth.ActManageScanner, only(s.deleteScannerCode))
	route("DELETE /api/v1/security/scanner/scanners/{id}", auth.ActManageScanner, only(s.removeScanner))
	route("PUT /api/v1/security/scanner/options", auth.ActManageScanner, only(s.updateScannerOptions))
	if s.publicShares == nil { // its limiter is the one for requests without a login (dashboard_public.go)
		s.publicShares = newShareLimiter(defaultShareLimits)
	}
	// The scanner itself.
	route("GET /api/v1/security/scanner/config", auth.ActRunScans, only(s.scannerConfig))
	const enroll = "POST /api/v1/security/scanner/enroll" // the only one without a login: the code is the credential
	mux.Handle(enroll, s.instrument(enroll, func(rec *statusRecorder, r *http.Request) {
		noStore(rec)
		if err := s.enrollScanner(rec, r); err != nil {
			s.writeAccountError(rec, enroll, securityError(err))
		}
	}))
}

// ---- response shapes ----

type scannerCodeJSON struct {
	ID             string `json:"id"`
	CreatedByEmail string `json:"created_by_email"`
	ExpiresAt      string `json:"expires_at"`
	// Code is in the answer to its creation and never again.
	Code string `json:"code,omitempty"`
}

type scannerGitHubJSON struct {
	APIURL          string  `json:"api_url"`
	TokenSet        bool    `json:"token_set"`
	TokenSetAt      *string `json:"token_set_at"`
	TokenSetByEmail string  `json:"token_set_by_email"`
	TokenUnreadable bool    `json:"token_unreadable"`
}

type scannerOptionsJSON struct {
	NucleiRate    int               `json:"nuclei_rate"`
	NucleiUpdates bool              `json:"nuclei_updates"`
	DisabledScans []string          `json:"disabled_scans"`
	CTURL         string            `json:"ct_url"`
	GitHub        scannerGitHubJSON `json:"github"`
	// SecretsConfigured: a token can be stored.
	SecretsConfigured bool `json:"secrets_configured"`
}

func (s *Server) scannerOptionsResponse(x *security.ScannerConfig) scannerOptionsJSON {
	out := scannerOptionsJSON{NucleiRate: x.NucleiRate, NucleiUpdates: x.NucleiUpdates, DisabledScans: x.DisabledScans, CTURL: x.CTURL, SecretsConfigured: s.security.SecretsConfigured(),
		GitHub: scannerGitHubJSON{APIURL: x.GitHubURL(), TokenSet: x.TokenSet, TokenSetAt: optTime(x.TokenSetAt), TokenSetByEmail: x.TokenEmail, TokenUnreadable: x.TokenUnreadable}}
	if out.NucleiRate == 0 {
		out.NucleiRate = security.DefaultNucleiRate
	}
	if out.CTURL == "" {
		out.CTURL = security.DefaultCTURL
	}
	return out
}

// scannerSetup adds what the console shows about setting up to the answer of GET /security/scanner.
func (s *Server) scannerSetup(ctx context.Context, orgID string, resp map[string]any) error {
	x, err := s.security.ScannerConfig(ctx, orgID)
	if err != nil {
		return err
	}
	code, err := s.security.PendingScannerCode(ctx, orgID)
	if err != nil {
		return err
	}
	resp["options"], resp["pending_code"] = s.scannerOptionsResponse(x), nil
	if code != nil {
		resp["pending_code"] = scannerCodeJSON{ID: code.ID, CreatedByEmail: code.Email, ExpiresAt: formatTime(code.ExpiresAt)}
	}
	return nil
}

// ---- people ----

func (s *Server) createScannerCode(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	code, err := auth.NewSecret(security.ScannerCodePrefix)
	if err != nil {
		return err
	}
	x, err := s.security.CreateScannerCode(r.Context(), p.OrgID, code, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, scannerCodeJSON{ID: x.ID, CreatedByEmail: x.Email, ExpiresAt: formatTime(x.ExpiresAt), Code: code})
	return nil
}

func (s *Server) deleteScannerCode(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteScannerCode(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeScanner(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	revoked, err := s.security.RemoveScanner(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"key_revoked": revoked})
	return nil
}

func (s *Server) updateScannerOptions(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		NucleiRate int `json:"nuclei_rate"`
		// NucleiUpdates: absent = on. A console from before it does not send it.
		NucleiUpdates *bool    `json:"nuclei_updates"`
		DisabledScans []string `json:"disabled_scans"`
		CTURL         string   `json:"ct_url"`
		GitHubAPIURL  string   `json:"github_api_url"`
		// GitHubToken: absent = as it is, "" = remove.
		GitHubToken *string `json:"github_token"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	x, err := s.security.UpdateScannerConfig(r.Context(), p.OrgID, security.ScannerConfig{NucleiRate: in.NucleiRate, NucleiUpdates: in.NucleiUpdates == nil || *in.NucleiUpdates, DisabledScans: in.DisabledScans, CTURL: in.CTURL,
		GitHubAPIURL: in.GitHubAPIURL}, in.GitHubToken, s.securityActor(r, p))
	if errors.Is(err, security.ErrNoSecretsKey) {
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, s.scannerOptionsResponse(x))
	return nil
}

// ---- the scanner's side ----

// enrollScanner exchanges a code for a key. The answer is the only place where the key ever stands.
func (s *Server) enrollScanner(w http.ResponseWriter, r *http.Request) error {
	lim, ip := s.publicShares.l, s.clientIP(r) // the limiter that all api pods share (D-096)
	refused := ratelimit.NewKey(enrollPurpose, "refused:"+ip)
	if lim.Exceeded(refused, enrollRefusalsPerIP) || !lim.Allow(r.Context(), ratelimit.NewKey(enrollPurpose, "ip:"+ip), enrollPerIP) {
		return &apiError{http.StatusTooManyRequests, "resource_exhausted", "too many requests; retry later"}
	}
	var in struct {
		Code     string `json:"code"`
		Instance string `json:"instance"`
		Version  string `json:"version"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if !s.scanner.available {
		// A code is made only where scanning is allowed; that may have ended since.
		if ok, err := s.security.ScannerCodeAllowed(r.Context(), in.Code); err != nil {
			return err
		} else if !ok {
			lim.Allow(r.Context(), refused, enrollRefusalsPerIP)
			return errScannerUnavailable
		}
	}
	secret, prefix, hash, err := s.accounts.NewKeyMaterial()
	if err != nil {
		return err
	}
	x, err := s.security.EnrollScanner(r.Context(), in.Code, in.Instance, in.Version, security.ScannerKey{Prefix: prefix, Hash: hash}, ip)
	var used *security.CodeUsedError
	switch {
	case errors.Is(err, security.ErrCodeUnknown), errors.Is(err, security.ErrCodeExpired), errors.Is(err, security.ErrCodeCreator), errors.Is(err, security.ErrCodeLimit), errors.As(err, &used):
		lim.Allow(r.Context(), refused, enrollRefusalsPerIP)
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	case err != nil:
		return err
	}
	writeJSON(w, http.StatusCreated, map[string]any{"api_key": secret, "instance": x.Instance, "organization": x.Organization})
	return nil
}

// scannerConfig answers a scanner with its settings. The token is in it only for a scanner that was enrolled, and only its organization's.
func (s *Server) scannerConfig(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, err := s.security.HandScannerConfig(r.Context(), p.OrgID, p.APIKeyID)
	if err != nil {
		return err
	}
	o := s.scannerOptionsResponse(&x.ScannerConfig)
	writeJSON(w, http.StatusOK, map[string]any{"revision": x.RevisionName(), "organization": p.OrgName, "instance": x.Instance, "nuclei_rate": o.NucleiRate, "nuclei_updates": o.NucleiUpdates, "ct_url": o.CTURL,
		"github": map[string]any{"api_url": o.GitHub.APIURL, "token": x.Token, "token_withheld": x.Withheld}})
	return nil
}
