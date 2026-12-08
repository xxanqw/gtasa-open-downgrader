package patch_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestRGLCopyPublishesDowngradeWithoutChangingSource(t *testing.T) {
	ctx := context.Background()
	root, assets, destParent := t.TempDir(), t.TempDir(), t.TempDir()
	destination := filepath.Join(destParent, "GTA San Andreas (Modded)")
	testutil.Write(t, root, "gta_sa.exe", "RGL executable")
	testutil.Write(t, root, "TITLE.RGL", "launcher metadata")
	testutil.Write(t, root, "Redistributables/setup.exe", "launcher installer")
	testutil.Write(t, root, "modloader/local/settings.ini", "custom settings")
	manifest := game.Manifest{
		Version: "2.1", SourceVersions: []game.SourceVersion{{ID: game.RGLGlobalEdition, Name: game.RGLGlobalName, EXEHash: testutil.Hash("RGL executable")}},
		Files: []game.File{{Path: "gta_sa.exe", Action: "copy", SourceHash: testutil.Hash("RGL executable"), TargetHash: testutil.Hash("v1.0 executable"), ApplicableVersions: []string{game.RGLGlobalEdition}}},
	}
	engine := patch.Engine{}
	testutil.Write(t, assets, "gta_sa.exe", "wrong payload")
	if err := engine.ApplyToRGLCopy(ctx, root, destination, assets, manifest, nil); err == nil {
		t.Fatal("created a copy with the wrong executable")
	}
	if entries, err := os.ReadDir(destParent); err != nil || len(entries) != 0 {
		t.Fatalf("failed copy left staged files: %v, %v", entries, err)
	}
	testutil.Write(t, assets, "gta_sa.exe", "v1.0 executable")
	if err := engine.ApplyToRGLCopy(ctx, root, destination, assets, manifest, nil); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, root, "gta_sa.exe"); got != "RGL executable" {
		t.Fatalf("changed source executable: %q", got)
	}
	if got := testutil.Read(t, destination, "gta_sa.exe"); got != "v1.0 executable" {
		t.Fatalf("copy executable: %q", got)
	}
	if got := testutil.Read(t, destination, "modloader/local/settings.ini"); got != "custom settings" {
		t.Fatalf("copy settings: %q", got)
	}
	for _, rel := range []string{"TITLE.RGL", "Redistributables"} {
		if _, err := os.Stat(filepath.Join(destination, rel)); !os.IsNotExist(err) {
			t.Fatalf("Rockstar distribution files copied: %s (%v)", rel, err)
		}
	}
	if got, err := patch.RGLCopySource(destination); err != nil || got != root {
		t.Fatalf("recorded source: %q, %v", got, err)
	}
	if err := engine.ApplyToRGLCopy(ctx, root, destination, assets, manifest, nil); err == nil {
		t.Fatal("overwrote the existing copy")
	}
	if err := patch.Revert(ctx, destination, nil); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, destination, "gta_sa.exe"); got != "RGL executable" {
		t.Fatalf("copy backup was not usable: %q", got)
	}
}

func TestRockstarRestoreRequiresUsableCopyBackups(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	testutil.Write(t, root, "backups/mods/removed/gta_sa.exe", "mod snapshot")
	if patch.HasRestoreBackups(ctx, root) {
		t.Fatal("mod snapshots cannot restore original files")
	}
	testutil.Write(t, root, "backups/.downgrader-index.json", `{"gta_sa.exe":{"existed":true}}`)
	if patch.HasRestoreBackups(ctx, root) {
		t.Fatal("index references a missing backup")
	}
	testutil.Write(t, root, "backups/gta_sa.exe", "Rockstar executable")
	if !patch.HasRestoreBackups(ctx, root) {
		t.Fatal("valid copy-local original was not found")
	}
}
