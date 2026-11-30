package platform

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xxanqw/gtasa-open-downgrader/internal/fsutil"
)

const DowngraderAppID = "me.xxanqw.gtasa-open-downgrader"
const fallbackDesktopHeader = "[Desktop Entry]\nType=Application\nName=GTA SA Open Downgrader\n"

// RegisterDesktopIcon lets Wayland compositors resolve the window's app ID even
// when a portable binary or AppImage has not been installed in the app menu.
// A hidden fallback entry never replaces an existing desktop integration.
func RegisterDesktopIcon(icon []byte) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		data = filepath.Join(home, ".local", "share")
	}
	if systemDesktopInstalled(data) {
		return removeGeneratedDesktopFallback(data)
	}
	executable := os.Getenv("APPIMAGE")
	if !filepath.IsAbs(executable) {
		var err error
		executable, err = os.Executable()
		if err != nil {
			return err
		}
	}
	return registerDesktopIcon(data, executable, icon)
}

func systemDesktopInstalled(userData string) bool {
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for _, dir := range filepath.SplitList(dataDirs) {
		if !filepath.IsAbs(dir) || filepath.Clean(dir) == filepath.Clean(userData) {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, "applications", DowngraderAppID+".desktop"))
		if err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// A generated user entry would hide the packaged desktop entry with the same ID.
func removeGeneratedDesktopFallback(data string) error {
	path := filepath.Join(data, "applications", DowngraderAppID+".desktop")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	entry, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if rest, ok := strings.CutPrefix(string(entry), fallbackDesktopHeader); ok {
		execLine, footer, _ := strings.Cut(rest, "\n")
		if strings.HasPrefix(execLine, `Exec="`) && strings.HasSuffix(execLine, `"`) && footer == fallbackDesktopFooter(data) {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func desktopIconPath(data string) string {
	return filepath.Join(data, "icons", "hicolor", "256x256", "apps", DowngraderAppID+".png")
}

func fallbackDesktopFooter(data string) string {
	iconValue := strings.ReplaceAll(desktopIconPath(data), `\`, `\\`)
	return fmt.Sprintf("Icon=%s\nStartupWMClass=%s\nNoDisplay=true\nCategories=Game;\n", iconValue, DowngraderAppID)
}

func registerDesktopIcon(data, executable string, icon []byte) error {
	// Desktop values cannot contain physical newlines. Exec also has its own
	// escaping rules; it is not a shell command.
	if strings.ContainsAny(data+executable, "\r\n") {
		return fmt.Errorf("desktop integration paths contain a newline")
	}
	iconPath := desktopIconPath(data)
	existing, err := os.ReadFile(iconPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !bytes.Equal(existing, icon) {
		if err := os.MkdirAll(filepath.Dir(iconPath), 0755); err != nil {
			return err
		}
		if err := fsutil.Write(context.Background(), iconPath, 0644, func(w io.Writer) error { _, err := w.Write(icon); return err }); err != nil {
			return err
		}
	}
	desktop := filepath.Join(data, "applications", DowngraderAppID+".desktop")
	if err := os.MkdirAll(filepath.Dir(desktop), 0755); err != nil {
		return err
	}
	file, err := os.OpenFile(desktop, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	// Exec quoting is processed after desktop-string escaping, requiring four
	// backslashes for a literal backslash and two before reserved characters.
	execValue := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "$", `\\$`, "`", "\\\\`", "%", "%%").Replace(executable)
	_, writeErr := fmt.Fprintf(file, "%sExec=\"%s\"\n%s", fallbackDesktopHeader, execValue, fallbackDesktopFooter(data))
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(desktop)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}
