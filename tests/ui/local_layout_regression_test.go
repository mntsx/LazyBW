package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestLocalPanelNumbers checks the displayed shortcuts and keyboard routing.
func TestLocalPanelNumbers(t *testing.T) {
	s := setup(t)
	s.LocalMode = true
	s.Server = "local"
	a := ui.New(s)
	for number, pane := range []ui.Pane{ui.PaneTypes, ui.PaneFolders, ui.PaneItems, ui.PaneContent} {
		if got := ui.PanelNumber(s, pane); got != number+1 {
			t.Fatalf("number %d became %d", number+1, got)
		}
		if got := ui.PaneForNumber(s, number+1); got != pane {
			t.Fatalf("panel %d became %d", number+1, got)
		}
	}
	for _, tc := range []struct {
		key  rune
		pane ui.Pane
	}{{'1', ui.PaneTypes}, {'2', ui.PaneFolders}, {'3', ui.PaneItems}} {
		s.Focus = ui.PaneItems
		if err := a.Char(tc.key); err != nil || s.Focus != tc.pane {
			t.Fatalf("local key %c not routed: %v", tc.key, err)
		}
	}
	s.Focus = ui.PaneItems
	s.OpenItem()
	if err := a.Char('4'); err != nil || s.Focus != ui.PaneItems {
		t.Fatalf("local content return failed: %v", err)
	}
	if err := a.Char('7'); err != nil || s.Focus != ui.PaneItems {
		t.Fatal("hidden panel unexpectedly activated")
	}
}

// TestLocalPanelsStayFixed verifies focus cannot resize the sidebar sections.
func TestLocalPanelsStayFixed(t *testing.T) {
	s := setup(t)
	s.LocalMode = true
	a := ui.New(s)
	var expected [4]int
	var previous [4]int
	for index, pane := range []ui.Pane{ui.PaneItems, ui.PaneTypes, ui.PaneFolders, ui.PaneContent} {
		s.Focus = pane
		c := ui.NewCanvas(120, 44)
		a.MainRender(c)
		if a.SideY[1] != 1 || a.SideY[2] != a.SideY[1]+a.SideH[1]+1 ||
			(index > 0 && (a.SideY != previous || a.SideH != expected)) {
			t.Fatalf("local sidebar changed with focus %v: %v %v", pane, a.SideY, a.SideH)
		}
		expected, previous = a.SideH, a.SideY
		for _, tc := range []struct {
			pane ui.Pane
			name string
		}{
			{ui.PaneTypes, "[1]"}, {ui.PaneFolders, "[2]"},
		} {
			row := stringCellRow(c, a.SideY[int(tc.pane)-1])
			if !strings.Contains(row, tc.name) {
				t.Fatalf("wrong heading %v: %q", pane, row)
			}
		}
		if got := canvasAt(c, 1, 42); got.R == 0 {
			t.Fatal("footer not painted")
		}
	}
}

// TestLocalFooterRestoresStatus ensures the backup notice is temporary.
func TestLocalFooterRestoresStatus(t *testing.T) {
	s := setup(t)
	s.LocalMode = true
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if cell := canvasAt(c, 82, 42); cell.R == 0 {
		t.Fatal("footer was not rendered")
	}
	s.Notice = "Local vault backed up"
	s.NoticeUntil = time.Now().Add(-time.Second)
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if !strings.Contains(stringCellRow(c, 42), "Local") ||
		strings.Contains(stringCellRow(c, 42), "backed up") {
		t.Fatalf("expired backup notice remained: %s", stringCellRow(c, 42))
	}
}
