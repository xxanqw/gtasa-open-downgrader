package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func rglGameCommand(ctx context.Context, executable, source, selectedPrefix string) (*exec.Cmd, error) {
	gameDir := filepath.Dir(executable)
	prefix, err := ResolveWinePrefix(selectedPrefix, source, gameDir)
	if err != nil {
		return nil, err
	}
	wine, err := DetectWineRuntime(ctx, prefix)
	if err != nil {
		return nil, err
	}
	overrides := asiLoaderOverride
	if existing := strings.Trim(os.Getenv("WINEDLLOVERRIDES"), ";"); existing != "" {
		overrides = existing + ";" + overrides
	}
	command := wine.nativeCommand(gameDir, executable, overrides)
	if wine.bottle != "" {
		command = wine.bottlesCommand(gameDir, "", overrides, "run", "--bottle", wine.bottle, "--executable", executable)
	}
	// The game outlives the short-lived launch operation.
	cmd := exec.Command(command.name, command.args...)
	cmd.Env = command.env
	return cmd, nil
}
