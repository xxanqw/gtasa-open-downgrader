package ui

import (
	"context"
	"runtime"
	"sync"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/updater"
)

func TestAppUpdateWaitsForGameScan(t *testing.T) {
	if runtime.GOOS == "darwin" {
		w := newTestWindow(t)
		if w.updateButton != nil || w.updateSource != nil || w.appInstallation.UpdateInstructions == "" {
			t.Fatal("macOS updates should replace the application bundle")
		}
		return
	}
	for _, test := range []struct {
		name   string
		notice bool
	}{
		{name: "scan completes"},
		{name: "scan opens a notice", notice: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("APPIMAGE", "")
			w := newTestWindow(t)
			scanDone := make(chan struct{})
			finishScan := sync.OnceFunc(func() { close(scanDone) })
			t.Cleanup(finishScan)
			w.runSetup(setupScanning, "Scanning game files", func(context.Context) error {
				<-scanDone
				return nil
			}, func(error) {
				if test.notice {
					w.info("Scan notice", "Review the scan results.")
				}
			})

			w.queueAppUpdate(updater.Update{Tag: "v9.8.7", Asset: &updater.Asset{}})
			if w.promptActive || w.updateButton.Text != "Update available" {
				t.Fatal("the update prompt should wait while the scan is active")
			}
			finishScan()
			w.jobs.Close()

			if test.notice {
				if !w.promptActive || findButton(w.window.Canvas().Overlays().Top(), "Download & restart") != nil {
					t.Fatal("the update prompt replaced the scan notice")
				}
				w.activePrompt()
			}
			if !w.promptActive || findButton(w.window.Canvas().Overlays().Top(), "Download & restart") == nil {
				t.Fatal("the update prompt did not appear after the scan")
			}
			w.activePrompt()
			if w.promptActive {
				t.Fatal("the update prompt reappeared after dismissal")
			}
		})
	}
}
