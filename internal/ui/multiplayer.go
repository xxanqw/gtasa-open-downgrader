package ui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/xxanqw/gtasa-open-downgrader/internal/assets"
	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/launcherprefs"
	"github.com/xxanqw/gtasa-open-downgrader/internal/launcherversion"
	"github.com/xxanqw/gtasa-open-downgrader/internal/mtainstall"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	appwidget "github.com/xxanqw/gtasa-open-downgrader/internal/uiwidget"
)

const (
	linuxMultiplayerNotice   = "SA-MP / open.mp / MTA via Proton is experimental. Install the Steam launcher first."
	windowsMultiplayerNotice = "Steam launcher optional; multiplayer counts toward Steam playtime when used."
)

type multiplayerNoticeTheme struct{ fyne.Theme }

func (t multiplayerNoticeTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameWarning {
		return color.NRGBA{R: 246, G: 194, B: 66, A: 255}
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func multiplayerPlatformNotice(goos string) (string, bool) {
	if goos == "darwin" {
		return "Multiplayer via CrossOver is experimental. Some servers may restrict Wine clients.", true
	}
	if goos == "linux" {
		return linuxMultiplayerNotice, true
	}
	if goos == "windows" {
		return windowsMultiplayerNotice, false
	}
	return "", false
}

func (w *Window) multiplayerNotice(goos string) fyne.CanvasObject {
	text, warning := multiplayerPlatformNotice(goos)
	if text == "" {
		return nil
	}
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	if !warning {
		return container.New(layout.NewCustomPaddedLayout(4, 6, 4, 4), label)
	}
	label.Importance = widget.WarningImportance
	note := container.NewBorder(nil, nil, widget.NewIcon(theme.WarningIcon()), nil, label)
	return container.NewThemeOverride(
		container.New(layout.NewCustomPaddedLayout(5, 7, 4, 4), note),
		multiplayerNoticeTheme{Theme: w.app.Settings().Theme()},
	)
}

func (w *Window) multiplayer() {
	if !w.downgradeComplete() {
		w.info("Downgrade required", "Finish downgrading and scan the game before managing multiplayer.")
		return
	}
	root := w.scanPath
	if root == "" || !game.HasEXE(root) {
		w.error(fmt.Errorf("scan a game directory first"))
		return
	}
	if w.multiplayerBody != nil {
		w.multiplayerBody.Objects = []fyne.CanvasObject{hubText("Checking the launcher and installed clients…")}
		w.multiplayerBody.Refresh()
	}
	var environment multiplayer.Environment
	var runner multiplayer.Runner
	var compatibility string
	var environmentError error
	var clients []multiplayer.Client
	var launcher entrypoint.Status
	rgl, source, prefix := w.rglGame, w.rglCopyFrom, w.rglWinePrefix(root)
	w.run("Detecting multiplayer clients", func(ctx context.Context) error {
		if runtime.GOOS != "darwin" {
			launcher = entrypoint.Inspect(ctx, root)
		}
		environment, runner, compatibility, environmentError = multiplayerEnvironment(ctx, rgl, root, source, prefix)
		if environment.GameDir == "" {
			environment.GameDir = root
		}
		clients = multiplayer.Detect(environment)
		return ctx.Err()
	}, func(err error) {
		if err == nil {
			w.showMultiplayerInline(root, launcher, environment, runner, compatibility, environmentError, clients)
		} else if w.multiplayerBody != nil {
			w.multiplayerBody.Objects = []fyne.CanvasObject{hubText("Could not inspect multiplayer clients: " + err.Error())}
			w.multiplayerBody.Refresh()
		}
	})
}

func (w *Window) showMultiplayerInline(root string, launcher entrypoint.Status, environment multiplayer.Environment, runner multiplayer.Runner, compatibility string, environmentError error, clients []multiplayer.Client) {
	if w.multiplayerBody == nil {
		return
	}
	w.multiplayerBody.Objects = []fyne.CanvasObject{w.multiplayerSections(root, launcher, environment, runner, compatibility, environmentError, clients)}
	w.multiplayerControls = map[*appwidget.Button]bool{}
	w.rememberMultiplayerControls(w.multiplayerBody)
	if scroll, ok := w.hubPages[hubMultiplayer].(*container.Scroll); ok {
		bindPageFocus(scroll, w.multiplayerBody)
	}
	w.refreshMultiplayerControls()
	w.multiplayerBody.Refresh()
	w.refreshWorkspace()
}

func (w *Window) multiplayerSections(root string, launcher entrypoint.Status, environment multiplayer.Environment, runner multiplayer.Runner, compatibility string, environmentError error, clients []multiplayer.Client) fyne.CanvasObject {
	var sections []fyne.CanvasObject
	if runtime.GOOS == "darwin" {
		sections = append(sections, w.rglWineControls(root, environment.WinePrefix), w.multiplayerNotice(runtime.GOOS))
		if w.readonly {
			environmentError = fmt.Errorf("select a writable game folder")
			runner = nil
		}
	} else if w.rglGame {
		if controls := w.rglWineControls(root, environment.WinePrefix); controls != nil {
			sections = append(sections, controls, widget.NewSeparator())
		}
	} else {
		sections = append(sections, w.launcherCard(root, launcher))
		if notice := w.multiplayerNotice(runtime.GOOS); notice != nil {
			sections = append(sections, notice)
		}
	}
	clientHeading := widget.NewRichText(&widget.TextSegment{Text: "Clients", Style: widget.RichTextStyleStrong})
	if environmentError == nil && compatibility != "" && compatibility != "Windows" {
		clientHeading.Segments = append(clientHeading.Segments, &widget.TextSegment{Text: " · " + compatibility, Style: widget.RichTextStyleInline})
	}
	sections = append(sections, clientHeading)
	if environmentError != nil {
		message := widget.NewLabel("Multiplayer unavailable. " + environmentError.Error())
		message.Wrapping = fyne.TextWrapWord
		message.Importance = widget.WarningImportance
		sections = append(sections, message)
	}
	for _, client := range clients {
		client := client
		// The action already communicates installed vs. available; show a
		// secondary line only for a compatibility or repair concern.
		detail := ""
		if client.ID == multiplayer.ClientOpenMP && client.Installed && environment.PortableOpenMP {
			path, err := multiplayer.OpenMPClientPath(environment)
			if err != nil || multiplayer.ValidateOpenMPClient(path) != nil || multiplayer.ValidateOpenMPSAMPInstallation(environment, client) != nil {
				detail = "Repair to restore missing or damaged open.mp client files."
			} else if client.Portable && multiplayer.ValidateInstaller(client.Executable) != nil {
				detail = "Repair to restore the open.mp portable launcher."
			}
		}
		if client.ID == multiplayer.ClientMTA {
			if client.Installed {
				if _, err := os.Stat(filepath.Join(root, "modloader.asi")); err == nil {
					detail = "Mod Loader is paused while running"
				}
			}
			if runtime.GOOS == "linux" {
				tool := environment.CompatibilityTool
				if tool == "" {
					tool = compatibility
				}
				if warning := multiplayer.MTAProtonWarning(tool); warning != "" {
					if detail != "" {
						detail += "\n"
					}
					detail += warning
				}
			}
			if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
				if missing, err := multiplayer.MissingMTAFonts(environment); err == nil && len(missing) > 0 {
					if detail != "" {
						detail += "\n"
					}
					detail += "Install / Repair will automatically add missing fonts from SourceForge: " + strings.Join(missing, ", ")
				}
			}
		}
		supported, reason := multiplayer.LaunchSupport(client.ID, runtime.GOOS, false)
		if !supported {
			detail = reason
		}
		state, importance := "Not installed", widget.MediumImportance
		if client.Installed {
			state, importance = "Installed", widget.SuccessImportance
		}
		var actions *fyne.Container
		if client.Installed {
			repair := appwidget.NewButtonWithIcon("Repair", theme.ViewRefreshIcon(), func() {
				if !w.busy && !w.promptActive {
					w.installMultiplayer(environment, runner, client.ID)
				}
			})
			remove := appwidget.NewButtonWithIcon("Uninstall", theme.DeleteIcon(), func() {
				if !w.busy && !w.promptActive {
					w.uninstallMultiplayer(environment, runner, client)
				}
			})
			if runner == nil || !supported {
				repair.Disable()
			}
			if runner == nil {
				remove.Disable()
			}
			actions = container.NewHBox(repair, remove)
		} else {
			install := appwidget.NewButtonWithIcon("Install", theme.DownloadIcon(), func() {
				if !w.busy && !w.promptActive {
					w.installMultiplayer(environment, runner, client.ID)
				}
			})
			install.Importance = widget.HighImportance
			if runner == nil || !supported {
				install.Disable()
			}
			actions = container.NewHBox(install)
		}
		if client.ID == multiplayer.ClientMTA {
			manage := appwidget.NewButton("Manage…", func() {
				if !w.busy && !w.promptActive {
					w.showMTAManager(environment, runner)
				}
			})
			actions = container.NewHBox(manage)
			if client.Installed {
				state = "Active " + client.Version
				if client.Version == "1.7" {
					importance = widget.WarningImportance
				}
			} else if client.Detail != "" {
				state = "Choose version"
				importance = widget.WarningImportance
			}
			if client.Detail != "" {
				detail = client.Detail + "\n" + detail
			}
		}
		if runtime.GOOS == "darwin" && client.Installed {
			label := "Play"
			if client.ID == multiplayer.ClientOpenMP {
				label = "Servers…"
			}
			play := appwidget.NewButton(label, func() {
				w.playMultiplayer(client, environment, runner)
			})
			play.Importance = widget.HighImportance
			if runner == nil || !supported || (client.ID == multiplayer.ClientOpenMP && detail != "") {
				play.Disable()
			}
			actions = container.NewHBox(play, actions)
		}
		sections = append(sections, newMultiplayerCard(client.Name, multiplayerPurpose(client.ID), state, importance, multiplayerCardIcon(client.ID), actions, detail))
	}
	if w.rglGame && runtime.GOOS != "darwin" {
		sections = append(sections, w.launcherCard(root, launcher), w.rglSteamLaunch(launcher.State == entrypoint.Installed))
	}
	return container.NewVBox(sections...)
}

func (w *Window) launcherCard(root string, launcher entrypoint.Status) fyne.CanvasObject {
	launcherTitle, launcherName, launcherAction := "Steam launcher", "Steam launcher", "Install"
	if w.rglGame {
		launcherTitle, launcherName = "Optional mode chooser", "mode chooser"
	}
	launcherIcon := theme.DownloadIcon()
	if launcher.State == entrypoint.Installed {
		launcherAction = "Remove & restore"
		if w.rglGame {
			launcherAction = "Remove"
		}
		launcherIcon = theme.DeleteIcon()
	} else if launcher.State == entrypoint.Replaced {
		launcherAction = "Reinstall"
	}
	launcherButton := appwidget.NewButtonWithIcon(launcherAction, launcherIcon, func() {
		if w.busy || w.promptActive {
			return
		}
		if launcher.State == entrypoint.Installed {
			message := "Remove the launcher and restore the preserved Steam entrypoint? The real gta_sa.exe will remain unchanged."
			if w.rglGame {
				message = "Remove the mode chooser from this copy? Play GTA will launch single-player directly."
			}
			w.confirmAction("Remove "+launcherName, launcherAction, message+"\n\nGame folder:\n"+root, func(ok bool) {
				if ok {
					w.run("Removing "+launcherName, func(ctx context.Context) error {
						if err := platform.RequireGameClosed(); err != nil {
							return err
						}
						return entrypoint.Remove(ctx, root)
					}, func(error) { w.scan() })
				}
			})
			return
		}
		source, err := launcherBinary()
		if err != nil {
			w.checkSteamLauncher(root)
			return
		}
		w.run("Installing "+launcherName, func(ctx context.Context) error {
			if err := platform.RequireGameClosed(); err != nil {
				return err
			}
			_, err := entrypoint.InstallWithDowngrader(ctx, root, source, nativeDowngraderPath())
			return err
		}, func(error) { w.scan() })
	})

	launcherState, launcherImportance := "Not installed", widget.MediumImportance
	if launcher.State == entrypoint.Installed {
		launcherState, launcherImportance = "Installed", widget.SuccessImportance
	}
	if launcher.State == entrypoint.Replaced {
		launcherState, launcherImportance = "Needs reinstall", widget.WarningImportance
	}
	choice, choiceError := launcherprefs.Load(root)
	choiceDetail := ""
	if choice != launcherprefs.None {
		choiceDetail = "Remembered: " + choice.Name() + ". Reset choice to show the launcher again."
	}
	if choiceError != nil {
		choiceDetail = "Remembered choice is invalid. Reset choice to repair it."
	}
	resetChoice := appwidget.NewButton("Reset choice", func() {
		w.run("Resetting launcher choice", func(ctx context.Context) error {
			return resetLauncherChoice(root, platform.RequireGameClosed)
		}, func(err error) {
			if err == nil {
				w.multiplayer()
			}
		})
	})
	if choice == launcherprefs.None && choiceError == nil {
		resetChoice.Disable()
	}
	checkUpdates := appwidget.NewButton("Check updates", func() { w.checkSteamLauncher(root) })
	if launcher.State == entrypoint.Invalid {
		checkUpdates.Disable()
	}
	launcherPurpose := "Steam entrypoint and multiplayer launch integration"
	if w.rglGame {
		launcherPurpose = "Choose single-player or multiplayer when you play this copy."
	}
	if launcher.State == entrypoint.Installed {
		if launcher.Version != "" {
			launcherPurpose = "Installed version: " + launcher.Version
		} else {
			launcherPurpose = "Installed version: legacy / unknown"
		}
	}
	launcherActions := container.NewHBox(launcherButton, checkUpdates, resetChoice)
	return newMultiplayerCard(launcherTitle, launcherPurpose, launcherState, launcherImportance, launcherCardIcon(), launcherActions, choiceDetail)
}

func (w *Window) rglSteamLaunch(chooserInstalled bool) fyne.CanvasObject {
	executable := entrypoint.RealGameExecutable
	if chooserInstalled {
		executable = entrypoint.SteamExecutable
	}
	detail := "Add this copy’s " + executable + " as a non-Steam game."
	var actions []fyne.CanvasObject
	if runtime.GOOS == "linux" {
		detail += " Select Proton in the shortcut’s Compatibility settings. Steam uses the shortcut’s Proton prefix."
		actions = append(actions, appwidget.NewButton("Steam launch options", w.launchOptions))
	}
	return utilityRow("Launch through Steam", detail, actions...)
}

func (w *Window) uninstallMultiplayer(environment multiplayer.Environment, runner multiplayer.Runner, client multiplayer.Client) {
	if client.ID == multiplayer.ClientMTA && runtime.GOOS != "windows" {
		if err := w.requireMTAEnvironment(environment); err != nil {
			w.error(err)
			return
		}
	}
	message := "Open the " + client.Name + " uninstaller and remove this client? The game and other multiplayer clients will remain installed."
	if client.Portable {
		message = "Remove the portable open.mp launcher and its managed client files?"
	} else if client.ID == multiplayer.ClientOpenMP {
		message = "Open the open.mp uninstaller and remove its managed client files? The game and standalone SA-MP installation will remain installed."
	}
	w.confirmAction("Uninstall "+client.Name, "Uninstall "+client.Name, message+"\n\nGame folder:\n"+w.scanPath, func(ok bool) {
		if !ok {
			return
		}
		var result multiplayer.UninstallResult
		run := w.runClient
		if client.Portable {
			run = w.run
		}
		run("Uninstalling "+client.Name, func(ctx context.Context) error {
			if runtime.GOOS == "darwin" || client.ID == multiplayer.ClientMTA || client.Portable {
				if err := platform.RequireGameClosed(); err != nil {
					return err
				}
			}
			var err error
			result, err = multiplayer.Uninstall(ctx, client.ID, environment, runner)
			return err
		}, func(err error) {
			if err == nil && result.RestartRequired {
				w.info("Restart required", "SA-MP was removed. Windows still had one or more SA-MP fonts open, so their deletion is scheduled for the next restart.")
			}
			w.scan()
		})
	})
}

func (w *Window) installMultiplayer(environment multiplayer.Environment, runner multiplayer.Runner, id multiplayer.ClientID, versions ...string) {
	if id == multiplayer.ClientMTA && len(versions) == 0 {
		w.showMTAManager(environment, runner)
		return
	}
	if supported, reason := multiplayer.LaunchSupport(id, runtime.GOOS, false); !supported {
		w.error(fmt.Errorf("%s", reason))
		return
	}
	if id == multiplayer.ClientOpenMP && environment.PortableOpenMP {
		w.installOpenMPPortable(environment)
		return
	}
	installer, ok := multiplayer.Installers[id]
	if !ok {
		w.error(fmt.Errorf("unsupported multiplayer client %q", id))
		return
	}
	var mtaRelease *multiplayer.MTARelease
	var verifiedMTA mtainstall.VerifiedInstaller
	if id == multiplayer.ClientMTA {
		if len(versions) != 1 {
			w.error(fmt.Errorf("choose one MTA version"))
			return
		}
		release, found := multiplayer.FindMTARelease(versions[0])
		if !found {
			w.error(fmt.Errorf("unsupported MTA release"))
			return
		}
		mtaRelease = &release
		installer.Name = "MTA " + release.Version
		if err := w.mtaManagerGuard(environment); err != nil {
			w.error(err)
			return
		}
	}
	if runner == nil {
		w.error(fmt.Errorf("installer execution is unavailable"))
		return
	}
	run := func(path string) {
		if id == multiplayer.ClientMTA && runtime.GOOS != "windows" {
			if err := w.requireMTAEnvironment(environment); err != nil {
				w.error(err)
				return
			}
		}
		w.runClient("Installing "+installer.Name, func(ctx context.Context) error {
			if runtime.GOOS == "darwin" || id == multiplayer.ClientMTA {
				if err := platform.RequireGameClosed(); err != nil {
					return err
				}
			}
			if err := multiplayer.ValidateInstaller(path); err != nil {
				return err
			}
			arguments, err := runner.Prepare(ctx, id, environment)
			if err != nil {
				return err
			}
			if mtaRelease != nil {
				if err := verifiedMTA.Validate(ctx); err != nil {
					return err
				}
				return multiplayer.RunMTAInstaller(ctx, runner, mtaRelease.Version, environment, path, arguments...)
			}
			return multiplayer.InstallerResult(id, environment, runner.Run(ctx, path, arguments...))
		}, func(error) {
			w.scan()
		})
	}
	start := func(path string) {
		if id == multiplayer.ClientMTA && runtime.GOOS != "windows" {
			w.showMTAInstallerGuideFor(environment, runner, func() { run(path) }, mtaRelease.Version)
			return
		}
		if id == multiplayer.ClientSAMP && runtime.GOOS != "windows" {
			w.showSAMPInstallerGuide(environment, func() { run(path) })
			return
		}
		run(path)
	}
	if mtaRelease != nil {
		title := "Downloading MTA " + mtaRelease.Version
		runDownload := w.run
		if mtaRelease.Experimental {
			runDownload = w.runHandled
		}
		runDownload(title, func(ctx context.Context) error {
			var err error
			verifiedMTA, err = mtainstall.Download(ctx, w.client.HTTP, w.cache, mtaRelease.Version, func(done, total int64) {
				w.report(title, done, total)
			})
			return err
		}, func(err error) {
			switch {
			case err == nil:
				if mtaRelease.Experimental {
					w.mtaNightlyUnavailable = false
				}
				start(verifiedMTA.Path())
			case errors.Is(err, mtainstall.ErrNightlyUnavailable):
				w.mtaNightlyUnavailable = true
				w.operationOutcome = "MTA 1.7 Windows build unavailable."
				w.setStatus(w.operationOutcome)
				w.showMTAManagerVersion(environment, runner, mtaRelease.Version)
			case mtaRelease.Experimental && !errors.Is(err, context.Canceled):
				w.prompt(promptRequest{kind: promptError, title: title + " failed", text: err.Error()})
			}
		})
		return
	}
	if installer.Manual {
		w.info("Download SA-MP installer", "SA-MP does not publish a stable first-party installer URL. Its official page will open; download the current client from a listed source, then select the installer here. The installer will use the environment shown in Multiplayer.")
		_ = w.app.OpenURL(mustURL(installer.OfficialPage))
		w.chooseArchive("Select SA-MP installer", []string{".exe"}, start)
		return
	}
	if err := multiplayer.ValidateDownloadURL(installer.URL); err != nil {
		w.error(err)
		return
	}
	destination := filepath.Join(w.cache, "multiplayer", installer.FileName)
	w.run("Downloading "+installer.Name, func(ctx context.Context) error {
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			return err
		}
		if err := w.client.File(ctx, installer.URL, destination, func(done, total int64) { w.report("Downloading "+installer.Name, done, total) }); err != nil {
			return err
		}
		if err := multiplayer.ValidateInstaller(destination); err != nil {
			_ = os.Remove(destination)
			return err
		}
		return nil
	}, func(err error) {
		if err == nil {
			start(destination)
		}
	})
}

func (w *Window) installOpenMPPortable(environment multiplayer.Environment) {
	if environment.LocalAppData == "" {
		w.error(fmt.Errorf("the GTA Wine prefix is unavailable"))
		return
	}
	w.run("Installing portable open.mp", func(ctx context.Context) error {
		work, err := os.MkdirTemp("", "gtasa-openmp-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)
		launcher := filepath.Join(work, "omp-launcher.exe")
		plugin := filepath.Join(work, "omp-client.dll")
		archive := filepath.Join(work, "samp_clients.7z")
		for _, asset := range []struct{ name, url, path string }{
			{"open.mp portable launcher", multiplayer.OpenMPPortableURL, launcher},
			{"open.mp command-line client", multiplayer.OpenMPClientURL, plugin},
			{"open.mp SA-MP clients", multiplayer.OpenMPSAMPArchiveURL, archive},
		} {
			if err := w.client.File(ctx, asset.url, asset.path, func(done, total int64) {
				w.report("Downloading "+asset.name, done, total)
			}); err != nil {
				return fmt.Errorf("download %s: %w", asset.name, err)
			}
		}
		if err := platform.RequireGameClosed(); err != nil {
			return err
		}
		return multiplayer.InstallOpenMPPortable(ctx, environment, launcher, plugin, archive)
	}, func(error) { w.scan() })
}

func (w *Window) showSAMPInstallerGuide(environment multiplayer.Environment, start func()) {
	w.prompt(promptRequest{present: func(done func(string, bool)) func() {
		windowsPath := environment.WindowsGameDir
		pathHeading := widget.NewLabelWithStyle("Select this game folder:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		path := widget.NewLabel(windowsPath)
		path.TextStyle.Monospace = true
		path.Selectable = true
		steps := widget.NewLabel("Use this path if the installer asks where to install SA-MP.")
		if runtime.GOOS == "darwin" {
			steps.SetText("Use this path in the SA-MP installer. Downgrader will hide until you close the installer.")
		}
		steps.Wrapping = fyne.TextWrapWord
		body := container.NewVBox(pathHeading, path, steps)
		height := float32(220)
		if environment.WinePrefix == "" {
			drive := "G:"
			if len(windowsPath) >= 2 && windowsPath[1] == ':' {
				drive = strings.ToUpper(windowsPath[:2])
			}
			intro := widget.NewLabel("A dedicated drive showing only the selected GTA San Andreas folder is available inside the Windows installer as drive " + drive + ".")
			intro.Wrapping = fyne.TextWrapWord
			guide := canvas.NewImageFromResource(fyne.NewStaticResource("samp-drive-guide.png", assets.SAMPDriveGuide))
			guide.FillMode = canvas.ImageFillContain
			guide.SetMinSize(fyne.NewSize(313, 136))
			steps.SetText("In the SA-MP folder browser, expand My Computer, open " + drive + ", select the GTA San Andreas folder, and then continue the installation.")
			body = container.NewVBox(intro, container.NewCenter(guide), pathHeading, path, steps)
			height = 390
		}
		return w.panel("Before SA-MP setup opens", container.NewVScroll(body), fyne.NewSize(540, height), "Open installer", "Cancel", nil, func(ok bool) {
			done("", ok)
			if ok {
				start()
			}
		})
	}})
}

func resetLauncherChoice(root string, closed func() error) error {
	if err := closed(); err != nil {
		return err
	}
	return launcherprefs.Reset(root)
}

func launcherBinary() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	var candidates []string
	if appDir := os.Getenv("APPDIR"); appDir != "" {
		candidates = append(candidates, filepath.Join(appDir, "usr", "libexec", entrypoint.SteamExecutable))
	}
	dir := filepath.Dir(executable)
	candidates = append(candidates,
		filepath.Join(dir, entrypoint.SteamExecutable),
		filepath.Join(dir, "libexec", entrypoint.SteamExecutable),
		filepath.Join(filepath.Dir(dir), "libexec", entrypoint.SteamExecutable),
	)
	for _, candidate := range candidates {
		info, statErr := os.Stat(candidate)
		if statErr == nil && info.Mode().IsRegular() {
			if _, err := launcherversion.ReadFile(candidate); err == nil {
				return candidate, nil
			}
		}
	}
	platformName := strings.Title(runtime.GOOS)
	return "", fmt.Errorf("the Windows Steam launcher was not found beside this %s build; download a release bundle containing gta-sa.exe", platformName)
}
