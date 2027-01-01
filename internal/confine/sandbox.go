package confine

import "encoding/json"

// Arg is the first argument of a program of openlog when it starts another one through itself. Its main has to hand os.Args[2:] to Exec.
const Arg = "-start-sandboxed"

// Limits are what a started program gives up for good before it runs.
type Limits struct {
	// HiddenDir is a directory it cannot open: the parent's key is in it, and both run as the same user ("" = none).
	HiddenDir string `json:"hidden_dir,omitempty"`
	// Ports are the only TCP ports it can connect to (Linux 6.7; nil = every port). UDP is not covered.
	Ports []uint16 `json:"ports,omitempty"`
	// Yield gives it the lowest priority for processors and disks.
	Yield bool `json:"yield,omitempty"`
}

func (l Limits) encode() string { b, _ := json.Marshal(l); return string(b) }
