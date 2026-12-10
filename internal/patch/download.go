package patch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
)

func (r hostedRelease) download(ctx context.Context, c *download.Client, target, work string, progress download.Progress) error {
	dir, err := fsutil.Join(filepath.Dir(target), ".patch-download-"+filepath.Base(target))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lockPath, err := fsutil.Join(dir, "lock")
	if err != nil {
		return err
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := lockPatchDownload(lock); err != nil {
		return fmt.Errorf("patch download in use: %w", err)
	}

	archive, err := fsutil.Join(dir, r.SHA256+".part")
	if err != nil {
		return err
	}
	if err := c.ResumeFile(ctx, r.URL, archive, r.Size, progress); err != nil {
		return err
	}
	if err := verifyArchiveSHA256(ctx, archive, r.SHA256); err != nil {
		if errors.Is(err, errArchiveChecksum) {
			return errors.Join(err, os.Remove(archive))
		}
		return err
	}
	if err := installArchive(ctx, archive, target, work, true, &r); err != nil {
		return err
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".part")
		if ok && entry.Type().IsRegular() && len(name) == sha256.Size*2 {
			if _, err := hex.DecodeString(name); err == nil {
				_ = os.Remove(filepath.Join(dir, entry.Name()))
			}
		}
	}
	return nil
}
