package updater

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func TestScoopPackageDetection(t *testing.T) {
	for _, tc := range []struct {
		name, layout string
		files        []string
		want         bool
	}{
		{"current metadata", "apps/gtasa-open-downgrader/0.3.2", []string{"scoop-install.json", "scoop-manifest.json"}, true},
		{"legacy metadata", "Apps/GTASA-OPEN-DOWNGRADER/current", []string{"install.json", "manifest.json"}, true},
		{"portable executable", "portable", []string{"install.json", "manifest.json"}, false},
		{"different package", "apps/other/0.3.2", []string{"scoop-install.json", "scoop-manifest.json"}, false},
		{"missing metadata", "apps/gtasa-open-downgrader/0.3.2", []string{"scoop-install.json"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			executable := testutil.Write(t, root, tc.layout+"/gtasa-open-downgrader-windows.exe", "")
			for _, name := range tc.files {
				testutil.Write(t, root, tc.layout+"/"+name, "{}")
			}
			manager := detectPackageManagerForOS("windows", executable)
			if tc.want != (manager != nil && manager.name == "Scoop") {
				t.Fatalf("Scoop detection = %+v, want %t", manager, tc.want)
			}
			if detectPackageManagerForOS("linux", executable) != nil {
				t.Fatal("Scoop metadata affected Linux detection")
			}
			if tc.want && runtime.GOOS == "windows" {
				install := inspectInstallation(executable, "", "")
				if !strings.Contains(install.UpdateInstructions, "scoop update gtasa-open-downgrader") {
					t.Fatalf("missing Scoop update instructions: %+v", install)
				}
				if _, err := Prepare(context.Background(), nil, Asset{}, executable, nil); err == nil || !strings.Contains(err.Error(), "Scoop") {
					t.Fatalf("Scoop install did not reject self-update: %v", err)
				}
			}
		})
	}
}
