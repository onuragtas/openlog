package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	mailtemplates "github.com/onuragtas/openlog/internal/mail/templates"
	"github.com/onuragtas/openlog/internal/tenant"
)

// DefaultCookieName is the session cookie name.
const DefaultCookieName = "openlog_session"

// touchEvery bounds how often last_seen_at / last_used_at are written.
const touchEvery = time.Minute

// Config configures the Service (docs/contracts/config.md).
type Config struct {
	SessionTTL         time.Duration // absolute session lifetime
	SessionIdleTimeout time.Duration // 0 disables the idle timeout
	// DeviceSessionTTL and DeviceSessionIdleTimeout bound a session held by a device (Kind SessionDevice).
	// They are separate from the browser ones because the two answer different questions: a browser session is
	// short so that an unattended desk is not an open console, while a phone is in its owner's pocket behind a
	// lock screen and is opened exactly when an alert arrives -- after a long quiet stretch. Stretching the
	// browser timeout to suit phones would weaken every desk to serve them.
	DeviceSessionTTL         time.Duration
	DeviceSessionIdleTimeout time.Duration
	CookieName               string
	CookieSecure             bool
	CookieDomain             string
	SignupEnabled            bool
	LoginMaxFailures         int           // failed attempts of an account from one place before it has to wait (signin.go)
	LoginWindow              time.Duration // the longest wait
	InvitationTTL            time.Duration
	TrustedProxies           []netip.Prefix

	// KeyHasher hashes license and API keys (OPENLOG_KEY_HASH_SECRET, D-044); nil = plain SHA-256.
	KeyHasher *tenant.KeyHasher
	// PublicURL is the web UI base URL for links in e-mails (OPENLOG_PUBLIC_URL).
	PublicURL string
	// Mailer sends invitation and verification e-mails; nil disables e-mail (D-045).
	Mailer Mailer
	// RequireEmailVerification: sign-ups must confirm their address before creating keys or inviting.
	RequireEmailVerification bool
	VerificationTTL          time.Duration // verification link validity [48h]
	SignupMaxPerIP           int           // sign-up attempts per client IP within SignupRateWindow [10]
	SignupMaxPerEmail        int           // sign-up attempts per e-mail address within SignupRateWindow [5]
	SignupRateWindow         time.Duration // [1h], at most 24h (counters are kept for a day)
	// EmailDomainBlocked rejects sign-ups from a domain (disposable-address blocklist hook); nil allows all.
	EmailDomainBlocked func(domain string) bool
	// Captcha verifies sign-up CAPTCHA tokens (Cloudflare Turnstile, hCaptcha); nil = no CAPTCHA.
	Captcha CaptchaVerifier
	// Secrets encrypts the secrets of two-factor sign-in (OPENLOG_SECRETS_KEY); without a key it cannot be set up.
	Secrets *secrets.Keyring
}

func (c *Config) defaults() {
	if c.SessionTTL <= 0 {
		c.SessionTTL = 7 * 24 * time.Hour
	}
	if c.DeviceSessionTTL <= 0 {
		c.DeviceSessionTTL = 90 * 24 * time.Hour
	}
	if c.DeviceSessionIdleTimeout <= 0 {
		c.DeviceSessionIdleTimeout = 30 * 24 * time.Hour
	}
	if c.CookieName == "" {
		c.CookieName = DefaultCookieName
	}
	if c.LoginMaxFailures <= 0 {
		c.LoginMaxFailures = 10
	}
	if c.LoginWindow <= 0 {
		c.LoginWindow = 15 * time.Minute
	}
	if c.InvitationTTL <= 0 {
		c.InvitationTTL = 7 * 24 * time.Hour
	}
	if c.VerificationTTL <= 0 {
		c.VerificationTTL = 48 * time.Hour
	}
	if c.SignupMaxPerIP <= 0 {
		c.SignupMaxPerIP = 10
	}
	if c.SignupMaxPerEmail <= 0 {
		c.SignupMaxPerEmail = 5
	}
	if c.SignupRateWindow <= 0 {
		c.SignupRateWindow = time.Hour
	}
}

// Service implements authentication and the management operations. It holds
// no per-user state: sessions, rate limits and keys live in the Store, so any
// number of API replicas can serve any request.
type Service struct {
	store Store
	cfg   Config
	// signupClosed is the switch in the console (signupgate.go); nil = the environment alone decides.
	signupClosed func(ctx context.Context) (bool, error)
	log          *slog.Logger
	now          func() time.Time
	policy       SessionPolicy // single sign-on restrictions (external.go); nil = none
	// memberLimit enforces the plan's users limit (saas.go); nil = unlimited
	memberLimit MemberLimitFunc
	// notes are the failed sign-ins still being recorded and the e-mails about changes from a device (elevation.go) still being sent; noteSlots bounds how many at a time (signin.go).
	notes     sync.WaitGroup
	noteSlots chan struct{}
}

// NewService creates a Service.
func NewService(store Store, cfg Config, log *slog.Logger) *Service {
	cfg.defaults()
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: store, cfg: cfg, log: log, now: time.Now, noteSlots: make(chan struct{}, 8)}
}

// SetClock replaces the clock (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Config returns the effective configuration.
func (s *Service) Config() Config { return s.cfg }

// ClientMeta describes the client of a request for sessions, rate limiting and the audit log.
type ClientMeta struct {
	IP        string
	UserAgent string
	// Locale is the supported e-mail language the client prefers (Accept-Language; "" = none, English).
	Locale string
	// Browser is the value of the cookie that recognizes a browser an account has signed in from ("" = none, and always for a device).
	Browser string
	// SharedAddr: the address is that of a proxy openlog was not told about (OPENLOG_API_TRUSTED_PROXIES), so it says nothing about who asks.
	SharedAddr bool
}

// Meta extracts ClientMeta from r, honouring OPENLOG_API_TRUSTED_PROXIES.
func (s *Service) Meta(r *http.Request) ClientMeta {
	return ClientMeta{IP: ClientIP(r, s.cfg.TrustedProxies), UserAgent: truncate(r.UserAgent(), 256),
		Locale: mailtemplates.FromAcceptLanguage(r.Header.Get("Accept-Language")), Browser: s.browserOf(r),
		SharedAddr: behindUnknownProxy(r, s.cfg.TrustedProxies)}
}

// fail converts store errors: *Error values pass through, anything else is
// logged and reported as unavailable.
func (s *Service) fail(err error) error {
	var e *Error
	if errors.As(err, &e) {
		return err
	}
	s.log.Error("auth store error", "err", err)
	return &Error{Code: CodeUnavailable, Message: "authentication backend unavailable"}
}

func unauthenticated(msg string) error { return &Error{Code: CodeUnauthenticated, Message: msg} }

func denied(msg string) error { return &Error{Code: CodePermissionDenied, Message: msg} }

func invalid(format string, args ...any) error { return newError(CodeInvalidArgument, format, args...) }

// ---- request authentication ----

func unsafeMethod(m string) bool {
	return m != http.MethodGet && m != http.MethodHead && m != http.MethodOptions
}

func bearerToken(r *http.Request) (string, bool) {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:]), true
	}
	return "", false
}

// Authenticate implements Authenticator: "Authorization: Bearer <API key>" or
// the session cookie. Cookie-authenticated requests with an unsafe method
// must carry the session's CSRF token in X-CSRF-Token. The organization is
// taken from X-Openlog-Org-Id, defaulting to the user's oldest membership.
func (s *Service) Authenticate(r *http.Request) (*Principal, error) {
	ctx := r.Context()
	now := s.now()
	if key, ok := bearerToken(r); ok {
		if strings.HasPrefix(key, PrefixDeviceSession) {
			return s.authenticateDeviceSession(ctx, r, key, now)
		}
		return s.authenticateAPIKey(ctx, r, key, now)
	}
	c, err := r.Cookie(s.cfg.CookieName)
	if err != nil || c.Value == "" {
		return nil, unauthenticated("missing credentials")
	}
	sess, user, err := s.store.GetSessionByTokenHash(ctx, HashSecret(c.Value))
	if errors.Is(err, ErrNotFound) {
		return nil, unauthenticated("session expired or revoked")
	}
	if err != nil {
		return nil, s.fail(err)
	}
	if !sess.Active(now, s.cfg.SessionIdleTimeout) || user.DisabledAt != nil {
		return nil, unauthenticated("session expired or revoked")
	}
	if sess.Kind == SessionDevice {
		// A device token presented as a cookie would otherwise authenticate as KindSession and walk straight
		// past the restriction that is the whole point of a device session. The prefix makes this hard to
		// reach by accident; the check makes it impossible on purpose.
		return nil, unauthenticated("session expired or revoked")
	}
	if unsafeMethod(r.Method) && subtle.ConstantTimeCompare([]byte(r.Header.Get(HeaderCSRF)), []byte(sess.CSRFToken)) != 1 {
		return nil, denied("missing or invalid CSRF token")
	}
	if now.Sub(sess.LastSeenAt) >= touchEvery {
		if err := s.store.TouchSession(ctx, sess.ID, now); err != nil {
			s.log.Warn("cannot update session last_seen_at", "err", err)
		}
	}
	// Membership and role are read from the store on every request (no cache), so removals and role changes
	// apply to the next request on every API pod (D-046).
	p := &Principal{Kind: KindSession, UserID: user.ID, Email: user.Email, Name: user.Name, SessionID: sess.ID, CSRFToken: sess.CSRFToken,
		SessionCreatedAt: sess.CreatedAt, AuthMethod: sess.AuthMethod,
		EmailVerified: user.EmailVerifiedAt != nil, Language: user.Preference()}
	// With a SessionPolicy (single sign-on) the organization must also be allowed for this session (external.go).
	if err := s.selectSessionOrg(ctx, p, sess, user, strings.TrimSpace(r.Header.Get(HeaderOrg)), now); err != nil {
		return nil, err
	}
	return p, nil
}

// authenticateDeviceSession resolves a session a device holds as a bearer token. It is the cookie path
// without the cookie: no CSRF (nothing can make a foreign site attach an Authorization header), its own idle
// window, and a principal of KindDevice so Allow refuses every UserOnly action, or asks for a step-up first.
func (s *Service) authenticateDeviceSession(ctx context.Context, r *http.Request, token string, now time.Time) (*Principal, error) {
	sess, user, err := s.store.GetSessionByTokenHash(ctx, HashSecret(token))
	if errors.Is(err, ErrNotFound) {
		return nil, unauthenticated("session expired or revoked")
	}
	if err != nil {
		return nil, s.fail(err)
	}
	// A browser session can never carry this prefix, so reaching here with one would mean the token was
	// minted elsewhere; refuse rather than silently grant the wider browser rights.
	if sess.Kind != SessionDevice {
		return nil, unauthenticated("session expired or revoked")
	}
	if !sess.Active(now, s.cfg.DeviceSessionIdleTimeout) || user.DisabledAt != nil {
		return nil, unauthenticated("session expired or revoked")
	}
	if now.Sub(sess.LastSeenAt) >= touchEvery {
		if err := s.store.TouchSession(ctx, sess.ID, now); err != nil {
			s.log.Warn("cannot update session last_seen_at", "err", err)
		}
	}
	p := &Principal{Kind: KindDevice, UserID: user.ID, Email: user.Email, Name: user.Name, SessionID: sess.ID, DeviceName: sess.DeviceName,
		SessionCreatedAt: sess.CreatedAt, AuthMethod: sess.AuthMethod,
		EmailVerified: user.EmailVerifiedAt != nil, Language: user.Preference()}
	if err := s.selectSessionOrg(ctx, p, sess, user, strings.TrimSpace(r.Header.Get(HeaderOrg)), now); err != nil {
		return nil, err
	}
	if p.ElevatedUntil, err = s.elevatedUntil(ctx, p, now); err != nil {
		return nil, err
	}
	if p.Confirmed, err = s.confirmed(ctx, p, r, now); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) authenticateAPIKey(ctx context.Context, r *http.Request, key string, now time.Time) (*Principal, error) {
	if key == "" {
		return nil, unauthenticated("missing credentials")
	}
	k, org, err := s.store.LookupAPIKey(ctx, s.cfg.KeyHasher.Candidates(key))
	if errors.Is(err, ErrNotFound) {
		return nil, unauthenticated("invalid API key")
	}
	if err != nil {
		return nil, s.fail(err)
	}
	if !k.Usable(now) {
		return nil, unauthenticated("API key revoked or expired")
	}
	if h := strings.TrimSpace(r.Header.Get(HeaderOrg)); h != "" && h != org.ID {
		return nil, denied("API key belongs to a different organization")
	}
	if k.LastUsedAt == nil || now.Sub(*k.LastUsedAt) >= touchEvery {
		if err := s.store.TouchAPIKey(ctx, k.ID, now); err != nil {
			s.log.Warn("cannot update API key last_used_at", "err", err)
		}
	}
	// A key acts with its own role (D-133), not with the role of whoever created it. Keys stored before
	// 0091_api_key_roles have no role and stay read-only viewers, as does anything unrecognized.
	role := k.Role
	if !role.ValidKeyRole() {
		role = RoleViewer
	}
	return &Principal{Kind: KindAPIKey, APIKeyID: k.ID, APIKeyName: k.Name, OrgID: org.ID, OrgName: org.Name,
		TenantID: org.TenantID, Role: role, EmailVerified: true}, nil
}

// ---- cookies ----

// SessionCookie returns the Set-Cookie value for a new session: HttpOnly,
// SameSite=Strict, Path=/api, Secure unless OPENLOG_COOKIE_SECURE=false.
func (s *Service) SessionCookie(token string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name: s.cfg.CookieName, Value: token, Path: "/api", Domain: s.cfg.CookieDomain,
		Expires: expires.UTC(), MaxAge: max(1, int(expires.Sub(s.now()).Seconds())),
		Secure: s.cfg.CookieSecure, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	}
}

// ClearedCookie deletes the session cookie.
func (s *Service) ClearedCookie() *http.Cookie {
	return &http.Cookie{Name: s.cfg.CookieName, Value: "", Path: "/api", Domain: s.cfg.CookieDomain,
		MaxAge: -1, Expires: time.Unix(0, 0), Secure: s.cfg.CookieSecure, HttpOnly: true, SameSite: http.SameSiteStrictMode}
}

// ---- sign-in ----

// LoginResult is a new session. Token is the cookie value (shown only here).
type LoginResult struct {
	Token   string
	Session Session
	User    User
}

// NormalizeEmail lower-cases and trims an email address.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validEmail(email string) bool {
	if len(email) < 3 || len(email) > 320 {
		return false
	}
	a, err := mail.ParseAddress(email)
	return err == nil && a.Address == email && a.Name == ""
}

var errBadCredentials = &Error{Code: CodeUnauthenticated, Message: "invalid email or password"}

// Login verifies email and password and creates a session. Failed attempts are limited across all API replicas (signin.go). For somebody
// with a second factor it returns a *TwoFactorRequired instead, and CompleteLogin creates the session.
func (s *Service) Login(ctx context.Context, email, password string, meta ClientMeta) (LoginResult, error) {
	return s.login(ctx, email, password, meta, SessionBrowser, "")
}

// MaxDeviceNameLen bounds the label a device chooses for itself (migration 0102).
const MaxDeviceNameLen = 100

// CleanDeviceName checks the label a device gives itself.
func CleanDeviceName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalid("device_name is required")
	}
	if len(name) > MaxDeviceNameLen {
		return "", invalid("device_name must be at most %d characters", MaxDeviceNameLen)
	}
	return name, nil
}

// LoginDevice signs in and returns a session the caller holds as a bearer token instead of a cookie: the
// mobile console (docs/plan/11-mobile-console.md §3.2). Everything a password sign-in checks is checked here
// too -- the rate limit, the disabled user, single sign-on enforcement -- because this is the same sign-in
// with a different envelope, not a second way in.
//
// deviceName is required: it is the only thing that tells one row of the person's session list from another,
// and "sign this one out" is useless when every row reads the same.
func (s *Service) LoginDevice(ctx context.Context, email, password, deviceName string, meta ClientMeta) (LoginResult, error) {
	deviceName, err := CleanDeviceName(deviceName)
	if err != nil {
		return LoginResult{}, err
	}
	return s.login(ctx, email, password, meta, SessionDevice, deviceName)
}

func (s *Service) login(ctx context.Context, email, password string, meta ClientMeta, kind SessionKind, deviceName string) (LoginResult, error) {
	email = NormalizeEmail(email)
	if email == "" || password == "" {
		return LoginResult{}, invalid("email and password are required")
	}
	now := s.now()
	u, a, err := s.checkPassword(ctx, email, password, meta, now)
	if err != nil {
		return LoginResult{}, err
	}
	// Single sign-on enforcement may refuse password sessions (external.go, D-077).
	if err := s.checkPasswordLogin(ctx, u, now); err != nil {
		s.audit(ctx, "", u.ID, u.Email, meta, "user.login_refused", "user", u.ID, map[string]any{"reason": "sso_required"})
		return LoginResult{}, err
	}
	if tf, err := s.activeTwoFactor(ctx, u.ID); err != nil {
		return LoginResult{}, err
	} else if tf != nil {
		return LoginResult{}, s.startPending(ctx, u, kind, deviceName, now)
	}
	return s.finishLogin(ctx, u, meta, kind, deviceName, a.known, now)
}

// finishLogin creates the session of a sign-in that has passed every check.
func (s *Service) finishLogin(ctx context.Context, u User, meta ClientMeta, kind SessionKind, deviceName string, known bool, now time.Time) (LoginResult, error) {
	res, err := s.startSessionOfKind(ctx, u, meta, now, kind, deviceName)
	if err != nil {
		return LoginResult{}, err
	}
	s.signedIn(ctx, u, meta, known, now)
	if err := s.store.SetUserLastLogin(ctx, u.ID, now); err != nil {
		s.log.Warn("cannot update last_login_at", "err", err)
	}
	var details map[string]any
	if kind == SessionDevice {
		// The audit row says which phone, because revoking the right session later depends on telling them apart.
		details = map[string]any{"kind": string(kind), "device_name": deviceName}
	}
	s.audit(ctx, "", u.ID, u.Email, meta, "user.login", "session", res.Session.ID, details)
	return res, nil
}

func (s *Service) startSession(ctx context.Context, u User, meta ClientMeta, now time.Time) (LoginResult, error) {
	return s.startSessionOfKind(ctx, u, meta, now, SessionBrowser, "")
}

func (s *Service) startSessionOfKind(ctx context.Context, u User, meta ClientMeta, now time.Time, kind SessionKind, deviceName string) (LoginResult, error) {
	return s.startSessionWith(ctx, u, meta, now, kind, deviceName, nil)
}

// startSessionWith lets change set what a single sign-on adds before the session is stored (nil: nothing).
func (s *Service) startSessionWith(ctx context.Context, u User, meta ClientMeta, now time.Time, kind SessionKind, deviceName string, change func(*Session)) (LoginResult, error) {
	var token string
	var err error
	if kind == SessionDevice {
		// A device sends this in Authorization, so it carries a visible prefix like every other bearer
		// credential: a leaked one is recognizable to a secret scanner and tells itself apart from an API key.
		// A cookie is never pasted anywhere, which is why the browser one stays a bare opaque token.
		token, err = NewSecret(PrefixDeviceSession)
	} else {
		token, err = newOpaqueToken()
	}
	if err != nil {
		return LoginResult{}, err
	}
	// A device session has nothing for a CSRF token to protect and never sends one, but it still gets one:
	// an empty stored value would make an empty X-CSRF-Token header compare equal if any path ever reached
	// that check with a device principal.
	csrf, err := newOpaqueToken()
	if err != nil {
		return LoginResult{}, err
	}
	ttl := s.cfg.SessionTTL
	if kind == SessionDevice {
		ttl = s.cfg.DeviceSessionTTL
	}
	sess := Session{
		UserID: u.ID, TokenHash: HashSecret(token), CSRFToken: csrf,
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(ttl),
		IP: meta.IP, UserAgent: truncate(meta.UserAgent, 256),
		Kind: kind, DeviceName: deviceName,
	}
	if change != nil {
		change(&sess)
	}
	if err := s.store.CreateSession(ctx, &sess); err != nil {
		return LoginResult{}, s.fail(err)
	}
	u.PasswordHash = ""
	return LoginResult{Token: token, Session: sess, User: u}, nil
}

// Logout revokes the caller's session.
//
// Deliberately not requireSession: a device session must be able to end itself. ActManageOwnAccount is
// UserOnly because changing a password or listing sessions from a phone is account management, but signing
// out only ever removes access -- refusing it would leave the one thing a worried person reaches for out of
// reach, and leave the session alive. The matrix cannot express "a principal that holds a session", since an
// API key passes every check here and then has no SessionID to revoke, so this one is checked in place.
func (s *Service) Logout(ctx context.Context, p *Principal, meta ClientMeta) error {
	if !p.IsUser() || p.SessionID == "" {
		return denied("this operation requires a signed-in user; API keys cannot perform it")
	}
	if err := s.store.RevokeSession(ctx, p.UserID, p.SessionID, s.now()); err != nil && !errors.Is(err, ErrNotFound) {
		return s.fail(err)
	}
	s.auditBy(ctx, p, "", meta, "user.logout", "session", p.SessionID, nil)
	return nil
}

// SignupInput is a self-service sign-up (OPENLOG_SIGNUP_ENABLED).
type SignupInput struct {
	Email    string
	Password string
	Name     string
	OrgName  string
	// CaptchaToken is the widget response when a CAPTCHA provider is configured.
	CaptchaToken string
}

var errSignupRate = &Error{Code: CodeResourceExhausted, Message: "too many sign-up attempts; try again later"}

// Signup creates a user, a new organization owned by them and a session. Abuse protection (D-045): attempts
// are limited per client IP and per e-mail address, then the CAPTCHA (if configured) and the e-mail domain
// policy are checked. With RequireEmailVerification the user starts unverified and gets a verification e-mail.
func (s *Service) Signup(ctx context.Context, in SignupInput, meta ClientMeta) (LoginResult, Organization, error) {
	if open, err := s.SignupOpen(ctx); err != nil {
		return LoginResult{}, Organization{}, err
	} else if !open {
		return LoginResult{}, Organization{}, denied("sign-up is disabled on this server")
	}
	email := NormalizeEmail(in.Email)
	if !validEmail(email) {
		return LoginResult{}, Organization{}, invalid("a valid email address is required")
	}
	if err := ValidatePassword(in.Password); err != nil {
		return LoginResult{}, Organization{}, err
	}
	if NormalizeEmail(in.Password) == email {
		return LoginResult{}, Organization{}, invalid("password must not be your email address")
	}
	name, err := cleanName(in.Name, "name", false)
	if err != nil {
		return LoginResult{}, Organization{}, err
	}
	orgName, err := cleanName(in.OrgName, "organization name", true)
	if err != nil {
		return LoginResult{}, Organization{}, err
	}
	now := s.now()
	if ok, err := s.allow(ctx, rateKey("signup-ip", meta.IP), s.cfg.SignupMaxPerIP, s.cfg.SignupRateWindow, now); err != nil {
		return LoginResult{}, Organization{}, err
	} else if !ok {
		return LoginResult{}, Organization{}, errSignupRate
	}
	if ok, err := s.allow(ctx, rateKey("signup-email", email), s.cfg.SignupMaxPerEmail, s.cfg.SignupRateWindow, now); err != nil {
		return LoginResult{}, Organization{}, err
	} else if !ok {
		return LoginResult{}, Organization{}, errSignupRate
	}
	if c := s.cfg.Captcha; c != nil {
		if strings.TrimSpace(in.CaptchaToken) == "" {
			return LoginResult{}, Organization{}, invalid("complete the CAPTCHA")
		}
		ok, err := c.Verify(ctx, in.CaptchaToken, meta.IP)
		if err != nil {
			s.log.Warn("captcha verification unavailable", "provider", c.Provider(), "err", err)
			return LoginResult{}, Organization{}, &Error{Code: CodeUnavailable, Message: "CAPTCHA verification is unavailable; try again later"}
		}
		if !ok {
			return LoginResult{}, Organization{}, invalid("CAPTCHA verification failed; try again")
		}
	}
	if blocked := s.cfg.EmailDomainBlocked; blocked != nil {
		if _, domain, _ := strings.Cut(email, "@"); blocked(domain) {
			return LoginResult{}, Organization{}, invalid("sign-up with this e-mail domain is not allowed; use another address")
		}
	}
	if err := s.checkClaimedSignup(ctx, email); err != nil { // claimed domain with SSO (external.go, D-089)
		return LoginResult{}, Organization{}, err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return LoginResult{}, Organization{}, err
	}
	tenantID, err := NewTenantID()
	if err != nil {
		return LoginResult{}, Organization{}, err
	}
	org := Organization{TenantID: tenantID, Name: orgName, CreatedAt: now}
	u := User{Email: email, Name: name, PasswordHash: hash, CreatedAt: now, Locale: meta.Locale}
	if !s.cfg.RequireEmailVerification {
		u.EmailVerifiedAt = &now
	}
	if err := s.store.CreateOrganization(ctx, &org, &u); err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return LoginResult{}, Organization{}, &Error{Code: CodeAlreadyExists, Message: "an account with this email already exists"}
		}
		return LoginResult{}, Organization{}, s.fail(err)
	}
	res, err := s.startSession(ctx, u, meta, now)
	if err != nil {
		return LoginResult{}, Organization{}, err
	}
	s.signedIn(ctx, u, meta, true, now)
	s.audit(ctx, org.ID, u.ID, u.Email, meta, "org.create", "organization", org.ID, map[string]any{"name": org.Name, "via": "signup"})
	if u.EmailVerifiedAt == nil && s.EmailEnabled() {
		// Best effort: the user is signed in either way and can resend the e-mail.
		_ = s.startVerification(ctx, u, meta.Locale)
	}
	return res, org, nil
}

// ChangePassword changes the caller's password and revokes their other sessions. Somebody with a second factor also gives a code.
func (s *Service) ChangePassword(ctx context.Context, p *Principal, current, next, code string, meta ClientMeta) error {
	if err := Authorize(p, ActProtectOwnAccount); err != nil {
		return err
	}
	if err := ValidatePassword(next); err != nil {
		return err
	}
	now := s.now()
	u, _, err := s.reauthenticate(ctx, p, current, code, meta, now)
	if err != nil {
		return err
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.store.SetUserPassword(ctx, u.ID, hash); err != nil {
		return s.fail(err)
	}
	if err := s.store.RevokeUserSessions(ctx, u.ID, p.SessionID, now); err != nil {
		return s.fail(err)
	}
	// Whoever knew the old password may have signed in from a place of their own; only this one stays known.
	if err := s.store.ForgetSignInOrigins(ctx, u.ID); err != nil {
		return s.fail(err)
	}
	s.signedIn(ctx, u, meta, true, now)
	s.auditBy(ctx, p, "", meta, "user.password_change", "user", u.ID, nil)
	return nil
}

// MeResult describes the caller.
type MeResult struct {
	Principal   *Principal
	Memberships []Membership // session principals only
	// TwoFactor is the caller's second factor; nil for API keys.
	TwoFactor *TwoFactorStatus
	// StepUp says whether a device session can be elevated; nil for anything else.
	StepUp *StepUpStatus
	// SetupRequired are the organizations (by id) the session may not act in before a second factor is set up.
	SetupRequired map[string]bool
}

// TwoFactorStatus is what somebody sees of their own second factor.
type TwoFactorStatus struct {
	Enabled bool
	// Available: it can be set up, because the server has a key for it and the account a password.
	Available bool
	CodesLeft int
}

// Me returns the caller and their organizations.
func (s *Service) Me(ctx context.Context, p *Principal) (MeResult, error) {
	res := MeResult{Principal: p}
	if p.IsUser() {
		ms, err := s.store.ListMemberships(ctx, p.UserID)
		if err != nil {
			return res, s.fail(err)
		}
		res.Memberships = ms
		u, err := s.store.GetUser(ctx, p.UserID)
		if err != nil {
			return res, s.fail(err)
		}
		tf, err := s.activeTwoFactor(ctx, p.UserID)
		if err != nil {
			return res, err
		}
		res.TwoFactor = &TwoFactorStatus{Enabled: tf != nil, Available: s.TwoFactorAvailable() && u.PasswordHash != ""}
		if tf != nil {
			res.TwoFactor.CodesLeft = tf.CodesLeft
		}
		if p.Kind == KindDevice {
			res.StepUp = &StepUpStatus{Available: u.PasswordHash != "", Until: p.ElevatedUntil}
		}
		res.SetupRequired = map[string]bool{}
		for _, m := range ms {
			if m.Org.TwoFactorRequiredSince != nil && m.Org.ID != p.OrgID && tf == nil {
				sess := Session{UserID: p.UserID, CreatedAt: p.SessionCreatedAt, AuthMethod: p.AuthMethod}
				if res.SetupRequired[m.Org.ID], err = s.needsTwoFactor(ctx, sess, m); err != nil {
					return res, err
				}
			}
		}
	}
	return res, nil
}

// Audit records an event performed by p in p's organization (best effort, like the service's own
// events), for API operations outside this package (e.g. update requests). A change made with an
// API key is attributed to the key, not to a user.
func (s *Service) Audit(ctx context.Context, p *Principal, meta ClientMeta, action, targetType, targetID string, details map[string]any) {
	s.auditBy(ctx, p, p.OrgID, meta, action, targetType, targetID, details)
}

// ---- helpers ----

// auditBy records an event performed by p, and tells the person by e-mail when it is a change that a device had to confirm.
func (s *Service) auditBy(ctx context.Context, p *Principal, orgID string, meta ClientMeta, action, targetType, targetID string, details map[string]any) {
	s.auditAs(ctx, orgID, ActorOf(p, meta.IP), action, targetType, targetID, details)
	s.mailDeviceChange(ctx, p, meta, action)
}

// audit records an event of somebody who is not (yet) signed in.
func (s *Service) audit(ctx context.Context, orgID, actorID, actorEmail string, meta ClientMeta, action, targetType, targetID string, details map[string]any) {
	s.auditAs(ctx, orgID, Actor{UserID: actorID, Email: actorEmail, IP: meta.IP}, action, targetType, targetID, details)
}

func (s *Service) auditAs(ctx context.Context, orgID string, a Actor, action, targetType, targetID string, details map[string]any) {
	e := &AuditEvent{OrgID: orgID, ActorUserID: a.UserID, ActorEmail: a.Email, ActorAPIKeyID: a.APIKeyID,
		ActorAPIKeyName: a.APIKeyName, Action: action, TargetType: targetType, TargetID: targetID,
		Details: WithDevice(details, a.Device, a.Elevated), IP: a.IP, CreatedAt: s.now()}
	if err := s.store.AddAuditEvent(context.WithoutCancel(ctx), e); err != nil {
		s.log.Error("cannot write audit log", "action", action, "org_id", orgID, "err", err)
	}
}

func truncate(v string, n int) string {
	if len(v) <= n {
		return v
	}
	for n > 0 && !utf8.RuneStart(v[n]) {
		n--
	}
	return v[:n]
}

// cleanName trims a display name and rejects control characters.
func cleanName(v, field string, required bool) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" && required {
		return "", invalid("%s is required", field)
	}
	if utf8.RuneCountInString(v) > 200 || !utf8.ValidString(v) {
		return "", invalid("%s must be at most 200 characters", field)
	}
	for _, r := range v {
		if unicode.IsControl(r) {
			return "", invalid("%s must not contain control characters", field)
		}
	}
	return v, nil
}

// requireSession allows an operation on the caller's own account, which needs no
// membership and which no API key can perform (roles.go ActManageOwnAccount).
func requireSession(p *Principal) error { return Authorize(p, ActManageOwnAccount) }
