package ui

import (
	"context"
	"path/filepath"

	"fyne.io/fyne/v2"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
)

func multiplayerEnvironment(_ context.Context, _ bool, root, source, prefix string) (multiplayer.Environment, multiplayer.Runner, string, error) {
	return multiplayer.CrossOverEnvironment(root, source, prefix)
}

func (w *Window) rglWineControls(root, detected string) fyne.CanvasObject {
	initial := filepath.Dir(detected)
	if detected == "" {
		initial = platform.CrossOverBottlesDir()
	}
	return w.prefixControls(root, detected, prefixPicker{
		title: "CrossOver bottle", button: "Choose bottle…", prompt: "Choose an existing CrossOver bottle",
		initial: initial, placeholder: "Choose the CrossOver bottle for this game.",
		validate: platform.ValidateCrossOverBottle,
	})
}

func (w *Window) rglWineSummaryText() string { return "" }
