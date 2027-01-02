package auth

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	mailtemplates "github.com/onuragtas/openlog/internal/mail/templates"
)

// Step-up of a device session (docs/contracts/api.md "Step-up on a device", D-181).
//
// A device session lives for months, and whoever holds the phone or its token is the person as far as the server can tell. So it is refused every
// UserOnly action. For those with Permission.StepUp the person can prove themselves again, with the password and the second factor if they
// have one, and the session may do them for ElevationTTL. Those with Permission.Fresh (D-198) take a proof of their own each: the answer to it
// has a confirmation that is good for one request, and that request carries it. The token alone never gets there, and neither does an API key.
//
// Somebody without a password signed the device in with single sign-on (internal/sso/device.go) and cannot be elevated: the identity provider
// usually answers for a browser that is still signed in, which proves nothing about who holds the phone now.

// ElevationTTL is how long a device session is elevated. Using it does not prolong it.
const ElevationTTL = 10 * time.Minute

// confirmationTTL is how long the request that a confirmation is for may take to arrive.
const confirmationTTL = 2 * time.Minute

// PrefixConfirmation is the visible prefix of confirmations.
const PrefixConfirmation = "olc_"

// maxConfirmedRequest bounds the method and path that a confirmation names.
const maxConfirmedRequest = 512

// Elevation is a stored step-up: one session in one organization.
type Elevation struct {
	SessionID  string
	OrgID      string
	Credential []byte // elevationCredential when it was given
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// Confirmation is a stored proof for one request of one session.
type Confirmation struct {
	SessionID  string
	OrgID      string // "" = the session acts in no organization
	TokenHash  []byte
	Request    string // "POST /api/v1/api-keys"
	Credential []byte
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// StepUp is what a proof gives.
type StepUp struct {
	Until time.Time // end of the elevation, zero = none (only the one request)
	// Confirmation goes into HeaderConfirmation of the request it was asked for, "" when none was named.
	Confirmation string
}

// StepUpStatus is what a device sees of it.
type StepUpStatus struct {
	// Available: the account has a password to prove itself with.
	Available bool
	Until     time.Time // zero = not elevated in this organization
}

var (
	errStepUpRequired       = &Error{Code: CodeStepUpRequired, Message: "enter your password again to do this from this device; an app without a field for it needs an update, or use the web console"}
	errConfirmationRequired = &Error{Code: CodeConfirmationRequired, Message: "enter your password again for this change; an app without a field for it needs an update, or use the web console"}
	errWrongPassword        = &Error{Code: CodeWrongPassword, Message: "current password is incorrect"}
	errNoStepUp             = &Error{Code: CodeFailedPrecondition, Message: "this account has no password, so it cannot be confirmed on a device; do this in the web console"}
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

// confirmed uses up the confirmation that r carries and reports whether it is good for it.
func (s *Service) confirmed(ctx context.Context, p *Principal, r *http.Request, now time.Time) (bool, error) {
	token := r.Header.Get(HeaderConfirmation)
	if token == "" || len(token) > 256 {
		return false, nil
	}
	c, err := s.store.TakeConfirmation(ctx, p.SessionID, HashSecret(token), now)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, s.fail(err)
	}
	if c.OrgID != p.OrgID || c.Request != r.Method+" "+r.URL.EscapedPath() {
		return false, nil
	}
	u, err := s.store.GetUser(ctx, p.UserID)
	if err != nil {
		return false, s.fail(err)
	}
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil {
		return false, err
	}
	return bytes.Equal(c.Credential, elevationCredential(u, tf)), nil
}

// Elevate lets p's device session do the actions with Permission.StepUp in p's organization for ElevationTTL. With request, a method and a
// path, the answer also has the confirmation for that request.
//
// Somebody without the second factor that their organization requires is not elevated, but may confirm a request about their own account: that
// is how they set one up.
//
// Errors: ErrWrongPassword, ErrTwoFactorCodeRequired, ErrTwoFactorCodeWrong, ErrResourceExhausted, ErrFailedPrecondition (no password).
func (s *Service) Elevate(ctx context.Context, p *Principal, password, code, request string, meta ClientMeta) (StepUp, error) {
	if p == nil || p.Kind != KindDevice {
		return StepUp{}, denied("only the session of a device is elevated")
	}
	own := strings.Contains(request, " /api/v1/auth/")
	if len(request) > maxConfirmedRequest || (request != "" && !strings.Contains(request, " /api/v1/")) {
		return StepUp{}, invalid("request must be the method and the path of a request, such as POST /api/v1/api-keys")
	}
	if !p.HasOrg() && !own {
		return StepUp{}, denied("you are not a member of any organization")
	}
	now := s.now()
	u, err := s.store.GetUser(ctx, p.UserID)
	if err != nil {
		return StepUp{}, s.fail(err)
	}
	if u.PasswordHash == "" {
		return StepUp{}, errNoStepUp
	}
	if password == "" {
		return StepUp{}, invalid("password is required")
	}
	// The organization may have begun to require a second factor since this device signed in.
	elevate := p.HasOrg()
	if elevate {
		m, err := s.store.GetMembership(ctx, p.OrgID, p.UserID)
		if err != nil {
			return StepUp{}, s.fail(err)
		}
		if needs, err := s.needsTwoFactor(ctx, Session{UserID: u.ID, CreatedAt: now, AuthMethod: MethodPassword}, m); err != nil {
			return StepUp{}, err
		} else if needs && !own {
			return StepUp{}, errTwoFactorSetup
		} else if needs {
			elevate = false
		}
	}
	// Counted by session and not by user: somebody who guesses on a stolen phone must not keep the owner from changing the password.
	const purpose = "elevate"
	if err := s.limitUser(ctx, purpose, p.SessionID, now); err != nil {
		return StepUp{}, err
	}
	if ok, _ := VerifyPassword(u.PasswordHash, password); !ok {
		s.auditElevationFailure(ctx, p, meta, failedPassword)
		return StepUp{}, errWrongPassword
	}
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil {
		return StepUp{}, err
	}
	if tf != nil {
		if strings.TrimSpace(code) == "" {
			s.right(ctx, attempt{refund: [][]byte{rateKey(purpose, p.SessionID)}})
			return StepUp{}, errCodeRequired
		}
		if _, ok, err := s.checkCode(ctx, u, code, meta, now); err != nil {
			return StepUp{}, err
		} else if !ok {
			s.auditElevationFailure(ctx, p, meta, failedCode)
			return StepUp{}, errWrongCode
		}
	}
	s.right(ctx, attempt{clear: [][]byte{rateKey(purpose, p.SessionID)}})
	out, cred, details := StepUp{}, elevationCredential(u, tf), map[string]any{}
	if elevate {
		out.Until = now.Add(ElevationTTL)
		details["expires_at"] = out.Until.UTC().Format(time.RFC3339)
		if err := s.store.SetElevation(ctx, Elevation{SessionID: p.SessionID, OrgID: p.OrgID, Credential: cred, CreatedAt: now, ExpiresAt: out.Until}); err != nil {
			return StepUp{}, s.elevationStoreError(err)
		}
	}
	if request != "" {
		if out.Confirmation, err = NewSecret(PrefixConfirmation); err != nil {
			return StepUp{}, err
		}
		details["request"] = request
		if err := s.store.SetConfirmation(ctx, Confirmation{SessionID: p.SessionID, OrgID: p.OrgID, TokenHash: HashSecret(out.Confirmation), Request: request,
			Credential: cred, CreatedAt: now, ExpiresAt: now.Add(confirmationTTL)}); err != nil {
			return StepUp{}, s.elevationStoreError(err)
		}
	}
	s.auditAs(ctx, p.OrgID, ActorOf(p, meta.IP), "device.elevate", "session", p.SessionID, details)
	return out, nil
}

func (s *Service) elevationStoreError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return unauthenticated("session expired or revoked") // signed out in the meantime
	}
	return s.fail(err)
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

// mailDeviceChange tells the person about a change that a device made and that is worth knowing about when it was not them. Best effort.
func (s *Service) mailDeviceChange(ctx context.Context, p *Principal, meta ClientMeta, action string) {
	if p == nil || p.Kind != KindDevice || s.cfg.Mailer == nil {
		return
	}
	d := mailtemplates.DeviceChangeData{Device: p.DeviceName, IP: meta.IP, At: s.now()}
	if !strings.HasPrefix(action, "user.") {
		d.OrgName = p.OrgName
	}
	if s.cfg.PublicURL != "" {
		d.Link = strings.TrimRight(s.cfg.PublicURL, "/") + "/settings/security"
	}
	m, ok := mailtemplates.DeviceChange(mailtemplates.Resolve(p.Language, meta.Locale), action, d)
	if !ok {
		return
	}
	s.notes.Add(1)
	go func() {
		defer s.notes.Done()
		if err := s.send(ctx, Mail{To: p.Email, Subject: m.Subject, Text: m.Text, HTML: m.HTML}); err != nil {
			s.log.Warn("cannot send an e-mail about a change from a device", "action", action, "user_id", p.UserID, "err", err)
		}
	}()
}
