package ui_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

func canvasAt(c *ui.Canvas, x, y int) ui.Cell {
	return c.Cells[y*c.W+x]
}

func TestSelectedPanelNumberPulsesNormalYellow(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneVault
	a := ui.New(s)
	for _, blinking := range []bool{false, true} {
		s.Blink = blinking
		c := ui.NewCanvas(120, 44)
		a.MainRender(c)
		color := ui.CTitle
		if blinking {
			color = ui.CYellow
		}
		if got := canvasAt(c, 3, a.SideY[0]); got.R != '1' || got.FG != color || got.Bold {
			t.Fatalf("vault panel active blink=%t: %#v", blinking, got)
		}
		if got := canvasAt(c, 3, a.SideY[1]); got.FG != ui.CWhite {
			t.Fatalf("inactive panel number must stay white: %#v", got)
		}
		s.Focus = ui.PaneItems
		c = ui.NewCanvas(120, 44)
		a.MainRender(c)
		if got := canvasAt(c, a.ItemX+2, 1); got.R != '5' || got.FG != color || got.Bold {
			t.Fatalf("items header blink=%t: %#v", blinking, got)
		}
		s.Focus = ui.PaneVault
	}
}

func TestActiveAndSelectedMarkersHaveDistinctColors(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneVault
	s.FilterVault = 0 // My vault is applied.
	s.Filters[0] = 1  // All vaults is keyboard-selected.
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	activeY := a.SideY[0] + 3
	selectedY := a.SideY[0] + 2
	if got := canvasAt(c, 1+ui.SelectionStripeInset, activeY); got.R != ui.SelectionStripeGlyph || got.FG != ui.CGreen {
		t.Fatalf("active filter must have normal green line: %#v", got)
	}
	if got := canvasAt(c, 1+ui.SelectionStripeInset, selectedY); got.R != ui.SelectionStripeGlyph || got.FG != ui.CCyan {
		t.Fatalf("keyboard-selected filter must have normal cyan line: %#v", got)
	}
	s.Filters[0] = 0
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if got := canvasAt(c, 1+ui.SelectionStripeInset, a.SideY[0]+3); got.FG != ui.CCyan {
		t.Fatalf("cyan should win if a filter is selected AND active: %#v", got)
	}

	s.Focus = ui.PaneItems
	s.FilterVault = 1
	s.RebuildFromStaging()
	s.OpenItem()
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if got := canvasAt(c, a.ItemX+ui.SelectionStripeInset, 3); got.R != '▄' || got.FG != ui.CGreen {
		t.Fatalf("opened item must have active green line: %#v", got)
	}
	if got := canvasAt(c, a.ContentX+ui.SelectionStripeInset, 3); got.R != '▄' || got.FG != ui.CCyan {
		t.Fatalf("selected content field must have cyan line: %#v", got)
	}
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if got := canvasAt(c, a.ContentX+ui.SelectionStripeInset, 3); got.R != '▄' || got.FG != ui.CGreen {
		t.Fatalf("field being edited should have active green line: %#v", got)
	}
}

func TestItemRowsHaveCompactSharedVerticalPadding(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneItems
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	for dy := 0; dy < ui.ItemRowHeight; dy++ {
		for dx := 0; dx < ui.SelectionStripeWidth; dx++ {
			if got := canvasAt(c, a.ItemX+ui.SelectionStripeInset+dx, 3+dy); !balancedStripeCell(got, []rune{'▄', ui.SelectionStripeCenterMask, ui.SelectionStripeCenterMask}[dy], ui.CCyan) {
				t.Fatalf("selection stripe (%d,%d): %#v", dx, dy, got)
			}
		}
	}
	for _, y := range []int{3} {
		if got := canvasAt(c, a.ItemX+8, y); got.R != '▄' || got.FG != ui.CBlack || got.BG != ui.CDefault {
			t.Fatalf("shared padding missing at row %d: %#v", y, got)
		}
	}
	if got := canvasAt(c, a.ItemX+4, 4); got.R == ' ' {
		t.Fatal("item icon should be placed inside centered two-line text")
	}
	if got := canvasAt(c, a.ItemX+8, 5); got.FG != ui.CSubtitle {
		t.Fatalf("subtitle lost its dim white color: %#v", got)
	}
}

func TestSidePanelLeavesBottomContentPadding(t *testing.T) {
	s := setup(t)
	s.Focus = ui.PaneItems
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	for i := 0; i < 4; i++ {
		if a.SideH[i] < 5 {
			continue
		}
		lastY := a.SideY[i] + a.SideH[i] - 1
		if got := canvasAt(c, 7, lastY); got.R != ' ' {
			t.Fatalf("side panel %d is missing bottom padding: %#v", i, got)
		}
	}
}

func TestFooterShowsFullBitwardenCLILabelAndGreenSmallDot(t *testing.T) {
	s := setup(t)
	s.Version = "2026.9.1"
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.Footer(c, 1, 42, 118)
	row := stringCellRow(c, 42)
	index := strings.Index(row, "• Bitwarden CLI 2026.9.1")
	if index == -1 {
		t.Fatalf("incorrect CLI status: %q", row)
	}
	if got := canvasAt(c, utf8.RuneCountInString(row[:index]), 42); got.FG != ui.CGreen || got.R != '•' {
		t.Fatalf("status indicator should be a small green dot: %#v", got)
	}
}

func TestPopupShowsOnlyItsOwnHintsAndBlocksGlobalActions(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.Focus = ui.PaneItems
	s.Popup = &ui.Popup{Title: "Confirm", Question: "Discard changes?", Yes: false}
	a := ui.New(s)
	hints := strings.Join(a.Hints(), " | ")
	for _, expected := range []string{"y yes", "n no", "c cancel", "ENTER confirm"} {
		if !strings.Contains(hints, expected) {
			t.Fatalf("missing popup hint %q in %q", expected, hints)
		}
	}
	for _, forbidden := range []string{"ctrl+q", "ctrl+s", "ctrl+d", "f find"} {
		if strings.Contains(hints, forbidden) {
			t.Fatalf("unrelated key shown while popup open: %q", hints)
		}
	}
	if err := a.Char('1'); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneItems {
		t.Fatal("background panel reacted to a key during confirmation")
	}
	a.RequestQuit()
	if s.Popup == nil {
		t.Fatal("quit action must not replace or dismiss an open popup")
	}
	a.ConfirmStage(true, true)
	if s.Popup == nil || s.Popup.Title != "Confirm" {
		t.Fatal("save action should not open another dialog while popup active")
	}
	if err := a.Char('c'); err != nil {
		t.Fatal(err)
	}
	if s.Popup != nil {
		t.Fatal("c cancel should close popup")
	}
}

func TestBlockingPopupHasNoActiveKeybindings(t *testing.T) {
	s := setup(t)
	s.Popup = &ui.Popup{Blocking: true, Title: "Saving changes"}
	a := ui.New(s)
	if hints := a.Hints(); len(hints) != 0 {
		t.Fatalf("blocking dialog must not advertise keyboard commands: %v", hints)
	}
	c := ui.NewCanvas(120, 44)
	a.Footer(c, 1, 42, 118) // must not panic on an empty hint page
	if err := a.Char('y'); err != nil {
		t.Fatal(err)
	}
	if s.Popup == nil || !s.Popup.Blocking {
		t.Fatal("input unexpectedly dismissed blocking popup")
	}
}

func TestCreatePopupDoesNotAdvertiseGlobalShortcuts(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, mode := range []ui.Mode{ui.DialogCreate, ui.DialogName, ui.DialogFieldType, ui.DialogField, ui.DialogFolder} {
		s.Mode = mode
		hints := strings.Join(a.Hints(), " | ")
		if strings.Contains(hints, "ctrl+q") || strings.Contains(hints, "ctrl+s") {
			t.Fatalf("create dialog %v shows global hints: %q", mode, hints)
		}
		selectionKey := "ENTER"
		if mode == ui.DialogCreate || mode == ui.DialogFieldType {
			selectionKey = "→"
		}
		if !strings.Contains(hints, selectionKey) || !strings.Contains(hints, "esc") {
			t.Fatalf("create dialog %v lacks its navigation hints: %q", mode, hints)
		}
	}
}

func TestValidatedMasterPasswordSwitchesToNeutralVaultLoading(t *testing.T) {
	s := setup(t)
	s.Screen = ui.AuthMaster
	s.Master = "example-not-a-real-password"
	s.Busy = true
	s.BusyMessage = "Authenticating"
	s.BeginVaultLoading()
	if s.Screen != ui.AuthChecking || !s.Busy || s.Master != "" || s.BusyMessage != "Loading vault" {
		t.Fatalf("incorrect neutral loading transition: screen=%v busy=%v message=%q", s.Screen, s.Busy, s.BusyMessage)
	}
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.StartupRender(c)
	display := c.Render()
	if !strings.Contains(display, "Loading vault") || strings.Contains(display, "Master password") {
		t.Fatal("loading screen must be neutral, without the master password form")
	}
}
