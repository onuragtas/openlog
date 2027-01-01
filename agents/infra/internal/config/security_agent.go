package config

// DefaultSecurityAgentRoot is security_agent.install_root, the path of the packages too (like DefaultEBPFProfilerRoot).
const DefaultSecurityAgentRoot = "/opt/openlog/security-agent"

// defaultSecurityAgent: the security sensor is installed and kept current only where somebody asked for it (docs/contracts/security-sensor.md §8). It can read every
// file of the host, and that is not for an agent to decide by itself. remote_config has no effect yet: the fleet has no settings for it.
func defaultSecurityAgent() EBPFProfilerConfig {
	c := defaultEBPFProfiler()
	c.Mode, c.RemoteConfig, c.InstallRoot = EBPFProfilerModeManual, false, DefaultSecurityAgentRoot
	return c
}
