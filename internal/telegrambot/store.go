// Package telegrambot reads what people do with the buttons under security findings in Telegram (docs/contracts/alerting.md §5.3, D-174).
// Only bots of channels that have buttons switched on are read, and only a person who linked their Telegram account to their openlog user
// can do anything, in the chat of the channel. openlog changes its own findings that way and nothing on any host.
package telegrambot

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// codeTTL is how long a code to link an account is good for.
const codeTTL = 10 * time.Minute

// listeningWithin is how recent the last successful poll is of a bot that is being read.
const listeningWithin = 2 * time.Minute

var (
	// ErrNoChannel says that there is no channel with buttons of this id.
	ErrNoChannel = errors.New("choose a Telegram channel that is switched on and has buttons")
	// ErrNotFound says that there is no such link.
	ErrNotFound = errors.New("not found")
)

// Store keeps links, codes and the state of the bots.
type Store struct {
	pool     *pgxpool.Pool
	channels *alert.PGStore
	keys     *secrets.Keyring
	now      func() time.Time
}

// NewStore creates a store.
func NewStore(pool *pgxpool.Pool, keys *secrets.Keyring) *Store {
	return &Store{pool: pool, channels: alert.NewPGStore(pool), keys: keys, now: time.Now}
}

// botKey names a bot without giving its token away.
func botKey(token string) string {
	h := sha256.Sum256([]byte("openlog-telegram-bot:" + token))
	return hex.EncodeToString(h[:])
}

func hashCode(code string) []byte {
	h := sha256.Sum256([]byte("openlog-telegram-link:" + normalizeCode(code)))
	return h[:]
}

// codeAlphabet has no characters that look like others.
const codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func normalizeCode(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
}

func newCode() (string, error) {
	raw := make([]byte, 10)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	for i := range raw {
		raw[i] = codeAlphabet[int(raw[i])%len(codeAlphabet)]
	}
	return string(raw[:5]) + "-" + string(raw[5:]), nil
}

// Link is a person's Telegram account.
type Link struct {
	UserID       string
	Email        string
	TelegramName string
	LinkedAt     time.Time
	// Allowed: they still may change findings. Without that their link does nothing.
	Allowed bool
}

// ChannelState is a channel with buttons and how reading its bot goes.
type ChannelState struct {
	ID         string
	Name       string
	Bot        string // username, "" before the first poll
	Listening  bool
	LastPollAt *time.Time
	Error      string
	Ignored    int64
}

// State returns the channels with buttons and the linked people of an organization.
func (s *Store) State(ctx context.Context, orgID string) ([]ChannelState, []Link, error) {
	list, err := s.channels.TelegramButtonChannels(ctx, orgID)
	if err != nil {
		return nil, nil, err
	}
	channels := []ChannelState{}
	for i := range list {
		c := &list[i]
		x := ChannelState{ID: c.ID, Name: c.Name}
		sec, err := alert.DecryptSecrets(s.keys, c.OrgID, c.ID, c.Secrets)
		if err != nil {
			x.Error = "the bot token cannot be decrypted (OPENLOG_SECRETS_KEY)"
			channels = append(channels, x)
			continue
		}
		err = s.pool.QueryRow(ctx, `SELECT username, last_poll_at, last_error, ignored FROM telegram_bots WHERE bot = $1`, botKey(sec["bot_token"])).Scan(&x.Bot, &x.LastPollAt, &x.Error, &x.Ignored)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, err
		}
		x.Listening = x.LastPollAt != nil && s.now().Sub(*x.LastPollAt) < listeningWithin
		channels = append(channels, x)
	}
	rows, err := s.pool.Query(ctx, `SELECT l.user_id::text, u.email, l.telegram_name, l.linked_at, coalesce(m.role, ''), u.disabled_at IS NULL FROM telegram_links l JOIN users u ON u.id = l.user_id
		LEFT JOIN memberships m ON m.org_id = l.org_id AND m.user_id = l.user_id WHERE l.org_id = $1 ORDER BY u.email`, orgID)
	if err != nil {
		return nil, nil, err
	}
	links, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Link, error) {
		var (
			x       Link
			role    string
			enabled bool
		)
		err := row.Scan(&x.UserID, &x.Email, &x.TelegramName, &x.LinkedAt, &role, &enabled)
		x.Allowed = enabled && auth.Role(role).Can(auth.ActWriteSecurity)
		return x, err
	})
	return channels, links, err
}

// CreateCode gives a person a code to send to the bot of a channel. An earlier code of theirs stops working.
func (s *Store) CreateCode(ctx context.Context, orgID, userID, channelID string, a security.Actor) (string, time.Time, error) {
	list, err := s.channels.TelegramButtonChannels(ctx, orgID)
	if err != nil {
		return "", time.Time{}, err
	}
	found := false
	for i := range list {
		found = found || list[i].ID == channelID
	}
	if !found {
		return "", time.Time{}, ErrNoChannel
	}
	code, err := newCode()
	if err != nil {
		return "", time.Time{}, err
	}
	until := s.now().UTC().Add(codeTTL).Truncate(time.Second)
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO telegram_link_codes (org_id, user_id, channel_id, code_hash, expires_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (org_id, user_id) DO UPDATE SET channel_id = EXCLUDED.channel_id, code_hash = EXCLUDED.code_hash, expires_at = EXCLUDED.expires_at`,
		orgID, userID, channelID, hashCode(code), until)
	audit(b, orgID, a, "security.telegram.code", userID, map[string]any{"channel_id": channelID})
	return code, until, s.batch(ctx, b)
}

// Unlink removes the link of a person.
func (s *Store) Unlink(ctx context.Context, orgID, userID string, a security.Actor) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `DELETE FROM telegram_links WHERE org_id = $1 AND user_id::text = $2 RETURNING telegram_name`, orgID, userID).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.telegram.unlink", userID, map[string]any{"telegram_name": name})
		return tx.SendBatch(ctx, b).Close()
	})
}

func (s *Store) batch(ctx context.Context, b *pgx.Batch) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

func audit(b *pgx.Batch, orgID string, a security.Actor, action, userID string, details map[string]any) {
	b.Queue(`INSERT INTO audit_log (org_id, actor_user_id, actor_email, action, target_type, target_id, details, ip) VALUES ($1, $2, $3, $4, 'user', $5, $6, $7)`,
		orgID, a.UserID, a.Email, action, userID, auth.WithDevice(details, a.Device, a.Elevated), a.IP)
}

// redeem links the Telegram account that sent a code to the person who got it. channels are those of the bot that read it. ok is false for
// a code that is wrong, used or too old, and for somebody who may not change findings any more.
func (s *Store) redeem(ctx context.Context, code string, channels []string, telegramID int64, telegramName string) (orgID, orgName string, ok bool, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ok = false
		var userID, email, role string
		err := tx.QueryRow(ctx, `DELETE FROM telegram_link_codes c USING organizations o, users u, memberships m WHERE c.code_hash = $1 AND c.expires_at > $2 AND c.channel_id = ANY($3::uuid[])
			AND o.id = c.org_id AND u.id = c.user_id AND u.disabled_at IS NULL AND m.org_id = c.org_id AND m.user_id = c.user_id
			RETURNING c.org_id::text, c.user_id::text, o.name, u.email, m.role`, hashCode(code), s.now(), channels).Scan(&orgID, &userID, &orgName, &email, &role)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil || !auth.Role(role).Can(auth.ActWriteSecurity) {
			return err
		}
		b := &pgx.Batch{}
		// One account speaks for one person.
		b.Queue(`DELETE FROM telegram_links WHERE org_id = $1 AND telegram_user_id = $2 AND user_id <> $3`, orgID, telegramID, userID)
		b.Queue(`INSERT INTO telegram_links (org_id, user_id, telegram_user_id, telegram_name, linked_at) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (org_id, user_id) DO UPDATE SET
			telegram_user_id = EXCLUDED.telegram_user_id, telegram_name = EXCLUDED.telegram_name, linked_at = EXCLUDED.linked_at`, orgID, userID, telegramID, telegramName, s.now().UTC())
		audit(b, orgID, security.Actor{UserID: userID, Email: email}, "security.telegram.link", userID, map[string]any{"telegram_user_id": telegramID, "telegram_name": telegramName})
		ok = true
		return tx.SendBatch(ctx, b).Close()
	})
	return orgID, orgName, ok && err == nil, err
}

// actor is the openlog user behind a Telegram account, if they may change findings at this moment.
func (s *Store) actor(ctx context.Context, orgID string, telegramID int64) (security.Actor, bool, error) {
	var (
		a    security.Actor
		role string
	)
	err := s.pool.QueryRow(ctx, `SELECT u.id::text, u.email, m.role FROM telegram_links l JOIN users u ON u.id = l.user_id AND u.disabled_at IS NULL
		JOIN memberships m ON m.org_id = l.org_id AND m.user_id = l.user_id WHERE l.org_id = $1 AND l.telegram_user_id = $2`, orgID, telegramID).Scan(&a.UserID, &a.Email, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, false, nil
	}
	return a, err == nil && auth.Role(role).Can(auth.ActWriteSecurity), err
}

// ---- one reader per bot ----

// claim takes or keeps the lease of a bot. The database's clock measures it.
func (s *Store) claim(ctx context.Context, bot, owner string, ttl time.Duration) (offset int64, lastPoll *time.Time, ok bool, err error) {
	err = s.pool.QueryRow(ctx, `INSERT INTO telegram_bots (bot, owner, lease_until) VALUES ($1, $2, now() + make_interval(secs => $3))
		ON CONFLICT (bot) DO UPDATE SET owner = EXCLUDED.owner, lease_until = EXCLUDED.lease_until, updated_at = now()
		WHERE telegram_bots.lease_until < now() OR telegram_bots.owner = EXCLUDED.owner
		RETURNING update_offset, last_poll_at`, bot, owner, ttl.Seconds()).Scan(&offset, &lastPoll)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, false, nil
	}
	return offset, lastPoll, err == nil, err
}

// advance records that everything before offset was handled; false when somebody else has the bot now.
func (s *Store) advance(ctx context.Context, bot, owner string, offset, ignored int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE telegram_bots SET update_offset = $3, ignored = ignored + $4 WHERE bot = $1 AND owner = $2 AND lease_until > now()`, bot, owner, offset, ignored)
	return tag.RowsAffected() > 0, err
}

func (s *Store) polled(ctx context.Context, bot, owner, username, problem string, ok bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE telegram_bots SET username = CASE WHEN $3 <> '' THEN $3 ELSE username END, last_error = left($4, 500),
		last_poll_at = CASE WHEN $5 THEN now() ELSE last_poll_at END WHERE bot = $1 AND owner = $2`, bot, owner, username, problem, ok)
	return err
}

func (s *Store) release(ctx context.Context, bot, owner string) error {
	_, err := s.pool.Exec(ctx, `UPDATE telegram_bots SET lease_until = 'epoch', owner = '' WHERE bot = $1 AND owner = $2`, bot, owner)
	return err
}
