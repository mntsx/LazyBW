package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestOfflineWorkspaceRendersOnlyTypesFolders(t *testing.T) {
	s := setup(t)
	s.LocalMode = true
	s.Server = "local"
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	left := strings.Join([]string{stringCellRow(c, 1), stringCellRow(c, a.SideY[2])}, "\n")
	if a.SideH[0] != 0 || a.SideH[3] != 0 || a.SideH[1] == 0 || a.SideH[2] == 0 {
		t.Fatalf("incorrect visible side panels: %v", a.SideH)
	}
	if !strings.Contains(left, "Folders") || !strings.Contains(left, "Items") || strings.Contains(left, "Changes") {
		t.Fatalf("unexpected left panels %q", left)
	}
	footer := stringCellRow(c, 42)
	if !strings.Contains(footer, "Local") || strings.Contains(footer, "Bitwarden CLI") {
		t.Fatalf("wrong offline footer: %q", footer)
	}
}

func TestOfflineReadOnlyPreventsKeyboardAndStateMutations(t *testing.T) {
	s := setup(t)
	s.Server = "local"
	s.LocalMode = true
	a := ui.New(s)
	s.Focus = ui.PaneItems
	for _, key := range "nd" {
		if err := a.Char(key); err != nil {
			t.Fatal(err)
		}
	}
	if s.Mode != ui.Browse || s.Stage.Len() != 0 || len(s.Items) != 1 {
		t.Fatal("items were modified in local mode")
	}
	s.CreateItem(vault.Login, "other")
	s.DeleteItem()
	s.CreateFolder("new-folder")
	s.OpenItem()
	if err := a.Enter(); err != nil {
		t.Fatal(err)
	}
	if err := a.Arrow(0, 1); err != nil {
		t.Fatal(err)
	}
	if s.Mode == ui.Edit || s.Focus == ui.PaneDetail || s.Stage.Len() != 0 || len(s.Items) != 1 {
		t.Fatal("content editing must be inaccessible from local mode")
	}
	if err := s.BeginEdit(); err == nil {
		t.Fatal("state edit path allowed offline mutation")
	}
	for _, key := range "14" {
		if err := a.Char(key); err != nil {
			t.Fatal(err)
		}
		if s.Focus == ui.PaneVault || s.Focus == ui.PaneChanges {
			t.Fatal("inaccessible side panel focused")
		}
	}
	a.ConfirmStage(true, true)
	if s.Popup != nil {
		t.Fatal("offline data unexpectedly registered")
	}
}

func TestConfirmedSnapshotUsesOnlyCommittedPersonalItems(t *testing.T) {
	s := setup(t)
	s.Items[0].Raw["name"] = "staged"
	s.Stage.Record("item", s.Items[0].Raw, "Login", s.Originals)
	s.Originals["org-item"] = map[string]any{"id": "org-item", "organizationId": "org-1"}
	a := ui.New(s)
	snapshot := a.ConfirmedSnapshot()
	if len(snapshot.Items) != 1 || snapshot.Items[0]["name"] != "Example" {
		t.Fatalf("pending changes or organization items leaked: %v", snapshot.Items)
	}
}
