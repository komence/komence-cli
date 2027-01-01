package session

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	lockAtOnce    = 0x1
	lockExclusive = 0x2
)

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func tryLock(held *os.File) error {
	var from syscall.Overlapped
	done, _, failure := lockFileEx.Call(held.Fd(), lockExclusive|lockAtOnce, 0, 1, 0, uintptr(unsafe.Pointer(&from)))
	if done == 0 {
		return failure
	}
	return nil
}
