package terminal

import (
	"os"
	"syscall"
)

// Is tells whether a person is at the other end.
func Is(file *os.File) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(file.Fd()), &mode) == nil
}
