// Package flock takes exclusive advisory locks on open files: flock(2) on
// Unix, LockFileEx on Windows. The kernel releases a lock when its holder
// dies, so a lock needs no stale-file handling.
package flock

import "os"

// Lock blocks until it holds an exclusive lock on f. The returned function
// releases it.
func Lock(f *os.File) (func() error, error) {
	unlock, _, err := lock(f, true)
	return unlock, err
}

// TryLock takes an exclusive lock on f without waiting. It reports false when
// another descriptor holds the lock.
func TryLock(f *os.File) (unlock func() error, locked bool, err error) {
	return lock(f, false)
}
