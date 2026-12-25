package ui_test

import (
	"context"
	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
	"testing"
	"time"
)

// TestStagedItemNameStaysWhite checks that State remains the sole stage color.
func TestStagedItemNameStaysWhite(t *testing.T) {
	s := setup(t)
	it := s.CurrentItem()
	if err := it.Set([]any{"login", "username"}, "changed"); err != nil {
		t.Fatal(err)
	}
	s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
	s.Focus = ui.PaneItems
	a := ui.New(s)
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)

	name := canvasAt(c, a.ItemX+8, 4)
	if name.R != 'E' || name.FG != ui.CWhite || !name.Bold {
		t.Fatalf("staged name should stay bold white: %+v", name)
	}
	// 'M' still appears in the State column in the stage color.
	found := false
	for x := a.ItemX + 1; x < a.ItemX+a.ItemW; x++ {
		cell := canvasAt(c, x, 4)
		if cell.R == 'M' && cell.FG == ui.CYellow {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("modified state marker must remain yellow")
	}
}

// TestFindMagentaAndMatchText keeps the query and matching letters in sync.
func TestFindMagentaAndMatchText(t *testing.T) {
	s := setup(t)
	s.Search, s.Input, s.Mode, s.Focus = "Ex", "Ex", ui.Find, ui.PaneItems
	a := ui.New(s)
	for _, blink := range []bool{false, true} {
		s.Blink = blink
		c := ui.NewCanvas(120, 44)
		a.MainRender(c)
		findY := c.H - 5
		for _, x := range []int{a.ItemX, a.ItemX + 5, a.ItemX + a.ItemW - 1} {
			if cell := canvasAt(c, x, findY); cell.FG != ui.CMagenta {
				t.Fatalf("Find rule should not blink: %+v", cell)
			}
		}
		for _, x := range []int{a.ItemX + 2, a.ItemX + 3} {
			if cell := canvasAt(c, x, findY+1); cell.FG != ui.CMagenta {
				t.Fatalf("Find text should be magenta: %+v", cell)
			}
		}
		for _, x := range []int{a.ItemX + 8, a.ItemX + 9} {
			if cell := canvasAt(c, x, 4); cell.FG != ui.CMagenta || !cell.Bold {
				t.Fatalf("matched name letters should be bold magenta: %+v", cell)
			}
		}
		if cell := canvasAt(c, a.ItemX+10, 4); cell.FG != ui.CWhite {
			t.Fatalf("unmatched name letters must remain white: %+v", cell)
		}
		if cell := canvasAt(c, a.ItemX+8, 5); cell.FG != ui.CSubtitle {
			t.Fatalf("subtitle changed color: %+v", cell)
		}
	}
	s.Search, s.Input = "", ""
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if cell := canvasAt(c, a.ItemX+2, c.H-4); cell.R != 'F' || cell.FG != ui.CMagenta {
		t.Fatalf("Find placeholder should be magenta: %+v", cell)
	}
}

// TestTitleRulesFollowFocus tests each pane including stacked Content/Detail.
func TestTitleRulesFollowFocus(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, pane := range []ui.Pane{ui.PaneVault, ui.PaneTypes, ui.PaneFolders, ui.PaneChanges, ui.PaneItems} {
		s.Focus = pane
		c := ui.NewCanvas(120, 44)
		a.MainRender(c)
		for index, panel := range []ui.Pane{ui.PaneVault, ui.PaneTypes, ui.PaneFolders, ui.PaneChanges} {
			if a.SideH[index] < 2 {
				continue // a collapsed panel has no content separator
			}
			want := ui.CBlue
			if pane == panel {
				want = ui.CYellow
			}
			if cell := canvasAt(c, 8, a.SideY[index]+1); cell.FG != want {
				t.Fatalf("focus=%d side=%d divider=%+v want %d", pane, panel, cell, want)
			}
		}
		want := ui.CBlue
		if pane == ui.PaneItems {
			want = ui.CYellow
		}
		if cell := canvasAt(c, a.ItemX+8, 2); cell.FG != want {
			t.Fatalf("focus=%d Items divider=%+v want %d", pane, cell, want)
		}
	}
	s.OpenItem()
	c := ui.NewCanvas(120, 44)
	a.MainRender(c)
	if cell := canvasAt(c, a.ContentX+8, 2); cell.FG != ui.CYellow {
		t.Fatalf("Content divider should be yellow when focused: %+v", cell)
	}
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	c = ui.NewCanvas(120, 44)
	a.MainRender(c)
	if cell := canvasAt(c, a.ContentX+8, 2); cell.FG != ui.CBlue {
		t.Fatalf("Content is not focused during Edit: %+v", cell)
	}
	if cell := canvasAt(c, a.DetailX+8, a.DetailY+1); cell.FG != ui.CYellow {
		t.Fatalf("Detail divider should be yellow during Edit: %+v", cell)
	}
}

// TestAuthQuitMouseReturnsPromptly covers QUIT in both authentication screens.
func TestAuthQuitMouseReturnsPromptly(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		t.Run(map[ui.Screen]string{ui.AuthClient: "client", ui.AuthMaster: "master"}[screen],
			func(t *testing.T) {
				s := setup(t)
				s.Screen = screen
				a := ui.New(s)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				a.Cancel = cancel
				const width, height = 120, 40
				geometry := ui.AuthGeometry(width, height, screen)
				finished := make(chan error, 1)
				go func() {
					finished <- a.AuthClickAt(geometry.QuitX+1, geometry.ButtonY,
						width, height)
				}()
				select {
				case err := <-finished:
					if err != nil {
						t.Fatal(err)
					}
				case <-time.After(time.Second):
					t.Fatal("QUIT click blocked the UI")
				}
				if s.AuthFocus != 3 || ctx.Err() != context.Canceled {
					t.Fatal("QUIT click did not request application shutdown")
				}
			})
	}
}

// TestAuthOtherButtonsAndInputsDoNotQuit checks shared auth hit-testing.
func TestAuthOtherButtonsAndInputsDoNotQuit(t *testing.T) {
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		s := setup(t)
		s.Screen = screen
		s.Busy = true // Avoid starting a real Bitwarden subprocess on AUTH.
		a := ui.New(s)
		const width, height = 120, 40
		g := ui.AuthGeometry(width, height, screen)
		for _, tc := range []struct {
			x, y, focus int
		}{
			{g.EnterX + 1, g.ButtonY, 2},
			{g.FieldX + 1, g.FirstY, 0},
		} {
			if err := a.AuthClickAt(tc.x, tc.y, width, height); err != nil {
				t.Fatal(err)
			}
			if s.AuthFocus != tc.focus {
				t.Fatalf("auth screen=%d clicked (%d,%d): focus=%d, want %d",
					screen, tc.x, tc.y, s.AuthFocus, tc.focus)
			}
		}
	}
}
