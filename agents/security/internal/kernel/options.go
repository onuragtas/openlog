package kernel

// Options say what to watch.
type Options struct {
	Processes, Connections bool
	// Guard watches the opening of single files, which Source.Guard names.
	Guard bool
}

// Names in Source.Missing.
const (
	Inbound = "inbound"
	Modules = "modules"
	Guard   = "guard"
)
