package vault_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// TestNotesAreSealedInMemory checks transparent editing and remote serialization.
func TestNotesAreSealedInMemory(t *testing.T) {
	c, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	item := vault.NewItem(vault.SecureNote, "Test", "note-1", c)
	item.Raw["notes"] = "sensitive first line"
	if err := vault.SealItem(item.Raw, c); err != nil {
		t.Fatal(err)
	}
	if _, ok := item.Raw["notes"].(*vault.Sealed); !ok {
		t.Fatal("note remained plaintext in the session model")
	}
	fields := item.Fields()
	var notes *vault.Field
	for j := range fields {
		if fields[j].Name == "Notes" {
			notes = &fields[j]
		}
	}
	if notes == nil || notes.Hidden {
		t.Fatal("notes must remain a visible, editable field")
	}
	if got, err := notes.Reveal(c); err != nil || got != "sensitive first line" {
		t.Fatalf("note not readable in Content: %q, %v", got, err)
	}
	if err := item.Set([]any{"notes"}, "updated note"); err != nil {
		t.Fatal(err)
	}
	if _, ok := item.Raw["notes"].(*vault.Sealed); !ok {
		t.Fatal("edited note remained plaintext")
	}
	out, err := vault.PlainMap(c, item.Raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := out["notes"]; got != "updated note" {
		t.Fatalf("serialization changed note contents: %v", got)
	}
}
