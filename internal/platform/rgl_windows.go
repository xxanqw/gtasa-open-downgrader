package platform

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// RGLGameDirs finds registered classic San Andreas installations in both registry views.
func RGLGameDirs() []string {
	var dirs []string
	for _, entry := range rglInstallRegistry {
		for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
			key, err := registry.OpenKey(registry.LOCAL_MACHINE, entry.key, registry.QUERY_VALUE|view)
			if err != nil {
				continue
			}
			dir, kind, err := key.GetStringValue(entry.value)
			key.Close()
			if err == nil && kind == registry.EXPAND_SZ {
				dir, err = registry.ExpandString(dir)
			}
			if err != nil {
				continue
			}
			dir = filepath.Clean(dir)
			if isRGLInstallDir(dir) && !slices.ContainsFunc(dirs, func(path string) bool { return strings.EqualFold(dir, path) }) {
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs
}

func rglGameCommand(_ context.Context, executable, _, _ string) (*exec.Cmd, error) {
	return exec.Command(executable), nil
}
