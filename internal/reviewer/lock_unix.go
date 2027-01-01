//go:build unix

package reviewer

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// lock keeps the running reviewer and a command of a person from installing at the same time.
func (c Config) lock(ctx context.Context) (func(), error) {
	f, err := os.OpenFile(filepath.Join(c.StateDir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) //nolint:gosec // a file descriptor
		if err == nil {
			return func() { _ = f.Close() }, nil
		}
		select {
		case <-ctx.Done():
			_ = f.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
