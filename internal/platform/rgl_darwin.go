package platform

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/winedrive"
)

const crossOverLauncher = "GTA San Andreas (Downgraded).lnk"

type CrossOver struct {
	wine, bottle string
}

func rglGameCommand(ctx context.Context, executable, source, selected string) (*exec.Cmd, error) {
	launch, err := ResolveCrossOver(filepath.Dir(executable), source, selected)
	if err != nil {
		return nil, err
	}
	return exec.CommandContext(ctx, launch.wine, launch.arguments(executable)...), nil
}

// SaveCrossOverLauncher adds or updates the downgraded game's tile in its CrossOver bottle.
func SaveCrossOverLauncher(ctx context.Context, root, source, selected string) error {
	executable, err := rglGameExecutable(root)
	if err != nil {
		return err
	}
	launch, err := ResolveCrossOver(filepath.Dir(executable), source, selected)
	if err != nil {
		return err
	}
	target, err := winedrive.WindowsPath(launch.bottle, executable)
	if err != nil {
		return err
	}
	dir, err := winedrive.WindowsPath(launch.bottle, filepath.Dir(executable))
	if err != nil {
		return err
	}
	// Use the same Windows shortcut helper as CrossOver's Run Command dialog.
	cmd := exec.CommandContext(ctx, launch.wine, "--bottle", filepath.Base(launch.bottle), "--no-gui",
		"--wl-app", "cxmklnk", "--", "--startmenu", crossOverLauncher, "--target", target, "--workdir", dir)
	cmd.Env = append(os.Environ(), "CX_BOTTLE_PATH="+filepath.Dir(launch.bottle))
	return runCrossOverCommand(ctx, cmd, "save CrossOver launcher")
}

func ResolveCrossOver(gameDir, source, selected string) (CrossOver, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return CrossOver{}, err
	}
	wine := crossOverWine(home)
	if wine == "" {
		return CrossOver{}, fmt.Errorf("install CrossOver in Applications or in your home Applications folder")
	}
	bottle := selected
	if bottle == "" {
		bottle = crossOverBottle(rglWinePrefixes(), source, gameDir)
	}
	if bottle == "" {
		return CrossOver{}, fmt.Errorf("choose an existing CrossOver bottle in Multiplayer for this game folder")
	}
	bottle, err = ValidateCrossOverBottle(bottle)
	if err != nil {
		return CrossOver{}, err
	}
	return CrossOver{wine: wine, bottle: bottle}, nil
}

func ValidateCrossOverBottle(path string) (string, error) {
	bottle, err := ValidateWinePrefix(path)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(filepath.Join(bottle, "cxbottle.conf")); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("choose a CrossOver bottle containing cxbottle.conf")
	}
	return bottle, nil
}

func (launch CrossOver) Bottle() string { return launch.bottle }

// Run waits for installer handoffs and client children. Killing the wrapper on
// cancellation could restore game files while the Windows process still uses them.
func (launch CrossOver) Run(ctx context.Context, executable string, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := ValidateCrossOverBottle(launch.bottle); err != nil {
		return err
	}
	exe, err := winedrive.WindowsPath(launch.bottle, executable)
	if err != nil {
		return err
	}
	dir, err := winedrive.WindowsPath(launch.bottle, filepath.Dir(executable))
	if err != nil {
		return err
	}
	options := []string{"--bottle", launch.bottle, "--workdir", dir, "--no-gui", "--no-convert",
		"--dll", asiLoaderOverride, "--wait-children"}
	// NSIS reads /D= as the unquoted remainder of its command line.
	if len(args) == 1 && strings.HasPrefix(args[0], "/D=") {
		options = append(options, "--no-quotes")
	}
	options = append(options, "--cx-app", exe, "--")
	// Never log arguments or command output. They can contain a server password.
	if err := exec.Command(launch.wine, append(options, args...)...).Run(); err != nil {
		return fmt.Errorf("run %s in CrossOver: %w", filepath.Base(executable), err)
	}
	return ctx.Err()
}

func (launch CrossOver) arguments(executable string) []string {
	return []string{"--bottle", launch.bottle, "--workdir", filepath.Dir(executable),
		"--dll", asiLoaderOverride, "--no-wait", executable}
}

func crossOverWine(home string) string {
	for _, root := range []string{"/Applications", filepath.Join(home, "Applications"), home} {
		wine := filepath.Join(root, "CrossOver.app", "Contents", "SharedSupport", "CrossOver", "bin", "wine")
		if info, err := os.Stat(wine); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return wine
		}
	}
	return ""
}

func crossOverBottle(prefixes []string, source, gameDir string) string {
	for _, prefix := range prefixes {
		for _, registered := range rglWineGameDirs(prefix) {
			if winedrive.SameDirectory(registered, source) {
				return prefix
			}
		}
	}
	for _, location := range []string{source, gameDir} {
		if resolved, err := filepath.EvalSymlinks(location); err == nil {
			for _, prefix := range prefixes {
				drive := filepath.Join(prefix, "drive_c")
				if strings.HasPrefix(resolved, drive+string(filepath.Separator)) {
					return prefix
				}
			}
		}
	}
	return ""
}
