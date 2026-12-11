package multiplayer

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestRGLWineEnvironmentUsesSelectedPrefixAndDrive(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("USER", "wine-user")
	wine := testutil.Write(t, bin, "wine", "#!/bin/sh\nprintf '%s\\n' \"$WINEPREFIX\" \"$PWD\" \"$@\" > \"$WINE_TEST_LOG\"\n")
	if err := os.Chmod(wine, 0755); err != nil {
		t.Fatal(err)
	}
	selected, source := t.TempDir(), t.TempDir()
	gameParent := t.TempDir()
	gameDir := filepath.Join(gameParent, "Modded GTA")
	for _, path := range []string{gameDir, filepath.Join(selected, "drive_c", "users", "wine-user"), filepath.Join(selected, "dosdevices"), filepath.Join(source, "drive_c"), filepath.Join(source, "dosdevices")} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Write(t, selected, "system.reg", "")
	testutil.Write(t, source, "system.reg", "")
	if err := os.Symlink(gameParent, filepath.Join(selected, "dosdevices", "n:")); err != nil {
		t.Fatal(err)
	}
	env, runner, name, err := RGLWineEnvironment(context.Background(), gameDir, filepath.Join(source, "drive_c"), selected)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Wine" || env.WinePrefix != selected || env.WindowsGameDir != `N:\Modded GTA` || env.PortableOpenMP {
		t.Fatalf("unexpected environment: %+v (%s)", env, name)
	}
	if want := filepath.Join(selected, "drive_c", "users", "wine-user", "AppData", "Local"); env.LocalAppData != want {
		t.Fatalf("LocalAppData = %q, want %q", env.LocalAppData, want)
	}
	log := filepath.Join(t.TempDir(), "wine.log")
	t.Setenv("WINE_TEST_LOG", log)
	exe := testutil.Write(t, t.TempDir(), "setup.exe", "")
	args, err := runner.Prepare(context.Background(), ClientSAMP, env)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`/D=N:\Modded GTA`}; !reflect.DeepEqual(args, want) {
		t.Fatalf("SA-MP args = %q, want %q", args, want)
	}
	if err := runner.Run(context.Background(), exe, args...); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(log)
	if want := selected + "\n" + filepath.Dir(exe) + "\n" + exe + "\n" + args[0] + "\n"; err != nil || string(got) != want {
		t.Fatalf("Wine invocation = %q, want %q (%v)", got, want, err)
	}
	if _, runner, _, err := RGLWineEnvironment(context.Background(), gameDir, filepath.Join(source, "drive_c"), t.TempDir()); err == nil || runner != nil {
		t.Fatalf("invalid explicit prefix accepted: %v", err)
	}
}
