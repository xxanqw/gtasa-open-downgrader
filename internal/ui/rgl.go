package ui

import (
	"image/color"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/xxanqw/gtasa-open-downgrader/internal/assets"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

const prepareRGLCopyOperation = "Preparing moddable copy"

type rockstarLauncher struct {
	root, primary                             fyne.CanvasObject
	edition, notice                           *widget.Label
	createCopy, openCopy, download, importZIP *appwidget.Button
	manage                                    *appwidget.Button
	crossOverLauncher                         *appwidget.Button
}

func (w *Window) buildRGLGameControls() {
	view := &rockstarLauncher{}
	w.rockstarHome = view

	view.openCopy = appwidget.NewButtonWithIcon("Open existing copy…", theme.FolderOpenIcon(), func() {
		w.chooseFolder("Open an existing moddable copy", filepath.Dir(w.scanPath), func(path string) {
			w.path.SetText(path)
			w.scan()
		})
	})
	view.manage = appwidget.NewButtonWithIcon("Manage install", theme.SettingsIcon(), func() {
		w.rglDetailsOpen = true
		w.refreshHub()
		w.refreshWorkspace()
		w.window.Canvas().Focus(w.rglBack)
	})
	view.createCopy = appwidget.NewButtonWithIcon("Create moddable copy", theme.FolderNewIcon(), w.apply)
	view.createCopy.Importance = widget.HighImportance
	view.download = appwidget.NewButtonWithIcon("Install patches", theme.DownloadIcon(), w.downloadPatches)
	view.download.Importance = widget.HighImportance
	view.importZIP = appwidget.NewButton("Import patch ZIP…", w.importSetupPatches)
	themeBase := w.app.Settings().Theme()
	primaryTheme := appwidget.PrimaryActionTheme{Theme: themeBase}
	minimum := canvas.NewRectangle(color.Transparent)
	minimum.SetMinSize(fyne.NewSize(136, 44))
	view.primary = container.NewThemeOverride(container.NewStack(minimum, view.createCopy, view.download, w.playRGL), primaryTheme)
	actions := container.NewHBox(view.primary, view.importZIP, view.openCopy)
	view.crossOverLauncher = w.newCrossOverLauncherButton()
	if view.crossOverLauncher != nil {
		actions.Add(view.crossOverLauncher)
		w.controls = append(w.controls, view.crossOverLauncher)
	}

	title := widget.NewLabelWithStyle("Grand Theft Auto:\nSan Andreas", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameHeadingText
	heading := container.NewThemeOverride(title, rockstarTitleTheme{Theme: themeBase})
	view.edition = widget.NewLabel("")
	view.notice = hubText("")
	launch := container.NewVBox(heading, view.edition, view.notice,
		container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), actions))
	content := container.NewBorder(container.NewHBox(layout.NewSpacer(), view.manage), launch, nil, nil)
	art := canvas.NewImageFromResource(fyne.NewStaticResource("rockstar-launcher-dusk.jpg", assets.RockstarLauncherDusk))
	art.FillMode = canvas.ImageFillCover
	art.ScaleMode = canvas.ImageScaleSmooth
	scrim := canvas.NewVerticalGradient(color.NRGBA{A: 30}, color.NRGBA{A: 216})
	banner := container.NewStack(art, scrim, container.New(layout.NewCustomPaddedLayout(16, 25, 26, 26), content))
	view.root = container.New(layout.NewCustomPaddedLayout(5, 0, 14, 14), banner)
	view.root.Hide()

	w.rglBack = appwidget.NewButtonWithIcon("Back to launcher", theme.NavigateBackIcon(), func() {
		w.rglDetailsOpen = false
		w.refreshHub()
		w.refreshWorkspace()
		w.window.Canvas().Focus(view.manage)
	})
	w.rglWinePath = hubText("")
	w.rglWinePath.Selectable = true
	changePrefix := appwidget.NewButton("Change Wine prefix…", func() { w.showHub(hubMultiplayer) })
	w.rglWineSummary = container.NewBorder(nil, nil, nil, container.NewCenter(changePrefix), w.rglWinePath)
	w.rglManage = container.NewVBox(container.NewHBox(w.rglBack), w.rglWineSummary)
	w.rglManage.Hide()
	w.controls = append(w.controls, view.openCopy, view.manage, view.download, view.importZIP, w.rglBack, changePrefix)
}

type rockstarTitleTheme struct{ fyne.Theme }

func (t rockstarTitleTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameHeadingText {
		return 38
	}
	return t.Theme.Size(name)
}

func (w *Window) refreshRGLGameControls(show bool) {
	view := w.rockstarHome
	launcher := show && !w.rglDetailsOpen
	manage := show && w.rglDetailsOpen
	complete := w.downgradeComplete()
	needPatches := w.patchDir == "" || w.rglNeedsCopy && !w.rglPatchSupport
	showCreate := launcher && !complete && !needPatches && len(w.rows) > 0 && (!w.rglNeedsCopy || w.rglPatchSupport)
	showPlay := launcher && complete

	setVisible(view.root, launcher)
	setVisible(w.rglManage, manage)
	setVisible(view.createCopy, showCreate)
	setVisible(w.playRGL, showPlay)
	if view.crossOverLauncher != nil {
		setVisible(view.crossOverLauncher, showPlay)
	}
	setVisible(view.download, launcher && needPatches)
	setVisible(view.importZIP, launcher && needPatches)
	setVisible(view.primary, showCreate || showPlay || launcher && needPatches)
	setVisible(view.openCopy, launcher && w.rglNeedsCopy)
	if w.downgrade.Disabled() {
		view.createCopy.Disable()
	} else {
		view.createCopy.Enable()
	}

	if launcher {
		if w.rglNeedsCopy {
			edition := w.rglEditionName
			if edition == "" {
				edition = "Rockstar Games Launcher"
			}
			view.edition.SetText(edition)
			view.createCopy.SetText("Create moddable copy")
		} else {
			view.edition.SetText("Moddable copy")
			view.createCopy.SetText("Repair moddable copy")
		}
		view.notice.SetText(w.hubReadiness.Text)
		setVisible(view.notice, (!complete || runtime.GOOS == "darwin") && !w.busy)
		view.root.Refresh()
	}
	prefix := ""
	if manage && complete {
		prefix = w.rglWineSummaryText()
	}
	w.rglWinePath.SetText(prefix)
	setVisible(w.rglWineSummary, prefix != "")
}

func setVisible(object fyne.CanvasObject, visible bool) {
	if visible && !object.Visible() {
		object.Show()
	} else if !visible && object.Visible() {
		object.Hide()
	}
}
