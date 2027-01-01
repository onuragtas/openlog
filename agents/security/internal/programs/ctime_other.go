//go:build !linux

package programs

import (
	"syscall"
	"time"
)

// The sensor runs on Linux only; elsewhere the package is built for its tests.
func changed(*syscall.Stat_t) time.Time { return time.Time{} }
