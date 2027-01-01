//go:build !windows

package session

import (
	"os"
	"syscall"
)

func tryLock(held *os.File) error {
	return syscall.Flock(int(held.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
