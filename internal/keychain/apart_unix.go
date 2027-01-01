//go:build !windows

package keychain

import "syscall"

// apart puts a program in its own process group. Ctrl-C reaches the whole group of the terminal:
// it would stop the program while it keeps an access that was just renewed.
func apart() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setpgid: true} }
