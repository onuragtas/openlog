//go:build !linux

package scanner

// Protect does nothing here: openlog-scanner is shipped for Linux.
func Protect() error { return nil }
