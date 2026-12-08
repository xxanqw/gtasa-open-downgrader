package ui

import (
	"context"

	"fyne.io/fyne/v2"

	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
)

func (w *Window) rglWinePrefix(string) string { return "" }

func multiplayerEnvironment(_ context.Context, _ bool, root, _, _ string) (multiplayer.Environment, multiplayer.Runner, string, error) {
	return multiplayer.PlatformEnvironment(root)
}

func (w *Window) rglWineControls(_, _ string) fyne.CanvasObject { return nil }

func (w *Window) rglWineSummaryText() string { return "" }
