package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func TestDetailSecretRevealAndHint(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	s.OpenItem()
	s.FieldIndex = 1 // Password field.
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	if s.Mode != ui.Edit || s.Focus != ui.PaneDetail || !s.InputSecret {
		t.Fatal("password editor not opened")
	}
	if err := a.ToggleAuthVisibility(); err != nil {
		t.Fatal(err)
	}
	if !s.AuthVisible || s.Input != "secret" {
		t.Fatal("Ctrl+R must reveal without changing the detail editor input")
	}
	if !strings.Contains(strings.Join(a.BaseHints(), " "), "ctrl+r reveal") {
		t.Fatal("secret detail editor must advertise Ctrl+R reveal")
	}
	if err := a.ToggleAuthVisibility(); err != nil {
		t.Fatal(err)
	}
	if s.AuthVisible {
		t.Fatal("second Ctrl+R must hide the secret again")
	}
	s.ExitEdit()
	s.FieldIndex = 0 // Username field.
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	if err := a.ToggleAuthVisibility(); err != nil {
		t.Fatal(err)
	}
	if s.AuthVisible {
		t.Fatal("Ctrl+R must not toggle visibility for ordinary text fields")
	}
}

func TestPopupDoesNotRecenterWorkspaceFooter(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	s.Screen = ui.Workspace
	s.Popup = &ui.Popup{Title: "Confirm", Question: "Proceed?", Acknowledge: true}
	c := ui.NewCanvas(120, 40)
	a.Footer(c, 1, 38, 118)
	if !strings.HasPrefix(stringCellRow(c, 38), " ENTER") {
		t.Fatalf("workspace footer should remain left aligned with popup: %q", stringCellRow(c, 38))
	}
}

func TestEmptyItemsAreaReceivesMouseFocus(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	s.Screen = ui.Workspace
	s.Focus = ui.PaneVault
	a.MainRender(ui.NewCanvas(120, 44))
	if err := a.ClickAt(a.ItemX+4, 30); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneItems {
		t.Fatal("clicking unused items-panel space must focus Items")
	}
}

func TestEmptyItemsAreaLeavesFindMode(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	s.Screen = ui.Workspace
	s.Focus = ui.PaneItems
	s.Mode = ui.Find
	s.Search = "query"
	s.Input = s.Search
	a.MainRender(ui.NewCanvas(120, 44))

	if err := a.ClickAt(a.ItemX+4, 30); err != nil {
		t.Fatal(err)
	}
	if s.Mode != ui.Browse || s.Focus != ui.PaneItems {
		t.Fatalf("empty-area click left mode=%v focus=%v; want Browse/Items", s.Mode, s.Focus)
	}
	if s.Search != "query" {
		t.Fatal("leaving Find by mouse must preserve the active query")
	}
}
