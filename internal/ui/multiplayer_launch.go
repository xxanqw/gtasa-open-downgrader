package ui

import (
	"context"
	"runtime"

	"github.com/xxanqw/gtasa-open-downgrader/internal/launcherapp"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
	"github.com/xxanqw/gtasa-open-downgrader/internal/openmpbrowser"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
)

// macOS launches clients directly from the native UI, without a Steam entrypoint.
func (w *Window) playMultiplayer(client multiplayer.Client, env multiplayer.Environment, runner multiplayer.Runner) {
	unavailable := func() bool {
		return w.closing || !w.modTableReady() || w.scanPath != env.GameDir || runner == nil
	}
	if unavailable() {
		return
	}
	launch := func(connection multiplayer.OpenMPConnection) {
		if unavailable() {
			return
		}
		w.runClient("Running "+client.Name+" in CrossOver", func(ctx context.Context) error {
			if _, err := runner.Prepare(ctx, client.ID, env); err != nil {
				return err
			}
			game := launcherapp.NewWithRunner(env, runner, platform.RequireGameClosed)
			if client.ID == multiplayer.ClientOpenMP {
				return game.OpenMP(ctx, connection)
			}
			return game.Multiplayer(ctx, client.ID)
		}, func(error) { w.scan() })
	}
	if client.ID == multiplayer.ClientOpenMP {
		if !w.servers.Open() {
			w.servers = openmpbrowser.Show(w.app, env.GameDir, unavailable, launch)
		}
		return
	}
	launch(multiplayer.OpenMPConnection{})
}

// CrossOver can open Windows dialogs behind the active macOS window. Keep
// Downgrader out of the way until the installer or client and its children exit.
func (w *Window) runClient(title string, work func(context.Context) error, done func(error)) {
	if runtime.GOOS != "darwin" {
		w.run(title, work, done)
		return
	}
	if w.busy || w.closing {
		return
	}
	w.window.Hide()
	w.run(title, work, func(err error) {
		w.window.Show()
		done(err)
	})
	w.cancelButton.Disable()
}
