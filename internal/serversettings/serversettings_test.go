package serversettings

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/config"
)

func keyring(t *testing.T, b byte) *secrets.Keyring {
	t.Helper()
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString([]byte(strings.Repeat(string(rune(b)), 32))), "")
	if err != nil {
		t.Fatal(err)
	}
	return kr
}

func TestSecretsAreNotReadable(t *testing.T) {
	kr := keyring(t, 'a')
	var s Stored
	if err := s.SetHeartbeatURL(kr, "https://hc.example.com/my-private-id"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBackupS3(kr, config.BackupS3{URL: "https://s3.example.com/b/", AccessKeyID: "id", SecretAccessKey: "very-secret"}); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "my-private-id") || strings.Contains(string(b), "very-secret") {
		t.Fatalf("a secret is stored in clear: %s", b)
	}
	h := HeartbeatOf(config.Server{}, s, kr)
	if h.URL != "https://hc.example.com/my-private-id" || h.Host != "hc.example.com" || h.Source != SourceConsole {
		t.Errorf("heartbeat = %+v", h)
	}
	if got := BackupOf(config.Backup{}, s, kr); got.S3.SecretAccessKey != "very-secret" || got.S3Err != nil {
		t.Errorf("backup = %+v", got)
	}
	// Another key: said, not used.
	other := keyring(t, 'b')
	if h := HeartbeatOf(config.Server{}, s, other); h.URL != "" || h.Err == nil || h.Host == "" {
		t.Errorf("heartbeat with another key = %+v", h)
	}
	if got := BackupOf(config.Backup{}, s, other); got.S3Err == nil || got.S3.SecretAccessKey != "" {
		t.Errorf("backup with another key = %+v", got)
	}
}

func TestChangedAddressNeedsTheSecretAgain(t *testing.T) {
	kr := keyring(t, 'a')
	var s Stored
	base := config.BackupS3{URL: "https://s3.example.com/b/", AccessKeyID: "id", SecretAccessKey: "very-secret"}
	if err := s.SetBackupS3(kr, base); err != nil {
		t.Fatal(err)
	}
	same := base
	same.SecretAccessKey, same.Region = "", "eu-central-1"
	if err := s.SetBackupS3(kr, same); err != nil || BackupOf(config.Backup{}, s, kr).S3.SecretAccessKey != "very-secret" {
		t.Fatalf("another region keeps the secret: %v", err)
	}
	moved := same
	moved.URL = "https://elsewhere.example.net/b/"
	if err := s.SetBackupS3(kr, moved); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("a new address must ask for the secret: %v", err)
	}
	if s.BackupS3.URL != base.URL {
		t.Fatal("a refused change was stored")
	}
	// A document edited in the database cannot send the old secret elsewhere either.
	s.BackupS3.URL = moved.URL
	if got := BackupOf(config.Backup{}, s, kr); got.S3Err == nil {
		t.Fatalf("the secret was used for another address: %+v", got)
	}
}

func TestEnvironmentWins(t *testing.T) {
	kr := keyring(t, 'a')
	off, three, ten := false, 3, 10
	s := Stored{BackupEnabled: &off, BackupAt: "04:00", BackupKeepDays: &three}
	if err := s.SetHeartbeatURL(kr, "https://console.example.com/x"); err != nil {
		t.Fatal(err)
	}
	def := BackupOf(config.Backup{}, Stored{}, kr)
	if !def.Enabled || def.At != DefaultBackupAt || def.KeepDays != DefaultBackupKeepDays || def.AtSource != SourceDefault {
		t.Errorf("defaults = %+v", def)
	}
	got := BackupOf(config.Backup{KeepDays: &ten}, s, kr)
	if got.Enabled || got.At != "04:00" || got.AtSource != SourceConsole || got.KeepDays != 10 || got.KeepDaysSource != SourceEnvironment {
		t.Errorf("backup = %+v", got)
	}
	h := HeartbeatOf(config.Server{HeartbeatURL: "https://env.example.com/y"}, s, kr)
	if h.Host != "env.example.com" || h.Source != SourceEnvironment {
		t.Errorf("heartbeat = %+v", h)
	}
}

func TestHeartbeatURLValidation(t *testing.T) {
	for _, bad := range []string{"hc.example.com/secretid", "ftp://hc.example.com/secretid", "https://user:secretid@hc.example.com/", "https:///secretid", "://secretid"} {
		err := (&Stored{}).SetHeartbeatURL(keyring(t, 'a'), bad)
		if err == nil || strings.Contains(err.Error(), "secretid") {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
