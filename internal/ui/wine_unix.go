//go:build linux || darwin

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

func rglWinePrefixKey(root string) string { return "rgl-wine-prefix:" + root }

func (w *Window) rglWinePrefix(root string) string {
	return w.app.Preferences().String(rglWinePrefixKey(root))
}

type prefixPicker struct {
	title, button, prompt string
	initial, placeholder  string
	validate              func(string) (string, error)
}

func (w *Window) prefixControls(root, detected string, picker prefixPicker) fyne.CanvasObject {
	selected := w.rglWinePrefix(root)
	detail := detected
	if detail == "" {
		detail = picker.placeholder
	}
	path := widget.NewLabel(detail)
	path.Wrapping = fyne.TextWrapWord
	path.Selectable = detected != ""
	browse := appwidget.NewButtonWithIcon(picker.button, theme.FolderOpenIcon(), func() {
		w.chooseFolder(picker.prompt, picker.initial, func(path string) {
			prefix, err := picker.validate(path)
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
	heading := widget.NewLabelWithStyle(picker.title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVBox(container.NewBorder(nil, nil, heading, container.NewHBox(browse, automatic)), path)
}
