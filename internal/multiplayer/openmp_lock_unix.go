//go:build linux || darwin

package multiplayer

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func lockOpenMPPortable(localAppData string) (func(), error) {
	if err := os.MkdirAll(localAppData, 0700); err != nil {
		return nil, err
	}
	dir, err := os.Open(localAppData)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = dir.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("an open.mp install or uninstall is already in progress")
		}
		return nil, fmt.Errorf("lock open.mp installation: %w", err)
	}
	return func() { _ = dir.Close() }, nil
}
