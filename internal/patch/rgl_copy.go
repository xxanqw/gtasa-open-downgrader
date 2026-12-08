package patch

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
)

const rglCopyMetadata = ".downgrader/rgl-copy.json"

type rglCopy struct {
	Source string `json:"source"`
}

// RGLCopySource returns the original installation for a copy created by the downgrader.
func RGLCopySource(root string) (string, error) {
	p, err := fsutil.Join(root, rglCopyMetadata)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var copy rglCopy
	if err := json.Unmarshal(data, &copy); err != nil || !filepath.IsAbs(copy.Source) {
		return "", fmt.Errorf("invalid Rockstar copy metadata")
	}
	return copy.Source, nil
}

// ApplyToRGLCopy stages an independent installation and publishes it after all
// downgrade operations succeed. Backups and mods from earlier installs travel with it.
func (e Engine) ApplyToRGLCopy(ctx context.Context, source, destination, assets string, m game.Manifest, progress Progress) error {
	source, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	parent, err := filepath.Abs(filepath.Dir(destination))
	if err != nil {
		return err
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return err
	}
	destination = filepath.Join(parent, filepath.Base(destination))
	rel, err := filepath.Rel(source, destination)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("choose a destination outside the Rockstar game folder")
	}
	if err := requireNewCopyPath(destination); err != nil {
		return err
	}
	edition, err := m.SourceEdition(ctx, source)
	if err != nil {
		return err
	}
	if edition != game.RGLGlobalEdition {
		return fmt.Errorf("the supplied patch assets cannot identify this Rockstar Games Launcher installation")
	}
	staging, err := os.MkdirTemp(parent, ".gtasa-rgl-copy-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := copyRGLFiles(ctx, source, staging); err != nil {
		return err
	}
	if _, err := e.Apply(ctx, staging, assets, m, progress); err != nil {
		return err
	}
	metadata := filepath.Join(staging, rglCopyMetadata)
	if err := os.MkdirAll(filepath.Dir(metadata), 0755); err != nil {
		return err
	}
	data, err := json.Marshal(rglCopy{Source: source})
	if err != nil {
		return err
	}
	if err := os.WriteFile(metadata, data, 0644); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := requireNewCopyPath(destination); err != nil {
		return err
	}
	return os.Rename(staging, destination)
}

func requireNewCopyPath(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("game copy already exists at %s. Select that game folder, or choose another destination", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func copyRGLFiles(ctx context.Context, source, target string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil || rel == "." {
			return err
		}
		// Rockstar Launcher distribution metadata and installers are tied to the source install.
		switch strings.ToLower(rel) {
		case "title.rgl", "index.bin", "mtlx.dll", "version.txt", "uninstall.exe", "redistributables":
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		out := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.Mkdir(out, 0755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("cannot copy a linked or special file: %s", path)
		}
		return fsutil.CopyFile(ctx, path, out)
	})
}
