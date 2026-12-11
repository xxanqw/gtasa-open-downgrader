package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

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
// The native app owns compatibility recovery on macOS, including launches from a CrossOver tile.
func StartRGLGame(ctx context.Context, root, source, selectedPrefix string, recoverMultiplayer func(string) error) error {
	if err := RequireGameClosed(); err != nil {
		return err
	}
	executable, err := rglGameExecutable(root)
	if err != nil {
		return err
	}
	root = filepath.Dir(executable)
	if runtime.GOOS != "darwin" && entrypoint.Inspect(ctx, root).State == entrypoint.Installed {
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
	if runtime.GOOS == "darwin" {
		if err := recoverMultiplayer(root); err != nil {
			return fmt.Errorf("restore game files after multiplayer: %w", err)
		}
		return runCrossOverCommand(ctx, cmd, "start GTA San Andreas")
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start GTA San Andreas: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func rglGameExecutable(root string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	executable, err := entrypoint.GamePath(root)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(executable); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("game executable is missing from %s", root)
	}
	return executable, nil
}

func runCrossOverCommand(ctx context.Context, cmd *exec.Cmd, action string) error {
	// Wine can pass the output descriptors to the game after the wrapper exits.
	cmd.WaitDelay = time.Second
	output, err := cmd.CombinedOutput()
	if err == nil || errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if detail := strings.TrimSpace(string(output)); detail != "" {
		return fmt.Errorf("%s: %w\n%s", action, err, detail)
	}
	return fmt.Errorf("%s: %w", action, err)
}
