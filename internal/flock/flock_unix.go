//go:build unix

package flock

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func lock(f *os.File, wait bool) (func() error, bool, error) {
	how := unix.LOCK_EX
	if !wait {
		how |= unix.LOCK_NB
	}
	for {
		err := unix.Flock(int(f.Fd()), how)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, err
		}
		break
	}
	return func() error { return unix.Flock(int(f.Fd()), unix.LOCK_UN) }, true, nil
}
