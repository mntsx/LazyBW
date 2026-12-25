package ui_test

import (
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestOfflineConnectionChecksPreserveQuitFocus prevents periodic probes from
// overriding the user's button selection on either authentication screen.
func TestOfflineConnectionChecksPreserveQuitFocus(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		state := setup(t)
		state.Screen = screen
		state.Server = "us"
		state.ServerConnected = true
		app := ui.New(state)
		started := time.Now()
		app.ApplyConnectionResultAt("us", false, started)
		app.ApplyConnectionResultAt("us", false,
			started.Add(ui.ConnectionLossThreshold))
		if state.AuthFocus != 2 {
			t.Fatalf("first outage must select access-local button: %d", state.AuthFocus)
		}
		state.AuthFocus = 3
		app.ApplyConnectionResultAt("us", false,
			started.Add(2*ui.ConnectionLossThreshold))
		if state.AuthFocus != 3 {
			t.Fatalf("probe reset QUIT selection on screen %v", screen)
		}
	}
}

// TestAllVaultsDisplayedFirst verifies the displayed order is independent of
// the internal filter encoding.
func TestAllVaultsDisplayedFirst(t *testing.T) {
	state := setup(t)
	state.Focus = ui.PaneVault
	app := ui.New(state)
	canvas := ui.NewCanvas(120, 44)
	app.MainRender(canvas)
	first := canvasAt(canvas, 1+ui.SelectionStripeInset, app.SideY[0]+2)
	if first.R != ui.SelectionStripeGlyph || first.FG != ui.CCyan {
		t.Fatalf("first vault entry must be selected: %+v", first)
	}
}
