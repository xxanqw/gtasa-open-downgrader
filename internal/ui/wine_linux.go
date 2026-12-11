package ui

import (
	"context"
	"path/filepath"

	"fyne.io/fyne/v2"

	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
)

func multiplayerEnvironment(ctx context.Context, rgl bool, root, source, prefix string) (multiplayer.Environment, multiplayer.Runner, string, error) {
	if rgl {
		return multiplayer.RGLWineEnvironment(ctx, root, source, prefix)
	}
	return multiplayer.PlatformEnvironment(root)
}

func (w *Window) rglWineSummaryText() string {
	prefix, err := platform.ResolveWinePrefix(w.rglWinePrefix(w.scanPath), w.rglCopyFrom, w.scanPath)
	if err != nil {
		return "Choose a Wine prefix to play this copy."
	}
	return "Wine prefix · " + prefix
}

func (w *Window) rglWineControls(root, detected string) fyne.CanvasObject {
	if !w.rglGame {
		return nil
	}
	initial := detected
	if initial == "" {
		initial = filepath.Dir(root)
	}
	return w.prefixControls(root, detected, prefixPicker{
		title: "Wine prefix", button: "Choose prefix…", prompt: "Choose an existing Wine prefix",
		initial: initial, placeholder: "Choose the folder containing drive_c and system.reg.",
		validate: platform.ValidateWinePrefix,
	})
}
