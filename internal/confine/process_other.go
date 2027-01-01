//go:build !unix

package confine

import "os/exec"

// OwnGroup does nothing here.
func OwnGroup(*exec.Cmd) {}
