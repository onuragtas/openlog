package api

import (
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
)

// Step-up of a device session (docs/contracts/api.md "Step-up on a device", D-181). The rules are in internal/auth/elevation.go, and which
// operations it opens is Permission.StepUp in internal/auth/roles.go.

type stepUpJSON struct {
	// Available: the account has a password. Without one the person uses the web console.
	Available     bool    `json:"available"`
	ElevatedUntil *string `json:"elevated_until"`
}

func (s *Server) stepUpRoutes(authed func(string, accountFunc)) {
	authed("POST /api/v1/auth/device/elevation", s.elevateDevice)
	authed("DELETE /api/v1/auth/device/elevation", s.endElevation)
}

func (s *Server) elevateDevice(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in twoFactorInput
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	until, err := s.accounts.Elevate(r.Context(), p, in.Password, in.Code, s.accounts.Meta(r))
	if errors.Is(err, auth.ErrTwoFactorCodeWrong) {
		// Not the 401 of a sign-in: the session is as good as before, and an app takes a 401 for the end of it.
		return &apiError{http.StatusForbidden, string(auth.CodeTwoFactorCodeWrong), "wrong code; wait for the next one and try again"}
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, stepUpJSON{Available: true, ElevatedUntil: optTime(&until)})
	return nil
}

func (s *Server) endElevation(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.accounts.EndElevation(r.Context(), p, s.accounts.Meta(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
