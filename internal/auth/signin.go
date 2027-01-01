package auth

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"time"
)

// Limits on password guessing (docs/contracts/api.md "Sign-in protection", D-169).
//
// An attempt is counted before the password is looked at and given back when it was right, in one transaction that locks the counters. So
// any number of attempts at the same time, on any number of replicas, get through no more often than one after the other.
//
// The counters are keyed by what was typed and never by whether the account exists: a refusal says nothing about that.
//
// # Keeping the owner in
//
// A limit per account over all addresses is also a way to lock somebody out: an attacker only has to keep failing. Therefore a place
// the account has signed in from before (the browser, recognized by a cookie, or the address) has a counter of its own, and only attempts from everywhere else
// share the one of the account. Nobody can close the door the owner usually comes through without being there. What is left is that signing
// in from a new place can be slow while somebody is guessing; the longest wait is LoginWindow, and it ends by itself.

// Throttle is one counter: failures are forgotten one per Drain, and from the Limit-th on each delays the next attempt, by Base
// at first and twice as long every time up to Max.
type Throttle struct {
	Key       []byte
	Limit     int
	Drain     time.Duration
	Base, Max time.Duration
}

// ThrottleState is a stored counter. The zero value has counted nothing.
type ThrottleState struct {
	Level        int
	DrainedAt    time.Time
	BlockedUntil time.Time
}

// Take counts an attempt, or returns how long to wait and leaves the state as it is.
func (t Throttle) Take(s ThrottleState, now time.Time) (ThrottleState, time.Duration) {
	if wait := s.BlockedUntil.Sub(now); wait > 0 {
		return s, wait
	}
	if n := now.Sub(s.DrainedAt) / t.Drain; s.Level == 0 || int64(n) >= int64(s.Level) {
		s.Level, s.DrainedAt = 0, now
	} else if n > 0 {
		s.Level -= int(n)
		s.DrainedAt = s.DrainedAt.Add(n * t.Drain)
	}
	s.Level++
	s.BlockedUntil = time.Time{}
	if over := s.Level - t.Limit; over >= 0 {
		s.BlockedUntil = now.Add(min(t.Max, t.Base<<min(over, 20)))
	}
	return s, 0
}

const (
	// throttleBase is the first delay of a counter over its limit.
	throttleBase = 30 * time.Second
	// addressFactor is how many more failures an address may have than an account: many people can share one.
	addressFactor = 5
	// originTTL is how long a place counts as known after the last sign-in from it, maxOrigins how many an account has.
	originTTL  = 90 * 24 * time.Hour
	maxOrigins = 20
	// codeMaxFailures is the limit for wrong second-factor codes of one account.
	codeMaxFailures = 5
	// maxFailureAudits bounds the audit events for failed sign-ins of one account (and of all unknown ones) in an hour.
	maxFailureAudits        = 20
	maxUnknownFailureAudits = 100
	// maxFailureSources bounds the addresses stored per account and hour.
	maxFailureSources = 50
	maxAuditOrgs      = 20
)

// Failure reasons (details.reason of user.login_failed).
const (
	failedPassword = "password"
	failedCode     = "two_factor_code"
	failedDisabled = "account_disabled"
	failedUnknown  = "unknown_account"
)

var errTooMany = &Error{Code: CodeResourceExhausted, Message: "too many failed sign-in attempts; try again later"}

// sourceNet is the part of an address that one person or machine has: an IPv4 address, or the /64 of an IPv6 one.
func sourceNet(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return truncate(ip, 64)
	}
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}

// origins are the hashes of the places a request comes from, the surest first.
func (m ClientMeta) origins() [][]byte {
	var out [][]byte
	if m.Browser != "" {
		out = append(out, rateKey("origin-browser", m.Browser))
	}
	if !m.SharedAddr && m.IP != "" {
		out = append(out, rateKey("origin-address", sourceNet(m.IP)))
	}
	return out
}

// attempt is one password or code that is being checked.
type attempt struct {
	known  bool     // from a place the account has signed in from
	clear  [][]byte // forgotten when it was right
	refund [][]byte // given back when it was right
}

// begin counts an attempt for email from meta. purpose keeps the counters of passwords and codes apart.
func (s *Service) begin(ctx context.Context, purpose, email string, limit int, meta ClientMeta, now time.Time) (attempt, error) {
	var a attempt
	origins := meta.origins()
	known, err := s.store.KnownSignInOrigin(ctx, email, origins, now.Add(-originTTL))
	if err != nil {
		return a, s.fail(err)
	}
	w := s.cfg.LoginWindow
	place := Throttle{Limit: limit, Drain: w / time.Duration(limit), Base: w, Max: w}
	var rules []Throttle
	if known != nil {
		a.known = true
		place.Key = rateKey(purpose+"-place", email, string(known))
		rules = []Throttle{place}
	} else {
		place.Key = rateKey(purpose+"-place", email, sourceNet(meta.IP))
		account := Throttle{Key: rateKey(purpose+"-account", email), Limit: limit, Drain: w, Base: throttleBase, Max: w}
		rules = []Throttle{place, account}
		a.refund = append(a.refund, account.Key)
		// Behind a proxy openlog was not told about, everybody has the same address: one limit for all would be a switch to turn
		// sign-in off for everybody.
		if !meta.SharedAddr {
			address := Throttle{Key: rateKey(purpose+"-address", sourceNet(meta.IP)), Limit: addressFactor * limit, Drain: w / 3, Base: throttleBase, Max: w}
			rules = append(rules, address)
			a.refund = append(a.refund, address.Key)
		}
	}
	a.clear = [][]byte{place.Key}
	wait, err := s.store.TakeAttempt(ctx, rules, now)
	if err != nil {
		return a, s.fail(err)
	}
	if wait > 0 {
		return a, errTooMany
	}
	return a, nil
}

// right gives a successful attempt back.
func (s *Service) right(ctx context.Context, a attempt) {
	if err := s.store.ReturnAttempt(context.WithoutCancel(ctx), a.clear, a.refund); err != nil {
		s.log.Warn("cannot reset the sign-in counters", "err", err)
	}
}

// checkPassword verifies email and password for a sign-in. Every refusal is the same, in text and in the work done before it.
func (s *Service) checkPassword(ctx context.Context, email, password string, meta ClientMeta, now time.Time) (User, attempt, error) {
	a, err := s.begin(ctx, "password", email, s.cfg.LoginMaxFailures, meta, now)
	if err != nil {
		return User{}, a, err
	}
	u, err := s.store.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return User{}, a, s.fail(err)
	}
	ok := false
	if err == nil && u.PasswordHash != "" {
		ok, err = VerifyPassword(u.PasswordHash, password)
		if err != nil {
			s.log.Error("stored password hash is malformed", "user_id", u.ID, "err", err)
		}
	} else {
		burnPasswordCheck(password)
	}
	switch {
	case !ok && u.ID == "":
		s.noteFailure(ctx, u, meta, failedUnknown, now)
	case !ok:
		s.noteFailure(ctx, u, meta, failedPassword, now)
	case u.DisabledAt != nil:
		s.noteFailure(ctx, u, meta, failedDisabled, now)
	default:
		s.right(ctx, a)
		return u, a, nil
	}
	return User{}, a, errBadCredentials
}

// noteFailure records a failed sign-in for the audit log and for security findings. It happens after the answer: how many organizations
// somebody is in, or whether they exist, must not show in how long a refusal takes.
func (s *Service) noteFailure(ctx context.Context, u User, meta ClientMeta, reason string, now time.Time) {
	ctx = context.WithoutCancel(ctx)
	s.notes.Add(1)
	go func() {
		defer s.notes.Done()
		s.noteSlots <- struct{}{}
		defer func() { <-s.noteSlots }()
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		key, limit := rateKey("audit-login-failed", u.ID), maxFailureAudits
		if u.ID == "" {
			limit = maxUnknownFailureAudits
		} else if err := s.store.AddSignInFailure(ctx, u.ID, sourceNet(meta.IP), reason == failedCode, now); err != nil {
			s.log.Warn("cannot record a failed sign-in", "err", err)
		}
		n, err := s.store.CountLoginFailures(ctx, key, now.Add(-time.Hour))
		if err == nil && n < limit {
			err = s.store.AddLoginFailure(ctx, key, now)
		}
		if err != nil {
			s.log.Warn("cannot count failed sign-ins", "err", err)
			return
		}
		if n >= limit {
			return
		}
		details := map[string]any{"reason": reason}
		if n == limit-1 {
			details["more_not_listed"] = true // for an hour
		}
		if u.ID == "" {
			// What was typed is not kept: sooner or later somebody types a password there.
			s.audit(ctx, "", "", "", meta, "user.login_failed", "user", "", details)
			return
		}
		s.auditUser(ctx, u, Actor{IP: meta.IP}, "user.login_failed", details)
	}()
}

// Flush waits until every failed sign-in has been recorded (tests, shutdown).
func (s *Service) Flush() { s.notes.Wait() }

// auditUser records an event about a user's account in each of their organizations, where administrators can see it.
func (s *Service) auditUser(ctx context.Context, u User, a Actor, action string, details map[string]any) {
	ms, err := s.store.ListMemberships(ctx, u.ID)
	if err != nil {
		s.log.Warn("cannot list the organizations of a user for the audit log", "user_id", u.ID, "err", err)
	}
	if len(ms) > maxAuditOrgs {
		ms = ms[:maxAuditOrgs]
	}
	d := map[string]any{"email": u.Email}
	for k, v := range details {
		d[k] = v
	}
	if len(ms) == 0 {
		s.auditAs(ctx, "", a, action, "user", u.ID, d)
	}
	for _, m := range ms {
		s.auditAs(ctx, m.Org.ID, a, action, "user", u.ID, d)
	}
}

// signedIn remembers where a completed sign-in came from, and whether it followed failures from a place not seen before.
func (s *Service) signedIn(ctx context.Context, u User, meta ClientMeta, known bool, now time.Time) {
	if err := s.store.RecordSignIn(ctx, u.ID, meta.origins(), sourceNet(meta.IP), known, now); err != nil {
		s.log.Warn("cannot record a sign-in", "err", err)
	}
}

// SuspiciousSignIn reports whether a sign-in from a new place after that many failures in the hour before it is worth a finding: bySource
// from its own address, total for the account from anywhere.
func SuspiciousSignIn(bySource, total int) bool { return bySource >= 5 || total >= 10 }

// browserCookie is the name of the cookie that recognizes a browser. It is no credential: alone it only keeps the attempts of this browser apart
// from those of everybody else.
func (s *Service) browserCookie() string { return s.cfg.CookieName + "_browser" }

func (s *Service) browserOf(r *http.Request) string {
	c, err := r.Cookie(s.browserCookie())
	if err != nil || len(c.Value) < 32 || len(c.Value) > 64 {
		return ""
	}
	return c.Value
}

// BrowserMeta is Meta for a sign-in in a browser. The cookie is the one to set when the sign-in succeeds.
func (s *Service) BrowserMeta(r *http.Request) (ClientMeta, *http.Cookie, error) {
	m := s.Meta(r)
	if m.Browser == "" {
		v, err := newOpaqueToken()
		if err != nil {
			return m, nil, err
		}
		m.Browser = v
	}
	return m, &http.Cookie{Name: s.browserCookie(), Value: m.Browser, Path: "/api/v1/", Domain: s.cfg.CookieDomain, MaxAge: int(originTTL.Seconds()),
		Secure: s.cfg.CookieSecure, HttpOnly: true, SameSite: http.SameSiteStrictMode}, nil
}
