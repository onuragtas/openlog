package security

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert/secrets"
)

// What a scanner is told from the console (docs/contracts/scanner.md §2, D-170). Its environment wins; that is decided by the scanner,
// which reports what it has from there.

// Defaults of the scanner (docs/contracts/config.md "openlog-scanner").
const (
	DefaultNucleiRate   = 30
	DefaultCTURL        = "https://crt.sh"
	DefaultGitHubAPIURL = "https://api.github.com"
)

// ScanNames are the scans that can be switched off.
var ScanNames = []string{"openvas", "nuclei", "domain", "trivy", "github", "discovery"}

// ErrNoSecretsKey says that a token cannot be stored.
var ErrNoSecretsKey = errors.New("a token can only be stored encrypted: set OPENLOG_SECRETS_KEY first (openssl rand -base64 32), or give the token to the scanner as OPENLOG_SCANNER_GITHUB_TOKEN")

// ScannerConfig are the settings of an organization's scanners.
type ScannerConfig struct {
	NucleiRate int // 0 = the default
	// NucleiUpdates: the scanner fetches newer templates by itself.
	NucleiUpdates bool
	DisabledScans []string
	CTURL         string // "" = the default, "off" = none
	GitHubAPIURL  string // "" = the default

	TokenSet   bool
	TokenSetAt *time.Time
	TokenEmail string
	// TokenUnreadable: it was encrypted with a key that openlog no longer has.
	TokenUnreadable bool
	// Revision changes with every change.
	Revision int64

	sealed string
}

// GitHubURL is where the token is for.
func (x *ScannerConfig) GitHubURL() string { return orDefault(x.GitHubAPIURL, DefaultGitHubAPIURL) }

// SetKeys sets the keys that secrets are stored with. Without them no token can be stored.
func (s *Store) SetKeys(k *secrets.Keyring) { s.keys = k }

// SecretsConfigured reports whether a token can be stored.
func (s *Store) SecretsConfigured() bool { return s.keys.Configured() }

// tokenAAD binds a stored token to its organization and to the address it is for: with another address it does not decrypt.
func tokenAAD(orgID, githubURL string) string {
	return orgID + "/security_scan_options.github_token/" + githubURL
}

const scannerConfigSelect = `SELECT coalesce(nuclei_rate, 0), disabled_scans, ct_url, github_api_url, github_token, github_token_set_at, github_token_email, revision, nuclei_updates
	FROM security_scan_options WHERE org_id = $1`

func (s *Store) readScannerConfig(orgID string, row pgx.Row) (*ScannerConfig, error) {
	x := &ScannerConfig{DisabledScans: []string{}, NucleiUpdates: true}
	err := row.Scan(&x.NucleiRate, &x.DisabledScans, &x.CTURL, &x.GitHubAPIURL, &x.sealed, &x.TokenSetAt, &x.TokenEmail, &x.Revision, &x.NucleiUpdates)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if x.TokenSet = x.sealed != ""; x.TokenSet {
		_, err := s.openToken(orgID, x)
		x.TokenUnreadable = err != nil
	}
	return x, nil
}

func (s *Store) openToken(orgID string, x *ScannerConfig) (string, error) {
	b, err := s.keys.Decrypt(x.sealed, tokenAAD(orgID, x.GitHubURL()))
	return string(b), err
}

// ScannerConfig returns the settings, without the token.
func (s *Store) ScannerConfig(ctx context.Context, orgID string) (*ScannerConfig, error) {
	return s.readScannerConfig(orgID, s.pool.QueryRow(ctx, scannerConfigSelect, orgID))
}

var githubToken = regexp.MustCompile(`^[A-Za-z0-9_.-]{20,255}$`)

func cleanScannerURL(field, v, def string) (string, error) {
	v = strings.TrimRight(strings.TrimSpace(v), "/")
	if v == "" || v == def {
		return "", nil
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || len(v) > 300 || v != oneLine(v, 300) {
		return "", invalid(field, "must be an https address without credentials, query or fragment")
	}
	return v, nil
}

func (x *ScannerConfig) normalize() error {
	if x.NucleiRate < 0 || x.NucleiRate > 500 {
		return invalid("nuclei_rate", "must be between 1 and 500")
	}
	x.DisabledScans = slices.Clone(x.DisabledScans)
	slices.Sort(x.DisabledScans)
	x.DisabledScans = slices.Compact(x.DisabledScans)
	for _, v := range x.DisabledScans {
		if !slices.Contains(ScanNames, v) {
			return invalid("disabled_scans", "unknown scan %q", v)
		}
	}
	if x.DisabledScans == nil {
		x.DisabledScans = []string{}
	}
	var err error
	if x.CTURL = strings.TrimSpace(x.CTURL); x.CTURL != "off" {
		if x.CTURL, err = cleanScannerURL("ct_url", x.CTURL, DefaultCTURL); err != nil {
			return err
		}
	}
	x.GitHubAPIURL, err = cleanScannerURL("github_api_url", x.GitHubAPIURL, DefaultGitHubAPIURL)
	return err
}

// UpdateScannerConfig replaces the settings. token: nil keeps the stored one, "" removes it. A token is for one address: when that
// changes the token has to be entered again, or whoever may change settings could have it sent to a machine of their own.
func (s *Store) UpdateScannerConfig(ctx context.Context, orgID string, in ScannerConfig, token *string, a Actor) (*ScannerConfig, error) {
	if err := in.normalize(); err != nil {
		return nil, err
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO security_scan_options (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		old, err := s.readScannerConfig(orgID, tx.QueryRow(ctx, scannerConfigSelect+` FOR UPDATE`, orgID))
		if err != nil {
			return err
		}
		sealed, setAt, email, change := old.sealed, old.TokenSetAt, old.TokenEmail, "unchanged"
		switch {
		case token == nil && old.TokenSet && in.GitHubURL() != old.GitHubURL():
			return invalid("github_token", "the stored token is for %s only. Enter the token for the new address, or remove it", old.GitHubURL())
		case token == nil:
		case *token == "":
			if sealed, setAt, email = "", nil, ""; old.TokenSet {
				change = "removed"
			}
		case !githubToken.MatchString(*token):
			return invalid("github_token", "this is not a GitHub token")
		case !s.keys.Configured():
			return ErrNoSecretsKey
		default:
			if sealed, _, err = s.keys.Encrypt([]byte(*token), tokenAAD(orgID, in.GitHubURL())); err != nil {
				return err
			}
			setAt, email, change = &now, a.Email, "set"
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_scan_options SET nuclei_rate = nullif($2, 0), disabled_scans = $3, ct_url = $4, github_api_url = $5, github_token = $6, github_token_set_at = $7,
			github_token_email = $8, revision = revision + 1, updated_by = $9, updated_at = $10, nuclei_updates = $11 WHERE org_id = $1`, orgID, in.NucleiRate, in.DisabledScans, in.CTURL,
			in.GitHubAPIURL, sealed, setAt, email, nullID(a.UserID), now, in.NucleiUpdates)
		for _, scan := range in.DisabledScans {
			if slices.Contains(old.DisabledScans, scan) {
				continue
			}
			// As when scanning is switched off: its runs are not expected any more, and one that runs stops.
			b.Queue(`UPDATE security_scan_scopes SET next_due_at = NULL WHERE org_id = $1 AND scanner = $2`, orgID, ScannerName(scan))
			b.Queue(`UPDATE security_scan_jobs SET cancel_reason = 'this scan was switched off' WHERE org_id = $1 AND scan = $2 AND status = 'running' AND cancel_reason = ''`, orgID, scan)
		}
		audit(b, orgID, a, "security.scanner.options.update", "security_scanner", "", map[string]any{"nuclei_rate": in.NucleiRate, "nuclei_updates": in.NucleiUpdates, "disabled_scans": in.DisabledScans,
			"ct_url": in.CTURL, "github_api_url": in.GitHubAPIURL, "github_token": change})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.ScannerConfig(ctx, orgID)
}

// Why an organization's token is not handed to a scanner.
const (
	TokenNotEnrolled = "not_enrolled"
	TokenUnreadable  = "unreadable"
)

// HandedConfig is what one scanner gets.
type HandedConfig struct {
	ScannerConfig
	Instance string
	Token    string
	Withheld string // why there is no token although one is stored
}

// HandScannerConfig returns the settings with the token, if apiKeyID belongs to a scanner of this organization that was enrolled. A key
// that a person created and may have put elsewhere gets everything but the token.
func (s *Store) HandScannerConfig(ctx context.Context, orgID, apiKeyID string) (*HandedConfig, error) {
	x, err := s.ScannerConfig(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := &HandedConfig{ScannerConfig: *x}
	enrolled := true
	err = s.pool.QueryRow(ctx, `SELECT e.instance FROM security_scanner_enrollments e JOIN api_keys k ON k.id = e.api_key_id AND k.revoked_at IS NULL
		WHERE e.org_id = $1 AND e.api_key_id = $2`, orgID, nullID(apiKeyID)).Scan(&out.Instance)
	if errors.Is(err, pgx.ErrNoRows) {
		enrolled = false
	} else if err != nil {
		return nil, err
	}
	switch {
	case !x.TokenSet:
	case !enrolled:
		out.Withheld = TokenNotEnrolled
	default:
		if out.Token, err = s.openToken(orgID, x); err != nil {
			out.Withheld = TokenUnreadable
		} else if s.keys.NeedsRotation(x.sealed) {
			// Like alert channels, a secret moves to the current key when it is used.
			if sealed, _, err := s.keys.Encrypt([]byte(out.Token), tokenAAD(orgID, x.GitHubURL())); err == nil {
				if _, err := s.pool.Exec(ctx, `UPDATE security_scan_options SET github_token = $3 WHERE org_id = $1 AND github_token = $2`, orgID, x.sealed, sealed); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

// RevisionName is the revision as it is sent.
func (x *ScannerConfig) RevisionName() string { return strconv.FormatInt(x.Revision+1, 10) }
