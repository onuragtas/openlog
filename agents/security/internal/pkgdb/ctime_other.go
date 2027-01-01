//go:build !linux

package pkgdb

import (
	"syscall"
	"time"
)

// The sensor runs on Linux only; elsewhere the package is built for its tests.
func changeTime(*syscall.Stat_t) time.Time { return time.Time{} }
