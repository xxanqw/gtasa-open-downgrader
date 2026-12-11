package launcherapp

import "golang.org/x/sys/unix"

func moveCompatibilityFile(from, to string) error {
	return unix.RenamexNp(from, to, unix.RENAME_EXCL)
}
