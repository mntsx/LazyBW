package ui_test

import (
	"strings"
	"testing"

	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/config"
	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestStartupWaitsForCredentialChecks(t *testing.T) {
	cli, err := bitwarden.NewClient(nil)
	if err != nil {
		t.Fatal(err)
	}
	s := ui.NewState(config.Config{Colors: config.DefaultColors}, cli)
	if s.Screen != ui.AuthChecking || !s.Busy || s.BusyMessage == "" {
		t.Fatal("startup must begin with neutral loading screen")
	}
	a := ui.New(s)
	c := ui.NewCanvas(100, 40)
	a.StartupRender(c)
	screen := c.Render()
	if strings.Contains(screen, "Client id") || strings.Contains(screen, "Master password") {
		t.Fatal("initial startup exposed login form prematurely")
	}
	if !strings.Contains(screen, s.BusyMessage) {
		t.Fatal("missing loading message")
	}
	if err := a.Char('a'); err != nil {
		t.Fatal(err)
	}
	if s.AuthID != "" {
		t.Fatal("must ignore typing during startup checks")
	}
}

func TestAuthenticationFieldsNavigationHintsAndPlaceholder(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		s.Screen = screen
		s.AuthFocus = 0
		s.Caret = 0
		s.AuthID = ""
		s.Master = ""
		c := ui.NewCanvas(115, 45)
		a.AuthRender(c)
		layout := ui.AuthGeometry(115, 45, screen)
		expected := "Client id"
		if screen == ui.AuthMaster {
			expected = "Master password"
		}
		// The placeholder and caret live in different cells. The first letter
		// must remain visible while the field is empty and focused.
		if c.Cells[layout.FirstY*c.W+layout.FieldX].R != []rune(expected)[0] {
			t.Fatalf("%v: cursor covers the placeholder's initial letter", screen)
		}
		if c.Cells[layout.FirstY*c.W+layout.FieldX].FG != ui.CBlack {
			t.Fatal("placeholder must have normal black foreground")
		}
		if c.Cells[(layout.FirstY+1)*c.W+layout.FieldX].FG != ui.CBlue {
			t.Fatal("focused input underline must have normal blue color")
		}
		line := stringCellRow(c, layout.FooterY)
		if strings.Contains(line, "←/→") {
			t.Fatal("horizontal arrows advertised on textbox")
		}
		if err := a.Arrow(1, 0); err != nil {
			t.Fatal(err)
		}
		if screen == ui.AuthClient {
			_ = a.Arrow(1, 0)
		}
		if s.AuthFocus != 2 {
			t.Fatal("navigation did not reach buttons")
		}
		c = ui.NewCanvas(115, 45)
		a.AuthRender(c)
		if !strings.Contains(stringCellRow(c, layout.FooterY), "←/→") {
			t.Fatal("horizontal arrow hint missing on buttons")
		}
		if err := a.Arrow(0, 1); err != nil {
			t.Fatal(err)
		}
		if s.AuthFocus != 3 {
			t.Fatal("right arrow did not select QUIT")
		}
	}
}

func stringCellRow(c *ui.Canvas, row int) string {
	var b strings.Builder
	for x := 0; x < c.W; x++ {
		b.WriteRune(c.Cells[row*c.W+x].R)
	}
	return b.String()
}

func TestAuthAppearanceAndCenteredButtonGeometry(t *testing.T) {
	s := setup(t)
	a := ui.New(s)
	for _, screen := range []ui.Screen{ui.AuthClient, ui.AuthMaster} {
		s.Screen = screen
		s.AuthFocus = 0
		s.Busy = false
		c := ui.NewCanvas(110, 43)
		a.AuthRender(c)
		geometry := ui.AuthGeometry(c.W, c.H, screen)
		if geometry.QuitX-geometry.EnterX-geometry.ButtonWidth > 4 || geometry.ButtonWidth >= 17 {
			t.Fatal("auth buttons should be narrower and closer")
		}
		if geometry.EnterX != c.W-geometry.QuitX-geometry.ButtonWidth {
			t.Fatal("the two auth buttons need identical lateral margins")
		}
		if c.Cells[(geometry.FirstY+1)*c.W+geometry.FieldX].FG != ui.CBlue {
			t.Fatal("focused field underline blue")
		}
		if screen == ui.AuthClient {
			tip := stringCellRow(c, geometry.TipY+1)
			if !strings.Contains(tip, "Hint. Sign in automatically") {
				t.Fatal("missing centered config hint")
			}
		}
		s.Busy = true
		s.BusyMessage = "Authenticating"
		c = ui.NewCanvas(110, 43)
		a.AuthRender(c)
		if !strings.Contains(c.Render(), "Authenticating") {
			t.Fatal("missing busy popup")
		}
		limitY := geometry.FooterY
		if screen == ui.AuthClient {
			limitY = geometry.TipY
		}
		startY := geometry.ButtonY + 4
		endY := limitY - 3
		popupY := startY
		if endY >= startY {
			popupY = (startY + endY) / 2
		}
		mid := c.Cells[(popupY+1)*c.W+(c.W/2)]
		if mid.BG != ui.CBlack || popupY <= geometry.ButtonY+1 {
			t.Fatal("busy popup should have black background below buttons")
		}
	}
}

func TestCheckboxSwitchIsStagedWithoutEditingDetails(t *testing.T) {
	s := setup(t)
	item := s.SelectedItem()
	if item != nil {
		t.Fatal("test setup should not have an item opened")
	}
	item = s.Items[0]
	item.Raw["fields"] = []any{map[string]any{"name": "Active", "type": 2, "value": "false"}}
	// Baseline includes the checkbox; toggling it must stage a modification.
	s.Originals[item.ID()] = vault.Clone(item.Raw)
	s.OpenItem()
	index := -1
	for n, field := range s.Fields {
		if field.Name == "Active" {
			index = n
			break
		}
	}
	if index < 0 {
		t.Fatal("missing boolean field")
	}
	s.FieldIndex = index
	a := ui.New(s)
	if err := s.BeginEdit(); err != nil {
		t.Fatal(err)
	}
	if s.Mode != ui.Browse || s.Focus != ui.PaneContent {
		t.Fatal("checkbox opened the details editor")
	}
	if err := a.Enter(); err != nil {
		t.Fatal(err)
	}
	if s.Focus != ui.PaneContent || s.Stage.Len() != 1 || s.CurrentField().Value != "true" {
		t.Fatal("ENTER must toggle the checkbox without opening details")
	}
	if err := a.Char('s'); err != nil {
		t.Fatal(err)
	}
	if s.Stage.Len() != 0 || s.CurrentField().Value != "false" {
		t.Fatal("s switch must restore the original value")
	}
	if err := a.Arrow(0, 1); err != nil {
		t.Fatal(err)
	}

	if s.Stage.Len() != 1 || s.CurrentField().Value != "true" || s.Focus != ui.PaneContent {
		t.Fatalf("checkbox not toggled/staged: field=%#v", s.CurrentField())
	}
	c := ui.NewCanvas(120, 40)
	a.MainRender(c)
	xx := a.ContentX + 6
	yy := 3 + ui.ContentRowHeight*index + 2
	if c.Cells[yy*c.W+xx].FG != ui.CGreen {
		t.Fatal("True must use normal green")
	}
	if !strings.Contains(strings.Join(a.Hints(), " "), "s switch") {
		t.Fatal("switch keybind missing")
	}
	if err := a.Char('s'); err != nil {
		t.Fatal(err)
	}
	if s.Stage.Len() != 0 || s.CurrentField().Value != "false" {
		t.Fatal("original state not restored")
	}
	c = ui.NewCanvas(120, 40)
	a.MainRender(c)
	if c.Cells[yy*c.W+xx].FG != ui.CRed {
		t.Fatal("False must use normal red")
	}
}

func TestCustomCheckboxAndAllVaultIcons(t *testing.T) {
	if ui.CustomFieldOptions[2].Icon != "\U000F0135" {
		t.Fatal("wrong checkbox icon")
	}
	s := setup(t)
	s.Focus = ui.PaneVault
	s.FilterVault = 1
	s.Filters[0] = 1
	a := ui.New(s)
	c := ui.NewCanvas(120, 40)
	a.MainRender(c)
	if !strings.Contains(c.Render(), "\uedca") {
		t.Fatal("All vaults icon missing")
	}
}
