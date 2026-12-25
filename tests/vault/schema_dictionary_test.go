package vault_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestEmbeddedBitwardenDictionaryMatchesFieldModel(t *testing.T) {
	schema := vault.Schema()
	if schema.Version != 1 || len(schema.CreationOrder) != 5 ||
		schema.CreationOrder[0] != vault.Login || schema.CreationOrder[1] != vault.Card {
		t.Fatalf("unexpected item order: %v", schema.CreationOrder)
	}
	fields := vault.FieldDefinitions(vault.Identity)
	if len(fields) == 0 || fields[0].Name != "Title" ||
		strings.Join(vault.FieldOptions(vault.Identity, "Title"), ",") != "Mr,Mrs,Ms,Mx,Dr" {
		t.Fatalf("identity title options missing from JSON dictionary: %#v", fields)
	}
	if len(vault.FieldOptions(vault.Card, "Brand")) != 10 || len(schema.CustomFieldTypes) != 4 {
		t.Fatal("card or custom field metadata missing")
	}
	if vault.TypeNames[vault.Login] != "Login" || len(vault.TypeIcons[vault.Login]) == 0 {
		t.Fatal("item types not initialized from JSON dictionary")
	}
}
