package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

const (
	lockWait  = 50 * time.Millisecond
	lockLimit = 90 * time.Second
)

// lock lets one command at a time change the access. The system frees it if the program dies.
func lock(ctx context.Context, folder string) (unlock func(), err error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	held, err := os.OpenFile(filepath.Join(folder, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for until := time.Now().Add(lockLimit); ; {
		if tryLock(held) == nil {
			return func() { held.Close() }, nil
		}
		if time.Now().After(until) || ctx.Err() != nil {
			held.Close()
			return nil, errors.Join(ctx.Err(), errors.New("another komence command is still changing the sign-in: try again"))
		}
		time.Sleep(lockWait)
	}
}
