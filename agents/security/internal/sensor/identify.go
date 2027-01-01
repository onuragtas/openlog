package sensor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// identify returns the inode number of a file and the devices the kernel may have it on, as major<<32|minor; 0 when it is not there. btrfs tells programs another device
// than it has itself, so the one of the mount counts as well.
func identify(p string) (ino uint64, devs []uint64) {
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return 0, nil
	}
	fi, err := os.Stat(real)
	if err != nil {
		return 0, nil
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, nil
	}
	devs = append(devs, uint64(unix.Major(uint64(st.Dev)))<<32|uint64(unix.Minor(uint64(st.Dev))))
	b, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return st.Ino, devs
	}
	best, dev := 0, ""
	for l := range strings.Lines(string(b)) {
		f := strings.Fields(l)
		if len(f) > 4 && len(f[4]) >= best && (f[4] == "/" || real == f[4] || strings.HasPrefix(real, f[4]+"/")) {
			best, dev = len(f[4]), f[2]
		}
	}
	major, minor, _ := strings.Cut(dev, ":")
	x, err1 := strconv.ParseUint(major, 10, 32)
	y, err2 := strconv.ParseUint(minor, 10, 32)
	if err1 == nil && err2 == nil {
		devs = append(devs, x<<32|y)
	}
	return st.Ino, devs
}
