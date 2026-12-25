package ui_test

import (
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestHiddenContentDoesNotRetainGreenItemStripe checks focus changes from an
// opened item to a filter without discarding the remembered item selection.
func TestHiddenContentDoesNotRetainGreenItemStripe(t *testing.T) {
	for _, tc := range []struct {
		name string
		pane ui.Pane
		key  rune
	}{
		{name: "vault", pane: ui.PaneVault, key: '1'},
		{name: "types", pane: ui.PaneTypes, key: '2'},
		{name: "folders", pane: ui.PaneFolders, key: '3'},
		{name: "changes", pane: ui.PaneChanges, key: '4'},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := setup(t)
			s.OpenItem()
			selectedID := s.SelectedID
			a := ui.New(s)
			before := ui.NewCanvas(120, 44)
			a.MainRender(before)
			if got := canvasAt(before, a.ItemX, 3); got.FG != ui.CGreen {
				t.Fatalf("opened item stripe should be green: %+v", got)
			}
			if err := a.Char(tc.key); err != nil {
				t.Fatal(err)
			}
			if s.Focus != tc.pane {
				t.Fatalf("focus = %v, want %v", s.Focus, tc.pane)
			}
			if s.SelectedID != selectedID {
				t.Fatal("changing panels must not discard the item selection")
			}
			c := ui.NewCanvas(120, 44)
			a.MainRender(c)
			if a.ContentX != 0 {
				t.Fatal("content panel should have been hidden")
			}
			for y := 3; y <= 6; y++ {
				if got := canvasAt(c, a.ItemX, y); got.FG == ui.CGreen {
					t.Fatalf("hidden content left green item stripe at y=%d: %+v", y, got)
				}
			}
		})
	}
}

// TestClickingFilterHidesContentStripe checks the mouse route to filter focus.
func TestClickingFilterHidesContentStripe(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	selectedID := s.SelectedID
	a := ui.New(s)
	a.MainRender(ui.NewCanvas(120, 44))
	if err := a.ClickAt(5, a.SideY[int(ui.PaneTypes)-1]+2); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneTypes {
		t.Fatalf("mouse focus = %v, want Types", s.Focus)
	}
	if s.SelectedID != selectedID {
		t.Fatal("mouse click unexpectedly discarded the item selection")
	}
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if a.ContentX != 0 || canvasAt(c, a.ItemX, 3).FG == ui.CGreen {
		t.Fatal("clicking filter must hide Content and its green item stripe")
	}
}
