package sensorevent

// KindPrograms is the report about the programs that the host's services run (docs/contracts/program-origin.md §3).
const KindPrograms = "programs"

// Why a program has no hash.
const (
	// SkippedInterpreter: what runs is a script or byte code, and the hash of its interpreter says nothing about it.
	SkippedInterpreter = "interpreter"
	SkippedTooLarge    = "too_large"
	SkippedUnreadable  = "unreadable"
)

// MaxPrograms is how many programs one report has.
const MaxPrograms = 100

// Programs is always complete: what is not in it does not run as a service, unless Truncated says that there are more than MaxPrograms.
type Programs struct {
	Programs  []Program `json:"programs"`
	Truncated bool      `json:"truncated,omitempty"`
}

// Program is an executable that one or more systemd services of the host run now and that belongs to no installed package. It is what runs, which is
// not always what is at the path by now.
type Program struct {
	Path   string   `json:"path"`
	Units  []string `json:"units"`
	SHA256 string   `json:"sha256,omitempty"`
	Size   int64    `json:"size,omitempty"`
	// Skipped says why there is no hash.
	Skipped string `json:"skipped,omitempty"`
}
