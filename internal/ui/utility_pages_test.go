package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestManagedInstallLeavesAppUpdatesToPackageManager(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("package manager detection is Linux-only")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPDIR", filepath.Dir(executable))
	for marker, instructions := range map[string]string{"AM-updater": "AM or AppMan", ".gtasa-open-downgrader-pacman": "pacman -U"} {
		t.Run(marker, func(t *testing.T) {
			dir := t.TempDir()
			image := filepath.Join(dir, "gtasa-open-downgrader")
			for _, path := range []string{image, filepath.Join(dir, marker)} {
				if err := os.WriteFile(path, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("APPIMAGE", image)
			w := newTestWindow(t)
			if w.updateButton != nil || w.updateSource != nil || !strings.Contains(w.appInstallation.UpdateInstructions, instructions) {
				t.Fatalf("unexpected update configuration for managed installation: %+v", w.appInstallation)
			}
		})
	}
}

func TestUtilityPagesKeepActionsCompact(t *testing.T) {
	w := newTestWindow(t)
	root := verifiedTestGame(t, w)
	if err := os.WriteFile(filepath.Join(root, "gta_sa.exe"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, size := range []fyne.Size{fyne.NewSize(940, 640), fyne.NewSize(640, 480)} {
		w.window.Resize(size)
		for _, page := range []string{hubTools, hubRecovery} {
			w.showHub(page)
			captureUX(t, w, fmt.Sprintf("%s-%d", page, int(size.Width)))
			for _, label := range []string{"Apply 4GB patch", "Revert 4GB patch", "Import mod archive", "Restore original files", "Delete backups…", "Delete user data…"} {
				button := findButton(w.hubPages[page], label)
				if button != nil && button.Size().Height > 40 {
					t.Fatalf("%s action stretched to %v", label, button.Size())
				}
			}
		}
	}
	revert := findButton(w.hubPages[hubTools], "Revert 4GB patch")
	if revert == nil || revert.Disabled() {
		t.Fatal("4GB patch revert is unavailable for a verified game")
	}
	w.showHub(hubRecovery)
	button := findButton(w.hubPages[hubRecovery], "Delete user data…")
	if runtime.GOOS == "darwin" {
		if button != nil {
			t.Fatal("user-data deletion is unavailable on macOS")
		}
		return
	}
	if button == nil {
		t.Fatal("user-data deletion action is missing")
	}
	button.OnTapped()
	if !appwidget.ModalOpen(w.window) || !w.promptActive || findButton(w.window.Canvas().Overlays().Top(), "Delete user data permanently") == nil {
		t.Fatal("deletion bypasses confirmation")
	}
}
