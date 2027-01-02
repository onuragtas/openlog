// Package agent wires collectors, discovery, exporter and buffer together and
// runs the collection schedule.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"path"
	"path/filepath"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/agents/infra/internal/buffer"
	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/internal/containers"
	"github.com/onuragtas/openlog/agents/infra/internal/discovery"
	"github.com/onuragtas/openlog/agents/infra/internal/exporter"
	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
	"github.com/onuragtas/openlog/agents/infra/internal/ids"
	"github.com/onuragtas/openlog/agents/infra/internal/integrations"
	"github.com/onuragtas/openlog/agents/infra/internal/inventory"
	"github.com/onuragtas/openlog/agents/infra/internal/logs"
	"github.com/onuragtas/openlog/agents/infra/internal/metrics"
	"github.com/onuragtas/openlog/agents/infra/internal/phpforwarder"
	"github.com/onuragtas/openlog/agents/infra/internal/promscrape"
	"github.com/onuragtas/openlog/agents/infra/internal/resource"
	"github.com/onuragtas/openlog/agents/infra/internal/selfmon"
	"github.com/onuragtas/openlog/agents/infra/internal/sqlcheck"
	"github.com/onuragtas/openlog/agents/infra/rules"
	"github.com/onuragtas/openlog/libs/release/hostidentity"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

// MaxInterval caps automatic interval growth by the resource budget check.
const MaxInterval = 60 * time.Second

// cpuBudget is the fraction of one CPU the agent may use on average.
const cpuBudget = 0.01

// budgetWindow is the minimum sustained period before the interval is raised.
const budgetWindow = 60 * time.Second

// shutdownTimeout bounds how long pending payloads are flushed on shutdown
// before the remainder is persisted to the disk buffer.
const shutdownTimeout = 5 * time.Second

// LoadRules returns the embedded catalog overlaid with rules from dir.
func LoadRules(dir string) ([]*discovery.Rule, error) {
	base, err := discovery.LoadFS(rules.FS, "embedded")
	if err != nil {
		return nil, err
	}
	extra, err := discovery.LoadDir(dir)
	if err != nil {
		return nil, err
	}
	return discovery.Merge(base, extra), nil
}

// Agent is the running host agent.
type Agent struct {
	// selfTestStep runs between the metrics and the inventory of SelfTest (tests).
	selfTestStep func()

	cfg     *config.Config
	version string
	log     *slog.Logger
	fs      *hostfs.FS
	stats   *selfmon.Stats
	hostID  string
	// identity signs requests as this host; nil when host.identity is off or no key could be stored (identity.go).
	identity *hostidentity.Key

	res     *resourcepb.Resource
	metrics *metrics.Set
	inv     *inventory.Collector
	engine  *discovery.Engine
	exp     *exporter.Exporter
	buf     *buffer.Buffer
	pipe    *pipeline
	ctr     *containers.Source
	logs    *logs.Manager
	integ   *integrations.Manager
	prom    *promscrape.Manager // nil when prometheus.enabled is false (prometheus.go)
	checks  *sqlcheck.Manager   // nil without sql_checks
	php     *phpModule          // nil unless exporting
	k8s     *k8sNode            // nil outside Kubernetes node mode (kubernetes.go)

	// apm_hint.status of PHP services in the last inventory snapshot ("active" = true).
	apmActive bool

	// Integration status fingerprint of the last inventory snapshot.
	statusFP      uint64
	statusPending bool
	// servicesFP is the last published service map; zero means nothing has been published yet.
	servicesFP uint64
	// remoteApplied is set by agent sync when a remote integration config was
	// applied: the next settled status change is sent without statusSnapshotGap.
	remoteApplied atomic.Bool

	interval      time.Duration
	lastInventory time.Time
	fingerprint   uint64

	// Resource budget: time spent collecting (not exporting) since budgetStart.
	budgetStart time.Time
	collectCost time.Duration

	shutdownTimeout time.Duration

	// Now is the clock for sample timestamps; replaceable in tests.
	Now func() time.Time

	// Test hooks.
	onCollect func(scheduled time.Time)
	onEnqueue func(signal exporter.Signal, items int)
}

// New builds an agent. The buffer and exporter are only created when
// forExport is true (i.e. not for -once).
func New(cfg *config.Config, version string, log *slog.Logger, forExport bool) (*Agent, error) {
	now := time.Now()
	a := &Agent{
		cfg: cfg, version: version, log: log,
		fs:       hostfs.New(cfg.Host.RootPath),
		stats:    selfmon.New(now),
		interval: cfg.Interval.D(),
		Now:      time.Now,

		budgetStart:     now,
		shutdownTimeout: shutdownTimeout,
	}
	hostID, persisted, err := resource.HostID(a.fs, cfg.StateDir)
	if a.fs.NativeOS() {
		hostID, persisted, err = resource.NativeHostID(cfg.StateDir) // macOS, Windows (D-104)
	}
	if err != nil || !persisted {
		log.Warn("host.id could not be persisted; a new id will be generated on restart", "error", err)
	}
	a.hostID = hostID
	if forExport {
		if err := resource.PublishHostID(resource.RuntimeDir, hostID); err != nil {
			log.Debug("host.id not published for APM agents", "error", err)
		}
		a.identity = loadIdentity(cfg, hostID, persisted && err == nil, log)
	}
	var info resource.Info
	if a.fs.NativeOS() {
		info = resource.DetectNative(hostID, version, hostAttributes(cfg))
	} else {
		info = resource.Detect(a.fs, hostID, version, hostAttributes(cfg)) // php_agent.go
	}
	// Cloud instance facts: one bounded probe of the instance metadata service at start-up
	// (semantic-conventions §1). A machine that is not in a cloud gets no cloud attributes; the
	// probe cannot delay start-up by more than resource.CloudProbeTimeout and never fails hard.
	if cfg.Host.CloudMetadataEnabled() {
		info.Cloud = resource.DetectCloud(context.Background(), resource.CloudHint(a.fs))
		if info.Cloud.Detected() {
			log.Info("cloud instance facts detected", "provider", info.Cloud.Provider, "instance_type", info.Cloud.InstanceType,
				"region", info.Cloud.Region, "lifecycle", info.Cloud.Lifecycle)
		}
	}
	a.res = info.Proto()
	a.stats.SetCollectionInterval(a.interval)
	if cfg.Containers.Enabled {
		a.ctr = containers.NewSource(a.fs, cfg.Containers.DockerSocket)
		a.ctr.CRISockets = cfg.Containers.CRISockets
		a.ctr.Permission = func() { a.stats.PermissionDenied("containers") }
	}
	a.metrics = metrics.NewSet(a.fs, cfg, a.stats, log, a.ctr)
	a.k8s = a.setupKubernetes(forExport)
	a.inv = &inventory.Collector{FS: a.fs, Stats: a.stats, Log: log, SystemdBus: a.fs.Path(inventory.SystemdBusSocket), Neighbors: cfg.Inventory.Neighbors}
	if a.ctr != nil {
		a.inv.Containers = func() ([]inventory.Container, error) {
			cs, err := a.ctr.List(context.Background(), a.interval/2)
			if errors.Is(err, containers.ErrNoRuntime) {
				return nil, nil
			}
			return cs, err
		}
		if cfg.Containers.Images {
			a.inv.Images = &inventory.Images{Source: a.ctr}
		}
	}
	if cfg.Discovery.Enabled {
		rs, err := LoadRules(cfg.Discovery.RulesDir)
		if err != nil {
			return nil, fmt.Errorf("discovery rules: %w", err)
		}
		a.engine = discovery.NewEngine(rs)
		a.integ = integrations.NewManager(integrations.Options{
			Config: &cfg.Integrations, Integrations: Registry(cfg, a.ctr), Rules: rs,
			FS: a.fs, Log: log.With("component", "integrations"), Stats: a.stats, Resource: a.res,
			AgentName: resource.AgentName, AgentVersion: version, HostName: resource.Hostname(a.fs),
			// Read at startup (also by -once, so it reports what the service card will say);
			// written only when agent sync delivers a new config.
			RemoteStatePath: filepath.Join(cfg.StateDir, integrations.RemoteStateFile),
		})
	}
	a.prom = a.setupPrometheus()
	if len(cfg.SQLChecks) > 0 {
		a.checks = sqlcheck.NewManager(cfg.SQLChecks, log.With("component", "sql_checks"))
	}
	for _, w := range cfg.Warnings() {
		log.Warn("configuration warning", "warning", w)
	}
	if forExport {
		a.exp = exporter.New(cfg.Endpoint, cfg.LicenseKey, version, cfg.Export.Timeout.D())
		a.exp.Identity = a.identity
		a.buf, err = buffer.Open(cfg.Buffer.Dir, cfg.Buffer.MaxBytes)
		if err != nil {
			return nil, err
		}
		a.stats.SetBufferBytes(a.buf.Bytes())
		a.pipe = newPipeline(a.exp, a.buf, a.stats, log)
		pc := cfg.PHPForwarder
		phpLog := log.With("component", "php_forwarder")
		a.php = &phpModule{cfg: pc, fs: a.fs, log: phpLog, fwd: phpforwarder.New(phpforwarder.Options{
			Socket: pc.Socket, SocketGroup: pc.SocketGroup, SocketMode: pc.Mode(), UDPListen: pc.UDPListen,
			MaxPendingTraces: pc.MaxPendingTraces, ReassemblyTimeout: pc.ReassemblyTimeout.D(),
			MaxBatchBytes: cfg.Export.MaxRequestBytes / 2, HostResource: a.res, Stats: a.stats, Log: phpLog,
			Emit:     func(td *tracepb.TracesData, spans int) { a.enqueue(exporter.SignalTraces, spans, td) },
			EmitLogs: func(ld *logspb.LogsData) { a.enqueue(exporter.SignalLogs, 1, ld) },
		})}
		lc := cfg.Logs
		// Container logs need container support (containers.enabled).
		lc.Containers.Enabled = lc.Containers.Enabled && cfg.Containers.Enabled
		if lc.Enabled && (len(lc.Files) > 0 || lc.Journald.Enabled || lc.UnifiedLog.Enabled || lc.WindowsEventLog.Enabled || (lc.AutoFromDiscovery && cfg.Discovery.Enabled) || lc.Containers.Enabled) {
			var ctrSrc logs.ContainerSource
			if a.ctr != nil {
				ctrSrc = a.ctr
			}
			a.logs = logs.New(logs.Options{
				Containers: ctrSrc,
				Config:     lc, FS: a.fs, StateDir: cfg.StateDir, Resource: a.res, Scope: a.scope(),
				Emit: func(ld *logspb.LogsData, records int, ack func()) {
					parts := exporter.SplitLogs(ld, cfg.Export.MaxRequestBytes)
					for i, part := range parts {
						var partAck func()
						if i == len(parts)-1 {
							partAck = ack // FIFO delivery: the last part settles the batch
						}
						a.enqueueAck(exporter.SignalLogs, countRecords(part), part, partAck)
					}
				},
				Paused:        a.pipe.backlogged,
				Log:           log.With("component", "logs"),
				MaxBatchBytes: cfg.Export.MaxRequestBytes / 2,
			})
		}
	}
	return a, nil
}

// Stats returns the self-telemetry counters (shared with the update manager).
func (a *Agent) Stats() *selfmon.Stats { return a.stats }

// Identity is the key requests are signed with, or nil (identity.go).
func (a *Agent) Identity() *hostidentity.Key { return a.identity }

// HostID returns the resolved host.id.
func (a *Agent) HostID() string { return a.hostID }

// HostName returns the host name as seen through host.root_path.
func (a *Agent) HostName() string { return resource.Hostname(a.fs) }

// IntegrationsConfigRevision is the remote integration config revision reported in agent sync.
func (a *Agent) IntegrationsConfigRevision() string {
	if a.integ == nil {
		return ""
	}
	return a.integ.RemoteRevision()
}

// ApplyRemoteIntegrations applies a remote integration config received by agent sync
// (safe to call from the sync goroutine).
func (a *Agent) ApplyRemoteIntegrations(rc *config.RemoteIntegrations) {
	if a.integ != nil && a.integ.SetRemote(rc) {
		a.remoteApplied.Store(true)
	}
}

// OnExportSuccess registers fn to run after every payload the ingest accepted. It must be set
// before Run and must not block.
func (a *Agent) OnExportSuccess(fn func()) {
	if a.pipe != nil {
		a.pipe.onSent = fn
	}
}

// SelfTest runs every metric collector and the inventory/discovery collection once without
// sending anything (used by -self-test before an update is switched on).
//
// The metrics have to come before ctx ends. An inventory that is still running by then says something about the machine and not about the
// program, so it passes and slow is true: the test shares the CPU and memory limits of the agent that runs it, and a busy host with many
// processes and packages would otherwise never get a new version. What breaks later is found by the confirmation after the switch.
func (a *Agent) SelfTest(ctx context.Context) (slow bool, err error) {
	done, collected := make(chan error, 1), make(chan struct{})
	go func() {
		now := a.Now()
		ms := a.metrics.Collect(now)
		if len(ms) == 0 {
			done <- errors.New("metric collectors produced no metrics")
			return
		}
		close(collected)
		if a.selfTestStep != nil {
			a.selfTestStep()
		}
		ld, _, err := a.CollectInventory(now)
		if err == nil {
			_, err = proto.Marshal(ld)
		}
		done <- err
	}()
	select {
	case err := <-done:
		return false, err
	case <-ctx.Done():
	}
	select {
	case <-collected:
		return true, nil
	default:
		return false, ctx.Err()
	}
}

func (a *Agent) scope() *commonpb.InstrumentationScope {
	return &commonpb.InstrumentationScope{Name: resource.AgentName, Version: a.version}
}

// CollectMetrics gathers one metrics sample.
func (a *Agent) CollectMetrics(now time.Time) *metricspb.MetricsData {
	md := &metricspb.MetricsData{ResourceMetrics: []*metricspb.ResourceMetrics{{
		Resource:     a.res,
		ScopeMetrics: []*metricspb.ScopeMetrics{{Scope: a.scope(), Metrics: a.metrics.Collect(now)}},
	}}}
	if a.integ != nil {
		// Integration samples collected since the previous round (one resource per instance / entity).
		md.ResourceMetrics = append(md.ResourceMetrics, a.integ.Drain()...)
	}
	if a.prom != nil {
		// Scrapes since the previous round (one resource per scrape and target).
		md.ResourceMetrics = append(md.ResourceMetrics, a.prom.Drain()...)
	}
	if a.checks != nil {
		if ms := a.checks.Drain(); len(ms) > 0 {
			sm := md.ResourceMetrics[0].ScopeMetrics[0]
			sm.Metrics = append(sm.Metrics, ms...)
		}
	}
	return md
}

// CollectInventory gathers a full inventory snapshot including discovery.
func (a *Agent) CollectInventory(now time.Time) (*logspb.LogsData, []discovery.Service, error) {
	d := a.inv.Collect()
	items := d.Items()
	var services []discovery.Service
	if a.engine != nil {
		start := time.Now()
		services = a.engine.Discover(d)
		if a.integ != nil {
			// Without the runtime API (docker.sock permission denied) container ports and
			// addresses come from the containers' network namespaces and docker-proxy.
			a.integ.Reconcile(services, integrations.ProcessContainers(a.fs, d.Instances, d.Containers))
			a.integ.Annotate(services)
			a.statusFP, a.statusPending = a.integ.StatusFingerprint()
		}
		if a.php != nil {
			a.php.observe(services) // php_forwarder.enabled unset: runs while a PHP runtime is discovered
		}
		a.apmActive = a.php.active(time.Now())
		annotateAPMHints(services, a.apmActive)
		a.stats.SetCollectorDuration("discovery", time.Since(start))
		items = append(items, discovery.Items(services)...)
		a.metrics.SetServiceLookup(discovery.NewServiceIndex(services).Lookup)
		// Published for components that are not this agent (the eBPF profiler names CPU samples with it),
		// and only when the set actually changed. This runs inside the collection round, and the round is
		// held to a schedule, so stat-ing and reading a file every time for something that changes rarely
		// is work in the wrong place. A no-op when the runtime directory does not exist, and never fatal.
		entries := publishedServices(services)
		if fp := servicesFingerprint(entries); fp != a.servicesFP {
			if err := resource.PublishServices(resource.RuntimeDir, entries); err != nil {
				// Not recorded, so the next round tries again rather than assuming it landed.
				a.log.Debug("discovered services not published", "error", err)
			} else {
				a.servicesFP = fp
			}
		}
		if a.logs != nil {
			a.logs.SetDiscovered(DiscoveredLogs(services))
		}
	}
	snap := &inventory.Snapshot{ID: ids.NewV7(now), Time: now, Items: inventory.Normalize(items)}
	recs, err := snap.LogRecords(time.Now())
	if err != nil {
		return nil, nil, err
	}
	return &logspb.LogsData{ResourceLogs: []*logspb.ResourceLogs{{
		Resource:  a.res,
		ScopeLogs: []*logspb.ScopeLogs{{Scope: a.scope(), LogRecords: recs}},
	}}}, services, nil
}

// Once collects one round and writes it as JSON without sending anything.
func (a *Agent) Once(ctx context.Context, w io.Writer) error {
	// Prime counters so that utilization gauges have a delta. Inventory runs
	// in between so that process metrics carry openlog.discovery.id.
	a.metrics.Collect(a.Now())
	ld, services, err := a.CollectInventory(a.Now())
	if err != nil {
		return err
	}
	if a.integ != nil {
		// Run every integration once and snapshot again so that the statuses
		// reflect the real collection result.
		a.integ.CollectOnce(ctx)
		if ld, services, err = a.CollectInventory(a.Now()); err != nil {
			return err
		}
	}
	if a.prom != nil {
		a.prom.Refresh(ctx)
		a.prom.CollectOnce(ctx)
	}
	if a.checks != nil {
		a.checks.CollectOnce(ctx)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second):
	}
	md := a.CollectMetrics(a.Now())
	mo := protojson.MarshalOptions{UseProtoNames: false}
	mj, err := mo.Marshal(md)
	if err != nil {
		return err
	}
	lj, err := mo.Marshal(ld)
	if err != nil {
		return err
	}
	if services == nil {
		services = []discovery.Service{}
	}
	out := struct {
		Metrics            json.RawMessage     `json:"metrics"`
		Logs               json.RawMessage     `json:"logs"`
		DiscoveredServices []discovery.Service `json:"discovered_services"`
	}{mj, lj, services}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// Run collects on a fixed schedule until ctx is cancelled. Export runs in a
// separate goroutine, so a slow or unavailable ingest never delays sampling.
// On shutdown collection stops, pending payloads are flushed for up to
// shutdownTimeout and whatever remains is persisted to the disk buffer.
func (a *Agent) Run(ctx context.Context) error {
	a.log.Info("agent started", "version", a.version, "interval", a.interval, "root", a.fs.Root(),
		"rules", a.ruleCount(), "buffered_entries", a.buf.Len())
	a.budgetStart, a.collectCost = time.Now(), 0

	exportCtx, cancelExport := context.WithCancel(context.Background())
	defer cancelExport()
	draining := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		a.pipe.run(exportCtx, draining)
	}()

	logsCtx, cancelLogs := context.WithCancel(context.Background())
	logsDone := make(chan struct{})
	if a.logs != nil {
		go func() {
			defer close(logsDone)
			a.logs.Run(logsCtx)
		}()
	} else {
		close(logsDone)
	}

	if a.integ != nil {
		a.integ.Start(ctx)
	}
	if a.prom != nil {
		a.prom.Start(ctx)
	}
	if a.checks != nil {
		a.checks.Start(ctx)
	}
	// Kubernetes pod watch (node mode); stops with the log collection.
	a.k8s.start(logsCtx)
	a.php.arm() // explicit php_forwarder.enabled: true starts now; auto waits for the first discovery
	a.collectLoop(ctx)
	if a.integ != nil {
		a.integ.Stop()
	}
	if a.prom != nil {
		a.prom.Stop()
	}
	if a.checks != nil {
		a.checks.Stop()
	}
	a.php.shutdown() // pending PHP spans go into the export queue before it is drained
	cancelLogs()
	<-logsDone

	a.log.Info("agent stopping; flushing export queue", "timeout", a.shutdownTimeout)
	close(draining)
	timer := time.NewTimer(a.shutdownTimeout)
	select {
	case <-exited:
	case <-timer.C:
		cancelExport() // aborts an in-flight send; step persists it
		<-exited
	}
	timer.Stop()
	persisted := a.pipe.spillAll()
	if a.logs != nil {
		if err := a.logs.SaveState(); err != nil {
			a.log.Warn("log offsets not saved", "error", err)
		}
	}
	a.log.Info("agent stopped", "persisted_payloads", persisted, "buffered_entries", a.buf.Len())
	return nil
}

// collectLoop runs collection rounds on an absolute schedule (start + k·interval)
// so that the cadence does not drift. Rounds that overran are skipped, not queued.
func (a *Agent) collectLoop(ctx context.Context) {
	next := time.Now()
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if a.onCollect != nil {
			a.onCollect(time.Now())
		}
		a.collectRound()
		next = next.Add(a.interval)
		now := time.Now()
		if !next.After(now) {
			skipped := 0
			for !next.After(now) {
				next = next.Add(a.interval)
				skipped++
			}
			a.log.Warn("collection round overran the interval; skipping samples", "skipped", skipped)
		}
		timer.Reset(next.Sub(now))
	}
}

func (a *Agent) ruleCount() int {
	if a.engine == nil {
		return 0
	}
	return len(a.engine.Rules())
}

// Tick runs one collection round and then synchronously flushes pending
// payloads (used by tests; Run exports asynchronously).
func (a *Agent) Tick(ctx context.Context) {
	a.collectRound()
	if err := a.pipe.flush(ctx); err != nil {
		a.log.Warn("export failed; payloads kept for retry", "error", err)
	}
}

// collectRound collects metrics always and inventory when due, and enqueues
// the payloads. It never waits on the network.
func (a *Agent) collectRound() {
	start := time.Now()
	var enqueueTime time.Duration
	enqueue := func(signal exporter.Signal, items int, msg proto.Message) {
		t := time.Now()
		a.enqueue(signal, items, msg)
		enqueueTime += time.Since(t)
	}

	now := a.Now()
	md := a.CollectMetrics(now)
	enqueue(exporter.SignalMetrics, countPoints(md), md)
	if a.integ != nil {
		// Integration events since the previous round: database statement statistics, session samples and plans
		// (db-monitoring.md §3). They are OTLP log records the backend routes to its db_* tables.
		if rls := a.integ.DrainLogs(); len(rls) > 0 {
			for _, part := range exporter.SplitLogs(&logspb.LogsData{ResourceLogs: rls}, a.cfg.Export.MaxRequestBytes) {
				enqueue(exporter.SignalLogs, countRecords(part), part)
			}
		}
	}

	if a.cfg.Inventory.Enabled {
		// The snapshot time is taken right before inventory is collected: it is
		// the moment the snapshot describes, not when the round started.
		now = a.Now()
		fp := Fingerprint(a.fs)
		if a.fs.NativeOS() {
			fp = inventory.NativeFingerprint()
		}
		if a.ctr != nil {
			fp ^= a.ctr.Fingerprint() * 1099511628211
		}
		fp += a.inv.PackageListsRead()
		due := a.lastInventory.IsZero() || now.Sub(a.lastInventory) >= a.cfg.InventoryInterval.D()
		changed := !a.lastInventory.IsZero() && fp != a.fingerprint
		statusChanged := false
		if a.integ != nil && !a.lastInventory.IsZero() {
			// One snapshot as soon as every instance has a first result, then at most
			// one per statusSnapshotGap for later transitions.
			sfp, pending := a.integ.StatusFingerprint()
			statusChanged = sfp != a.statusFP && ((a.statusPending && !pending) || now.Sub(a.lastInventory) >= statusSnapshotGap)
			if !pending && a.remoteApplied.Load() {
				// A remote config was applied and every instance has a result again.
				statusChanged = statusChanged || sfp != a.statusFP
				a.remoteApplied.Store(false)
			}
		}
		// apm_hint.status of PHP services flips when spans start or stop arriving.
		apmChanged := a.engine != nil && !a.lastInventory.IsZero() && a.php.active(time.Now()) != a.apmActive
		if due || changed || statusChanged || apmChanged {
			if changed {
				a.log.Info("host change detected; sending inventory snapshot")
			} else if statusChanged && !due {
				a.log.Info("integration status changed; sending inventory snapshot")
			} else if apmChanged && !due {
				a.log.Info("apm agent status changed; sending inventory snapshot")
			}
			a.fingerprint, a.lastInventory = fp, now
			ld, _, err := a.CollectInventory(now)
			if err != nil {
				a.log.Error("inventory encoding failed", "error", err)
			} else {
				// Parts are enqueued in order; the snapshot-complete record is in the last one.
				for _, part := range exporter.SplitLogs(ld, a.cfg.Export.MaxRequestBytes) {
					enqueue(exporter.SignalLogs, countRecords(part), part)
				}
			}
		}
	}
	a.collectCost += time.Since(start) - enqueueTime
	a.checkBudget(time.Now())
}

func (a *Agent) enqueue(signal exporter.Signal, items int, msg proto.Message) {
	a.enqueueAck(signal, items, msg, nil)
}

func (a *Agent) enqueueAck(signal exporter.Signal, items int, msg proto.Message, ack func()) {
	data, err := proto.Marshal(msg)
	if err != nil {
		a.log.Error("payload encoding failed", "signal", signal, "error", err)
		a.stats.AddExportItems(string(signal), "dropped", items)
		if ack != nil {
			ack()
		}
		return
	}
	if a.onEnqueue != nil {
		a.onEnqueue(signal, items)
	}
	a.pipe.EnqueueAck(signal, items, data, ack)
}

// DiscoveredLogs lists the log globs of discovered services (deduplicated).
func DiscoveredLogs(services []discovery.Service) []logs.DiscoveredLog {
	seen := map[logs.DiscoveredLog]bool{}
	var out []logs.DiscoveredLog
	for _, s := range services {
		for _, p := range s.LogPaths {
			d := logs.DiscoveredLog{Path: p, DiscoveryID: s.RuleID}
			if !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}

// checkBudget doubles the interval when time spent collecting (excluding any
// export or network wait) stays above the CPU budget over a sustained window.
func (a *Agent) checkBudget(now time.Time) {
	elapsed := now.Sub(a.budgetStart)
	if elapsed < budgetWindow || elapsed < 6*a.interval {
		return
	}
	frac := float64(a.collectCost) / float64(elapsed)
	a.budgetStart, a.collectCost = now, 0
	if frac > cpuBudget && a.interval < MaxInterval {
		old := a.interval
		a.interval = min(a.interval*2, MaxInterval)
		a.stats.SetCollectionInterval(a.interval)
		if a.integ != nil {
			a.integ.SetSlowdown(float64(a.interval) / float64(a.cfg.Interval.D()))
		}
		if a.prom != nil {
			a.prom.SetSlowdown(float64(a.interval) / float64(a.cfg.Interval.D()))
		}
		if a.checks != nil {
			a.checks.SetSlowdown(float64(a.interval) / float64(a.cfg.Interval.D()))
		}
		a.log.Warn("resource budget exceeded; increasing collection interval",
			"collect_fraction", frac, "budget", cpuBudget, "old_interval", old, "new_interval", a.interval)
	}
}

// Interval returns the current (possibly budget-adjusted) interval.
func (a *Agent) Interval() time.Duration { return a.interval }

// Fingerprint is a cheap hash of signals that indicate inventory changes:
// package database mtimes, systemd unit directory mtimes and the listening port set.
func Fingerprint(fs *hostfs.FS) uint64 {
	h := fnv.New64a()
	stamp := func(p string) {
		if fi, err := fs.Stat(p); err == nil {
			fmt.Fprintf(h, "%s=%d/%d;", p, fi.ModTime().UnixNano(), fi.Size())
		}
	}
	for _, p := range append([]string{inventory.DpkgStatusPath, inventory.ApkInstalledPath}, inventory.RpmFingerprintPaths...) {
		stamp(p)
	}
	for _, dir := range inventory.UnitDirs {
		stamp(dir)
		if entries, err := fs.ReadDir(dir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					stamp(path.Join(dir, e.Name())) // *.wants changes on enable/disable
				}
			}
		}
	}
	fmt.Fprintf(h, "ports=%d", inventory.PortSetHash(fs))
	return h.Sum64()
}

func countPoints(md *metricspb.MetricsData) int {
	n := 0
	for _, rm := range md.ResourceMetrics {
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				switch d := m.Data.(type) {
				case *metricspb.Metric_Gauge:
					n += len(d.Gauge.DataPoints)
				case *metricspb.Metric_Sum:
					n += len(d.Sum.DataPoints)
				case *metricspb.Metric_Histogram:
					n += len(d.Histogram.DataPoints)
				case *metricspb.Metric_Summary:
					n += len(d.Summary.DataPoints)
				}
			}
		}
	}
	return n
}

func countRecords(ld *logspb.LogsData) int {
	n := 0
	for _, rl := range ld.ResourceLogs {
		for _, sl := range rl.ScopeLogs {
			n += len(sl.LogRecords)
		}
	}
	return n
}
