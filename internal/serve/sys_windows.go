//go:build windows

package serve

import (
	"errors"
	"os/exec"
)

// Supported reports whether prep serve runs on this platform.
const Supported = false

func detach(cmd *exec.Cmd) {}

func terminate(pid int) error { return errors.ErrUnsupported }

func kill(pid int) error { return errors.ErrUnsupported }
