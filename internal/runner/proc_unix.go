//go:build unix

package runner

import (
	"os/exec"
	"syscall"
)

// configureProcessGroup starts the child in its own process group and kills
// the whole group on cancellation, so a timed-out opencode cannot leave
// grandchildren (LSPs, tool subprocesses) running.
func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
