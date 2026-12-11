//go:build linux || darwin

package patch

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockPatchDownload(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}
