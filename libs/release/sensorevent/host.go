package sensorevent

// KindInbound says who connected to a program of the host from the internet, summed up (docs/contracts/security-sensor.md §5).
const KindInbound = "inbound"

// MaxInboundSources is how many addresses one report names.
const MaxInboundSources = 500

// Inbound are the connections from public addresses that one program accepted on one port since the report before.
type Inbound struct {
	// Program is the path of the executable that listens, "" when it could not be found out.
	Program   string `json:"program,omitempty"`
	Port      uint16 `json:"port"`
	Container bool   `json:"container,omitempty"`
	// Sources are the addresses; of IPv6 the /64. When there are too many, those that came least often are kept: a proxy comes all the time, and who goes around it does not.
	Sources []InboundSource `json:"sources"`
	// Addresses and Connections count all of them.
	Addresses   int    `json:"addresses"`
	Connections uint64 `json:"connections"`
}

// InboundSource is one address.
type InboundSource struct {
	IP    string `json:"ip"`
	Count uint64 `json:"count"`
}

// KindEvidence is what the host looked like when the sensor saw something critical (§11). The sensor decides by itself; nobody can ask for it.
const KindEvidence = "evidence"

// Limits of an evidence package.
const (
	MaxEvidenceBytes = 200 << 10
	MaxEvidenceLine  = 500
)

// Evidence sections, in the order they are shown.
const (
	EvidenceProcess     = "process"
	EvidenceTree        = "tree"
	EvidenceConnections = "connections"
	EvidenceLogins      = "logins"
	EvidenceFiles       = "files"
	EvidenceContainers  = "containers"
)

// Evidence is one package.
type Evidence struct {
	// Trigger is why it was taken: socket, deleted, gained, web_shell, shell_connection, command, decoy_read, guarded_read, preload or pam.
	Trigger  string            `json:"trigger"`
	Program  string            `json:"program,omitempty"`
	PID      uint32            `json:"pid,omitempty"`
	Sections []EvidenceSection `json:"sections"`
	// Truncated: something was left out to stay within MaxEvidenceBytes.
	Truncated bool `json:"truncated,omitempty"`
}

// EvidenceSection is a part of it, masked.
type EvidenceSection struct {
	Name  string   `json:"name"`
	Lines []string `json:"lines"`
}
