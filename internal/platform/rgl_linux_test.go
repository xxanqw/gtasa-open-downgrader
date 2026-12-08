package platform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestRGLCommandUsesSourceBottleAndCopyExecutable(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("WINEDLLOVERRIDES", "dinput8=n,b")
	bottle := t.TempDir()
	original := filepath.Join(bottle, "drive_c", "Program Files", "San Andreas")
	for _, dir := range []string{original, filepath.Join(bottle, "dosdevices")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Write(t, bottle, "system.reg", "")
	testutil.Write(t, bottle, "bottle.yml", "Name: 'Rockstar Games'\n")
	cli := testutil.Write(t, bin, "bottles-cli", fmt.Sprintf("#!/bin/sh\nprintf '%%s' '{\"Rockstar Games\":{\"Path\":%q,\"Custom_Path\":true}}'\n", bottle))
	if err := os.Chmod(cli, 0755); err != nil {
		t.Fatal(err)
	}
	copyExe := filepath.Join(t.TempDir(), "San Andreas Copy", "gta-sa.exe")
	cmd, err := rglGameCommand(context.Background(), copyExe, original, "")
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{cli, "run", "--bottle", "Rockstar Games", "--executable", copyExe}
	if !slices.Equal(cmd.Args, expected) || !slices.Contains(cmd.Environ(), "WINEDLLOVERRIDES=dinput8=n,b;vorbisFile=n,b") {
		t.Fatalf("incorrect command: %v", cmd.Args)
	}
}
