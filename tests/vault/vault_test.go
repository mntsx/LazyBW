package vault_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestCipherAndNoPlainSecret(t *testing.T) {
	c, err := vault.NewCipher()
	if err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{"type": float64(1), "login": map[string]any{"password": "s3cret", "username": "user"}}
	if err = vault.SealItem(raw, c); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.TrimSpace(raw["login"].(map[string]any)["password"].(*vault.Sealed).String()), "s3cret") {
		t.Fatal("plaintext string representation")
	}
	i := vault.Item{Raw: raw, Cipher: c}
	f := i.Fields()[1]
	if vault.Mask(f.Value) != "••••••" {
		t.Fatal("mask")
	}
	got, err := f.Reveal(c)
	if err != nil || got != "s3cret" {
		t.Fatal(got, err)
	}
	plain, err := vault.PlainMap(c, raw)
	if err != nil || plain["login"].(map[string]any)["password"] != "s3cret" {
		t.Fatal("serialization")
	}
	c.Close()
	if _, err = c.Open(f.Value); err == nil {
		t.Fatal("open after close")
	}
}
func TestStageCoalescingAndFields(t *testing.T) {
	c, _ := vault.NewCipher()
	orig := map[string]any{"id": "id-1", "name": "Test", "type": float64(1), "login": map[string]any{"username": "A", "password": "secret"}}
	_ = vault.SealItem(orig, c)
	originals := map[string]map[string]any{"id-1": vault.Clone(orig)}
	stage := vault.NewStage()
	item := vault.Item{Raw: vault.Clone(orig), Cipher: c}
	_ = item.Set([]any{"login", "username"}, "B")
	stage.Record("item", item.Raw, "Login", originals)
	if stage.Len() != 1 || stage.FieldKind("id-1", []any{"login", "username"}, c) != vault.Modified || stage.FieldKind("id-1", []any{"login", "password"}, c) != "" {
		t.Fatal("incorrect field deltas")
	}
	_ = item.Set([]any{"login", "username"}, "A")
	stage.Record("item", item.Raw, "Login", originals)
	if stage.Len() != 0 {
		t.Fatal("reverted edit should disappear")
	}
	newItem := vault.NewItem(1, "A", vault.LocalID(), c)
	stage.Record("item", newItem.Raw, "Login", originals)
	stage.Delete("item", newItem.ID(), "Login", originals)
	if stage.Len() != 0 {
		t.Fatal("new then deleted should cancel")
	}
	stage.Delete("item", "id-1", "Login", originals)
	if len(stage.Changes()) != 1 || stage.Changes()[0].Kind != vault.Deleted {
		t.Fatal("delete")
	}
}
func TestFuzzyNameOnly(t *testing.T) {
	yes, pos, _ := vault.FuzzyMatch("GitHub", "gh")
	if !yes || !reflect.DeepEqual(pos, []int{0, 3}) {
		t.Fatal(pos)
	}
	yes, _, _ = vault.FuzzyMatch("GitHub", "password")
	if yes {
		t.Fatal("false match")
	}
}
func TestSortedAndIcons(t *testing.T) {
	c, _ := vault.NewCipher()
	a := vault.NewItem(1, "zulu", "a", c)
	b := vault.NewItem(2, "Alpha", "b", c)
	items := []*vault.Item{a, b}
	vault.SortedItems(items)
	if items[0] != b || vault.TypeIcons[1] == "" {
		t.Fatal("sort or icons")
	}
}

func TestReencryptedSecretReversion(t *testing.T) {
	c, _ := vault.NewCipher()
	defer c.Close()
	it := vault.NewItem(vault.Login, "A", "id", c)
	_ = it.Set([]any{"login", "password"}, "old")
	original := map[string]map[string]any{"id": vault.Clone(it.Raw)}
	stage := vault.NewStage()
	_ = it.Set([]any{"login", "password"}, "new")
	stage.Record("item", it.Raw, "Login", original)
	if stage.Len() != 1 {
		t.Fatal("expected modified")
	}
	_ = it.Set([]any{"login", "password"}, "old")
	stage.Record("item", it.Raw, "Login", original)
	if stage.Len() != 0 {
		t.Fatal("reverted hidden value incorrectly staged")
	}
}
func TestCustomFieldNewStatus(t *testing.T) {
	c, _ := vault.NewCipher()
	defer c.Close()
	it := vault.NewItem(vault.Login, "A", "id", c)
	original := map[string]map[string]any{"id": vault.Clone(it.Raw)}
	it.Raw["fields"] = []any{map[string]any{"name": "API key", "value": "", "type": float64(1)}}
	stage := vault.NewStage()
	stage.Record("item", it.Raw, "Login", original)
	if got := stage.FieldKind("id", []any{"fields", 0, "value"}, c); got != vault.New {
		t.Fatalf("expected N, got %q", got)
	}
}
