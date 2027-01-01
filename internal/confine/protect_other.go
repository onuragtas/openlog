//go:build !linux

package confine

// Protect does nothing here: what uses it is shipped for Linux.
func Protect() error { return nil }
