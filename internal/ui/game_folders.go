package ui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
	"github.com/xxanqw/gtasa-open-downgrader/internal/winedrive"
)

const findGameFoldersOperation = "Finding game installations"

type gameFolder struct {
	path, edition string
	current       bool
}

func findGameFolders(ctx context.Context, current string, manifest game.Manifest) []gameFolder {
	var folders []gameFolder
	for index, dir := range append([]string{current}, platform.Candidates()...) {
		if ctx.Err() != nil {
			break
		}
		if dir == "" {
			continue
		}
		dir, err := filepath.Abs(dir)
		if err != nil || !game.HasEXE(dir) || slices.ContainsFunc(folders, func(found gameFolder) bool {
			return winedrive.SameDirectory(dir, found.path)
		}) {
			continue
		}
		folders = append(folders, gameFolder{path: dir, edition: gameFolderEdition(ctx, dir, manifest), current: index == 0})
	}
	return folders
}

func gameFolderEdition(ctx context.Context, dir string, manifest game.Manifest) string {
	if source, err := patch.RGLCopySource(dir); err == nil && source != "" {
		return "Rockstar moddable copy"
	}
	name, err := manifest.ExecutableVersion(ctx, dir)
	if err == nil && name != "Unknown" && !strings.HasPrefix(name, "Custom/Unknown") {
		if name == "NewSteam R2" {
			return "NewSteam R2 (Global)"
		}
		return name
	}
	if marker, err := os.Stat(filepath.Join(dir, "title.rgl")); err == nil && marker.Mode().IsRegular() {
		return "Rockstar Games Launcher"
	}
	return "GTA San Andreas"
}

func (w *Window) chooseGameFolder() {
	current, patchDir := strings.TrimSpace(w.path.Text), w.patchDir
	var folders []gameFolder
	w.run(findGameFoldersOperation, func(ctx context.Context) error {
		var manifest game.Manifest
		if patchDir != "" {
			if loaded, err := game.Load(filepath.Join(patchDir, "manifest.json")); err == nil {
				manifest = loaded
			}
		}
		folders = findGameFolders(ctx, current, manifest)
		return ctx.Err()
	}, func(err error) {
		if err == nil {
			w.showGameFolders(folders)
		}
	})
}

func (w *Window) showGameFolders(folders []gameFolder) {
	useFolder := func(path string) { w.path.SetText(path); w.scan() }
	browse := func() { w.chooseFolder("Select GTA San Andreas folder", w.path.Text, useFolder) }
	if len(folders) == 0 {
		browse()
		return
	}

	const manual = "browse"
	w.prompt(promptRequest{
		title: "Choose GTA San Andreas folder",
		present: func(done func(string, bool)) func() {
			var modal *appwidget.Modal
			body := container.NewVBox()
			for index, folder := range folders {
				if index > 0 {
					body.Add(widget.NewSeparator())
				}
				name := folder.edition
				if folder.current {
					name += " · Current folder"
				}
				title := widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
				title.Wrapping = fyne.TextWrapWord
				path := hubText(folder.path)
				path.Wrapping = fyne.TextWrapBreak
				path.Selectable = true
				use := appwidget.NewButton("Use folder", func() { modal.Close(folder.path) })
				use.AccessibleLabel = "Use " + folder.edition + " folder at " + folder.path
				detail := container.New(layout.NewCustomPaddedVBoxLayout(-4), title, path)
				body.Add(container.NewBorder(nil, nil, nil, container.NewCenter(use), detail))
			}
			modal = appwidget.ShowModal(w.window, appwidget.ModalOptions{
				Title: "Choose GTA San Andreas folder",
				Body:  container.NewVScroll(body),
				Size:  fyne.NewSize(600, 0),
				Actions: []appwidget.ModalAction{
					{Text: "Cancel"},
					{ID: manual, Text: "Browse…"},
				},
				OnClosed: func(result string) { done(result, result != "") },
			})
			return modal.Cancel
		},
		done: func(path string, ok bool) {
			if path == manual {
				browse()
			} else if ok {
				useFolder(path)
			}
		},
	})
}
