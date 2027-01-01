package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/admin"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/diskspace"
	"github.com/onuragtas/openlog/internal/heartbeat"
	"github.com/onuragtas/openlog/internal/processor"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/sysnotice"
	"github.com/onuragtas/openlog/internal/updatereq"
)

// openlog looking after itself (D-168): the api leader decides once a minute whether the installation works, requests the heartbeat
// address while it does, and tells people about writes that fail, old backups and (diskspace.go) a filling disk.

// healthWindow is how recent a process has to have reported itself: three beats of HeartbeatInterval.
const healthWindow = 3 * HeartbeatInterval

func newNotifier(cfg config.Config, pool *pgxpool.Pool, log *slog.Logger) *sysnotice.Notifier {
	return &sysnotice.Notifier{Pool: pool, Settings: serversettings.PGStore{Pool: pool}.Get, PublicURL: cfg.Alert.PublicURL,
		MultiTenant: cfg.API.Auth.SignupEnabled || cfg.Usage.SaaSMode, Superadmins: cfg.Usage.SuperadminEmails,
		Log: log.With("job", "system-notices")}
}

// startServerSettings enables /api/v1/installation/* and returns the leader task that watches the installation.
func startServerSettings(cfg config.Config, pool *pgxpool.Pool, db *query.DB, svc *auth.Service, srv *api.Server, adm *admin.Server, log *slog.Logger) ([]leaderTask, error) {
	if pool == nil {
		if cfg.Server.HeartbeatURL != "" {
			log.Warn("OPENLOG_HEARTBEAT_URL is ignored with OPENLOG_AUTH_MODE=static")
		}
		return nil, nil
	}
	kr, err := alertKeyring(cfg)
	if err != nil {
		return nil, err
	}
	notifier := newNotifier(cfg, pool, log)
	store := serversettings.PGStore{Pool: pool}
	svc.SetSignupGate(func(ctx context.Context) (bool, error) {
		s, err := store.Get(ctx)
		return s.SignupClosed, err
	})
	srv.SetInstallation(api.InstallationDeps{Env: cfg.Server, Keys: kr, Store: store, Notices: notifier,
		State: func(ctx context.Context, key string, dst any) (bool, error) {
			_, found, err := postgres.GetSystemState(ctx, pool, key, dst)
			return found, err
		},
		Ping: heartbeat.Ping, Backups: updatereq.PGQueue{Pool: pool},
		Shared: func(ctx context.Context) (shared bool, err error) {
			err = pool.QueryRow(ctx, `SELECT count(*) > 1 FROM (SELECT 1 FROM organizations WHERE deleted_at IS NULL LIMIT 2) o`).Scan(&shared)
			return shared, err
		}})
	w := &serverWatch{env: cfg.Server, keys: kr, store: store, pool: pool, adm: adm, notices: notifier, ping: heartbeat.Ping,
		findings: security.NewStore(pool, cfg.Alert.PublicURL), log: log.With("job", "server-health")}
	protection := security.NewStore(pool, cfg.Alert.PublicURL)
	w.stalled = func(ctx context.Context) (string, error) { return protection.Stalled(ctx, cfg.Alert.SecurityRules) }
	w.register(adm.Registry())
	logs := &security.Exporter{Store: w.findings, DB: db, Log: log.With("job", "security-logs"), Settings: func(ctx context.Context) (serversettings.Backup, error) {
		s, err := store.Get(ctx)
		return serversettings.BackupOf(cfg.Server.Backup, s, kr), err
	}}
	tasks := []leaderTask{{"server-health", w.run}, {"security-logs", logs.Run}}
	if days := cfg.Server.AuditRetentionDays; days > 0 {
		log.Info("audit log entries are deleted after a while", "days", days)
		tasks = append(tasks, leaderTask{"audit-retention", func(ctx context.Context) { pruneAuditLog(ctx, pool, days, log.With("job", "audit-retention")) }})
	}
	return tasks, nil
}

type serverWatch struct {
	env     config.Server
	keys    *secrets.Keyring
	store   serversettings.PGStore
	pool    *pgxpool.Pool
	adm     *admin.Server
	notices *sysnotice.Notifier
	ping    func(ctx context.Context, url string) error
	// findings is where a backup that cannot be restored becomes a finding.
	findings *security.Store
	log      *slog.Logger
	// stalled says what of the protection stands still (security.Store.Stalled).
	stalled func(ctx context.Context) (string, error)
	// stalledFor counts the minutes in a row that something did.
	stalledFor int

	beat      heartbeat.State
	loaded    bool
	lastError string

	pings       *prometheus.CounterVec
	lastPing    prometheus.Gauge
	lastBackup  prometheus.Gauge
	lastCopy    prometheus.Gauge
	backupBytes prometheus.Gauge
	lastTest    prometheus.Gauge
}

func (w *serverWatch) register(reg prometheus.Registerer) {
	gauge := func(name, help string) prometheus.Gauge {
		return prometheus.NewGauge(prometheus.GaugeOpts{Name: name, Help: help})
	}
	w.pings = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_heartbeat_pings_total",
		Help: "Requests to the heartbeat address by outcome; skipped = not made because openlog does not work."}, []string{"result"})
	for _, r := range []string{"ok", "error", "skipped"} {
		w.pings.WithLabelValues(r)
	}
	w.lastPing = gauge("openlog_heartbeat_last_success_timestamp_seconds", "When the heartbeat address last answered; 0 = never.")
	w.lastBackup = gauge("openlog_backup_last_success_timestamp_seconds", "Last good scheduled PostgreSQL backup; 0 = none.")
	w.lastCopy = gauge("openlog_backup_copy_last_success_timestamp_seconds", "Last scheduled PostgreSQL backup copied to S3; 0 = none.")
	w.backupBytes = gauge("openlog_backup_size_bytes", "Size of the last good scheduled PostgreSQL backup.")
	w.lastTest = gauge("openlog_backup_restore_test_last_success_timestamp_seconds", "Last backup that was restored as a test; 0 = none.")
	reg.MustRegister(w.pings, w.lastPing, w.lastBackup, w.lastCopy, w.backupBytes, w.lastTest)
}

func (w *serverWatch) run(ctx context.Context) {
	w.loaded = false // another leader may have written since
	t := time.NewTicker(heartbeat.Interval)
	defer t.Stop()
	for {
		rctx, cancel := context.WithTimeout(ctx, heartbeat.Interval-5*time.Second)
		w.once(rctx)
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (w *serverWatch) once(ctx context.Context) {
	instances, err := postgres.InstancesHealth(ctx, w.pool, healthWindow)
	if err != nil {
		if ctx.Err() == nil {
			w.log.Warn("cannot read which processes run", "err", err)
		}
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	problem := installationProblem(instances, w.adm.Problem(cctx))
	cancel()
	stalled := w.protection(ctx)
	if problem == "" {
		problem = stalled
	}
	w.heartbeat(ctx, problem)
	w.writes(ctx, instances)
	w.backup(ctx)
	w.securityLogs(ctx)
}

// protection says what of the rules, the evaluation of the sensors and the delivery of messages stands still, and tells people about it: the delivery may be what
// still works.
func (w *serverWatch) protection(ctx context.Context) string {
	if w.stalled == nil {
		return ""
	}
	sctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	msg, err := w.stalled(sctx)
	if err != nil {
		if ctx.Err() == nil {
			w.log.Warn("cannot tell whether the security rules are evaluated", "err", err)
		}
		return ""
	}
	// After openlog itself was down it catches up within a minute or two; that is no reason for a message.
	if msg == "" {
		w.stalledFor = 0
	} else if w.stalledFor++; w.stalledFor < 3 {
		return msg
	}
	n := sysnotice.Notice{Title: "openlog does not watch for attacks", Critical: true, Path: "/settings/server", Summary: "Security rules are evaluated and messages are delivered again."}
	if msg != "" {
		n.Level, n.Summary = 1, strings.ToUpper(msg[:1])+msg[1:]+". Look at the log of openlog-alert."
	}
	w.set(ctx, "protection", n)
	return msg
}

// installationProblem says why the installation does not work, "" when it does: data is accepted, and it is stored. One ready ingest
// instance is enough, because a load balancer uses it; every processor has to store, because each has its own part of the data.
func installationProblem(instances []postgres.InstanceHealth, self string) string {
	if self != "" {
		return self
	}
	var ingest, processors int
	var ingestProblem string
	for _, i := range instances {
		problem := ""
		if i.Problem != nil {
			problem = *i.Problem
		}
		all := i.Component == "openlog-allinone"
		if all || i.Component == "openlog-processor" {
			processors++
			if problem != "" {
				return i.InstanceID + ": " + problem
			}
		}
		if all || i.Component == "openlog-ingest" {
			if problem == "" {
				ingest++
			} else {
				ingestProblem = i.InstanceID + ": " + problem
			}
		}
	}
	switch {
	case processors == 0:
		return "no running processor: data is not stored"
	case ingest == 0 && ingestProblem != "":
		return ingestProblem
	case ingest == 0:
		return "no running ingest: data is not accepted"
	}
	return ""
}

func (w *serverWatch) heartbeat(ctx context.Context, problem string) {
	if !w.loaded {
		var s heartbeat.State
		if _, found, err := postgres.GetSystemState(ctx, w.pool, heartbeat.StateKey, &s); err == nil {
			w.loaded = true
			if found {
				w.beat = s
			}
		}
	}
	stored, err := w.store.Get(ctx)
	if err != nil {
		if w.env.HeartbeatURL == "" {
			w.log.Warn("cannot read the heartbeat settings", "err", err)
			return
		}
		stored = serversettings.Stored{}
	}
	h := serversettings.HeartbeatOf(w.env, stored, w.keys)
	now := time.Now().UTC()
	s := heartbeat.State{CheckedAt: now, LastSuccessAt: w.beat.LastSuccessAt, Problem: clipProblem(problem)}
	switch {
	case h.Err != nil:
		s.Error = "the stored address cannot be decrypted (OPENLOG_SECRETS_KEY changed?): enter it again"
	case h.URL == "":
	case problem != "":
		w.pings.WithLabelValues("skipped").Inc()
	default:
		if err := w.ping(ctx, h.URL); err != nil {
			w.pings.WithLabelValues("error").Inc()
			s.Error = err.Error()
		} else {
			w.pings.WithLabelValues("ok").Inc()
			s.LastSuccessAt = &now
		}
	}
	if s.LastSuccessAt != nil {
		w.lastPing.Set(float64(s.LastSuccessAt.Unix()))
	}
	if msg := s.Error + s.Problem; h.Source != serversettings.SourceDefault && msg != w.lastError {
		if msg != "" {
			w.log.Warn("heartbeat not sent", "host", h.Host, "problem", s.Problem, "error", s.Error)
		} else {
			w.log.Info("heartbeat sent again", "host", h.Host)
		}
		w.lastError = msg
	}
	w.beat = s
	if err := postgres.PutSystemState(ctx, w.pool, heartbeat.StateKey, s); err != nil && ctx.Err() == nil {
		w.log.Debug("cannot store the heartbeat status", "err", err)
	}
}

func clipProblem(s string) string {
	if r := []rune(s); len(r) > 500 {
		return string(r[:500]) + "…"
	}
	return s
}

// writes reports that data does not reach ClickHouse. The most frequent reason is a full disk.
func (w *serverWatch) writes(ctx context.Context, instances []postgres.InstanceHealth) {
	n := sysnotice.Notice{Title: "openlog cannot store data", Critical: true, Path: "/settings/storage",
		Summary: "Data is being stored again. What waited in Kafka is stored first."}
	seen := false
	for _, i := range instances {
		if i.Problem == nil || (i.Component != "openlog-allinone" && i.Component != "openlog-processor") {
			continue
		}
		seen = true
		for _, p := range strings.Split(*i.Problem, "; ") {
			if reason, ok := strings.CutPrefix(p, processor.HealthCheckName+": "); ok {
				n.Level = 1
				n.Summary = "New data is accepted and waits in Kafka, which keeps it for a limited time (24 hours by default). " + reason
			}
		}
	}
	// No processor that says something is no proof that writes work again.
	if !seen {
		return
	}
	w.set(ctx, "writes", n)
}

func (w *serverWatch) backup(ctx context.Context) {
	var s backup.State
	_, found, err := postgres.GetSystemState(ctx, w.pool, backup.StateKey, &s)
	if err != nil || !found {
		return // no openlog-updater makes backups here (Kubernetes, or it does not run)
	}
	if s.LastSuccessAt != nil {
		w.lastBackup.Set(float64(s.LastSuccessAt.Unix()))
	}
	if s.CopyLastSuccessAt != nil {
		w.lastCopy.Set(float64(s.CopyLastSuccessAt.Unix()))
	}
	w.backupBytes.Set(float64(s.SizeBytes))
	n := sysnotice.Notice{Title: "The last openlog backup is too old", Path: "/settings/server", Summary: "There is a current backup again."}
	if !s.Enabled {
		n.Summary = "Scheduled backups were switched off."
	}
	if msg := s.Stale(time.Now().UTC()); msg != "" {
		n.Level, n.Summary = 1, msg
	}
	w.set(ctx, "backup", n)

	if s.TestLastSuccessAt != nil {
		w.lastTest.Set(float64(s.TestLastSuccessAt.Unix()))
	}
	now := time.Now().UTC()
	untested, exposed := s.RestoreProblem(now), s.EncryptionProblem()
	n = sysnotice.Notice{Title: "The openlog backup could not be restored in a test", Path: "/settings/server", Summary: "The newest backup was restored in a test."}
	if !s.Enabled || !s.TestEnabled {
		n.Summary = "The weekly restore test was switched off."
	}
	if untested != "" {
		n.Level, n.Summary = 1, untested
	}
	w.set(ctx, "backup-restore", n)
	n = sysnotice.Notice{Title: "The encryption of the openlog backups does not help as it is", Path: "/settings/server", Summary: "The problem with the encrypted backups is over."}
	if exposed != "" {
		n.Level, n.Summary = 1, exposed
	}
	w.set(ctx, "backup-encryption", n)
	w.backupFindings(ctx, s, untested, exposed)
}

// backupFindings keeps the same two problems as findings of the organization that is told about problems of openlog.
func (w *serverWatch) backupFindings(ctx context.Context, s backup.State, untested, exposed string) {
	stored, err := w.store.Get(ctx)
	if err != nil {
		return
	}
	org, _, ok, err := w.notices.Organization(ctx, stored)
	if err != nil || !ok {
		return
	}
	states := map[string]string{}
	if untested != "" {
		state := security.InstallationRestoreUntested
		if s.TestError != "" && !s.TestSkipped {
			state = security.InstallationRestoreFailed
		}
		states[state] = untested
	}
	if exposed != "" {
		states[security.InstallationBackupExposed] = exposed
	}
	if err := w.findings.SyncInstallation(ctx, org, states); err != nil && ctx.Err() == nil {
		w.log.Warn("cannot store the findings about the backups", "err", err)
	}
}

func (w *serverWatch) securityLogs(ctx context.Context) {
	var s security.ExportState
	_, found, err := postgres.GetSystemState(ctx, w.pool, security.ExportStateKey, &s)
	if err != nil || !found {
		return
	}
	n := sysnotice.Notice{Title: "The security logs are not copied to S3", Path: "/settings/server", Summary: "The security logs are copied again."}
	if !s.Enabled {
		n.Summary = "The copy of the security logs was switched off."
	}
	if msg := s.Problem(time.Now().UTC()); msg != "" {
		n.Level, n.Summary = 1, msg
	}
	w.set(ctx, "security-logs", n)
}

func (w *serverWatch) set(ctx context.Context, key string, n sysnotice.Notice) {
	if err := w.notices.Set(ctx, key, n); err != nil && ctx.Err() == nil {
		w.log.Warn("cannot send a notice about openlog itself", "key", key, "err", err)
	}
}

// diskNotice describes the state of one ClickHouse disk.
func diskNotice(d diskspace.Disk, level, high int) sysnotice.Notice {
	gib := func(b uint64) string { return fmt.Sprintf("%.1f GiB", float64(b)/(1<<30)) }
	n := sysnotice.Notice{Level: level, Critical: level >= high, Path: "/settings/storage", Labels: map[string]string{"disk": d.Key()},
		Title: "The openlog disk is filling up"}
	n.Summary = fmt.Sprintf("ClickHouse disk %s is %.0f%% full: %s of %s free.", d.Key(), math.Floor(d.UsedPercent()), gib(d.Free), gib(d.Total))
	switch {
	case level <= 0:
		n.Summary += " It is below the warning level again."
	case n.Critical:
		n.Title = "The openlog disk is nearly full"
		n.Summary += " When it is full, no new data is stored. Free space, shorten the retention or add disk now."
	default:
		n.Summary += " Shorten the retention or add disk before it is full."
	}
	return n
}

// reportDisks hands the levels of a measurement to the notifier. It runs on every check: a message that could not be queued goes out with
// the next one.
func reportDisks(n *sysnotice.Notifier, log *slog.Logger) func(context.Context, diskspace.Snapshot) {
	return func(ctx context.Context, s diskspace.Snapshot) {
		for _, d := range s.Disks {
			if err := n.Set(ctx, "disk:"+d.Key(), diskNotice(d, s.Reported[d.Key()], s.Levels.High)); err != nil && ctx.Err() == nil {
				log.Warn("cannot send a notice about a filling disk", "host", d.Host, "disk", d.Name, "err", err)
			}
		}
	}
}

// ---- audit log retention ----

const auditPruneBatch = 5000

// pruneAuditLog deletes audit log entries older than days (OPENLOG_AUDIT_RETENTION_DAYS), and says so in the audit log.
func pruneAuditLog(ctx context.Context, pool *pgxpool.Pool, days int, log *slog.Logger) {
	for {
		n, err := pruneAuditOnce(ctx, pool, days)
		switch {
		case err != nil && ctx.Err() == nil:
			log.Warn("cannot delete old audit log entries", "err", err)
		case n > 0:
			log.Info("old audit log entries deleted", "entries", n, "older_than_days", days)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

func pruneAuditOnce(ctx context.Context, pool *pgxpool.Pool, days int) (int64, error) {
	var total int64
	for {
		tag, err := pool.Exec(ctx, `DELETE FROM audit_log WHERE id IN (
			SELECT id FROM audit_log WHERE created_at < now() - make_interval(days => $1) ORDER BY id LIMIT $2)`, days, auditPruneBatch)
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
		if tag.RowsAffected() < auditPruneBatch {
			break
		}
	}
	if total == 0 {
		return 0, nil
	}
	details, _ := json.Marshal(map[string]any{"entries": total, "older_than_days": days})
	_, err := pool.Exec(ctx, `INSERT INTO audit_log (actor_email, action, target_type, target_id, details)
		VALUES ('openlog-audit-retention', 'audit_log.pruned', 'installation', 'audit_log', $1::jsonb)`, string(details))
	return total, err
}
