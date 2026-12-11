package launcherapp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
)

func TestSinglePlayerUsesRealExecutableAndPassesArguments(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, entrypoint.RealGameExecutable), []byte("game"), 0644); err != nil {
		t.Fatal(err)
	}
	var got []string
	runtime := &Runtime{GameDir: root, Execute: func(_ context.Context, dir, exe string, args ...string) error {
		got = append([]string{dir, exe}, args...)
		return nil
	}}
	if err := runtime.SinglePlayer(context.Background(), "-windowed"); err != nil {
		t.Fatal(err)
	}
	want := []string{root, filepath.Join(root, entrypoint.RealGameExecutable), "-windowed"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("call = %#v, want %#v", got, want)
	}
}

func TestRunningUnderProton(t *testing.T) {
	t.Setenv("STEAM_COMPAT_DATA_PATH", "")
	t.Setenv("STEAM_COMPAT_CLIENT_INSTALL_PATH", "")
	t.Setenv("PROTON_VERSION", "")
	if RunningUnderProton() {
		t.Fatal("native environment detected as Proton")
	}
	t.Setenv("STEAM_COMPAT_DATA_PATH", "/tmp/compatdata")
	if !RunningUnderProton() {
		t.Fatal("Steam compatibility environment was not detected")
	}
}

func TestSinglePlayerNeverFallsBackToLauncher(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, entrypoint.SteamExecutable), []byte("launcher"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := New(root).SinglePlayer(context.Background()); err == nil {
		t.Fatal("launcher recursively executed itself")
	}
}

func TestSAMPStagesModsWithoutModLoader(t *testing.T) {
	root := t.TempDir()
	t.Setenv("STEAM_COMPAT_DATA_PATH", filepath.Join(root, "prefix"))
	for name, contents := range map[string]string{
		"samp.exe":              "samp.exe",
		"samp.dll":              "samp.dll",
		"modloader.asi":         "modloader.asi",
		"stream.ini":            "original stream",
		"modloader/.downgrader": `{"schema_version":2,"installed_mods":["ASI Loader","ModLoader","SilentPatch","Widescreen Fixes","SkyGFX"]}`,
		"modloader/SilentPatch/SilentPatchSA.asi":         "silent patch",
		"modloader/SilentPatch/ReadMe.txt":                "documentation",
		"modloader/WidescreenFix/GTASA.WidescreenFix.asi": "widescreen",
		"modloader/WidescreenFix/GTASA.WidescreenFix.ini": "settings",
		"modloader/SkyGFX/stream.ini":                     "mod stream",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	snapshotCalls := 0
	runtime := &Runtime{
		GameDir: root,
		snapshotGameProcesses: func() (gameProcessSet, error) {
			snapshotCalls++
			return gameProcessSet{}, nil
		},
		waitForGameProcess: func(_ context.Context, before gameProcessSet, launcherDone <-chan struct{}) (bool, error) {
			<-launcherDone
			if len(before) != 0 {
				t.Fatal("a pre-existing GTA process must prevent preparation")
			}
			if data, err := os.ReadFile(filepath.Join(root, "SilentPatchSA.asi")); err != nil || string(data) != "silent patch" {
				t.Fatalf("multiplayer overlay was removed before GTA exited: %q, %v", data, err)
			}
			return true, nil
		},
		Execute: func(_ context.Context, _, _ string, _ ...string) error {
			active, disabled := runtimePaths(root)
			if _, err := os.Stat(active); !os.IsNotExist(err) {
				t.Fatalf("Mod Loader remained active during SA-MP launch: %v", err)
			}
			if data, err := os.ReadFile(disabled); err != nil || string(data) != "modloader.asi" {
				t.Fatalf("Mod Loader was not preserved: %q, %v", data, err)
			}
			if data, err := os.ReadFile(filepath.Join(root, "SilentPatchSA.asi")); err != nil || string(data) != "silent patch" {
				t.Fatalf("SilentPatch was not staged directly: %q, %v", data, err)
			}
			if data, err := os.ReadFile(filepath.Join(root, "stream.ini")); err != nil || string(data) != "mod stream" {
				t.Fatalf("replacement file was not staged: %q, %v", data, err)
			}
			if _, err := os.Stat(filepath.Join(root, "GTASA.WidescreenFix.asi")); !os.IsNotExist(err) {
				t.Fatalf("Proton-incompatible Widescreen Fix ASI was staged: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "GTASA.WidescreenFix.ini")); !os.IsNotExist(err) {
				t.Fatalf("Proton-incompatible Widescreen Fix settings were staged: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "ReadMe.txt")); !os.IsNotExist(err) {
				t.Fatalf("documentation was staged into the game root: %v", err)
			}
			return nil
		},
	}
	if err := runtime.Multiplayer(context.Background(), multiplayer.ClientSAMP); err != nil {
		t.Fatal(err)
	}
	active, disabled := runtimePaths(root)
	if data, err := os.ReadFile(active); err != nil || string(data) != "modloader.asi" {
		t.Fatalf("Mod Loader was not restored: %q, %v", data, err)
	}
	if _, err := os.Stat(disabled); !os.IsNotExist(err) {
		t.Fatalf("disabled copy remained after launch: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "SilentPatchSA.asi")); !os.IsNotExist(err) {
		t.Fatalf("temporary SilentPatch file remained after launch: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "stream.ini")); err != nil || string(data) != "original stream" {
		t.Fatalf("overwritten file was not restored: %q, %v", data, err)
	}
}

func TestNativeOverlaySkipsWidescreenFix(t *testing.T) {
	t.Setenv("STEAM_COMPAT_DATA_PATH", "")
	t.Setenv("STEAM_COMPAT_CLIENT_INSTALL_PATH", "")
	t.Setenv("PROTON_VERSION", "")
	root := t.TempDir()
	for name, contents := range map[string]string{
		"modloader/.downgrader":                           `{"schema_version":2,"installed_mods":["Widescreen Fixes"]}`,
		"modloader/WidescreenFix/GTASA.WidescreenFix.asi": "widescreen",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runtime := New(root)
	if err := runtime.stageMultiplayerOverlay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "GTASA.WidescreenFix.asi")); !os.IsNotExist(err) {
		t.Fatalf("native multiplayer staged Widescreen Fix: %v", err)
	}
	if err := runtime.restoreMultiplayerOverlay(); err != nil {
		t.Fatal(err)
	}
}

func TestMTATemporarilyDisablesAndRestoresModLoader(t *testing.T) {
	root := t.TempDir()
	for name, contents := range map[string]string{
		"modloader.asi":                "loader",
		"clients/Multi Theft Auto.exe": "mta",
		multiplayer.ConfigPath:         `{"schema_version":1,"clients":{"mta":{"executable":"clients/Multi Theft Auto.exe"}}}`,
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runtime := &Runtime{
		GameDir: root,
		Execute: func(_ context.Context, _, _ string, _ ...string) error {
			active, _ := runtimePaths(root)
			if _, err := os.Stat(active); !os.IsNotExist(err) {
				t.Fatalf("Mod Loader remained active during MTA launch: %v", err)
			}
			return nil
		},
	}
	if err := runtime.Multiplayer(context.Background(), multiplayer.ClientMTA); err != nil {
		t.Fatal(err)
	}
	active, _ := runtimePaths(root)
	if data, err := os.ReadFile(active); err != nil || string(data) != "loader" {
		t.Fatalf("Mod Loader was not restored after MTA: %q, %v", data, err)
	}
}

func TestOpenMPUsesCommandLineConnection(t *testing.T) {
	root := t.TempDir()
	t.Setenv("STEAM_COMPAT_DATA_PATH", filepath.Join(root, "prefix"))
	for name, contents := range map[string]string{
		"modloader.asi":                                                     "loader",
		"modloader/.downgrader":                                             `{"schema_version":2,"installed_mods":["ASI Loader","ModLoader","SilentPatch"]}`,
		"modloader/SilentPatch/SilentPatchSA.asi":                           "silent patch",
		"modloader/WidescreenFix/GTASA.WidescreenFix.asi":                   "widescreen",
		"modloader/FramerateVigilante/FramerateVigilante.asi":               "framerate",
		"modloader/GInput/GInputSA.asi":                                     "ginput",
		"modloader/ExtendedLanguageLoader/ExtendedLanguageLoader.asi":       "ell",
		"modloader/ExtendedLanguageLoader/language-fonts/package/fonts.txd": "ell fonts",
		"modloader/HDRadarMap/radar00.txd":                                  "radar",
		"modloader/OriginalHQRadarIcons/hud.txd":                            "hud",
		"modloader/NadalaoWeaponIcons/weaponicons.txd":                      "weapon icons",
		"modloader/.data/config.ini":                                        "EnableMenu = true\n",
		"scripts/extra.asi":                                                 "untracked script plugin",
		"CLEO/extra.cs":                                                     "cleo script",
		"samp.dll":                                                          "MZoriginal",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cache := t.TempDir()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	localAppData, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	clientDir := filepath.Join(localAppData, "mp.open.launcher", "gtasa-downgrader")
	client := filepath.Join(clientDir, "omp-launcher.exe")
	support := filepath.Join(localAppData, "mp.open.launcher", "omp", "omp-client.dll")
	managed := filepath.Join(clientDir, "samp", "0.3.7-R5", "samp.dll")
	for path, contents := range map[string]string{client: "MZlauncher", support: "MZclient", managed: "MZmanaged"} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	sharedRoot := filepath.Join(clientDir, "samp", "shared")
	for _, relative := range multiplayer.OpenMPSharedFiles {
		path := filepath.Join(sharedRoot, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("shared"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	runtime := &Runtime{GameDir: root, snapshotGameProcesses: func() (gameProcessSet, error) {
		return gameProcessSet{}, nil
	}, waitForGameProcess: func(_ context.Context, _ gameProcessSet, launcherDone <-chan struct{}) (bool, error) {
		<-launcherDone
		if data, err := os.ReadFile(filepath.Join(root, "samp.dll")); err != nil || string(data) != "MZmanaged" {
			t.Fatalf("open.mp samp.dll was restored before GTA exited: %q, %v", data, err)
		}
		if _, err := os.Stat(filepath.Join(root, "modloader/WidescreenFix/GTASA.WidescreenFix.asi")); !os.IsNotExist(err) {
			t.Fatalf("Widescreen Fix restored before GTA exit: %v", err)
		}
		return true, nil
	}, Execute: func(_ context.Context, dir, exe string, args ...string) error {
		if data, err := os.ReadFile(filepath.Join(root, "modloader.asi")); err != nil || string(data) != "loader" {
			t.Fatalf("open.mp disabled or changed Mod Loader: %q, %v", data, err)
		}
		for _, rel := range []string{".downgrader/multiplayer/modloader.asi.disabled", ".downgrader/multiplayer/mod-overlay.json", "SilentPatchSA.asi", "GTASA.WidescreenFix.asi"} {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
				t.Fatalf("open.mp used the filtered compatibility overlay: %s, %v", rel, err)
			}
		}
		if _, err := os.Stat(filepath.Join(root, "modloader/WidescreenFix/GTASA.WidescreenFix.asi")); !os.IsNotExist(err) {
			t.Fatalf("open.mp left Widescreen Fix active: %v", err)
		}
		for rel, want := range map[string]string{
			"modloader/FramerateVigilante/FramerateVigilante.asi":               "framerate",
			"modloader/GInput/GInputSA.asi":                                     "ginput",
			"modloader/ExtendedLanguageLoader/ExtendedLanguageLoader.asi":       "ell",
			"modloader/ExtendedLanguageLoader/language-fonts/package/fonts.txd": "ell fonts",
			"modloader/HDRadarMap/radar00.txd":                                  "radar",
			"modloader/OriginalHQRadarIcons/hud.txd":                            "hud",
			"modloader/NadalaoWeaponIcons/weaponicons.txd":                      "weapon icons",
			"modloader/.data/config.ini":                                        "EnableMenu = true\n",
			"scripts/extra.asi":                                                 "untracked script plugin", "CLEO/extra.cs": "cleo script",
		} {
			if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err != nil || string(data) != want {
				t.Fatalf("open.mp altered installed mod %s: %q, %v", rel, data, err)
			}
		}
		if data, err := os.ReadFile(filepath.Join(root, "samp.dll")); err != nil || string(data) != "MZmanaged" {
			t.Fatalf("managed SA-MP client was not active during open.mp launch: %q, %v", data, err)
		}
		if data, err := os.ReadFile(filepath.Join(root, "modloader", "SilentPatch", "SilentPatchSA.asi")); err != nil || string(data) != "silent patch" {
			t.Fatalf("open.mp changed SilentPatch in its installed bundle: %q, %v", data, err)
		}
		got = append([]string{dir, exe}, args...)
		return errors.New("bootstrap returned a Wine status after starting GTA")
	}}
	connection := multiplayer.OpenMPConnection{Host: "server.example", Port: "7777", Nickname: "Player", Password: "secret", ClientVersion: "037R5"}
	if err := runtime.OpenMP(context.Background(), connection); err != nil {
		t.Fatal(err)
	}
	want := []string{clientDir, client, "-h", "server.example", "-p", "7777", "-n", "Player", "-g", root, "-P", "secret"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("call = %#v, want %#v", got, want)
	}
	if data, err := os.ReadFile(filepath.Join(root, "samp.dll")); err != nil || string(data) != "MZoriginal" {
		t.Fatalf("original samp.dll was not restored: %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "modloader/WidescreenFix/GTASA.WidescreenFix.asi")); err != nil || string(data) != "widescreen" {
		t.Fatalf("Widescreen Fix was not restored after GTA: %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "bass.dll")); err != nil || string(data) != "shared" {
		t.Fatalf("managed shared file was not installed: %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "modloader.asi")); err != nil || string(data) != "loader" {
		t.Fatalf("Mod Loader was not restored: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, "SilentPatchSA.asi")); !os.IsNotExist(err) {
		t.Fatalf("temporary SilentPatch file remained after open.mp launch: %v", err)
	}

	t.Run("native runner maps only the Windows command line", func(t *testing.T) {
		t.Setenv("STEAM_COMPAT_DATA_PATH", "")
		env := multiplayer.Environment{
			GameDir: root, WindowsGameDir: `Y:\GTA San Andreas`,
			LocalAppData: localAppData, PortableOpenMP: true,
		}
		var invocation []string
		runner := multiplayer.DirectRunner{Executor: multiplayer.CommandExecutorFunc(func(_ context.Context, dir, exe string, args ...string) error {
			invocation = append([]string{dir, exe}, args...)
			return errors.New("client exited")
		})}
		guardCalls := 0
		launcher := NewWithRunner(env, runner, func() error { guardCalls++; return nil })
		launcher.waitForGameProcess = func(context.Context, gameProcessSet, <-chan struct{}) (bool, error) { return false, nil }
		if err := launcher.OpenMP(context.Background(), connection); err == nil {
			t.Fatal("missing client error")
		}
		expected := []string{clientDir, client, "-h", "server.example", "-p", "7777", "-n", "Player", "-g", env.WindowsGameDir, "-P", "secret"}
		if guardCalls < 2 || !reflect.DeepEqual(invocation, expected) {
			t.Fatalf("guard calls = %d, command = %#v", guardCalls, invocation)
		}
		if data, err := os.ReadFile(filepath.Join(root, "samp.dll")); err != nil || string(data) != "MZoriginal" {
			t.Fatalf("samp.dll after failure = %q, %v", data, err)
		}
	})
}

func TestSinglePlayerRecoversInterruptedMultiplayerOverlay(t *testing.T) {
	root := t.TempDir()
	for name, contents := range map[string]string{
		entrypoint.RealGameExecutable:                    "game",
		"modloader/.downgrader":                          `{"schema_version":2,"installed_mods":["SilentPatch"]}`,
		"modloader/SilentPatch/SilentPatchSA.asi":        "silent patch",
		".downgrader/multiplayer/modloader.asi.disabled": "loader",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	stager := &Runtime{GameDir: root}
	if err := stager.stageMultiplayerOverlay(context.Background()); err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{GameDir: root, Execute: func(_ context.Context, _, _ string, _ ...string) error {
		if _, err := os.Stat(filepath.Join(root, "SilentPatchSA.asi")); !os.IsNotExist(err) {
			t.Fatalf("stale multiplayer overlay was not recovered before launch: %v", err)
		}
		if data, err := os.ReadFile(filepath.Join(root, "modloader.asi")); err != nil || string(data) != "loader" {
			t.Fatalf("stale Mod Loader state was not recovered before launch: %q, %v", data, err)
		}
		return nil
	}}
	if err := runtime.SinglePlayer(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestOverlayDoesNotOverwriteUnexpectedChanges(t *testing.T) {
	root := t.TempDir()
	for name, contents := range map[string]string{
		"modloader/.downgrader":                   `{"schema_version":2,"installed_mods":["SilentPatch"]}`,
		"modloader/SilentPatch/SilentPatchSA.asi": "silent patch",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runtime := &Runtime{GameDir: root}
	if err := runtime.stageMultiplayerOverlay(context.Background()); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "SilentPatchSA.asi")
	if err := os.WriteFile(target, []byte("changed elsewhere"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := runtime.restoreMultiplayerOverlay(); err == nil {
		t.Fatal("unexpected file change was overwritten")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "changed elsewhere" {
		t.Fatalf("unexpected file change was not preserved: %q, %v", data, err)
	}
}

func TestSinglePlayerRecoversLegacyMenuConfigBackup(t *testing.T) {
	root := t.TempDir()
	for name, contents := range map[string]string{
		entrypoint.RealGameExecutable:                  "game",
		"modloader/.data/config.ini":                   "EnableMenu = false\n",
		".downgrader/multiplayer/modloader-config.ini": "EnableMenu = true\n",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runtime := &Runtime{GameDir: root, Execute: func(_ context.Context, _, _ string, _ ...string) error {
		data, err := os.ReadFile(filepath.Join(root, "modloader", ".data", "config.ini"))
		if err != nil || string(data) != "EnableMenu = true\n" {
			t.Fatalf("legacy Mod Loader config was not recovered: %q, %v", data, err)
		}
		return nil
	}}
	if err := runtime.SinglePlayer(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSinglePlayerRecoversInterruptedMTACompatibilityMode(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, entrypoint.RealGameExecutable), []byte("game"), 0644); err != nil {
		t.Fatal(err)
	}
	_, disabled := runtimePaths(root)
	if err := os.MkdirAll(filepath.Dir(disabled), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(disabled, []byte("loader"), 0644); err != nil {
		t.Fatal(err)
	}
	runtime := &Runtime{GameDir: root, Execute: func(_ context.Context, _, _ string, _ ...string) error { return nil }}
	if err := runtime.SinglePlayer(context.Background()); err != nil {
		t.Fatal(err)
	}
	active, _ := runtimePaths(root)
	if data, err := os.ReadFile(active); err != nil || string(data) != "loader" {
		t.Fatalf("stale Mod Loader was not recovered: %q, %v", data, err)
	}
}

func runtimePaths(root string) (string, string) {
	return filepath.Join(root, "modloader.asi"), filepath.Join(root, ".downgrader", "multiplayer", "modloader.asi.disabled")
}

func TestFindDowngraderUsesVerifiedMetadata(t *testing.T) {
	root, sourceDir := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, entrypoint.RealGameExecutable), []byte("game"), 0644); err != nil {
		t.Fatal(err)
	}
	launcher := filepath.Join(sourceDir, entrypoint.SteamExecutable)
	downgrader := filepath.Join(sourceDir, "gtasa-open-downgrader-windows.exe")
	if err := os.WriteFile(launcher, []byte("launcher"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(downgrader, []byte("downgrader"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := entrypoint.InstallWithDowngrader(context.Background(), root, launcher, downgrader); err != nil {
		t.Fatal(err)
	}
	if got := FindDowngrader(root); got != downgrader {
		t.Fatalf("downgrader = %q", got)
	}
	if err := os.WriteFile(downgrader, []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := FindDowngrader(root); got != "" {
		t.Fatalf("modified downgrader trusted: %q", got)
	}
}
