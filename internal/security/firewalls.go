package security

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/firewall"
)

// Where an address is blocked (docs/contracts/blocking.md §2, D-178). Nothing is set up until an administrator does it.

// Limits.
const (
	MaxFirewalls        = 5
	DefaultFetchMinutes = 60
	maxCAPEM            = 64 << 10
)

// Errors of firewalls and blocks.
var (
	ErrFirewallInUse   = errors.New("addresses are still blocked there. Switch the firewall off and wait until they are gone")
	ErrFirewallOff     = errors.New("the firewall is switched off")
	ErrFirewallSecret  = errors.New("an API key can only be stored encrypted: set OPENLOG_SECRETS_KEY first (openssl rand -base64 32)")
	ErrAlreadyBlocked  = errors.New("this address is already blocked; renew the block instead")
	ErrTooManyBlocks   = errors.New("the organization has the maximum number of active blocks; unblock some first")
	ErrTooManyFirewall = errors.New("the organization has the maximum number of firewalls")
)

// FirewallConfig is what of a firewall is not secret.
type FirewallConfig struct {
	URL   string `json:"url,omitempty"`
	Alias string `json:"alias,omitempty"`
	CAPEM string `json:"ca_pem,omitempty"`

	AccountID string `json:"account_id,omitempty"`
	List      string `json:"list,omitempty"`

	// FetchMinutes is how often the firewall is expected to fetch its list.
	FetchMinutes int `json:"fetch_minutes,omitempty"`
}

// Firewall is one place where addresses are blocked.
type Firewall struct {
	ID      string
	OrgID   string
	Kind    string
	Name    string
	Enabled bool
	Config  FirewallConfig

	SecretSet        bool
	SecretSetAt      *time.Time
	SecretEmail      string
	SecretUnreadable bool // encrypted with a key openlog no longer has

	TokenSet      bool
	TokenSetAt    *time.Time
	LastFetchAt   *time.Time
	LastFetchAddr string

	LastOKAt     *time.Time
	LastError    string
	FailingSince *time.Time
	// Active are the blocks that are there or on their way, Removing those on their way out.
	Active, Removing int

	sealed   string
	attempts int
}

// destination is what the stored key is for. With another one it does not decrypt, so nobody can have it sent to a machine of their own.
func (f *Firewall) destination() string {
	if f.Kind == firewall.KindCloudflare {
		return f.Config.AccountID
	}
	return f.Config.URL
}

func (f *Firewall) aad() string {
	return f.OrgID + "/security_firewalls.secret/" + f.ID + "/" + f.destination()
}

// owner marks openlog's entries at this firewall. It is not the organization's: two of them may share an alias by mistake.
func (f *Firewall) owner() string { return "openlog:" + f.ID[:8] }

const firewallSelect = `SELECT f.id::text, f.org_id::text, f.kind, f.name, f.enabled, f.config, f.secret, f.secret_set_at, f.secret_email, f.token_hash IS NOT NULL, f.token_set_at,
	f.last_fetch_at, f.last_fetch_addr, f.last_ok_at, f.last_error, f.failing_since, f.attempts,
	(SELECT count(*) FROM security_block_targets t WHERE t.firewall_id = f.id AND t.state IN ('pending', 'applied', 'foreign')
		AND EXISTS (SELECT 1 FROM security_blocks b WHERE b.id = t.block_id AND b.ended_at IS NULL)),
	(SELECT count(*) FROM security_block_targets t WHERE t.firewall_id = f.id AND t.state = 'removing')
	FROM security_firewalls f`

func (s *Store) scanFirewall(row pgx.Row) (*Firewall, error) {
	f := &Firewall{}
	if err := row.Scan(&f.ID, &f.OrgID, &f.Kind, &f.Name, &f.Enabled, &f.Config, &f.sealed, &f.SecretSetAt, &f.SecretEmail, &f.TokenSet, &f.TokenSetAt,
		&f.LastFetchAt, &f.LastFetchAddr, &f.LastOKAt, &f.LastError, &f.FailingSince, &f.attempts, &f.Active, &f.Removing); err != nil {
		return nil, mapErr(err)
	}
	if f.SecretSet = f.sealed != ""; f.SecretSet {
		_, err := s.keys.Decrypt(f.sealed, f.aad())
		f.SecretUnreadable = err != nil
	}
	return f, nil
}

// Firewalls lists the organization's firewalls.
func (s *Store) Firewalls(ctx context.Context, orgID string) ([]Firewall, error) {
	rows, err := s.pool.Query(ctx, firewallSelect+` WHERE f.org_id = $1 ORDER BY f.created_at, f.id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Firewall{}
	for rows.Next() {
		f, err := s.scanFirewall(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

// Firewall returns one of them.
func (s *Store) Firewall(ctx context.Context, orgID, id string) (*Firewall, error) {
	return s.scanFirewall(s.pool.QueryRow(ctx, firewallSelect+` WHERE f.org_id = $1 AND f.id::text = $2`, orgID, id))
}

var (
	pfAliasName = regexp.MustCompile(`^[A-Za-z0-9_]{1,31}$`)
	cfAccountID = regexp.MustCompile(`^[0-9a-f]{32}$`)
	cfListName  = regexp.MustCompile(`^[a-z0-9_]{1,50}$`)
	// A key goes into a header: no spaces, no control characters.
	firewallKey = regexp.MustCompile(`^[\x21-\x7e]{16,512}$`)
)

func (f *Firewall) normalize() error {
	if f.Name = oneLine(f.Name, 100); f.Name == "" {
		return invalid("name", "is required")
	}
	c := f.Config
	f.Config = FirewallConfig{}
	switch f.Kind {
	case firewall.KindFeed:
		if c.FetchMinutes == 0 {
			c.FetchMinutes = DefaultFetchMinutes
		}
		if c.FetchMinutes < 1 || c.FetchMinutes > 1440 {
			return invalid("fetch_minutes", "must be between 1 and 1440")
		}
		f.Config.FetchMinutes = c.FetchMinutes
	case firewall.KindPfSense:
		v := strings.TrimRight(strings.TrimSpace(c.URL), "/")
		u, err := url.Parse(v)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || len(v) > 300 || v != oneLine(v, 300) {
			return invalid("url", "must be https://host or https://host:port")
		}
		if c.Alias = strings.TrimSpace(c.Alias); !pfAliasName.MatchString(c.Alias) {
			return invalid("alias", "must be the name of an alias: letters, digits and _, at most 31")
		}
		if c.CAPEM = strings.TrimSpace(c.CAPEM); len(c.CAPEM) > maxCAPEM || strings.Contains(c.CAPEM, "PRIVATE KEY") {
			return invalid("ca_pem", "must be a certificate without a private key, at most 64 KiB")
		}
		if _, err := firewall.CertPool(c.CAPEM); err != nil {
			return invalid("ca_pem", "%s", err)
		}
		f.Config.URL, f.Config.Alias, f.Config.CAPEM = v, c.Alias, c.CAPEM
	case firewall.KindCloudflare:
		if c.AccountID = strings.TrimSpace(c.AccountID); !cfAccountID.MatchString(c.AccountID) {
			return invalid("account_id", "must be the account id, 32 characters of 0-9 and a-f")
		}
		if c.List = strings.TrimPrefix(strings.TrimSpace(c.List), "$"); !cfListName.MatchString(c.List) {
			return invalid("list", "must be the name of a list: small letters, digits and _, at most 50")
		}
		f.Config.AccountID, f.Config.List = c.AccountID, c.List
	default:
		return invalid("kind", "must be one of %s", strings.Join(firewall.Kinds, ", "))
	}
	return nil
}

// seal encrypts a key for f, which has its id.
func (s *Store) sealFirewallKey(f *Firewall, key string) (string, error) {
	if !firewallKey.MatchString(key) {
		return "", invalid("api_key", "this is not an API key")
	}
	if !s.keys.Configured() {
		return "", ErrFirewallSecret
	}
	sealed, _, err := s.keys.Encrypt([]byte(key), f.aad())
	return sealed, err
}

// lockBlocks serializes what counts and compares the organization's blocks and firewalls, and returns the protected addresses.
func lockBlocks(ctx context.Context, tx pgx.Tx, orgID string) ([]string, error) {
	var protected []string
	err := tx.QueryRow(ctx, `INSERT INTO security_block_settings (org_id) VALUES ($1) ON CONFLICT (org_id) DO UPDATE SET org_id = EXCLUDED.org_id RETURNING protected`, orgID).Scan(&protected)
	return protected, err
}

func (f *Firewall) auditDetails() map[string]any {
	d := map[string]any{"name": f.Name, "kind": f.Kind, "enabled": f.Enabled}
	for k, v := range map[string]string{"url": f.Config.URL, "alias": f.Config.Alias, "account_id": f.Config.AccountID, "list": f.Config.List} {
		if v != "" {
			d[k] = v
		}
	}
	return d
}

// CreateFirewall adds a firewall. A list (KindFeed) gets its token from SetFeedToken; the others need key.
func (s *Store) CreateFirewall(ctx context.Context, orgID string, in Firewall, key string, a Actor) (*Firewall, error) {
	if err := in.normalize(); err != nil {
		return nil, err
	}
	in.ID, in.OrgID = uuid.NewString(), orgID
	sealed, setAt, email := "", (*time.Time)(nil), ""
	now := s.clock()
	if in.Kind != firewall.KindFeed {
		var err error
		if sealed, err = s.sealFirewallKey(&in, key); err != nil {
			return nil, err
		}
		setAt, email = &now, a.Email
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockBlocks(ctx, tx, orgID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_firewalls WHERE org_id = $1`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxFirewalls {
			return ErrTooManyFirewall
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_firewalls (id, org_id, kind, name, enabled, config, secret, secret_set_at, secret_email, created_at, updated_at, updated_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10, $11)`, in.ID, orgID, in.Kind, in.Name, in.Enabled, in.Config, sealed, setAt, email, now, nullID(a.UserID))
		audit(b, orgID, a, "security.firewall.create", "security_firewall", in.ID, in.auditDetails())
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.Firewall(ctx, orgID, in.ID)
}

// UpdateFirewall changes a firewall. key "" keeps the stored one. What openlog has written somewhere it also has to take out again, so the place
// cannot change while something is there. Switching a firewall off takes its addresses out.
func (s *Store) UpdateFirewall(ctx context.Context, orgID, id string, in Firewall, key string, a Actor) (*Firewall, error) {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockBlocks(ctx, tx, orgID); err != nil {
			return err
		}
		// Locked first and read afterwards: the worker that finishes at this moment has changed the counts.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM security_firewalls WHERE org_id = $1 AND id::text = $2 FOR UPDATE`, orgID, id); err != nil {
			return err
		}
		old, err := s.scanFirewall(tx.QueryRow(ctx, firewallSelect+` WHERE f.org_id = $1 AND f.id::text = $2`, orgID, id))
		if err != nil {
			return err
		}
		in := in
		in.ID, in.OrgID, in.Kind = old.ID, orgID, old.Kind
		if err := in.normalize(); err != nil {
			return err
		}
		moved := in.destination() != old.destination() || in.Config.Alias != old.Config.Alias || in.Config.List != old.Config.List
		if moved && old.Active+old.Removing > 0 {
			return ErrFirewallInUse
		}
		now := s.clock()
		sealed, setAt, email := old.sealed, old.SecretSetAt, old.SecretEmail
		details := in.auditDetails()
		if in.Kind != firewall.KindFeed {
			switch {
			case key != "":
				if sealed, err = s.sealFirewallKey(&in, key); err != nil {
					return err
				}
				setAt, email = &now, a.Email
				details["api_key"] = "set"
			case in.destination() != old.destination():
				return invalid("api_key", "the stored key is for the old address only. Enter the key for the new one")
			}
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_firewalls SET name = $2, enabled = $3, config = $4, secret = $5, secret_set_at = $6, secret_email = $7, updated_at = $8, updated_by = $9,
			attempts = 0, next_sync_at = CASE WHEN kind <> 'feed' AND EXISTS (SELECT 1 FROM security_block_targets t WHERE t.firewall_id = security_firewalls.id
				AND t.state NOT IN ('removed', 'abandoned')) THEN $8 ELSE next_sync_at END
			WHERE id = $1`, old.ID, in.Name, in.Enabled, in.Config, sealed, setAt, email, now, nullID(a.UserID))
		if old.Enabled && !in.Enabled {
			b.Queue(`UPDATE security_block_targets SET state = CASE WHEN state = 'foreign' THEN 'removed' ELSE 'removing' END, changed_at = $2, failure_notified_at = NULL
				WHERE firewall_id = $1 AND state IN ('pending', 'applied', 'foreign')`, old.ID, now)
		}
		audit(b, orgID, a, "security.firewall.update", "security_firewall", old.ID, details)
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.Firewall(ctx, orgID, id)
}

// DeleteFirewall forgets a firewall. With addresses still there it needs force: openlog can then no longer take them out, and a person has to.
// It returns those addresses.
func (s *Store) DeleteFirewall(ctx context.Context, orgID, id string, force bool, a Actor) ([]string, error) {
	left := []string{}
	var gone *Firewall
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockBlocks(ctx, tx, orgID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM security_firewalls WHERE org_id = $1 AND id::text = $2 FOR UPDATE`, orgID, id); err != nil {
			return err
		}
		f, err := s.scanFirewall(tx.QueryRow(ctx, firewallSelect+` WHERE f.org_id = $1 AND f.id::text = $2`, orgID, id))
		if err != nil {
			return err
		}
		gone = f
		rows, err := tx.Query(ctx, `SELECT DISTINCT b.address FROM security_block_targets t JOIN security_blocks b ON b.id = t.block_id
			WHERE t.firewall_id = $1 AND t.state IN ('pending', 'applied', 'removing') ORDER BY 1`, f.ID)
		if err != nil {
			return err
		}
		if left, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		if len(left) > 0 && !force {
			return ErrFirewallInUse
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_block_targets SET state = CASE WHEN state = 'foreign' THEN 'removed' ELSE 'abandoned' END, changed_at = $2
			WHERE firewall_id = $1 AND state NOT IN ('removed', 'abandoned')`, f.ID, s.clock())
		b.Queue(`DELETE FROM security_firewalls WHERE id = $1`, f.ID)
		d := f.auditDetails()
		d["left_behind"] = left
		audit(b, orgID, a, "security.firewall.delete", "security_firewall", f.ID, d)
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	if left == nil {
		left = []string{}
	}
	return left, s.firewallState(ctx, gone, "")
}

// SetFeedToken gives a list a new address, which makes the old one useless; hash nil revokes it.
func (s *Store) SetFeedToken(ctx context.Context, orgID, id string, hash []byte, a Actor) (*Firewall, error) {
	now := s.clock()
	action, setAt := "security.firewall.token.create", &now
	if hash == nil {
		action, setAt = "security.firewall.token.revoke", nil
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE security_firewalls SET token_hash = $3, token_set_at = $4, updated_at = $5, updated_by = $6
			WHERE org_id = $1 AND id::text = $2 AND kind = 'feed'`, orgID, id, hash, setAt, now, nullID(a.UserID))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, action, "security_firewall", id, nil)
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.Firewall(ctx, orgID, id)
}

// Protected returns the addresses and ranges that are never blocked.
func (s *Store) Protected(ctx context.Context, orgID string) ([]string, error) {
	out := []string{}
	err := s.pool.QueryRow(ctx, `SELECT protected FROM security_block_settings WHERE org_id = $1`, orgID).Scan(&out)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return out, err
}

// SetProtected replaces the list. A block of an address that is now protected ends at once.
func (s *Store) SetProtected(ctx context.Context, orgID string, list []string, a Actor) ([]string, error) {
	ranges, err := firewall.ParseProtected(list)
	if err != nil {
		return nil, invalid("protected", "%s", err)
	}
	stored := make([]string, len(ranges))
	for i, p := range ranges {
		stored[i] = p.String()
		if p.IsSingleIP() {
			stored[i] = p.Addr().String()
		}
	}
	slices.Sort(stored)
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockBlocks(ctx, tx, orgID); err != nil {
			return err
		}
		active, err := activeBlocks(ctx, tx, orgID)
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_block_settings SET protected = $2, updated_by = $3, updated_at = $4 WHERE org_id = $1`, orgID, stored, nullID(a.UserID), s.clock())
		audit(b, orgID, a, "security.block.protected.update", "security_block_settings", "", map[string]any{"protected": stored})
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		for i := range active {
			if x, ok := firewall.Canonical(active[i].Address); ok && firewall.Contains(ranges, x) {
				if err := s.endBlock(ctx, tx, &active[i], BlockProtected, a); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return stored, err
}

// RotateFirewallSecrets encrypts the stored keys with the current one (openlog-alert rotate-secrets).
func (s *Store) RotateFirewallSecrets(ctx context.Context, check bool) (rotated, failed, pending int, err error) {
	rows, err := s.pool.Query(ctx, firewallSelect+` WHERE f.secret <> '' ORDER BY f.id`)
	if err != nil {
		return 0, 0, 0, err
	}
	var due []*Firewall
	for rows.Next() {
		f, err := s.scanFirewall(rows)
		if err != nil {
			rows.Close()
			return 0, 0, 0, err
		}
		if s.keys.NeedsRotation(f.sealed) {
			due = append(due, f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil || check {
		return 0, 0, len(due), err
	}
	for _, f := range due {
		if _, err := s.firewallKey(ctx, f); err != nil {
			failed++
			continue
		}
		rotated++
	}
	return rotated, failed, 0, nil
}

// firewallKey decrypts the key and moves it to the current encryption key.
func (s *Store) firewallKey(ctx context.Context, f *Firewall) (string, error) {
	key, err := s.keys.Decrypt(f.sealed, f.aad())
	if err != nil {
		return "", errors.New("the stored API key cannot be decrypted (OPENLOG_SECRETS_KEY was changed): enter it again")
	}
	if s.keys.NeedsRotation(f.sealed) {
		sealed, _, err := s.keys.Encrypt(key, f.aad())
		if err != nil {
			return "", err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE security_firewalls SET secret = $3 WHERE id = $1 AND secret = $2`, f.ID, f.sealed, sealed); err != nil {
			return "", err
		}
		f.sealed = sealed
	}
	return string(key), nil
}
