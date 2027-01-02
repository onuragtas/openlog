package fleet

// The whole-host profiler of a host (docs/contracts/ebpf-profiler.md §8, D-191). The infra agent keeps it current by itself; openlog only shows what it
// reports, above all when the profiler stays behind.

import (
	"encoding/json"

	lib "github.com/onuragtas/openlog/libs/release"
)

// EBPFProfilerReport is the ebpf_profiler section of a sync request.
type EBPFProfilerReport struct {
	Mode           string           `json:"mode"`
	Managed        string           `json:"managed"` // none, fleet (the infra agent), package, manual
	CurrentVersion string           `json:"current_version"`
	Status         string           `json:"status"`
	Detail         string           `json:"detail"`
	Active         bool             `json:"active"`
	Update         *JavaAgentUpdate `json:"update"`
}

// ParseEBPFProfilerReport decodes and bounds an agent's ebpf_profiler section (nil when absent or invalid).
func ParseEBPFProfilerReport(raw []byte) *EBPFProfilerReport {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var r EBPFProfilerReport
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil
	}
	r.Mode, r.Managed, r.CurrentVersion = clip(r.Mode, 16), clip(r.Managed, 16), clip(r.CurrentVersion, 128)
	r.Status, r.Detail = clip(r.Status, 32), clip(r.Detail, 1024)
	if u := r.Update; u != nil {
		u.Operation, u.Version, u.State = clip(u.Operation, 16), clip(u.Version, 128), clip(u.State, 32)
		u.Error, u.ChangedAt = clip(u.Error, 2048), clip(u.ChangedAt, 64)
	}
	return &r
}

// Installed reports whether the host has a profiler.
func (r *EBPFProfilerReport) Installed() bool {
	return r != nil && r.Managed != "" && r.Managed != "none"
}

// Behind reports whether the profiler is older than the infra agent that should keep it at its own version.
func (r *EBPFProfilerReport) Behind(agentVersion string) bool {
	if !r.Installed() {
		return false
	}
	v, err1 := lib.ParseVersion(r.CurrentVersion)
	a, err2 := lib.ParseVersion(agentVersion)
	return err1 == nil && err2 == nil && lib.Compare(v, a) < 0
}
