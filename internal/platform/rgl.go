package platform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
)

var rglInstallRegistry = [...]struct{ key, value string }{
	{`Software\Rockstar Games\GTA: San Andreas`, "InstallFolder"},
	{`Software\Microsoft\Windows\CurrentVersion\Uninstall\Grand Theft Auto: San Andreas`, "InstallLocation"},
}

func isRGLInstallDir(dir string) bool {
	if !filepath.IsAbs(dir) || !game.HasEXE(dir) {
		return false
	}
	marker, err := os.Stat(filepath.Join(dir, "title.rgl"))
	return err == nil && marker.Mode().IsRegular()
}

// StartRGLGame starts the downgraded copy, through the optional mode chooser if installed.
func StartRGLGame(ctx context.Context, root, source, selectedPrefix string) error {
	if err := RequireGameClosed(); err != nil {
		return err
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	game, err := entrypoint.GamePath(root)
	if err != nil {
		return err
	}
	if info, err := os.Stat(game); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("game executable is missing from %s", root)
	}
	executable := game
	if entrypoint.Inspect(ctx, root).State == entrypoint.Installed {
		executable = filepath.Join(root, entrypoint.SteamExecutable)
	}
	cmd, err := rglGameCommand(ctx, executable, source, selectedPrefix)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd.Dir = root
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start GTA San Andreas: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
