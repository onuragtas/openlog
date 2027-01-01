package confine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The started programs read what strangers wrote, and run as the parent's user because the container has no right to change users. File modes
// therefore do not keep them from the parent's key. Landlock does: the parent starts itself, gives up the directory for good and then
// becomes the program.

// Versions of Landlock that can more: limit TCP connections (Linux 6.7), and keep signals within the sandbox (Linux 6.12).
const (
	portsLandlock = 4
	scopeLandlock = 6
)

// minLandlock is the version that can allow moving files between directories, which Trivy does (Linux 5.19).
const minLandlock = 2

const (
	landlockFile = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_READ_FILE
	landlockAll  = landlockFile | unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_SOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK | unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_REFER
)

// netPortAttr and ruleNetPort are struct landlock_net_port_attr and LANDLOCK_RULE_NET_PORT of linux/landlock.h, which x/sys lacks.
type netPortAttr struct{ allowedAccess, port uint64 }

const ruleNetPort = 2

func landlockVersion() (int, error) {
	v, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return 0, fmt.Errorf("no Landlock: %w", errno)
	}
	return int(v), nil //nolint:gosec // a small number
}

func atLeast(want int, linux string) error {
	v, err := landlockVersion()
	if err == nil && v < want {
		err = fmt.Errorf("the kernel has Landlock version %d, need %d (Linux %s)", v, want, linux)
	}
	return err
}

// CanHide reports whether the kernel can keep a directory from a program.
func CanHide() error { return atLeast(minLandlock, "5.19") }

// CanLimitPorts reports whether the kernel can limit where a program connects to.
func CanLimitPorts() error { return atLeast(portsLandlock, "6.7") }

// Command returns how to start a program with limits. What the kernel cannot do is left out; ask CanHide and CanLimitPorts to know.
func Command(path string, args []string, l Limits) (string, []string) {
	if CanHide() != nil {
		l.HiddenDir = ""
	}
	if CanLimitPorts() != nil {
		l.Ports = nil
	}
	if l.HiddenDir == "" && l.Ports == nil && !l.Yield {
		return path, args
	}
	self, err := os.Executable()
	if err != nil {
		return path, args
	}
	return self, append([]string{Arg, l.encode(), path}, args...)
}

// Exec becomes the program args[1] with the arguments after it, under the limits in args[0]. It returns only when that fails.
func Exec(args []string) error {
	var l Limits
	if len(args) < 2 || json.Unmarshal([]byte(args[0]), &l) != nil {
		return errors.New("usage: " + Arg + " LIMITS PROGRAM [ARGUMENT...]")
	}
	runtime.LockOSThread() // Landlock and priorities are properties of the thread, and exec keeps those of the calling one
	if l.Yield {
		_ = unix.Setpriority(unix.PRIO_PROCESS, 0, 19)
		const whoProcess, idleClass = 1, 3 << 13
		_, _, _ = unix.Syscall(unix.SYS_IOPRIO_SET, whoProcess, 0, idleClass)
	}
	if l.HiddenDir != "" || l.Ports != nil {
		if err := restrict(l); err != nil {
			return fmt.Errorf("cannot limit the program: %w", err)
		}
	}
	return fmt.Errorf("cannot start %s: %w", args[1], unix.Exec(args[1], args[1:], os.Environ()))
}

// restrict creates the rules and gives up everything else for good.
func restrict(l Limits) error {
	version, err := landlockVersion()
	if err != nil {
		return err
	}
	var attr unix.LandlockRulesetAttr
	size := unsafe.Sizeof(attr.Handled_access_fs)
	if l.HiddenDir != "" {
		attr.Handled_access_fs = landlockAll
	}
	if l.Ports != nil {
		attr.Handled_access_net = unix.LANDLOCK_ACCESS_NET_CONNECT_TCP
		size += unsafe.Sizeof(attr.Handled_access_net)
		if version >= scopeLandlock {
			attr.Scoped = unix.LANDLOCK_SCOPE_SIGNAL | unix.LANDLOCK_SCOPE_ABSTRACT_UNIX_SOCKET
			size += unsafe.Sizeof(attr.Scoped)
		}
	}
	fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&attr)), size, 0) //nolint:gosec // the kernel's interface
	if errno != 0 {
		return errno
	}
	defer unix.Close(int(fd)) //nolint:errcheck // the process is about to be replaced
	if l.HiddenDir != "" {
		if err := hide(int(fd), l.HiddenDir); err != nil {
			return err
		}
	}
	for _, p := range l.Ports {
		rule := netPortAttr{unix.LANDLOCK_ACCESS_NET_CONNECT_TCP, uint64(p)}
		if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, fd, ruleNetPort, uintptr(unsafe.Pointer(&rule)), 0, 0, 0); errno != 0 { //nolint:gosec // as above
			return fmt.Errorf("port %d: %w", p, errno)
		}
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, fd, 0, 0); errno != 0 {
		return errno
	}
	return nil
}

// hide allows everything beside dir and the directories above it. Landlock knows permissions only, no prohibitions.
func hide(ruleset int, dir string) error {
	if dir = filepath.Clean(dir); !filepath.IsAbs(dir) || dir == "/" {
		return fmt.Errorf("%s is not a directory to hide", dir)
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	for parent := "/"; ; {
		rest := strings.TrimPrefix(strings.TrimPrefix(dir, parent), "/")
		next, _, more := strings.Cut(rest, "/")
		entries, err := os.ReadDir(parent)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.Name() != next {
				if err := allow(ruleset, filepath.Join(parent, e.Name())); err != nil {
					return err
				}
			}
		}
		if !more {
			break
		}
		parent = filepath.Join(parent, next)
	}
	return nil
}

func allow(ruleset int, path string) error {
	f, err := unix.Open(path, unix.O_PATH|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil //nolint:nilerr // gone, or not for this user anyway; what is not allowed stays closed
	}
	defer unix.Close(f) //nolint:errcheck // read-only
	var st unix.Stat_t
	if err := unix.Fstat(f, &st); err != nil {
		return err
	}
	access := uint64(landlockFile)
	switch st.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
		access = landlockAll
	case unix.S_IFLNK: // not followed: it may lead into the hidden directory, and its target has a rule of its own
		return nil
	}
	rule := unix.LandlockPathBeneathAttr{Allowed_access: access, Parent_fd: int32(f)}                                                                                     //nolint:gosec // a file descriptor
	if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, uintptr(ruleset), unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&rule)), 0, 0, 0); errno != 0 { //nolint:gosec // as above
		return fmt.Errorf("%s: %w", path, errno)
	}
	return nil
}
