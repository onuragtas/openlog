package security

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

// Settings of D-185. They are in the same row as the others and are read and written here, so that a request of an older console, which does not
// know them, leaves them as they are (internal/api/security.go).

const maxDecoyUsers = 20

// decoyUser is what useradd takes as a name, and a little more: the account does not exist, and some systems allow capital letters and dots.
var decoyUser = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{2,63}$`)

// commonUsers are names that every scanner on the internet tries, so that an attempt says nothing.
var commonUsers = []string{"root", "admin", "administrator", "user", "test", "guest", "ubuntu", "debian", "centos", "ec2-user", "pi", "git", "oracle", "postgres", "mysql",
	"ftp", "ftpuser", "www", "www-data", "nginx", "apache", "jenkins", "deploy", "backup", "support", "operator", "nagios", "hadoop", "tomcat", "minecraft", "steam", "docker"}

func (x *Settings) normalizeOptions() error {
	users := []string{}
	for _, u := range x.DecoyUsers {
		if u = strings.TrimSpace(u); u == "" || slices.Contains(users, u) {
			continue
		}
		if !decoyUser.MatchString(u) {
			return invalid("decoy_users", "%q is no account name: 3 to 64 letters, digits, dots, dashes and underscores, and a letter first", oneLine(u, 80))
		}
		if slices.Contains(commonUsers, strings.ToLower(u)) {
			return invalid("decoy_users", "%q is tried by every scanner on the internet; choose a name that nobody would guess", u)
		}
		users = append(users, u)
	}
	if len(users) > maxDecoyUsers {
		return invalid("decoy_users", "at most %d", maxDecoyUsers)
	}
	x.DecoyUsers = users
	if x.LogKeepDays == 0 {
		x.LogKeepDays = DefaultLogKeepDays
	}
	if x.LogKeepDays < MinLogKeepDays || x.LogKeepDays > MaxLogKeepDays {
		return invalid("log_keep_days", "must be between %d and %d", MinLogKeepDays, MaxLogKeepDays)
	}
	if x.Language != "" && x.Language != notify.LangEN && x.Language != notify.LangTR {
		return invalid("language", "must be en, tr or empty for the language of the organization")
	}
	return nil
}

func (x *Settings) queueOptions(b *pgx.Batch, orgID string) {
	b.Queue(`UPDATE security_settings SET decoy_users = $2, digest_daily = $3, language = $4, log_keep_days = $5 WHERE org_id = $1`, orgID, x.DecoyUsers, x.DigestDaily, x.Language,
		x.LogKeepDays)
}

func (s *Store) loadOptions(ctx context.Context, orgID string, x *Settings) error {
	err := s.pool.QueryRow(ctx, `SELECT decoy_users, digest_daily, language, log_keep_days FROM security_settings WHERE org_id = $1`, orgID).
		Scan(&x.DecoyUsers, &x.DigestDaily, &x.Language, &x.LogKeepDays)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// decoyUsers returns the names of the organization's decoy SSH accounts.
func (s *Store) decoyUsers(ctx context.Context, orgID string) ([]string, error) {
	x := DefaultSettings()
	err := s.loadOptions(ctx, orgID, x)
	return x.DecoyUsers, err
}
