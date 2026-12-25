package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestOnlineFocusedFilterExpands verifies compact siblings and a maximized active panel.
func TestOnlineFocusedFilterExpands(t *testing.T) {
	s := setup(t)
	s.LocalMode = false
	for _, height := range []int{30, 44, 60} {
		for _, focus := range []ui.Pane{ui.PaneVault, ui.PaneTypes, ui.PaneFolders, ui.PaneChanges} {
			s.Focus = focus
			a := ui.New(s)
			c := ui.NewCanvas(120, height)
			a.MainRender(c)

			minimum := [4]int{3, 3, 2, 1}
			if s.FilterFolder >= 0 {
				minimum[2] = 3
			}
			available := height - 4 - 3
			extra := available
			for _, value := range minimum {
				extra -= value
			}
			for index, pane := range []ui.Pane{ui.PaneVault, ui.PaneTypes, ui.PaneFolders, ui.PaneChanges} {
				want := minimum[index]
				if pane == focus {
					want += max(0, extra)
				}
				if a.SideH[index] != want {
					t.Fatalf("height %d focus %v panel %v: got %d want %d",
						height, focus, pane, a.SideH[index], want)
				}
			}
		}
	}
}

// TestLocalSidebarRemainsFixed verifies that focus does not resize offline filters.
func TestLocalSidebarRemainsFixedAfterOnlineExpansion(t *testing.T) {
	s := setup(t)
	s.LocalMode = true
	var initial [4]int
	for index, focus := range []ui.Pane{ui.PaneTypes, ui.PaneFolders, ui.PaneItems, ui.PaneContent} {
		s.Focus = focus
		a := ui.New(s)
		a.MainRender(ui.NewCanvas(120, 44))
		if index != 0 && a.SideH != initial {
			t.Fatalf("local focus %v changed sidebar: %v -> %v", focus, initial, a.SideH)
		}
		initial = a.SideH
	}
}

// TestFavouritesAreBoldBrightYellow checks stars in both panels, not stage colors.
func TestFavouritesAreBoldBrightYellow(t *testing.T) {
	s := setup(t)
	item := s.CurrentItem()
	if item == nil {
		t.Fatal("missing test item")
	}
	item.Raw["favorite"] = true
	a := ui.New(s)
	c := ui.NewCanvas(110, 32)
	a.ItemsPanel(c, 35, 1, 74, 26)
	starX := 35 + 9 + len([]rune(item.Name()))
	itemStar := canvasAt(c, starX, 4)
	if itemStar.R != '\uf005' || itemStar.FG != ui.CBYellow || !itemStar.Bold {
		t.Fatalf("items favourite is not bright yellow and bold: %+v", itemStar)
	}
	if got := ui.ColorCode(itemStar.FG, false); got != "\x1b[38;5;11m" {
		t.Fatalf("items star is not ANSI bright yellow: %q", got)
	}
	rendered := c.Render()
	if !strings.Contains(rendered, "\x1b[38;5;11m") {
		t.Fatal("render missing ANSI bright yellow")
	}
	s.OpenItem()
	c = ui.NewCanvas(110, 32)
	a.ContentPanel(c, 35, 1, 74, 26)
	contentStar := canvasAt(c, 35+74-3, 1)
	if contentStar.R != '\uf005' || contentStar.FG != ui.CBYellow || !contentStar.Bold {
		t.Fatalf("content favourite is not bright yellow and bold: %+v", contentStar)
	}
	item.Raw["favorite"] = false
	c = ui.NewCanvas(110, 32)
	a.ContentPanel(c, 35, 1, 74, 26)
	contentStar = canvasAt(c, 35+74-3, 1)
	if !contentStar.Dim || contentStar.Bold || contentStar.FG != ui.CWhite {
		t.Fatalf("inactive favourite should be dimmed white: %+v", contentStar)
	}
}
