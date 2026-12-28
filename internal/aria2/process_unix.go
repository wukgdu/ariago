//go:build !windows

package aria2

import (
	"os/exec"
	"syscall"
)

func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func containProcess(cmd *exec.Cmd) (kill func(), cleanup func()) {
	if cmd.Process == nil {
		return func() {}, func() {}
	}
	pid := cmd.Process.Pid
	// The process group keeps aria2's own children (if any) with it.
	return func() { _ = syscall.Kill(-pid, syscall.SIGKILL) }, func() {}
}
