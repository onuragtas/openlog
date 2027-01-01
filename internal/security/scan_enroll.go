package security

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// How a scanner gets its key (docs/contracts/scanner.md §9, D-170). An administrator creates a code in the console and gives it to the
// scanner's machine, and the scanner exchanges it for an API key of its own. The key goes from openlog to the scanner and nowhere else:
// no person sees it, and it stands in no command line, file of the installation or log.

const (
	// ScannerCodeTTL is how long a code can be used: long enough to open a terminal on another machine, not to stay in a chat.
	ScannerCodeTTL = 30 * time.Minute
	// ScannerCodePrefix begins a code, so that it is recognized when it ends up somewhere.
	ScannerCodePrefix = "ole_"
	// scannerCodesKept is how long a used code is remembered, to tell who uses it again what happened.
	scannerCodesKept = 30 * 24 * time.Hour
	// maxEnrolledScanners bounds what codes can create.
	maxEnrolledScanners = 20
)

var scannerCode = regexp.MustCompile(`^` + ScannerCodePrefix + `[0-9a-f]{48}$`)

// Why a code is refused. The texts say what to do, because the scanner prints them on the terminal of whoever ran the command.
var (
	ErrCodeUnknown = errors.New("this code is not known: it was copied incompletely, or a newer code replaced it. " + newCode)
	ErrCodeExpired = errors.New("this code is too old; a code works for 30 minutes. " + newCode)
	ErrCodeCreator = errors.New("whoever created this code is no longer an administrator of the organization. " + newCode)
	ErrCodeLimit   = fmt.Errorf("the organization already has %d scanners. Remove one that is no longer used under Security > Scanner", maxEnrolledScanners)
)

const newCode = "Create a new one in the console under Security > Scanner"

// CodeUsedError says that a code has done its work.
type CodeUsedError struct {
	Instance string
	At       time.Time
}

func (e *CodeUsedError) Error() string {
	return fmt.Sprintf("this code was already used by the scanner %q at %s; a code works once. %s. If that scanner is not yours or its data is lost, remove it there",
		e.Instance, e.At.UTC().Format("2006-01-02 15:04 UTC"), newCode)
}

// ScannerEnrollment is a code that waits for its scanner. The code itself is not stored.
type ScannerEnrollment struct {
	ID        string
	Email     string
	ExpiresAt time.Time
}

func codeHash(code string) []byte {
	h := sha256.Sum256([]byte(code))
	return h[:]
}

// CreateScannerCode stores a code made by the caller. It takes the place of an unused one: only the code shown last works.
func (s *Store) CreateScannerCode(ctx context.Context, orgID, code string, a Actor) (*ScannerEnrollment, error) {
	if !scannerCode.MatchString(code) {
		return nil, errors.New("not a scanner code")
	}
	now := s.clock()
	x := ScannerEnrollment{Email: a.Email, ExpiresAt: now.Add(ScannerCodeTTL)}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM security_scanner_enrollments WHERE org_id = $1 AND (used_at IS NULL OR (used_at < $2 AND NOT EXISTS
			(SELECT 1 FROM api_keys k WHERE k.id = api_key_id AND k.revoked_at IS NULL)))`, orgID, now.Add(-scannerCodesKept)); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO security_scanner_enrollments (org_id, code_hash, created_by, created_email, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`, orgID, codeHash(code), nullID(a.UserID), a.Email, now, x.ExpiresAt).Scan(&x.ID); err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.scanner.code.create", "security_scanner", x.ID, map[string]any{"expires_at": x.ExpiresAt})
		return tx.SendBatch(ctx, b).Close()
	})
	return &x, err
}

// ScannerAllowed reports whether the operator lets this organization scan. It matters only in an installation that is open to others.
func (s *Store) ScannerAllowed(ctx context.Context, orgID string) (ok bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM org_saas_state WHERE org_id = $1 AND scanner_allowed)`, orgID).Scan(&ok)
	return ok, err
}

// ScannerCodeAllowed is ScannerAllowed for the organization of a code.
func (s *Store) ScannerCodeAllowed(ctx context.Context, code string) (ok bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_scanner_enrollments e JOIN org_saas_state st ON st.org_id = e.org_id AND st.scanner_allowed
		WHERE e.code_hash = $1)`, codeHash(code)).Scan(&ok)
	return ok, err
}

// PendingScannerCode returns the code that can still be used, nil when there is none.
func (s *Store) PendingScannerCode(ctx context.Context, orgID string) (*ScannerEnrollment, error) {
	var x ScannerEnrollment
	err := s.pool.QueryRow(ctx, `SELECT id::text, created_email, expires_at FROM security_scanner_enrollments WHERE org_id = $1 AND used_at IS NULL AND expires_at > $2
		ORDER BY created_at DESC LIMIT 1`, orgID, s.clock()).Scan(&x.ID, &x.Email, &x.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &x, err
}

// DeleteScannerCode makes an unused code worthless before its time.
func (s *Store) DeleteScannerCode(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM security_scanner_enrollments WHERE org_id = $1 AND id::text = $2 AND used_at IS NULL`, orgID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.scanner.code.delete", "security_scanner", id, nil)
		return tx.SendBatch(ctx, b).Close()
	})
}

// ScannerKey is the API key a code is exchanged for: what is stored of it, not the key.
type ScannerKey struct {
	Prefix string
	Hash   []byte
}

// EnrolledScanner is the outcome of an exchange.
type EnrolledScanner struct {
	ID           string
	OrgID        string
	Organization string
	// Instance is the name the scanner has from now on. It may differ from the one it asked for.
	Instance string
	APIKeyID string
}

// EnrollScanner uses up a code and stores key as the new scanner's. All of it happens or nothing: of two requests with one code the
// second waits for the first and is then refused.
func (s *Store) EnrollScanner(ctx context.Context, code, instance, version string, key ScannerKey, ip string) (*EnrolledScanner, error) {
	if !scannerCode.MatchString(code) {
		return nil, ErrCodeUnknown
	}
	if instance = oneLine(instance, 90); instance == "" {
		instance = "scanner"
	}
	now := s.clock()
	var out EnrolledScanner
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var (
			creator, email, role string
			expires              time.Time
			used                 *time.Time
			usedBy               string
		)
		err := tx.QueryRow(ctx, `SELECT e.id::text, e.org_id::text, o.name, e.created_by::text, e.created_email, e.expires_at, e.used_at, e.instance,
			coalesce((SELECT m.role FROM memberships m WHERE m.org_id = e.org_id AND m.user_id = e.created_by), '')
			FROM security_scanner_enrollments e JOIN organizations o ON o.id = e.org_id AND o.deleted_at IS NULL WHERE e.code_hash = $1 FOR UPDATE OF e`, codeHash(code)).
			Scan(&out.ID, &out.OrgID, &out.Organization, &creator, &email, &expires, &used, &usedBy, &role)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return ErrCodeUnknown
		case err != nil:
			return err
		case used != nil:
			return &CodeUsedError{Instance: usedBy, At: *used}
		case !now.Before(expires):
			return ErrCodeExpired
		case role != "owner" && role != "admin":
			return ErrCodeCreator
		}
		if err := lockScanners(ctx, tx, out.OrgID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_scanner_enrollments e JOIN api_keys k ON k.id = e.api_key_id WHERE e.org_id = $1 AND k.revoked_at IS NULL`,
			out.OrgID).Scan(&n); err != nil {
			return err
		}
		if n >= maxEnrolledScanners {
			return ErrCodeLimit
		}
		if out.Instance, err = freeScannerName(ctx, tx, out.OrgID, instance, "", now); err != nil {
			return err
		}
		name := "Scanner " + out.Instance
		if err := tx.QueryRow(ctx, `INSERT INTO api_keys (org_id, name, key_prefix, key_hash, scope, role, created_by, created_at) VALUES ($1, $2, $3, $4, 'write', 'scanner', $5, $6)
			RETURNING id::text`, out.OrgID, name, key.Prefix, key.Hash, creator, now).Scan(&out.APIKeyID); err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_scanner_enrollments SET used_at = $2, api_key_id = $3, instance = $4 WHERE id = $1`, out.ID, now, out.APIKeyID, out.Instance)
		// The name may belong to a scanner whose key was revoked.
		b.Queue(`DELETE FROM security_scanners WHERE org_id = $1 AND instance = $2`, out.OrgID, out.Instance)
		// Listed from now on, so that the person at the console sees that it worked.
		b.Queue(`INSERT INTO security_scanners (id, org_id, instance, version, last_seen_at, api_key_id) VALUES ($1, $2, $3, $4, $5, $6)`,
			out.ID, out.OrgID, out.Instance, oneLine(version, 100), now, out.APIKeyID)
		audit(b, out.OrgID, Actor{APIKeyID: out.APIKeyID, APIKeyName: name, IP: ip}, "security.scanner.enroll", "security_scanner", out.ID,
			map[string]any{"instance": out.Instance, "code_created_by": email, "key_prefix": key.Prefix})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// lockScanners makes choosing a name and using it one step.
func lockScanners(ctx context.Context, tx pgx.Tx, orgID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('security_scanners/' || $1, 0))`, orgID)
	return err
}

// freeScannerName returns want, or want with a number when another scanner has that name. keyID "" is a scanner that is being enrolled:
// every scanner that works keeps its name. With a key it is one whose key a person created: only enrolled scanners are protected from
// it, because a container that is created again with such a key has always taken its old place.
func freeScannerName(ctx context.Context, tx pgx.Tx, orgID, want, keyID string, now time.Time) (string, error) {
	rows, err := tx.Query(ctx, `SELECT e.instance FROM security_scanner_enrollments e JOIN api_keys k ON k.id = e.api_key_id
			WHERE e.org_id = $1 AND k.revoked_at IS NULL AND k.id::text <> $2
		UNION SELECT s.instance FROM security_scanners s LEFT JOIN api_keys k ON k.id = s.api_key_id
			WHERE $2 = '' AND s.org_id = $1 AND (CASE WHEN k.id IS NULL THEN s.last_seen_at > $3 ELSE k.revoked_at IS NULL END)`, orgID, keyID, now.Add(-24*time.Hour))
	if err != nil {
		return "", err
	}
	taken, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	name := want
	for i := 2; slices.Contains(taken, name); i++ {
		name = want + "-" + strconv.Itoa(i)
	}
	return name, nil
}

// RemoveScanner takes a scanner out of the list and revokes its key, which ends whatever it is doing. It reports whether there was a key
// to revoke: an older version of openlog did not record which one a scanner uses.
func (s *Store) RemoveScanner(ctx context.Context, orgID, id string, a Actor) (revoked bool, err error) {
	now := s.clock()
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		revoked = false
		if err := lockScanners(ctx, tx, orgID); err != nil {
			return err
		}
		var instance, keyID string
		err := tx.QueryRow(ctx, `SELECT instance, coalesce(api_key_id::text, '') FROM security_scanners WHERE org_id = $1 AND id::text = $2 FOR UPDATE`, orgID, id).Scan(&instance, &keyID)
		if err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		if keyID != "" {
			var name, prefix string
			err := tx.QueryRow(ctx, `UPDATE api_keys SET revoked_at = $3, revoked_by = $4 WHERE org_id = $1 AND id = $2 AND role = 'scanner' AND revoked_at IS NULL
				RETURNING name, key_prefix`, orgID, keyID, now, nullID(a.UserID)).Scan(&name, &prefix)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if revoked = err == nil; revoked {
				audit(b, orgID, a, "api_key.revoke", "api_key", keyID, map[string]any{"name": name, "prefix": prefix})
			}
			// It cannot report any more, so nobody has to wait for its lease.
			b.Queue(`UPDATE security_scan_jobs SET cancel_reason = 'the scanner was removed', lease_until = $3 WHERE org_id = $1 AND api_key_id = $2 AND status = 'running'`,
				orgID, keyID, now)
			b.Queue(`DELETE FROM security_scanners WHERE org_id = $1 AND api_key_id = $2`, orgID, keyID)
		}
		b.Queue(`DELETE FROM security_scanners WHERE org_id = $1 AND id = $2`, orgID, id)
		audit(b, orgID, a, "security.scanner.remove", "security_scanner", id, map[string]any{"instance": instance, "key_revoked": revoked})
		return tx.SendBatch(ctx, b).Close()
	})
	return revoked, err
}

// scannerEnvironment are the settings a scanner can have from its environment, as it reports them.
var scannerEnvironment = []string{"api_key", "scans", "nuclei_rate", "ct_url", "nuclei_templates_url", "github_api_url", "github_token"}

// normalizeEnvironment keeps what is known. The value of a secret is never kept, even if a scanner sent it.
func normalizeEnvironment(in map[string]string) map[string]string {
	out := map[string]string{}
	for _, k := range scannerEnvironment {
		v, ok := in[k]
		if !ok {
			continue
		}
		if k == "api_key" || k == "github_token" {
			v = ""
		}
		out[k] = strings.TrimSpace(oneLine(v, 300))
	}
	return out
}
