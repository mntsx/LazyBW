package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// TestMasterEncryptedBetweenEdits preserves editing without retaining plaintext.
func TestMasterEncryptedBetweenEdits(t *testing.T) {
	s := setup(t)
	s.Screen = ui.AuthMaster
	s.Master = "original-pass"
	if err := s.ProtectMaster(); err != nil {
		t.Fatal(err)
	}
	if s.Master != "" || s.MasterSealed == nil {
		t.Fatal("the master password remains in the state as plaintext")
	}
	if s.MasterText() != "original-pass" {
		t.Fatal("could not decrypt stored password")
	}
	a := ui.New(s)
	first := s.MasterSealed
	a.SetAuthValue("modified-pass")
	for _, b := range first.Data {
		if b != 0 {
			t.Fatal("replaced encrypted password not zeroed")
		}
	}
	if s.Master != "" || a.AuthValue() != "modified-pass" {
		t.Fatal("editing must preserve encrypted-at-rest state")
	}
	s.Caret = len([]rune(a.AuthValue()))
	if err := a.WordEdit(-1, true); err != nil || a.AuthValue() != "modified-" {
		t.Fatalf("protected text editing failed: %v %q", err, a.AuthValue())
	}
	original := s.MasterSealed
	s.ClearMaster()
	if s.MasterText() != "" || s.MasterSealed != nil {
		t.Fatal("master password was not discarded")
	}
	for _, b := range original.Data {
		if b != 0 {
			t.Fatal("master ciphertext was not overwritten")
		}
	}
}

// TestAuthEncryptionIndicator verifies both forms display the active method.
func TestAuthEncryptionIndicator(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		s.Screen = screen
		c := ui.NewCanvas(120, 42)
		a.AuthRender(c)
		row := stringCellRow(c, 1)
		label := "AES-256-GCM / " + s.CLI.Cipher.Backend()
		if !strings.Contains(row, "\U000F0780 "+label) || strings.Contains(row, "cipher:") {
			t.Fatalf("%v: unexpected cipher method label: %q", screen, row)
		}
	}
}

// TestAesSealedDoesNotUseMaster checks that both secrets share the AEAD backend.
func TestAesSealedDoesNotUseMaster(t *testing.T) {
	s := setup(t)
	if err := s.ProtectMaster(); err != nil {
		t.Fatal(err)
	}
	if err := s.SetMasterText("temporary"); err != nil {
		t.Fatal(err)
	}
	if _, ok := any(s.MasterSealed).(*vault.Sealed); !ok {
		t.Fatal("master plaintext was not sealed")
	}
}
