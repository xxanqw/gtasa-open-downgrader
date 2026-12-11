package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

func TestGameFolderChooserListsAllDetectedInstallations(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a Wine registry fixture")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	steam := filepath.Join(home, ".local", "share", "Steam")
	library := filepath.Join(home, "Games", "Steam Library")
	testutil.Write(t, steam, "steamapps/libraryfolders.vdf", `"libraryfolders" { "1" { "path" "`+filepath.ToSlash(library)+`" } }`)
	testutil.Write(t, steam, "steamapps/appmanifest_12120.acf", `"AppState" { "appid" "12120" "installdir" "Grand Theft Auto San Andreas" }`)
	testutil.Write(t, library, "steamapps/appmanifest_12120.acf", `"AppState" { "appid" "12120" "installdir" "Grand Theft Auto San Andreas German" }`)
	global := filepath.Join(steam, "steamapps", "common", "Grand Theft Auto San Andreas")
	german := filepath.Join(library, "steamapps", "common", "Grand Theft Auto San Andreas German")
	testutil.Write(t, global, "gta-sa.exe", "Steam Global")
	testutil.Write(t, german, "gta-sa.exe", "Steam German")

	prefix := t.TempDir()
	t.Setenv("WINEPREFIX", prefix)
	testutil.Write(t, prefix, "system.reg", `WINE REGISTRY Version 2
[Software\\Wow6432Node\\Rockstar Games\\GTA: San Andreas] 1796669278
"InstallFolder"="C:\\Program Files\\Rockstar Games\\Grand Theft Auto San Andreas"
`)
	testutil.Write(t, prefix, "dosdevices/.fixture", "")
	if err := os.Symlink("../drive_c", filepath.Join(prefix, "dosdevices", "c:")); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(prefix, "drive_c", "Program Files", "Rockstar Games", "Grand Theft Auto San Andreas")
	testutil.Write(t, root, "gta_sa.exe", "game")
	testutil.Write(t, root, "title.rgl", "marker")

	manifest := game.Manifest{SourceVersions: []game.SourceVersion{
		{Name: "NewSteam R2", EXEHash: testutil.Hash("Steam Global")},
		{Name: "NewSteam R2 (German)", EXEHash: testutil.Hash("Steam German")},
		{Name: game.RGLGlobalName, EXEHash: testutil.Hash("game")},
	}}
	folders := findGameFolders(t.Context(), global, manifest)
	want := []gameFolder{
		{path: global, edition: "NewSteam R2 (Global)", current: true},
		{path: german, edition: "NewSteam R2 (German)"},
		{path: root, edition: game.RGLGlobalName},
	}
	if !slices.Equal(folders, want) {
		t.Fatalf("found %+v, want %+v", folders, want)
	}
	copyDir := filepath.Join(home, "Games", "GTA San Andreas (Modded)")
	testutil.Write(t, copyDir, "gta_sa.exe", "moddable game")
	testutil.Write(t, copyDir, ".downgrader/rgl-copy.json", `{"source":`+strconv.Quote(root)+`}`)
	fromCopy := findGameFolders(t.Context(), copyDir, manifest)
	if len(fromCopy) != len(want)+1 || fromCopy[0] != (gameFolder{path: copyDir, edition: "Rockstar moddable copy", current: true}) {
		t.Fatalf("current moddable copy was not listed with the discovered installations: %+v", fromCopy)
	}

	w := newTestWindow(t)
	w.window.Resize(fyne.NewSize(640, 480))
	w.path.SetText(global)
	w.showGameFolders(folders)
	overlay := w.window.Canvas().Overlays().Top()
	var use *appwidget.Button
	for _, folder := range want {
		use = findButton(overlay, "Use "+folder.edition+" folder at "+folder.path)
		if use == nil {
			t.Fatalf("folder chooser skipped %s", folder.edition)
		}
	}
	if findButton(overlay, "Browse…") == nil {
		t.Fatal("manual browsing is unavailable")
	}
	captureUX(t, w, "detected-game-folders-compact")
	w.window.Resize(fyne.NewSize(940, 640))
	captureUX(t, w, "detected-game-folders-desktop")
	test.Tap(use)
	if w.path.Text != root {
		t.Fatalf("selected %q, want %q", w.path.Text, root)
	}
}

func TestRockstarGameUsesCopyActionsAndLocalRecovery(t *testing.T) {
	w := newTestWindow(t)
	w.window.Resize(fyne.NewSize(640, 480))
	root := t.TempDir()
	w.path.SetText(root)
	w.scanPath = root
	w.rglGame, w.rglNeedsCopy = true, true
	w.patchDir = ""
	w.refreshEnabled()
	home := w.rockstarHome
	if !home.root.Visible() || !home.download.Visible() || !home.importZIP.Visible() || !home.openCopy.Visible() || w.gameHeader.Visible() {
		t.Fatal("identified Rockstar source without patches lost its launcher setup actions")
	}
	captureUX(t, w, "rockstar-source-missing-patches")

	w.patchDir = "patches"
	w.rows = []game.Row{{Path: "gta_sa.exe", Status: "Original (Needs Patch)", NeedsPatch: "Yes"}}
	w.rglBundle, w.rglPatchSupport = true, true
	w.refreshEnabled()
	if w.hubNav[hubRecovery].Visible() || w.hubNav[hubMods].Visible() || w.hubNav[hubMultiplayer].Visible() ||
		w.rglAdvanced.Visible() || home.download.Visible() || w.fileResults.Visible() || !home.createCopy.Visible() || home.createCopy.Disabled() {
		t.Fatal("Rockstar source did not prioritize creating a copy")
	}
	w.showHub(hubRecovery)
	if w.hubSelected != hubDowngrade {
		t.Fatal("Recovery opened on the Rockstar source")
	}
	captureUX(t, w, "rockstar-source")
	test.Tap(home.manage)
	if home.root.Visible() || !w.fileResults.Visible() || !w.fileControls.Visible() || !w.gameHeader.Visible() {
		t.Fatal("Manage install did not reveal the folder and file checks")
	}
	test.Tap(w.rglBack)
	if !home.root.Visible() || w.fileResults.Visible() || w.gameHeader.Visible() {
		t.Fatal("returning to the launcher exposed the folder or file checks")
	}
	w.error(errors.New("copy destination already exists"))
	overlay := w.window.Canvas().Overlays().Top()
	if findButton(overlay, "Game setup") == nil || findButton(overlay, "Open Recovery") != nil || w.path.Text != root {
		t.Fatal("failed copy did not offer to return to its source setup")
	}
	appwidget.DismissModals(w.window)

	copyDir := verifiedTestGame(t, w)
	w.rglGame, w.rglCopyFrom = true, root
	prefix := filepath.Join(t.TempDir(), "Rockstar")
	testutil.Write(t, prefix, "drive_c/users/profile/user.dat", "")
	testutil.Write(t, prefix, "dosdevices/mapping", "")
	testutil.Write(t, prefix, "system.reg", "")
	t.Setenv("WINEPREFIX", prefix)
	w.refreshEnabled()
	if !w.playRGL.Visible() || !w.hubNav[hubMods].Visible() || !w.hubNav[hubMultiplayer].Visible() ||
		w.hubNav[hubRecovery].Visible() || w.rglAdvanced.Visible() || w.fileResults.Visible() {
		t.Fatal("verified copy should show platform-appropriate controls")
	}
	if !home.root.Visible() || w.rglWineSummary.Visible() || w.gameHeader.Visible() {
		t.Fatal("ready copy should open in the launcher with management controls collapsed")
	}
	captureUX(t, w, "rockstar-copy")
	w.window.Resize(fyne.NewSize(940, 640))
	captureUX(t, w, "rockstar-copy-desktop")
	test.Tap(home.manage)
	if runtime.GOOS == "linux" && (!w.rglWineSummary.Visible() || !strings.Contains(w.rglWinePath.Text, prefix) || w.steamTool.Visible()) {
		t.Fatal("Manage install did not show the selected Wine prefix")
	}
	captureUX(t, w, "rockstar-manage-install")
	test.Tap(w.rglBack)

	testutil.Write(t, copyDir, "gta_sa.exe", "game")
	testutil.Write(t, copyDir, "backups/gta_sa.exe", "original shipped executable")
	w.rglRestoreAvailable = patch.HasRestoreBackups(context.Background(), copyDir)
	w.refreshEnabled()
	w.showHub(hubTools)
	if !w.rglAdvanced.Visible() || w.rglRestore.Disabled() {
		t.Fatal("copy-local restore is unavailable in Advanced")
	}
	for _, name := range []string{"Clear saves, settings and gallery", "Repair installation path in Registry", "Create desktop shortcut", "Delete downgrade backups"} {
		if w.gameToolAvailable(name) {
			t.Fatalf("shared or destructive RGL tool is still available: %s", name)
		}
	}
	test.Tap(w.rglRestore)
	if findButton(w.window.Canvas().Overlays().Top(), "Restore original files") == nil {
		t.Fatal("restore requires a copy-specific confirmation")
	}
	appwidget.DismissModals(w.window)
	w.showHub(hubDowngrade)
	verifiedTestGame(t, w)
	if !w.hubNav[hubRecovery].Visible() || !w.fileResults.Visible() || w.rglAdvanced.Visible() || w.playRGL.Visible() {
		t.Fatal("Rockstar-only UI leaked into the Steam installation")
	}
}

func TestRockstarMultiplayerPutsWineFirst(t *testing.T) {
	w := newTestWindow(t)
	w.window.Resize(fyne.NewSize(640, 480))
	root := verifiedTestGame(t, w)
	w.rglGame = true
	w.refreshEnabled()
	w.busy = true
	w.showHub(hubMultiplayer)
	w.busy = false
	env := multiplayer.Environment{GameDir: root, WinePrefix: "/mnt/nvme/Rockstar"}
	clients := multiplayer.Detect(env)
	w.showMultiplayerInline(root, entrypoint.Status{State: entrypoint.NotInstalled}, env, multiplayer.DirectRunner{}, "Bottles · Rockstar", nil, clients)
	sections := w.multiplayerBody.Objects[0].(*fyne.Container).Objects
	if runtime.GOOS == "linux" && (findButton(sections[0], "Choose prefix…") == nil || findButton(sections[len(sections)-1], "Steam launch options") == nil) {
		t.Fatal("Wine prefix and optional Steam controls are out of order")
	}
	if runtime.GOOS == "darwin" {
		if findButton(sections[0], "Choose bottle…") == nil || findButton(w.multiplayerBody, "Reset choice") != nil {
			t.Fatal("expected CrossOver controls without a Steam mode chooser")
		}
	} else {
		steam := sections[len(sections)-1].(*fyne.Container)
		if title := steam.Objects[0].(*widget.Label).Text; title != "Launch through Steam" {
			t.Fatalf("unexpected launch section %q", title)
		}
		card := sections[len(sections)-2]
		if findButton(card, "Reset choice") == nil || findButton(card, "Check updates") == nil {
			t.Fatal("mode chooser controls did not remain available")
		}
	}
	captureUX(t, w, "rockstar-multiplayer")
	w.window.Resize(fyne.NewSize(940, 720))
	scroll := w.hubPages[hubMultiplayer].(*container.Scroll)
	scroll.Refresh()
	captureUX(t, w, "rockstar-multiplayer-launch")
}
