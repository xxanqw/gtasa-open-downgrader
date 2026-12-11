package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func Candidates() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return append(SteamGameDirs(filepath.Join(home, "Library", "Application Support", "Steam")), RGLGameDirs()...)
}

func CrossOverBottlesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	preference, _ := exec.Command("/usr/bin/defaults", "read", "com.codeweavers.CrossOver", "BottleDir").Output()
	return crossOverBottlesDir(home, strings.TrimSpace(string(preference)))
}

func crossOverBottlesDir(home, configured string) string {
	if filepath.IsAbs(configured) {
		return configured
	}
	return filepath.Join(home, "Library", "Application Support", "CrossOver", "Bottles")
}

func rglWinePrefixes() []string {
	return crossOverBottlePrefixes(CrossOverBottlesDir())
}

func crossOverBottlePrefixes(bottleDir string) []string {
	bottles, _ := os.ReadDir(bottleDir)
	var prefixes []string
	for _, bottle := range bottles {
		if prefix, err := ValidateWinePrefix(filepath.Join(bottleDir, bottle.Name())); err == nil && !slices.Contains(prefixes, prefix) {
			prefixes = append(prefixes, prefix)
		}
	}
	return prefixes
}

func UserData(string) string { return "" }

func RequireGameClosed() error {
	output, err := exec.Command("/bin/ps", "-ax", "-o", "comm=").Output()
	if err != nil {
		return fmt.Errorf("check GTA processes: %w", err)
	}
	for name := range strings.SplitSeq(string(output), "\n") {
		base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), `\`, "/"))
		switch strings.ToLower(base) {
		case "gta_sa.exe", "gta-sa.exe", "gtasa-pc", "gta_sa", "samp.exe", "omp-launcher.exe", "multi theft auto.exe":
			return fmt.Errorf("close %s before changing game files", base)
		}
	}
	return nil
}
