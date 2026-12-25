package vault_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestSecureNoteSubtitleUsesFirstLineWhenUnlocked(t *testing.T) {
	c, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	item := &vault.Item{Cipher: c, Raw: map[string]any{"type": vault.SecureNote, "notes": "secret first line\nsecond line"}}
	if err := vault.SealItem(item.Raw, c); err != nil {
		t.Fatal(err)
	}
	if got := item.Subtitle(); got != "secret first line" {
		t.Fatalf("first-line preview: %q", got)
	}
	if got := item.MaskedSubtitle(); !strings.HasPrefix(got, "••••") || strings.Contains(got, "secret") {
		t.Fatalf("protected preview: %q", got)
	}
	login := &vault.Item{Raw: map[string]any{"type": vault.Login, "login": map[string]any{"username": "public@example.test"}}}
	if got := login.Subtitle(); got != "public@example.test" {
		t.Fatal(got)
	}
	if got := login.MaskedSubtitle(); got != strings.Repeat("•", len([]rune("public@example.test"))) {
		t.Fatal(got)
	}
}
