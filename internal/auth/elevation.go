package auth

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Step-up of a device session (docs/contracts/api.md "Step-up on a device", D-181).
//
// A device session lives for months, and whoever holds the phone or its token is the person as far as the server can tell. So it is refused every
// UserOnly action. For those with Permission.StepUp the person can prove themselves again, with the password and the second factor if they
// have one, and the session may do them for ElevationTTL. The token alone never gets there, and neither does an API key.
//
// Somebody without a password signed the device in with single sign-on (internal/sso/device.go) and cannot be elevated: the identity provider
// usually answers for a browser that is still signed in, which proves nothing about who holds the phone now.

// ElevationTTL is how long a device session is elevated. Using it does not prolong it.
const ElevationTTL = 10 * time.Minute

// Elevation is a stored step-up: one session in one organization.
type Elevation struct {
	SessionID  string
	OrgID      string
	Credential []byte // elevationCredential when it was given
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// StepUpStatus is what a device sees of it.
type StepUpStatus struct {
	// Available: the account has a password to prove itself with.
	Available bool
	Until     time.Time // zero = not elevated in this organization
}

var (
	errStepUpRequired = &Error{Code: CodeStepUpRequired, Message: "enter your password again to do this from this device; an app without a field for it needs an update, or use the web console"}
	errWrongPassword  = &Error{Code: CodeWrongPassword, Message: "current password is incorrect"}
	errNoStepUp       = &Error{Code: CodeFailedPrecondition, Message: "this account has no password, so it cannot be confirmed on a device; do this in the web console"}
)

// elevationCredential identifies what somebody proved themselves with, without holding it.
func elevationCredential(u User, tf *TwoFactor) []byte {
	factor := ""
	if tf != nil {
		factor = strconv.FormatInt(tf.ConfirmedAt.UnixMicro(), 10)
	}
	return HashSecret("device-elevation\x00" + u.PasswordHash + "\x00" + factor)
}

// elevatedUntil returns the end of the elevation of p's session in p's organization, zero if there is none.
func (s *Service) elevatedUntil(ctx context.Context, p *Principal, now time.Time) (time.Time, error) {
	if !p.HasOrg() {
		return time.Time{}, nil
	}
	e, err := s.store.GetElevation(ctx, p.SessionID, p.OrgID, now)
	if errors.Is(err, ErrNotFound) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, s.fail(err)
	}
	u, err := s.store.GetUser(ctx, p.UserID)
	if err != nil {
		return time.Time{}, s.fail(err)
	}
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil {
		return time.Time{}, err
	}
	if !bytes.Equal(e.Credential, elevationCredential(u, tf)) {
		return time.Time{}, nil
	}
	return e.ExpiresAt, nil
}

// Elevate lets p's device session do the actions with Permission.StepUp in p's organization for ElevationTTL.
//
// Errors: ErrWrongPassword, ErrTwoFactorCodeRequired, ErrTwoFactorCodeWrong, ErrResourceExhausted, ErrFailedPrecondition (no password).
func (s *Service) Elevate(ctx context.Context, p *Principal, password, code string, meta ClientMeta) (time.Time, error) {
	if p == nil || p.Kind != KindDevice {
		return time.Time{}, denied("only the session of a device is elevated")
	}
	if !p.HasOrg() {
		return time.Time{}, denied("you are not a member of any organization")
	}
	now := s.now()
	u, err := s.store.GetUser(ctx, p.UserID)
	if err != nil {
		return time.Time{}, s.fail(err)
	}
	if u.PasswordHash == "" {
		return time.Time{}, errNoStepUp
	}
	if password == "" {
		return time.Time{}, invalid("password is required")
	}
	// The organization may have begun to require a second factor since this device signed in.
	m, err := s.store.GetMembership(ctx, p.OrgID, p.UserID)
	if err != nil {
		return time.Time{}, s.fail(err)
	}
	if needs, err := s.needsTwoFactor(ctx, Session{UserID: u.ID, CreatedAt: now, AuthMethod: MethodPassword}, m); err != nil {
		return time.Time{}, err
	} else if needs {
		return time.Time{}, errTwoFactorSetup
	}
	// Counted by session and not by user: somebody who guesses on a stolen phone must not keep the owner from changing the password.
	const purpose = "elevate"
	if err := s.limitUser(ctx, purpose, p.SessionID, now); err != nil {
		return time.Time{}, err
	}
	if ok, _ := VerifyPassword(u.PasswordHash, password); !ok {
		s.auditElevationFailure(ctx, p, meta, failedPassword)
		return time.Time{}, errWrongPassword
	}
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil {
		return time.Time{}, err
	}
	if tf != nil {
		if strings.TrimSpace(code) == "" {
			s.right(ctx, attempt{refund: [][]byte{rateKey(purpose, p.SessionID)}})
			return time.Time{}, errCodeRequired
		}
		if _, ok, err := s.checkCode(ctx, u, code, meta, now); err != nil {
			return time.Time{}, err
		} else if !ok {
			s.auditElevationFailure(ctx, p, meta, failedCode)
			return time.Time{}, errWrongCode
		}
	}
	s.right(ctx, attempt{clear: [][]byte{rateKey(purpose, p.SessionID)}})
	e := Elevation{SessionID: p.SessionID, OrgID: p.OrgID, Credential: elevationCredential(u, tf), CreatedAt: now, ExpiresAt: now.Add(ElevationTTL)}
	if err := s.store.SetElevation(ctx, e); errors.Is(err, ErrNotFound) {
		return time.Time{}, unauthenticated("session expired or revoked") // signed out in the meantime
	} else if err != nil {
		return time.Time{}, s.fail(err)
	}
	s.auditAs(ctx, p.OrgID, ActorOf(p, meta.IP), "device.elevate", "session", p.SessionID, map[string]any{"expires_at": e.ExpiresAt.UTC().Format(time.RFC3339)})
	return e.ExpiresAt, nil
}

// auditElevationFailure needs no bound of its own: the limit on attempts is one.
func (s *Service) auditElevationFailure(ctx context.Context, p *Principal, meta ClientMeta, reason string) {
	s.auditAs(ctx, p.OrgID, ActorOf(p, meta.IP), "device.elevation_failed", "session", p.SessionID, map[string]any{"reason": reason})
}

// EndElevation ends the elevation of p's device session before its time.
func (s *Service) EndElevation(ctx context.Context, p *Principal, meta ClientMeta) error {
	if p == nil || p.Kind != KindDevice {
		return denied("only the session of a device is elevated")
	}
	if err := s.store.DeleteElevation(ctx, p.SessionID); err != nil {
		return s.fail(err)
	}
	if p.Elevated() {
		s.auditAs(ctx, p.OrgID, ActorOf(p, meta.IP), "device.elevation_end", "session", p.SessionID, nil)
	}
	return nil
}
