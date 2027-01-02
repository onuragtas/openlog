package postgres

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/auth"
)

// Sign-in protection and two-factor sign-in (migrations/postgres/0122_sign_in_protection.sql, internal/auth/signin.go and twofactor.go), and the
// step-up of a device session (0152_device_elevation.sql, elevation.go).

// errBlocked ends the transaction of TakeAttempt without counting anything.
var errBlocked = errors.New("blocked")

// TakeAttempt implements auth.Store. The row locks are what makes the limit hold for attempts at the same time on several api pods.
func (s *Store) TakeAttempt(ctx context.Context, rules []auth.Throttle, now time.Time) (time.Duration, error) {
	rules = slices.Clone(rules)
	slices.SortFunc(rules, func(a, b auth.Throttle) int { return bytes.Compare(a.Key, b.Key) }) // one order for everybody: no deadlocks
	var longest time.Duration
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		longest = 0
		states := make([]auth.ThrottleState, len(rules))
		for i, r := range rules {
			if _, err := tx.Exec(ctx, `INSERT INTO sign_in_throttle (key_hash, level, drained_at) VALUES ($1, 0, $2) ON CONFLICT (key_hash) DO NOTHING`, r.Key, now); err != nil {
				return err
			}
			var (
				st      auth.ThrottleState
				blocked *time.Time
			)
			if err := tx.QueryRow(ctx, `SELECT level, drained_at, blocked_until FROM sign_in_throttle WHERE key_hash = $1 FOR UPDATE`, r.Key).
				Scan(&st.Level, &st.DrainedAt, &blocked); err != nil {
				return err
			}
			if blocked != nil {
				st.BlockedUntil = *blocked
			}
			var wait time.Duration
			states[i], wait = r.Take(st, now)
			longest = max(longest, wait)
		}
		if longest > 0 {
			return errBlocked
		}
		for i, r := range rules {
			var blocked *time.Time
			if !states[i].BlockedUntil.IsZero() {
				blocked = &states[i].BlockedUntil
			}
			if _, err := tx.Exec(ctx, `UPDATE sign_in_throttle SET level = $2, drained_at = $3, blocked_until = $4 WHERE key_hash = $1`,
				r.Key, states[i].Level, states[i].DrainedAt, blocked); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errBlocked) {
		return longest, nil
	}
	return 0, err
}

// ReturnAttempt implements auth.Store.
func (s *Store) ReturnAttempt(ctx context.Context, clear, refund [][]byte) error {
	keys := append(slices.Clone(clear), refund...)
	slices.SortFunc(keys, bytes.Compare)
	return s.inTx(ctx, func(tx pgx.Tx) error {
		for _, k := range keys {
			q := `UPDATE sign_in_throttle SET level = greatest(level - 1, 0), blocked_until = NULL WHERE key_hash = $1`
			if slices.ContainsFunc(clear, func(c []byte) bool { return bytes.Equal(c, k) }) {
				q = `DELETE FROM sign_in_throttle WHERE key_hash = $1`
			}
			if _, err := tx.Exec(ctx, q, k); err != nil {
				return err
			}
		}
		return nil
	})
}

// KnownSignInOrigin implements auth.Store.
func (s *Store) KnownSignInOrigin(ctx context.Context, email string, origins [][]byte, since time.Time) ([]byte, error) {
	if len(origins) == 0 {
		origins = [][]byte{{}} // the same query, whoever asks
	}
	var out []byte
	err := s.pool.QueryRow(ctx, `SELECT o.origin_hash FROM sign_in_origins o JOIN users u ON u.id = o.user_id
		WHERE u.email = $1 AND o.origin_hash = ANY($2::bytea[]) AND o.last_at > $3
		ORDER BY array_position($2::bytea[], o.origin_hash) LIMIT 1`, email, origins, since).Scan(&out)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, mapErr(err)
}

// RecordSignIn implements auth.Store.
func (s *Store) RecordSignIn(ctx context.Context, userID string, origins [][]byte, source string, known bool, at time.Time) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if !known {
			var bySource, total int
			if err := tx.QueryRow(ctx, `SELECT coalesce(sum(failures) FILTER (WHERE source = $2), 0), coalesce(sum(failures), 0) FROM sign_in_failures
				WHERE user_id = $1 AND hour >= date_trunc('hour', $3::timestamptz, 'UTC') - interval '1 hour' AND last_at > $3::timestamptz - interval '1 hour'`, userID, source, at). // hour is when the row's hour began
				Scan(&bySource, &total); err != nil {
				return err
			}
			if auth.SuspiciousSignIn(bySource, total) {
				if _, err := tx.Exec(ctx, `INSERT INTO sign_in_failures (user_id, hour, source, last_at, success_at, success_failures)
					VALUES ($1, date_trunc('hour', $3::timestamptz, 'UTC'), $2, $3, $3, $4)
					ON CONFLICT (user_id, hour, source) DO UPDATE SET success_at = EXCLUDED.success_at, success_failures = EXCLUDED.success_failures`,
					userID, source, at, total); err != nil {
					return err
				}
			}
		}
		for _, o := range origins {
			if _, err := tx.Exec(ctx, `INSERT INTO sign_in_origins (user_id, origin_hash, last_at) VALUES ($1, $2, $3)
				ON CONFLICT (user_id, origin_hash) DO UPDATE SET last_at = greatest(sign_in_origins.last_at, EXCLUDED.last_at)`, userID, o, at); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `DELETE FROM sign_in_origins WHERE user_id = $1 AND origin_hash NOT IN
			(SELECT origin_hash FROM sign_in_origins WHERE user_id = $1 ORDER BY last_at DESC, origin_hash LIMIT $2)`, userID, auth.MaxSignInOrigins)
		return err
	})
}

// ForgetSignInOrigins implements auth.Store.
func (s *Store) ForgetSignInOrigins(ctx context.Context, userID string) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM sign_in_origins WHERE user_id = $1`, userID)
	return mapErr(err)
}

// AddSignInFailure implements auth.Store.
func (s *Store) AddSignInFailure(ctx context.Context, userID, source string, code bool, at time.Time) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	codes := 0
	if code {
		codes = 1
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO sign_in_failures AS f (user_id, hour, source, failures, code_failures, last_at)
		SELECT $1, h.hour, CASE WHEN EXISTS (SELECT 1 FROM sign_in_failures x WHERE x.user_id = $1 AND x.hour = h.hour AND x.source = $2)
			OR (SELECT count(*) FROM sign_in_failures x WHERE x.user_id = $1 AND x.hour = h.hour) < $5 THEN $2 ELSE '' END, 1, $3, $4
		FROM (SELECT date_trunc('hour', $4::timestamptz, 'UTC') AS hour) h
		ON CONFLICT (user_id, hour, source) DO UPDATE SET failures = f.failures + 1, code_failures = f.code_failures + EXCLUDED.code_failures,
			last_at = greatest(f.last_at, EXCLUDED.last_at)`, userID, source, codes, at, auth.MaxFailureSources)
	return mapErr(err)
}

// ---- two-factor sign-in ----

func (s *Store) GetTwoFactor(ctx context.Context, userID string) (auth.TwoFactor, error) {
	tf := auth.TwoFactor{UserID: userID}
	if !validID(userID) {
		return tf, auth.ErrNotFound
	}
	err := s.pool.QueryRow(ctx, `SELECT secret, secret_key_id, created_at, confirmed_at, last_step,
		(SELECT count(*) FROM user_recovery_codes c WHERE c.user_id = t.user_id AND c.used_at IS NULL) FROM user_two_factor t WHERE user_id = $1`, userID).
		Scan(&tf.Secret, &tf.SecretKeyID, &tf.CreatedAt, &tf.ConfirmedAt, &tf.LastStep, &tf.CodesLeft)
	return tf, mapErr(err)
}

func (s *Store) StartTwoFactor(ctx context.Context, tf auth.TwoFactor) error {
	if !validID(tf.UserID) {
		return auth.ErrNotFound
	}
	tag, err := s.pool.Exec(ctx, `INSERT INTO user_two_factor AS t (user_id, secret, secret_key_id, created_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET secret = EXCLUDED.secret, secret_key_id = EXCLUDED.secret_key_id, created_at = EXCLUDED.created_at, last_step = 0
		WHERE t.confirmed_at IS NULL`, tf.UserID, tf.Secret, tf.SecretKeyID, tf.CreatedAt)
	if err == nil && tag.RowsAffected() == 0 {
		return auth.ErrAlreadyExists
	}
	return mapErr(err)
}

func insertRecoveryCodes(ctx context.Context, tx pgx.Tx, userID string, recovery [][]byte) error {
	if _, err := tx.Exec(ctx, `DELETE FROM user_recovery_codes WHERE user_id = $1`, userID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO user_recovery_codes (user_id, code_hash) SELECT $1, unnest($2::bytea[])`, userID, recovery)
	return err
}

func (s *Store) ConfirmTwoFactor(ctx context.Context, userID, secret string, step int64, recovery [][]byte, at time.Time) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := affected(tx.Exec(ctx, `UPDATE user_two_factor SET confirmed_at = $3, last_step = $4 WHERE user_id = $1 AND secret = $2 AND confirmed_at IS NULL`,
			userID, secret, at, step)); err != nil {
			return err
		}
		return insertRecoveryCodes(ctx, tx, userID, recovery)
	})
}

func (s *Store) UseTwoFactorStep(ctx context.Context, userID string, step int64) (bool, error) {
	if !validID(userID) {
		return false, nil
	}
	tag, err := s.pool.Exec(ctx, `UPDATE user_two_factor SET last_step = $2 WHERE user_id = $1 AND confirmed_at IS NOT NULL AND last_step < $2`, userID, step)
	return err == nil && tag.RowsAffected() == 1, mapErr(err)
}

func (s *Store) UseRecoveryCode(ctx context.Context, userID string, hash []byte, at time.Time) (bool, error) {
	if !validID(userID) {
		return false, nil
	}
	tag, err := s.pool.Exec(ctx, `UPDATE user_recovery_codes c SET used_at = $3 FROM user_two_factor t
		WHERE c.user_id = $1 AND c.code_hash = $2 AND c.used_at IS NULL AND t.user_id = c.user_id AND t.confirmed_at IS NOT NULL`, userID, hash, at)
	return err == nil && tag.RowsAffected() == 1, mapErr(err)
}

func (s *Store) ReplaceRecoveryCodes(ctx context.Context, userID string, recovery [][]byte) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `SELECT user_id::text FROM user_two_factor WHERE user_id = $1 AND confirmed_at IS NOT NULL FOR UPDATE`, userID).Scan(&id); err != nil {
			return err
		}
		return insertRecoveryCodes(ctx, tx, userID, recovery)
	})
}

func (s *Store) DeleteTwoFactor(ctx context.Context, userID string) error {
	if !validID(userID) {
		return auth.ErrNotFound
	}
	return affected(s.pool.Exec(ctx, `DELETE FROM user_two_factor WHERE user_id = $1 AND confirmed_at IS NOT NULL`, userID))
}

func (s *Store) SetTwoFactorRequired(ctx context.Context, orgID string, since *time.Time) error {
	if !validID(orgID) {
		return auth.ErrNotFound
	}
	return affected(s.pool.Exec(ctx, `UPDATE organizations SET two_factor_required_since = $2, updated_at = now() WHERE id = $1`, orgID, since))
}

func (s *Store) CreatePendingSignIn(ctx context.Context, p *auth.PendingSignIn) error {
	if !validID(p.UserID) {
		return auth.ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO pending_sign_ins (token_hash, user_id, kind, device_name, credential, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text`, p.TokenHash, p.UserID, string(p.Kind), p.DeviceName, p.Credential, p.CreatedAt, p.ExpiresAt).
			Scan(&p.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM pending_sign_ins WHERE user_id = $1 AND id NOT IN
			(SELECT id FROM pending_sign_ins WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT $2)`, p.UserID, auth.MaxPendingSignIns)
		return err
	})
}

func (s *Store) TakePendingSignIn(ctx context.Context, tokenHash []byte, limit int, now time.Time) (auth.PendingSignIn, error) {
	var (
		p    auth.PendingSignIn
		kind string
	)
	err := s.pool.QueryRow(ctx, `UPDATE pending_sign_ins SET attempts = attempts + 1
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2 AND attempts < $3
		RETURNING id::text, token_hash, user_id::text, kind, device_name, credential, created_at, expires_at`, tokenHash, now, limit).
		Scan(&p.ID, &p.TokenHash, &p.UserID, &kind, &p.DeviceName, &p.Credential, &p.CreatedAt, &p.ExpiresAt)
	p.Kind = auth.SessionKind(kind)
	return p, mapErr(err)
}

func (s *Store) FinishPendingSignIn(ctx context.Context, id string, at time.Time) error {
	if !validID(id) {
		return auth.ErrNotFound
	}
	return affected(s.pool.Exec(ctx, `UPDATE pending_sign_ins SET used_at = $2 WHERE id = $1 AND used_at IS NULL`, id, at))
}

// SetElevation implements auth.Store.
func (s *Store) SetElevation(ctx context.Context, e auth.Elevation) error {
	if !validID(e.SessionID) || !validID(e.OrgID) {
		return auth.ErrNotFound
	}
	return affected(s.pool.Exec(ctx, `INSERT INTO device_elevations (session_id, org_id, credential, created_at, expires_at)
		SELECT id, $2, $3, $4, $5 FROM sessions WHERE id = $1 AND kind = 'device' AND revoked_at IS NULL
		ON CONFLICT (session_id) DO UPDATE SET org_id = EXCLUDED.org_id, credential = EXCLUDED.credential, created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at`,
		e.SessionID, e.OrgID, e.Credential, e.CreatedAt, e.ExpiresAt))
}

// GetElevation implements auth.Store.
func (s *Store) GetElevation(ctx context.Context, sessionID, orgID string, now time.Time) (auth.Elevation, error) {
	e := auth.Elevation{SessionID: sessionID, OrgID: orgID}
	if !validID(sessionID) || !validID(orgID) {
		return e, auth.ErrNotFound
	}
	err := s.pool.QueryRow(ctx, `SELECT credential, created_at, expires_at FROM device_elevations WHERE session_id = $1 AND org_id = $2 AND expires_at > $3`,
		sessionID, orgID, now).Scan(&e.Credential, &e.CreatedAt, &e.ExpiresAt)
	return e, mapErr(err)
}

// DeleteElevation implements auth.Store.
func (s *Store) DeleteElevation(ctx context.Context, sessionID string) error {
	if !validID(sessionID) {
		return nil
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM device_elevations WHERE session_id = $1`, sessionID)
	return mapErr(err)
}

// SetConfirmation implements auth.Store.
func (s *Store) SetConfirmation(ctx context.Context, c auth.Confirmation) error {
	if !validID(c.SessionID) || (c.OrgID != "" && !validID(c.OrgID)) {
		return auth.ErrNotFound
	}
	return affected(s.pool.Exec(ctx, `INSERT INTO device_confirmations (session_id, org_id, token_hash, request, credential, created_at, expires_at)
		SELECT id, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7 FROM sessions WHERE id = $1 AND kind = 'device' AND revoked_at IS NULL
		ON CONFLICT (session_id) DO UPDATE SET org_id = EXCLUDED.org_id, token_hash = EXCLUDED.token_hash, request = EXCLUDED.request,
			credential = EXCLUDED.credential, created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at`,
		c.SessionID, c.OrgID, c.TokenHash, c.Request, c.Credential, c.CreatedAt, c.ExpiresAt))
}

// TakeConfirmation implements auth.Store.
func (s *Store) TakeConfirmation(ctx context.Context, sessionID string, tokenHash []byte, now time.Time) (auth.Confirmation, error) {
	c := auth.Confirmation{SessionID: sessionID, TokenHash: tokenHash}
	if !validID(sessionID) {
		return c, auth.ErrNotFound
	}
	err := s.pool.QueryRow(ctx, `DELETE FROM device_confirmations WHERE session_id = $1 AND token_hash = $2 AND expires_at > $3
		RETURNING COALESCE(org_id::text, ''), request, credential, created_at, expires_at`, sessionID, tokenHash, now).
		Scan(&c.OrgID, &c.Request, &c.Credential, &c.CreatedAt, &c.ExpiresAt)
	return c, mapErr(err)
}

// RotateTwoFactorSecrets re-encrypts the secrets with the current key; reseal does it for one user.
func (s *Store) RotateTwoFactorSecrets(ctx context.Context, keyID string, check bool, reseal func(userID, secret string) (string, error)) (rotated, failed, pending int, err error) {
	rows, err := s.pool.Query(ctx, `SELECT user_id::text, secret FROM user_two_factor WHERE secret_key_id <> $1`, keyID)
	if err != nil {
		return 0, 0, 0, err
	}
	type row struct{ ID, Secret string }
	todo, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil || check {
		return 0, 0, len(todo), err
	}
	for _, r := range todo {
		sealed, err := reseal(r.ID, r.Secret)
		if err != nil {
			failed++
			continue
		}
		tag, err := s.pool.Exec(ctx, `UPDATE user_two_factor SET secret = $3, secret_key_id = $4 WHERE user_id = $1 AND secret = $2`, r.ID, r.Secret, sealed, keyID)
		if err != nil {
			return rotated, failed, 0, err
		}
		rotated += int(tag.RowsAffected())
	}
	return rotated, failed, 0, nil
}
