package multiplayer

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type testInstallerExit int

func (code testInstallerExit) Error() string {
	return fmt.Sprintf("installer exited with code %d", code)
}
func (code testInstallerExit) ExitCode() int { return int(code) }

func TestMTAInstallerChecksResultsAfterCancellationExit(t *testing.T) {
	for _, tc := range []struct {
		name        string
		before      uint16
		installed   uint16
		uninstaller uint16
		runErr      error
		wantError   bool
	}{
		{name: "Windows exit after fresh install", installed: 6, runErr: testInstallerExit(1223)},
		{name: "Wine exit after fresh install", installed: 6, runErr: testInstallerExit(199)},
		{name: "cancelled installation", runErr: testInstallerExit(1223), wantError: true},
		{name: "cancelled repair leaves old client", before: 6, runErr: testInstallerExit(1223), wantError: true},
		{name: "repair updates launcher", before: 6, installed: 6, runErr: testInstallerExit(1223)},
		{name: "repair rewrites only the uninstaller", before: 6, uninstaller: 6, runErr: testInstallerExit(1223)},
		{name: "repair writes another family's uninstaller", before: 6, uninstaller: 7, runErr: testInstallerExit(1223), wantError: true},
		{name: "wrong version", installed: 7, runErr: testInstallerExit(1223), wantError: true},
		{name: "elevation prompt cancelled", installed: 6, runErr: syscall.Errno(1223), wantError: true},
		{name: "unrelated installer error", installed: 6, runErr: testInstallerExit(23), wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := Environment{GameDir: t.TempDir(), PrefixDriveC: t.TempDir()}
			launcher := filepath.Join(env.PrefixDriveC, "Program Files (x86)", "MTA San Andreas 1.6", "Multi Theft Auto.exe")
			installer := filepath.Join(t.TempDir(), "mta-setup.exe")
			file(t, installer)
			if tc.before != 0 {
				writeMTAVersionFixture(t, launcher, tc.before, 1)
				writeMTAVersionFixture(t, filepath.Join(filepath.Dir(launcher), "Uninstall.exe"), tc.before, 1)
			}
			runner := DirectRunner{Executor: CommandExecutorFunc(func(context.Context, string, string, ...string) error {
				if tc.installed != 0 {
					writeMTAVersionFixture(t, launcher, tc.installed, 2)
				}
				if tc.uninstaller != 0 {
					writeMTAVersionFixture(t, filepath.Join(filepath.Dir(launcher), "Uninstall.exe"), tc.uninstaller, 2)
				}
				return fmt.Errorf("runner: %w", tc.runErr)
			})}
			err := RunMTAInstaller(context.Background(), runner, "1.6", env, installer)
			if tc.wantError && !errors.Is(err, tc.runErr) {
				t.Fatalf("got %v, want installer error %v", err, tc.runErr)
			}
			if !tc.wantError && err != nil {
				t.Fatalf("verified MTA installation was rejected: %v", err)
			}
		})
	}
}

// A PE resource section with one VERSIONINFO entry exercises the version check
// without executing or distributing the MTA client.
func writeMTAVersionFixture(t *testing.T, path string, minor uint16, extraBytes int) {
	t.Helper()
	const (
		peOffset   = 64
		optional   = peOffset + 24
		section    = optional + 136
		resource   = 0x200
		resourceVA = 0x1000
		value      = 88
	)
	data := make([]byte, resource+180+extraBytes)
	put16 := func(offset int, n uint16) { binary.LittleEndian.PutUint16(data[offset:], n) }
	put32 := func(offset int, n uint32) { binary.LittleEndian.PutUint32(data[offset:], n) }
	copy(data, "MZ")
	put32(60, peOffset)
	copy(data[peOffset:], "PE\x00\x00")
	put16(peOffset+6, 1)
	put16(peOffset+20, 136)
	put16(optional, 0x20b)
	put32(optional+108, 3)
	put32(optional+112+16, resourceVA)
	put32(section+12, resourceVA)
	put32(section+16, 180)
	put32(section+20, resource)
	for _, entry := range []struct {
		offset int
		id     uint32
		target uint32
	}{
		{0, 16, 0x80000018},
		{24, 1, 0x80000030},
		{48, 1033, 72},
	} {
		start := resource + entry.offset
		put16(start+14, 1)
		put32(start+16, entry.id)
		put32(start+20, entry.target)
	}
	put32(resource+72, resourceVA+value)
	put32(resource+76, 92)
	offset := resource + value
	put16(offset, 92)
	put16(offset+2, 52)
	for i, ch := range "VS_VERSION_INFO" {
		put16(offset+6+i*2, uint16(ch))
	}
	put32(offset+40, 0xfeef04bd)
	put32(offset+48, 1<<16|uint32(minor))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}
