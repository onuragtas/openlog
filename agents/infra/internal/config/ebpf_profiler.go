package config

import (
	"fmt"
	"regexp"
	"time"
)

// eBPF profiler modes (EBPFProfilerConfig.Mode).
const (
	EBPFProfilerModeOff    = "off"
	EBPFProfilerModeManual = "manual"
	EBPFProfilerModeAuto   = "auto"
	// EBPFProfilerModeUpdate keeps current what is installed, whoever installed it, and never installs it.
	EBPFProfilerModeUpdate = "update"
)

// EBPFProfilerVersionAgent tracks the infra agent's own version.
const EBPFProfilerVersionAgent = "agent"

const (
	// DefaultEBPFProfilerRoot is ebpf_profiler.install_root, the same path the .deb and .rpm use: one profiler
	// per host, whoever installed it. Which of the two owns it is decided by the marker file, not the path.
	DefaultEBPFProfilerRoot = "/opt/openlog/ebpf-profiler"
	// DefaultEBPFProfilerHealthCheckAfter is ebpf_profiler.health_check_after.
	DefaultEBPFProfilerHealthCheckAfter = 2 * time.Minute
)

// EBPFProfilerConfig configures keeping the whole-host CPU profiler current (docs/contracts/ebpf-profiler.md §8,
// D-149, D-191). An installation made by the .deb or .rpm is kept current too: the package's files stay as they are,
// newer versions go next to them.
type EBPFProfilerConfig struct {
	// Mode: update (default: keep an installed one current, never install it), auto (also install it), manual
	// (report only) or off (what this agent installed is removed; a package is left at its own version).
	Mode string `yaml:"mode"`
	// Version: "agent" (the infra agent's version; default) or a SemVer version.
	Version string `yaml:"version"`
	// RemoteConfig lets agent sync override the settings above (default true).
	RemoteConfig bool `yaml:"remote_config"`
	// HealthCheckAfter is the time between an installation and its health check (default 2m, at least 10s).
	HealthCheckAfter Duration `yaml:"health_check_after"`
	// InstallRoot is the installation directory. The privileged step only uses it from a configuration file
	// that only root can change.
	InstallRoot string `yaml:"install_root"`
}

func defaultEBPFProfiler() EBPFProfilerConfig {
	return EBPFProfilerConfig{
		Mode: EBPFProfilerModeUpdate, Version: EBPFProfilerVersionAgent, RemoteConfig: true,
		HealthCheckAfter: Duration(DefaultEBPFProfilerHealthCheckAfter), InstallRoot: DefaultEBPFProfilerRoot,
	}
}

// shippedProfilerMode is the mode line of the config.yaml that the packages installed up to 0.1.177. It was the default of its time and nobody's decision.
var shippedProfilerMode = regexp.MustCompile(`(?m)^ebpf_profiler:[^\n]*\n  mode: auto +# auto = install/upgrade where no package owns it; manual = report only; off = remove the managed install\r?$`)

// applyShipped reads a section nobody touched as the default. Otherwise every host with such a file would get a profiler, also where somebody removed it.
func (p *EBPFProfilerConfig) applyShipped(file []byte) {
	if p.Mode == EBPFProfilerModeAuto && shippedProfilerMode.Match(file) {
		p.Mode = EBPFProfilerModeUpdate
	}
}

// validate checks the section called name.
func (p *EBPFProfilerConfig) validate(name string) []error {
	var errs []error
	switch p.Mode {
	case EBPFProfilerModeOff, EBPFProfilerModeManual, EBPFProfilerModeUpdate, EBPFProfilerModeAuto:
	default:
		errs = append(errs, fmt.Errorf("%s.mode must be %q, %q, %q or %q", name, EBPFProfilerModeOff, EBPFProfilerModeManual, EBPFProfilerModeUpdate, EBPFProfilerModeAuto))
	}
	if p.Version == "" {
		errs = append(errs, fmt.Errorf("%s.version must be %q or a version", name, EBPFProfilerVersionAgent))
	}
	if d := time.Duration(p.HealthCheckAfter); d < 10*time.Second {
		errs = append(errs, fmt.Errorf("%s.health_check_after must be at least 10s", name))
	}
	if p.InstallRoot == "" {
		errs = append(errs, fmt.Errorf("%s.install_root must not be empty", name))
	}
	return errs
}
