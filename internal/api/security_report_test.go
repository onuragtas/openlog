package api

import (
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
)

// The report tells about the backup of the server only to who may see its settings.
func TestReportBackup(t *testing.T) {
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	admin := &auth.Principal{Kind: auth.KindDevice, OrgID: "o", TenantID: "t", Role: auth.RoleAdmin}
	key := &auth.Principal{Kind: auth.KindAPIKey, OrgID: "o", TenantID: "t", Role: auth.RoleAdmin}
	get := func(p *auth.Principal) *reportBackupJSON {
		t.Helper()
		b, err := e.server.reportBackup(t.Context(), p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if get(admin) != nil {
		t.Error("there is no backup")
	}
	at := time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)
	f.states[backup.StateKey] = backup.State{Enabled: true, TestEnabled: true, LastSuccessAt: &at, TestLastSuccessAt: &at, TestError: "pg_restore exited 1", TestFile: "daily-x.dump"}
	if b := get(admin); b == nil || b.TestedAt == nil || *b.TestedAt != formatTime(at) || b.Problem == "" {
		t.Errorf("%+v", b)
	}
	if get(key) != nil {
		t.Error("an API key sees the backup")
	}
	f.shared = true
	if get(admin) != nil {
		t.Error("the admin of one of several organizations sees the backup")
	}
}
