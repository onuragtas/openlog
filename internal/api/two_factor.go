package api

import (
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
)

// Two-factor sign-in (docs/contracts/api.md "Two-factor sign-in", D-169). The rules are in internal/auth/twofactor.go.

type twoFactorJSON struct {
	Enabled bool `json:"enabled"`
	// Available: it can be set up. The server needs OPENLOG_SECRETS_KEY and the account a password.
	Available         bool `json:"available"`
	RecoveryCodesLeft int  `json:"recovery_codes_left"`
}

// writeTwoFactorChallenge answers a right password. It is an error and not another kind of success, because a client that does not know
// it shows the message of an error, and would take a success for a session.
func writeTwoFactorChallenge(w http.ResponseWriter, e *auth.TwoFactorRequired) {
	var ae *auth.Error
	errors.As(e.Unwrap(), &ae)
	writeJSON(w, http.StatusUnauthorized, map[string]any{"error": map[string]any{"code": string(ae.Code), "message": ae.Message,
		"pending_token": e.Token, "expires_at": formatTime(e.ExpiresAt)}})
}

func (s *Server) twoFactorRoutes(public func(string, publicFunc), authed func(string, accountFunc)) {
	public("POST /api/v1/auth/login/code", s.loginCode)
	public("POST /api/v1/auth/device/code", s.loginDeviceCode)
	authed("POST /api/v1/auth/two-factor", s.startTwoFactor)
	authed("POST /api/v1/auth/two-factor/confirm", s.confirmTwoFactor)
	authed("POST /api/v1/auth/two-factor/disable", s.disableTwoFactor)
	authed("POST /api/v1/auth/two-factor/recovery-codes", s.renewRecoveryCodes)
	authed("DELETE /api/v1/members/{user_id}/two-factor", s.resetMemberTwoFactor)
}

type codeInput struct {
	PendingToken string `json:"pending_token"`
	Code         string `json:"code"`
}

func (s *Server) loginCode(w http.ResponseWriter, r *http.Request) error {
	var in codeInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	meta, browser, err := s.accounts.BrowserMeta(r)
	if err != nil {
		return err
	}
	res, err := s.accounts.CompleteLogin(r.Context(), in.PendingToken, in.Code, auth.SessionBrowser, meta)
	if err != nil {
		return err
	}
	return s.startSession(w, r, res, browser, http.StatusOK)
}

func (s *Server) loginDeviceCode(w http.ResponseWriter, r *http.Request) error {
	var in codeInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	res, err := s.accounts.CompleteLogin(r.Context(), in.PendingToken, in.Code, auth.SessionDevice, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	return s.startDeviceSession(w, r, res)
}

// twoFactorInput proves who is at the keyboard: the password, and a code once there is a second factor.
type twoFactorInput struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (s *Server) startTwoFactor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in twoFactorInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	setup, err := s.accounts.StartTwoFactor(r.Context(), p, in.Password, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"secret": setup.Secret, "otpauth_uri": setup.URI})
	return nil
}

func (s *Server) confirmTwoFactor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in twoFactorInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	codes, err := s.accounts.ConfirmTwoFactor(r.Context(), p, in.Code, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
	return nil
}

func (s *Server) disableTwoFactor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in twoFactorInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.accounts.DisableTwoFactor(r.Context(), p, in.Password, in.Code, s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) renewRecoveryCodes(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in twoFactorInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	codes, err := s.accounts.RenewRecoveryCodes(r.Context(), p, in.Password, in.Code, s.accounts.Meta(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
	return nil
}

func (s *Server) resetMemberTwoFactor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.accounts.ResetMemberTwoFactor(r.Context(), p, r.PathValue("user_id"), s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
