package multiplayer

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	"github.com/xxanqw/gtasa-open-downgrader/internal/winedrive"
)

func PlatformEnvironment(gameDir string) (Environment, Runner, string, error) {
	source, err := patch.RGLCopySource(gameDir)
	if err != nil {
		return Environment{GameDir: gameDir}, nil, "", err
	}
	return CrossOverEnvironment(gameDir, source, "")
}

// CrossOverEnvironment only inspects the bottle. Registry writes happen when
// the user starts an installer or client, never when opening Multiplayer.
func CrossOverEnvironment(gameDir, source, selected string) (Environment, Runner, string, error) {
	env := Environment{GameDir: gameDir, WinePrefix: selected}
	cx, err := platform.ResolveCrossOver(gameDir, source, selected)
	if err != nil {
		return env, nil, "", err
	}
	env.WinePrefix = cx.Bottle()
	env.PrefixDriveC = filepath.Join(env.WinePrefix, "drive_c")
	env.LocalAppData = filepath.Join(env.PrefixDriveC, "users", "crossover", "AppData", "Local")
	env.CompatibilityTool = "CrossOver"
	env.PortableOpenMP = true
	env.WindowsGameDir, err = winedrive.WindowsPath(env.WinePrefix, gameDir)
	if err != nil {
		return env, nil, "", err
	}
	runner := WineRunner{Context: cx, PrepareFunc: func(ctx context.Context, id ClientID, current Environment) error {
		if current != env {
			return fmt.Errorf("CrossOver configuration changed. Refresh Multiplayer")
		}
		return prepareCrossOver(ctx, cx, id, current)
	}}
	return env, runner, env.CompatibilityTool, nil
}

func prepareCrossOver(ctx context.Context, cx WineContext, id ClientID, env Environment) error {
	if err := platform.RequireGameClosed(); err != nil {
		return err
	}
	mapped, err := winedrive.WindowsPath(env.WinePrefix, env.GameDir)
	if err != nil || mapped != env.WindowsGameDir {
		return fmt.Errorf("CrossOver drive mapping changed. Refresh Multiplayer")
	}
	if id == ClientOpenMP {
		// The portable launcher receives the game directory directly with -g.
		return nil
	}
	if id == ClientMTA {
		missing, err := MissingMTAFonts(env)
		if err != nil {
			return err
		}
		if len(missing) > 0 {
			return fmt.Errorf("use MTA Install / Repair to prepare missing fonts in CrossOver: %s", strings.Join(missing, ", "))
		}
	}
	reg := filepath.Join(env.PrefixDriveC, "windows", "system32", "reg.exe")
	set := func(key, name, value string) error {
		return cx.Run(ctx, reg, "add", key, "/v", name, "/t", "REG_SZ", "/d", value, "/f", "/reg:32")
	}
	exe := strings.TrimRight(mapped, `\`) + `\gta_sa.exe`
	if err := set(`HKLM\SOFTWARE\Rockstar Games\GTA San Andreas\Installation`, "ExePath", exe); err != nil {
		return fmt.Errorf("register GTA executable in CrossOver: %w", err)
	}
	if id == ClientMTA {
		return set(`HKLM\SOFTWARE\Multi Theft Auto: San Andreas All\Common`, "GTA:SA Path", mapped)
	}
	return set(`HKCU\Software\SAMP`, "gta_sa_exe", exe)
}
