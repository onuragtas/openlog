//go:build !linux

package scanner

import "errors"

func sandboxed(path string, args []string) (string, []string) { return path, args }

// CanHide reports that only Linux can: openlog-scanner is shipped for Linux.
func CanHide() error { return errors.New("only Linux has Landlock") }

// ExecSandboxed is for Linux.
func ExecSandboxed([]string) error { return errors.New("only Linux has Landlock") }
