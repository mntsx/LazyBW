package ui_test

import (
	"strings"
	"testing"

	"github.com/awesome-gocui/gocui"
	"github.com/miguelmnts/lazybw-go/internal/config"
	"github.com/miguelmnts/lazybw-go/internal/ui"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

func TestConfiguredHintUsesFirstKeyOfList(t *testing.T) {
	s := setup(t)
	s.OpenItem()
	s.Focus = ui.PaneContent
	s.Config.Keybinds = map[string]map[string][]string{
		"content": {"switch": {"v", "s", "right", "enter"}},
	}
	index := -1
	item := s.SelectedItem()
	item.Raw["fields"] = []any{map[string]any{
		"name": "Toggle", "type": 2, "value": "false",
	}}
	s.Originals[item.ID()] = vault.Clone(item.Raw)
	s.OpenItem()
	for i, f := range s.Fields {
		if f.Name == "Toggle" {
			index = i
		}
	}
	if index < 0 {
		t.Fatal("missing checkbox")
	}
	s.FieldIndex = index
	hints := strings.Join(ui.New(s).Hints(), " ")
	if !strings.Contains(hints, "v switch") || strings.Contains(hints, "right switch") {
		t.Fatalf("first configured key not shown: %q", hints)
	}
}

func TestConfiguredKeyReplacesBuiltInCharacter(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.Busy = false
	s.Focus = ui.PaneItems
	s.Config.Keybinds = map[string]map[string][]string{
		"items": {"search": {"x"}},
	}
	a := ui.New(s)

	a.EditEvent(nil, 0, 'f', gocui.ModNone)
	if s.Mode != ui.Browse {
		t.Fatal("the former built-in search key ignored the configured replacement")
	}
	if s.KeyFeedbackAction != "unbound" {
		t.Fatalf("removed key feedback = %q; want unbound", s.KeyFeedbackAction)
	}
	a.EditEvent(nil, 0, 'x', gocui.ModNone)
	if s.Mode != ui.Find {
		t.Fatal("the configured search key did not open Find")
	}
	if s.KeyFeedbackAction != "find" {
		t.Fatalf("configured search feedback = %q; want find", s.KeyFeedbackAction)
	}
}

func TestEveryConfiguredActionHasFeedbackName(t *testing.T) {
	for section, actions := range config.DefaultKeybinds {
		for action := range actions {
			if got := ui.AliasActionName(section, action); got == "unbound" {
				t.Errorf("keybinds.%s.%s has no feedback name", section, action)
			}
		}
	}
}

func TestBusyHintsUseConfiguredGlobalKeys(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.ServerConnected = true
	s.Busy = true
	s.Config.Keybinds = map[string]map[string][]string{
		"global": {"sync": {"x"}},
	}
	hints := strings.Join(ui.New(s).Hints(), " ")
	if !strings.Contains(hints, "x sync") || strings.Contains(hints, "ctrl+s sync") {
		t.Fatalf("busy footer ignored configured sync key: %q", hints)
	}
}

func TestFilterSelectionPrefersRightAndKeepsEnter(t *testing.T) {
	s := setup(t)
	s.Screen = ui.Workspace
	s.Busy = false
	s.Focus = ui.PaneTypes
	s.Filters[1] = 2
	a := ui.New(s)

	if handled, err := a.DispatchConfiguredKey("right"); err != nil || !handled {
		t.Fatalf("right filter binding: handled=%t err=%v", handled, err)
	}
	if s.FilterType != 2 {
		t.Fatal("right did not activate the selected filter")
	}
	if s.KeyFeedbackAction != "select" {
		t.Fatalf("right filter feedback = %q; want select", s.KeyFeedbackAction)
	}
	s.Filters[1] = 3
	if handled, err := a.DispatchConfiguredKey("enter"); err != nil || !handled {
		t.Fatalf("enter filter binding: handled=%t err=%v", handled, err)
	}
	if s.FilterType != 3 {
		t.Fatal("enter no longer activates the selected filter")
	}
	if s.KeyFeedbackAction != "select" {
		t.Fatalf("enter filter feedback = %q; want select", s.KeyFeedbackAction)
	}
}

func TestOptionPopupPrefersRightAndKeepsEnter(t *testing.T) {
	for _, key := range []string{"right", "enter"} {
		s := setup(t)
		s.Mode = ui.DialogCreate
		s.NewType = 0
		a := ui.New(s)
		hints := strings.Join(a.Hints(), " ")
		if !strings.Contains(hints, "→ select") || strings.Contains(hints, "ENTER select") {
			t.Fatalf("option popup hint does not prefer right: %q", hints)
		}
		handled, err := a.DispatchConfiguredKey(key)
		if err != nil || !handled {
			t.Fatalf("%s popup binding: handled=%t err=%v", key, handled, err)
		}
		if s.Mode != ui.DialogName {
			t.Fatalf("%s did not select the item type: mode=%v", key, s.Mode)
		}
		s.CLI.Cipher.Close()
	}
}

func TestCheckboxCanToggleWithEnterRightAndS(t *testing.T) {
	s := setup(t)
	item := s.Items[0]
	item.Raw["fields"] = []any{map[string]any{"name": "Toggle", "type": 2, "value": "false"}}
	s.Originals[item.ID()] = vault.Clone(item.Raw)
	s.OpenItem()
	for i, f := range s.Fields {
		if f.Name == "Toggle" {
			s.FieldIndex = i
		}
	}
	a := ui.New(s)
	for _, fn := range []func() error{a.Enter, func() error { return a.Arrow(0, 1) }, func() error { return a.Char('s') }} {
		if err := fn(); err != nil {
			t.Fatal(err)
		}
	}
	if s.CurrentField().Value != "true" || s.Stage.Len() != 1 || s.Mode != ui.Browse {
		t.Fatalf("expected third toggle to restore true: %#v", s.CurrentField())
	}
}

func TestThemeAllowsFullPaletteAndTrueColor(t *testing.T) {
	canvas := ui.NewCanvas(3, 1)
	canvas.Theme(map[string]string{"red": "#ab1290", "bright_green": "ansi256:118", "hint_key": "ansi256:227"})
	canvas.Put(0, 0, 'r', ui.CRed, ui.CDefault)
	canvas.Put(1, 0, 'g', ui.CBGreen, ui.CDefault)
	canvas.Put(2, 0, 'h', ui.CHintKey, ui.CDefault)
	if canvas.Cells[0].FG != (1<<24)|0xab1290 || canvas.Cells[1].FG != 118 ||
		canvas.Cells[2].FG != 227 {
		t.Fatal("custom palette colors were not applied")
	}
}
