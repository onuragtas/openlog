package main

import (
	"syscall"

	"golang.org/x/sys/unix"
)

// dropAmbient clears the ambient capabilities of every thread. The process keeps its own; a program it starts inherits only ambient ones.
func dropAmbient() error {
	_, _, errno := syscall.AllThreadsSyscall6(unix.SYS_PRCTL, unix.PR_CAP_AMBIENT, unix.PR_CAP_AMBIENT_CLEAR_ALL, 0, 0, 0, 0)
	if errno != 0 && errno != unix.EINVAL { // EINVAL: a kernel without ambient capabilities
		return errno
	}
	return nil
}
