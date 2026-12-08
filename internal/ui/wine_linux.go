package ui

import (
	"context"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

func rglWinePrefixKey(root string) string { return "rgl-wine-prefix:" + root }

func (w *Window) rglWinePrefix(root string) string {
	return w.app.Preferences().String(rglWinePrefixKey(root))
}

func multiplayerEnvironment(ctx context.Context, rgl bool, root, source, prefix string) (multiplayer.Environment, multiplayer.Runner, string, error) {
	if rgl {
		return multiplayer.RGLWineEnvironment(ctx, root, source, prefix)
	}
	return multiplayer.PlatformEnvironment(root)
}

func (w *Window) rglWineControls(root, detected string) fyne.CanvasObject {
	if !w.rglGame {
		return nil
	}
	selected := w.rglWinePrefix(root)
	detail := detected
	if detail == "" {
		detail = "Choose the folder containing drive_c and system.reg."
	}
	path := widget.NewLabel(detail)
	path.Wrapping = fyne.TextWrapWord
	path.Selectable = detected != ""
	initial := detected
	if initial == "" {
		initial = filepath.Dir(root)
	}
	browse := appwidget.NewButtonWithIcon("Choose prefix…", theme.FolderOpenIcon(), func() {
		w.chooseFolder("Choose an existing Wine prefix", initial, func(path string) {
			prefix, err := platform.ValidateWinePrefix(path)
			if err != nil {
				w.error(err)
				return
			}
			w.app.Preferences().SetString(rglWinePrefixKey(root), prefix)
			w.multiplayer()
		})
	})
	automatic := appwidget.NewButton("Use automatic", func() {
		w.app.Preferences().RemoveValue(rglWinePrefixKey(root))
		w.multiplayer()
	})
	if selected == "" {
		automatic.Disable()
	}
	heading := widget.NewLabelWithStyle("Wine prefix", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVBox(container.NewBorder(nil, nil, heading, container.NewHBox(browse, automatic)), path)
}

func (w *Window) rglWineSummaryText() string {
	prefix, err := platform.ResolveWinePrefix(w.rglWinePrefix(w.scanPath), w.rglCopyFrom, w.scanPath)
	if err != nil {
		return "Choose a Wine prefix to play this copy."
	}
	return "Wine prefix · " + prefix
}
