package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestRepromptRevealToggle verifies that Ctrl+R changes only input visibility.
func TestRepromptRevealToggle(t *testing.T) {
	s := setup(t)
	defer s.CLI.Cipher.Close()
	a := ui.New(s)
	s.Mode = ui.DialogReprompt
	if err := s.SetMasterText("sample-secret"); err != nil {
		t.Fatal(err)
	}
	if s.AuthVisible {
		t.Fatal("password must initially be masked")
	}
	if err := a.ToggleAuthVisibility(); err != nil {
		t.Fatal(err)
	}
	if !s.AuthVisible || s.MasterText() != "sample-secret" {
		t.Fatal("reveal should not change password contents")
	}
	if a.KeyAction("ctrl+r") != "reveal" {
		t.Fatal("Ctrl+R must be reported as reveal in the reprompt popup")
	}
	hints := strings.Join(a.BaseHints(), " ")
	if !strings.Contains(hints, "ctrl+r reveal") {
		t.Fatalf("missing reprompt reveal hint: %s", hints)
	}
	if err := a.ToggleAuthVisibility(); err != nil {
		t.Fatal(err)
	}
	if s.AuthVisible || s.MasterText() != "sample-secret" {
		t.Fatal("second toggle must mask the same password")
	}
}
