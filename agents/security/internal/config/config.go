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

	maxDecoys = 50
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
	// Programs reports which programs the services run (program-origin.md).
	Programs    bool
	QueueBytes  int64
	CPUPercent  float64
	MemoryBytes int64
}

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
	for _, d := range strings.FieldsFunc(get("OPENLOG_SECURITY_DECOYS"), func(r rune) bool { return r == ',' }) {
		if d = strings.TrimSpace(d); d == "" {
			continue
		}
		if !filepath.IsAbs(d) || filepath.Clean(d) != d || len(c.Decoys) == maxDecoys {
			return c, fmt.Errorf("OPENLOG_SECURITY_DECOYS: at most %d absolute paths, separated by commas", maxDecoys)
		}
		c.Decoys = append(c.Decoys, d)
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
