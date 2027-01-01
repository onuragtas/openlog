//go:build !linux

package files

import "syscall"

const rusageThread = syscall.RUSAGE_SELF // tests on a developer's machine; the sensor runs on Linux only
