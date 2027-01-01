package ebpfprofiler

import (
	"fmt"
	"path/filepath"

	lib "github.com/onuragtas/openlog/libs/release"
)

// Component is a program of its own that the infra agent installs and keeps current on Linux: its own release artifact, root, unit and account. The
// profiler was the first; the security sensor (docs/contracts/security-sensor.md §8) is handled by the same code, so that there is one verification, one
// switch and one rollback.
type Component struct {
	// Name is the release component; Title what log lines call it.
	Name, Title string
	// Binary and Unit are paths inside a version directory.
	Binary, UnitFile string
	UnitName         string
	// StateSubdir is below state_dir, StatusFile in the infra agent's install root.
	StateSubdir, StatusFile string
	// Contract names the document that says what this is.
	Contract string
	// Account is created when it does not exist. The packages do that in their preinstall script; "" = the operator's business.
	Account string
	// TakesOverPackage: an installation made by the .deb or .rpm is kept current too. Its files stay where they are: new versions go next to them, and the way
	// back from a version that does not run is the packaged one.
	TakesOverPackage bool
	// OptOutName is the marker in the configuration directory with which a host refuses the component.
	OptOutName string
}

// OptOut is the path of the marker in the directory of config.yaml.
func (c Component) OptOut(configDir string) string {
	return filepath.Join(configDir, c.orProfiler().OptOutName)
}

// Profiler is the whole-host CPU profiler.
var Profiler = Component{Name: lib.ComponentEBPFProfiler, Title: "profiler", Binary: BinaryRel, UnitFile: UnitRel, UnitName: UnitName,
	StateSubdir: StateSubdir, StatusFile: StatusFile, Contract: "ebpf-profiler.md", OptOutName: OptOutFile}

// SecurityAgent is the security sensor.
var SecurityAgent = Component{TakesOverPackage: true, Name: lib.ComponentSecurityAgent, Title: "security sensor", Binary: "openlog-security-agent",
	UnitFile: "packaging/systemd/openlog-security-agent.service", UnitName: "openlog-security-agent.service", StateSubdir: "security-agent",
	StatusFile: "security-agent-status.json", Contract: "security-sensor.md", Account: "openlog-security",
	OptOutName: "no-security-agent"}

func (c Component) orProfiler() Component {
	if c.Name == "" {
		return Profiler
	}
	return c
}

// TopDir is the release tarball's top-level directory.
func (c Component) TopDir(version, osName, arch string) string {
	return fmt.Sprintf("openlog-%s_%s_%s_%s", c.Name, version, osName, arch)
}
