package multiplayer

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestCrossOverClientEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Discovery also works on a Mac without CrossOver installed. No real wine
	// commands are executed in this fixture.
	wine := testutil.Write(t, home, "Applications/CrossOver.app/Contents/SharedSupport/CrossOver/bin/wine", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(wine, 0755); err != nil {
		t.Fatal(err)
	}
	prefix := filepath.Join(home, "Test Bottle")
	game := filepath.Join(home, "Game Library", "My Game")
	for _, dir := range []string{game, filepath.Join(prefix, "dosdevices"), filepath.Join(prefix, "drive_c")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Write(t, prefix, "system.reg", "")
	testutil.Write(t, game, "samp.exe", "MZ")
	testutil.Write(t, game, "samp.dll", "MZ")
	testutil.Write(t, prefix, "drive_c/Program Files (x86)/MTA San Andreas 1.6/Multi Theft Auto.exe", "MZ")
	testutil.Write(t, prefix, "drive_c/users/crossover/AppData/Local/mp.open.launcher/gtasa-downgrader/omp-launcher.exe", "MZ")
	drive := filepath.Join(prefix, "dosdevices", "y:")
	if err := os.Symlink(filepath.Dir(game), drive); err != nil {
		t.Fatal(err)
	}
	if _, runner, _, err := CrossOverEnvironment(game, "", prefix); err == nil || runner != nil {
		t.Fatal("accepted a generic Wine prefix as a CrossOver bottle")
	}
	testutil.Write(t, prefix, "cxbottle.conf", "")
	env, runner, name, err := CrossOverEnvironment(game, "", prefix)
	if err != nil || runner == nil || name != "CrossOver" || env.WindowsGameDir != `Y:\My Game` || !env.PortableOpenMP {
		t.Fatalf("CrossOver environment = %+v, %s, %v", env, name, err)
	}
	clients := Detect(env)
	for _, id := range []ClientID{ClientOpenMP, ClientSAMP, ClientMTA} {
		c, ok := Find(clients, id)
		if !ok || !c.Installed || (id == ClientOpenMP && !c.Portable) {
			t.Fatalf("client %s missing from %+v", id, clients)
		}
	}
	recorder := &registryRecorder{}
	err = prepareCrossOver(context.Background(), recorder, ClientSAMP, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.calls) != 2 || !reflect.DeepEqual(recorder.calls[1], []string{"add", `HKCU\Software\SAMP`, "/v", "gta_sa_exe", "/t", "REG_SZ", "/d", `Y:\My Game\gta_sa.exe`, "/f", "/reg:32"}) {
		t.Fatalf("unexpected registry writes: %q", recorder.calls)
	}
	if err := os.Remove(drive); err != nil {
		t.Fatal(err)
	}
	if _, err := runner.Prepare(context.Background(), ClientOpenMP, env); err == nil {
		t.Fatal("client would launch with a stale drive mapping")
	}
}

type registryRecorder struct{ calls [][]string }

func (r *registryRecorder) Run(_ context.Context, _ string, args ...string) error {
	r.calls = append(r.calls, args)
	return nil
}
