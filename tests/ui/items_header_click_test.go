package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func TestClickItemsTitleBarFocusesPanelWithoutOpeningItem(t *testing.T) {
	for _, tc := range []struct {
		name string
		x    func(*ui.App) int
	}{
		{"panel number", func(a *ui.App) int { return a.ItemX + 2 }},
		{"Name", func(a *ui.App) int { return a.ItemX + 7 }},
		{"Owner", func(a *ui.App) int { return a.ItemX + a.ItemW - 27 }},
		{"State", func(a *ui.App) int { return a.ItemX + a.ItemW - 16 }},
		{"right edge", func(a *ui.App) int { return a.ItemX + a.ItemW - 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := setup(t)
			s.Focus = ui.PaneVault
			a := ui.New(s)
			a.MainRender(ui.NewCanvas(120, 44))
			initialIndex := s.ItemIndex
			if err := a.ClickAt(tc.x(a), 1); err != nil {
				t.Fatal(err)
			}
			if s.Focus != ui.PaneItems {
				t.Fatalf("clicked %s, focus = %d; want Items", tc.name, s.Focus)
			}
			if s.ItemIndex != initialIndex || s.SelectedID != "" {
				t.Fatal("clicking title bar changed or opened an item")
			}
		})
	}
}

func TestClickOutsideItemsTitleBarDoesNotActivateItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y func(*ui.App) int
	}{
		{"left border", func(a *ui.App) int { return a.ItemX - 1 }, func(*ui.App) int { return 1 }},
		{"right border", func(a *ui.App) int { return a.ItemX + a.ItemW }, func(*ui.App) int { return 1 }},
		{"separator", func(a *ui.App) int { return a.ItemX + 7 }, func(*ui.App) int { return 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := setup(t)
			s.Focus = ui.PaneVault
			a := ui.New(s)
			a.MainRender(ui.NewCanvas(120, 44))
			if err := a.ClickAt(tc.x(a), tc.y(a)); err != nil {
				t.Fatal(err)
			}
			if s.Focus != ui.PaneVault {
				t.Fatalf("clicking %s activated Items", tc.name)
			}
		})
	}
}

func TestClickItemsTitleBarFromContentFocusesItems(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	if s.Focus != ui.PaneContent || s.SelectedID == "" {
		t.Fatal("item did not open")
	}
	a := ui.New(s)
	a.MainRender(ui.NewCanvas(120, 44))
	initialID := s.SelectedID
	if err := a.ClickAt(a.ItemX+7, 1); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneItems || s.SelectedID != initialID {
		t.Fatal("click must focus Items without closing or replacing the current item")
	}
}
