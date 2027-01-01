//go:build !linux

package posture

import (
	"io/fs"
	"time"
)

func changed(fi fs.FileInfo) (time.Time, bool) { return fi.ModTime(), true }
