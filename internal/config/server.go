package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	"filippo.io/age"
)

// Server holds the settings of the installation that the console can change too (internal/serversettings, D-168). A value set here
// wins over the console, so "not set" has to stay distinguishable from a default.
type Server struct {
	// HeartbeatURL is requested every minute while openlog works (OPENLOG_HEARTBEAT_URL). It is a secret: whoever has it can keep the
	// outside service quiet.
	HeartbeatURL string
	Backup       Backup
	// AuditRetentionDays deletes older audit log entries; 0 keeps them (OPENLOG_AUDIT_RETENTION_DAYS).
	AuditRetentionDays int
}

// Backup configures the scheduled PostgreSQL backups of openlog-updater. Nil and "" mean "not set".
type Backup struct {
	Enabled  *bool  // OPENLOG_BACKUP_ENABLED
	At       string // OPENLOG_BACKUP_AT, HH:MM UTC
	KeepDays *int   // OPENLOG_BACKUP_KEEP_DAYS
	// S3 is used as a whole when S3.URL is set (OPENLOG_BACKUP_S3_*).
	S3 BackupS3
	// Recipients are the public keys backups are encrypted for (OPENLOG_BACKUP_RECIPIENTS); empty = not set.
	Recipients []string
	// RestoreTest is the weekly restore test (OPENLOG_BACKUP_RESTORE_TEST).
	RestoreTest *bool
	// SecurityLogs copies the security-relevant logs to S3 (OPENLOG_BACKUP_SECURITY_LOGS).
	SecurityLogs *bool
}

// BackupS3 is the copy of each backup outside the server. Without an access key the AWS credential chain is used.
type BackupS3 struct {
	URL             string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
}

func loadServer(p *parser) Server {
	s := Server{
		HeartbeatURL:       p.str("OPENLOG_HEARTBEAT_URL", ""),
		AuditRetentionDays: int(p.int64("OPENLOG_AUDIT_RETENTION_DAYS", 0)),
		Backup: Backup{
			At:         p.str("OPENLOG_BACKUP_AT", ""),
			Recipients: SplitBackupRecipients(p.str("OPENLOG_BACKUP_RECIPIENTS", "")),
			S3: BackupS3{URL: p.str("OPENLOG_BACKUP_S3_URL", ""), Region: p.str("OPENLOG_BACKUP_S3_REGION", ""),
				AccessKeyID: p.str("OPENLOG_BACKUP_S3_ACCESS_KEY_ID", ""), SecretAccessKey: p.str("OPENLOG_BACKUP_S3_SECRET_ACCESS_KEY", "")},
		},
	}
	if _, ok := p.raw("OPENLOG_BACKUP_ENABLED"); ok {
		v := p.bool("OPENLOG_BACKUP_ENABLED", true)
		s.Backup.Enabled = &v
	}
	if _, ok := p.raw("OPENLOG_BACKUP_KEEP_DAYS"); ok {
		v := int(p.int64("OPENLOG_BACKUP_KEEP_DAYS", 7))
		s.Backup.KeepDays = &v
	}
	for name, dst := range map[string]**bool{"OPENLOG_BACKUP_RESTORE_TEST": &s.Backup.RestoreTest, "OPENLOG_BACKUP_SECURITY_LOGS": &s.Backup.SecurityLogs} {
		if _, ok := p.raw(name); ok {
			v := p.bool(name, false)
			*dst = &v
		}
	}
	return s
}

func (c Config) validateServer() []error {
	var errs []error
	s := c.Server
	if s.HeartbeatURL != "" {
		if err := ValidateHeartbeatURL(s.HeartbeatURL); err != nil {
			errs = append(errs, fmt.Errorf("OPENLOG_HEARTBEAT_URL: %w", err))
		}
	}
	if s.AuditRetentionDays < 0 {
		errs = append(errs, errors.New("OPENLOG_AUDIT_RETENTION_DAYS must be 0 (keep everything) or more"))
	}
	if s.Backup.At != "" {
		if err := ValidateBackupTime(s.Backup.At); err != nil {
			errs = append(errs, fmt.Errorf("OPENLOG_BACKUP_AT: %w", err))
		}
	}
	if s.Backup.KeepDays != nil {
		if err := ValidateBackupKeepDays(*s.Backup.KeepDays); err != nil {
			errs = append(errs, fmt.Errorf("OPENLOG_BACKUP_KEEP_DAYS: %w", err))
		}
	}
	if err := ValidateBackupRecipients(s.Backup.Recipients); err != nil {
		errs = append(errs, fmt.Errorf("OPENLOG_BACKUP_RECIPIENTS: %w", err))
	}
	if s.Backup.S3.URL != "" {
		if err := ValidateBackupS3(s.Backup.S3); err != nil {
			errs = append(errs, fmt.Errorf("OPENLOG_BACKUP_S3_*: %w", err))
		}
	}
	return errs
}

// ValidateHeartbeatURL checks a heartbeat address. The error never contains it.
func ValidateHeartbeatURL(raw string) error {
	u, err := url.Parse(raw)
	switch {
	case err != nil, u.Host == "", u.Hostname() == "":
		return errors.New("must be a complete address such as https://hc-ping.com/<id>")
	case u.Scheme != "https" && u.Scheme != "http":
		return errors.New("must start with https:// or http://")
	case u.User != nil:
		return errors.New("must not contain a user name or password")
	case len(raw) > 2000:
		return errors.New("is too long")
	}
	return nil
}

// ValidateBackupTime checks a time of day (HH:MM).
func ValidateBackupTime(v string) error {
	if _, err := time.Parse("15:04", v); err != nil || len(v) != 5 {
		return errors.New("must be a time such as 02:30 (UTC)")
	}
	return nil
}

// ValidateBackupKeepDays checks a retention.
func ValidateBackupKeepDays(n int) error {
	if n < 1 || n > 365 {
		return errors.New("must be between 1 and 365")
	}
	return nil
}

// ValidateBackupS3 checks an S3 target.
func ValidateBackupS3(t BackupS3) error {
	u, err := url.Parse(t.URL)
	switch {
	case err != nil, u.Host == "", u.Scheme != "https" && u.Scheme != "http":
		return errors.New("the URL must be the bucket address, such as https://s3.example.com/my-bucket/openlog/")
	case u.User != nil, u.RawQuery != "", u.Fragment != "":
		return errors.New("the URL must hold only the bucket and a prefix")
	case !strings.HasSuffix(u.Path, "/"):
		return errors.New("the URL must end with /")
	case (t.AccessKeyID == "") != (t.SecretAccessKey == ""):
		return errors.New("set both the access key and the secret key, or neither")
	}
	return nil
}

// SplitBackupRecipients splits a list of public keys at commas and white space.
func SplitBackupRecipients(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
}

const maxBackupRecipients = 5

// ValidateBackupRecipients checks the public keys backups are encrypted for. The error never contains what was entered: it may be the
// private key.
func ValidateBackupRecipients(keys []string) error {
	if len(keys) > maxBackupRecipients {
		return fmt.Errorf("at most %d public keys", maxBackupRecipients)
	}
	for _, k := range keys {
		if strings.HasPrefix(strings.ToUpper(k), "AGE-SECRET-KEY-") {
			return errors.New("this is the private key, which must not be on the server; enter the public key, which begins with age1. Somebody may have seen the private key now: make a new pair")
		}
		if _, err := age.ParseX25519Recipient(k); err != nil {
			return errors.New("is not a public key of age: it begins with age1 and has 62 characters")
		}
	}
	return nil
}
