package auth

import "context"

// SetSignupGate lets the console close sign-up while the server runs (D-168). closed is read on every sign-up and every rendering of the
// sign-in page, so all replicas follow at once.
//
// Config.SignupEnabled stays what the environment says. It also decides who runs the server ("Update now", the settings of the
// installation) and which networks checks may reach, and that must not change with a switch: after closing, the organizations that strangers
// created are still there. For the same reason the gate can only close: opening a server that was started for one company would make every
// new organization's owner one of its operators.
func (s *Service) SetSignupGate(closed func(ctx context.Context) (bool, error)) {
	s.signupClosed = closed
}

// SignupOpen reports whether somebody may create an account and an organization now. When the setting cannot be read, sign-up is closed.
func (s *Service) SignupOpen(ctx context.Context) (bool, error) {
	if !s.cfg.SignupEnabled {
		return false, nil
	}
	if s.signupClosed == nil {
		return true, nil
	}
	closed, err := s.signupClosed(ctx)
	if err != nil {
		return false, err
	}
	return !closed, nil
}
