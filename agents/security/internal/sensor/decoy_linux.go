package sensor

import (
	"context"
	"encoding/binary"
	"log/slog"
	"time"

	"golang.org/x/sys/unix"
)

// watchDecoys signals every opening of one of the files. Looking at a directory or at what a file is opens nothing.
func watchDecoys(ctx context.Context, paths []string, opened chan<- string, log *slog.Logger) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		log.Warn("decoy files are not watched", "error", err)
		return
	}
	defer unix.Close(fd)
	var (
		buf     [16 << 10]byte
		refresh time.Time
		byWatch = map[int32]string{}
	)
	for ctx.Err() == nil {
		if now := time.Now(); now.After(refresh) { // one that was replaced is another file
			refresh = now.Add(30 * time.Second)
			for _, p := range paths {
				if wd, err := unix.InotifyAddWatch(fd, p, unix.IN_OPEN|unix.IN_DONT_FOLLOW); err == nil {
					byWatch[int32(wd)] = p
				} else if err != unix.ENOENT {
					log.Warn("decoy file not watched", "path", p, "error", err)
				}
			}
		}
		if n, _ := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 1000); n <= 0 {
			continue
		}
		n, err := unix.Read(fd, buf[:])
		if err != nil {
			continue
		}
		for off := 0; off+unix.SizeofInotifyEvent <= n; {
			wd := int32(binary.NativeEndian.Uint32(buf[off:]))
			mask := binary.NativeEndian.Uint32(buf[off+4:])
			off += unix.SizeofInotifyEvent + int(binary.NativeEndian.Uint32(buf[off+12:]))
			p, ok := byWatch[wd]
			if mask&unix.IN_IGNORED != 0 {
				delete(byWatch, wd)
				refresh = time.Time{}
				continue
			}
			if ok && mask&unix.IN_OPEN != 0 {
				select {
				case opened <- p:
				default: // told already
				}
			}
		}
	}
}
