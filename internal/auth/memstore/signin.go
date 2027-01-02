package memstore

import (
	"bytes"
	"context"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/auth"
)

// signInFailure mirrors a row of sign_in_failures.
type signInFailure struct {
	User, Source    string
	Hour, LastAt    time.Time
	Failures, Codes int
	SuccessAt       *time.Time
	SuccessFailures int
}

type pending struct {
	auth.PendingSignIn
	attempts int
	used     bool
}

// signIn is the state of sign-in protection and two-factor sign-in.
type signIn struct {
	throttles map[string]auth.ThrottleState
	origins   map[string]map[string]time.Time
	failed    []*signInFailure
	factors   map[string]auth.TwoFactor
	recovery  map[string]map[string]bool // code hash -> used
	pending   []*pending
	elevated  map[string]auth.Elevation // by session
	confirmed map[string]auth.Confirmation
}

func newSignIn() signIn {
	return signIn{throttles: map[string]auth.ThrottleState{}, origins: map[string]map[string]time.Time{}, factors: map[string]auth.TwoFactor{},
		recovery: map[string]map[string]bool{}, elevated: map[string]auth.Elevation{}, confirmed: map[string]auth.Confirmation{}}
}

// SignInFailures returns how many failed sign-ins of a user are recorded, and how many sign-ins after them are marked.
func (s *Store) SignInFailures(userID string) (failures, marked int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.signIn.failed {
		if f.User == userID {
			failures += f.Failures
			if f.SuccessAt != nil {
				marked++
			}
		}
	}
	return failures, marked
}

func (s *Store) TakeAttempt(_ context.Context, rules []auth.Throttle, now time.Time) (time.Duration, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return 0, err
	}
	next := make([]auth.ThrottleState, len(rules))
	var longest time.Duration
	for i, r := range rules {
		var wait time.Duration
		next[i], wait = r.Take(s.signIn.throttles[string(r.Key)], now)
		longest = max(longest, wait)
	}
	if longest > 0 {
		return longest, nil
	}
	for i, r := range rules {
		s.signIn.throttles[string(r.Key)] = next[i]
	}
	return 0, nil
}

func (s *Store) ReturnAttempt(_ context.Context, clear, refund [][]byte) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	for _, k := range refund {
		if st, ok := s.signIn.throttles[string(k)]; ok {
			st.Level, st.BlockedUntil = max(0, st.Level-1), time.Time{}
			s.signIn.throttles[string(k)] = st
		}
	}
	for _, k := range clear {
		delete(s.signIn.throttles, string(k))
	}
	return nil
}

func (s *Store) KnownSignInOrigin(_ context.Context, email string, origins [][]byte, since time.Time) ([]byte, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return nil, err
	}
	for id, u := range s.users {
		if u.Email != email {
			continue
		}
		for _, o := range origins {
			if s.signIn.origins[id][string(o)].After(since) {
				return o, nil
			}
		}
	}
	return nil, nil
}

func (s *Store) RecordSignIn(_ context.Context, userID string, origins [][]byte, source string, known bool, at time.Time) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if !known {
		bySource, total := 0, 0
		for _, f := range s.signIn.failed {
			if f.User == userID && f.LastAt.After(at.Add(-time.Hour)) {
				total += f.Failures
				if f.Source == source {
					bySource += f.Failures
				}
			}
		}
		if auth.SuspiciousSignIn(bySource, total) {
			f := s.failureLocked(userID, source, at)
			f.SuccessAt, f.SuccessFailures = tp(at), total
		}
	}
	m := s.signIn.origins[userID]
	if m == nil {
		m = map[string]time.Time{}
		s.signIn.origins[userID] = m
	}
	for _, o := range origins {
		m[string(o)] = at
	}
	for len(m) > auth.MaxSignInOrigins {
		oldest := ""
		for k, t := range m {
			if oldest == "" || t.Before(m[oldest]) {
				oldest = k
			}
		}
		delete(m, oldest)
	}
	return nil
}

func (s *Store) failureLocked(userID, source string, at time.Time) *signInFailure {
	hour, n := at.UTC().Truncate(time.Hour), 0
	for _, f := range s.signIn.failed {
		if f.User == userID && f.Hour.Equal(hour) {
			if n++; f.Source == source {
				return f
			}
		}
	}
	if n >= auth.MaxFailureSources && source != "" {
		return s.failureLocked(userID, "", at)
	}
	f := &signInFailure{User: userID, Source: source, Hour: hour, LastAt: at}
	s.signIn.failed = append(s.signIn.failed, f)
	return f
}

func (s *Store) ForgetSignInOrigins(_ context.Context, userID string) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	delete(s.signIn.origins, userID)
	return nil
}

func (s *Store) AddSignInFailure(_ context.Context, userID, source string, code bool, at time.Time) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	f := s.failureLocked(userID, source, at)
	f.Failures++
	f.LastAt = at
	if code {
		f.Codes++
	}
	return nil
}

func (s *Store) GetTwoFactor(_ context.Context, userID string) (auth.TwoFactor, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return auth.TwoFactor{}, err
	}
	tf, ok := s.signIn.factors[userID]
	if !ok {
		return auth.TwoFactor{}, auth.ErrNotFound
	}
	for _, used := range s.signIn.recovery[userID] {
		if !used {
			tf.CodesLeft++
		}
	}
	return tf, nil
}

func (s *Store) StartTwoFactor(_ context.Context, tf auth.TwoFactor) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if s.signIn.factors[tf.UserID].ConfirmedAt != nil {
		return auth.ErrAlreadyExists
	}
	s.signIn.factors[tf.UserID] = tf
	return nil
}

func (s *Store) recoveryLocked(userID string, recovery [][]byte) {
	m := map[string]bool{}
	for _, h := range recovery {
		m[string(h)] = false
	}
	s.signIn.recovery[userID] = m
}

func (s *Store) ConfirmTwoFactor(_ context.Context, userID, secret string, step int64, recovery [][]byte, at time.Time) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	tf, ok := s.signIn.factors[userID]
	if !ok || tf.ConfirmedAt != nil || tf.Secret != secret {
		return auth.ErrNotFound
	}
	tf.ConfirmedAt, tf.LastStep = tp(at), step
	s.signIn.factors[userID] = tf
	s.recoveryLocked(userID, recovery)
	return nil
}

func (s *Store) UseTwoFactorStep(_ context.Context, userID string, step int64) (bool, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return false, err
	}
	tf, ok := s.signIn.factors[userID]
	if !ok || tf.ConfirmedAt == nil || tf.LastStep >= step {
		return false, nil
	}
	tf.LastStep = step
	s.signIn.factors[userID] = tf
	return true, nil
}

func (s *Store) UseRecoveryCode(_ context.Context, userID string, hash []byte, _ time.Time) (bool, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return false, err
	}
	used, ok := s.signIn.recovery[userID][string(hash)]
	if !ok || used {
		return false, nil
	}
	s.signIn.recovery[userID][string(hash)] = true
	return true, nil
}

func (s *Store) ReplaceRecoveryCodes(_ context.Context, userID string, recovery [][]byte) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if s.signIn.factors[userID].ConfirmedAt == nil {
		return auth.ErrNotFound
	}
	s.recoveryLocked(userID, recovery)
	return nil
}

func (s *Store) DeleteTwoFactor(_ context.Context, userID string) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if s.signIn.factors[userID].ConfirmedAt == nil {
		return auth.ErrNotFound
	}
	delete(s.signIn.factors, userID)
	delete(s.signIn.recovery, userID)
	return nil
}

func (s *Store) SetTwoFactorRequired(_ context.Context, orgID string, since *time.Time) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	o, ok := s.orgs[orgID]
	if !ok {
		return auth.ErrNotFound
	}
	o.TwoFactorRequiredSince = since
	s.orgs[orgID] = o
	return nil
}

func (s *Store) CreatePendingSignIn(_ context.Context, p *auth.PendingSignIn) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	p.ID = uuid.NewString()
	s.signIn.pending = append(s.signIn.pending, &pending{PendingSignIn: *p})
	var own []*pending
	for _, x := range s.signIn.pending {
		if x.UserID == p.UserID {
			own = append(own, x)
		}
	}
	if len(own) > auth.MaxPendingSignIns {
		sort.SliceStable(own, func(i, j int) bool { return own[i].CreatedAt.Before(own[j].CreatedAt) })
		s.signIn.pending = slices.DeleteFunc(s.signIn.pending, func(x *pending) bool { return x == own[0] })
	}
	return nil
}

func (s *Store) TakePendingSignIn(_ context.Context, tokenHash []byte, limit int, now time.Time) (auth.PendingSignIn, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return auth.PendingSignIn{}, err
	}
	for _, x := range s.signIn.pending {
		if bytes.Equal(x.TokenHash, tokenHash) && !x.used && now.Before(x.ExpiresAt) && x.attempts < limit {
			x.attempts++
			return x.PendingSignIn, nil
		}
	}
	return auth.PendingSignIn{}, auth.ErrNotFound
}

func (s *Store) FinishPendingSignIn(_ context.Context, id string, _ time.Time) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	for _, x := range s.signIn.pending {
		if x.ID == id && !x.used {
			x.used = true
			return nil
		}
	}
	return auth.ErrNotFound
}

func (s *Store) SetElevation(_ context.Context, e auth.Elevation) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if x, ok := s.sessions[e.SessionID]; !ok || x.Kind != auth.SessionDevice || x.RevokedAt != nil {
		return auth.ErrNotFound
	}
	s.signIn.elevated[e.SessionID] = e
	return nil
}

func (s *Store) GetElevation(_ context.Context, sessionID, orgID string, now time.Time) (auth.Elevation, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return auth.Elevation{}, err
	}
	e, ok := s.signIn.elevated[sessionID]
	if !ok || e.OrgID != orgID || !now.Before(e.ExpiresAt) {
		return auth.Elevation{}, auth.ErrNotFound
	}
	return e, nil
}

func (s *Store) DeleteElevation(_ context.Context, sessionID string) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	delete(s.signIn.elevated, sessionID)
	return nil
}

func (s *Store) SetConfirmation(_ context.Context, c auth.Confirmation) error {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return err
	}
	if x, ok := s.sessions[c.SessionID]; !ok || x.Kind != auth.SessionDevice || x.RevokedAt != nil {
		return auth.ErrNotFound
	}
	s.signIn.confirmed[c.SessionID] = c
	return nil
}

func (s *Store) TakeConfirmation(_ context.Context, sessionID string, tokenHash []byte, now time.Time) (auth.Confirmation, error) {
	defer s.mu.Unlock()
	if err := s.lock(); err != nil {
		return auth.Confirmation{}, err
	}
	c, ok := s.signIn.confirmed[sessionID]
	if !ok || !bytes.Equal(c.TokenHash, tokenHash) || !now.Before(c.ExpiresAt) {
		return auth.Confirmation{}, auth.ErrNotFound
	}
	delete(s.signIn.confirmed, sessionID)
	return c, nil
}
