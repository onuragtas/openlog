package posture

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

// maxConfig bounds a configuration file.
const maxConfig = 1 << 20

// inRoot finds what p is for a process whose root directory is root. Links are followed by hand: one in a container that leads to /etc leads to the container's.
func inRoot(root, p string) (string, error) {
	rest, done := strings.Split(strings.Trim(path.Clean("/"+p), "/"), "/"), "/"
	for links := 0; len(rest) > 0; {
		name := rest[0]
		rest = rest[1:]
		switch name {
		case "", ".":
			continue
		case "..":
			done = path.Dir(done)
			continue
		}
		next := path.Join(done, name)
		fi, err := os.Lstat(filepath.Join(root+"/", next))
		if err != nil {
			return "", err
		}
		if fi.Mode()&fs.ModeSymlink == 0 {
			done = next
			continue
		}
		if links++; links > 20 {
			return "", fmt.Errorf("%s: too many links", p)
		}
		to, err := os.Readlink(filepath.Join(root+"/", next))
		if err != nil {
			return "", err
		}
		if path.IsAbs(to) {
			done = "/"
		}
		rest = append(strings.Split(strings.Trim(to, "/"), "/"), rest...)
	}
	return filepath.Join(root+"/", done), nil
}

// readIn reads a regular file below root, at most max bytes of it. It never waits for one: a FIFO in its place is refused.
func readIn(root, p string, max int64) ([]byte, error) {
	full, err := inRoot(root, p)
	if err != nil {
		return nil, err
	}
	return readPlain(full, max)
}

var errNotRegular = errors.New("not a regular file")

func readPlain(full string, max int64) ([]byte, error) {
	f, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", full, errNotRegular)
	}
	return io.ReadAll(io.LimitReader(f, max))
}

// read reads a file of the host.
func (h *Host) read(p string) (string, error) {
	b, err := readIn(h.Root, p, maxConfig)
	return string(b), err
}

func gone(err error) bool { return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) }

// words splits a line at blanks outside quotes, and removes the quotes.
func words(s string) []string {
	var (
		out   []string
		cur   strings.Builder
		quote byte
		open  bool
	)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '"' || c == '\'':
			quote, open = c, true
		case c == ' ' || c == '\t':
			if open || cur.Len() > 0 {
				out = append(out, cur.String())
			}
			cur.Reset()
			open = false
		default:
			cur.WriteByte(c)
		}
	}
	if open || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
