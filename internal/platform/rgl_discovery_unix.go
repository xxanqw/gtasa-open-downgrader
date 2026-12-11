//go:build linux || darwin

package platform

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

// RGLGameDirs finds registered classic San Andreas installations in Wine prefixes.
func RGLGameDirs() []string {
	var dirs []string
	for _, prefix := range rglWinePrefixes() {
		for _, dir := range rglWineGameDirs(prefix) {
			if !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs
}

// ValidateWinePrefix returns the canonical path of an initialized prefix.
func ValidateWinePrefix(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	prefix, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		drive, driveErr := os.Stat(filepath.Join(prefix, "drive_c"))
		devices, devicesErr := os.Stat(filepath.Join(prefix, "dosdevices"))
		registry, registryErr := os.Stat(filepath.Join(prefix, "system.reg"))
		if driveErr == nil && drive.IsDir() && devicesErr == nil && devices.IsDir() && registryErr == nil && registry.Mode().IsRegular() {
			return prefix, nil
		}
	}
	return "", fmt.Errorf("%s is not an initialized Wine prefix. Choose the folder containing drive_c, dosdevices and system.reg", path)
}

func rglWineGameDirs(prefix string) []string {
	file, err := os.Open(filepath.Join(prefix, "system.reg"))
	if err != nil {
		return nil
	}
	defer file.Close()

	var dirs [len(rglInstallRegistry)][]string
	index := -1
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if header, ok := strings.CutPrefix(line, "["); ok {
			key, _, _ := strings.Cut(header, "]")
			key = strings.ToLower(strings.ReplaceAll(key, "\\\\", "\\"))
			key = strings.Replace(key, "software\\wow6432node\\", "software\\", 1)
			index = slices.IndexFunc(rglInstallRegistry[:], func(entry struct{ key, value string }) bool {
				return strings.EqualFold(entry.key, key)
			})
			continue
		}
		if index < 0 {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(name, strconv.Quote(rglInstallRegistry[index].value)) {
			continue
		}
		dir := wineRegisteredDir(prefix, decodeWineRegistryPath(value))
		if isRGLInstallDir(dir) {
			dirs[index] = append(dirs[index], dir)
		}
	}
	return slices.Concat(dirs[:]...)
}

// Wine saves registry string escapes as UTF-16 code units with up to four hex digits.
func decodeWineRegistryPath(value string) string {
	if len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' {
		return ""
	}
	value = value[1 : len(value)-1]
	var units []uint16
	for value != "" {
		part, rest, escaped := strings.Cut(value, "\\")
		units = append(units, utf16.Encode([]rune(part))...)
		if !escaped {
			break
		}
		if strings.HasPrefix(rest, "\\") {
			units = append(units, '\\')
			value = rest[1:]
			continue
		}
		if !strings.HasPrefix(rest, "x") {
			return ""
		}
		hex := rest[1:]
		n := 0
		for n < len(hex) && n < 4 && strings.ContainsRune("0123456789abcdefABCDEF", rune(hex[n])) {
			n++
		}
		unit, err := strconv.ParseUint(hex[:n], 16, 16)
		if err != nil {
			return ""
		}
		units = append(units, uint16(unit))
		value = hex[n:]
	}
	return string(utf16.Decode(units))
}

func wineRegisteredDir(prefix, windowsPath string) string {
	windowsPath = strings.ReplaceAll(windowsPath, "\\", "/")
	if len(windowsPath) < 3 || windowsPath[1:3] != ":/" {
		return ""
	}
	drive := strings.ToLower(windowsPath[:1])
	if drive[0] < 'a' || drive[0] > 'z' {
		return ""
	}
	dir := filepath.Join(prefix, "dosdevices", drive+":")
	for _, component := range strings.Split(strings.TrimPrefix(path.Clean(windowsPath[2:]), "/"), "/") {
		if _, err := os.Stat(filepath.Join(dir, component)); os.IsNotExist(err) {
			entries, _ := os.ReadDir(dir)
			index := slices.IndexFunc(entries, func(entry os.DirEntry) bool {
				return strings.EqualFold(entry.Name(), component)
			})
			if index < 0 {
				return ""
			}
			component = entries[index].Name()
		}
		dir = filepath.Join(dir, component)
	}
	resolved, _ := filepath.EvalSymlinks(dir)
	return resolved
}
