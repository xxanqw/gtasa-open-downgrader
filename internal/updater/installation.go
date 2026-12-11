package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Installation struct {
	Path               string
	AppImage           bool
	UpdateInstructions string // empty for installations that can self-update
}

// CurrentInstallation derives the update target from the running executable.
func CurrentInstallation() Installation {
	executable, _ := os.Executable()
	return inspectInstallation(executable, os.Getenv("APPDIR"), os.Getenv("APPIMAGE"))
}

func inspectInstallation(executable, appDir, image string) Installation {
	install := Installation{Path: executable}
	if runtime.GOOS == "darwin" {
		install.UpdateInstructions = "Update by replacing the application bundle with a newer macOS build."
		return install
	}
	manager := detectPackageManager(executable)
	if manager == nil {
		if target := appImageTarget(executable, appDir, image); target != "" {
			install.Path = target
			install.AppImage = true
			manager = detectPackageManager(target)
		}
	}
	if manager != nil {
		install.UpdateInstructions = manager.instructions
	}
	return install
}

func appImageTarget(executable, appDir, image string) string {
	if runtime.GOOS != "linux" || !filepath.IsAbs(executable) || !filepath.IsAbs(appDir) || !filepath.IsAbs(image) {
		return ""
	}
	root, err := filepath.EvalSymlinks(appDir)
	if err != nil || root == "/" {
		return ""
	}
	running, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	// Child processes can inherit AppImage variables from another application.
	relative, err := filepath.Rel(root, running)
	if err != nil || relative == "." || !filepath.IsLocal(relative) {
		return ""
	}
	target, err := filepath.EvalSymlinks(image)
	if err != nil {
		return ""
	}
	info, err := os.Stat(target)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return target
}

type packageManager struct {
	system       string
	name         string
	instructions string
	matches      func(dir string) bool
}

var packageManagers = []packageManager{
	{
		system:       "linux",
		name:         "Arch Linux",
		instructions: "Update with yay -Syu (add --devel for Git builds), or install the newer package archive with pacman -U.",
		matches: func(dir string) bool {
			return hasMarkerFile(dir, ".gtasa-open-downgrader-pacman")
		},
	},
	{
		system:       "linux",
		name:         "AM or AppMan",
		instructions: "Update the downgrader through AM or AppMan.",
		matches: func(dir string) bool {
			// AM renames AM-updater to AM-LOCK when the user locks updates.
			if hasMarkerFile(dir, "AM-updater") || hasMarkerFile(dir, "AM-LOCK") {
				return true
			}
			info, err := os.Stat(filepath.Join(dir, ".am-installer"))
			return err == nil && info.IsDir()
		},
	},
	{
		system:       "windows",
		name:         "Scoop",
		instructions: "Update the downgrader with scoop update gtasa-open-downgrader.",
		matches:      scoopInstallation,
	},
}

func scoopInstallation(dir string) bool {
	appDir := filepath.Dir(dir)
	if !strings.EqualFold(filepath.Base(appDir), "gtasa-open-downgrader") ||
		!strings.EqualFold(filepath.Base(filepath.Dir(appDir)), "apps") {
		return false
	}
	return hasMarkerFile(dir, "scoop-install.json") && hasMarkerFile(dir, "scoop-manifest.json") ||
		hasMarkerFile(dir, "install.json") && hasMarkerFile(dir, "manifest.json")
}

func detectPackageManager(target string) *packageManager {
	return detectPackageManagerForOS(runtime.GOOS, target)
}

func detectPackageManagerForOS(system, target string) *packageManager {
	if target == "" {
		return nil
	}
	path, err := filepath.EvalSymlinks(target)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(path)
	for i := range packageManagers {
		manager := &packageManagers[i]
		if manager.system == system && manager.matches(dir) {
			return manager
		}
	}
	return nil
}

func checkSelfUpdateAllowed(target string) error {
	if runtime.GOOS == "darwin" {
		return fmt.Errorf("update macOS by replacing the application bundle")
	}
	if manager := detectPackageManager(target); manager != nil {
		return fmt.Errorf("self-update is disabled for the %s package", manager.name)
	}
	return nil
}

func hasMarkerFile(dir, name string) bool {
	info, err := os.Stat(filepath.Join(dir, name))
	return err == nil && info.Mode().IsRegular()
}
