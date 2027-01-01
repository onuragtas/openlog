package scanner

import "golang.org/x/sys/unix"

// Protect keeps the programs the scanner starts, which run as the same user and read hostile input, from reading its environment and
// memory, where the API key is.
func Protect() error { return unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0) }
