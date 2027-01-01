//go:build !unix

package scanner

import "os/exec"

func ownGroup(*exec.Cmd) {}
