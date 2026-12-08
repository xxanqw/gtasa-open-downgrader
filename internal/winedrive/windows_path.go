package winedrive

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WindowsPath translates a host path using the prefix's most specific drive mapping.
func WindowsPath(prefix, hostPath string) (string, error) {
	hostPath, err := filepath.Abs(hostPath)
	if err != nil {
		return "", err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(hostPath); resolveErr == nil {
		hostPath = resolved
	}
	dosDevices := filepath.Join(prefix, "dosdevices")
	entries, err := os.ReadDir(dosDevices)
	if err != nil {
		return "", fmt.Errorf("read Wine drive mappings: %w", err)
	}
	bestRoot, bestDrive := "", ""
	for _, entry := range entries {
		name := strings.ToLower(entry.Name())
		if len(name) != 2 || name[1] != ':' || name[0] < 'a' || name[0] > 'z' {
			continue
		}
		root, resolveErr := filepath.EvalSymlinks(filepath.Join(dosDevices, entry.Name()))
		if resolveErr != nil {
			continue
		}
		root, resolveErr = filepath.Abs(root)
		if resolveErr != nil || len(root) < len(bestRoot) {
			continue
		}
		relative, relErr := filepath.Rel(root, hostPath)
		if relErr != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			continue
		}
		bestRoot, bestDrive = root, strings.ToUpper(name[:1])
	}
	if bestDrive == "" {
		return "", fmt.Errorf("path %q is not available through Wine prefix %q", hostPath, prefix)
	}
	relative, err := filepath.Rel(bestRoot, hostPath)
	if err != nil {
		return "", err
	}
	if relative == "." {
		return bestDrive + `:\`, nil
	}
	return bestDrive + `:\` + strings.ReplaceAll(relative, string(filepath.Separator), `\`), nil
}
