package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func TestAllVaultsIsSelectedAndAppliedByDefault(t *testing.T) {
	s := setup(t)
	if s.Filters[0] != 1 || s.FilterVault != 1 {
		t.Fatalf("expected All vaults selected and applied by default; selection=%d, applied=%d", s.Filters[0], s.FilterVault)
	}
	s.Focus = ui.PaneVault
	a := ui.New(s)
	canvas := ui.NewCanvas(120, 44)
	a.MainRender(canvas)
	selected := canvasAt(canvas, 1+ui.SelectionStripeInset, a.SideY[0]+2)
	if selected.R != ui.SelectionStripeGlyph || selected.FG != ui.CCyan {
		t.Fatalf("All vaults selection marker missing: %#v", selected)
	}
}
