package scanner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Trivy and Nuclei read what strangers wrote, and run as the scanner's user because the container has no right to change users. File modes
// therefore do not keep them from the scanner's key. Landlock does: the scanner starts itself, gives up the directory for good and then
// becomes the program.

// minLandlock is the version that can allow moving files between directories, which Trivy does (Linux 5.19).
const minLandlock = 2

const (
	landlockFile = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_READ_FILE
	landlockAll  = landlockFile | unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_SOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK | unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_REFER
)

// CanHide reports whether the kernel can keep a directory from a program.
func CanHide() error {
	v, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return fmt.Errorf("no Landlock: %w", errno)
	}
	if v < minLandlock {
		return fmt.Errorf("the kernel has Landlock version %d, need %d (Linux 5.19)", v, minLandlock)
	}
	return nil
}

// sandboxed returns how to start a program without access to hiddenDir.
func sandboxed(path string, args []string) (string, []string) {
	if hiddenDir == "" || CanHide() != nil {
		return path, args
	}
	self, err := os.Executable()
	if err != nil {
		return path, args
	}
	return self, append([]string{SandboxArg, hiddenDir, path}, args...)
}

// ExecSandboxed becomes the program args[1] with the arguments after it, which can open everything but the directory args[0]. It returns
// only when that fails.
func ExecSandboxed(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: " + SandboxArg + " DIRECTORY PROGRAM [ARGUMENT...]")
	}
	runtime.LockOSThread() // Landlock is a property of the thread, and exec keeps that of the calling one
	if err := hide(args[0]); err != nil {
		return fmt.Errorf("cannot hide the scanner's directory: %w", err)
	}
	return fmt.Errorf("cannot start %s: %w", args[1], unix.Exec(args[1], args[1:], os.Environ()))
}

// hide allows everything beside dir and the directories above it. Landlock knows permissions only, no prohibitions.
func hide(dir string) error {
	if dir = filepath.Clean(dir); !filepath.IsAbs(dir) || dir == "/" {
		return fmt.Errorf("%s is not a directory to hide", dir)
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	attr := unix.LandlockRulesetAttr{Handled_access_fs: landlockAll}
	fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&attr)), unsafe.Sizeof(attr.Handled_access_fs), 0) //nolint:gosec // the kernel's interface
	if errno != 0 {
		return errno
	}
	defer unix.Close(int(fd)) //nolint:errcheck // the process is about to be replaced
	for parent := "/"; ; {
		rest := strings.TrimPrefix(strings.TrimPrefix(dir, parent), "/")
		next, _, more := strings.Cut(rest, "/")
		entries, err := os.ReadDir(parent)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.Name() != next {
				if err := allow(int(fd), filepath.Join(parent, e.Name())); err != nil {
					return err
				}
			}
		}
		if !more {
			break
		}
		parent = filepath.Join(parent, next)
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, fd, 0, 0); errno != 0 {
		return errno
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
