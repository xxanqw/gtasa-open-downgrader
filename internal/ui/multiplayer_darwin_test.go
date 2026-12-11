package ui

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/xxanqw/gtasa-open-downgrader/internal/entrypoint"
	"github.com/xxanqw/gtasa-open-downgrader/internal/multiplayer"
)

func TestMacClientActionsRequireCrossOver(t *testing.T) {
	w := newTestWindow(t)
	root := verifiedTestGame(t, w)
	w.window.Resize(fyne.NewSize(640, 480))
	env := multiplayer.Environment{GameDir: root, WinePrefix: "/Library/Test Bottle", PortableOpenMP: true, LocalAppData: t.TempDir()}
	clients := []multiplayer.Client{
		{ID: multiplayer.ClientSAMP, Name: "SA-MP", Installed: true},
		{ID: multiplayer.ClientOpenMP, Name: "open.mp", Installed: true},
		{ID: multiplayer.ClientMTA, Name: "MTA"},
	}
	show := func(runner multiplayer.Runner, err error) {
		w.showMultiplayerInline(root, entrypoint.Status{State: entrypoint.Installed}, env, runner, "CrossOver", err, clients)
	}
	show(nil, errors.New("missing bottle"))
	for _, name := range []string{"Play", "Servers…", "Repair", "Uninstall"} {
		if button := findButton(w.multiplayerBody, name); button == nil || !button.Disabled() {
			t.Fatalf("%s action must be disabled without CrossOver", name)
		}
	}
	if findButton(w.multiplayerBody, "Choose bottle…") == nil || findButton(w.multiplayerBody, "Remove & restore") != nil {
		t.Fatal("incorrect platform controls")
	}
	show(uiTestRunner{}, nil)
	for _, name := range []string{"Play", "Repair", "Uninstall", "Manage…"} {
		if button := findButton(w.multiplayerBody, name); button == nil || button.Disabled() {
			t.Fatalf("%s action unavailable with a CrossOver bottle", name)
		}
	}
	if button := findButton(w.multiplayerBody, "Servers…"); button == nil || !button.Disabled() {
		t.Fatal("an incomplete open.mp installation needs repair before connecting")
	}
	w.readonly = true
	show(uiTestRunner{}, nil)
	if button := findButton(w.multiplayerBody, "Play"); button == nil || !button.Disabled() {
		t.Fatal("Play would temporarily modify a read-only game")
	}
}
