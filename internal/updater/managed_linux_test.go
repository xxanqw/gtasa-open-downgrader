package updater

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestPackageManagerDetection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
		dirs  []string
		want  string
	}{
		{name: "portable AppImage"},
		{name: "generic filenames", files: []string{"version", "remove"}},
		{name: "updater", files: []string{"AM-updater"}, want: "AM or AppMan"},
		{name: "locked", files: []string{"AM-LOCK"}, want: "AM or AppMan"},
		{name: "installer metadata", dirs: []string{".am-installer"}, want: "AM or AppMan"},
		{name: "Arch package", files: []string{".gtasa-open-downgrader-pacman"}, want: "Arch Linux"},
		{name: "incorrect marker types", files: []string{".am-installer"}, dirs: []string{"AM-updater", "AM-LOCK"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			image := filepath.Join(dir, "gtasa-open-downgrader")
			for _, name := range append([]string{filepath.Base(image)}, tc.files...) {
				if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range tc.dirs {
				if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
					t.Fatal(err)
				}
			}
			launcher := filepath.Join(t.TempDir(), filepath.Base(image))
			if err := os.Symlink(image, launcher); err != nil {
				t.Fatal(err)
			}
			manager := detectPackageManager(launcher)
			if tc.want == "" {
				if manager != nil {
					t.Fatalf("unexpected package manager: %s", manager.name)
				}
			} else if manager == nil || manager.name != tc.want {
				t.Fatalf("package manager = %+v, want %s", manager, tc.want)
			}
			appDir := t.TempDir()
			executable := testutil.Write(t, appDir, "usr/bin/gtasa-open-downgrader-linux", "")
			install := inspectInstallation(executable, appDir, launcher)
			if install.Path != image || !install.AppImage || (install.UpdateInstructions != "") != (manager != nil) {
				t.Fatalf("unexpected AppImage installation: %+v", install)
			}
		})
	}
}

func TestInstallationIgnoresInheritedAppImage(t *testing.T) {
	dir := t.TempDir()
	image := testutil.Write(t, dir, "unrelated.AppImage", "")
	inner := testutil.Write(t, dir, "parent-appdir/usr/bin/parent", "")
	appDir := filepath.Join(dir, "parent-appdir")
	native := testutil.Write(t, dir, "parent-appdir-native/gtasa-open-downgrader", "")
	testutil.Write(t, dir, "pacman/.gtasa-open-downgrader-pacman", "")
	managed := testutil.Write(t, dir, "pacman/gtasa-open-downgrader", "")
	symlink := filepath.Join(filepath.Dir(inner), "gtasa-open-downgrader")
	if err := os.Symlink(native, symlink); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, executable, appDir, image string
		managed                         bool
	}{
		{name: "pacman package", executable: managed, appDir: appDir, image: image, managed: true},
		{name: "native executable in similarly named directory", executable: native, appDir: appDir, image: image},
		{name: "symlink out of the bundle", executable: symlink, appDir: appDir, image: image},
		{name: "missing bundle directory", executable: native, image: image},
		{name: "invalid bundle root", executable: native, appDir: "/", image: image},
		{name: "image path is a directory", executable: inner, appDir: appDir, image: dir},
	} {
		t.Run(tc.name, func(t *testing.T) {
			install := inspectInstallation(tc.executable, tc.appDir, tc.image)
			if install.Path != tc.executable || install.AppImage || (install.UpdateInstructions != "") != tc.managed {
				t.Fatalf("unexpected installation: %+v", install)
			}
		})
	}
}

func TestManagedInstallRejectsSelfReplacement(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "gtasa-open-downgrader")
	staged := filepath.Join(dir, ".downgrader-update-staged")
	for path, body := range map[string]string{target: "installed", staged: "staged", filepath.Join(dir, ".gtasa-open-downgrader-pacman"): ""} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := Prepare(ctx, nil, Asset{}, target, nil); err == nil || !strings.Contains(err.Error(), "Arch Linux") {
		t.Fatalf("prepare error = %v, want Arch package rejection", err)
	}
	if err := StartHelper(ctx, staged, target); err == nil || !strings.Contains(err.Error(), "Arch Linux") {
		t.Fatalf("start error = %v, want Arch package rejection", err)
	}
	parent := exec.CommandContext(ctx, "true")
	if err := parent.Run(); err != nil {
		t.Fatal(err)
	}
	if err := ApplyHelper(ctx, parent.Process.Pid, staged, target); err == nil || !strings.Contains(err.Error(), "Arch Linux") {
		t.Fatalf("apply error = %v, want Arch package rejection", err)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "installed" {
		t.Fatalf("managed executable changed: %q, %v", got, err)
	}
}
