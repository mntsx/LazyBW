package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/config"
	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func TestServerSelectorAndAuthScreen(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		s := setup(t)
		s.Screen, s.Mode, s.AuthFocus = screen, ui.Browse, 0
		s.Config.Authentication.DefaultServer = "eu"
		s.Server = "eu"
		a := ui.New(s)
		c := ui.NewCanvas(100, 32)
		a.AuthRender(c)
		row := stringCellRow(c, 1)
		if !strings.Contains(row, "EU (bitwarden.eu)") || strings.Contains(row, "server:") {
			t.Fatalf("no server indicator: %q", row)
		}
		if !strings.Contains(stringCellRow(c, ui.AuthGeometry(100, 32, screen).FooterY), "ctrl+s server") {
			t.Fatal("server shortcut not advertised")
		}
		s.Mode = ui.DialogServer
		s.ServerReady = [2]bool{true, true}
		s.ServerChoice = 1
		if _, _, visible := a.EditCaretPoint(100, 32); visible {
			t.Fatal("auth textbox cursor visible over selector")
		}
		oldID := s.AuthID
		if err := a.Char('s'); err != nil || s.AuthID != oldID {
			t.Fatal("characters must not enter auth textbox through selector")
		}
		a.ServerPickerRender(c)
		_, dy, _, _ := ui.ServerPickerGeometry(100, 32)
		if !strings.Contains(stringCellRow(c, dy+3), "United States") ||
			!strings.Contains(stringCellRow(c, dy+4), "European Union") {
			t.Fatal("popup missing region options")
		}
		if strings.Contains(stringCellRow(c, dy+5), "Cancel") {
			t.Fatal("selector has a Cancel option")
		}
		if err := a.Escape(); err != nil || s.Mode != ui.Browse || s.Server != "eu" {
			t.Fatal("escape should cancel selection")
		}
		s.Mode = ui.DialogServer
		_ = a.Arrow(-1, 0)
		if s.ServerChoice != 0 {
			t.Fatal("up should select US")
		}
		if err := a.Enter(); err != nil || s.Server != "us" || s.Screen != ui.AuthChecking {
			t.Fatalf("server selection not applied: %s %v", s.Server, err)
		}
	}
}

func TestBackendSelectorHidesAuthCursor(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster, ui.AuthOffline} {
		s := setup(t)
		s.Screen, s.Mode, s.AuthFocus = screen, ui.DialogBackend, 0
		a := ui.New(s)

		if _, _, visible := a.EditCaretPoint(100, 32); visible {
			t.Fatalf("%v: auth textbox cursor visible over backend selector", screen)
		}
	}
}

func TestDefaultServerIsNotChangedBySelection(t *testing.T) {
	cfg := config.Config{Authentication: config.Authentication{DefaultServer: "eu"}}
	s := ui.NewState(cfg, nil)
	a := ui.New(s)
	s.Screen = ui.AuthMaster
	s.Mode = ui.DialogServer
	s.ServerReady = [2]bool{true, true}
	s.ServerChoice = 0
	if err := a.Enter(); err != nil {
		t.Fatal(err)
	}
	if s.Config.Authentication.DefaultServer != "eu" || s.Server != "us" {
		t.Fatal("selected server must not change saved default")
	}
}
