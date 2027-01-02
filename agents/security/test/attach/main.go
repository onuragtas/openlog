//go:build linux

// Command attach attaches to the process it is told, as somebody would who wants what it has in memory, reads nothing and leaves it alone again (test/run.sh people).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"

	"golang.org/x/sys/unix"
)

func main() {
	runtime.LockOSThread()
	pid, err := strconv.Atoi(os.Args[1])
	if err == nil {
		err = unix.PtraceAttach(pid)
	}
	if err == nil {
		var st unix.WaitStatus
		_, _ = unix.Wait4(pid, &st, 0, nil)
		err = unix.PtraceDetach(pid)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
