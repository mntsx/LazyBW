package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestSelectionEndCapsMatchFullWidthStripe verifies full-width halves and centre,
// without bold modifiers or changes to the side-panel markers.
func TestSelectionEndCapsMatchFullWidthStripe(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneItems
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	for _, test := range []struct {
		y    int
		want rune
		bold bool
	}{
		{3, '▄', false},
		{4, ui.SelectionStripeCenterMask, false},
		{5, ui.SelectionStripeCenterMask, false},
		{6, '▀', false},
	} {
		got := canvasAt(c, a.ItemX, test.y)
		if got.R != test.want || got.Bold != test.bold || got.FG != ui.CCyan {
			t.Fatalf("row %d: unexpected stripe cell: %+v", test.y, got)
		}
	}
	s.OpenItem()
	s.Focus = ui.PaneContent
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	for _, y := range []int{3, 6} {
		got := canvasAt(c, a.ContentX, y)
		if got.Bold || got.FG != ui.CCyan {
			t.Fatalf("content endpoint at %d: %+v", y, got)
		}
	}
}

// TestSidebarStripeRemainsHalfWidth protects other panel indicators.
func TestSidebarStripeRemainsHalfWidth(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneVault
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	got := canvasAt(c, 1+ui.SelectionStripeInset, a.SideY[0]+2)
	if got.R != '▐' || got.Bold || got.FG != ui.CCyan {
		t.Fatalf("sidebar stripe was modified: %+v", got)
	}
}
