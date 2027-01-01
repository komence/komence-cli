//go:build !windows

package keychain

import (
	"strconv"
	"syscall"
	"testing"
)

// Ctrl-C goes to the process group of the terminal: a helper in the same one would stop halfway.
func TestAHelperIsOutOfReachOfCtrlC(t *testing.T) {
	ended, err := run("", "sh", "-c", "ps -o pgid= -p $$")
	group, _ := strconv.Atoi(ended.out)
	if err != nil || group == 0 || group == syscall.Getpgrp() {
		t.Errorf("%+v %v, in the group %d", ended, err, group)
	}
}
