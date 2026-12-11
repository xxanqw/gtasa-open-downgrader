package ui

import (
	"context"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"net/url"
	"os"
	"runtime"

	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/mods"
	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
	"github.com/xxanqw/gtasa-open-downgrader/internal/updater"
)

// Only game-changing tools that depend on the downgraded executable and
// loaders are gated. Patch preparation and app/Steam integration stay usable.
func toolNeedsDowngrade(name string) bool {
	return name == "Apply 4GB / Large Address Aware flag" || name == "Revert 4GB patch" || name == "Import mod archive (ZIP / 7z)"
}

func (w *Window) gameToolAvailable(name string) bool {
	if name == "Clear saves, settings and gallery" && runtime.GOOS == "darwin" {
		return false
	}
	if !w.rglGame {
		return true
	}
	switch name {
	case "Restore downgrade backups":
		return !w.rglNeedsCopy && w.rglRestoreAvailable && !w.readonly && w.scanPath != "" && w.scanPath == w.path.Text
	case "Delete downgrade backups", "Clear saves, settings and gallery", "Repair installation path in Registry", "Create desktop shortcut", "Steam / Proton launch options":
		return false
	}
	return true
}

func (w *Window) refreshGameTools() {
	for _, tool := range []fyne.CanvasObject{w.steamTool, w.registryTool, w.shortcutTool} {
		if tool != nil {
			setVisible(tool, !w.rglGame)
		}
	}
	if w.rglAdvanced == nil {
		return
	}
	available := w.rglGame && w.gameToolAvailable("Restore downgrade backups")
	setVisible(w.rglAdvanced, available)
	if available && !w.busy && !w.promptActive {
		w.rglRestore.Enable()
	} else {
		w.rglRestore.Disable()
	}
}

// Each tool retains its existing validation and confirmation flow after selection.
type toolAction struct {
	label string
	run   func()
}

func (w *Window) launchOptions() {
	w.prompt(promptRequest{kind: promptEntry, title: "Steam / Proton launch options", text: "In Steam, open the game's Properties and paste this into Launch Options:", initial: platform.LaunchOptions, accept: "Copy", dismiss: "Close", done: func(_ string, ok bool) {
		if ok {
			w.app.Clipboard().SetContent(platform.LaunchOptions)
			w.setStatus("Steam / Proton launch options copied.")
		}
	}})
}
func (w *Window) buildToolsPage() fyne.CanvasObject {
	buttons := map[string]*appwidget.Button{}
	for _, action := range w.toolActions() {
		switch action.label {
		case "Restore downgrade backups", "Delete downgrade backups", "Clear saves, settings and gallery":
			continue
		}
		name := action.label
		label := toolLabel(name)
		button := appwidget.NewButton(label, func() { w.runHubTool(name) })
		buttons[name] = button
		w.controls = append(w.controls, button)
		if toolNeedsDowngrade(name) {
			w.postDowngradeActions = append(w.postDowngradeActions, button)
		}
	}
	buttons["Download / refresh patch assets"].SetText("Download")
	buttons["Download / refresh patch assets"].AccessibleLabel = "Download or update patch files"
	buttons["Import Patches_v2.1.zip"].SetText("Import ZIP…")
	buttons["Import Patches_v2.1.zip"].AccessibleLabel = "Import patch archive"
	buttons["Select an existing Patches folder"].SetText("Use folder…")
	buttons["Select an existing Patches folder"].AccessibleLabel = "Select an existing patch folder"
	sections := []fyne.CanvasObject{
		utilityHeading("Tools"),
		utilitySection("Game & packages",
			utilityRow("Patch files", "Download the current patches, import a ZIP, or use an existing folder.", buttons["Download / refresh patch assets"], buttons["Import Patches_v2.1.zip"], buttons["Select an existing Patches folder"]),
			utilityRow("4GB memory support", "Set or clear the flag that lets GTA use more memory.", buttons["Apply 4GB / Large Address Aware flag"], buttons["Revert 4GB patch"]),
			utilityRow("Mod archive", "Install a matching official ZIP or 7z package from your computer.", buttons["Import mod archive (ZIP / 7z)"])),
	}
	var system []fyne.CanvasObject
	if runtime.GOOS == "darwin" {
		system = append(system, utilityRow("macOS support", "Scan and downgrade classic PC game files. Launch the Rockstar copy in CrossOver. Mods and the 4GB flag target the Windows game. SA-MP, open.mp and MTA use CrossOver. Multiplayer support is experimental."))
	}
	if button := buttons["Steam / Proton launch options"]; button != nil {
		w.steamTool = utilityRow("Steam / Proton", "Copy the launch options needed by the game's ASI loader.", button)
		system = append(system, w.steamTool)
	}
	if button := buttons["Repair installation path in Registry"]; button != nil {
		w.registryTool = utilityRow("Registry path", "Point Windows to the selected GTA installation.", button)
		system = append(system, w.registryTool)
	}
	if button := buttons["Create desktop shortcut"]; button != nil {
		w.shortcutTool = utilityRow("Desktop shortcut", "Create a shortcut for the selected GTA installation.", button)
		system = append(system, w.shortcutTool)
	}

	openFolder := appwidget.NewButtonWithIcon("Open folder", theme.FolderOpenIcon(), w.openDowngraderFolder)
	openFolder.AccessibleLabel = "Open downgrader folder"
	w.controls = append(w.controls, openFolder)
	if instruction := w.appInstallation.UpdateInstructions; instruction != "" {
		system = append(system, utilityRow("App updates", instruction))
	} else {
		system = append(system, utilityRow("App updates", "Check for a newer stable downgrader release.", w.updateButton))
	}
	system = append(system, utilityRow("Downgrader folder", "Open the cache containing downloaded patches and mod packages.", openFolder))
	sections = append(sections, utilitySection("Application & system", system...))
	w.rglRestore = appwidget.NewButton("Restore original files", func() { w.runHubTool("Restore downgrade backups") })
	w.rglAdvanced = utilitySection("Advanced",
		utilityRow("Moddable copy backups", "Restore the files saved before patching this copy.", w.rglRestore))
	w.rglAdvanced.Hide()
	w.rglLegacyRussianSection, w.rglLegacyRussianRemove = w.retiredTranslationSection()
	w.rglLegacyRussianSection.Hide()
	return w.hubPage(append(sections, w.rglAdvanced, w.rglLegacyRussianSection)...)
}
func toolLabel(label string) string {
	switch label {
	case "Download / refresh patch assets":
		return "Download / update patches"
	case "Import Patches_v2.1.zip":
		return "Import Patches_v2.1.zip"
	case "Select an existing Patches folder":
		return "Select patches folder"
	case "Apply 4GB / Large Address Aware flag":
		return "Apply 4GB patch"
	case "Restore downgrade backups":
		return "Restore original files"
	case "Delete downgrade backups":
		return "Delete backups"
	case "Clear saves, settings and gallery":
		return "Clear saves & settings"
	case "Import mod archive (ZIP / 7z)":
		return "Import mod archive"
	case "Repair installation path in Registry":
		return "Repair Registry path"
	case "Create desktop shortcut":
		return "Create desktop shortcut"
	case "Steam / Proton launch options":
		return "Steam launch options"
	default:
		return label
	}
}
func (w *Window) toolActions() []toolAction {
	root := w.scanPath
	action := func(label string, fn func()) toolAction { return toolAction{label: label, run: fn} }
	requireGame := func(fn func()) {
		if root == "" || !game.HasEXE(root) {
			w.error(fmt.Errorf("scan a game directory first"))
			return
		}
		fn()
	}
	runGame := func(title string, fn func(context.Context) error) {
		requireGame(func() { w.run(title, fn, func(error) { w.scan() }) })
	}
	actions := []toolAction{
		action("Download / refresh patch assets", w.downloadPatches),
		action("Import Patches_v2.1.zip", w.importSetupPatches),
		action("Select an existing Patches folder", func() {
			w.chooseFolder("Select Patches folder", w.patchDir, func(dir string) {
				w.run("Validating patches", func(context.Context) error { _, e := patch.ValidateReleaseAssets(dir); return e }, func(e error) {
					if e == nil {
						w.patchDir = dir
						if w.path.Text != "" {
							w.scan()
						}
					}
				})
			})
		}),
		action("Apply 4GB / Large Address Aware flag", func() {
			runGame("Applying 4GB flag", func(ctx context.Context) error {
				return patch.SetGameLAA(ctx, root, true)
			})
		}),
		action("Revert 4GB patch", func() {
			runGame("Reverting 4GB patch", func(ctx context.Context) error {
				return patch.SetGameLAA(ctx, root, false)
			})
		}),
		action("Restore downgrade backups", func() {
			requireGame(func() {
				rgl := w.rglGame
				message := "Overwrite current game files with their original backups in:\n" + root + "\n\nMods remain installed."
				if rgl {
					message = "Restore pre-downgrade files in this moddable copy? You may need to patch it again before playing.\n\n" + root
				}
				w.confirmAction("Restore original files", "Restore original files", message, func(ok bool) {
					if !ok {
						return
					}
					w.run("Restoring backups", func(ctx context.Context) error {
						if rgl || runtime.GOOS == "darwin" {
							if err := platform.RequireGameClosed(); err != nil {
								return err
							}
						}
						if rgl {
							if !patch.HasRestoreBackups(ctx, root) {
								return fmt.Errorf("usable game backups are no longer available in %s", root)
							}
						}
						return patch.Revert(ctx, root, nil)
					}, func(error) { w.scan() })
				})
			})
		}),
		action("Delete downgrade backups", func() {
			requireGame(func() {
				w.confirmAction("Delete downgrade backups", "Delete downgrade backups", "Permanently delete downgrade originals in:\n"+root+"\n\nRevert will no longer be available. Mod-uninstall snapshots under backups/mods will be kept.", func(ok bool) {
					if ok {
						w.run("Deleting backups", func(ctx context.Context) error {
							if e := ctx.Err(); e != nil {
								return e
							}
							return patch.Cleanup(root)
						}, nil)
					}
				})
			})
		}),
		action("Clear saves, settings and gallery", func() {
			requireGame(func() {
				p := platform.UserData(root)
				w.confirmAction("Delete saves, settings & gallery", "Delete user data permanently", "Permanently delete saves, settings and gallery from:\n"+p+"?\n\nThis cannot be undone. Copy this folder to a safe location before proceeding.", func(ok bool) {
					if ok {
						w.run("Clearing user data", func(ctx context.Context) error {
							if e := ctx.Err(); e != nil {
								return e
							}
							return os.RemoveAll(p)
						}, nil)
					}
				})
			})
		}),
		action("Import mod archive (ZIP / 7z)", func() {
			requireGame(func() {
				names := []string{}
				for _, s := range mods.Catalog {
					names = append(names, s.Name)
				}
				w.prompt(promptRequest{kind: promptChoice, title: "Import official mod package", text: "Select the matching mod. Install ASI Loader and ModLoader first.\nExtended Fonts requires a complete matched ELL 0.4.2 + fonts bundle, not the font-only ZIP; use online installation to fetch both.\nHD interface imports require reviewed complete files. Atmosphere needs HQ Icons first; nadalao needs its helper in the same archive.\nFiles and customized settings may be overwritten.\nManual imports have unknown upstream versions.", choices: names, initial: names[0], done: func(name string, ok bool) {
					if !ok {
						return
					}
					w.chooseArchive("Import "+name, []string{".zip", ".7z"}, func(p string) {
						w.run("Importing "+name, func(ctx context.Context) error { return mods.Import(ctx, root, name, p, updater.Version) }, func(e error) {
							if e == nil {
								w.launchAdvice([]string{name})
							}
							w.scan()
						})
					})
				}})
			})
		}),
	}
	if runtime.GOOS == "windows" {
		actions = append(actions,
			action("Repair installation path in Registry", func() {
				runGame("Repairing Registry", func(ctx context.Context) error { return platform.FixRegistry(ctx, root) })
			}),
			action("Create desktop shortcut", func() {
				runGame("Creating shortcut", func(ctx context.Context) error { return platform.Shortcut(ctx, root) })
			}),
		)
	} else if runtime.GOOS == "linux" {
		actions = append(actions, action("Steam / Proton launch options", w.launchOptions))
	}
	return actions
}

func (w *Window) openDowngraderFolder() {
	if err := os.MkdirAll(w.cache, 0700); err != nil {
		w.error(fmt.Errorf("open downgrader folder: %w", err))
		return
	}
	folder, err := url.Parse(storage.NewFileURI(w.cache).String())
	if err == nil {
		err = w.app.OpenURL(folder)
	}
	if err != nil {
		w.error(fmt.Errorf("open downgrader folder: %w", err))
	}
}
