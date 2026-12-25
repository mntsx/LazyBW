package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/ui"
)

// TestAuthTitlesFollowUpperInput checks left alignment on both auth forms.
func TestAuthTitlesFollowUpperInput(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		for _, size := range [][2]int{{80, 35}, {111, 43}, {100, 25}} {
			s := setup(t)
			s.Screen = screen
			s.Busy = false
			a := ui.New(s)
			w, h := size[0], size[1]
			layout := ui.AuthGeometry(w, h, screen)
			c := ui.NewCanvas(w, h)
			a.AuthRender(c)

			title := "Bitwarden API credentials"
			if screen == ui.AuthMaster {
				title = "Unlock Bitwarden"
			}
			title = ui.MinWidth(title, layout.FieldWidth)
			start := layout.FieldX
			y := max(1, layout.FirstY-2)
			for i, letter := range []rune(title) {
				got := canvasAt(c, start+i, y)
				if got.R != letter || got.FG != ui.CBlue {
					t.Fatalf("screen=%v size=%v x=%d y=%d: title mismatch: %+v",
						screen, size, start+i, y, got)
				}
			}
			if y >= layout.FirstY {
				t.Fatal("title overlaps upper input")
			}
		}
	}
}

// TestAuthButtonsEndAtTheirColoredBaseline checks the two-row auth button.
func TestAuthButtonsEndAtTheirColoredBaseline(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		for _, focused := range []int{0, 2, 3} {
			s := setup(t)
			s.Screen = screen
			s.AuthFocus = focused
			s.Busy = false
			a := ui.New(s)
			c := ui.NewCanvas(110, 43)
			a.AuthRender(c)
			g := ui.AuthGeometry(c.W, c.H, screen)
			for _, button := range []struct {
				x, accent, focus int
			}{{g.EnterX, ui.CGreen, 2}, {g.QuitX, ui.CRed, 3}} {
				background := ui.CBlack
				if focused == button.focus {
					background = button.accent
				}
				for x := button.x; x < button.x+g.ButtonWidth; x++ {
					top := canvasAt(c, x, g.ButtonY-1)
					textRow := canvasAt(c, x, g.ButtonY)
					baseline := canvasAt(c, x, g.ButtonY+1)
					below := canvasAt(c, x, g.ButtonY+2)
					if top.R != '▂' || top.FG != background || top.BG != ui.CDefault {
						t.Fatalf("screen=%v focus=%d x=%d: upper quarter=%+v",
							screen, focused, x, top)
					}
					if textRow.BG != background || baseline.BG != background ||
						baseline.FG != button.accent || baseline.R != ui.ButtonAccentGlyph {
						t.Fatalf("screen=%v focus=%d x=%d: text=%+v baseline=%+v",
							screen, focused, x, textRow, baseline)
					}
					if below.BG != ui.CDefault || below.R != ' ' {
						t.Fatalf("button selection extends below colored line: %+v", below)
					}
				}
			}
		}
	}
}

// TestAuthButtonLabelsAreVerticallyCentered checks optical centering in two rows.
func TestAuthButtonLabelsAreVerticallyCentered(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		for _, focus := range []int{0, 2, 3} {
			s := setup(t)
			s.Screen, s.AuthFocus, s.Busy = screen, focus, false
			a := ui.New(s)
			c := ui.NewCanvas(100, 35)
			a.AuthRender(c)
			g := ui.AuthGeometry(c.W, c.H, screen)
			for _, button := range []struct {
				x     int
				label string
			}{{g.EnterX, "AUTH"}, {g.QuitX, "QUIT"}} {
				labelX := button.x + (g.ButtonWidth-len(button.label))/2
				for i, char := range button.label {
					if got := canvasAt(c, labelX+i, g.ButtonY).R; got != char {
						t.Fatalf("screen=%v focus=%d: centered label %q[%d] = %q",
							screen, focus, button.label, i, got)
					}
				}
				if edge := canvasAt(c, labelX, g.ButtonY+1); edge.R != ui.ButtonAccentGlyph {
					t.Fatalf("the flush accent must run under the entire label: %+v", edge)
				}
			}
		}
	}
}

// TestCompactAuthButtonsDoNotOverlapBusyHint checks the short client form.
func TestCompactAuthButtonsDoNotOverlapBusyHint(t *testing.T) {
	s := setup(t)
	s.Screen, s.Busy, s.BusyMessage = ui.AuthClient, true, "Authenticating"
	a := ui.New(s)
	c := ui.NewCanvas(100, 25)
	a.AuthRender(c)
	g := ui.AuthGeometry(c.W, c.H, ui.AuthClient)
	if g.ButtonY+1 >= g.TipY || g.ButtonY+4 > g.TipY-3 {
		t.Fatalf("buttons leave no room for the spinner: %+v", g)
	}
	if got := canvasAt(c, c.W/2, g.TipY).BG; got != ui.CBlack {
		t.Fatalf("API information box must remain visible: %d", got)
	}
}

// TestClientIDIsOneRowCloserToClientSecret verifies the compact client form.
func TestClientIDIsOneRowCloserToClientSecret(t *testing.T) {
	for _, size := range [][2]int{{80, 25}, {100, 35}, {110, 43}} {
		w, h := size[0], size[1]
		g := ui.AuthGeometry(w, h, ui.AuthClient)
		spacing := 4
		if h < 26 {
			spacing = 3
		}
		if got := g.SecondY - g.FirstY; got != spacing-1 {
			t.Fatalf("size=%v: expected %d rows between fields, got %d",
				size, spacing-1, got)
		}
		if g.FirstY+1 >= g.SecondY {
			t.Fatalf("size=%v: Client ID underline overlaps Client secret", size)
		}
		s := setup(t)
		s.Screen, s.Busy = ui.AuthClient, false
		c := ui.NewCanvas(w, h)
		ui.New(s).AuthRender(c)
		if !strings.Contains(stringCellRow(c, g.FirstY-2),
			"Bitwarden API credentials") {
			t.Fatalf("size=%v: heading should remain two rows above Client ID", size)
		}
		if !strings.Contains(stringCellRow(c, g.FirstY), "Client id") {
			t.Fatalf("size=%v: Client ID is not on the new row", size)
		}
		if !strings.Contains(stringCellRow(c, g.SecondY), "Client secret") {
			t.Fatalf("size=%v: Client secret moved or disappeared", size)
		}
	}
}
