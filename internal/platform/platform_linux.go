package platform

import (
	"os"
	"path/filepath"

	"github.com/xxanqw/gtasa-open-downgrader/internal/steam"
)

func Candidates() []string {
	var paths []string
	if home, err := os.UserHomeDir(); err == nil {
		for _, root := range steam.FindSteamRoots(home) {
			paths = append(paths, SteamGameDirs(root)...)
		}
	}
	return append(paths, RGLGameDirs()...)
}
func UserData(game string) string {
	p := filepath.Join(filepath.Dir(filepath.Dir(game)), "compatdata", "12120", "pfx", "drive_c", "users", "steamuser", "Documents", "GTA San Andreas User Files")
	if st, e := os.Stat(p); e == nil && st.IsDir() {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Documents", "GTA San Andreas User Files")
}
