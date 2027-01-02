package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/heartbeat"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/sysnotice"
	"github.com/onuragtas/openlog/internal/updater"
	"github.com/onuragtas/openlog/internal/updatereq"
)

// Settings of the installation (docs/contracts/api.md "Installation", D-168):
//
//	GET   /api/v1/installation/settings         settings, where each comes from, and the last results
//	PATCH /api/v1/installation/settings         change some of them
//	POST  /api/v1/installation/heartbeat/test   request the heartbeat address now
//	POST  /api/v1/installation/backup/run       ask openlog-updater for a backup now
//	POST  /api/v1/installation/backup/test      ask it for a backup that is restored as a test
//	POST  /api/v1/installation/backup/key       make a key pair; nothing keeps the private key
//
// They follow the rule of "Update now" (updateAllowed), because they decide about the same server: an admin of an installation without
// sign-up, else a superadmin. Here more than one organization takes a superadmin too: a backup holds the data of all of them, and who
// decides where it goes must not be the admin of one. Writing takes a browser session, or a device after a step-up; reading needs none.

// InstallationStore persists the settings (serversettings.PGStore).
type InstallationStore interface {
	Get(ctx context.Context) (serversettings.Stored, error)
	Update(ctx context.Context, a serversettings.Actor, fn func(s *serversettings.Stored) (map[string]any, error)) (serversettings.Stored, error)
}

// InstallationNotices answers who is told about problems of openlog itself (sysnotice.Notifier).
type InstallationNotices interface {
	Organization(ctx context.Context, s serversettings.Stored) (id, name string, ok bool, err error)
	Channels(ctx context.Context, orgID string) ([]sysnotice.Channel, error)
}

// BackupQueue is the part of update_requests that asks for a backup (updatereq.PGQueue).
type BackupQueue interface {
	Enqueue(ctx context.Context, r *updatereq.Request, minGap time.Duration) error
	LatestBackup(ctx context.Context) (*updatereq.Request, error)
	Heartbeat(ctx context.Context) (*updatereq.Heartbeat, error)
}

// InstallationDeps enables the endpoints.
type InstallationDeps struct {
	Env     config.Server
	Keys    *secrets.Keyring
	Store   InstallationStore
	Notices InstallationNotices
	Backups BackupQueue
	// State reads a system_state document into dst.
	State func(ctx context.Context, key string, dst any) (found bool, err error)
	Ping  func(ctx context.Context, url string) error
	// Shared reports whether the installation has more than one organization.
	Shared func(ctx context.Context) (bool, error)
}

// SetInstallation enables the installation endpoints. Must be called before Run.
func (s *Server) SetInstallation(d InstallationDeps) {
	s.installation = &d
	s.srv.Handler = s.Handler()
}

func (s *Server) installationRoutes(mux *http.ServeMux) {
	if s.installation == nil || s.accounts == nil {
		return
	}
	route := func(pattern string, write bool, h func(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			superadmin, readable, ae, err := s.installationAccess(r.Context(), p)
			if err != nil {
				s.writeUpdateError(rec, pattern, err)
				return
			}
			if ae != nil && (write || !readable) {
				writeError(rec, ae)
				return
			}
			flag := superadmin
			if !write {
				flag = offered(ae) // what the console offers to change
			}
			if err := h(rec, r, p, flag); err != nil {
				s.writeUpdateError(rec, pattern, err)
			}
		}))
	}
	route("GET /api/v1/installation/settings", false, s.getInstallation)
	route("PATCH /api/v1/installation/settings", true, s.patchInstallation)
	route("POST /api/v1/installation/heartbeat/test", true, s.testHeartbeat)
	route("POST /api/v1/installation/backup/run", true, s.runBackup)
	route("POST /api/v1/installation/backup/test", true, s.testBackup)
	route("POST /api/v1/installation/backup/key", true, s.newBackupKey)
}

// installationAccess says who p is to the settings of the installation: ae nil = may change them, readable = may see them.
func (s *Server) installationAccess(ctx context.Context, p *auth.Principal) (superadmin, readable bool, ae *apiError, err error) {
	superadmin, ae = s.updateAllowed(p)
	readable = ae == nil || s.installationReadable(p)
	if superadmin || !readable {
		return superadmin, readable, ae, nil
	}
	shared, err := s.installation.Shared(ctx)
	if err != nil {
		return false, false, ae, err
	}
	if shared {
		if readable = s.operatorDevice(p); !readable {
			ae = errInstallationShared
		}
		superadmin = ae == nil // a device may still have to prove itself
	}
	return superadmin, readable, ae, nil
}

var errInstallationShared = &apiError{http.StatusForbidden, "permission_denied",
	"this server has more than one organization, so its settings are for superadmins (OPENLOG_SUPERADMIN_EMAILS, verified e-mail)"}

// operatorDevice reports whether p is a superadmin, signed in on a device or in a browser.
func (s *Server) operatorDevice(p *auth.Principal) bool {
	u := s.usage
	return p.IsUser() && u != nil && u.Superadmin != nil && p.EmailVerified && u.Superadmin(p.Email)
}

// installationReadable lets a person read from a device what the same person may change in a browser.
func (s *Server) installationReadable(p *auth.Principal) bool {
	if !p.IsUser() {
		return false // the settings say where the backups are; no key needs that
	}
	if s.accounts.Config().SignupEnabled {
		return s.operatorDevice(p)
	}
	return allowed(p, auth.ActReadInstallation)
}

// ---- response ----

type installationHeartbeatJSON struct {
	Set    bool   `json:"set"`
	Host   string `json:"host"`
	Source string `json:"source"`
	// The last check of the leader; absent until it ran.
	CheckedAt     *string `json:"checked_at"`
	LastSuccessAt *string `json:"last_success_at"`
	Problem       string  `json:"problem"`
	Error         string  `json:"error"`
}

type installationNoticesJSON struct {
	// OrganizationName is who is told; empty when nobody is.
	OrganizationName string `json:"organization_name"`
	// Here: it is the organization of this session, so Channels are the ones that count.
	Here       bool                `json:"here"`
	ChannelIDs []string            `json:"channel_ids"`
	Channels   []sysnotice.Channel `json:"channels"`
}

type installationS3JSON struct {
	URL         string `json:"url"`
	Region      string `json:"region"`
	AccessKeyID string `json:"access_key_id"`
	SecretSet   bool   `json:"secret_set"`
}

type installationRequestJSON struct {
	State       string  `json:"state"`
	Message     string  `json:"message"`
	RequestedAt string  `json:"requested_at"`
	FinishedAt  *string `json:"finished_at"`
}

type installationBackupJSON struct {
	// Available: an openlog-updater that makes backups runs here.
	Available bool                `json:"available"`
	Enabled   bool                `json:"enabled"`
	At        string              `json:"at"`
	KeepDays  int                 `json:"keep_days"`
	S3        *installationS3JSON `json:"s3"`
	Sources   map[string]string   `json:"sources"`

	LastSuccessAt     *string                  `json:"last_success_at"`
	LastFile          string                   `json:"last_file"`
	SizeBytes         int64                    `json:"size_bytes"`
	Error             string                   `json:"error"`
	CopyLastSuccessAt *string                  `json:"copy_last_success_at"`
	CopyError         string                   `json:"copy_error"`
	Warning           string                   `json:"warning"`
	LastRequest       *installationRequestJSON `json:"last_request"`

	// Recipients are the public keys; empty = backups are not encrypted.
	Recipients []string `json:"recipients"`
	// CanEncrypt: the openlog-updater that runs knows encryption.
	CanEncrypt bool `json:"can_encrypt"`
	// Encrypted is the last backup.
	Encrypted         bool                    `json:"encrypted"`
	EncryptionWarning string                  `json:"encryption_warning"`
	RestoreTest       installationRestoreJSON `json:"restore_test"`
	SecurityLogs      installationExportJSON  `json:"security_logs"`
}

type installationRestoreJSON struct {
	Enabled       bool    `json:"enabled"`
	LastSuccessAt *string `json:"last_success_at"`
	LastAttemptAt *string `json:"last_attempt_at"`
	File          string  `json:"file"`
	Tables        int     `json:"tables"`
	Rows          int64   `json:"rows"`
	Seconds       int64   `json:"seconds"`
	Error         string  `json:"error"`
	Warning       string  `json:"warning"`
}

type installationExportJSON struct {
	Enabled       bool    `json:"enabled"`
	LastSuccessAt *string `json:"last_success_at"`
	Error         string  `json:"error"`
}

type installationSignupJSON struct {
	// Open: anybody can create an account and an organization now.
	Open bool `json:"open"`
	// Allowed: the environment opened sign-up (OPENLOG_SIGNUP_ENABLED=true), so the console may close it and open it again.
	Allowed bool `json:"allowed"`
}

type installationUpdaterJSON struct {
	Interval          string `json:"interval"`
	MaintenanceWindow string `json:"maintenance_window"`
	IntervalSource    string `json:"interval_source"`
	WindowSource      string `json:"maintenance_window_source"`
}

type installationJSON struct {
	CanManage bool `json:"can_manage"`
	// SecretsAvailable: OPENLOG_SECRETS_KEY is set, so a secret can be stored.
	SecretsAvailable bool                      `json:"secrets_available"`
	Heartbeat        installationHeartbeatJSON `json:"heartbeat"`
	Notices          installationNoticesJSON   `json:"notices"`
	Backup           installationBackupJSON    `json:"backup"`
	Signup           installationSignupJSON    `json:"signup"`
	// Updater is null when no updater runs that reads these settings.
	Updater *installationUpdaterJSON `json:"updater"`
}

func (s *Server) installationResponse(ctx context.Context, p *auth.Principal, canManage bool) (*installationJSON, error) {
	d := s.installation
	st, err := d.Store.Get(ctx)
	if err != nil {
		return nil, err
	}
	out := &installationJSON{CanManage: canManage, SecretsAvailable: d.Keys.Configured()}

	allowed := s.accounts.Config().SignupEnabled
	out.Signup = installationSignupJSON{Open: allowed && !st.SignupClosed, Allowed: allowed}
	h := serversettings.HeartbeatOf(d.Env, st, d.Keys)
	out.Heartbeat = installationHeartbeatJSON{Set: h.Source != serversettings.SourceDefault, Host: h.Host, Source: h.Source}
	var beat heartbeat.State
	if found, err := d.State(ctx, heartbeat.StateKey, &beat); err != nil {
		return nil, err
	} else if found {
		at := formatTime(beat.CheckedAt)
		out.Heartbeat.CheckedAt, out.Heartbeat.LastSuccessAt = &at, optTime(beat.LastSuccessAt)
		out.Heartbeat.Problem, out.Heartbeat.Error = beat.Problem, beat.Error
	}

	n := installationNoticesJSON{ChannelIDs: []string{}, Channels: []sysnotice.Channel{}}
	orgID, orgName, ok, err := d.Notices.Organization(ctx, st)
	if err != nil {
		return nil, err
	}
	if ok {
		n.OrganizationName, n.Here = orgName, orgID == p.OrgID
	}
	if chs, err := d.Notices.Channels(ctx, p.OrgID); err != nil {
		return nil, err
	} else if chs != nil {
		n.Channels = chs
	}
	if n.Here && st.NoticeOrgID == p.OrgID && st.NoticeChannelIDs != nil {
		n.ChannelIDs = st.NoticeChannelIDs
	}
	out.Notices = n

	if out.Backup, err = s.installationBackup(ctx, st); err != nil {
		return nil, err
	}
	out.Updater = s.installationUpdater(ctx, st)
	return out, nil
}

func (s *Server) installationBackup(ctx context.Context, st serversettings.Stored) (installationBackupJSON, error) {
	d := s.installation
	b := serversettings.BackupOf(d.Env.Backup, st, d.Keys)
	out := installationBackupJSON{Enabled: b.Enabled, At: b.At, KeepDays: b.KeepDays,
		Sources: map[string]string{"enabled": b.EnabledSource, "at": b.AtSource, "keep_days": b.KeepDaysSource, "s3": b.S3Source,
			"recipients": b.RecipientsSource, "restore_test": b.RestoreTestSource, "security_logs": b.SecurityLogsSource},
		Recipients: b.Recipients, RestoreTest: installationRestoreJSON{Enabled: b.RestoreTest}, SecurityLogs: installationExportJSON{Enabled: b.SecurityLogs}}
	if out.Recipients == nil {
		out.Recipients = []string{}
	}
	if b.S3.URL != "" {
		out.S3 = &installationS3JSON{URL: b.S3.URL, Region: b.S3.Region, AccessKeyID: b.S3.AccessKeyID,
			SecretSet: b.S3.SecretAccessKey != "" || b.S3Err != nil}
	}
	var bs backup.State
	found, err := d.State(ctx, backup.StateKey, &bs)
	if err != nil {
		return out, err
	}
	hb, err := d.Backups.Heartbeat(ctx)
	if err != nil {
		return out, err
	}
	out.Available = found && hb.Listening(s.now())
	if found {
		out.LastSuccessAt, out.LastFile, out.SizeBytes, out.Error = optTime(bs.LastSuccessAt), bs.LastFile, bs.SizeBytes, bs.Error
		out.CopyLastSuccessAt, out.CopyError, out.Warning = optTime(bs.CopyLastSuccessAt), bs.CopyError, bs.Stale(s.now())
		out.CanEncrypt, out.Encrypted, out.EncryptionWarning = bs.CanEncrypt, bs.Encrypted, bs.EncryptionProblem()
		t := &out.RestoreTest
		t.LastSuccessAt, t.LastAttemptAt, t.File, t.Tables, t.Rows, t.Seconds = optTime(bs.TestLastSuccessAt), optTime(bs.TestLastAttemptAt), bs.TestFile, bs.TestTables, bs.TestRows, bs.TestSeconds
		t.Error, t.Warning = bs.TestError, bs.RestoreProblem(s.now())
	}
	var ex security.ExportState
	if found, err := d.State(ctx, security.ExportStateKey, &ex); err != nil {
		return out, err
	} else if found {
		out.SecurityLogs.LastSuccessAt, out.SecurityLogs.Error = optTime(ex.LastSuccessAt), ex.Error
	}
	req, err := d.Backups.LatestBackup(ctx)
	if err != nil {
		return out, err
	}
	if req != nil {
		out.LastRequest = &installationRequestJSON{State: req.State, Message: req.Message, RequestedAt: formatTime(req.RequestedAt), FinishedAt: optTime(req.FinishedAt)}
	}
	return out, nil
}

// installationUpdater describes the schedule of openlog-updater. The updater reports what its environment fixes, because only its own
// container has those variables.
func (s *Server) installationUpdater(ctx context.Context, st serversettings.Stored) *installationUpdaterJSON {
	if s.versions == nil {
		return nil
	}
	var doc struct {
		Schedule *updater.Schedule     `json:"schedule"`
		Window   *updater.WindowStatus `json:"maintenance_window"`
	}
	if raw := s.versions.Info(ctx).Updater; len(raw) == 0 || json.Unmarshal(raw, &doc) != nil || doc.Schedule == nil {
		return nil
	}
	out := &installationUpdaterJSON{Interval: updater.DefaultInterval.String(), IntervalSource: serversettings.SourceDefault, WindowSource: serversettings.SourceDefault}
	switch {
	case doc.Schedule.IntervalFixed:
		out.Interval, out.IntervalSource = doc.Schedule.Interval, serversettings.SourceEnvironment
	case st.UpdaterInterval != "":
		out.Interval, out.IntervalSource = st.UpdaterInterval, serversettings.SourceConsole
	}
	switch {
	case doc.Schedule.WindowFixed:
		out.WindowSource = serversettings.SourceEnvironment
		if doc.Window != nil {
			out.MaintenanceWindow = doc.Window.Spec
		}
	case st.UpdaterMaintenanceWindow != nil:
		out.MaintenanceWindow, out.WindowSource = *st.UpdaterMaintenanceWindow, serversettings.SourceConsole
	}
	return out
}

func (s *Server) getInstallation(w http.ResponseWriter, r *http.Request, p *auth.Principal, canManage bool) error {
	resp, err := s.installationResponse(r.Context(), p, canManage)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

// ---- changes ----

type installationPatch struct {
	// HeartbeatURL: "" removes it.
	HeartbeatURL *string `json:"heartbeat_url"`
	Notices      *struct {
		// ChannelIDs of the organization of this session; empty = its routing rules, else all its channels.
		ChannelIDs []string `json:"channel_ids"`
	} `json:"notices"`
	Backup *struct {
		Enabled  *bool   `json:"enabled"`
		At       *string `json:"at"`
		KeepDays *int    `json:"keep_days"`
		// S3: absent = unchanged, null = no copy.
		S3 json.RawMessage `json:"s3"`
		// Recipients: [] = no encryption.
		Recipients   *[]string `json:"recipients"`
		RestoreTest  *bool     `json:"restore_test"`
		SecurityLogs *bool     `json:"security_logs"`
	} `json:"backup"`
	// SignupOpen closes and reopens sign-up.
	SignupOpen *bool `json:"signup_open"`
	Updater    *struct {
		Interval          *string `json:"interval"`
		MaintenanceWindow *string `json:"maintenance_window"`
	} `json:"updater"`
}

func fixedByEnvironment(name string) error {
	return &apiError{http.StatusConflict, "failed_precondition", name + " is set in the environment of the server; remove it there to change the value here"}
}

func (s *Server) patchInstallation(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error {
	var in installationPatch
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	// Where the backups go and who can open them: a copy of every account of the server, each day from then on.
	if b := in.Backup; b != nil && (len(b.S3) > 0 || b.Recipients != nil) {
		if ae := confirmEach(p); ae != nil {
			return ae
		}
	}
	ctx := r.Context()
	var channels []sysnotice.Channel
	if in.Notices != nil {
		var err error
		if channels, err = s.installation.Notices.Channels(ctx, p.OrgID); err != nil {
			return err
		}
	}
	actor := serversettings.Actor{OrgID: p.OrgID, UserID: p.UserID, Email: p.Email, IP: s.accounts.Meta(r).IP, Superadmin: superadmin,
		Device: p.DeviceName, Elevated: p.Elevated()}
	_, err := s.installation.Store.Update(ctx, actor, func(st *serversettings.Stored) (map[string]any, error) {
		return s.applyInstallationPatch(ctx, p, in, channels, st)
	})
	switch {
	case errors.Is(err, secrets.ErrNoKey):
		return &apiError{http.StatusConflict, "failed_precondition", "OPENLOG_SECRETS_KEY is not set on the server, so secrets cannot be stored"}
	case err != nil:
		return err
	}
	return s.getInstallation(w, r, p, true)
}

// applyInstallationPatch changes st and returns what the audit entry says. Secrets appear in it as "changed" only.
func (s *Server) applyInstallationPatch(ctx context.Context, p *auth.Principal, in installationPatch, channels []sysnotice.Channel,
	st *serversettings.Stored) (map[string]any, error) {
	env, keys := s.installation.Env, s.installation.Keys
	changed := map[string]any{}
	invalid := func(field string, err error) error {
		if err == nil || errors.Is(err, secrets.ErrNoKey) {
			return err
		}
		return badRequest("%s: %v", field, err)
	}
	if in.HeartbeatURL != nil {
		if env.HeartbeatURL != "" {
			return nil, fixedByEnvironment("OPENLOG_HEARTBEAT_URL")
		}
		if err := st.SetHeartbeatURL(keys, strings.TrimSpace(*in.HeartbeatURL)); err != nil {
			return nil, invalid("heartbeat_url", err)
		}
		changed["heartbeat_host"] = st.HeartbeatHost
	}
	if in.SignupOpen != nil {
		if *in.SignupOpen && !s.accounts.Config().SignupEnabled {
			return nil, &apiError{http.StatusConflict, "failed_precondition", "sign-up can be opened here only on a server started with " +
				"OPENLOG_SIGNUP_ENABLED=true: that setting also decides who may manage the server and which networks checks may reach"}
		}
		st.SignupClosed = !*in.SignupOpen
		changed["signup_open"] = *in.SignupOpen
	}
	if in.Notices != nil {
		ids := []string{}
		for _, id := range in.Notices.ChannelIDs {
			if !slices.ContainsFunc(channels, func(c sysnotice.Channel) bool { return c.ID == id }) {
				return nil, badRequest("notices.channel_ids: %q is not a channel of this organization", id)
			}
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		st.NoticeOrgID, st.NoticeChannelIDs = p.OrgID, ids
		changed["notice_org_id"], changed["notice_channel_ids"] = p.OrgID, ids
	}
	if b := in.Backup; b != nil {
		if b.Enabled != nil {
			if env.Backup.Enabled != nil {
				return nil, fixedByEnvironment("OPENLOG_BACKUP_ENABLED")
			}
			st.BackupEnabled = b.Enabled
			changed["backup_enabled"] = *b.Enabled
		}
		if b.At != nil {
			if env.Backup.At != "" {
				return nil, fixedByEnvironment("OPENLOG_BACKUP_AT")
			}
			if err := config.ValidateBackupTime(*b.At); err != nil {
				return nil, invalid("backup.at", err)
			}
			st.BackupAt = *b.At
			changed["backup_at"] = *b.At
		}
		if b.KeepDays != nil {
			if env.Backup.KeepDays != nil {
				return nil, fixedByEnvironment("OPENLOG_BACKUP_KEEP_DAYS")
			}
			if err := config.ValidateBackupKeepDays(*b.KeepDays); err != nil {
				return nil, invalid("backup.keep_days", err)
			}
			st.BackupKeepDays = b.KeepDays
			changed["backup_keep_days"] = *b.KeepDays
		}
		if len(b.S3) > 0 {
			if env.Backup.S3.URL != "" {
				return nil, fixedByEnvironment("OPENLOG_BACKUP_S3_URL")
			}
			var t struct {
				URL             string `json:"url"`
				Region          string `json:"region"`
				AccessKeyID     string `json:"access_key_id"`
				SecretAccessKey string `json:"secret_access_key"`
			}
			if !bytes.Equal(bytes.TrimSpace(b.S3), []byte("null")) {
				if err := json.Unmarshal(b.S3, &t); err != nil {
					return nil, badRequest("backup.s3: must be an object or null")
				}
				if t.URL == "" {
					return nil, badRequest("backup.s3.url: is required")
				}
			}
			if err := st.SetBackupS3(keys, config.BackupS3{URL: strings.TrimSpace(t.URL), Region: strings.TrimSpace(t.Region),
				AccessKeyID: strings.TrimSpace(t.AccessKeyID), SecretAccessKey: t.SecretAccessKey}); err != nil {
				return nil, invalid("backup.s3", err)
			}
			changed["backup_s3_url"], changed["backup_s3_access_key_id"] = t.URL, t.AccessKeyID
			if t.SecretAccessKey != "" {
				changed["backup_s3_secret"] = "changed"
			}
		}
	}
	if b := in.Backup; b != nil {
		if err := s.applyBackupProtection(ctx, b.Recipients, b.RestoreTest, b.SecurityLogs, st, changed); err != nil {
			return nil, err
		}
	}
	if u := in.Updater; u != nil {
		cur := s.installationUpdater(ctx, *st)
		if cur == nil {
			return nil, &apiError{http.StatusConflict, "failed_precondition", "no openlog-updater runs that reads these settings"}
		}
		if u.Interval != nil {
			if cur.IntervalSource == serversettings.SourceEnvironment {
				return nil, fixedByEnvironment("OPENLOG_UPDATER_INTERVAL")
			}
			v := strings.TrimSpace(*u.Interval)
			if v != "" {
				if err := serversettings.ValidateUpdaterInterval(v); err != nil {
					return nil, invalid("updater.interval", err)
				}
			}
			st.UpdaterInterval = v
			changed["updater_interval"] = v
		}
		if u.MaintenanceWindow != nil {
			if cur.WindowSource == serversettings.SourceEnvironment {
				return nil, fixedByEnvironment("OPENLOG_UPDATER_MAINTENANCE_WINDOW")
			}
			v := strings.TrimSpace(*u.MaintenanceWindow)
			if _, err := updater.ParseWindows(v); err != nil {
				return nil, invalid("updater.maintenance_window", err)
			}
			st.UpdaterMaintenanceWindow = &v
			changed["updater_maintenance_window"] = v
		}
	}
	if len(changed) == 0 {
		return nil, badRequest("nothing to change")
	}
	return changed, nil
}

// applyBackupProtection changes encryption, the restore test and the copy of the security logs.
func (s *Server) applyBackupProtection(ctx context.Context, recipients *[]string, test, logs *bool, st *serversettings.Stored, changed map[string]any) error {
	env := s.installation.Env.Backup
	if recipients != nil {
		if len(env.Recipients) > 0 {
			return fixedByEnvironment("OPENLOG_BACKUP_RECIPIENTS")
		}
		keys := config.SplitBackupRecipients(strings.Join(*recipients, " "))
		if err := config.ValidateBackupRecipients(keys); err != nil {
			return badRequest("backup.recipients: %v", err)
		}
		if len(keys) > 0 {
			// An older updater does not know the setting and would go on writing unencrypted backups while the console says otherwise.
			var bs backup.State
			if found, err := s.installation.State(ctx, backup.StateKey, &bs); err != nil {
				return err
			} else if found && !bs.CanEncrypt {
				return &apiError{http.StatusConflict, "failed_precondition", "the openlog-updater that runs is older than this server and cannot encrypt backups; update it first"}
			}
		}
		// Who can read the backups: the former keys are in the entry too.
		changed["backup_recipients"], changed["backup_recipients_before"] = keys, st.BackupRecipients
		st.BackupRecipients = keys
	}
	if test != nil {
		if env.RestoreTest != nil {
			return fixedByEnvironment("OPENLOG_BACKUP_RESTORE_TEST")
		}
		st.BackupRestoreTest, changed["backup_restore_test"] = test, *test
	}
	if logs != nil {
		if env.SecurityLogs != nil {
			return fixedByEnvironment("OPENLOG_BACKUP_SECURITY_LOGS")
		}
		if *logs && env.S3.URL == "" && st.BackupS3 == nil {
			return badRequest("backup.security_logs: set the S3 target first")
		}
		st.BackupSecurityLogs, changed["backup_security_logs"] = logs, *logs
	}
	return nil
}

// ---- actions ----

// testHeartbeat requests the address once, whether or not openlog works at the moment: it answers "is the address right", and says so if
// the regular requests are held back.
func (s *Server) testHeartbeat(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error {
	d := s.installation
	st, err := d.Store.Get(r.Context())
	if err != nil {
		return err
	}
	h := serversettings.HeartbeatOf(d.Env, st, d.Keys)
	if h.Err != nil {
		return &apiError{http.StatusConflict, "failed_precondition", "the stored address cannot be decrypted (OPENLOG_SECRETS_KEY changed?): enter it again"}
	}
	if h.URL == "" {
		return &apiError{http.StatusConflict, "failed_precondition", "no heartbeat address is set"}
	}
	out := struct {
		OK      bool   `json:"ok"`
		Error   string `json:"error"`
		Problem string `json:"problem"`
	}{OK: true}
	if err := d.Ping(r.Context(), h.URL); err != nil {
		out.OK, out.Error = false, err.Error()
	}
	var beat heartbeat.State
	if found, err := d.State(r.Context(), heartbeat.StateKey, &beat); err == nil && found {
		out.Problem = beat.Problem
	}
	s.accounts.Audit(r.Context(), p, s.accounts.Meta(r), "installation.heartbeat_tested", "installation", "heartbeat",
		updateAuditDetails(map[string]any{"host": h.Host, "ok": out.OK}, superadmin))
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) runBackup(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error {
	return s.requestBackup(w, r, p, superadmin, updatereq.ActionBackup, "installation.backup_requested")
}

func (s *Server) testBackup(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error {
	return s.requestBackup(w, r, p, superadmin, updatereq.ActionRestoreTest, "installation.restore_test_requested")
}

// newBackupKey makes a key pair. It changes nothing: the public key is set with the settings, once the person has put the private one away.
func (s *Server) newBackupKey(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool) error {
	private, public, err := backup.NewKey()
	if err != nil {
		return err
	}
	s.accounts.Audit(r.Context(), p, s.accounts.Meta(r), "installation.backup_key_created", "installation", "backup", updateAuditDetails(map[string]any{"public_key": public}, superadmin))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"public_key": public, "private_key": private, "key_file": backup.KeyFile(private, public, s.now())})
	return nil
}

func (s *Server) requestBackup(w http.ResponseWriter, r *http.Request, p *auth.Principal, superadmin bool, action, audit string) error {
	q := s.installation.Backups
	hb, err := q.Heartbeat(r.Context())
	if err != nil {
		return err
	}
	if !hb.Listening(s.now()) {
		return &apiError{http.StatusConflict, "failed_precondition", "openlog-updater makes the backups, and it does not run"}
	}
	if hb.Engine != "compose" {
		return &apiError{http.StatusConflict, "failed_precondition", "backups are made on Docker Compose installations only"}
	}
	req := updatereq.Request{Action: action, OrgID: p.OrgID, RequestedBy: p.UserID, RequestedByEmail: p.Email}
	if err := q.Enqueue(r.Context(), &req, updatereq.MinGap); err != nil {
		return err
	}
	s.accounts.Audit(r.Context(), p, s.accounts.Meta(r), audit, "update_request", req.ID, updateAuditDetails(nil, superadmin))
	writeJSON(w, http.StatusAccepted, &installationRequestJSON{State: req.State, Message: req.Message, RequestedAt: formatTime(req.RequestedAt)})
	return nil
}
