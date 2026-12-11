package ui

import (
	"context"

	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

func (w *Window) newCrossOverLauncherButton() *appwidget.Button {
	w.playRGL.SetText("Play in CrossOver")
	return appwidget.NewButton("Save CrossOver launcher", func() {
		if !w.rglGame || !w.downgradeComplete() {
			return
		}
		root, source, prefix := w.scanPath, w.rglCopyFrom, w.rglWinePrefix(w.scanPath)
		w.run("Saving CrossOver launcher", func(ctx context.Context) error {
			return platform.SaveCrossOverLauncher(ctx, root, source, prefix)
		}, func(err error) {
			if err == nil {
				w.setStatus("Open GTA San Andreas (Downgraded) in CrossOver.")
			}
		})
	})
}
