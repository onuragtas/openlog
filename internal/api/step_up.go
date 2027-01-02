package api

import (
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
)

// Step-up of a device session (docs/contracts/api.md "Step-up on a device", D-181, D-198). The rules are in internal/auth/elevation.go, and which
// operations it opens is Permission.StepUp and Fresh in internal/auth/roles.go.

type stepUpJSON struct {
	// Available: the account has a password. Without one the person uses the web console.
	Available     bool    `json:"available"`
	ElevatedUntil *string `json:"elevated_until"`
	// Confirmation is for the header X-Openlog-Confirmation of the request that was named. Only in the answer to a proof.
	Confirmation string `json:"confirmation,omitempty"`
}

type stepUpInput struct {
	twoFactorInput
	// Request is the method and path to confirm, "" to be elevated only.
	Request string `json:"request"`
}

func (s *Server) stepUpRoutes(authed func(string, accountFunc)) {
	authed("POST /api/v1/auth/device/elevation", s.elevateDevice)
	authed("DELETE /api/v1/auth/device/elevation", s.endElevation)
}

func (s *Server) elevateDevice(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in stepUpInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	got, err := s.accounts.Elevate(r.Context(), p, in.Password, in.Code, in.Request, s.accounts.Meta(r))
	if errors.Is(err, auth.ErrTwoFactorCodeWrong) {
		// Not the 401 of a sign-in: the session is as good as before, and an app takes a 401 for the end of it.
		return &apiError{http.StatusForbidden, string(auth.CodeTwoFactorCodeWrong), "wrong code; wait for the next one and try again"}
	}
	if err != nil {
		return err
	}
	out := stepUpJSON{Available: true, Confirmation: got.Confirmation}
	if !got.Until.IsZero() {
		out.ElevatedUntil = optTime(&got.Until)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) endElevation(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.accounts.EndElevation(r.Context(), p, s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
