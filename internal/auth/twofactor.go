package auth

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
)

// Two-factor sign-in with TOTP and recovery codes (docs/contracts/api.md "Two-factor sign-in", D-169). It belongs to sign-ins with a
// password: a single sign-on session is the identity provider's business, and an API key is a credential of its own.

// PrefixPendingSignIn marks the token of a sign-in that waits for its code.
const PrefixPendingSignIn = "olq_"

const (
	pendingTTL      = 5 * time.Minute
	pendingAttempts = 5
	// MaxPendingSignIns is how many a user can have at a time; older ones end.
	MaxPendingSignIns = 10
	setupTTL          = 30 * time.Minute
)

// TwoFactor is a user's second factor. Secret is the ciphertext.
type TwoFactor struct {
	UserID      string
	Secret      string
	SecretKeyID string
	CreatedAt   time.Time
	ConfirmedAt *time.Time // nil: being set up, not asked for yet
	LastStep    int64
	CodesLeft   int // unused recovery codes
}

// PendingSignIn is a sign-in whose password was right.
type PendingSignIn struct {
	ID         string
	TokenHash  []byte
	UserID     string
	Kind       SessionKind
	DeviceName string
	Credential []byte // hash of the password hash that was checked
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// TwoFactorRequired is the answer to a right password of somebody with a second factor: the sign-in continues with CompleteLogin.
type TwoFactorRequired struct {
	Token     string
	ExpiresAt time.Time
}

func (e *TwoFactorRequired) Error() string { return errTwoFactorRequired.Error() }
func (e *TwoFactorRequired) Unwrap() error { return errTwoFactorRequired }

var (
	errTwoFactorRequired = &Error{Code: CodeTwoFactorRequired, Message: "enter the code of your authenticator app; if you see no field for it, update the app"}
	errCodeRequired      = &Error{Code: CodeTwoFactorCodeRequired, Message: "enter the code of your authenticator app or a recovery code"}
	errPendingGone       = &Error{Code: CodeUnauthenticated, Message: "this sign-in has expired; enter your password again"}
	errWrongCode         = &Error{Code: CodeTwoFactorCodeWrong, Message: "wrong code; wait for the next one and try again"}
	errNoTwoFactorKey    = &Error{Code: CodeFailedPrecondition,
		Message: "two-factor sign-in needs OPENLOG_SECRETS_KEY on this server, which encrypts the secrets; ask the operator to set it"}
	errTwoFactorKeyLost = &Error{Code: CodeUnavailable,
		Message: "the code cannot be checked, because OPENLOG_SECRETS_KEY of this server is missing or has changed; use a recovery code or ask the operator"}
	errTwoFactorSetup = &Error{Code: CodePermissionDenied,
		Message: "this organization requires two-factor sign-in; set it up in the web console under Settings → Security"}
)

// TwoFactorAvailable reports whether a second factor can be set up on this server.
func (s *Service) TwoFactorAvailable() bool { return s.cfg.Secrets.Configured() }

func twoFactorAAD(userID string) string { return "two-factor/" + userID }

// ResealTwoFactor encrypts the stored secret of a user with the current key of kr.
func ResealTwoFactor(kr *secrets.Keyring, userID, stored string) (string, error) {
	plain, err := kr.Decrypt(stored, twoFactorAAD(userID))
	if err != nil {
		return "", err
	}
	sealed, _, err := kr.Encrypt(plain, twoFactorAAD(userID))
	return sealed, err
}

// activeTwoFactor returns the confirmed second factor of a user, nil if there is none.
func (s *Service) activeTwoFactor(ctx context.Context, userID string) (*TwoFactor, error) {
	tf, err := s.store.GetTwoFactor(ctx, userID)
	if errors.Is(err, ErrNotFound) || (err == nil && tf.ConfirmedAt == nil) {
		return nil, nil
	}
	if err != nil {
		return nil, s.fail(err)
	}
	return &tf, nil
}

// credentialOf identifies the password of a user without holding its hash.
func credentialOf(u User) []byte { return HashSecret("pending-sign-in\x00" + u.PasswordHash) }

func (s *Service) startPending(ctx context.Context, u User, kind SessionKind, deviceName string, now time.Time) error {
	token, err := NewSecret(PrefixPendingSignIn)
	if err != nil {
		return err
	}
	p := PendingSignIn{TokenHash: HashSecret(token), UserID: u.ID, Kind: kind, DeviceName: deviceName, Credential: credentialOf(u),
		CreatedAt: now, ExpiresAt: now.Add(pendingTTL)}
	if err := s.store.CreatePendingSignIn(ctx, &p); err != nil {
		return s.fail(err)
	}
	return &TwoFactorRequired{Token: token, ExpiresAt: p.ExpiresAt}
}

// CompleteLogin finishes a sign-in with the second factor. Nothing of the first step is taken on trust: the account, its password and the
// organization's rules are looked at again.
func (s *Service) CompleteLogin(ctx context.Context, token, code string, kind SessionKind, meta ClientMeta) (LoginResult, error) {
	now := s.now()
	token = strings.TrimSpace(token)
	if !strings.HasPrefix(token, PrefixPendingSignIn) {
		return LoginResult{}, errPendingGone
	}
	if strings.TrimSpace(code) == "" {
		return LoginResult{}, invalid("code is required")
	}
	p, err := s.store.TakePendingSignIn(ctx, HashSecret(token), pendingAttempts, now)
	if errors.Is(err, ErrNotFound) || (err == nil && p.Kind != kind) {
		return LoginResult{}, errPendingGone
	}
	if err != nil {
		return LoginResult{}, s.fail(err)
	}
	u, err := s.store.GetUser(ctx, p.UserID)
	if errors.Is(err, ErrNotFound) {
		return LoginResult{}, errPendingGone
	}
	if err != nil {
		return LoginResult{}, s.fail(err)
	}
	if u.DisabledAt != nil || !bytes.Equal(p.Credential, credentialOf(u)) {
		return LoginResult{}, errPendingGone
	}
	if err := s.checkPasswordLogin(ctx, u, now); err != nil {
		return LoginResult{}, err
	}
	known, ok, err := s.checkCode(ctx, u, code, meta, now)
	if err != nil {
		return LoginResult{}, err
	}
	if !ok {
		s.noteFailure(ctx, u, meta, failedCode, now)
		return LoginResult{}, errWrongCode
	}
	if err := s.store.FinishPendingSignIn(ctx, p.ID, now); err != nil {
		if errors.Is(err, ErrNotFound) {
			return LoginResult{}, errPendingGone
		}
		return LoginResult{}, s.fail(err)
	}
	return s.finishLogin(ctx, u, meta, p.Kind, p.DeviceName, known, now)
}

// checkCode verifies a code of the app or a recovery code and uses it up. ok is false for a wrong one, for one that was used before, and
// when the user has no second factor.
func (s *Service) checkCode(ctx context.Context, u User, code string, meta ClientMeta, now time.Time) (known, ok bool, err error) {
	a, err := s.begin(ctx, "code", u.Email, codeMaxFailures, meta, now)
	if err != nil {
		return false, false, err
	}
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil || tf == nil {
		return a.known, false, err
	}
	clean, totp := normalizeCode(code)
	if totp {
		secret, err := s.cfg.Secrets.Decrypt(tf.Secret, twoFactorAAD(u.ID))
		if err != nil {
			s.log.Error("cannot decrypt a two-factor secret", "user_id", u.ID, "err", err)
			s.right(ctx, a) // not the person's mistake
			return a.known, false, errTwoFactorKeyLost
		}
		if step, match := matchTOTP(secret, clean, now); match {
			if ok, err = s.store.UseTwoFactorStep(ctx, u.ID, step); err != nil {
				return a.known, false, s.fail(err)
			}
		}
	} else if len(clean) == recoveryCodeLen {
		if ok, err = s.store.UseRecoveryCode(ctx, u.ID, HashSecret(clean), now); err != nil {
			return a.known, false, s.fail(err)
		}
		if ok {
			s.auditUser(ctx, u, Actor{UserID: u.ID, Email: u.Email, IP: meta.IP}, "user.recovery_code_use", map[string]any{"left": max(0, tf.CodesLeft-1)})
		}
	}
	if ok {
		s.right(ctx, a)
	}
	return a.known, ok, nil
}

// limitUser counts an attempt of a signed-in user. The counter is its own, so that it cannot be used to keep the person from signing in, nor
// the other way round.
func (s *Service) limitUser(ctx context.Context, purpose, userID string, now time.Time) error {
	w := s.cfg.LoginWindow
	limit := Throttle{Key: rateKey(purpose, userID), Limit: s.cfg.LoginMaxFailures, Drain: w / time.Duration(s.cfg.LoginMaxFailures), Base: w, Max: w}
	wait, err := s.store.TakeAttempt(ctx, []Throttle{limit}, now)
	if err != nil {
		return s.fail(err)
	}
	if wait > 0 {
		return errTooMany
	}
	return nil
}

// reauthenticate asks the signed-in user for their password again, and for a code when they have a second factor: a session that was left open or
// stolen is not enough to change how the account is protected. A device has just given them for this request (elevation.go).
func (s *Service) reauthenticate(ctx context.Context, p *Principal, password, code string, meta ClientMeta, now time.Time) (User, *TwoFactor, error) {
	u, err := s.store.GetUser(ctx, p.UserID)
	if err != nil {
		return User{}, nil, s.fail(err)
	}
	if p.Confirmed {
		tf, err := s.activeTwoFactor(ctx, u.ID)
		return u, tf, err
	}
	if err := s.limitUser(ctx, "reauthenticate", u.ID, now); err != nil {
		return User{}, nil, err
	}
	ok := false
	if u.PasswordHash != "" {
		ok, _ = VerifyPassword(u.PasswordHash, password)
	}
	if !ok {
		return User{}, nil, denied("current password is incorrect")
	}
	s.right(ctx, attempt{clear: [][]byte{rateKey("reauthenticate", u.ID)}})
	tf, err := s.activeTwoFactor(ctx, u.ID)
	if err != nil || tf == nil {
		return u, nil, err
	}
	if strings.TrimSpace(code) == "" {
		return User{}, nil, errCodeRequired
	}
	if _, ok, err := s.checkCode(ctx, u, code, meta, now); err != nil {
		return User{}, nil, err
	} else if !ok {
		return User{}, nil, denied(errWrongCode.Message)
	}
	return u, tf, nil
}

// Reauthenticate is reauthenticate for operations outside this package that cannot be undone.
func (s *Service) Reauthenticate(ctx context.Context, p *Principal, password, code string, meta ClientMeta) error {
	if err := requireSession(p); err != nil {
		return err
	}
	_, _, err := s.reauthenticate(ctx, p, password, code, meta, s.now())
	return err
}

// TwoFactorSetup is what the authenticator app needs. Shown once.
type TwoFactorSetup struct {
	Secret string // base32
	URI    string // otpauth://, the content of the QR code
}

// StartTwoFactor creates a secret for the caller. It is not asked for before ConfirmTwoFactor has seen a code made with it.
func (s *Service) StartTwoFactor(ctx context.Context, p *Principal, password string, meta ClientMeta) (TwoFactorSetup, error) {
	if err := Authorize(p, ActProtectOwnAccount); err != nil {
		return TwoFactorSetup{}, err
	}
	if !s.TwoFactorAvailable() {
		return TwoFactorSetup{}, errNoTwoFactorKey
	}
	now := s.now()
	if u, err := s.store.GetUser(ctx, p.UserID); err != nil {
		return TwoFactorSetup{}, s.fail(err)
	} else if u.PasswordHash == "" {
		return TwoFactorSetup{}, &Error{Code: CodeFailedPrecondition, Message: "this account signs in with single sign-on; its second factor is set up at the identity provider"}
	}
	if tf, err := s.activeTwoFactor(ctx, p.UserID); err != nil {
		return TwoFactorSetup{}, err
	} else if tf != nil {
		return TwoFactorSetup{}, &Error{Code: CodeAlreadyExists, Message: "two-factor sign-in is already on; turn it off first to use another app"}
	}
	u, _, err := s.reauthenticate(ctx, p, password, "", meta, now)
	if err != nil {
		return TwoFactorSetup{}, err
	}
	secret, err := newTOTPSecret()
	if err != nil {
		return TwoFactorSetup{}, err
	}
	sealed, keyID, err := s.cfg.Secrets.Encrypt(secret, twoFactorAAD(u.ID))
	if err != nil {
		return TwoFactorSetup{}, err
	}
	if err := s.store.StartTwoFactor(ctx, TwoFactor{UserID: u.ID, Secret: sealed, SecretKeyID: keyID, CreatedAt: now}); err != nil {
		return TwoFactorSetup{}, s.fail(err)
	}
	issuer := "openlog"
	if pu, err := url.Parse(s.cfg.PublicURL); err == nil && pu.Hostname() != "" {
		issuer += " (" + pu.Hostname() + ")"
	}
	return TwoFactorSetup{Secret: base32Plain.EncodeToString(secret), URI: totpURI(issuer, u.Email, secret)}, nil
}

// ConfirmTwoFactor turns the second factor on with the first code of the app and returns the recovery codes, once.
func (s *Service) ConfirmTwoFactor(ctx context.Context, p *Principal, code string, meta ClientMeta) ([]string, error) {
	if err := Authorize(p, ActConfirmTwoFactor); err != nil {
		return nil, err
	}
	now := s.now()
	tf, err := s.store.GetTwoFactor(ctx, p.UserID)
	if errors.Is(err, ErrNotFound) || (err == nil && (tf.ConfirmedAt != nil || now.Sub(tf.CreatedAt) > setupTTL)) {
		return nil, &Error{Code: CodeFailedPrecondition, Message: "start the setup of two-factor sign-in again"}
	}
	if err != nil {
		return nil, s.fail(err)
	}
	secret, err := s.cfg.Secrets.Decrypt(tf.Secret, twoFactorAAD(p.UserID))
	if err != nil {
		return nil, errNoTwoFactorKey
	}
	// Whoever confirms gets the recovery codes, so a session alone must not be able to guess its way through somebody's open setup.
	if err := s.limitUser(ctx, "two-factor-confirm", p.UserID, now); err != nil {
		return nil, err
	}
	clean, totp := normalizeCode(code)
	step, ok := matchTOTP(secret, clean, now)
	if !totp || !ok {
		return nil, invalid("wrong code; check that the clock of the phone is right and try the next code")
	}
	codes, hashes, err := newRecoveryCodes()
	if err != nil {
		return nil, err
	}
	if err := s.store.ConfirmTwoFactor(ctx, p.UserID, tf.Secret, step, hashes, now); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, &Error{Code: CodeFailedPrecondition, Message: "start the setup of two-factor sign-in again"}
		}
		return nil, s.fail(err)
	}
	s.right(ctx, attempt{clear: [][]byte{rateKey("two-factor-confirm", p.UserID)}})
	s.auditUser(ctx, User{ID: p.UserID, Email: p.Email}, ActorOf(p, meta.IP), "user.two_factor_enable", nil)
	s.mailDeviceChange(ctx, p, meta, "user.two_factor_enable")
	return codes, nil
}

// DisableTwoFactor turns the caller's second factor off. It needs the password and a code.
func (s *Service) DisableTwoFactor(ctx context.Context, p *Principal, password, code string, meta ClientMeta) error {
	if err := Authorize(p, ActProtectOwnAccount); err != nil {
		return err
	}
	_, tf, err := s.reauthenticate(ctx, p, password, code, meta, s.now())
	if err != nil {
		return err
	}
	if tf == nil {
		return &Error{Code: CodeFailedPrecondition, Message: "two-factor sign-in is not on"}
	}
	if err := s.store.DeleteTwoFactor(ctx, p.UserID); err != nil {
		return s.fail(err)
	}
	s.auditUser(ctx, User{ID: p.UserID, Email: p.Email}, ActorOf(p, meta.IP), "user.two_factor_disable", nil)
	s.mailDeviceChange(ctx, p, meta, "user.two_factor_disable")
	return nil
}

// RenewRecoveryCodes replaces the caller's recovery codes. It needs the password and a code.
func (s *Service) RenewRecoveryCodes(ctx context.Context, p *Principal, password, code string, meta ClientMeta) ([]string, error) {
	if err := Authorize(p, ActProtectOwnAccount); err != nil {
		return nil, err
	}
	_, tf, err := s.reauthenticate(ctx, p, password, code, meta, s.now())
	if err != nil {
		return nil, err
	}
	if tf == nil {
		return nil, &Error{Code: CodeFailedPrecondition, Message: "two-factor sign-in is not on"}
	}
	codes, hashes, err := newRecoveryCodes()
	if err != nil {
		return nil, err
	}
	if err := s.store.ReplaceRecoveryCodes(ctx, p.UserID, hashes); err != nil {
		return nil, s.fail(err)
	}
	s.auditUser(ctx, User{ID: p.UserID, Email: p.Email}, ActorOf(p, meta.IP), "user.recovery_codes_renew", nil)
	s.mailDeviceChange(ctx, p, meta, "user.recovery_codes_renew")
	return codes, nil
}

// ResetMemberTwoFactor removes the second factor of a member who lost it (admin+; of an owner: owner). The account is one for all
// organizations of that person, so an admin of one of several may not weaken it: that is left to the operator of the server.
func (s *Service) ResetMemberTwoFactor(ctx context.Context, p *Principal, userID string, meta ClientMeta) error {
	if err := s.gate(p, ActManageMembers); err != nil {
		return err
	}
	cur, err := s.store.GetMembership(ctx, p.OrgID, userID)
	if errors.Is(err, ErrNotFound) {
		return &Error{Code: CodeNotFound, Message: "member not found"}
	}
	if err != nil {
		return s.fail(err)
	}
	if userID == p.UserID {
		return &Error{Code: CodeFailedPrecondition, Message: "turn off your own two-factor sign-in under Settings → Security"}
	}
	if cur.Role == RoleOwner && p.Role != RoleOwner {
		return denied("only owners can reset the two-factor sign-in of an owner")
	}
	ms, err := s.store.ListMemberships(ctx, userID)
	if err != nil {
		return s.fail(err)
	}
	if len(ms) != 1 {
		return &Error{Code: CodeFailedPrecondition,
			Message: "this person is also a member of another organization; the operator of the server can reset it with openlog-admin reset-two-factor"}
	}
	if err := s.store.DeleteTwoFactor(ctx, userID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return &Error{Code: CodeFailedPrecondition, Message: "this member has no two-factor sign-in"}
		}
		return s.fail(err)
	}
	s.auditBy(ctx, p, p.OrgID, meta, "member.two_factor_reset", "user", userID, nil)
	return nil
}

// ResetTwoFactor removes a user's second factor (openlog-admin).
func (s *Service) ResetTwoFactor(ctx context.Context, email string) error {
	u, err := s.store.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		return err
	}
	if err := s.store.DeleteTwoFactor(ctx, u.ID); err != nil {
		return err
	}
	s.auditUser(ctx, u, Actor{}, "member.two_factor_reset", map[string]any{"via": "openlog-admin"})
	return nil
}

// RequireTwoFactor switches the organization's requirement (admin+).
func (s *Service) RequireTwoFactor(ctx context.Context, p *Principal, required bool, meta ClientMeta) (Organization, error) {
	if err := s.gate(p, ActManageMembers); err != nil {
		return Organization{}, err
	}
	org, err := s.CurrentOrg(ctx, p)
	if err != nil || (org.TwoFactorRequiredSince != nil) == required {
		return org, err
	}
	var since *time.Time
	if required {
		if !s.TwoFactorAvailable() {
			return Organization{}, errNoTwoFactorKey
		}
		// Whoever asks it of others has seen it work.
		tf, err := s.activeTwoFactor(ctx, p.UserID)
		if err != nil {
			return Organization{}, err
		}
		u, err := s.store.GetUser(ctx, p.UserID)
		if err != nil {
			return Organization{}, s.fail(err)
		}
		if tf == nil && u.PasswordHash != "" {
			return Organization{}, &Error{Code: CodeFailedPrecondition, Message: "set up two-factor sign-in for yourself first"}
		}
		now := s.now()
		since = &now
	}
	if err := s.store.SetTwoFactorRequired(ctx, p.OrgID, since); err != nil {
		return Organization{}, s.fail(err)
	}
	s.auditBy(ctx, p, p.OrgID, meta, "org.two_factor_requirement", "organization", p.OrgID, map[string]any{"required": required})
	return s.CurrentOrg(ctx, p)
}

// needsTwoFactor reports whether sess may not act in m before its user has set up a second factor. Sessions from before the requirement go on
// until they end.
func (s *Service) needsTwoFactor(ctx context.Context, sess Session, m Membership) (bool, error) {
	since := m.Org.TwoFactorRequiredSince
	if since == nil || sess.CreatedAt.Before(*since) || (sess.AuthMethod != "" && sess.AuthMethod != MethodPassword) {
		return false, nil
	}
	tf, err := s.activeTwoFactor(ctx, sess.UserID)
	return tf == nil, err
}
