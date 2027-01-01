//go:build !linux

package kernel

import (
	"errors"
	"time"
)

// Source exists on Linux only; the rest of the package builds everywhere for its tests.
type Source struct{ Level uint32 }

var errLinux = errors.New("the security sensor is built for Linux only")

// Open always fails here.
func Open(bool, bool) (*Source, error) { return nil, errLinux }

// Read always fails here.
func (*Source) Read(time.Duration) (any, error) { return nil, errLinux }

// Lost is 0 here.
func (*Source) Lost() int64 { return 0 }

// Close does nothing here.
func (*Source) Close() {}
