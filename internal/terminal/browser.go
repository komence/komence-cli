// Package terminal knows the computer the CLI runs on: its terminal and its browser.
package terminal

import (
	"errors"
	"os/exec"
	"runtime"
)

// HasBrowser tells whether a browser of this computer can come back to it. Through SSH, one
// would open on the wrong side, if at all.
func HasBrowser(getenv func(string) string) bool {
	if getenv("SSH_CONNECTION") != "" || getenv("SSH_TTY") != "" {
		return false
	}
	if runtime.GOOS != "linux" {
		return true
	}
	_, isMissing := exec.LookPath(opener())
	return isMissing == nil && (getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != "")
}

func opener() string {
	switch runtime.GOOS {
	case "darwin":
		return "/usr/bin/open"
	case "windows":
		return "rundll32"
	}
	return "xdg-open"
}

// OpenBrowser opens an address. No shell reads it.
func OpenBrowser(address string) error {
	arguments := []string{address}
	if runtime.GOOS == "windows" {
		arguments = []string{"url.dll,FileProtocolHandler", address}
	}
	command := exec.Command(opener(), arguments...)
	if err := command.Start(); err != nil {
		return errors.New("no browser could be opened")
	}
	go command.Wait()
	return nil
}
