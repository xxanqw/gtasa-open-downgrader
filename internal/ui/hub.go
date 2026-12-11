package ui

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

const (
	downgradeVerifyPending = "Patch applied. Verifying the target hashes…"
	hubDowngrade           = "Downgrade"
	hubMods                = "Mods"
	hubMultiplayer         = "Multiplayer"
	hubRecovery            = "Recovery"
	hubTools               = "Tools"
	hubAbout               = "About"
)

func hubText(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func hubSection(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabelWithStyle(strings.ToUpper(title), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	body := container.NewVBox(append([]fyne.CanvasObject{heading}, objects...)...)
	return container.New(layout.NewCustomPaddedLayout(4, 4, 0, 0),
		newFramedPanel(container.New(layout.NewCustomPaddedLayout(12, 12, 14, 14), body)))
}

func (w *Window) hubPage(body ...fyne.CanvasObject) fyne.CanvasObject {
	scroll := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(14, 12, 14, 12), container.NewVBox(body...)))
	bindPageFocus(scroll, scroll.Content)
	return scroll
}

// Traverse our own composition only, never Fyne's private renderer state.
func bindPageFocus(scroll *container.Scroll, object fyne.CanvasObject) {
	switch item := object.(type) {
	case *fyne.Container:
		for _, child := range item.Objects {
			bindPageFocus(scroll, child)
		}
	case *framedPanel:
		bindPageFocus(scroll, item.content)
	case *appwidget.Button:
		item.OnFocused = func() { appwidget.RevealInScroll(scroll, item) }
	}
}

func (w *Window) buildHub() fyne.CanvasObject {
	w.hubReadiness = hubText("Select a game folder and scan it to get started.")
	w.gameWelcome = w.newGameWelcome()
	w.setupGuide = w.gameWelcome.root
	w.hubBackups = hubText("Scan a game to check for downgrade backups.")
	w.patchButton = appwidget.NewButtonWithIcon("Download patches", theme.DownloadIcon(), w.downloadPatches)
	w.buildRGLGameControls()
	fileResults := container.NewThemeOverride(container.New(&fileTableLayout{table: w.table, detailed: func() bool { return w.checksums }}, w.table), fileTableTheme{w.app.Settings().Theme()})
	copyDetails := appwidget.NewButtonWithIcon("Copy file report", theme.ContentCopyIcon(), func() {
		w.window.Clipboard().SetContent(fileReport(w.rows))
		w.setStatus("File report copied.")
	})
	w.checksumCheck = newModCheck("Show checksums", func(on bool) { w.checksums = on; w.table.Refresh(); fileResults.Refresh() })
	w.fileResults = fileResults
	w.fileControls = container.NewBorder(nil, nil, w.checksumCheck, container.NewHBox(copyDetails), layout.NewSpacer())
	downgradeBody := container.NewBorder(
		container.NewVBox(
			w.rglManage, w.hubReadiness, w.patchButton, w.fileControls,
		),
		nil, nil, nil, fileResults,
	)
	w.gameResults = container.New(layout.NewCustomPaddedLayout(10, 8, 14, 14), newFramedPanel(container.New(layout.NewCustomPaddedLayout(12, 12, 14, 14), downgradeBody)))
	downgrade := container.NewStack(w.setupGuide, w.gameResults, w.rockstarHome.root)

	modToolbar := container.New(layout.NewCustomPaddedLayout(4, 0, 14, 14), container.NewVBox(
		container.New(modSelectionToolbarLayout{}, styleInput(w.modFilter), w.updateModsButton, w.modSelection, w.bulkActions),
		w.modEmpty,
	))
	mods := container.NewBorder(modToolbar, nil, nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, 14, 14), w.modPanel))

	w.multiplayerBody = container.NewVBox(hubText("Scan a game to view multiplayer options."))
	multiplayerPage := w.hubPage(w.multiplayerBody)

	recovery := w.buildRecoveryPage()
	tools := w.buildToolsPage()
	about := w.buildAboutPage()

	w.hubPages = map[string]fyne.CanvasObject{hubDowngrade: downgrade, hubMods: mods, hubMultiplayer: multiplayerPage, hubRecovery: recovery, hubTools: tools, hubAbout: about}
	w.hubNav = map[string]*appwidget.Button{}
	icons := map[string]fyne.Resource{
		hubDowngrade:   appwidget.GameIcon(),
		hubMods:        appwidget.ModsIcon(),
		hubMultiplayer: appwidget.MultiplayerIcon(),
		hubRecovery:    theme.HistoryIcon(),
		hubTools:       appwidget.ToolsIcon(),
	}
	pages := []string{hubDowngrade, hubMods, hubMultiplayer, hubRecovery, hubTools}
	for _, name := range pages {
		page := name
		label := page
		if page == hubDowngrade {
			label = "Game"
		}
		button := appwidget.NewButtonWithIcon(label, icons[page], func() { w.showHub(page) })
		w.hubNav[page] = button
	}
	aboutButton := appwidget.NewButtonWithIcon(hubAbout, theme.InfoIcon(), func() { w.showHub(hubAbout) })
	aboutButton.Alignment = widget.ButtonAlignLeading
	w.hubNav[hubAbout] = aboutButton
	w.controls = append(w.controls, w.patchButton)
	w.hubContent = container.NewStack(downgrade, mods, multiplayerPage, recovery, tools, about)
	w.showHub(hubDowngrade)
	// Keep every destination visible, with flexible space between the groups.
	left := container.NewHBox(w.hubNav[hubDowngrade], w.hubNav[hubMods], w.hubNav[hubMultiplayer])
	right := container.NewHBox(w.hubNav[hubTools], w.hubNav[hubRecovery], aboutButton)
	w.navigation = container.New(layout.NewCustomPaddedLayout(6, 0, 14, 14), container.NewBorder(nil, nil, left, right, nil))
	return w.hubContent
}

func (w *Window) showHub(page string) {
	if w.modTable != nil {
		w.modTable.dismissDownloadHints()
	}
	if w.modFilter != nil {
		w.modFilter.closePopup()
	}
	if w.hubPages == nil || w.hubPages[page] == nil || !w.canOpenHub(page) {
		return
	}
	for name, content := range w.hubPages {
		if name == page {
			content.Show()
		} else {
			content.Hide()
		}
	}
	w.hubSelected = page
	if page == hubMods && w.modTable != nil {
		w.modTable.Refresh()
	}
	if page == hubDowngrade && w.gameResults.Visible() && strings.TrimSpace(w.path.Text) != "" {
		w.gameHeader.Show()
	} else {
		w.gameHeader.Hide()
	}
	for name, button := range w.hubNav {
		button.Importance = widget.LowImportance
		if name == page {
			button.Importance = widget.HighImportance
		}
		button.Refresh()
	}
	appwidget.Relayout(w.hubContent)
	w.refreshFooterActions()
	w.refreshWorkspace()
	if page == hubMultiplayer && w.scanPath != "" && !w.busy && w.multiplayerBody != nil {
		w.multiplayer()
	}
}

func (w *Window) refreshFooterActions() {
	if w.footerActions == nil {
		return
	}
	showActions := w.hubSelected == hubDowngrade && !w.rglGame && !w.busy && len(w.rows) > 0 && w.scanPath == w.path.Text
	setVisible(w.downgrade, showActions)
	w.footerLogButton.Show()
	w.footerActions.Refresh()
	w.footer.Refresh()
}

func (w *Window) canOpenHub(page string) bool {
	switch page {
	case hubMods, hubMultiplayer:
		return w.downgradeComplete()
	case hubRecovery:
		return !w.rglGame
	}
	return true
}

// A successful operation is not enough: use a fresh scan of this folder's
// target hashes, including the supported LAA executable, before unlocking.
func verifiedDowngrade(rows []game.Row) bool {
	if len(rows) == 0 {
		return false
	}
	verified := false
	for _, row := range rows {
		if row.Status == "Not in this edition" && row.NeedsPatch == "No" {
			continue
		}
		if !strings.HasPrefix(row.Status, "Already Downgraded") || row.NeedsPatch != "No" || !validMD5(row.CurrentHash) || !validMD5(row.TargetHash) {
			return false
		}
		if row.CurrentHash != row.TargetHash && !(game.IsEXE(row.Path) && row.CurrentHash == game.LAAHash) {
			return false
		}
		verified = true
	}
	return verified
}

func validMD5(hash string) bool {
	decoded, err := hex.DecodeString(hash)
	return err == nil && len(decoded) == 16
}

func (w *Window) downgradeComplete() bool {
	return !w.rglNeedsCopy && w.scanPath != "" && w.scanPath == w.path.Text && verifiedDowngrade(w.rows)
}

func (w *Window) refreshHubNavigation() {
	if w.hubNav == nil {
		return
	}
	complete := w.downgradeComplete()
	if !w.canOpenHub(w.hubSelected) {
		w.showHub(hubDowngrade)
	}
	setVisible(w.hubNav[hubRecovery], !w.rglGame)
	for _, page := range []string{hubMods, hubMultiplayer} {
		setVisible(w.hubNav[page], !w.rglNeedsCopy)
		if complete {
			w.hubNav[page].Enable()
		} else {
			w.hubNav[page].Disable()
		}
	}
}

func (w *Window) runHubTool(name string) {
	if !w.gameToolAvailable(name) {
		return
	}
	if toolNeedsDowngrade(name) && !w.downgradeComplete() {
		w.info("Downgrade required", "Finish downgrading and scan the game before using this tool.")
		return
	}
	for _, action := range w.toolActions() {
		if action.label == name {
			action.run()
			return
		}
	}
}

func fileCounts(rows []game.Row) (pending, modified, missing, done, unknown int) {
	for _, row := range rows {
		switch {
		case row.Status == "Missing":
			missing++
		case row.Status == "Source edition unknown":
			unknown++
		case row.Status == "Modified":
			modified++
		case strings.HasPrefix(row.Status, "Already Downgraded"):
			done++
		case row.NeedsPatch == "Yes":
			pending++
		}
	}
	return
}

func hasDowngradeBackups(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "backups"))
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Name() != "mods" {
			return true
		}
	}
	return false
}

func (w *Window) refreshHub() {
	if w.hubReadiness == nil {
		return
	}
	pending, modified, missing, _, unknown := fileCounts(w.rows)
	ready := w.scanPath != "" && w.scanPath == w.path.Text
	switch {
	case w.lastDowngradeOutcome != "":
		w.hubReadiness.SetText(w.lastDowngradeOutcome)
	case !ready:
		if strings.TrimSpace(w.path.Text) == "" {
			w.hubReadiness.SetText("Choose your GTA San Andreas folder, then scan it.")
		} else {
			w.hubReadiness.SetText("Scan this folder to check the game version and files.")
		}
	case w.rglNeedsCopy && w.rglPatchSupport:
		w.hubReadiness.SetText("Create a separate copy for mods and multiplayer.")
	case w.rglNeedsCopy && !w.rglBundle:
		w.hubReadiness.SetText("Install the v2.1 bundle with Rockstar patches to create a copy.")
	case w.rglNeedsCopy:
		w.hubReadiness.SetText("This Rockstar release could not be verified. Open Manage install to check the files.")
	case w.rglGame && w.downgradeComplete() && runtime.GOOS == "darwin":
		w.hubReadiness.SetText("v1.0 US verified. Play with CrossOver or save a launcher for this copy.")
	case w.rglGame && w.downgradeComplete():
		w.hubReadiness.SetText("v1.0 US verified. This copy is ready to play.")
	case w.rglGame && w.patchDir == "":
		w.hubReadiness.SetText("Install patches to verify this moddable copy.")
	case w.rglGame && missing > 0:
		w.hubReadiness.SetText("Some files are missing from this copy. Open Manage install to check the files.")
	case w.rglGame && !w.readonly && (pending > 0 || modified > 0):
		w.hubReadiness.SetText("Repair this moddable copy before playing.")
	case w.readonly && !w.rglNeedsCopy:
		w.hubReadiness.SetText("This game folder is read-only. Choose a writable installation before changing files.")
	case w.patchDir == "":
		w.hubReadiness.SetText("Patch assets are missing or outdated. Download v2.1 to downgrade this game.")
	case unknown > 0:
		w.hubReadiness.SetText("This source edition is not supported by the current patch set. No files will be changed.")
	case missing > 0:
		w.hubReadiness.SetText("Some game files are missing. Review file details before downgrading.")
	case modified > 0:
		w.hubReadiness.SetText("Modified files detected. Review the change plan; patch output must match the verified target.")
	case pending > 0:
		w.hubReadiness.SetText("Downgrade to unlock Mods and Multiplayer. Originals will be saved in backups/.")
	case w.downgradeComplete():
		w.hubReadiness.SetText("Downgrade verified. Mods and Multiplayer are available.")
	default:
		w.hubReadiness.SetText("Finish the downgrade to unlock Mods and Multiplayer.")
	}
	// The file state and footer action already express the normal ready state.
	// Reserve this line for blockers, unusual scans and active operations.
	wasVisible := w.hubReadiness.Visible()
	if !w.busy && (w.rglGame || (w.operationOutcome == "" && (!ready || !w.downgradeComplete() || w.readonly || w.patchDir == ""))) {
		w.hubReadiness.Show()
	} else {
		w.hubReadiness.Hide()
	}
	if wasVisible != w.hubReadiness.Visible() && w.hubPages != nil {
		w.hubPages[hubDowngrade].Refresh() // Reclaim or reserve the row above the hash table.
	}
	rglIdentified := ready && w.rglGame
	showWelcome := (!rglIdentified && len(w.rows) == 0) || (w.busy && (w.setupActivity == setupScanning || rglIdentified && w.setupActivity != setupIdle))
	showResults := !showWelcome && (!rglIdentified || w.rglDetailsOpen)
	w.gameWelcome.refresh(w)
	setVisible(w.setupGuide, showWelcome)
	setVisible(w.gameResults, showResults)
	if !showResults {
		w.hubReadiness.Hide()
	}
	setVisible(w.gameHeader, w.hubSelected == hubDowngrade && showResults && strings.TrimSpace(w.path.Text) != "")
	showFiles := showResults && len(w.rows) > 0
	setVisible(w.fileControls, showFiles)
	setVisible(w.fileResults, showFiles)
	setVisible(w.patchButton, showResults && !w.rglGame && !w.busy && ready && w.patchDir == "")
	if ready && !w.readonly && (len(w.rows) == 0 || unknown > 0 || missing > 0 || (pending == 0 && modified == 0)) {
		w.downgrade.Disable()
	}
	w.refreshRGLGameControls(rglIdentified && !showWelcome)
	if rglIdentified && showResults {
		w.gameResults.Refresh()
	}
	backups := ready && hasDowngradeBackups(w.scanPath)
	for index, action := range w.recoveryActions {
		if ready && !w.readonly && !w.busy && !w.promptActive && (index == 2 || backups) {
			action.Enable()
		} else {
			action.Disable()
		}
	}
	if !ready {
		w.hubBackups.SetText("Choose and scan a game folder to see recovery options.")
	} else if backups {
		w.hubBackups.SetText("Original-file backups are available in this game folder.")
	} else {
		w.hubBackups.SetText("No downgrade backups found in this game folder.")
	}
}

func fileReport(rows []game.Row) string {
	var report strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&report, "%s\nStatus: %s · Patch: %s\nCurrent MD5: %s\nTarget MD5: %s\n\n", row.Path, row.Status, row.NeedsPatch, row.CurrentHash, row.TargetHash)
	}
	return report.String()
}
