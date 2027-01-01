package terminal

import (
	"os"
	"syscall"
	"unsafe"
)

// Is tells whether a person is at the other end. /dev/null is not one.
func Is(file *os.File) bool {
	var state syscall.Termios
	_, _, failure := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&state)))
	return failure == 0
}
