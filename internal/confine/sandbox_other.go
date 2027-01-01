//go:build !linux

package confine

import "errors"

var errOther = errors.New("only Linux has Landlock")

// Command returns the program as it is: what uses this is shipped for Linux.
func Command(path string, args []string, _ Limits) (string, []string) { return path, args }

// CanHide reports that only Linux can.
func CanHide() error { return errOther }

// CanLimitPorts reports that only Linux can.
func CanLimitPorts() error { return errOther }

// Exec is for Linux.
func Exec([]string) error { return errOther }
