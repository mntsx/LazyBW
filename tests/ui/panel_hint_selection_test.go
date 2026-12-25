package ui_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// balancedStripeCell verifies which ANSI color channel paints a stripe cell.
func balancedStripeCell(got ui.Cell, glyph rune, color int) bool {
	return got.R == glyph && got.FG == color && got.BG == ui.CDefault
}

func TestPanelNavigationHintsFollowFocusedAndVisiblePanels(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, tc := range []struct {
		name       string
		focus      ui.Pane
		selectedID bool
		panels     string
		back       string
	}{
		{"items", ui.PaneItems, false, "1/2/3/4 panels", ""},
		{"vault", ui.PaneVault, false, "2/3/4/5 panels", "1 return"},
		{"types", ui.PaneTypes, false, "1/3/4/5 panels", "2 return"},
		{"folders", ui.PaneFolders, false, "1/2/4/5 panels", "3 return"},
		{"changes", ui.PaneChanges, false, "1/2/3/5 panels", "4 return"},
		{"content", ui.PaneContent, true, "1/2/3/4/5 panels", "6 return"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Mode = ui.Browse
			s.Focus = tc.focus
			s.SelectedID = ""
			if tc.selectedID {
				s.SelectedID = s.CurrentItem().ID()
			}
			nav := ui.PanelNavigationHints(s)
			expected := []string{tc.panels}
			if tc.back != "" {
				expected = append(expected, tc.back)
			}
			if !reflect.DeepEqual(nav, expected) {
				t.Fatalf("got %v, expected %v", nav, expected)
			}
			all := strings.Join(a.Hints(), " | ")
			if !strings.Contains(all, tc.panels) || strings.Contains(all, "5 items") {
				t.Fatalf("wrong hints: %s", all)
			}
		})
	}
}

func TestActivePanelNumberReturnsToItemsOrClosesContent(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for number := rune('1'); number <= '4'; number++ {
		s.Focus = ui.Pane(number - '0')
		if err := a.Char(number); err != nil {
			t.Fatal(err)
		}
		if s.Focus != ui.PaneItems {
			t.Fatalf("%c did not return to Items: %v", number, s.Focus)
		}
	}
	if err := a.Char('6'); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneItems {
		t.Fatalf("closed content should not be activated: %v", s.Focus)
	}
	s.OpenItem()
	if s.Focus != ui.PaneContent || s.SelectedID == "" {
		t.Fatal("item was not opened")
	}
	if err := a.Char('6'); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneItems || s.SelectedID != "" || s.Mode != ui.Browse {
		t.Fatalf("6 return did not close content cleanly: %#v", s)
	}
}

func TestDetailEditorPreservesNumericInput(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	a := ui.New(s)
	start := s.Input
	if err := a.Char('7'); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneDetail || s.Mode != ui.Edit || s.Input != "7"+start {
		t.Fatal("typing digit 7 in Details should not leave the editor")
	}
	h := strings.Join(a.Hints(), " | ")
	if strings.Contains(h, "panels") || strings.Contains(h, "return") ||
		!strings.Contains(h, "esc cancel") {
		t.Fatalf("detail editor must not advertise panel shortcuts: %s", h)
	}
	if got := a.KeyAction("alt+7"); got != "unbound" {
		t.Fatalf("detail must not bind Alt+7: %s", got)
	}
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	if err := a.Escape(); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneContent || s.Mode != ui.Browse {
		t.Fatal("escaping Details must return to Content")
	}
}

func TestBalancedItemAndContentMarkersKeepHalfHeightEdges(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	s.Focus = ui.PaneItems
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	for _, tc := range []struct {
		y     int
		glyph rune
	}{
		{3, '▄'}, {4, ui.SelectionStripeCenterMask},
		{5, ui.SelectionStripeCenterMask}, {6, '▀'},
	} {
		got := canvasAt(c, a.ItemX, tc.y)
		if !balancedStripeCell(got, tc.glyph, ui.CCyan) {
			t.Fatalf("item marker at y=%d: %+v", tc.y, got)
		}
	}
	s.OpenItem()
	s.Focus = ui.PaneContent
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	for _, tc := range []struct {
		y     int
		glyph rune
	}{
		{3, '▄'}, {4, ui.SelectionStripeCenterMask},
		{5, ui.SelectionStripeCenterMask}, {6, '▀'},
	} {
		got := canvasAt(c, a.ContentX, tc.y)
		if !balancedStripeCell(got, tc.glyph, ui.CCyan) {
			t.Fatalf("content marker at y=%d: %+v", tc.y, got)
		}
	}
}

func TestDetailCannotNavigateByDigits(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	a := ui.New(s)
	old := s.Input
	for _, digit := range "1234567" {
		if err := a.Char(digit); err != nil {
			t.Fatal(err)
		}
	}
	if s.Focus != ui.PaneDetail || s.Mode != ui.Edit || s.Input != "1234567"+old {
		t.Fatal("number keys must only type into the editor")
	}
}
