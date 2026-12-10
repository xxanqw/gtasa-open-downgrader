package patch

import (
	"context"
	"os"

	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
)

// SetGameLAA changes the memory flag on the installed GTA executables.
func SetGameLAA(ctx context.Context, root string, enabled bool) error {
	names := []string{entrypoint.RealGameExecutable, entrypoint.SteamExecutable}
	if entrypoint.MetadataPresent(root) {
		names = names[:1]
	}
	for _, name := range names {
		path, err := fsutil.Join(root, name)
		if err != nil {
			return err
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return err
		}
		if enabled {
			if err = Backup(ctx, root, name); err == nil {
				err = platform.ApplyLAA(ctx, path)
			}
		} else {
			err = platform.RevertLAA(ctx, path)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
