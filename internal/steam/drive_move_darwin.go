package steam

import "golang.org/x/sys/unix"

func moveDriveNoReplace(from, to string) error {
	return unix.RenamexNp(from, to, unix.RENAME_EXCL)
}
