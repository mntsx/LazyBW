package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestFindDividerStaysMagentaWhileTyping(t *testing.T) {
	s := setup(t)
	s.Mode = ui.Find
	s.Focus = ui.PaneItems
	a := ui.New(s)
	for _, tc := range []struct {
		blink bool
		color int
	}{{false, ui.CMagenta}, {true, ui.CMagenta}} {
		s.Blink = tc.blink
		c := ui.NewCanvas(120, 44)
		a.MainRender(c)
		y := 44 - 5
		for x := a.ItemX; x < a.ItemX+a.ItemW; x++ {
			got := canvasAt(c, x, y)
			if got.R != '━' || got.FG != tc.color {
				t.Fatalf("find rule at %d, blink %t: %+v", x, tc.blink, got)
			}
		}
		if got := canvasAt(c, a.ItemX+2, 1); got.FG != ui.CWhite {
			t.Fatalf("item panel number must not blink while finding: %+v", got)
		}
	}
}

func TestActivePanelNumbersBlinkYellow(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, pane := range []ui.Pane{ui.PaneVault, ui.PaneTypes, ui.PaneFolders, ui.PaneChanges, ui.PaneItems} {
		s.Focus = pane
		for _, tc := range []struct {
			blink bool
			color int
		}{{false, ui.CTitle}, {true, ui.CYellow}} {
			s.Blink = tc.blink
			c := ui.NewCanvas(120, 44)
			a.MainRender(c)
			x, y := a.ItemX+2, 1
			if pane != ui.PaneItems {
				x, y = 3, a.SideY[int(pane)-1]
			}
			got := canvasAt(c, x, y)
			if got.FG != tc.color || got.Bold {
				t.Fatalf("pane %d, blink %t: %+v", pane, tc.blink, got)
			}
		}
	}
}

func TestFolderStartsUnappliedButNoFolderHighlighted(t *testing.T) {
	s := setup(t)
	if s.FilterFolder != -1 || s.Filters[2] != 0 {
		t.Fatalf("folder filter should start unapplied with No Folder highlighted: filter=%d cursor=%d", s.FilterFolder, s.Filters[2])
	}
	folderItem := vault.NewItem(vault.Login, "In a folder", "folder-item", s.CLI.Cipher)
	folderItem.Raw["folderId"] = "folder-1"
	s.Items = append(s.Items, folderItem)
	s.Folders = append(s.Folders, map[string]any{"id": "folder-1", "name": "Folder 1"})
	filtered := s.Filtered()
	if len(filtered) != 2 {
		t.Fatalf("No folder filter must initially show all items, got %v", filtered)
	}
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	got := canvasAt(c, 1+ui.SelectionStripeInset, a.SideY[2]+2)
	if got.R == ui.SelectionStripeGlyph && got.FG == ui.CGreen {
		t.Fatalf("No Folder must not start applied: %+v", got)
	}
}

func TestCompactRowsRemainClickableAndKeepBothTextLines(t *testing.T) {
	if ui.ItemRowHeight != 3 || ui.ContentRowHeight != 3 {
		t.Fatalf("expected 3-cell rows, got items=%d fields=%d", ui.ItemRowHeight, ui.ContentRowHeight)
	}
	s := setup(t)
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if got := canvasAt(c, a.ItemX+8, 4); got.R != 'E' {
		t.Fatalf("item name disappeared: %+v", got)
	}
	if got := canvasAt(c, a.ItemX+8, 5); got.FG != ui.CSubtitle {
		t.Fatalf("item subtitle not retained: %+v", got)
	}
	for y := 3; y <= 5; y++ {
		if index, ok := ui.ItemHitIndex(a.ItemX+8, y, a.ItemX, a.ItemW, 44, 0, 1); !ok || index != 0 {
			t.Fatalf("click at %d missed item: index=%d, valid=%t", y, index, ok)
		}
	}
	if _, ok := ui.ItemHitIndex(a.ItemX+8, 6, a.ItemX, a.ItemW, 44, 0, 1); ok {
		t.Fatal("click after compact row selected an item")
	}
	s.OpenItem()
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if got := canvasAt(c, a.ContentX+3, 4); got.R == ' ' {
		t.Fatal("content field name is not visible")
	}
	if got := canvasAt(c, a.ContentX+3, 5); got.R == ' ' {
		t.Fatal("content field value is not visible")
	}
}
