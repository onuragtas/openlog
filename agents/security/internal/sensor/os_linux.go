package sensor

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// cpuTime is what this process and the package manager it asked have used.
func cpuTime() time.Duration {
	var total time.Duration
	for _, who := range []int{syscall.RUSAGE_SELF, syscall.RUSAGE_CHILDREN} {
		var u syscall.Rusage
		if syscall.Getrusage(who, &u) == nil {
			total += time.Duration(u.Utime.Nano() + u.Stime.Nano())
		}
	}
	return total
}

func residentBytes() int64 {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) < 2 {
		return 0
	}
	n, _ := strconv.ParseInt(f[1], 10, 64)
	return n * int64(os.Getpagesize())
}

func kernelRelease() string {
	b, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// watch signals wake when something changes in one of the directories. It only says "look now": what changed is found by reading, and a notification that is lost
// costs at most the time to the next pass.
func watch(ctx context.Context, dirs func() []string, wake chan<- struct{}, log *slog.Logger) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		log.Warn("no change notifications; files are read every minute", "error", err)
		return
	}
	defer unix.Close(fd)
	const mask = unix.IN_CREATE | unix.IN_CLOSE_WRITE | unix.IN_MOVED_TO | unix.IN_MOVED_FROM | unix.IN_DELETE | unix.IN_ATTRIB | unix.IN_ONLYDIR
	var (
		buf     [64 << 10]byte
		refresh time.Time
		warned  bool
	)
	for ctx.Err() == nil {
		if now := time.Now(); now.After(refresh) {
			refresh = now.Add(5 * time.Minute)
			for _, d := range dirs() {
				if _, err := unix.InotifyAddWatch(fd, d, mask); err != nil && !warned && err != unix.ENOENT {
					warned = true
					log.Warn("directory without change notifications", "dir", d, "error", err)
				}
			}
		}
		p := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		if n, _ := unix.Poll(p, 1000); n <= 0 {
			continue
		}
		created := false
		for {
			n, err := unix.Read(fd, buf[:])
			if n <= 0 || err != nil {
				break
			}
			for off := 0; off+unix.SizeofInotifyEvent <= n; {
				m := uint32(buf[off+4]) | uint32(buf[off+5])<<8 | uint32(buf[off+6])<<16 | uint32(buf[off+7])<<24
				l := int(uint32(buf[off+12]) | uint32(buf[off+13])<<8 | uint32(buf[off+14])<<16)
				created = created || m&unix.IN_ISDIR != 0
				off += unix.SizeofInotifyEvent + l
			}
		}
		if created {
			refresh = time.Time{} // a new directory needs a watch of its own
		}
		select {
		case wake <- struct{}{}:
		default:
		}
	}
}
