package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/launcherversion"
	"golang.org/x/mod/semver"
)

func compileResource(windres, version, name string) error {
	rc := "scripts/windows.rc"
	output := "cmd/downgrader/resources_windows_amd64.syso"
	flags := "0"
	var components []string

	switch name {
	case "gtasa-open-downgrader-windows.exe", "gtasa-open-downgrader-windows-offline.exe":
		version = "v" + strings.TrimPrefix(version, "v")
		if !semver.IsValid(version) {
			return fmt.Errorf("invalid downgrader version %q", version)
		}
		prerelease := semver.Prerelease(version)
		if prerelease != "" {
			flags = "VS_FF_PRERELEASE"
		}
		core := strings.TrimPrefix(strings.TrimSuffix(semver.Canonical(version), prerelease), "v")
		components = append(strings.Split(core, "."), "0")
		version = strings.TrimPrefix(version, "v")
	case "gta-sa.exe":
		if !launcherversion.Valid(version) {
			return fmt.Errorf("invalid launcher version %q", version)
		}
		rc = "scripts/windows-launcher.rc"
		output = "cmd/steam-launcher/resources_windows_amd64.syso"
		components = []string{version, "0", "0", "0"}
	default:
		return fmt.Errorf("unknown Windows executable %q", name)
	}

	fixedVersion := strings.Join(components, ",")
	for _, component := range components {
		if _, err := strconv.ParseUint(component, 10, 16); err != nil {
			// The version string still holds components larger than a Windows version word.
			fixedVersion = "0,0,0,0"
			break
		}
	}

	buildDir, err := os.MkdirTemp("scripts", ".windows-resource-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(buildDir)
	header := fmt.Sprintf(`#define GTASA_FIXED_VERSION %s
#define GTASA_FILE_FLAGS %s
#define GTASA_VERSION_TEXT %q
#define GTASA_FILE_NAME %q
`, fixedVersion, flags, version, name)
	if err := os.WriteFile(filepath.Join(buildDir, "windows-version-build.h"), []byte(header), 0600); err != nil {
		return err
	}
	cmd := exec.Command(windres, "-I", filepath.ToSlash(buildDir), "-i", rc, "-O", "coff", "-o", output)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/windows-resource.go WINDRES VERSION EXE_NAME")
		os.Exit(2)
	}
	if err := compileResource(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
