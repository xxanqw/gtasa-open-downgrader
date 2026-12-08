package multiplayer

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	"github.com/xxanqw/gtasa-open-downgrader/internal/winedrive"
)

// RGLWineEnvironment uses the game's selected Wine prefix independently of Steam.
func RGLWineEnvironment(ctx context.Context, gameDir, source, selectedPrefix string) (Environment, Runner, string, error) {
	environment := Environment{GameDir: gameDir, WinePrefix: selectedPrefix}
	prefix, err := platform.ResolveWinePrefix(selectedPrefix, source, gameDir)
	if err != nil {
		return environment, nil, "", err
	}
	environment.WinePrefix = prefix
	environment.PrefixDriveC = filepath.Join(prefix, "drive_c")
	environment.LocalAppData = wineLocalAppData(environment.PrefixDriveC)
	windowsGame, err := winedrive.WindowsPath(prefix, gameDir)
	if err != nil {
		return environment, nil, "", err
	}
	environment.WindowsGameDir = windowsGame
	wine, err := platform.DetectWineRuntime(ctx, prefix)
	if err != nil {
		return environment, nil, "", err
	}
	runner := DirectRunner{Executor: CommandExecutorFunc(func(ctx context.Context, dir, exe string, args ...string) error {
		return wine.Run(ctx, gameDir, dir, exe, args...)
	})}
	return environment, runner, wine.String(), nil
}

func wineLocalAppData(driveC string) string {
	users := filepath.Join(driveC, "users")
	for _, name := range []string{os.Getenv("USER"), "steamuser"} {
		if name == "" || filepath.Base(name) != name {
			continue
		}
		if info, err := os.Stat(filepath.Join(users, name)); err == nil && info.IsDir() {
			return filepath.Join(users, name, "AppData", "Local")
		}
	}
	entries, _ := os.ReadDir(users)
	profile := ""
	for _, entry := range entries {
		switch strings.ToLower(entry.Name()) {
		case "public", "default", "default user", "all users":
			continue
		}
		if !entry.IsDir() {
			continue
		}
		if profile != "" {
			return ""
		}
		profile = entry.Name()
	}
	if profile == "" {
		return ""
	}
	return filepath.Join(users, profile, "AppData", "Local")
}
