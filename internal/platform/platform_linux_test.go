package platform

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestDetectUsesSteamAppManifestOnLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".local", "share", "Steam")
	library := filepath.Join(t.TempDir(), "Secondary Library")
	game := filepath.Join(library, "steamapps", "common", "Renamed GTA SA")
	testutil.Write(t, root, "steamapps/libraryfolders.vdf", `"libraryfolders" { "1" { "path" "`+filepath.ToSlash(library)+`" } }`)
	testutil.Write(t, library, "steamapps/appmanifest_12120.acf", `"AppState" { "appid" "12120" "installdir" "Renamed GTA SA" }`)
	testutil.Write(t, game, "gta-sa.exe", "game")
	if got := Detect(); got != game {
		t.Fatalf("detected %q, want game from Steam manifest %q", got, game)
	}
}

func TestDetectRGLFromBottleRegistry(t *testing.T) {
	home, bottle, library := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("WINEPREFIX", "")
	bottles := filepath.Join(home, ".local", "share", "bottles", "bottles")
	for _, dir := range []string{bottles, filepath.Join(bottle, "drive_c"), filepath.Join(bottle, "dosdevices")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		filepath.Join(bottles, "Rockstar"):        bottle,
		filepath.Join(bottle, "dosdevices", "n:"): library,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	// The uninstall record remains useful if the main key points at an old copy.
	testutil.Write(t, bottle, "system.reg", `WINE REGISTRY Version 2
[Software\\Wow6432Node\\Rockstar Games\\GTA: San Andreas] 1796669278
"InstallFolder"="N:\\Old Copy"
[Software\\Wow6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\Grand Theft Auto: San Andreas] 1796669279
"InstallLocation"="N:\\games\\GTA \x4e2d\xd83c\xdfae"
[Software\\Rockstar Games\\Other Title] 1796669280
"InstallFolder"="N:\\Other Title"
`)
	testutil.Write(t, library, "Old Copy/gta_sa.exe", "game")
	testutil.Write(t, library, "Other Title/gta_sa.exe", "game")
	testutil.Write(t, library, "Other Title/title.rgl", "marker")
	installed := filepath.Join(library, "Games", "GTA 中🎮")
	testutil.Write(t, installed, "gta_sa.exe", "game")
	testutil.Write(t, installed, "title.rgl", "marker")
	if got := Detect(); got != installed {
		t.Fatalf("Detect() = %q, want %q", got, installed)
	}
	if got := Candidates(); !slices.Equal(got, []string{installed}) {
		t.Fatalf("Candidates() = %q, want only %q", got, installed)
	}
	if prefix, err := ResolveWinePrefix("", installed, t.TempDir()); err != nil || prefix != bottle {
		t.Fatalf("ResolveWinePrefix() = %q, %v, want %q", prefix, err, bottle)
	}
}
