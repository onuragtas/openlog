// Package config loads and validates the agent configuration file
// (/etc/openlog-infra-agent/config.yaml), see docs/plan/05-infra-agent.md §8.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"gopkg.in/yaml.v3"
)

// DefaultPath, DefaultInstallRoot and the other default paths are defined per OS in paths_unix.go and paths_windows.go.

// Duration is a time.Duration that unmarshals from Go duration strings.
type Duration time.Duration

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if err := n.Decode(&s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("line %d: invalid duration %q", n.Line, s)
	}
	*d = Duration(v)
	return nil
}

// D returns the value as time.Duration.
func (d Duration) D() time.Duration { return time.Duration(d) }

// Config is the full agent configuration.
type Config struct {
	LicenseKey        string             `yaml:"license_key"`
	Endpoint          string             `yaml:"endpoint"`
	Interval          Duration           `yaml:"interval"`
	InventoryInterval Duration           `yaml:"inventory_interval"`
	StateDir          string             `yaml:"state_dir"`
	LogLevel          string             `yaml:"log_level"`
	Host              HostConfig         `yaml:"host"`
	Collectors        Collectors         `yaml:"collectors"`
	Inventory         InventoryConfig    `yaml:"inventory"`
	Discovery         DiscoveryConfig    `yaml:"discovery"`
	Buffer            BufferConfig       `yaml:"buffer"`
	Export            ExportConfig       `yaml:"export"`
	ProcessMetrics    ProcessMetrics     `yaml:"process_metrics"`
	Containers        Containers         `yaml:"containers"`
	Logs              LogsConfig         `yaml:"logs"`
	Integrations      IntegrationsConfig `yaml:"integrations"`
	Prometheus        PrometheusConfig   `yaml:"prometheus"`    // prometheus.go
	SQLChecks         []SQLCheck         `yaml:"sql_checks"`    // sqlchecks.go
	CustomChecks      CustomChecks       `yaml:"custom_checks"` // customchecks.go
	Update            UpdateConfig       `yaml:"update"`
	Release           ReleaseConfig      `yaml:"release"`
	PHPForwarder      PHPForwarder       `yaml:"php_forwarder"`
	PHPAgent          PHPAgentConfig     `yaml:"php_agent"`      // php_agent.go
	JavaAgent         JavaAgentConfig    `yaml:"java_agent"`     // java_agent.go
	EBPFProfiler      EBPFProfilerConfig `yaml:"ebpf_profiler"`  // ebpf_profiler.go
	SecurityAgent     EBPFProfilerConfig `yaml:"security_agent"` // security_agent.go
	Kubernetes        KubernetesConfig   `yaml:"kubernetes"`     // kubernetes.go
}

// PHPForwarder configures the php_forwarder module (docs/contracts/php-agent.md §6).
type PHPForwarder struct {
	// Enabled: nil (unset) = enabled while discovery finds a PHP runtime; an explicit value wins.
	Enabled *bool `yaml:"enabled"`
	// Socket is the unix datagram socket path; empty disables the unix listener (UDP only).
	Socket string `yaml:"socket"`
	// SocketGroup: "" or "auto" = openlog-php (created by the privileged reconcile step), falling back to the first
	// existing of www-data, nginx, apache, php-fpm; or a group name / numeric gid.
	SocketGroup string `yaml:"socket_group"`
	// GrantPoolUsers: nil/true = the privileged reconcile step adds PHP-FPM pool users (and the Apache/nginx user) to
	// openlog-php; false = never (only honored from a root-owned configuration, like every privileged setting).
	GrantPoolUsers *bool `yaml:"grant_pool_users"`
	// SocketMode is "0660" (default) or "0666" (any local user may send).
	SocketMode        string   `yaml:"socket_mode"`
	UDPListen         string   `yaml:"udp_listen"`
	MaxPendingTraces  int      `yaml:"max_pending_traces"`
	ReassemblyTimeout Duration `yaml:"reassembly_timeout"`
}

// Mode returns the socket file mode.
func (p PHPForwarder) Mode() os.FileMode {
	if p.SocketMode == "0666" {
		return 0o666
	}
	return 0o660
}

func (p *PHPForwarder) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if p.Socket != "" {
		if !isAbsPath(p.Socket) {
			add("php_forwarder.socket must be an absolute path")
		}
		if len(p.Socket) > 107 {
			add("php_forwarder.socket must be at most 107 bytes (unix socket path limit)")
		}
	}
	if p.Socket == "" && p.UDPListen == "" && (p.Enabled == nil || *p.Enabled) {
		add("php_forwarder: socket or udp_listen must be set")
	}
	if p.SocketMode != "0660" && p.SocketMode != "0666" {
		add("php_forwarder.socket_mode must be \"0660\" or \"0666\"")
	}
	if p.UDPListen != "" {
		if _, port, err := net.SplitHostPort(p.UDPListen); err != nil || port == "" || port == "0" {
			add("php_forwarder.udp_listen must be host:port (e.g. 127.0.0.1:18127)")
		}
	}
	if p.MaxPendingTraces < 1 || p.MaxPendingTraces > 1_000_000 {
		add("php_forwarder.max_pending_traces must be between 1 and 1000000")
	}
	if d := p.ReassemblyTimeout.D(); d < 100*time.Millisecond || d > 5*time.Minute {
		add("php_forwarder.reassembly_timeout must be between 100ms and 5m")
	}
	return errs
}

// UpdateConfig configures agent self-update (docs/contracts/releases-updates.md §3).
type UpdateConfig struct {
	// Enabled allows applying updates ordered by the backend. Sync (version reporting) runs regardless.
	Enabled bool `yaml:"enabled"`
	// InstallRoot holds versions/<v>/ and the current symlink.
	InstallRoot string `yaml:"install_root"`
}

// ReleaseConfig configures release verification.
type ReleaseConfig struct {
	// TrustedKeysFile adds base64 Ed25519 public keys (one per line) to the compiled-in keys.
	TrustedKeysFile string `yaml:"trusted_keys_file"`
}

// ProcessMetrics configures per-process metrics for the top processes.
type ProcessMetrics struct {
	Enabled    bool `yaml:"enabled"`
	TopNCPU    int  `yaml:"top_n_cpu"`
	TopNMemory int  `yaml:"top_n_memory"`
}

// Containers configures container inventory (Docker Engine API, CRI) and cgroup v2 metrics.
type Containers struct {
	Enabled bool `yaml:"enabled"`
	// DockerSocket is a host path, resolved under host.root_path.
	DockerSocket string `yaml:"docker_socket"`
	// CRISockets are host paths of CRI runtime sockets (containerd, CRI-O); empty disables CRI listing.
	CRISockets []string `yaml:"cri_sockets"`
	// Images reads, once per image, which packages the images of the running Docker containers contain.
	Images bool `yaml:"images"`
}

// LogsConfig configures log collection from files and journald.
type LogsConfig struct {
	Enabled           bool `yaml:"enabled"`
	AutoFromDiscovery bool `yaml:"auto_from_discovery"`
	MaskSecrets       bool `yaml:"mask_secrets"`
	ParseSeverity     bool `yaml:"parse_severity"`
	// JoinContinuations groups a stack trace into one record when no multiline_start applies: an
	// indented or "at …" line continues the record before it (semantic-conventions §4.1).
	//
	// Off by default, and deliberately: holding a record until the next line costs up to a second of
	// delivery latency, and a container's stdout and stderr records can change order relative to each
	// other. A configured multiline_start pays the same price knowingly; every other installation should
	// not pay it without asking.
	JoinContinuations bool            `yaml:"join_continuations"`
	PollInterval      Duration        `yaml:"poll_interval"`
	StartAt           string          `yaml:"start_at"`
	MaxLineBytes      int             `yaml:"max_line_bytes"`
	RateLimitLines    int             `yaml:"rate_limit_lines"`
	Files             []LogFile       `yaml:"files"`
	Journald          JournaldInput   `yaml:"journald"`
	UnifiedLog        UnifiedLogInput `yaml:"unified_log"`       // macOS (platform.go)
	WindowsEventLog   EventLogInput   `yaml:"windows_event_log"` // Windows (platform.go)
	Containers        ContainerLogs   `yaml:"containers"`
}

// Container log sources (logs.containers.source).
const (
	ContainerLogSourceAuto = "auto" // json-file log when readable, else the Docker Engine API
	ContainerLogSourceFile = "file"
	ContainerLogSourceAPI  = "api"
)

// ContainerLogs configures automatic collection of container stdout/stderr (Docker).
type ContainerLogs struct {
	Enabled bool `yaml:"enabled"`
	// Source: auto, file (json-file logs only) or api (GET /containers/{id}/logs).
	Source         string           `yaml:"source"`
	MaxContainers  int              `yaml:"max_containers"`
	RateLimitLines int              `yaml:"rate_limit_lines"`
	Include        []ContainerMatch `yaml:"include"`
	Exclude        []ContainerMatch `yaml:"exclude"`
	// DockerDir is the host path of Docker's containers directory, used to find json-file
	// logs when the Docker Engine API is not accessible.
	DockerDir string `yaml:"docker_containers_dir"`
}

// ContainerMatch selects containers; every non-empty field must match (globs, filepath.Match syntax).
type ContainerMatch struct {
	Name           string `yaml:"name"`
	Image          string `yaml:"image"`
	ComposeProject string `yaml:"compose_project"`
	ComposeService string `yaml:"compose_service"`
	// Label is "key" (label present) or "key=value" (value is a glob).
	Label string `yaml:"label"`
	// MultilineStart (include items only) is the regex of a record's first line for matching containers;
	// the container label openlog.logs.multiline takes precedence.
	MultilineStart string `yaml:"multiline_start"`
}

func (m ContainerMatch) empty() bool {
	return m.Name == "" && m.Image == "" && m.ComposeProject == "" && m.ComposeService == "" && m.Label == ""
}

// LogFile is one file tailing input.
type LogFile struct {
	Path           string   `yaml:"path"`
	Exclude        []string `yaml:"exclude"`
	MultilineStart string   `yaml:"multiline_start"`
	// IncludeLines are regular expressions: when there are any, only records that match one of them leave the host.
	IncludeLines []string          `yaml:"include_lines"`
	Attributes   map[string]string `yaml:"attributes"`
}

// JournaldInput configures reading the systemd journal through journalctl.
type JournaldInput struct {
	Enabled        bool     `yaml:"enabled"`
	JournalctlPath string   `yaml:"journalctl_path"`
	Units          []string `yaml:"units"`
	Priority       string   `yaml:"priority"`
}

// HostConfig describes how the host is seen and labelled.
type HostConfig struct {
	RootPath        string            `yaml:"root_path"`
	ExtraAttributes map[string]string `yaml:"extra_attributes"`
	// CloudMetadata is "auto" (default) or "off": ask the cloud instance metadata service once at
	// start-up for provider, instance type, region and lifecycle (semantic-conventions §1). "off"
	// skips the probe entirely, e.g. on a machine whose metadata address is used for something else.
	CloudMetadata string `yaml:"cloud_metadata"`
	// Identity is "auto" (default) or "off": keep an Ed25519 key in state_dir and sign every request
	// with it (docs/contracts/host-identity.md). "off" is for agents whose state_dir does not survive
	// a restart: each new key would need an administrator's approval.
	Identity string `yaml:"identity"`
}

// IdentityEnabled reports whether requests are signed with the host key.
func (h HostConfig) IdentityEnabled() bool { return h.Identity != "off" }

// CloudMetadataEnabled reports whether the instance metadata probe should run.
func (h HostConfig) CloudMetadataEnabled() bool { return h.CloudMetadata != "off" }

// Collectors toggles metric collectors.
type Collectors struct {
	CPU        bool `yaml:"cpu"`
	Memory     bool `yaml:"memory"`
	Load       bool `yaml:"load"`
	Filesystem bool `yaml:"filesystem"`
	Disk       bool `yaml:"disk"`
	Network    bool `yaml:"network"`
	Uptime     bool `yaml:"uptime"`
	Processes  bool `yaml:"processes"`
	// Sensors reads /sys/class/hwmon (temperatures, fans, voltages, power); Linux only.
	Sensors bool `yaml:"sensors"`
	// MaxSensors bounds the readings of one collection (0 = the default 200): a chassis with many drives
	// and power supplies exposes hundreds, and each reading is a series.
	MaxSensors int `yaml:"max_sensors"`
}

// InventoryConfig toggles inventory collection.
type InventoryConfig struct {
	Enabled bool `yaml:"enabled"`
	// Neighbors reports the other machines this host's kernel already knows: private addresses in its neighbour table and at the other
	// end of its open connections (Linux, D-179). Nothing is sent to find them.
	Neighbors bool `yaml:"neighbors"`
}

// DiscoveryConfig configures the discovery rule engine.
type DiscoveryConfig struct {
	Enabled  bool   `yaml:"enabled"`
	RulesDir string `yaml:"rules_dir"`
}

// BufferConfig configures the on-disk retry buffer.
type BufferConfig struct {
	Dir      string `yaml:"dir"`
	MaxBytes int64  `yaml:"max_bytes"`
}

// ExportConfig tunes the OTLP/HTTP exporter.
type ExportConfig struct {
	Timeout         Duration `yaml:"timeout"`
	MaxRequestBytes int      `yaml:"max_request_bytes"`
}

// Default returns a configuration with all defaults applied.
func Default() *Config { return DefaultFor(runtime.GOOS) }

// DefaultFor returns the defaults of an agent running on goos (linux, darwin, windows; D-104).
func DefaultFor(goos string) *Config {
	c := &Config{
		Interval:          Duration(10 * time.Second),
		InventoryInterval: Duration(time.Hour),
		StateDir:          DefaultStateDir,
		LogLevel:          "info",
		Host:              HostConfig{RootPath: "/", CloudMetadata: "auto"},
		Collectors: Collectors{
			CPU: true, Memory: true, Load: true, Filesystem: true,
			Disk: true, Network: true, Uptime: true, Processes: true, Sensors: true,
		},
		Inventory: InventoryConfig{Enabled: true, Neighbors: true},
		Discovery: DiscoveryConfig{Enabled: true, RulesDir: DefaultRulesDir},
		Buffer:    BufferConfig{Dir: DefaultBufferDir, MaxBytes: 256 << 20},
		Export:    ExportConfig{Timeout: Duration(15 * time.Second), MaxRequestBytes: 4 << 20},

		ProcessMetrics: ProcessMetrics{Enabled: true, TopNCPU: 20, TopNMemory: 20},
		Containers: Containers{Enabled: true, Images: true, DockerSocket: "/var/run/docker.sock",
			CRISockets: []string{"/run/containerd/containerd.sock", "/run/k3s/containerd/containerd.sock", "/var/run/crio/crio.sock"}},
		Logs: LogsConfig{
			Enabled: true, ParseSeverity: true, PollInterval: Duration(time.Second), StartAt: "end",
			MaxLineBytes: 64 << 10, RateLimitLines: 2000,
			Journald: JournaldInput{JournalctlPath: "journalctl"},
			Containers: ContainerLogs{
				Enabled: true, Source: ContainerLogSourceAuto, MaxContainers: 100, RateLimitLines: 1000,
				DockerDir: "/var/lib/docker/containers",
			},
		},
		Integrations: defaultIntegrations(),
		Prometheus:   defaultPrometheus(),
		Update:       UpdateConfig{Enabled: true, InstallRoot: DefaultInstallRoot},
		PHPForwarder: PHPForwarder{
			Socket: DefaultPHPSocket, SocketGroup: "auto", SocketMode: "0660",
			MaxPendingTraces: 10000, ReassemblyTimeout: Duration(5 * time.Second),
		},
		PHPAgent:     defaultPHPAgent(),
		JavaAgent:    defaultJavaAgent(),
		EBPFProfiler: defaultEBPFProfiler(), SecurityAgent: defaultSecurityAgent(),
		Kubernetes: defaultKubernetes(),
	}
	applyPlatformDefaults(c, goos)
	return c
}

// Load reads path (if it exists or !allowMissing), applies environment
// overrides and returns the configuration. It does not validate.
func Load(path string, allowMissing bool) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := Parse(data, cfg); err != nil {
			return nil, fmt.Errorf("config %s: %w", path, err)
		}
	case allowMissing && errors.Is(err, fs.ErrNotExist):
	default:
		return nil, fmt.Errorf("config: %w", err)
	}
	cfg.ApplyEnv(os.Getenv)
	return cfg, nil
}

// Parse decodes YAML into cfg, rejecting unknown keys.
func Parse(data []byte, cfg *Config) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	cfg.EBPFProfiler.applyShipped(data)
	return nil
}

// ApplyEnv applies OPENLOG_LICENSE_KEY and OPENLOG_ENDPOINT overrides.
func (c *Config) ApplyEnv(getenv func(string) string) {
	if v := getenv("OPENLOG_LICENSE_KEY"); v != "" {
		c.LicenseKey = v
	}
	if v := getenv("OPENLOG_ENDPOINT"); v != "" {
		c.Endpoint = v
	}
	c.Kubernetes.applyEnv(getenv)
}

// Validate checks the configuration. When requireExport is false (e.g. -once),
// the endpoint and license key may be empty.
func (c *Config) Validate(requireExport bool) error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if requireExport {
		if c.LicenseKey == "" {
			add("license_key is required (or set OPENLOG_LICENSE_KEY)")
		}
		if c.Endpoint == "" {
			add("endpoint is required (or set OPENLOG_ENDPOINT)")
		}
	}
	if c.Endpoint != "" {
		u, err := url.Parse(c.Endpoint)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			add("endpoint %q must be an http(s) URL", c.Endpoint)
		}
	}
	if c.Interval.D() < time.Second {
		add("interval must be at least 1s (got %s)", c.Interval.D())
	}
	if c.InventoryInterval.D() < c.Interval.D() {
		add("inventory_interval (%s) must not be shorter than interval (%s)", c.InventoryInterval.D(), c.Interval.D())
	}
	if c.Host.RootPath == "" || !isAbsPath(c.Host.RootPath) {
		add("host.root_path must be an absolute path")
	}
	switch c.Host.CloudMetadata {
	case "", "auto", "off":
	default:
		add("host.cloud_metadata must be auto or off (got %q)", c.Host.CloudMetadata)
	}
	switch c.Host.Identity {
	case "", "auto", "off":
	default:
		add("host.identity must be auto or off (got %q)", c.Host.Identity)
	}
	if c.StateDir == "" {
		add("state_dir must not be empty")
	}
	if c.Buffer.MaxBytes < 0 {
		add("buffer.max_bytes must be >= 0")
	}
	if c.Buffer.MaxBytes > 0 && c.Buffer.Dir == "" {
		add("buffer.dir must be set when buffer.max_bytes > 0")
	}
	if c.Export.Timeout.D() <= 0 {
		add("export.timeout must be positive")
	}
	if c.Export.MaxRequestBytes < 64<<10 {
		add("export.max_request_bytes must be at least 65536")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		add("log_level must be one of debug, info, warn, error")
	}
	if c.ProcessMetrics.TopNCPU < 0 || c.ProcessMetrics.TopNMemory < 0 {
		add("process_metrics.top_n_cpu and top_n_memory must be >= 0")
	}
	if c.Containers.Enabled && !isAbsPath(c.Containers.DockerSocket) {
		add("containers.docker_socket must be an absolute path")
	}
	for i, s := range c.Containers.CRISockets {
		if c.Containers.Enabled && !isAbsPath(s) {
			add("containers.cri_sockets[%d] must be an absolute path", i)
		}
	}
	if !isAbsPath(c.Update.InstallRoot) {
		add("update.install_root must be an absolute path")
	}
	if c.Release.TrustedKeysFile != "" && !isAbsPath(c.Release.TrustedKeysFile) {
		add("release.trusted_keys_file must be an absolute path")
	}
	errs = append(errs, c.Logs.validate()...)
	errs = append(errs, c.Integrations.validate()...)
	errs = append(errs, c.Prometheus.validate()...)
	errs = append(errs, validateSQLChecks(c.SQLChecks)...)
	errs = append(errs, c.CustomChecks.validate()...)
	errs = append(errs, c.PHPForwarder.validate()...)
	errs = append(errs, c.PHPAgent.validate()...)
	errs = append(errs, c.JavaAgent.validate()...)
	errs = append(errs, c.EBPFProfiler.validate("ebpf_profiler")...)
	errs = append(errs, c.SecurityAgent.validate("security_agent")...)
	errs = append(errs, c.Kubernetes.validate(os.Getenv)...)
	for k := range c.Host.ExtraAttributes {
		if k == "" {
			add("host.extra_attributes contains an empty key")
		}
	}
	return errors.Join(errs...)
}

var journalPriorities = map[string]bool{
	"emerg": true, "alert": true, "crit": true, "err": true, "warning": true, "notice": true, "info": true, "debug": true,
	"0": true, "1": true, "2": true, "3": true, "4": true, "5": true, "6": true, "7": true,
}

func (l *LogsConfig) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if l.PollInterval.D() < 100*time.Millisecond || l.PollInterval.D() > time.Minute {
		add("logs.poll_interval must be between 100ms and 1m")
	}
	if l.StartAt != "end" && l.StartAt != "beginning" {
		add("logs.start_at must be end or beginning")
	}
	if l.MaxLineBytes < 256 || l.MaxLineBytes > 4<<20 {
		add("logs.max_line_bytes must be between 256 and 4194304")
	}
	if l.RateLimitLines < 0 {
		add("logs.rate_limit_lines must be >= 0 (0 = unlimited)")
	}
	for i, f := range l.Files {
		if !isAbsPath(f.Path) {
			add("logs.files[%d].path must be an absolute path or glob", i)
		} else if _, err := filepath.Match(f.Path, ""); err != nil {
			add("logs.files[%d].path: invalid glob %q", i, f.Path)
		}
		for _, e := range f.Exclude {
			if _, err := filepath.Match(e, ""); err != nil {
				add("logs.files[%d].exclude: invalid glob %q", i, e)
			}
		}
		if f.MultilineStart != "" {
			if _, err := regexp.Compile(f.MultilineStart); err != nil {
				add("logs.files[%d].multiline_start: %v", i, err)
			}
		}
		for _, p := range f.IncludeLines {
			if re, err := regexp.Compile(p); err != nil {
				add("logs.files[%d].include_lines: %v", i, err)
			} else if re.MatchString("") {
				add("logs.files[%d].include_lines: %q matches every line", i, p)
			}
		}
	}
	if c := l.Containers; c.Enabled {
		switch c.Source {
		case ContainerLogSourceAuto, ContainerLogSourceFile, ContainerLogSourceAPI:
		default:
			add("logs.containers.source must be auto, file or api")
		}
		if c.MaxContainers < 1 || c.MaxContainers > 1000 {
			add("logs.containers.max_containers must be between 1 and 1000")
		}
		if c.RateLimitLines < 0 {
			add("logs.containers.rate_limit_lines must be >= 0 (0 = unlimited)")
		}
		if !isAbsPath(c.DockerDir) {
			add("logs.containers.docker_containers_dir must be an absolute path")
		}
		for name, list := range map[string][]ContainerMatch{"include": c.Include, "exclude": c.Exclude} {
			for i, m := range list {
				if m.empty() {
					add("logs.containers.%s[%d] must set name, image, compose_project, compose_service or label", name, i)
				}
				for _, g := range []string{m.Name, m.Image, m.ComposeProject, m.ComposeService, m.Label} {
					if _, err := filepath.Match(g, ""); err != nil {
						add("logs.containers.%s[%d]: invalid glob %q", name, i, g)
					}
				}
				if m.MultilineStart != "" {
					if name == "exclude" {
						add("logs.containers.exclude[%d]: multiline_start is only allowed in include", i)
					} else if _, err := regexp.Compile(m.MultilineStart); err != nil {
						add("logs.containers.include[%d].multiline_start: %v", i, err)
					}
				}
			}
		}
	}
	errs = append(errs, l.validatePlatformInputs()...)
	if l.Journald.Enabled {
		if l.Journald.JournalctlPath == "" {
			add("logs.journald.journalctl_path must not be empty")
		}
		if p := l.Journald.Priority; p != "" && !journalPriorities[p] {
			add("logs.journald.priority must be a syslog level name (emerg..debug) or 0..7")
		}
	}
	return errs
}
