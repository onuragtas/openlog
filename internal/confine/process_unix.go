//go:build unix

package confine

import (
	"os/exec"
	"syscall"
)

// OwnGroup puts the program into a process group of its own and ends the whole group with it.
func OwnGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
