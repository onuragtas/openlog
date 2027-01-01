// Package config resolves the sensor's settings (docs/contracts/security-sensor.md §8).
//
// The sensor runs next to the infra agent: it signs with that agent's host key, so it also takes the license key, the endpoint and the
// state directory from that agent's configuration. The environment overrides them. There is nothing else an operator has to fill in.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

// Defaults.
const (
	DefaultInfraConfig = "/etc/openlog-infra-agent/config.yaml"
	DefaultInfraState  = "/var/lib/openlog-infra-agent"
	DefaultRuntimeDir  = "/run/openlog-infra-agent"
	DefaultStateDir    = "/var/lib/openlog-security-agent"
	DefaultQueueBytes  = 64 << 20
	DefaultCPUPercent  = 2.0
	DefaultMemoryBytes = 100 << 20

	maxDecoys  = 50
	maxWatched = 100
	maxGuarded = 100
)

// Config is the resolved configuration.
type Config struct {
	Endpoint   string
	LicenseKey string
	// IdentityDir holds the host key of the infra agent.
	IdentityDir string
	// RuntimeDir is where the infra agent publishes the host id.
	RuntimeDir string
	StateDir   string
	LogLevel   string
	Timeout    time.Duration
	// Processes and Connections switch the kernel events off when false. Files are always watched.
	Processes, Connections bool
	// Checks looks at how the host is set up (posture). Decoys are files nobody has a reason to open.
	Checks bool
	Decoys []string
	// Watched are files and directories of which every change is reported.
	Watched []string
	// Guarded are files that only some programs may open.
	Guarded []Guarded
	// BackupHours is the age from which the newest backup is too old; 0 = judged by how often backups came.
	BackupHours int
	// Programs reports which programs the services run (program-origin.md).
	Programs    bool
	QueueBytes  int64
	CPUPercent  float64
	MemoryBytes int64
}

// Guarded is a file, or a preset that names several, and the programs that may open it: a name such as java, or a path.
type Guarded struct {
	// Preset is "" for a single file. Path is the file, or the directory of the preset, "" = the usual ones.
	Preset, Path string
	Programs     []string
}

// PresetJenkins are the files with which every password kept in Jenkins can be read.
const PresetJenkins = "jenkins"

type infraYAML struct {
	LicenseKey string `yaml:"license_key"`
	Endpoint   string `yaml:"endpoint"`
	StateDir   string `yaml:"state_dir"`
}

// Load reads the infra agent's configuration and the environment. A sensor without a key or an endpoint is refused rather than started: it would
// watch a host and tell nobody.
func Load(getenv func(string) string) (Config, error) {
	c := Config{IdentityDir: filepath.Join(DefaultInfraState, hostidentity.Subdir), RuntimeDir: DefaultRuntimeDir, StateDir: DefaultStateDir, LogLevel: "info",
		Timeout: 20 * time.Second, Processes: true, Connections: true, Checks: true, Programs: true, QueueBytes: DefaultQueueBytes, CPUPercent: DefaultCPUPercent, MemoryBytes: DefaultMemoryBytes}
	get := func(name string) string { return strings.TrimSpace(getenv(name)) }

	file, explicit := DefaultInfraConfig, false
	if v := get("OPENLOG_INFRA_CONFIG"); v != "" {
		file, explicit = v, true
	}
	b, err := os.ReadFile(file)
	switch {
	case err == nil:
		var y infraYAML
		if err := yaml.Unmarshal(b, &y); err != nil {
			return c, fmt.Errorf("%s is not valid YAML", file) // the error would quote the file, which holds the license key
		}
		c.LicenseKey, c.Endpoint = strings.TrimSpace(y.LicenseKey), strings.TrimSpace(y.Endpoint)
		if y.StateDir != "" {
			c.IdentityDir = filepath.Join(y.StateDir, hostidentity.Subdir)
		}
	case explicit || !errors.Is(err, fs.ErrNotExist):
		return c, fmt.Errorf("configuration of the infra agent: %w", err)
	}
	for name, to := range map[string]*string{"OPENLOG_LICENSE_KEY": &c.LicenseKey, "OPENLOG_ENDPOINT": &c.Endpoint, "OPENLOG_IDENTITY_DIR": &c.IdentityDir,
		"OPENLOG_INFRA_RUNTIME_DIR": &c.RuntimeDir, "OPENLOG_STATE_DIR": &c.StateDir, "OPENLOG_LOG_LEVEL": &c.LogLevel} {
		if v := get(name); v != "" {
			*to = v
		}
	}
	for name, to := range map[string]*bool{"OPENLOG_SECURITY_PROCESSES": &c.Processes, "OPENLOG_SECURITY_CONNECTIONS": &c.Connections,
		"OPENLOG_SECURITY_CHECKS": &c.Checks, "OPENLOG_SECURITY_PROGRAMS": &c.Programs} {
		if v := get(name); v != "" {
			if *to, err = strconv.ParseBool(v); err != nil {
				return c, fmt.Errorf("%s: must be true or false", name)
			}
		}
	}
	if v := get("OPENLOG_SECURITY_QUEUE_MB"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 || n > 10240 {
			return c, errors.New("OPENLOG_SECURITY_QUEUE_MB: must be between 1 and 10240")
		}
		c.QueueBytes = n << 20
	}
	if v := get("OPENLOG_SECURITY_CPU_PERCENT"); v != "" {
		if c.CPUPercent, err = strconv.ParseFloat(v, 64); err != nil || !(c.CPUPercent >= 0.1 && c.CPUPercent <= 100) {
			return c, errors.New("OPENLOG_SECURITY_CPU_PERCENT: must be between 0.1 and 100")
		}
	}
	for _, l := range []struct {
		name string
		to   *[]string
		max  int
	}{{"OPENLOG_SECURITY_DECOYS", &c.Decoys, maxDecoys}, {"OPENLOG_SECURITY_WATCH", &c.Watched, maxWatched}} {
		for _, d := range list(get(l.name), ',') {
			if !cleanPath(d) || len(*l.to) == l.max {
				return c, fmt.Errorf("%s: at most %d absolute paths, separated by commas", l.name, l.max)
			}
			*l.to = append(*l.to, d)
		}
	}
	for _, d := range c.Watched {
		// The sensor does not read the hashes of passwords, and /proc and /sys are no files.
		if slices.Contains([]string{"/", "/etc/shadow", "/etc/shadow-", "/etc/gshadow", "/etc/gshadow-", "/proc", "/sys", "/dev"}, d) || strings.HasPrefix(d, "/proc/") || strings.HasPrefix(d, "/sys/") || strings.HasPrefix(d, "/dev/") {
			return c, fmt.Errorf("OPENLOG_SECURITY_WATCH: %s cannot be watched", d)
		}
	}
	for _, g := range list(get("OPENLOG_SECURITY_GUARD"), ',') {
		x, err := parseGuarded(g)
		if err != nil || len(c.Guarded) == maxGuarded {
			return c, fmt.Errorf("OPENLOG_SECURITY_GUARD: %q: must be jenkins, jenkins:/directory or /file=program|program", g)
		}
		c.Guarded = append(c.Guarded, x)
	}
	if v := get("OPENLOG_SECURITY_BACKUP_HOURS"); v != "" {
		if c.BackupHours, err = strconv.Atoi(v); err != nil || c.BackupHours < 1 || c.BackupHours > 24*366 {
			return c, errors.New("OPENLOG_SECURITY_BACKUP_HOURS: must be between 1 and 8784")
		}
	}
	if c.LicenseKey == "" {
		return c, fmt.Errorf("no license key: set license_key in %s or OPENLOG_LICENSE_KEY", file)
	}
	u, err := url.Parse(c.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return c, fmt.Errorf("no usable endpoint: set endpoint in %s or OPENLOG_ENDPOINT", file)
	}
	c.Endpoint = strings.TrimRight(c.Endpoint, "/")
	return c, nil
}

func list(s string, by rune) []string {
	var out []string
	for _, v := range strings.FieldsFunc(s, func(r rune) bool { return r == by }) {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func cleanPath(p string) bool { return filepath.IsAbs(p) && filepath.Clean(p) == p }

// parseGuarded reads "/file=java|restic", "jenkins", "jenkins:/srv/jenkins" and "jenkins=restic". Java may read the files of Jenkins whatever else is named.
func parseGuarded(s string) (Guarded, error) {
	what, programs, _ := strings.Cut(s, "=")
	g := Guarded{Path: strings.TrimSpace(what), Programs: list(programs, '|')}
	if preset, dir, _ := strings.Cut(g.Path, ":"); preset == PresetJenkins {
		g.Preset, g.Path, g.Programs = preset, dir, append(g.Programs, "java")
		if dir == "" {
			return g, nil
		}
	}
	if !cleanPath(g.Path) || len(g.Programs) == 0 {
		return g, errors.New("not a file and its programs")
	}
	for _, p := range g.Programs {
		if strings.Contains(p, "/") && !cleanPath(p) {
			return g, errors.New("not a program")
		}
	}
	return g, nil
}
