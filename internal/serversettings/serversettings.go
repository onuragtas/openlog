// Package serversettings holds the settings of the installation that an operator changes in the console (D-168): the heartbeat to an
// outside service, who is told when openlog itself has a problem, the scheduled backups and when openlog-updater works.
//
// They belong to the installation, not to an organization. A value in the environment wins; the console then shows it as fixed. The
// services read the document when they need it, so a change applies without a restart.
//
// What openlog needs before it can read a database, or what the containers are created with (passwords, OPENLOG_SECRETS_KEY, ports,
// memory limits), is not here and stays in .env.
package serversettings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
)

// Defaults of the scheduled backup.
const (
	DefaultBackupAt       = "02:30"
	DefaultBackupKeepDays = 7
)

// Where a value comes from.
const (
	SourceDefault     = "default"
	SourceConsole     = "console"
	SourceEnvironment = "environment"
)

// Stored is the document in installation_settings. Nil and "" mean "not set". Secrets are ciphertexts.
type Stored struct {
	HeartbeatURL     string   `json:"heartbeat_url,omitempty"`  // encrypted
	HeartbeatHost    string   `json:"heartbeat_host,omitempty"` // what the console shows of it
	NoticeOrgID      string   `json:"notice_org_id,omitempty"`
	NoticeChannelIDs []string `json:"notice_channel_ids,omitempty"`

	// SignupClosed closes sign-up on a server whose environment opened it (OPENLOG_SIGNUP_ENABLED=true). There is no stored "open": the
	// console cannot open what the environment did not (auth.Service.SetSignupGate).
	SignupClosed bool `json:"signup_closed,omitempty"`

	BackupEnabled  *bool     `json:"backup_enabled,omitempty"`
	BackupAt       string    `json:"backup_at,omitempty"`
	BackupKeepDays *int      `json:"backup_keep_days,omitempty"`
	BackupS3       *StoredS3 `json:"backup_s3,omitempty"`
	// BackupRecipients are public keys; the private ones are never on the server.
	BackupRecipients   []string `json:"backup_recipients,omitempty"`
	BackupRestoreTest  *bool    `json:"backup_restore_test,omitempty"`
	BackupSecurityLogs *bool    `json:"backup_security_logs,omitempty"`

	UpdaterInterval          string  `json:"updater_interval,omitempty"`
	UpdaterMaintenanceWindow *string `json:"updater_maintenance_window,omitempty"`
}

// StoredS3 is the S3 target set in the console.
type StoredS3 struct {
	URL             string `json:"url"`
	Region          string `json:"region,omitempty"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"` // encrypted
}

const aadHeartbeat = "installation/heartbeat_url"

// aadS3 binds the secret key to the address it was entered for: a changed address cannot receive a signature made with it.
func aadS3(u string) string { return "installation/backup_s3/" + u }

// SetHeartbeatURL encrypts and stores an address; "" removes it.
func (s *Stored) SetHeartbeatURL(kr *secrets.Keyring, raw string) error {
	if raw == "" {
		s.HeartbeatURL, s.HeartbeatHost = "", ""
		return nil
	}
	if err := config.ValidateHeartbeatURL(raw); err != nil {
		return err
	}
	enc, _, err := kr.Encrypt([]byte(raw), aadHeartbeat)
	if err != nil {
		return err
	}
	s.HeartbeatURL, s.HeartbeatHost = enc, hostOf(raw)
	return nil
}

// ErrSecretRequired: the address of the S3 target changed, so the stored secret key no longer applies.
var ErrSecretRequired = errors.New("enter the secret key again: the address changed")

// SetBackupS3 stores a target. An empty secret keeps the stored one, which is only possible for the same address and access key.
func (s *Stored) SetBackupS3(kr *secrets.Keyring, t config.BackupS3) error {
	if t.URL == "" {
		s.BackupS3 = nil
		return nil
	}
	next := &StoredS3{URL: t.URL, Region: t.Region, AccessKeyID: t.AccessKeyID}
	old := s.BackupS3
	switch {
	case t.AccessKeyID == "":
	case t.SecretAccessKey != "":
		enc, _, err := kr.Encrypt([]byte(t.SecretAccessKey), aadS3(t.URL))
		if err != nil {
			return err
		}
		next.SecretAccessKey = enc
	case old != nil && old.SecretAccessKey != "" && old.URL == t.URL && old.AccessKeyID == t.AccessKeyID:
		next.SecretAccessKey = old.SecretAccessKey
		t.SecretAccessKey = "stored" // for the validation below
	case old != nil && old.SecretAccessKey != "":
		return ErrSecretRequired
	}
	if err := config.ValidateBackupS3(t); err != nil {
		return err
	}
	s.BackupS3 = next
	return nil
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

// Heartbeat is the address to request, "" when none is set.
type Heartbeat struct {
	URL    string
	Host   string
	Source string
	// Err says why a stored address cannot be used (the key changed).
	Err error
}

// Backup is what the scheduled backup runs with.
type Backup struct {
	Enabled  bool
	At       string
	KeepDays int
	S3       config.BackupS3 // URL "" = no copy outside the server
	S3Err    error           // the stored secret key cannot be decrypted
	// Recipients are the public keys to encrypt for; empty = not encrypted.
	Recipients []string
	// RestoreTest restores a backup once a week to see whether that works.
	RestoreTest bool
	// SecurityLogs copies the security-relevant logs to S3 as well.
	SecurityLogs bool

	EnabledSource, AtSource, KeepDaysSource, S3Source       string
	RecipientsSource, RestoreTestSource, SecurityLogsSource string
}

// HeartbeatOf resolves the heartbeat: environment, then console.
func HeartbeatOf(env config.Server, s Stored, kr *secrets.Keyring) Heartbeat {
	if env.HeartbeatURL != "" {
		return Heartbeat{URL: env.HeartbeatURL, Host: hostOf(env.HeartbeatURL), Source: SourceEnvironment}
	}
	if s.HeartbeatURL == "" {
		return Heartbeat{Source: SourceDefault}
	}
	h := Heartbeat{Host: s.HeartbeatHost, Source: SourceConsole}
	b, err := kr.Decrypt(s.HeartbeatURL, aadHeartbeat)
	if err != nil {
		h.Err = err
		return h
	}
	h.URL = string(b)
	return h
}

// BackupOf resolves the backup settings: environment, console, default.
func BackupOf(env config.Backup, s Stored, kr *secrets.Keyring) Backup {
	b := Backup{Enabled: true, At: DefaultBackupAt, KeepDays: DefaultBackupKeepDays,
		EnabledSource: SourceDefault, AtSource: SourceDefault, KeepDaysSource: SourceDefault, S3Source: SourceDefault,
		RecipientsSource: SourceDefault, RestoreTest: true}
	if len(env.Recipients) > 0 {
		b.Recipients, b.RecipientsSource = env.Recipients, SourceEnvironment
	} else if len(s.BackupRecipients) > 0 {
		b.Recipients, b.RecipientsSource = s.BackupRecipients, SourceConsole
	}
	pick := func(dst *bool, env, console *bool) string {
		switch {
		case env != nil:
			*dst = *env
			return SourceEnvironment
		case console != nil:
			*dst = *console
			return SourceConsole
		}
		return SourceDefault
	}
	b.RestoreTestSource = pick(&b.RestoreTest, env.RestoreTest, s.BackupRestoreTest)
	b.SecurityLogsSource = pick(&b.SecurityLogs, env.SecurityLogs, s.BackupSecurityLogs)
	switch {
	case env.Enabled != nil:
		b.Enabled, b.EnabledSource = *env.Enabled, SourceEnvironment
	case s.BackupEnabled != nil:
		b.Enabled, b.EnabledSource = *s.BackupEnabled, SourceConsole
	}
	switch {
	case env.At != "":
		b.At, b.AtSource = env.At, SourceEnvironment
	case s.BackupAt != "":
		b.At, b.AtSource = s.BackupAt, SourceConsole
	}
	switch {
	case env.KeepDays != nil:
		b.KeepDays, b.KeepDaysSource = *env.KeepDays, SourceEnvironment
	case s.BackupKeepDays != nil:
		b.KeepDays, b.KeepDaysSource = *s.BackupKeepDays, SourceConsole
	}
	switch {
	case env.S3.URL != "":
		b.S3, b.S3Source = env.S3, SourceEnvironment
	case s.BackupS3 != nil:
		t := s.BackupS3
		b.S3, b.S3Source = config.BackupS3{URL: t.URL, Region: t.Region, AccessKeyID: t.AccessKeyID}, SourceConsole
		if t.SecretAccessKey != "" {
			plain, err := kr.Decrypt(t.SecretAccessKey, aadS3(t.URL))
			if err != nil {
				b.S3Err = err
			}
			b.S3.SecretAccessKey = string(plain)
		}
	}
	return b
}

// Actor is who changed the settings.
type Actor struct {
	OrgID  string
	UserID string
	Email  string
	IP     string
	// Superadmin: the permission came from OPENLOG_SUPERADMIN_EMAILS.
	Superadmin bool
	// Device and Elevated are those of auth.Actor.
	Device   string
	Elevated bool
}

// PGStore reads and writes installation_settings.
type PGStore struct{ Pool *pgxpool.Pool }

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func get(ctx context.Context, q querier, suffix string) (Stored, error) {
	var s Stored
	var raw []byte
	err := q.QueryRow(ctx, "SELECT settings FROM installation_settings"+suffix).Scan(&raw)
	var pe *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pe) && pe.Code == "42P01") { // no table: migration 0123 has not run yet
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

// Get returns the stored settings (the zero value when nobody has set any).
func (p PGStore) Get(ctx context.Context) (Stored, error) { return get(ctx, p.Pool, "") }

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

func uuidOrNull(id string) any {
	if uuidRe.MatchString(id) {
		return id
	}
	return nil
}

// Update changes the settings with fn and writes the audit entry in the same transaction. changed names the settings in the entry; fn
// must put no secret into it.
func (p PGStore) Update(ctx context.Context, a Actor, fn func(s *Stored) (changed map[string]any, err error)) (Stored, error) {
	var out Stored
	err := pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO installation_settings (id) VALUES (true) ON CONFLICT (id) DO NOTHING"); err != nil {
			return err
		}
		s, err := get(ctx, tx, " FOR UPDATE")
		if err != nil {
			return err
		}
		changed, err := fn(&s)
		if err != nil {
			return err
		}
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE installation_settings SET settings = $1::jsonb, updated_by = $2::uuid, updated_by_email = $3,
			updated_at = now()`, string(b), uuidOrNull(a.UserID), a.Email); err != nil {
			return err
		}
		if a.Superadmin {
			changed["superadmin"] = true
		}
		details, err := json.Marshal(auth.WithDevice(changed, a.Device, a.Elevated))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_log (org_id, actor_user_id, actor_email, action, target_type, target_id, details, ip)
			VALUES ($1::uuid, $2::uuid, $3, 'installation_settings.update', 'installation', 'settings', $4::jsonb, $5)`,
			uuidOrNull(a.OrgID), uuidOrNull(a.UserID), a.Email, string(details), a.IP); err != nil {
			return err
		}
		out = s
		return nil
	})
	return out, err
}

// RotateSecrets re-encrypts what was encrypted with a previous OPENLOG_SECRETS_KEY (openlog-alert rotate-secrets).
func (p PGStore) RotateSecrets(ctx context.Context, kr *secrets.Keyring, check bool) (rotated, failed, pending int, err error) {
	err = pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
		s, err := get(ctx, tx, " FOR UPDATE")
		if err != nil {
			return err
		}
		one := func(v *string, aad string) error {
			if !kr.NeedsRotation(*v) {
				return nil
			}
			if check {
				pending++
				return nil
			}
			plain, err := kr.Decrypt(*v, aad)
			if err != nil {
				failed++
				return nil
			}
			enc, _, err := kr.Encrypt(plain, aad)
			if err != nil {
				return err
			}
			*v, rotated = enc, rotated+1
			return nil
		}
		if err := one(&s.HeartbeatURL, aadHeartbeat); err != nil {
			return err
		}
		if s.BackupS3 != nil {
			if err := one(&s.BackupS3.SecretAccessKey, aadS3(s.BackupS3.URL)); err != nil {
				return err
			}
		}
		if rotated == 0 {
			return nil
		}
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE installation_settings SET settings = $1::jsonb", string(b))
		return err
	})
	return rotated, failed, pending, err
}

// MinUpdaterInterval is the shortest time between two checks that can be set in the console.
const MinUpdaterInterval = 5 * time.Minute

// ValidateUpdaterInterval checks a check interval (a Go duration).
func ValidateUpdaterInterval(v string) error {
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil {
		return errors.New("must be a duration such as 1h or 30m")
	}
	if d < MinUpdaterInterval || d > 7*24*time.Hour {
		return fmt.Errorf("must be between %s and 168h", MinUpdaterInterval)
	}
	return nil
}
