package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"al.essio.dev/pkg/shellescape"
	"github.com/xxanqw/gtasa-open-downgrader/internal/winedrive"
	"gopkg.in/yaml.v3"
)

const bottlesAppID = "com.usebottles.bottles"

// ResolveWinePrefix locates an existing prefix without starting Wine.
func ResolveWinePrefix(selected, source, gameDir string) (string, error) {
	if selected != "" {
		return ValidateWinePrefix(selected)
	}
	for _, location := range []string{source, gameDir} {
		if prefix := containingWinePrefix(location); prefix != "" {
			return prefix, nil
		}
		if prefix := rglWinePrefixFor(location); prefix != "" {
			return prefix, nil
		}
	}
	if prefix := os.Getenv("WINEPREFIX"); prefix != "" {
		return ValidateWinePrefix(prefix)
	}
	if home, err := os.UserHomeDir(); err == nil {
		if prefix, err := ValidateWinePrefix(filepath.Join(home, ".wine")); err == nil {
			return prefix, nil
		}
	}
	return "", fmt.Errorf("choose an existing Wine prefix in Multiplayer (the folder containing drive_c and system.reg)")
}

func containingWinePrefix(location string) string {
	if resolved, err := filepath.EvalSymlinks(location); err == nil {
		location = resolved
	}
	for dir := filepath.Clean(location); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "drive_c" {
			prefix, _ := ValidateWinePrefix(filepath.Dir(dir))
			return prefix
		}
	}
	return ""
}

func rglWinePrefixes() []string {
	raw := []string{os.Getenv("WINEPREFIX")}
	if home, err := os.UserHomeDir(); err == nil {
		raw = append(raw, filepath.Join(home, ".wine"))
		data := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(data) {
			data = filepath.Join(home, ".local", "share")
		}
		for _, root := range []string{
			filepath.Join(data, "bottles", "bottles"),
			filepath.Join(home, ".var", "app", bottlesAppID, "data", "bottles", "bottles"),
		} {
			bottles, _ := os.ReadDir(root)
			for _, bottle := range bottles {
				raw = append(raw, filepath.Join(root, bottle.Name()))
			}
		}
	}
	var prefixes []string
	for _, candidate := range raw {
		if candidate == "" {
			continue
		}
		if prefix, err := ValidateWinePrefix(candidate); err == nil && !slices.Contains(prefixes, prefix) {
			prefixes = append(prefixes, prefix)
		}
	}
	return prefixes
}

func rglWinePrefixFor(source string) string {
	if !isRGLInstallDir(source) {
		return ""
	}
	for _, prefix := range rglWinePrefixes() {
		for _, dir := range rglWineGameDirs(prefix) {
			if winedrive.SameDirectory(dir, source) {
				return prefix
			}
		}
	}
	return ""
}

// WineRuntime keeps the runner and prefix together for one game environment.
type WineRuntime struct {
	prefix  string
	command string
	bottle  string
	flatpak bool
}

func DetectWineRuntime(ctx context.Context, prefix string) (WineRuntime, error) {
	runtime := WineRuntime{prefix: prefix, bottle: bottleName(prefix)}
	if runtime.bottle == "" {
		wine, err := exec.LookPath("wine")
		if err != nil {
			return WineRuntime{}, fmt.Errorf("install Wine to use %s", prefix)
		}
		runtime.command = wine
		return runtime, nil
	}
	native, err := exec.LookPath("bottles-cli")
	if err == nil {
		runtime.command = native
		if runtime.matchesBottle(ctx) {
			return runtime, nil
		}
	}
	if flatpak, err := exec.LookPath("flatpak"); err == nil && exec.CommandContext(ctx, flatpak, "info", bottlesAppID).Run() == nil {
		runtime.command, runtime.flatpak = flatpak, true
		if runtime.matchesBottle(ctx) {
			return runtime, nil
		}
	}
	return WineRuntime{}, fmt.Errorf("Bottles could not find %q at %s. Open this bottle in Bottles and check its location", runtime.bottle, prefix)
}

func bottleName(prefix string) string {
	data, err := os.ReadFile(filepath.Join(prefix, "bottle.yml"))
	if err != nil {
		return ""
	}
	var config struct {
		Name string `yaml:"Name"`
	}
	if yaml.Unmarshal(data, &config) != nil {
		return ""
	}
	return config.Name
}

func (runtime WineRuntime) String() string {
	if runtime.bottle != "" {
		return "Bottles · " + runtime.bottle
	}
	return "Wine"
}

// Bottles addresses prefixes by name. Check where that name points before
// launching, since two directories can contain copies of the same bottle.yml.
func (runtime WineRuntime) matchesBottle(ctx context.Context) bool {
	output, err := runtime.bottlesCommand("", "", "", "--json", "list", "bottles").run(ctx)
	if err != nil {
		return false
	}
	var bottles map[string]struct {
		Path       string
		CustomPath bool `json:"Custom_Path"`
	}
	if json.Unmarshal(output, &bottles) != nil || bottles[runtime.bottle].Path == "" {
		return false
	}
	bottle := bottles[runtime.bottle]
	path := bottle.Path
	if !bottle.CustomPath {
		root, err := runtime.bottlesCommand("", "", "", "info", "bottles-path").run(ctx)
		if err != nil {
			return false
		}
		path = filepath.Join(strings.TrimSpace(string(root)), path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	return err == nil && resolved == runtime.prefix
}

type wineCommand struct {
	name string
	args []string
	env  []string
	dir  string
}

func (command wineCommand) run(ctx context.Context) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command.name, command.args...)
	cmd.Env, cmd.Dir = command.env, command.dir
	return cmd.Output()
}

func (runtime WineRuntime) bottlesCommand(directory, gameDir, overrides string, args ...string) wineCommand {
	if runtime.flatpak {
		options := []string{"run"}
		for _, path := range []string{directory, gameDir} {
			if path != "" {
				options = append(options, "--filesystem="+path)
			}
		}
		if overrides != "" {
			options = append(options, "--env=WINEDLLOVERRIDES="+overrides)
		}
		args = append(append(options, "--command=bottles-cli", bottlesAppID), args...)
	}
	command := wineCommand{name: runtime.command, args: args, dir: directory}
	if overrides != "" {
		command.env = append(os.Environ(), "WINEDLLOVERRIDES="+overrides)
	}
	return command
}

func (runtime WineRuntime) nativeCommand(directory, executable, overrides string, arguments ...string) wineCommand {
	env := append(os.Environ(), "WINEPREFIX="+runtime.prefix)
	if overrides != "" {
		env = append(env, "WINEDLLOVERRIDES="+overrides)
	}
	return wineCommand{name: runtime.command, args: append([]string{executable}, arguments...), env: env, dir: directory}
}

type bottleExitError int

func (code bottleExitError) Error() string {
	return fmt.Sprintf("installer exited with status %d", code)
}
func (code bottleExitError) ExitCode() int { return int(code) }

// Run waits for a client installer or uninstaller in this prefix. Bottles'
// "run" launches in the background, so installers use its foreground shell.
func (runtime WineRuntime) Run(ctx context.Context, gameDir, directory, executable string, arguments ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	runContext := ctx
	command := runtime.nativeCommand(directory, executable, "", arguments...)
	if runtime.bottle != "" {
		input := shellescape.QuoteCommand(append([]string{executable}, arguments...))
		command = runtime.bottlesCommand(directory, gameDir, "", "shell", "--bottle", runtime.bottle, "--input", input)
		// Killing bottles-cli would leave the separate Wine process running.
		runContext = context.WithoutCancel(ctx)
	}
	output, err := command.run(runContext)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("run %q with %s: %w", executable, runtime, err)
	}
	// The Bottles shell can print the Wine status to stdout and exit zero.
	if runtime.bottle != "" {
		if output, found := strings.CutPrefix(string(output), "Command exited with status "); found {
			if code, err := strconv.Atoi(strings.SplitN(output, ".", 2)[0]); err == nil && code != 0 {
				return bottleExitError(code)
			}
		}
		if strings.HasPrefix(string(output), "ShellExecuteEx exception") {
			return fmt.Errorf("Bottles could not start %q: %s", executable, strings.TrimSpace(string(output)))
		}
	}
	return nil
}
