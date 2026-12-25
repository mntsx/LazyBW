package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// Two-line elements retain their three-cell stride. Each shared spacer cell
// gives its upper half to the preceding element and its lower half to the next.
func TestItemsHaveHalfCellPaddingAboveAndBelow(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneItems
	s.Items = append(s.Items, vault.NewItem(vault.Login, "Second", "id-2", s.CLI.Cipher))
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)

	x := a.ItemX + 12
	firstTop := canvasAt(c, x, 3)
	if firstTop.R != '▄' || firstTop.FG != ui.CBlack || firstTop.BG != ui.CDefault {
		t.Fatalf("first item's upper half padding: %+v", firstTop)
	}
	between := canvasAt(c, x, 6)
	if between.R != '▀' || between.FG != ui.CBlack || between.BG != ui.CDefault {
		t.Fatalf("first item's lower half padding: %+v", between)
	}
	if got := canvasAt(c, a.ItemX+ui.SelectionStripeInset, 6); got.R != '▀' || got.FG != ui.CCyan {
		t.Fatalf("selection stripe must finish at the shared boundary: %+v", got)
	}
	if ui.ItemRowHeight != 3 {
		t.Fatalf("expected no loss of list capacity: %d", ui.ItemRowHeight)
	}
}

func TestContentHasBalancedHalfCellPadding(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	s.Focus = ui.PaneContent
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)

	x := a.ContentX + 12
	top := canvasAt(c, x, 3)
	if top.R != '▄' || top.FG != ui.CBlack || top.BG != ui.CDefault {
		t.Fatalf("field top padding: %+v", top)
	}
	after := canvasAt(c, x, 6)
	if after.R != '▀' || after.FG != ui.CBlack || after.BG != ui.CDefault {
		t.Fatalf("field bottom padding: %+v", after)
	}
}
