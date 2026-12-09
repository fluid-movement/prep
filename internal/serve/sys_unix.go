//go:build unix

package serve

import (
	"os/exec"
	"syscall"
)

// Supported reports whether prep serve runs on this platform.
const Supported = true

// detach starts cmd in a new session, so closing the terminal that started
// it does not end it.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func terminate(pid int) error { return syscall.Kill(pid, syscall.SIGTERM) }

func kill(pid int) error { return syscall.Kill(pid, syscall.SIGKILL) }
