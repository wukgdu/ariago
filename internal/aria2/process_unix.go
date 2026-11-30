//go:build !windows

package aria2

import (
	"os/exec"
	"syscall"
)

func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	// The process group keeps aria2's own children (if any) with it.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
