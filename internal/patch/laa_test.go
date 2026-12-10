package patch

import (
	"encoding/binary"
	"os"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestRevertGameLAAPreservesBackupsAndManagedLauncher(t *testing.T) {
	for _, tc := range []struct {
		name        string
		hasLauncher bool
	}{
		{name: "both executable names"},
		{name: "managed launcher", hasLauncher: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 128)
			copy(data, "MZ")
			binary.LittleEndian.PutUint32(data[60:], 64)
			copy(data[64:], "PE\x00\x00")
			binary.LittleEndian.PutUint16(data[86:], 0x122)
			patched := string(data)

			root := t.TempDir()
			game := testutil.Write(t, root, entrypoint.RealGameExecutable, patched)
			steam := testutil.Write(t, root, entrypoint.SteamExecutable, patched)
			backup := testutil.Write(t, root, "backups/"+entrypoint.RealGameExecutable, "original pre-downgrade executable")
			if tc.hasLauncher {
				testutil.Write(t, root, entrypoint.MetadataPath, "{}")
			}
			if err := SetGameLAA(t.Context(), root, false); err != nil {
				t.Fatal(err)
			}
			binary.LittleEndian.PutUint16(data[86:], 0x102)
			wantSteam := string(data)
			if tc.hasLauncher {
				wantSteam = patched
			}
			for path, want := range map[string]string{
				game:   string(data),
				steam:  wantSteam,
				backup: "original pre-downgrade executable",
			} {
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != want {
					t.Errorf("unexpected bytes after reverting: %s", path)
				}
			}
		})
	}
}
