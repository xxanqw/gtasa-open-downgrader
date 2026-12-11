//go:build linux || darwin

package platform

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

func HideConsole(*exec.Cmd) {}

func FixRegistry(context.Context, string) error {
	return fmt.Errorf("registry repair is available on Windows")
}

func Shortcut(context.Context, string) error {
	return fmt.Errorf("desktop shortcuts are available on Windows")
}

func WaitProcess(ctx context.Context, pid int) error {
	for {
		if e := syscall.Kill(pid, 0); e == syscall.ESRCH {
			return nil
		} else if e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}
