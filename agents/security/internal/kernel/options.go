package kernel

// Options say what to watch.
type Options struct {
	Processes, Connections bool
	// Guard watches the opening of single files, which Source.Guard names.
	Guard bool
	// Probe takes the way older kernels need for UDP and for attaching, for the test.
	Probe bool
}

// Names in Source.Missing.
const (
	Inbound = "inbound"
	Modules = "modules"
	Guard   = "guard"
	UDP     = "udp"
	Attach  = "attach"
)
