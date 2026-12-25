package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// Selection lines use the original position and a single-cell-wide glyph.
// Shared half-height padding spans this column without quarter-cell notches.
func TestSelectionStripeRetainsOriginalPosition(t *testing.T) {
	s := setup(t)
	a := ui.New(s)

	for _, tc := range []struct {
		name     string
		prepare  func()
		location func() (int, int)
		glyph    rune
	}{
		{
			name:     "side filter",
			prepare:  func() { s.Focus = ui.PaneVault },
			location: func() (int, int) { return 1, a.SideY[0] + 2 },
			glyph:    ui.SelectionStripeGlyph,
		},
		{
			name:     "item",
			prepare:  func() { s.Focus = ui.PaneItems },
			location: func() (int, int) { return a.ItemX, 4 },
			glyph:    ui.SelectionStripeCenterMask,
		},
		{
			name:     "content field",
			prepare:  func() { s.OpenItem(); s.Focus = ui.PaneContent },
			location: func() (int, int) { return a.ContentX, 4 },
			glyph:    ui.SelectionStripeCenterMask,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.prepare()
			canvas := ui.NewCanvas(120, 44)
			a.MainRender(canvas)
			x, y := tc.location()
			if at := canvasAt(canvas, x+ui.SelectionStripeInset, y); !balancedStripeCell(at, tc.glyph, ui.CCyan) {
				t.Fatalf("selection marker misplaced: %+v", at)
			}
			if at := canvasAt(canvas, x+ui.SelectionStripeInset+ui.SelectionStripeWidth, y); at.R == tc.glyph {
				t.Fatalf("multiple parallel selection marks: %+v", at)
			}
		})
	}
}
