package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/admin"
	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/anomaly"
	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/quota"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/slo"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/synthetics"
	"github.com/onuragtas/openlog/internal/telegrambot"
	"github.com/onuragtas/openlog/internal/version"
)

// alertKeyring loads the channel secrets keyring (OPENLOG_SECRETS_KEY, OPENLOG_SECRETS_KEY_PREVIOUS).
func alertKeyring(cfg config.Config) (*secrets.Keyring, error) {
	return secrets.NewKeyring(cfg.Alert.SecretsKey, cfg.Alert.SecretsKeyPrevious)
}

// alertSender creates the notification sender (egress policy, global SMTP server).
func alertSender(cfg config.Config) *notify.Sender {
	s := cfg.Alert.SMTP
	return notify.NewSender(notify.Options{
		Timeout: cfg.Alert.DeliveryTimeout, BlockPrivate: cfg.Alert.BlockPrivateDestinations,
		UserAgent: "openlog-alert/" + version.String(),
		SMTP: notify.SMTPConfig{Host: s.Host, Port: s.Port, Username: s.Username, Password: s.Password, From: s.From,
			TLS: s.TLS, InsecureSkipVerify: s.InsecureSkipVerify},
	})
}

// startAlertAPI enables /api/v1/alerts/* on srv (docs/contracts/alerting.md). pool is nil in static auth mode, where
// alerting is not available.
func startAlertAPI(cfg config.Config, pool *pgxpool.Pool, srv *api.Server, apmSettings apm.SettingsStore, log *slog.Logger) error {
	if pool == nil {
		return nil
	}
	kr, err := alertKeyring(cfg)
	if err != nil {
		return err
	}
	if !kr.Configured() {
		log.Warn("OPENLOG_SECRETS_KEY is not set: alert notification channels cannot be created or tested")
	}
	var settings alert.ApdexSettingsFunc
	if apmSettings != nil {
		settings = apmSettings.List
	}
	srv.SetAlerts(alert.NewManager(alert.NewPGStore(pool), alert.ManagerOptions{
		Keys: kr, Sender: alertSender(cfg), PublicURL: cfg.Alert.PublicURL, MaxRulesPerOrg: cfg.Alert.MaxRulesPerOrg,
		Limits: alert.Limits{MaxSeries: cfg.Alert.MaxSeriesPerRule}, Delay: cfg.Alert.EvaluationDelay,
		QueryTimeout: cfg.Alert.QueryTimeout, DefaultApdexT: cfg.APM.DefaultApdexT, ApdexSettings: settings,
		ErrorStates: apm.PGErrorStates{Pool: pool}, SLOs: slo.NewPGStore(pool), TestNote: security.NewStore(pool, "").TestNote,
	}))
	srv.SetAnomalies(anomaly.NewStore(pool, cfg.Alert.PublicURL), cfg.Alert.Anomalies)
	return nil
}

// RunAlert runs the alert evaluator (rule leases, evaluation) and the notification dispatcher until ctx is done
// (openlog-alert, and openlog-allinone with OPENLOG_ALERT_ENABLED=true).
func RunAlert(ctx context.Context, cfg config.Config, adm *admin.Server, log *slog.Logger) error {
	log = log.With("component", "alert")
	if cfg.AuthMode != "postgres" {
		return errors.New("alerting requires OPENLOG_AUTH_MODE=postgres")
	}
	kr, err := alertKeyring(cfg)
	if err != nil {
		return err
	}
	if !kr.Configured() {
		log.Warn("OPENLOG_SECRETS_KEY is not set: notifications cannot be delivered (channel secrets cannot be decrypted)")
	}
	pool, err := OpenPostgres(ctx, cfg, "openlog-alert")
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.WaitReady(ctx, pool, log); err != nil {
		return err
	}
	adm.AddCheck("postgres", pool.Ping)
	conn, err := openClickHouse(ctx, cfg, cfg.ClickHouseDatabase, log)
	if err != nil {
		return err
	}
	defer conn.Close()
	db, closeDB, err := openQueryDB(ctx, cfg, conn, "alert", cfg.Alert.QueryTimeout, log)
	if err != nil {
		return err
	}
	defer closeDB()
	// Plan and organization query limits apply to evaluations too (usage.md §4.5, querylimits.go).
	catalog, err := quota.LoadCatalog(cfg.Usage)
	if err != nil {
		return err
	}
	startQueryLimits(ctx, cfg, pool, catalog, db, "alert", log)
	adm.AddCheck("clickhouse", db.Ping)

	store := alert.NewPGStore(pool)
	instance := instanceID()
	a := cfg.Alert
	leases := alert.NewLeaseManager(store, alert.LeaseOptions{Instance: instance, Version: version.String(), TTL: a.LeaseTTL,
		RenewInterval: a.LeaseRenewInterval, Log: log.With("job", "alert-leases"), Registerer: adm.Registry()})
	apmSettings := apm.PGSettings{Pool: pool}
	// Evaluation summaries (alert_evaluations): batched direct shard inserts, independent of the processor.
	var (
		summaries    alert.EvaluationSink
		writerDone   = make(chan struct{})
		stopWriter   = func() {}
		shardWriters = &lazyShardedInserter{bootstrap: conn, log: log.With("job", "alert-evaluation-history"),
			opts: clickhouse.ShardedOptions{Conn: clickhouse.OptionsFromConfig(cfg.Common), Database: cfg.ClickHouseDatabase,
				Cluster: cfg.ClickHouseCluster}}
	)
	shardWriters.opts.Conn.MaxConns = 2
	wctx, stopShards := context.WithCancel(context.WithoutCancel(ctx))
	defer stopShards()
	shardWriters.runCtx = wctx
	if a.EvaluationHistory {
		w := alert.NewEvaluationWriter(shardWriters, alert.EvaluationWriterOptions{Log: log.With("job", "alert-evaluation-history"),
			Registerer: adm.Registry()})
		summaries = w
		var hctx context.Context
		hctx, stopWriter = context.WithCancel(wctx)
		go func() { defer close(writerDone); w.Run(hctx) }()
	} else {
		close(writerDone)
	}
	defer shardWriters.close()
	ev := alert.NewEvaluator(store, leases, db, alert.EvaluatorOptions{
		Instance: instance, Delay: a.EvaluationDelay, MaxConcurrent: a.MaxConcurrentEvaluations, TenantMaxConcurrent: a.TenantMaxConcurrent,
		TenantPerMinute: a.TenantEvaluationsPerMinute, QueryTimeout: a.QueryTimeout, Limits: alert.Limits{MaxSeries: a.MaxSeriesPerRule},
		PublicURL: a.PublicURL, Log: log.With("job", "alert-evaluator"), Registerer: adm.Registry(),
		ApdexSettings: apmSettings.List, DefaultApdexT: cfg.APM.DefaultApdexT, Summaries: summaries,
		ErrorStates: apm.PGErrorStates{Pool: pool}, SLOs: slo.NewPGStore(pool),
	})
	disp := alert.NewDispatcher(store, alertSender(cfg), kr, alert.DispatcherOptions{
		Instance: instance, Workers: a.DispatchWorkers, DeliveryTimeout: a.DeliveryTimeout, MaxAttempts: a.DeliveryMaxAttempts,
		Log: log.With("job", "alert-dispatcher"), Registerer: adm.Registry(),
	})

	// Leases outlive the evaluator: they are released only after running evaluations have committed.
	leaseCtx, stopLeases := context.WithCancel(context.WithoutCancel(ctx))
	leasesDone := make(chan struct{})
	go func() { defer close(leasesDone); leases.Run(leaseCtx) }()
	var wg sync.WaitGroup
	wg.Add(6)
	// Sudden changes that nobody wrote a rule for (D-204).
	changes := anomaly.NewStore(pool, a.PublicURL)
	go func() {
		defer wg.Done()
		if a.Anomalies {
			anomaly.NewEngine(anomaly.Options{Instance: instance, Store: changes, DB: db, Insert: shardWriters, Delay: a.EvaluationDelay + 75*time.Second,
				Log: log.With("job", "anomalies"), Registerer: adm.Registry()}).Run(ctx)
		}
	}()
	go func() { defer wg.Done(); ev.Run(ctx) }()
	// Security rules and the timed work of findings (exceptions, digests); one more ClickHouse reader next to the alert rules.
	findingStore := security.NewStore(pool, a.PublicURL)
	findingStore.SetKeys(kr)
	findings := security.NewEngine(findingStore, security.ClickHouseLogs{DB: db}, security.EngineOptions{
		Context:    security.ClickHouseContext{DB: db},
		Addresses:  securityAddresses(cfg, findingStore, db, log),
		Sensor:     security.ClickHouseSensor{DB: db},
		Vulns:      security.ClickHouseVulns{DB: db},
		Libraries:  security.ClickHouseVulns{DB: db},
		OS:         security.ClickHouseOS{DB: db},
		SystemLogs: security.ClickHouseLogs{DB: db},
		Ports:      security.ClickHousePorts{DB: db},
		Machines:   security.ClickHouseMachines{DB: db},
		Images:     security.ClickHouseImages{DB: db},
		Exposure:   securityExposure(cfg, log), PublicAddresses: security.ClickHouseOS{DB: db},
		Instance: instance, RulesDisabled: !a.SecurityRules, Delay: a.EvaluationDelay, Log: log.With("job", "security"), Registerer: adm.Registry(),
		Deployments: hostdeploy.Finder{DB: db}.SecurityDeployments})
	reports := security.NewDMARCReader(findingStore, security.DMARCOptions{Instance: instance, Dial: scantarget.DialChecked(nil, mailServerAddr(cfg)),
		Log: log.With("job", "dmarc"), Registerer: adm.Registry()})
	go func() { defer wg.Done(); reports.Run(ctx) }()
	// Telegram channels with buttons (D-174); without one it only looks whether there is one.
	bots := telegrambot.New(telegrambot.Options{Instance: instance, Store: telegrambot.NewStore(pool, kr), Findings: findingStore, Sender: alertSender(cfg),
		PublicURL: a.PublicURL, Changes: security.ClickHouseChanges{DB: db}, Log: log.With("job", "telegram-buttons"), Registerer: adm.Registry()})
	bots.OfferChanges(changes)
	bots.OfferReviews() // reviews and questions with AI (D-177); openlog-api answers them
	go func() { defer wg.Done(); findings.Run(ctx) }()
	go func() { defer wg.Done(); bots.Run(ctx) }()
	go func() { defer wg.Done(); disp.Run(ctx) }()
	log.Info("alert evaluator and dispatcher started", "instance_id", instance, "lease_ttl", a.LeaseTTL,
		"evaluation_delay", a.EvaluationDelay, "secrets_key", kr.CurrentKeyID())
	<-ctx.Done()
	wg.Wait()
	stopWriter() // final flush after the last evaluation committed
	<-writerDone
	stopLeases()
	<-leasesDone
	return nil
}

// mailServerAddr decides which addresses the mail server with an organization's DMARC reports may have: public ones, and private ones where
// the operator lets checks reach those too. Never this machine itself or the metadata service of a cloud.
func mailServerAddr(cfg config.Config) func(netip.Addr) (netip.Addr, error) {
	check := scantarget.CheckPublicAddr
	if cfg.SyntheticsAllowPrivateNetworks() && !cfg.Alert.BlockPrivateDestinations {
		check = scantarget.CheckRegistryAddr
	}
	return func(a netip.Addr) (netip.Addr, error) {
		b, err := check(a)
		if err != nil { // the text of the scanner's check is about scans
			return b, fmt.Errorf("openlog may not connect to %s (OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS, OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS)", a)
		}
		return b, nil
	}
}

// securityAddresses is what openlog knows, and may ask, about the addresses in findings (security.md §13).
func securityExposure(cfg config.Config, log *slog.Logger) *security.ExposureIndex {
	if !cfg.Alert.SecurityLookups || cfg.Alert.SecurityExposureURL == "" {
		return nil
	}
	return &security.ExposureIndex{URL: cfg.Alert.SecurityExposureURL, UserAgent: "openlog", Log: log.With("job", "security-exposure")} // no version: whoever is asked need not know it
}

func securityAddresses(cfg config.Config, store *security.Store, db *query.DB, log *slog.Logger) *security.AddressBook {
	a := cfg.Alert
	return security.NewAddressBook(store, security.AddressBookOptions{Lookups: a.SecurityLookups, Owner: security.ClickHouseContext{DB: db}, UserAgent: "openlog/" + version.String(),
		Lists: security.AddressListURLs{Feodo: a.SecurityFeodoURL, Drop: a.SecurityDropURL, DropV6: a.SecurityDropV6URL, Tor: a.SecurityTorExitURL},
		Log:   log.With("job", "security-addresses")})
}

// lazyShardedInserter creates the direct-insert writer on the first insert, so openlog-alert starts (and
// evaluates) while ClickHouse or its topology is not available yet; failed inserts are retried by the caller.
type lazyShardedInserter struct {
	bootstrap clickhouse.Conn
	opts      clickhouse.ShardedOptions
	log       *slog.Logger
	runCtx    context.Context

	mu sync.Mutex
	w  *clickhouse.ShardedWriter
}

func (l *lazyShardedInserter) Insert(ctx context.Context, table string, keyColumns, columns []string, token string, rows [][]any) error {
	l.mu.Lock()
	if l.w == nil {
		w, err := clickhouse.NewShardedWriter(ctx, l.bootstrap, l.opts, l.log, nil) // no registry: processor metric names
		if err != nil {
			l.mu.Unlock()
			return err
		}
		l.w = w
		if l.runCtx != nil {
			go w.Run(l.runCtx) // topology refresh
		}
	}
	w := l.w
	l.mu.Unlock()
	return w.Insert(ctx, table, keyColumns, columns, token, rows)
}

func (l *lazyShardedInserter) close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.w != nil {
		l.w.Close()
	}
}

// RotatedSecrets is what rotate-secrets did, or with -check has left to do, for one kind of secret.
type RotatedSecrets struct {
	What                     string
	Rotated, Failed, Pending int
}

// RotateSecrets re-encrypts stored secrets with the current OPENLOG_SECRETS_KEY (openlog-alert rotate-secrets).
func RotateSecrets(ctx context.Context, cfg config.Config, check bool, log *slog.Logger) ([]RotatedSecrets, error) {
	kr, err := alertKeyring(cfg)
	if err != nil {
		return nil, err
	}
	pool, err := OpenPostgres(ctx, cfg, "openlog-alert-rotate")
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	if err := postgres.WaitReady(ctx, pool, log); err != nil {
		return nil, err
	}
	var out []RotatedSecrets
	for _, k := range []struct {
		what string
		fn   func() (int, int, int, error)
	}{
		{"channels", func() (int, int, int, error) { return alert.NewPGStore(pool).RotateSecrets(ctx, kr, check) }},
		{"synthetic checks", func() (int, int, int, error) { return synthetics.NewPGStore(pool, kr).SealHeaders(ctx, check) }},
		{"firewalls", func() (int, int, int, error) {
			st := security.NewStore(pool, "")
			st.SetKeys(kr)
			return st.RotateFirewallSecrets(ctx, check)
		}},
		{"AbuseIPDB keys", func() (int, int, int, error) {
			store := security.NewStore(pool, "")
			store.SetKeys(kr)
			return store.RotateAddressSecrets(ctx, check)
		}},
		{"settings of the server", func() (int, int, int, error) { return serversettings.PGStore{Pool: pool}.RotateSecrets(ctx, kr, check) }},
		{"keys of reviews with AI", func() (int, int, int, error) { return security.NewStore(pool, "").RotateReviewKeys(ctx, kr, check) }},
		{"two-factor sign-ins", func() (int, int, int, error) {
			return postgres.NewStore(pool).RotateTwoFactorSecrets(ctx, kr.CurrentKeyID(), check, func(userID, secret string) (string, error) {
				return auth.ResealTwoFactor(kr, userID, secret)
			})
		}},
	} {
		rotated, failed, pending, err := k.fn()
		out = append(out, RotatedSecrets{k.what, rotated, failed, pending})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}
