package platform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestCrossOverDiscoversRegisteredRockstarInstall(t *testing.T) {
	for _, test := range []struct {
		name   string
		custom bool
	}{
		{name: "default bottle"},
		{name: "custom bottle directory and drive", custom: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			bottleDir := filepath.Join(home, "Library", "Application Support", "CrossOver", "Bottles")
			var configured string
			if test.custom {
				configured = t.TempDir()
				bottleDir = configured
			}
			bottle := filepath.Join(bottleDir, "Games")
			driveC := filepath.Join(bottle, "drive_c")
			devices := filepath.Join(bottle, "dosdevices")
			for _, dir := range []string{driveC, devices} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}
			drive, library := "C", driveC
			if test.custom {
				drive, library = "D", t.TempDir()
			}
			if err := os.Symlink(library, filepath.Join(devices, strings.ToLower(drive)+":")); err != nil {
				t.Fatal(err)
			}
			const folder = "Program Files/Rockstar Games/Grand Theft Auto San Andreas"
			testutil.Write(t, library, folder+"/gta_sa.exe", "game")
			testutil.Write(t, library, folder+"/title.rgl", "Rockstar edition")
			testutil.Write(t, bottle, "system.reg", fmt.Sprintf(`WINE REGISTRY Version 2
[Software\\Wow6432Node\\Rockstar Games\\GTA: San Andreas] 1797014286
"InstallFolder"="%s:\\Program Files\\Rockstar Games\\Grand Theft Auto San Andreas"
`, drive))
			testutil.Write(t, bottleDir, "Invalid/system.reg", "not a bottle")

			prefixes := crossOverBottlePrefixes(crossOverBottlesDir(home, configured))
			if len(prefixes) != 1 {
				t.Fatalf("found %q, want only the initialized CrossOver bottle", prefixes)
			}
			want, err := filepath.EvalSymlinks(filepath.Join(library, filepath.FromSlash(folder)))
			if err != nil {
				t.Fatal(err)
			}
			if got := rglWineGameDirs(prefixes[0]); !slices.Equal(got, []string{want}) {
				t.Fatalf("detected %q, want registered game %q", got, want)
			}
			copyDir := t.TempDir()
			if got := crossOverBottle(prefixes, want, copyDir); got != prefixes[0] {
				t.Fatalf("copy outside the bottle resolved to %q, want %q", got, prefixes[0])
			}
			if got := crossOverBottle(prefixes, "", copyDir); got != "" {
				t.Fatalf("unrelated copy resolved to %q", got)
			}
		})
	}
}

func TestCrossOverRunKeepsWindowsPathsAndWaitsForChildren(t *testing.T) {
	root := t.TempDir()
	bottle := filepath.Join(root, "Test Bottle")
	testutil.Write(t, bottle, "system.reg", "")
	testutil.Write(t, bottle, "cxbottle.conf", "")
	exe := testutil.Write(t, bottle, "drive_c/Some Folder/client.exe", "MZ")
	if err := os.Mkdir(filepath.Join(bottle, "dosdevices"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../drive_c", filepath.Join(bottle, "dosdevices", "c:")); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "invocation")
	t.Setenv("CX_TEST_OUTPUT", output)
	wine := testutil.Write(t, root, "wine", "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$CX_TEST_OUTPUT\"\nexit \"$CX_TEST_RESULT\"\n")
	if err := os.Chmod(wine, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CX_TEST_RESULT", "0")
	cx := CrossOver{wine: wine, bottle: bottle}
	if err := cx.Run(context.Background(), exe, `/D=Y:\My Game`); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	want := []string{"--bottle", bottle, "--workdir", `C:\Some Folder`, "--no-gui", "--no-convert", "--dll", asiLoaderOverride, "--wait-children", "--no-quotes", "--cx-app", `C:\Some Folder\client.exe`, "--", `/D=Y:\My Game`}
	if err != nil || !slices.Equal(strings.Split(strings.TrimSpace(string(got)), "\n"), want) {
		t.Fatalf("CrossOver command: %q, %v", got, err)
	}
	t.Setenv("CX_TEST_RESULT", "17")
	if err := cx.Run(context.Background(), exe, "-P", "private-password"); err == nil || strings.Contains(err.Error(), "private-password") {
		t.Fatalf("unsafe or missing launch error: %v", err)
	}
}
