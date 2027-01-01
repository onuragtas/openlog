//go:build !linux

package evidence

import (
	"io/fs"
	"time"
)

func changed(fi fs.FileInfo) (time.Time, bool) { return fi.ModTime(), true }
